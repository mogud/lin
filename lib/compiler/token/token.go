package token

import "github.com/mogud/lin/lib/compiler/common"

// !	逻辑非
// "	字符串-!非运算符!
// #	字符串转义、内插字符数量控制，作为定界符的一部分-!非运算符!
// $	特殊变量，如 lambda 中的 $0, $1-!非运算符!
// %	取余
// &	取地址；按位与；逻辑与
// '	字符-!非运算符!
// (	定界符；表达式优先级；函数定义；函数调用-!非运算符!
// )	配对(-!非运算符!
// *	指针；乘法；取负
// +	加法
// ,	分隔符；元素分割-!非运算符!
// -	减法；取负
// .	成员访问；运算符
// /	除法；注释
// :	分隔符；类型分割-!非运算符!
// ;	分隔符；表达式分割-!非运算符!
// <	小于；左移
// =	赋值；等于
// >	大于；右移；缩进字符串
// ?	可选运算
// @	宏-!非运算符!
// [	定界符；类型运算；编译器表达式-!非运算符!
// \	转义；字符串-!非运算符!
// ]	配对[-!非运算符!
// ^	异或
// _	标识符-!非运算符!
// `	原始标识符-!非运算符!
// {	定界符；代码块；lambda-!非运算符!
// |	按位或；逻辑或
// }	配对{-!非运算符!
// ~	按位取反

// 运算符包含：'!', '%', '&', '*', '+', '-', '/', '<', '=', '>', '?', '^', '|', '~'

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
