package tokenizer_test

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/mogud/lin/lib/compiler/token"
	"github.com/mogud/lin/lib/compiler/tokenizer"
	"testing"
)

func TestTokenizerSlice(t *testing.T) {
	tkn := tokenizer.NewTokenizer("", []byte("0123456789"))
	assert.Equal(t, []byte{}, tkn.Slice(0, 0))
	assert.Equal(t, []byte{}, tkn.Slice(9, 9))
	assert.Equal(t, []byte{}, tkn.Slice(10, 10))
	assert.Equal(t, []byte{'0'}, tkn.Slice(0, 1))
	assert.Equal(t, []byte{'9'}, tkn.Slice(9, 10))
	assert.Equal(t, []byte{'0', '1', '2'}, tkn.Slice(0, 3))
	assert.Equal(t, []byte{'3', '4', '5'}, tkn.Slice(3, 6))
}

func TestTokenizerWithEmptyInput(t *testing.T) {
	var tkn *tokenizer.Tokenizer
	var tk *token.Token
	var err tokenizer.IError

	tkn = tokenizer.NewTokenizer("", []byte{})

	tk, err = tkn.Peek(-1)
	assert.Nil(t, tk)
	assert.Nil(t, err)

	tk, err = tkn.Peek(0)
	assert.Nil(t, tk)
	assert.Nil(t, err)

	tk, err = tkn.Peek(1)
	assert.Nil(t, tk)
	assert.Nil(t, err)

	tk, err = tkn.Peek(10)
	assert.Nil(t, tk)
	assert.Nil(t, err)

	err = tkn.Consume(-1)
	assert.Nil(t, err)

	tk, err = tkn.Peek(0)
	assert.Nil(t, tk)
	assert.Nil(t, err)

	err = tkn.Consume(0)
	assert.Nil(t, err)

	tk, err = tkn.Peek(0)
	assert.Nil(t, tk)
	assert.Nil(t, err)

	err = tkn.Consume(1)
	assert.Nil(t, err)

	tk, err = tkn.Peek(0)
	assert.Nil(t, tk)
	assert.Nil(t, err)

	err = tkn.Consume(10)
	assert.Nil(t, err)

	tk, err = tkn.Peek(0)
	assert.Nil(t, tk)
	assert.Nil(t, err)
}

func TestTokenizerWithComments(t *testing.T) {
	var tkn *tokenizer.Tokenizer
	var tk *token.Token
	var err tokenizer.IError

	tkn = tokenizer.NewTokenizer("", []byte(`
 // hello 中文 /**/

/**
//world
/* ok*** */**/

//!doc
///!not doc
/*!*/
`))

	tk, err = tkn.Peek(0)
	checkComments(t, tkn, tk, err, 2, 2, "// hello 中文 /**/", false, false, 2)

	tk, err = tkn.Peek(1)
	checkComments(t, tkn, tk, err, 4, 1, `/**
//world
/* ok*** */**/`, false, true, 3)

	tkn.Consume(1)
	tk, err = tkn.Peek(0)
	checkComments(t, tkn, tk, err, 4, 1, `/**
//world
/* ok*** */**/`, false, true, 3)

	tk, err = tkn.Peek(1)
	checkComments(t, tkn, tk, err, 8, 1, "//!doc", true, false, 3)

	tk, err = tkn.Peek(2)
	checkComments(t, tkn, tk, err, 9, 1, "///!not doc", false, false, 2)

	tk, err = tkn.Peek(3)
	checkComments(t, tkn, tk, err, 10, 1, "/*!*/", true, true, 3)
}

func checkComments(t *testing.T, tkn *tokenizer.Tokenizer, tk *token.Token, err tokenizer.IError, line, column int, str string, doc, multiline bool, start int) {
	assert.Nil(t, err)
	assert.NotNil(t, tk)
	assert.Equal(t, token.TypeComment, tk.TokenType())
	assert.Equal(t, line, tk.Pos().Line)
	assert.Equal(t, column, tk.Pos().Column)
	assert.Equal(t, str, tkn.String(tk))
	if doc {
		assert.True(t, tk.IsDocumentComment())
	} else {
		assert.False(t, tk.IsDocumentComment())
	}
	if multiline {
		assert.True(t, tk.IsMultilineComment())
	} else {
		assert.False(t, tk.IsMultilineComment())
	}
	assert.Equal(t, start, tk.StartOffset())
}

