package lir

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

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

	_, ds := LowerProgram(prog)
	if len(ds) == 0 {
		t.Fatalf("expected lowering diagnostics")
	}
	if ds[0].Span.File == "" {
		t.Fatalf("expected lowering diag Span.File non-empty, got: %#v", ds[0])
	}
}

