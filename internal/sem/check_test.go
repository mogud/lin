package sem

import (
	"strings"
	"testing"

	"lin/internal/parser"
	"lin/internal/source"
)

func checkSource(t *testing.T, src string) (*Program, string) {
	t.Helper()
	file, pdiags := parser.ParseFile(source.NewFile("test.lin", src))
	if pdiags.HasErrors() {
		t.Fatalf("parse errors:\n%s", pdiags.Error())
	}
	prog, sdiags := Check(file)
	if sdiags.HasErrors() {
		return prog, sdiags.Error()
	}
	return prog, ""
}

func TestCheckValidProgram(t *testing.T) {
	src := `
const Base: I64 = 10

struct Point {
	x: I64,
	y: I64,
}

impl Point {
	func Sum(self) -> I64 {
		return self.x + self.y
	}

	func Shift(var self, dx: I64) {
		self.x += dx
	}
}

func Bump(var n: I64) {
	n += 1
}

func Main() -> I64 {
	var p = Point{ x: Base, y: 20 }
	p.Shift(5)
	let ptr = &p
	let same = p == Point{ x: 15, y: 20 }
	var total = if same { ptr.Sum() } else { 0 }
	Bump(total)
	for i in 0..5 {
		total += i
	}
	defer Println(total)
	return total
}
`
	prog, errStr := checkSource(t, src)
	if errStr != "" {
		t.Fatalf("unexpected sem errors:\n%s", errStr)
	}
	if len(prog.Structs) != 1 || len(prog.Funcs) != 2 {
		t.Fatalf("structs=%d funcs=%d", len(prog.Structs), len(prog.Funcs))
	}
}

func TestCheckDiagnostics(t *testing.T) {
	cases := []struct {
		name string
		src  string
		code string
	}{
		{
			name: "assign to immutable let",
			src:  "func F() { let x = 1\n x = 2 }",
			code: "SEM011",
		},
		{
			name: "return type mismatch",
			src:  "func F() -> I64 { return true }",
			code: "SEM007",
		},
		{
			name: "missing struct field",
			src:  "struct P { x: I64, y: I64 }\n func F() { let p = P{ x: 1 } }",
			code: "SEM020",
		},
		{
			name: "non-bool if cond",
			src:  "func F() { if 1 { Println(1) } }",
			code: "SEM021",
		},
		{
			name: "break outside loop",
			src:  "func F() { break }",
			code: "SEM014",
		},
		{
			name: "non-lvalue var arg",
			src:  "func Inc(var x: I64) { x += 1 }\n func F() { Inc(1) }",
			code: "SEM011",
		},
		{
			name: "deref non-pointer",
			src:  "func F() -> I64 { let x = 1\n return *x }",
			code: "SEM017",
		},
		{
			name: "non-exhaustive enum match",
			src:  "enum Color { Red, Green, Blue }\n func F(c: Color) -> I64 { return match c { Color.Red => 1, Color.Green => 2 } }",
			code: "SEM027",
		},
		{
			name: "generic trait constraint not satisfied",
			src:  "trait Show { func Format(self) -> String }\n func Render[T: Show](x: T) -> String { return x.Format() }\n func F() { Render(42) }",
			code: "SEM029",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errStr := checkSource(t, tc.src)
			if errStr == "" {
				t.Fatalf("expected error %s, got none", tc.code)
			}
			if !strings.Contains(errStr, tc.code) {
				t.Fatalf("got %q, want code %s", errStr, tc.code)
			}
		})
	}
}
