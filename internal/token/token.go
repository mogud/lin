package token

import "lin/internal/diag"

type Kind uint8

const (
	Identifier Kind = iota
	Keyword
	IntLit
	StringLit
	Operator
	Punct
	Newline
	EOF
)

func (k Kind) String() string {
	switch k {
	case Identifier:
		return "Identifier"
	case Keyword:
		return "Keyword"
	case IntLit:
		return "IntLit"
	case StringLit:
		return "StringLit"
	case Operator:
		return "Operator"
	case Punct:
		return "Punct"
	case Newline:
		return "Newline"
	case EOF:
		return "EOF"
	default:
		return "Kind(?)"
	}
}

type Token struct {
	Kind Kind
	Text string
	Span diag.Span
}

