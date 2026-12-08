package cgen

import (
	"testing"

	"lin/internal/ir"
	"lin/internal/parser"
	"lin/internal/sem"
	"lin/internal/source"
)

func compileAndRun(t *testing.T, src string) (string, int) {
	t.Helper()
	file, pdiags := parser.ParseFile(source.NewFile("main.lin", src))
	if pdiags.HasErrors() {
		t.Fatalf("parse errors:\n%s", pdiags.Error())
	}
	checked, sdiags := sem.Check(file)
	if sdiags.HasErrors() {
		t.Fatalf("sem errors:\n%s", sdiags.Error())
	}
	lowered := ir.Lower(checked)
	stdout, code, err := Run(lowered)
	if err != nil {
		t.Fatalf("build/run error: %v", err)
	}
	return stdout, code
}

func TestE2EHelloAndStrings(t *testing.T) {
	src := `
func Main() {
	let a = "hello, "
	let b = "lin"
	let msg = a + b
	Println(msg)
	Println(msg == "hello, lin")
}
`
	stdout, code := compileAndRun(t, src)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	want := "hello, lin\ntrue\n"
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestE2EStructsMethodsPointersAndGC(t *testing.T) {
	src := `
struct Point {
	x: I64,
	y: I64,
}

impl Point {
	func Sum(self) -> I64 {
		return self.x + self.y
	}

	func Move(var self, dx: I64, dy: I64) {
		self.x += dx
		self.y += dy
	}
}

func Bump(var n: I64) {
	n += 10
}

func Main() -> I64 {
	let p = &Point{ x: 3, y: 4 }
	p.Move(2, 6)
	Println(p.Sum())
	Println(*p == Point{ x: 5, y: 10 })

	// Stress GC allocation & collection across thousands of short-lived objects.
	var last = 0
	for i in 0..5000 {
		let tmp = &Point{ x: i, y: i + 1 }
		last = tmp.Sum()
	}
	Bump(last)
	Println(last)
	return 0
}
`
	stdout, code := compileAndRun(t, src)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	// i=4999 -> Sum = 4999 + 5000 = 9999 -> Bump(+10) = 10009
	want := "15\ntrue\n10009\n"
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestE2EDeferControlFlowAndRecursion(t *testing.T) {
	src := `
func Fib(n: I64) -> I64 {
	if n <= 1 {
		return n
	}
	return Fib(n - 1) + Fib(n - 2)
}

func Work(flag: Bool) -> I64 {
	defer Println("first-deferred-runs-last")
	if flag {
		defer Println("conditional-defer")
	}
	defer Println("second-deferred-runs-first")
	let v = if flag { Fib(10) } else { 0 }
	return v
}

func Main() {
	let res = Work(true)
	Println(res)
	var sum = 0
	for i in 1..=5 {
		if i == 3 {
			continue
		}
		sum += i
	}
	Println(sum)
}
`
	stdout, code := compileAndRun(t, src)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	want := "second-deferred-runs-first\nconditional-defer\nfirst-deferred-runs-last\n55\n12\n"
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestE2EEnumADTAndExhaustiveMatch(t *testing.T) {
	src := `
enum Expr {
	Lit(I64),
	Add(*Expr, *Expr),
	Neg(*Expr),
}

impl Expr {
	func Eval(self) -> I64 {
		return match self {
			Expr.Lit(n) => n,
			Expr.Add(a, b) => a.Eval() + b.Eval(),
			Expr.Neg(x) => -x.Eval(),
		}
	}
}

func Main() {
	let tree = Expr.Add(&Expr.Lit(40), &Expr.Neg(&Expr.Lit(-2)))
	Println(tree.Eval())
	Println(Expr.Lit(7) == Expr.Lit(7))
	Println(Expr.Lit(7) == Expr.Lit(8))
}
`
	stdout, code := compileAndRun(t, src)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	want := "42\ntrue\nfalse\n"
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestE2ETraitImplAndDynDispatch(t *testing.T) {
	src := `
trait Greeter {
	func Greet(self) -> String
}

struct Person {
	name: String,
}

struct Bot {
	id: I64,
}

impl Greeter for Person {
	func Greet(self) -> String {
		return "hi " + self.name
	}
}

impl Greeter for Bot {
	func Greet(self) -> String {
		return "beep"
	}
}

func Announce(g: dyn Greeter) {
	Println(g.Greet())
}

func Main() {
	let p = Person{ name: "lin" }
	let b = Bot{ id: 7 }
	Println(p.Greet())
	Announce(p)
	Announce(b)
}
`
	stdout, code := compileAndRun(t, src)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	want := "hi lin\nhi lin\nbeep\n"
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestE2EDeclarativeGenericsSinglePass(t *testing.T) {
	src := `
trait Show {
	func Format(self) -> String
}

struct Box[T] {
	val: T,
}

impl[T] Box[T] {
	func Get(self) -> T {
		return self.val
	}
}

struct Tag {
	label: String,
}

impl Show for Tag {
	func Format(self) -> String {
		return self.label
	}
}

func Identity[T](x: T) -> T {
	return x
}

func Render[T: Show](item: T) -> String {
	return item.Format()
}

func Main() {
	let b = Box[I64]{ val: 99 }
	Println(b.Get())
	Println(Identity(42))
	Println(Identity[String]("ok"))
	let tag = Tag{ label: "generic-trait" }
	Println(Render(tag))
}
`
	stdout, code := compileAndRun(t, src)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	want := "99\n42\nok\ngeneric-trait\n"
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestE2EClosuresTrailingLambdaAndImplicitReturn(t *testing.T) {
	src := `
func Apply(x: I64, f: (I64) -> I64) -> I64 {
	f(x)
}

func MakeAdder(base: I64) -> (I64) -> I64 {
	x => x + base
}

func Clamp(x: I64) -> I64 {
	if x < 0 { 0 } else { x }
}

func Main() {
	let offset = 10
	let r1 = Apply(5, x => x * 2)
	let r2 = Apply(5) { x => x + offset }
	let add7 = MakeAdder(7)
	let r3 = add7(35)
	let k = offset + 2
	let r4 = Apply(3, x => x * k)
	Println(r1)
	Println(r2)
	Println(r3)
	Println(r4)
	Println(Clamp(-5))
	Println(Clamp(8))
}
`
	stdout, code := compileAndRun(t, src)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	want := "10\n15\n42\n36\n0\n8\n"
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestE2EStdlibContainersStringsIOTypeInfoAndMutex(t *testing.T) {
	dir := t.TempDir()
	dataFile := dir + "/sample.txt"
	// Escape backslashes for Lin string literal on Windows.
	escapedPath := ""
	for _, ch := range dataFile {
		if ch == '\\' {
			escapedPath += "/"
		} else {
			escapedPath += string(ch)
		}
	}

	src := `
struct Item {
	name: String,
	qty: I64,
}

func SumSlice(s: Slice[I64]) -> I64 {
	var total = 0
	for v in s {
		total += v
	}
	total
}

func Main() {
	// List[T] + Slice[T] + reference semantics (no Go append trap)
	let nums = [10, 20, 30]
	nums.Push(40)
	nums[1] = 25
	let sub = nums[1..4]
	Println(nums.Len())
	Println(SumSlice(sub))

	// Map[String, I64] + Set[String]
	let counts = NewMap[String, I64]()
	counts.Set("lin", 3)
	counts.Set("go", 1)
	Println(counts.GetOr("lin", 0))
	Println(counts.Has("rust"))
	Println(counts.Len())

	let seen = NewSet[String]()
	seen.Add("a")
	seen.Add("b")
	seen.Add("a")
	Println(seen.Len())
	Println(seen.Has("b"))

	// StringBuilder + String methods
	let sb = NewStringBuilder()
	sb.Append("hello ")
	sb.Append("lin ")
	sb.AppendI64(2026)
	let built = sb.Build()
	Println(built)
	Println(built.Contains("lin"))
	Println(built.StartsWith("hello"))

	// File I/O round-trip
	let path = "` + escapedPath + `"
	let ok = WriteFile(path, built)
	Println(ok)
	Println(ReadFile(path) == built)

	// Runtime TypeInfo (no @Derive(Debug) needed!)
	let it = Item{ name: "pen", qty: 5 }
	Println(TypeName(it))
	Println(DebugString(it))

	// Mutex[T] wrapping protected state
	let mu = NewMutex(Item{ name: "pen", qty: 5 })
	mu.With { v => v.qty += 2 }
	Println(mu.Get().qty)
}
`
	stdout, code := compileAndRun(t, src)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	want := "4\n95\n3\nfalse\n2\n2\ntrue\nhello lin 2026\ntrue\ntrue\ntrue\ntrue\nItem\nItem{ name: \"pen\", qty: 5 }\n7\n"
	if stdout != want {
		t.Fatalf("stdout =\n%s\nwant =\n%s", stdout, want)
	}
}

func TestE2EM5PreflightContainerGCTracingGenericEnumAndRunCmd(t *testing.T) {
	src := `
enum Option[T] {
	Some(T),
	None,
}

struct Node {
	id: I64,
	label: String,
}

func UnwrapOr(opt: Option[I64], fallback: I64) -> I64 {
	match opt {
		Option.Some(v) => v,
		Option.None => fallback,
	}
}

func Main() {
	// 1. Generic enum Option[T].Some / Option[T].None + match
	let a = Option[I64].Some(42)
	let b = Option[I64].None
	Println(UnwrapOr(a, 0))
	Println(UnwrapOr(b, 99))

	// 2. Container GC tracing stress: 1000 heap *Node + heap Strings inside List & Map across forced GcCollect()
	let nodes = NewList[*Node]()
	let index = NewMap[String, *Node]()
	for i in 0..1000 {
		let name = "node-" + I64ToString(i)
		let n = &Node{ id: i, label: name }
		nodes.Push(n)
		index.Set(name, n)
	}
	GcCollect()
	GcCollect()
	let first = nodes[0]
	let last = nodes[999]
	let looked = index.GetOr("node-500", first)
	Println(first.id)
	Println(last.id)
	Println(looked.id)
	Println(looked.label)

	// 3. RunCmd exit code
	let rc = RunCmd("exit 0")
	Println(rc)
}
`
	stdout, code := compileAndRun(t, src)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	want := "42\n99\n0\n999\n500\nnode-500\n0\n"
	if stdout != want {
		t.Fatalf("stdout =\n%s\nwant =\n%s", stdout, want)
	}
}
