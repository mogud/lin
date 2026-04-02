package parser

import (
	"strings"
	"testing"

	"lin/internal/diag"
	"lin/internal/lexer"
	"lin/internal/pratt"
)

func TestHeaderScan_AllowsVisibilityPrefixes(t *testing.T) {
	src := `
public package hello;
internal import "std/io";
private operator infixl 65 "%%";
func main(): Int { return 0; }
`
	toks, err := lexer.Lex("test.lin", src)
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	p := NewParser(toks, ParserOptions{})
	f := p.ParseFile()
	if len(p.Diags()) != 0 {
		t.Fatalf("expected no diags, got:\n%s", p.Diags().Error())
	}
	if f.PackageName != "hello" {
		t.Fatalf("expected package=hello, got %q", f.PackageName)
	}
	if got := len(f.Imports); got != 1 {
		t.Fatalf("expected 1 import, got %d", got)
	}
	if got := len(f.Operators); got != 1 {
		t.Fatalf("expected 1 operator, got %d", got)
	}
}

func TestHeaderScan_OperatorMustBeAfterImports(t *testing.T) {
	src := `
package hello
operator infixl 65 "%%"
import "std/io"
func main(): Int { return 0 }
`
	toks, _ := lexer.Lex("test.lin", src)
	p := NewParser(toks, ParserOptions{})
	_ = p.ParseFile()
	if len(p.Diags()) == 0 {
		t.Fatalf("expected diagnostics")
	}
	if !strings.Contains(p.Diags().Error(), "ImportAfterOperator") {
		t.Fatalf("expected ImportAfterOperator, got:\n%s", p.Diags().Error())
	}
}

func TestHeaderScan_ImportAfterFirstOperatorIsError(t *testing.T) {
	src := `
package hello
import "a"
operator infixl 65 "%%"
import "b"
func main(): Int { return 0 }
`
	toks, _ := lexer.Lex("test.lin", src)
	p := NewParser(toks, ParserOptions{})
	_ = p.ParseFile()
	if len(p.Diags()) == 0 {
		t.Fatalf("expected diagnostics")
	}
	if !strings.Contains(p.Diags().Error(), "ImportAfterOperator") {
		t.Fatalf("expected ImportAfterOperator, got:\n%s", p.Diags().Error())
	}
}

func TestHeaderScan_ImportBeforePackageIsError(t *testing.T) {
	src := `import "x"
package main
func main(): Int { return 0 }`
	toks, _ := lexer.Lex("test.lin", src)
	p := NewParser(toks, ParserOptions{})
	_ = p.ParseFile()
	if len(p.Diags()) == 0 {
		t.Fatalf("expected diagnostics")
	}
	if !strings.Contains(p.Diags().Error(), "ImportBeforePackage") {
		t.Fatalf("expected ImportBeforePackage, got:\n%s", p.Diags().Error())
	}
}

func TestHeaderScan_OperatorBeforePackageIsError(t *testing.T) {
	src := `operator infixl 65 "%%"
package main
func main(): Int { return 0 }`
	toks, _ := lexer.Lex("test.lin", src)
	p := NewParser(toks, ParserOptions{})
	_ = p.ParseFile()
	if len(p.Diags()) == 0 {
		t.Fatalf("expected diagnostics")
	}
	if !strings.Contains(p.Diags().Error(), "OperatorBeforePackage") {
		t.Fatalf("expected OperatorBeforePackage, got:\n%s", p.Diags().Error())
	}
}

func TestHeaderScan_OperatorAfterHeaderEndIsError(t *testing.T) {
	src := `
func main(): Int { return 0 }
operator infixl 65 "%%"
`
	toks, _ := lexer.Lex("test.lin", src)
	p := NewParser(toks, ParserOptions{})
	_ = p.ParseFile()
	if len(p.Diags()) == 0 {
		t.Fatalf("expected diagnostics")
	}
	if !strings.Contains(p.Diags().Error(), "OperatorAfterHeader") {
		t.Fatalf("expected OperatorAfterHeader, got:\n%s", p.Diags().Error())
	}
}

func TestHeaderScan_NoHeaderIsAllowed(t *testing.T) {
	src := `func main(): Int { return 0 }`
	toks, _ := lexer.Lex("test.lin", src)
	p := NewParser(toks, ParserOptions{})
	_ = p.ParseFile()
	if len(p.Diags()) != 0 {
		t.Fatalf("expected no diags, got:\n%s", p.Diags().Error())
	}
}

func TestHeaderScan_DoesNotConsumeVisibilityBeforeFunc(t *testing.T) {
	src := `public func main(): Int { return 0 }`
	toks, _ := lexer.Lex("test.lin", src)
	p := NewParser(toks, ParserOptions{})
	_ = p.ParseFile()
	if got := p.peek(); got.Text != "public" {
		t.Fatalf("expected parser to still be at 'public', got %v(%q)", got.Kind.String(), got.Text)
	}
}

func TestHeaderScan_BuiltinOperatorCannotBeOverridden(t *testing.T) {
	src := `
package hello
operator infixl 60 "+"
func main(): Int { return 0 }
`
	toks, _ := lexer.Lex("test.lin", src)
	p := NewParser(toks, ParserOptions{})
	_ = p.ParseFile()
	if len(p.Diags()) == 0 {
		t.Fatalf("expected diagnostics")
	}
	if !strings.Contains(p.Diags().Error(), "BuiltinOperatorOverride") {
		t.Fatalf("expected BuiltinOperatorOverride, got:\n%s", p.Diags().Error())
	}
}

