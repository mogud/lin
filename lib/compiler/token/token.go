package token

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

func NewComment(pos *Position, multiline, document bool, start int) *Token {
	return &Token{
		ty:               TypeComment,
		pos:              pos,
		multilineComment: multiline,
		documentComment:  document,
		start:            start,
	}
}

func NewIdentifier(pos *Position, raw, keyword bool) *Token {
	return &Token{
		ty:                TypeIdentifier,
		pos:               pos,
		rawIdentifier:     raw,
		keywordIdentifier: keyword,
	}
}

func NewOperator(pos *Position) *Token {
	return &Token{
		ty:  TypeOperator,
		pos: pos,
	}
}

func NewSign(pos *Position, signType SignType) *Token {
	return &Token{
		ty:       TypeSign,
		pos:      pos,
		signType: signType,
	}
}

func NewChar(pos *Position, char rune) *Token {
	return &Token{
		ty:   TypeChar,
		pos:  pos,
		char: char,
	}
}

func NewString(pos *Position, multiline, indent bool, escapes []*Escape) *Token {
	return &Token{
		ty:              TypeString,
		pos:             pos,
		indentString:    indent,
		multilineString: multiline,
		escapes:         escapes,
	}
}

func NewInteger(pos *Position, bits int) *Token {
	return &Token{
		ty:   TypeInteger,
		pos:  pos,
		bits: bits,
	}
}

func NewFloat(pos *Position, bits int) *Token {
	return &Token{
		ty:   TypeFloat,
		pos:  pos,
		bits: bits,
	}
}

type Token struct {
	ty  Type
	pos *Position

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

func (ss *Token) TokenType() Type {
	return ss.ty
}

func (ss *Token) Pos() *Position {
	return ss.pos
}

func (ss *Token) Character() rune {
	return ss.char
}

func (ss *Token) IsMultilineComment() bool {
	return ss.multilineComment
}

func (ss *Token) IsDocumentComment() bool {
	return ss.documentComment
}

func (ss *Token) StartOffset() int {
	return ss.start
}

func (ss *Token) IsRawIdentifier() bool {
	return ss.rawIdentifier
}

func (ss *Token) IsKeywordIdentifier() bool {
	return ss.keywordIdentifier
}

func (ss *Token) SignType() SignType {
	return ss.signType
}

func (ss *Token) Indent() bool {
	return ss.indentString
}

func (ss *Token) IsMultiline() bool {
	return ss.multilineString
}

func (ss *Token) Escapes() []*Escape {
	return ss.escapes
}