func TestTokenizerWithSigns(t *testing.T) {
	var tkn *tokenizer.Tokenizer
	var tk *token.Token
	var err tokenizer.IError

	tkn = tokenizer.NewTokenizer("", []byte(`#{,;/*ha*/)[}:](`))
	tk, err = tkn.Peek(0)
	checkSigns(t, tk, err, token.SignTypePragma)

	tk, err = tkn.Peek(1)
	checkSigns(t, tk, err, token.SignTypeLeftBrace)

	tk, err = tkn.Peek(2)
	checkSigns(t, tk, err, token.SignTypeComma)

	tk, err = tkn.Peek(3)
	checkSigns(t, tk, err, token.SignTypeSemicolon)

	tk, err = tkn.Peek(4)
	require.Nil(t, err)
	require.NotNil(t, tk)
	assert.Equal(t, "/*ha*/", tkn.String(tk))

	tk, err = tkn.Peek(5)
	checkSigns(t, tk, err, token.SignTypeRightParen)

	tk, err = tkn.Peek(6)
	checkSigns(t, tk, err, token.SignTypeLeftBracket)

	tk, err = tkn.Peek(7)
	checkSigns(t, tk, err, token.SignTypeRightBrace)

	tk, err = tkn.Peek(8)
	checkSigns(t, tk, err, token.SignTypeColon)

	tk, err = tkn.Peek(9)
	checkSigns(t, tk, err, token.SignTypeRightBracket)

	tk, err = tkn.Peek(10)
	checkSigns(t, tk, err, token.SignTypeLeftParen)

}

func checkSigns(t *testing.T, tk *token.Token, err tokenizer.IError, ty token.SignType) {
	require.Nil(t, err)
	require.NotNil(t, tk)
	assert.Equal(t, ty, tk.SignType())
}

func TestTokenizerWithCharacters(t *testing.T) {
	checkInvalidCharacters(t, []byte(`\u{110000}`))
	checkInvalidCharacters(t, []byte(`\u{D800}`))
	checkInvalidCharacters(t, []byte(`\u{DFFF}`))

	var tkn *tokenizer.Tokenizer
	var tk *token.Token
	var err tokenizer.IError

	tkn = tokenizer.NewTokenizer("", []byte(`
'a''\0''好'' '
'\t''\\''\r''\n''\'''"'
'\u{2B}''\u{597D}''\u{10FfFF}''\u{d7FF}''\u{E000}'
`))
	tk, err = tkn.Peek(0)
	checkCharacter(t, tk, err, 'a')

	tk, err = tkn.Peek(1)
	checkCharacter(t, tk, err, 0)

	tk, err = tkn.Peek(2)
	checkCharacter(t, tk, err, '好')

	tk, err = tkn.Peek(3)
	checkCharacter(t, tk, err, ' ')

	tk, err = tkn.Peek(4)
	checkCharacter(t, tk, err, '\t')

	tk, err = tkn.Peek(5)
	checkCharacter(t, tk, err, '\\')

	tk, err = tkn.Peek(6)
	checkCharacter(t, tk, err, '\r')

	tk, err = tkn.Peek(7)
	checkCharacter(t, tk, err, '\n')

	tk, err = tkn.Peek(8)
	checkCharacter(t, tk, err, '\'')

	tk, err = tkn.Peek(9)
	checkCharacter(t, tk, err, '"')

	tk, err = tkn.Peek(10)
	checkCharacter(t, tk, err, 0x2B)

	tk, err = tkn.Peek(11)
	checkCharacter(t, tk, err, 0x597D)

	tk, err = tkn.Peek(12)
	checkCharacter(t, tk, err, 0x10FFFF)

	tk, err = tkn.Peek(13)
	checkCharacter(t, tk, err, 0xD7FF)

	tk, err = tkn.Peek(14)
	checkCharacter(t, tk, err, 0xE000)
}

func checkCharacter(t *testing.T, tk *token.Token, err tokenizer.IError, c rune) {
	require.Nil(t, err)
	require.NotNil(t, tk)
	assert.Equal(t, c, tk.Character())
}

func checkInvalidCharacters(t *testing.T, bytes []byte) {
	tkn := tokenizer.NewTokenizer("", bytes)
	_, err := tkn.Peek(0)
	assert.NotNil(t, err)
}

