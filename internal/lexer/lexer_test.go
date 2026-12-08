package lexer

import (
	"strings"
	"testing"

	"lin/internal/source"
	"lin/internal/token"
)

func TestLexBasicTokensAndKeywords(t *testing.T) {
	src := `
@Test
pub func Add(a: I64, b: I64) -> I64 {
	let x = a + b
	defer Cleanup()
	return x
}
`
	file := source.NewFile("main.lin", src)
	toks, diags := Lex(file)
	if diags.HasErrors() {
		t.Fatalf("unexpected diagnostics: %s", diags.Error())
	}

	type want struct {
		kind token.Kind
		text string
	}
	expected := []want{
		{token.Punct, "@"},
		{token.Ident, "Test"},
		{token.StmtSep, "\n"},
		{token.Keyword, "pub"},
		{token.Keyword, "func"},
		{token.Ident, "Add"},
		{token.Punct, "("},
		{token.Ident, "a"},
		{token.Punct, ":"},
		{token.Ident, "I64"},
		{token.Punct, ","},
		{token.Ident, "b"},
		{token.Punct, ":"},
		{token.Ident, "I64"},
		{token.Punct, ")"},
		{token.Operator, "->"},
		{token.Ident, "I64"},
		{token.Punct, "{"},
		{token.Keyword, "let"},
		{token.Ident, "x"},
		{token.Operator, "="},
		{token.Ident, "a"},
		{token.Operator, "+"},
		{token.Ident, "b"},
		{token.StmtSep, "\n"},
		{token.Keyword, "defer"},
		{token.Ident, "Cleanup"},
		{token.Punct, "("},
		{token.Punct, ")"},
		{token.StmtSep, "\n"},
		{token.Keyword, "return"},
		{token.Ident, "x"},
		{token.StmtSep, "\n"},
		{token.Punct, "}"},
		{token.StmtSep, "\n"},
		{token.EOF, ""},
	}
	if len(toks) != len(expected) {
		t.Fatalf("got %d tokens, want %d: %v", len(toks), len(expected), toks)
	}
	for i, w := range expected {
		if toks[i].Kind != w.kind || toks[i].Text != w.text {
			t.Fatalf("tok[%d] = %v, want %v(%q)", i, toks[i], w.kind, w.text)
		}
	}
}

func TestLexRetiredKeywordsAreOrdinaryIdentifiers(t *testing.T) {
	// Retired ownership/CTFE keywords must stay ordinary identifiers.
	src := "own co share weak alloc once move escape from with where dyn"
	toks, diags := Lex(source.NewFile("ids.lin", src))
	if diags.HasErrors() {
		t.Fatalf("unexpected diagnostics: %s", diags.Error())
	}
	for i := 0; i < len(toks)-1; i++ {
		if toks[i].Kind != token.Ident {
			t.Fatalf("token %q got kind %v, want Ident", toks[i].Text, toks[i].Kind)
		}
	}
}

func TestLexNumbersStringsCharsAndComments(t *testing.T) {
	src := `
// line comment
/* outer /* nested */ comment */
let a = 1_000i64
let b = 0xFFu8
let c = 3.14f64
let d = 1..=10
let s = "hello\n\u{4E2D}"
let r = #"raw "quote" \n"#
let ch = 'x'
let ok = true
`
	toks, diags := Lex(source.NewFile("lits.lin", src))
	if diags.HasErrors() {
		t.Fatalf("unexpected diagnostics: %s", diags.Error())
	}

	found := map[string]token.Token{}
	for i := 0; i < len(toks); i++ {
		if toks[i].Kind == token.Keyword && toks[i].Text == "let" && i+3 < len(toks) {
			found[toks[i+1].Text] = toks[i+3]
		}
	}

	if got := found["a"]; got.Kind != token.IntLit || got.Value != "1000" || got.Suffix != "i64" {
		t.Fatalf("a = %#v", got)
	}
	if got := found["b"]; got.Kind != token.IntLit || got.Value != "0xFF" || got.Suffix != "u8" {
		t.Fatalf("b = %#v", got)
	}
	if got := found["c"]; got.Kind != token.FloatLit || got.Value != "3.14" || got.Suffix != "f64" {
		t.Fatalf("c = %#v", got)
	}
	if got := found["s"]; got.Kind != token.StringLit || got.Value != "hello\n中" {
		t.Fatalf("s = %#v", got)
	}
	if got := found["r"]; got.Kind != token.StringLit || got.Value != `raw "quote" \n` {
		t.Fatalf("r = %#v", got)
	}
	if got := found["ch"]; got.Kind != token.CharLit || got.Value != "x" {
		t.Fatalf("ch = %#v", got)
	}
	if got := found["ok"]; got.Kind != token.BoolLit || got.Value != "true" {
		t.Fatalf("ok = %#v", got)
	}
}

func TestLexDiagnostics(t *testing.T) {
	cases := []struct {
		name string
		src  string
		code string
	}{
		{"unterminated string", `let s = "abc`, "LEX004"},
		{"unterminated block comment", `/* open`, "LEX002"},
		{"bad escape", `let s = "\q"`, "LEX006"},
		{"bad suffix", `let x = 42foo`, "LEX003"},
		{"unknown char", "let x = $", "LEX001"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, diags := Lex(source.NewFile("bad.lin", tc.src))
			if !diags.HasErrors() {
				t.Fatalf("expected error %s, got none", tc.code)
			}
			if !strings.Contains(diags.Error(), tc.code) {
				t.Fatalf("got %q, want code %s", diags.Error(), tc.code)
			}
		})
	}
}
