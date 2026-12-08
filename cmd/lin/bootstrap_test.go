package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"testing"
)

func TestSelfHostingBootstrapFixedPoint(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	compilerDir := filepath.Join(repoRoot, "compiler")
	runtimeDir := filepath.Join(repoRoot, "internal", "runtime", "csrc")
	tmpDir := t.TempDir()
	gccTmp := filepath.Join(tmpDir, "tmp")
	if err := os.MkdirAll(gccTmp, 0o755); err != nil {
		t.Fatal(err)
	}

	ext := ""
	if goruntime.GOOS == "windows" {
		ext = ".exe"
	}
	stage1 := filepath.Join(tmpDir, "lin-stage1"+ext)
	stage2 := filepath.Join(tmpDir, "lin-stage2"+ext)
	stage2C := filepath.Join(tmpDir, "stage2.c")
	stage3C := filepath.Join(tmpDir, "stage3.c")

	// Stage 0 (Go) -> Stage 1 (Lin)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"build", compilerDir, "-o", stage1}, &stdout, &stderr); code != 0 {
		t.Fatalf("Stage 0 -> Stage 1 failed (code=%d): %s", code, stderr.String())
	}

	runStage := func(exe string, args ...string) string {
		t.Helper()
		cmd := exec.Command(exe, args...)
		cmd.Dir = repoRoot
		cmd.Env = append(os.Environ(), "TMP="+gccTmp, "TEMP="+gccTmp, "LIN_RUNTIME_DIR="+runtimeDir)
		var out, errBuf bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errBuf
		if err := cmd.Run(); err != nil {
			t.Fatalf("%s %v failed: %v\nstdout: %s\nstderr: %s", exe, args, err, out.String(), errBuf.String())
		}
		return strings.ReplaceAll(out.String(), "\r\n", "\n")
	}

	// Stage 1 -> Stage 2 (direct directory mode, auto-located runtime)
	runStage(stage1, "emit-c", compilerDir, "-o", stage2C)
	runStage(stage1, "build", compilerDir, "-o", stage2)

	// Stage 2 -> Stage 3 (emit C)
	runStage(stage2, "emit-c", compilerDir, "-o", stage3C)

	// Stage 2 native self-test on compiler/ directory
	selfTestOut := runStage(stage2, "test", compilerDir)
	if !strings.Contains(selfTestOut, "4 passed") {
		t.Fatalf("Stage 2 self-test on compiler/ unexpected output:\n%s", selfTestOut)
	}

	// Verify byte-for-byte fixed point: stage2.c == stage3.c
	b2, err := os.ReadFile(stage2C)
	if err != nil {
		t.Fatal(err)
	}
	b3, err := os.ReadFile(stage3C)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b2, b3) {
		t.Fatalf("bootstrap fixed-point mismatch: stage2.c (%d bytes) != stage3.c (%d bytes)", len(b2), len(b3))
	}

	// Verify Stage 2 compiles and runs a golden Lin program identically to Stage 0
	goldenSrc := `enum Expr {
	Num(I64),
	Add(*Expr, *Expr),
}

impl Expr {
	func Eval(self) -> I64 {
		match self {
			Expr.Num(n) => n,
			Expr.Add(a, b) => a.Eval() + b.Eval(),
		}
	}
}

func Main() {
	let tree = Expr.Add(&Expr.Num(19), &Expr.Num(23))
	let m = NewMap[String, I64]()
	m.Set("ans", tree.Eval())
	let sb = NewStringBuilder()
	sb.Append("stage2=")
	sb.AppendI64(m.GetOr("ans", 0))
	Println(sb.Build())
}
`
	goldenPath := filepath.Join(tmpDir, "golden.lin")
	if err := os.WriteFile(goldenPath, []byte(goldenSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	// Run with Stage 0 (Go)
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"run", goldenPath}, &stdout, &stderr); code != 0 {
		t.Fatalf("Stage 0 golden run failed: %s", stderr.String())
	}
	stage0Out := stdout.String()

	// Build & run with Stage 2 (Lin compiled by Lin)
	goldenExe := filepath.Join(tmpDir, "golden"+ext)
	runStage(stage2, "build", goldenPath, "-o", goldenExe)
	stage2Out := runStage(goldenExe)

	if stage0Out != "stage2=42\n" || stage2Out != stage0Out {
		t.Fatalf("golden output mismatch: stage0=%q stage2=%q", stage0Out, stage2Out)
	}

	// Verify Stage 2 `test` subcommand runs closures, defer, Spawn, Channel[T], and Mutex[T]
	paritySrc := `struct Box {
	val: I64,
}

impl Box {
	func Add(var self, n: I64) {
		self.val += n
	}
}

func BumpWithDefer(b: *Box) -> I64 {
	defer b.Add(10)
	b.val += 1
	b.val
}

@Test
func TestStage2ClosuresAndDefer() {
	let base = 10
	let add = (x: I64) => x + base
	AssertEq(add(32), 42)
	let b = &Box{ val: 5 }
	let mid = BumpWithDefer(b)
	AssertEq(mid, 6)
	AssertEq(b.val, 16)
	AssertEq(TypeName(b), "*Box")
}

@Test
func TestStage2Concurrency() {
	let ch = NewChannel[I64](4)
	let mu = NewMutex(Box{ val: 0 })
	let t = Spawn(() => {
		var i = 1
		for i <= 10 {
			mu.With { c => c.val += i }
			ch.Send(i)
			i += 1
		}
		ch.Close()
	})
	var sum = 0
	var n = 0
	for n < 10 {
		sum += ch.Recv()
		n += 1
	}
	t.Join()
	AssertEq(sum, 55)
	AssertEq(mu.Get().val, 55)
	Assert(ch.IsClosed(), "channel should be closed")
}

struct Holder[T] {
	item: T,
}

impl[T] Holder[T] {
	func Unwrap(self) -> T {
		self.item
	}
}

enum Maybe[T] {
	Some(T),
	None,
}

func Identity[T](x: T) -> T {
	x
}

trait Greeter {
	func Greet(self) -> String
}

struct Dog {
	name: String,
}

impl Greeter for Dog {
	func Greet(self) -> String {
		"woof:" + self.name
	}
}

func CallGreeter(g: dyn Greeter) -> String {
	g.Greet()
}

@Test
func TestStage2GenericsAndDynTrait() {
	let h1 = Holder{ item: 42 }
	let h2 = Holder[String]{ item: "lin" }
	AssertEq(h1.Unwrap(), 42)
	AssertEq(h2.Unwrap(), "lin")
	AssertEq(Identity(99), 99)
	AssertEq(Identity[String]("ok"), "ok")

	let m = Maybe[I64].Some(7)
	let v = match m {
		Maybe.Some(x) => x + 1,
		Maybe.None => 0,
	}
	AssertEq(v, 8)
	let empty = Maybe[I64].None
	let v2 = match empty {
		Maybe.Some(x) => x,
		Maybe.None => -1,
	}
	AssertEq(v2, -1)

	let d: dyn Greeter = Dog{ name: "rex" }
	AssertEq(d.Greet(), "woof:rex")
	AssertEq(CallGreeter(Dog{ name: "max" }), "woof:max")
}

@Serialize
struct Meta {
	ver: I64,
}

@Serialize
struct User {
	name: String,
	age: I64,
	active: Bool,
	meta: Meta,
}

@Test
func TestStage2SerializeGen() {
	let u = User{ name: "lin", age: 3, active: true, meta: Meta{ ver: 2 } }
	AssertEq(u.ToJson(), "{\"name\":\"lin\",\"age\":3,\"active\":true,\"meta\":{\"ver\":2}}")
}
`
	parityPath := filepath.Join(tmpDir, "parity_test.lin")
	if err := os.WriteFile(parityPath, []byte(paritySrc), 0o644); err != nil {
		t.Fatal(err)
	}
	parityOut := runStage(stage2, "test", parityPath)
	for _, want := range []string{"PASS TestStage2ClosuresAndDefer", "PASS TestStage2Concurrency", "PASS TestStage2GenericsAndDynTrait", "PASS TestStage2SerializeGen", "4 passed"} {
		if !bytes.Contains([]byte(parityOut), []byte(want)) {
			t.Fatalf("Stage 2 parity test missing %q:\n%s", want, parityOut)
		}
	}

	// Verify Stage 2 `fmt` subcommand
	fmtPath := filepath.Join(tmpDir, "unfmt.lin")
	if err := os.WriteFile(fmtPath, []byte("func Add(a: I64, b: I64) -> I64 {\nlet x = a + b\nreturn x\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	fmtOut := runStage(stage2, "fmt", fmtPath)
	if !strings.Contains(fmtOut, "\tlet x = a + b\n\treturn x\n") {
		t.Fatalf("Stage 2 fmt unexpected output:\n%s", fmtOut)
	}

	// Verify Stage 2 multi-module `import` + `pub` visibility
	modDir := filepath.Join(tmpDir, "modproj")
	if err := os.MkdirAll(modDir, 0o755); err != nil {
		t.Fatal(err)
	}
	mathMod := "pub const Scale: I64 = 10\npub func Double(x: I64) -> I64 { x * 2 }\nfunc secret() -> I64 { 99 }\n"
	mainMod := "import math as m\nfunc Main() { Println(m.Double(m.Scale)) }\n"
	badMod := "import math\nfunc Main() { Println(math.secret()) }\n"
	if err := os.WriteFile(filepath.Join(modDir, "math.lin"), []byte(mathMod), 0o644); err != nil {
		t.Fatal(err)
	}
	mainModPath := filepath.Join(modDir, "main.lin")
	badModPath := filepath.Join(modDir, "bad.lin")
	if err := os.WriteFile(mainModPath, []byte(mainMod), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(badModPath, []byte(badMod), 0o644); err != nil {
		t.Fatal(err)
	}
	modOut := runStage(stage2, "run", mainModPath)
	if strings.TrimSpace(modOut) != "20" {
		t.Fatalf("Stage 2 multi-module run output = %q, want 20", modOut)
	}
	badCmd := exec.Command(stage2, "check", badModPath)
	badCmd.Env = append(os.Environ(), "LIN_RUNTIME_DIR="+runtimeDir)
	badOutBytes, badErr := badCmd.CombinedOutput()
	if badErr == nil || !strings.Contains(string(badOutBytes), "SEM031") {
		t.Fatalf("Stage 2 expected SEM031 visibility error, err=%v out=%q", badErr, string(badOutBytes))
	}

	// Verify Stage 2 importing std.path from an external program
	stdUserPath := filepath.Join(tmpDir, "use_std.lin")
	stdUserSrc := "import std.path\nfunc Main() { Println(path.Join(\"a\", \"b.lin\")) }\n"
	if err := os.WriteFile(stdUserPath, []byte(stdUserSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	stdOut := runStage(stage2, "run", stdUserPath)
	if strings.TrimSpace(stdOut) != "a/b.lin" {
		t.Fatalf("Stage 2 import std.path output = %q, want a/b.lin", stdOut)
	}

	// Verify Stage 2 semantic diagnostics (SEM010/011/012/015/016/019/026)
	diagCases := []struct {
		name string
		src  string
		code string
	}{
		{"undef_ident", "func Main() { Println(noSuchVar) }\n", "SEM015"},
		{"undef_func", "func Main() { NoSuchFunc(1) }\n", "SEM015"},
		{"immutable_let", "func Main() { let x = 1\n x = 2 }\n", "SEM016"},
		{"binding_type", "func Main() { let x: String = 42 }\n", "SEM010"},
		{"return_type", "func Foo() -> String { 42 }\nfunc Main() {}\n", "SEM011"},
		{"non_bool_if", "func Main() { if 123 { Println(1) } }\n", "SEM012"},
		{"unknown_field", "struct Pt { x: I64 }\nfunc Main() { let p = Pt{ x: 1 }\n Println(p.z) }\n", "SEM019"},
		{"arg_count", "func Add(a: I64, b: I64) -> I64 { a + b }\nfunc Main() { Println(Add(1)) }\n", "SEM026"},
	}
	for _, dc := range diagCases {
		p := filepath.Join(tmpDir, "diag_"+dc.name+".lin")
		if err := os.WriteFile(p, []byte(dc.src), 0o644); err != nil {
			t.Fatal(err)
		}
		c := exec.Command(stage2, "check", p)
		c.Dir = repoRoot
		c.Env = append(os.Environ(), "LIN_RUNTIME_DIR="+runtimeDir)
		outBytes, err := c.CombinedOutput()
		if err == nil || !strings.Contains(string(outBytes), dc.code) {
			t.Fatalf("Stage 2 diag %s: expected %s, err=%v out=%q", dc.name, dc.code, err, string(outBytes))
		}
	}
}
