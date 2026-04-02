package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lin/internal/lexer"
	"lin/internal/token"
)

func linPegPath(t *testing.T) string {
	t.Helper()
	p := filepath.Join("..", "..", "syntax", "lin.peg.md")
	abs, err := filepath.Abs(p)
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	return abs
}

// TestSyntaxLinPeg_BoolLiteralBoundary 校验文档对 true/false 词法/解析职责的说明，并核对 lexer/parser 分工。
func TestSyntaxLinPeg_BoolLiteralBoundary(t *testing.T) {
	b, err := os.ReadFile(linPegPath(t))
	if err != nil {
		t.Fatalf("read lin.peg.md: %v", err)
	}
	doc := string(b)
	if !strings.Contains(doc, "parser 将") && !strings.Contains(doc, "parser将") {
		t.Fatalf("doc should state parser-side handling of true/false (parser 将 ...)")
	}

	toks, err := lexer.Lex("t.lin", "true")
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	if toks[0].Kind != token.Identifier || toks[0].Text != "true" {
		t.Fatalf("expected true as Identifier token, got %+v", toks[0])
	}
	p := NewParser(toks, ParserOptions{})
	e := p.ParseExpr()
	if _, ok := e.(*BoolLitExpr); !ok {
		t.Fatalf("expected BoolLitExpr, got %T", e)
	}
}