func TestTokenizerWithIdentifiersAndOperators(t *testing.T) {
	var tkn *tokenizer.Tokenizer
	var tk *token.Token
	var err tokenizer.IError
	tkn = tokenizer.NewTokenizer("", []byte(`a+b'*/f4_7~&*(.^%!zjf''''||.`))
	tk, err = tkn.Peek(0)
	checkTokenContent(t, tkn, tk, err, "a")
	tk, err = tkn.Peek(1)
	checkTokenContent(t, tkn, tk, err, "+")
	tk, err = tkn.Peek(2)
	checkTokenContent(t, tkn, tk, err, "b'")
	tk, err = tkn.Peek(3)
	checkTokenContent(t, tkn, tk, err, "*/")
	tk, err = tkn.Peek(4)
	checkTokenContent(t, tkn, tk, err, "f4_7")
	tk, err = tkn.Peek(5)
	checkTokenContent(t, tkn, tk, err, "~&*")
	tk, err = tkn.Peek(6)
	checkSigns(t, tk, err, token.SignTypeLeftParen)
	tk, err = tkn.Peek(7)
	checkTokenContent(t, tkn, tk, err, ".^%!")
	tk, err = tkn.Peek(8)
	checkTokenContent(t, tkn, tk, err, "zjf''''")
	tk, err = tkn.Peek(9)
	checkTokenContent(t, tkn, tk, err, "||")
	tk, err = tkn.Peek(10)
	checkTokenContent(t, tkn, tk, err, ".")
}

func checkTokenContent(t *testing.T, tkn *tokenizer.Tokenizer, tk *token.Token, err tokenizer.IError, str string) {
	require.Nil(t, err)
	require.NotNil(t, tk)
	assert.Equal(t, str, tkn.String(tk))
}

func TestTokenizerWithNumbers(t *testing.T) {
	var tkn *tokenizer.Tokenizer
	var tk *token.Token
	var err tokenizer.IError
	tkn = tokenizer.NewTokenizer("", []byte(`
1 0 0x1f 0b101 0o743
+1 -1 +0 -0b0 +0x45 -0o77
0x45e45 +0b11p-34 0o32e-7
0u666 -35i778 0o32e-7f45
0o32un 0032in
`))

	tk, err = tkn.Peek(0)
	checkTokenContent(t, tkn, tk, err, "1")

	tk, err = tkn.Peek(1)
	checkTokenContent(t, tkn, tk, err, "0")

	tk, err = tkn.Peek(2)
	checkTokenContent(t, tkn, tk, err, "0x1f")

	tk, err = tkn.Peek(3)
	checkTokenContent(t, tkn, tk, err, "0b101")

	tk, err = tkn.Peek(4)
	checkTokenContent(t, tkn, tk, err, "0o743")

	tk, err = tkn.Peek(5)
	checkTokenContent(t, tkn, tk, err, "+1")

	tk, err = tkn.Peek(6)
	checkTokenContent(t, tkn, tk, err, "-1")

	tk, err = tkn.Peek(7)
	checkTokenContent(t, tkn, tk, err, "+0")

	tk, err = tkn.Peek(8)
	checkTokenContent(t, tkn, tk, err, "-0b0")

	tk, err = tkn.Peek(9)
	checkTokenContent(t, tkn, tk, err, "+0x45")

	tk, err = tkn.Peek(10)
	checkTokenContent(t, tkn, tk, err, "-0o77")

	tk, err = tkn.Peek(11)
	checkTokenContent(t, tkn, tk, err, "0x45e45")

	tk, err = tkn.Peek(12)
	checkTokenContent(t, tkn, tk, err, "+0b11p-34")

	tk, err = tkn.Peek(13)
	checkTokenContent(t, tkn, tk, err, "0o32e-7")

	tk, err = tkn.Peek(14)
	checkTokenContent(t, tkn, tk, err, "0u666")

	tk, err = tkn.Peek(15)
	checkTokenContent(t, tkn, tk, err, "-35i778")

	tk, err = tkn.Peek(16)
	checkTokenContent(t, tkn, tk, err, "0o32e-7f45")

	tk, err = tkn.Peek(17)
	checkTokenContent(t, tkn, tk, err, "0o32un")

	tk, err = tkn.Peek(18)
	checkTokenContent(t, tkn, tk, err, "0032in")
}

func TestTokenizerWithSingleLineStrings(t *testing.T) {
	var tkn *tokenizer.Tokenizer
	var tk *token.Token
	var err tokenizer.IError
	tkn = tokenizer.NewTokenizer("", []byte(`
\\ hello world
  \\\rfine
\\# \\r ok
\\## \\\n \n \tok
`))

	tk, err = tkn.Peek(0)
	checkTokenContent(t, tkn, tk, err, `\\ hello world`)
	assert.Equal(t, 0, len(tk.Escapes()))

	tk, err = tkn.Peek(1)
	checkTokenContent(t, tkn, tk, err, `\\\rfine`)
	assert.Equal(t, 1, len(tk.Escapes()))

	tk, err = tkn.Peek(2)
	checkTokenContent(t, tkn, tk, err, `\\# \\r ok`)
	assert.Equal(t, 1, len(tk.Escapes()))

	tk, err = tkn.Peek(3)
	checkTokenContent(t, tkn, tk, err, `\\## \\\n \n \tok`)
	assert.Equal(t, 1, len(tk.Escapes()))
}