func TestPratt_MergeOperatorTables_ConflictsAreErrors(t *testing.T) {
	b := pratt.Builtins()
	imported := pratt.Table{"%%": {Text: "%%", Prec: 65, Assoc: pratt.AssocLeft, Fixity: pratt.FixityInfix}}
	local := pratt.Table{"%%": {Text: "%%", Prec: 66, Assoc: pratt.AssocLeft, Fixity: pratt.FixityInfix, Span: diag.Span{File: "test.lin", StartOffset: 1, EndOffset: 2, StartLine: 1, StartCol: 1, EndLine: 1, EndCol: 2}}}

	_, err := pratt.MergeOperatorTables(b, imported, local)
	if err == nil {
		t.Fatalf("expected error")
	}
	if !strings.Contains(err.Error(), "OperatorConflict") {
		t.Fatalf("expected OperatorConflict, got: %v", err)
	}
	if ds, ok := err.(diag.Diags); ok {
		if len(ds) == 0 || ds[0].Span.File == "" {
			t.Fatalf("expected conflict diag to carry span, got: %#v", ds)
		}
	} else {
		t.Fatalf("expected diag.Diags error, got %T", err)
	}
}

func TestExpr_Pratt_ParsesCallsAndBracketCalls(t *testing.T) {
	src := `f(1, 2)[a, b](3)`
	toks, _ := lexer.Lex("test.lin", src)
	p := NewParser(toks, ParserOptions{})
	e := p.ParseExpr()
	if len(p.Diags()) != 0 {
		t.Fatalf("expected no diags, got:\n%s", p.Diags().Error())
	}

	// Expect: Call( BracketCall( Call( Ident(f), [1,2] ), [a,b] ), [3] )
	callOuter, ok := e.(*CallExpr)
	if !ok {
		t.Fatalf("expected outer CallExpr, got %T", e)
	}
	if len(callOuter.Args) != 1 {
		t.Fatalf("expected 1 outer arg, got %d", len(callOuter.Args))
	}
	br, ok := callOuter.Callee.(*BracketCallExpr)
	if !ok {
		t.Fatalf("expected BracketCallExpr callee, got %T", callOuter.Callee)
	}
	if len(br.Args) != 2 {
		t.Fatalf("expected 2 bracket args, got %d", len(br.Args))
	}
	innerCall, ok := br.Callee.(*CallExpr)
	if !ok {
		t.Fatalf("expected inner CallExpr, got %T", br.Callee)
	}
	ident, ok := innerCall.Callee.(*IdentExpr)
	if !ok || ident.Name != "f" {
		t.Fatalf("expected ident f, got %T / %#v", innerCall.Callee, innerCall.Callee)
	}
}

func TestExpr_Pratt_InfixPrecedence(t *testing.T) {
	src := `1 + 2 * 3`
	toks, _ := lexer.Lex("test.lin", src)
	p := NewParser(toks, ParserOptions{})
	e := p.ParseExpr()
	if len(p.Diags()) != 0 {
		t.Fatalf("expected no diags, got:\n%s", p.Diags().Error())
	}
	plus, ok := e.(*InfixExpr)
	if !ok || plus.Op != "+" {
		t.Fatalf("expected top-level +, got %T %#v", e, e)
	}
	mul, ok := plus.Right.(*InfixExpr)
	if !ok || mul.Op != "*" {
		t.Fatalf("expected right to be *, got %T %#v", plus.Right, plus.Right)
	}
}

func TestExpr_Pratt_UnknownOperatorErrorsImmediately(t *testing.T) {
	src := `1 %% 2`
	toks, _ := lexer.Lex("test.lin", src)
	p := NewParser(toks, ParserOptions{})
	_ = p.ParseExpr()
	if len(p.Diags()) == 0 {
		t.Fatalf("expected diagnostics")
	}
	if !strings.Contains(p.Diags().Error(), "UnknownOperator") {
		t.Fatalf("expected UnknownOperator, got:\n%s", p.Diags().Error())
	}
}

func TestExpr_Pratt_ImportedPublicOperatorInjection(t *testing.T) {
	src := `1 %% 2`
	toks, _ := lexer.Lex("test.lin", src)
	p := NewParser(toks, ParserOptions{
		ImportedPublicOperators: pratt.Table{
			"%%": {Text: "%%", Prec: 65, Assoc: pratt.AssocLeft, Fixity: pratt.FixityInfix},
		},
	})
	e := p.ParseExpr()
	if len(p.Diags()) != 0 {
		t.Fatalf("expected no diags, got:\n%s", p.Diags().Error())
	}
	infix, ok := e.(*InfixExpr)
	if !ok || infix.Op != "%%" {
		t.Fatalf("expected %% infix, got %T %#v", e, e)
	}
}

func TestFunc_ReturnWithoutExpr_DoesNotPanic(t *testing.T) {
	src := `func main(): Int { return }`
	toks, err := lexer.Lex("test.lin", src)
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	p := NewParser(toks, ParserOptions{})
	_ = p.ParseProgram()
	if len(p.Diags()) == 0 {
		t.Fatalf("expected diagnostics")
	}
	if !strings.Contains(p.Diags().Error(), "ExprExpected") {
		t.Fatalf("expected ExprExpected, got:\n%s", p.Diags().Error())
	}
	// Ensure at least one diagnostic carries file info (span isn't empty).
	foundFile := false
	for _, d := range p.Diags() {
		if d.Span.File != "" {
			foundFile = true
			break
		}
	}
	if !foundFile {
		t.Fatalf("expected diagnostics to carry non-empty Span.File, got: %#v", p.Diags())
	}
}

