package token

import (
	"fmt"

	"lin/internal/diag"
)

// Kind identifies the lexical category of a Token.
type Kind uint8

const (
	EOF Kind = iota
	StmtSep
	Ident
	Keyword
	IntLit
	FloatLit
	StringLit
	CharLit
	BoolLit
	Operator
	Punct
)

func (k Kind) String() string {
	switch k {
	case EOF:
		return "EOF"
	case StmtSep:
		return "StmtSep"
	case Ident:
		return "Ident"
	case Keyword:
		return "Keyword"
	case IntLit:
		return "IntLit"
	case FloatLit:
		return "FloatLit"
	case StringLit:
		return "StringLit"
	case CharLit:
		return "CharLit"
	case BoolLit:
		return "BoolLit"
	case Operator:
		return "Operator"
	case Punct:
		return "Punct"
	default:
		return fmt.Sprintf("Kind(%d)", k)
	}
}

// Token is one lexical unit produced by the lexer.
type Token struct {
	Kind    Kind
	Text    string
	Value   string // Decoded value for string/char literals, or numeric digits without suffix.
	Suffix  string // Optional numeric type suffix (e.g. "i64", "u8", "f32").
	Span    diag.Span
}

func (t Token) String() string {
	if t.Text == "" {
		return t.Kind.String()
	}
	return fmt.Sprintf("%s(%q)", t.Kind.String(), t.Text)
}

var reservedKeywords = map[string]struct{}{
	"if":       {},
	"else":     {},
	"for":      {},
	"in":       {},
	"match":    {},
	"func":     {},
	"return":   {},
	"break":    {},
	"continue": {},
	"defer":    {},
	"let":      {},
	"var":      {},
	"const":    {},
	"struct":   {},
	"enum":     {},
	"trait":    {},
	"impl":     {},
	"import":   {},
	"pub":      {},
	"package":  {},
	"self":     {},
}

var contextualKeywords = map[string]struct{}{
	"where": {},
	"with":  {},
	"dyn":   {},
	"as":    {},
}

// IsKeyword reports whether s is a reserved Lin keyword.
func IsKeyword(s string) bool {
	_, ok := reservedKeywords[s]
	return ok
}

// IsContextualKeyword reports whether s has grammar meaning only in specific positions.
func IsContextualKeyword(s string) bool {
	_, ok := contextualKeywords[s]
	return ok
}
