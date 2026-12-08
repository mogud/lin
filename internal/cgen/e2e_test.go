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
