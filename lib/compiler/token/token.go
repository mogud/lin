package token

import "github.com/mogud/lin/lib/compiler/common"

// !	logical NOT
// "	string - !not operator!
// #	string escape, interpolation character count control, as part of delimiter - !not operator!
// $	special variable, e.g., $0, $1 in lambda - !not operator!
// %	modulo
// &	address-of; bitwise AND; logical AND
// '	character - !not operator!
// (	delimiter; expression precedence; function definition; function call - !not operator!
// )	pairing ( - !not operator!
// *	pointer; multiplication; negation
// +	addition
// ,	separator; element division - !not operator!
// -	subtraction; negation
// .	member access; operator
// /	division; comment
// :	separator; type division - !not operator!
// ;	separator; expression division - !not operator!
// <	less than; left shift
// =	assignment; equality
// >	greater than; right shift; indented string
// ?	optional operation
// @	macro - !not operator!
// [	delimiter; type operation; compiler expression - !not operator!
// \	escape; string - !not operator!
// ]	pairing [ - !not operator!
// ^	XOR
// _	identifier - !not operator!
// `	raw identifier - !not operator!
// {	delimiter; code block; lambda - !not operator!
// |	bitwise OR; logical OR
// }	pairing { - !not operator!
// ~	bitwise NOT

// Operators include: '!', '%', '&', '*', '+', '-', '/', '<', '=', '>', '?', '^', '|', '~'

type Type uint8

const (
	TypeInvalid Type = iota
	TypeIdentifier
	TypeOperator
	TypeInteger
	TypeFloat
	TypeChar
	TypeString
	TypeComment
	TypeSign
)

type SignType uint8

const (
	SignTypeInvalid SignType = iota
	SignTypePragma
	SignTypeLeftParen
	SignTypeRightParen
	SignTypeComma
	SignTypeColon
	SignTypeSemicolon
	SignTypeLeftBracket
	SignTypeRightBracket
	SignTypeLeftBrace
	SignTypeRightBrace
)

func NewComment(loc *common.Location, multiline, document bool, start int) *Token {
	return &Token{
		ty:               TypeComment,
		loc:              loc,
		multilineComment: multiline,
		documentComment:  document,
		start:            start,
	}
}

func NewIdentifier(loc *common.Location, raw, keyword bool) *Token {
	return &Token{
		ty:                TypeIdentifier,
		loc:               loc,
		rawIdentifier:     raw,
		keywordIdentifier: keyword,
	}
}

func NewOperator(loc *common.Location) *Token {
	return &Token{
		ty:  TypeOperator,
		loc: loc,
	}
}

func NewSign(loc *common.Location, signType SignType) *Token {
	return &Token{
		ty:       TypeSign,
		loc:      loc,
		signType: signType,
	}
}

func NewChar(loc *common.Location, char rune) *Token {
	return &Token{
		ty:   TypeChar,
		loc:  loc,
		char: char,
	}
}

func NewString(loc *common.Location, multiline, indent bool, escapes []*Escape) *Token {
	return &Token{
		ty:              TypeString,
		loc:             loc,
		indentString:    indent,
		multilineString: multiline,
		escapes:         escapes,
	}
}

func NewInteger(loc *common.Location, bits int) *Token {
	return &Token{
		ty:   TypeInteger,
		loc:  loc,
		bits: bits,
	}
}

func NewFloat(loc *common.Location, bits int) *Token {
	return &Token{
		ty:   TypeFloat,
		loc:  loc,
		bits: bits,
	}
}

type Token struct {
	ty  Type
	loc *common.Location

	// char
	char rune

	// comment
	start            int
	multilineComment bool
	documentComment  bool

	// float, integer(-1 means unknown)
	bits int

	// identifier
	rawIdentifier     bool
	keywordIdentifier bool

	// sign
	signType SignType

	// string
	indentString    bool
	multilineString bool
	escapes         []*Escape
}

func (t *Token) TokenType() Type {
	return t.ty
}

func (t *Token) Pos() *common.Location {
	return t.loc
}

func (t *Token) Character() rune {
	return t.char
}

func (t *Token) IsMultilineComment() bool {
	return t.multilineComment
}

func (t *Token) IsDocumentComment() bool {
	return t.documentComment
}

func (t *Token) StartOffset() int {
	return t.start
}

func (t *Token) IsRawIdentifier() bool {
	return t.rawIdentifier
}

func (t *Token) IsKeywordIdentifier() bool {
	return t.keywordIdentifier
}

func (t *Token) SignType() SignType {
	return t.signType
}

func (t *Token) Indent() bool {
	return t.indentString
}

func (t *Token) IsMultiline() bool {
	return t.multilineString
}

func (t *Token) Escapes() []*Escape {
	return t.escapes
}

// Bits returns the bit size for integer or float tokens.
// Returns -1 if the bit size is unknown.
func (t *Token) Bits() int {
	return t.bits
}