func TestTokenizerWithMultiLineStrings(t *testing.T) {
	var tkn *tokenizer.Tokenizer
	var tk *token.Token
	var err tokenizer.IError
	tkn = tokenizer.NewTokenizer("", []byte(`
"" "!" "!#\r\n\\r" "!#[]" "#[]" "##\[]" "##\\\[]" "!##[[\\\n\n\n]]"
`))

	tk, err = tkn.Peek(0)
	checkTokenContent(t, tkn, tk, err, `""`)
	assert.Equal(t, 0, len(tk.Escapes()))
	assert.False(t, tk.Indent())

	tk, err = tkn.Peek(1)
	checkTokenContent(t, tkn, tk, err, `"!"`)
	assert.Equal(t, 0, len(tk.Escapes()))
	assert.True(t, tk.Indent())

	tk, err = tkn.Peek(2)
	checkTokenContent(t, tkn, tk, err, `"!#\r\n\\r"`)
	assert.Equal(t, 1, len(tk.Escapes()))
	assert.True(t, tk.Indent())

	tk, err = tkn.Peek(3)
	checkTokenContent(t, tkn, tk, err, `"!#[]"`)
	assert.Equal(t, 0, len(tk.Escapes()))
	assert.True(t, tk.Indent())

	tk, err = tkn.Peek(4)
	checkTokenContent(t, tkn, tk, err, `"#[]"`)
	assert.Equal(t, 0, len(tk.Escapes()))
	assert.False(t, tk.Indent())

	tk, err = tkn.Peek(5)
	checkTokenContent(t, tkn, tk, err, `"##\[]"`)
	assert.Equal(t, 0, len(tk.Escapes()))
	assert.False(t, tk.Indent())

	tk, err = tkn.Peek(6)
	checkTokenContent(t, tkn, tk, err, `"##\\\[]"`)
	assert.Equal(t, 1, len(tk.Escapes()))
	assert.False(t, tk.Indent())

	tk, err = tkn.Peek(7)
	checkTokenContent(t, tkn, tk, err, `"!##[[\\\n\n\n]]"`)
	assert.Equal(t, 1, len(tk.Escapes()))
	assert.True(t, tk.Indent())
}

func TestTokenizerLanguageLike(t *testing.T) {
	var tkn *tokenizer.Tokenizer
	var tk *token.Token
	var err tokenizer.IError
	tkn = tokenizer.NewTokenizer("", []byte(`
package my_pkg

import path/to/pkg

let main = fun(): Int {
	let a = [1,0b1101.1e10,-0x3.fp+42]
	let a' = a ∪ []
	return 0
}
`))
	type pair struct {
		ty    token.Type
		value string
	}

	tkTypes := []pair{
		{token.TypeIdentifier, "package"},
		{token.TypeIdentifier, "my_pkg"},
		{token.TypeIdentifier, "import"},
		{token.TypeIdentifier, "path"},
		{token.TypeOperator, "/"},
		{token.TypeIdentifier, "to"},
		{token.TypeOperator, "/"},
		{token.TypeIdentifier, "pkg"},
		{token.TypeIdentifier, "let"},
		{token.TypeIdentifier, "main"},
		{token.TypeOperator, "="},
		{token.TypeIdentifier, "fun"},
		{token.TypeSign, "("},
		{token.TypeSign, ")"},
		{token.TypeSign, ":"},
		{token.TypeIdentifier, "Int"},
		{token.TypeSign, "{"},
		{token.TypeIdentifier, "let"},
		{token.TypeIdentifier, "a"},
		{token.TypeOperator, "="},
		{token.TypeSign, "["},
		{token.TypeInteger, "1"},
		{token.TypeSign, ","},
		{token.TypeFloat, "0b1101.1e10"},
		{token.TypeSign, ","},
		{token.TypeFloat, "-0x3.fp+42"},
		{token.TypeSign, "]"},
		{token.TypeIdentifier, "let"},
		{token.TypeIdentifier, "a'"},
		{token.TypeOperator, "="},
		{token.TypeIdentifier, "a"},
		{token.TypeOperator, "∪"},
		{token.TypeSign, "["},
		{token.TypeSign, "]"},
		{token.TypeIdentifier, "return"},
		{token.TypeInteger, "0"},
		{token.TypeSign, "}"},
	}

	for i, v := range tkTypes {
		tk, err = tkn.Peek(i)
		assert.Nil(t, err)
		assert.Equal(t, v.ty, tk.TokenType())
		assert.Equal(t, v.value, tkn.String(tk))
	}
}
