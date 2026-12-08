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

	srcFiles := []string{
		filepath.Join(compilerDir, "token.lin"),
		filepath.Join(compilerDir, "lexer.lin"),
		filepath.Join(compilerDir, "ast.lin"),
		filepath.Join(compilerDir, "parser.lin"),
		filepath.Join(compilerDir, "sem.lin"),
		filepath.Join(compilerDir, "cgen.lin"),
		filepath.Join(compilerDir, "main.lin"),
	}

	// Stage 0 (Go) -> Stage 1 (Lin)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"build", compilerDir, "-o", stage1}, &stdout, &stderr); code != 0 {
		t.Fatalf("Stage 0 -> Stage 1 failed (code=%d): %s", code, stderr.String())
	}

	runStage := func(exe string, args ...string) string {
		t.Helper()
		cmd := exec.Command(exe, args...)
		cmd.Env = append(os.Environ(), "TMP="+gccTmp, "TEMP="+gccTmp)
		var out, errBuf bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errBuf
		if err := cmd.Run(); err != nil {
			t.Fatalf("%s %v failed: %v\nstdout: %s\nstderr: %s", exe, args, err, out.String(), errBuf.String())
		}
		return strings.ReplaceAll(out.String(), "\r\n", "\n")
	}

	// Stage 1 -> Stage 2 (emit C + build native Stage 2)
	runStage(stage1, append([]string{"emit-c", stage2C}, srcFiles...)...)
	runStage(stage1, append([]string{"build", stage2, runtimeDir}, srcFiles...)...)

	// Stage 2 -> Stage 3 (emit C)
	runStage(stage2, append([]string{"emit-c", stage3C}, srcFiles...)...)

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
	runStage(stage2, "build", goldenExe, runtimeDir, goldenPath)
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
`
	parityPath := filepath.Join(tmpDir, "parity_test.lin")
	if err := os.WriteFile(parityPath, []byte(paritySrc), 0o644); err != nil {
		t.Fatal(err)
	}
	parityExe := filepath.Join(tmpDir, "parity_test"+ext)
	parityOut := runStage(stage2, "test", parityExe, runtimeDir, parityPath)
	for _, want := range []string{"PASS TestStage2ClosuresAndDefer", "PASS TestStage2Concurrency", "PASS TestStage2GenericsAndDynTrait", "3 passed"} {
		if !bytes.Contains([]byte(parityOut), []byte(want)) {
			t.Fatalf("Stage 2 parity test missing %q:\n%s", want, parityOut)
		}
	}
}
