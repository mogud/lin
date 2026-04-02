package lexer_test

import (
	"testing"

	"lin/internal/lexer"
	"lin/internal/token"
)

func TestLex_MVPMainFunction(t *testing.T) {
	src := `func main(): Int { println("Hello") return 0 }`

	toks, err := lexer.Lex("test.lin", src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []struct {
		kind token.Kind
		text string
	}{
		{token.Keyword, "func"},
		{token.Identifier, "main"},
		{token.Punct, "("},
		{token.Punct, ")"},
		{token.Punct, ":"},
		{token.Identifier, "Int"},
		{token.Punct, "{"},
		{token.Identifier, "println"},
		{token.Punct, "("},
		{token.StringLit, "Hello"},
		{token.Punct, ")"},
		{token.Keyword, "return"},
		{token.IntLit, "0"},
		{token.Punct, "}"},
		{token.EOF, ""},
	}

	if len(toks) != len(want) {
		t.Fatalf("token count mismatch: got %d want %d", len(toks), len(want))
	}
	for i := range want {
		if toks[i].Kind != want[i].kind || toks[i].Text != want[i].text {
			t.Fatalf("token[%d] mismatch: got (%v,%q) want (%v,%q)", i, toks[i].Kind, toks[i].Text, want[i].kind, want[i].text)
		}
	}

	// Spot-check positions for the first token.
	if got := toks[0].Span; got.StartLine != 1 || got.StartCol != 1 || got.StartOffset != 0 || got.EndLine != 1 || got.EndCol != 5 || got.EndOffset != 4 {
		t.Fatalf("token[0] span mismatch: got %+v", got)
	}
}

