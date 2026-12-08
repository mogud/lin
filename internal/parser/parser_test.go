package parser

import (
	"testing"

	"lin/internal/ast"
	"lin/internal/source"
)

func TestParseDeclarationsAndGenerics(t *testing.T) {
	src := `
package app

import std.io
import std.collections as col

const MaxSize: I64 = 1024

@Serialize
pub struct User[T: Eq + Hash] where T: Display {
	pub name: String,
	meta: *T,
	tag: I64?,
}

pub enum Option[T] {
	Some(T),
	None,
}

pub trait Display {
	func Format(self) -> String
}

impl[T: Display] Display for User[T] {
	func Format(self) -> String {
		return self.name
	}
}

pub func Main() -> I64 {
	var count = 0
	defer Cleanup()
	let p = &count
	let u = User{ name: "lin", meta: p, tag: 1 }
	if count == 0 {
		count += 1
	} else {
		count = 2
	}
	for i in 0..10 {
		count += i
	}
	return match opt {
		Option.Some(v) => v,
		Option.None => 0,
		_ => -1,
	}
}
`
	file, diags := ParseFile(source.NewFile("main.lin", src))
	if diags.HasErrors() {
		t.Fatalf("unexpected diagnostics:\n%s", diags.Error())
	}
	if file.Package != "app" {
		t.Fatalf("package = %q, want app", file.Package)
	}
	if len(file.Decls) != 8 {
		t.Fatalf("decls = %d, want 8", len(file.Decls))
	}

	st, ok := file.Decls[3].(*ast.StructDecl)
	if !ok || st.Name != "User" || len(st.Attrs) != 1 || st.Attrs[0].Name != "Serialize" {
		t.Fatalf("unexpected struct decl: %#v", file.Decls[3])
	}
	if len(st.TypeParams) != 1 || len(st.TypeParams[0].Constraints) != 2 || len(st.Where) != 1 {
		t.Fatalf("unexpected struct generics/where: %#v", st)
	}
	if _, ok := st.Fields[1].Type.(*ast.PointerType); !ok {
		t.Fatalf("field meta type = %#v, want *T", st.Fields[1].Type)
	}
	if _, ok := st.Fields[2].Type.(*ast.OptionalType); !ok {
		t.Fatalf("field tag type = %#v, want OptionalType", st.Fields[2].Type)
	}
}

func TestParseLambdasWithCapturesAndTrailing(t *testing.T) {
	src := `
func Demo(offset: I64, items: List[I64]) {
	let f1 = => 42
	let f2 = x => x + 1
	let f3 = with(offset) => offset + 1
	let f4 = x with(offset) => x + offset
	let f5 = (x: I64, y: I64) with(offset, next = offset + 1) => x + y + next
	let mapped = items.Map { x with(offset) => x + offset }
	let plain = items.Each { Print(1) }
	let call = with(1)
}
`
	file, diags := ParseFile(source.NewFile("lambda.lin", src))
	if diags.HasErrors() {
		t.Fatalf("unexpected diagnostics:\n%s", diags.Error())
	}
	fn := file.Decls[0].(*ast.FuncDecl)
	if len(fn.Body.Stmts) != 8 {
		t.Fatalf("stmts = %d, want 8", len(fn.Body.Stmts))
	}

	// Verify f4: single-param unparenthesized lambda with capture
	f4 := fn.Body.Stmts[3].(*ast.BindingStmt).Value.(*ast.LambdaExpr)
	if len(f4.Params) != 1 || f4.Params[0].Name != "x" || len(f4.Captures) != 1 || f4.Captures[0].Name != "offset" {
		t.Fatalf("f4 = %#v", f4)
	}

	// Verify f5: parenthesized params + capture with initializer
	f5 := fn.Body.Stmts[4].(*ast.BindingStmt).Value.(*ast.LambdaExpr)
	if len(f5.Params) != 2 || len(f5.Captures) != 2 || f5.Captures[1].Value == nil {
		t.Fatalf("f5 = %#v", f5)
	}

	// Verify `with(1)` without `=>` parses as ordinary CallExpr
	call := fn.Body.Stmts[7].(*ast.BindingStmt).Value
	if _, ok := call.(*ast.CallExpr); !ok {
		t.Fatalf("with(1) parsed as %T, want *ast.CallExpr", call)
	}
}

func TestParseSliceAndGenericCalls(t *testing.T) {
	src := `
func Ops(list: List[I64]) -> I64 {
	let a = list[0]
	let b = list[1..4]
	let c = list[..=3]
	let d = list[2..]
	let e = Map[I64, String](list)
	return a
}
`
	file, diags := ParseFile(source.NewFile("ops.lin", src))
	if diags.HasErrors() {
		t.Fatalf("unexpected diagnostics:\n%s", diags.Error())
	}
	fn := file.Decls[0].(*ast.FuncDecl)
	if _, ok := fn.Body.Stmts[0].(*ast.BindingStmt).Value.(*ast.IndexExpr); !ok {
		t.Fatalf("expected IndexExpr")
	}
	if s, ok := fn.Body.Stmts[1].(*ast.BindingStmt).Value.(*ast.SliceExpr); !ok || s.Start == nil || s.End == nil || s.Inclusive {
		t.Fatalf("expected exclusive SliceExpr, got %#v", fn.Body.Stmts[1])
	}
	if s, ok := fn.Body.Stmts[2].(*ast.BindingStmt).Value.(*ast.SliceExpr); !ok || s.Start != nil || s.End == nil || !s.Inclusive {
		t.Fatalf("expected inclusive SliceExpr, got %#v", fn.Body.Stmts[2])
	}
	if c, ok := fn.Body.Stmts[4].(*ast.BindingStmt).Value.(*ast.CallExpr); !ok || len(c.TypeArgs) != 2 {
		t.Fatalf("expected generic CallExpr with 2 TypeArgs, got %#v", fn.Body.Stmts[4])
	}
}
