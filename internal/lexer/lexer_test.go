package lexer_test

import (
	"testing"

	"lin/internal/lexer"
	"lin/internal/token"
)

func dropStmtSeps(toks []token.Token) []token.Token {
	out := make([]token.Token, 0, len(toks))
	for _, t := range toks {
		if t.Kind == token.StmtSep {
			continue
		}
		out = append(out, t)
	}
	return out
}

func TestLex_MVPMainFunction(t *testing.T) {
	src := `func main(): Int { println("Hello") return 0 }`

	toks, err := lexer.Lex("test.lin", src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	toks = dropStmtSeps(toks)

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

func TestLex_SkipsLineAndBlockCommentsAndTracksCRLF(t *testing.T) {
	src := "func main(): Int {\r\n" +
		"  // comment\r\n" +
		"  println(/*x*/\"Hello\") /* block\n comment */ return 0\r\n" +
		"}\r\n"

	toks, err := lexer.Lex("test.lin", src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Ensure no comment delimiters leak as operator tokens.
	for i := range toks {
		if toks[i].Kind == token.Operator && (toks[i].Text == "//" || toks[i].Text == "/*" || toks[i].Text == "*/") {
			t.Fatalf("comment delimiter leaked as operator token: %v", toks[i])
		}
	}

	// Find println token and spot-check its position (line/col should reflect CRLF + comment line).
	var idx = -1
	for i := range toks {
		if toks[i].Kind == token.Identifier && toks[i].Text == "println" {
			idx = i
			break
		}
	}
	if idx == -1 {
		t.Fatalf("expected println identifier token")
	}
	if got := toks[idx].Span; got.StartLine != 3 || got.StartCol != 3 {
		t.Fatalf("println span start mismatch: got %+v", got)
	}
}

func TestLex_NewlineInsertsStmtSepByDefault(t *testing.T) {
	src := "println(1)\nprintln(2)\n"
	toks, err := lexer.Lex("test.lin", src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Expect a StmtSep between the two calls.
	var sawSep bool
	for i := 0; i+1 < len(toks); i++ {
		if toks[i].Kind == token.Punct && toks[i].Text == ")" &&
			toks[i+1].Kind == token.StmtSep {
			sawSep = true
			break
		}
	}
	if !sawSep {
		t.Fatalf("expected StmtSep inserted after first line, got tokens: %+v", toks)
	}
}

func TestLex_ReturnContinuesAcrossNewline(t *testing.T) {
	src := "return\n0\n"
	toks, err := lexer.Lex("test.lin", src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Must be: return 0 (no StmtSep between).
	toks = dropStmtSeps(toks)
	if len(toks) < 3 {
		t.Fatalf("unexpected token count: %d", len(toks))
	}
	if toks[0].Kind != token.Keyword || toks[0].Text != "return" {
		t.Fatalf("expected first token to be return, got %+v", toks[0])
	}
	if toks[1].Kind != token.IntLit || toks[1].Text != "0" {
		t.Fatalf("expected second token to be 0, got %+v", toks[1])
	}
}

func TestLex_CommentDoesNotBreakContinuation(t *testing.T) {
	src := "return + //comment\n0\n"
	toks, err := lexer.Lex("test.lin", src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// There must be no StmtSep inserted between '+' and '0'.
	for i := 0; i+2 < len(toks); i++ {
		if toks[i].Kind == token.Operator && toks[i].Text == "+" {
			if toks[i+1].Kind == token.StmtSep {
				t.Fatalf("unexpected StmtSep after '+': %+v", toks[i+1])
			}
			break
		}
	}
}

func TestLex_IfContinuesAcrossNewline_SpecB(t *testing.T) {
	src := "if\n{\n}\n"
	toks, err := lexer.Lex("test.lin", src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i := 0; i+1 < len(toks); i++ {
		if toks[i].Kind == token.Keyword && toks[i].Text == "if" {
			if toks[i+1].Kind == token.StmtSep {
				t.Fatalf("unexpected StmtSep after if: %+v", toks)
			}
			return
		}
	}
	t.Fatalf("expected if token in: %+v", toks)
}

func TestLex_OperatorContinuesAcrossNewline_SpecB(t *testing.T) {
	src := "1+\n2\n"
	toks, err := lexer.Lex("test.lin", src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i := 0; i+2 < len(toks); i++ {
		if toks[i].Kind == token.Operator && toks[i].Text == "+" {
			if toks[i+1].Kind == token.StmtSep {
				t.Fatalf("unexpected StmtSep after +: %+v", toks[i+1])
			}
			break
		}
	}
}

func TestLex_KeywordContinuation_ElsePackageImport(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"else_brace", "else\n{\n}\n"},
		{"package_main", "package\nmain\n"},
		{"import_string", "import\n\"std/io\"\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			toks, err := lexer.Lex("test.lin", tc.src)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Ensure no StmtSep immediately after the keyword.
			for i := 0; i+1 < len(toks); i++ {
				if toks[i].Kind == token.Keyword && (toks[i].Text == "else" || toks[i].Text == "package" || toks[i].Text == "import") {
					if toks[i+1].Kind == token.StmtSep {
						t.Fatalf("unexpected StmtSep after %q", toks[i].Text)
					}
					return
				}
			}
			t.Fatalf("expected to find keyword token in: %+v", toks)
		})
	}
}

