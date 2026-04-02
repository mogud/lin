package lir

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"lin/internal/diag"
	"lin/internal/lexer"
	"lin/internal/parser"
)

func repoRootFromTest(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatalf("runtime.Caller failed")
	}
	// internal/ir/lir -> repo root
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

func TestLower_MVP_FromTestMainLin(t *testing.T) {
	root := repoRootFromTest(t)
	srcBytes, err := os.ReadFile(filepath.Join(root, "test_main.lin"))
	if err != nil {
		t.Fatalf("read test_main.lin: %v", err)
	}

	src := string(srcBytes)
	toks, err := lexer.Lex("test_main.lin", src)
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	p := parser.NewParser(toks, parser.ParserOptions{})
	prog := p.ParseProgram()
	if len(p.Diags()) != 0 {
		t.Fatalf("parse diags:\n%s", p.Diags().Error())
	}

	m, ds := LowerProgram(prog)
	if len(ds) != 0 {
		t.Fatalf("lower diags:\n%s", ds.Error())
	}
	if got := len(m.Functions); got != 1 {
		t.Fatalf("expected 1 function, got %d", got)
	}
	if m.Functions[0].Name != "main" {
		t.Fatalf("expected function name main, got %q", m.Functions[0].Name)
	}

	var calls int
	var last Instr
	for _, b := range m.Functions[0].Blocks {
		for _, ins := range b.Instrs {
			if _, ok := ins.(*Call); ok {
				calls++
			}
			last = ins
		}
	}
	if calls < 1 {
		t.Fatalf("expected at least 1 Call instr")
	}
	ret, ok := last.(*Return)
	if !ok {
		t.Fatalf("expected last instr Return, got %T", last)
	}
	// MVP requirement: return value comes from ConstInt(0) (or equivalent).
	if ret.Value == 0 {
		t.Fatalf("expected Return.Value to be a non-zero ValueID (defined by ConstInt)")
	}

	// Verify there is a ConstInt 0 whose result matches ret.Value.
	found := false
	for _, b := range m.Functions[0].Blocks {
		for _, ins := range b.Instrs {
			if c, ok := ins.(*ConstInt); ok && c.Value == 0 && c.Result == ret.Value {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("expected Return to return result of ConstInt(0)")
	}
}

func TestLower_BracketCallFlag(t *testing.T) {
	src := `func main(): Int { foo[1,2]; return 0 }`
	toks, err := lexer.Lex("test_bracket.lin", src)
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	p := parser.NewParser(toks, parser.ParserOptions{})
	prog := p.ParseProgram()
	if len(p.Diags()) != 0 {
		t.Fatalf("parse diags:\n%s", p.Diags().Error())
	}

	m, ds := LowerProgram(prog)
	if len(ds) != 0 {
		t.Fatalf("lower diags:\n%s", ds.Error())
	}

	var sawBracket bool
	for _, b := range m.Functions[0].Blocks {
		for _, ins := range b.Instrs {
			if c, ok := ins.(*Call); ok {
				if c.Callee == "foo" && c.IsBracketCall {
					sawBracket = true
				}
			}
		}
	}
	if !sawBracket {
		t.Fatalf("expected a Call to foo with IsBracketCall=true")
	}
}

func TestLower_DiagCarriesSpanFile(t *testing.T) {
	src := `func main(): Int { x; return 0 }`
	toks, err := lexer.Lex("bad.lin", src)
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	p := parser.NewParser(toks, parser.ParserOptions{})
	prog := p.ParseProgram()
	if len(p.Diags()) != 0 {
		t.Fatalf("parse diags:\n%s", p.Diags().Error())
	}

	m, ds := LowerProgram(prog)
	if len(ds) != 0 {
		t.Fatalf("unexpected lowering diagnostics:\n%s", ds.Error())
	}
	// Ensure at least one instruction spans the source file.
	found := false
	for _, b := range m.Functions[0].Blocks {
		for _, ins := range b.Instrs {
			if ins != nil && ins.Span().File != "" {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatalf("expected at least one lowered instr to carry Span.File")
	}
}

func TestLower_ExprExpected_UsesReturnSpan(t *testing.T) {
	src := `func main(): Int { return }`
	toks, err := lexer.Lex("bad_return.lin", src)
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	p := parser.NewParser(toks, parser.ParserOptions{})
	prog := p.ParseProgram()
	// Parse itself should report ExprExpected, but lowering must not lose location either.
	if len(p.Diags()) == 0 {
		t.Fatalf("expected parser diagnostics")
	}

	_, ds := LowerProgram(prog)
	if len(ds) == 0 {
		t.Fatalf("expected lowering diagnostics")
	}
	if ds[0].Code != "LowerExprExpected" {
		t.Fatalf("expected LowerExprExpected, got %#v", ds[0])
	}
	if ds[0].Span.File == "" {
		t.Fatalf("expected LowerExprExpected to carry Span.File, got %#v", ds[0])
	}
}

func TestLower_UnsupportedStmt_HasSpanAndType(t *testing.T) {
	prog := &parser.Program{
		Funcs: []parser.FuncDecl{{
			Name: "main",
			S:    diag.Span{File: "bad_stmt.lin", StartOffset: 1, EndOffset: 2, StartLine: 1, StartCol: 1, EndLine: 1, EndCol: 2},
			Body: parser.Block{
				Stmts: []parser.Stmt{
					&parser.InvalidStmt{S: diag.Span{File: "bad_stmt.lin", StartOffset: 3, EndOffset: 4, StartLine: 1, StartCol: 3, EndLine: 1, EndCol: 4}},
				},
			},
		}},
	}

	_, ds := LowerProgram(prog)
	if len(ds) == 0 {
		t.Fatalf("expected lowering diagnostics")
	}
	if ds[0].Code != "LowerUnsupportedStmt" {
		t.Fatalf("expected LowerUnsupportedStmt, got %#v", ds[0])
	}
	if ds[0].Span.File == "" {
		t.Fatalf("expected LowerUnsupportedStmt to carry Span.File, got %#v", ds[0])
	}
	// Message must include the concrete type name.
	if got := ds[0].Message; got == "" || got == "unsupported stmt" {
		t.Fatalf("expected message to include concrete type, got %#v", ds[0])
	}
}

