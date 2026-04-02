package lir

import (
	"testing"

	"lin/internal/diag"
	"lin/internal/lexer"
	"lin/internal/parser"
)

func findReturnTerm(fn *Function) *Return {
	for _, b := range fn.Blocks {
		if r, ok := b.Term.(*Return); ok {
			return r
		}
	}
	return nil
}

func TestLower_MVP_FromTestMainLin(t *testing.T) {
	// Keep this test self-contained: do not depend on a checked-in fixture file
	// (repo .gitignore ignores test_*.lin).
	src := `func main(): Int {
    println("Hello, World!")
    return 0
}`
	toks, err := lexer.Lex("mvp_main.lin", src)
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
	for _, b := range m.Functions[0].Blocks {
		for _, ins := range b.Instrs {
			if _, ok := ins.(*Call); ok {
				calls++
			}
		}
	}
	if calls < 1 {
		t.Fatalf("expected at least 1 Call instr")
	}
	ret := findReturnTerm(m.Functions[0])
	if ret == nil {
		t.Fatalf("expected a Return terminator")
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

// if / else: entry → then/else → join with one block param feeding return.
func TestLower_IfElse_JoinBlockParam(t *testing.T) {
	src := `func main(): Int {
  return if true { 1 } else { 2 }
}`
	toks, err := lexer.Lex("if_else.lin", src)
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
	fn := m.Functions[0]
	if len(fn.Blocks) != 4 {
		t.Fatalf("expected 4 blocks (entry, then, else, join), got %d", len(fn.Blocks))
	}

	var entry, thenB, elseB, joinB *Block
	for _, b := range fn.Blocks {
		switch b.ID {
		case 0:
			entry = b
		case 1:
			thenB = b
		case 2:
			elseB = b
		case 3:
			joinB = b
		}
	}
	if entry == nil || thenB == nil || elseB == nil || joinB == nil {
		t.Fatalf("missing expected blocks: %#v", fn.Blocks)
	}

	if _, ok := entry.Term.(*CondBr); !ok {
		t.Fatalf("expected entry.Term CondBr, got %T", entry.Term)
	}

	if len(joinB.Params) != 1 {
		t.Fatalf("expected join to have 1 block param, got %v", joinB.Params)
	}

	tb, ok := thenB.Term.(*Br)
	if !ok || tb.Target != joinB.ID || len(tb.Args) != 1 {
		t.Fatalf("expected then to Br to join with 1 arg, got %#v", thenB.Term)
	}
	eb, ok := elseB.Term.(*Br)
	if !ok || eb.Target != joinB.ID || len(eb.Args) != 1 {
		t.Fatalf("expected else to Br to join with 1 arg, got %#v", elseB.Term)
	}

	ret := findReturnTerm(fn)
	if ret == nil {
		t.Fatalf("expected Return terminator")
	}
	if ret.Value != joinB.Params[0] {
		t.Fatalf("expected return to use join param %v, got %v", joinB.Params[0], ret.Value)
	}
}

// No else: implicit else and then both merge to join; join has no block param; Unit via ConstUnit.
func TestLower_IfNoElse_JoinNoParam(t *testing.T) {
	src := `func main(): Int {
  if true { println("a") }
  return 0
}`
	toks, err := lexer.Lex("if_no_else.lin", src)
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
	fn := m.Functions[0]
	if len(fn.Blocks) != 4 {
		t.Fatalf("expected 4 blocks, got %d", len(fn.Blocks))
	}

	joinB := fn.Blocks[3]
	if len(joinB.Params) != 0 {
		t.Fatalf("expected join with no block params, got %v", joinB.Params)
	}

	var sawUnit bool
	for _, ins := range joinB.Instrs {
		if _, ok := ins.(*ConstUnit); ok {
			sawUnit = true
		}
	}
	if !sawUnit {
		t.Fatalf("expected ConstUnit in join for Unit if-result")
	}

	thenB := fn.Blocks[1]
	elseB := fn.Blocks[2]
	if _, ok := thenB.Term.(*Br); !ok {
		t.Fatalf("expected then Term Br, got %T", thenB.Term)
	}
	if _, ok := elseB.Term.(*Br); !ok {
		t.Fatalf("expected else Term Br, got %T", elseB.Term)
	}
	if tb := thenB.Term.(*Br); tb.Target != joinB.ID || len(tb.Args) != 0 {
		t.Fatalf("expected then Br to join with no args, got %#v", tb)
	}
	if eb := elseB.Term.(*Br); eb.Target != joinB.ID || len(eb.Args) != 0 {
		t.Fatalf("expected else Br to join with no args, got %#v", eb)
	}
}
