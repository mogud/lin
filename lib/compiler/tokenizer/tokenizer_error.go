package tokenizer

import "fmt"

type IError interface {
	Error() error
}

var _ IError = (*baseError)(nil)

type baseError struct {
	filePath string
	line     int
	column   int
}

func (ss *baseError) BuildError(format string, args ...any) error {
	return fmt.Errorf("tokenizer error, %s(%d:%d): %s", ss.filePath, ss.line, ss.column, fmt.Sprintf(format, args...))
}

func (ss *baseError) Error() error {
	return ss.BuildError("Unknown")
}

type eUnexpectedCharacter struct {
	*baseError

	expected string
	got      string
}

func (ss *eUnexpectedCharacter) Error() error {
	return ss.BuildError("unexpected character, '%s' expected, got '%s'", ss.expected, ss.got)
}

func (ss *Tokenizer) errorUnexpectedCharacter(expected, got string) IError {
	return &eUnexpectedCharacter{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
		},
		expected: expected,
		got:      got,
	}
}

type eInvalidCharacter struct {
	*baseError

	char string
}

func (ss *eInvalidCharacter) Error() error {
	return ss.BuildError("invalid character '%s'", ss.char)
}

func (ss *Tokenizer) errorInvalidCharacter(char string) IError {
	return &eInvalidCharacter{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
		},
		char: char,
	}
}

type eUnexpectedEOF struct {
	*baseError

	expected string
}

func (ss *eUnexpectedEOF) Error() error {
	return ss.BuildError("unexpected EOF, '%s' expected", ss.expected)
}

func (ss *Tokenizer) errorUnexpectedEOF(expected string) IError {
	return &eUnexpectedEOF{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
		},
		expected: expected,
	}
}

type eUnexpectedNewLine struct {
	*baseError

	expected string
}

func (ss *eUnexpectedNewLine) Error() error {
	return ss.BuildError("unexpected new line, '%s' expected", ss.expected)
}

func (ss *Tokenizer) errorUnexpectedNewLine(expected string) IError {
	return &eUnexpectedNewLine{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
		},
		expected: expected,
	}
}

type eFileFormat struct {
	*baseError
}

func (ss *eFileFormat) Error() error {
	return ss.BuildError("unexpected character, invalid file format")
}

func (ss *Tokenizer) errorFileFormat() IError {
	return &eFileFormat{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
		},
	}
}

type eInvalidEscapeCharacter struct {
	*baseError

	char string
}

func (ss *eInvalidEscapeCharacter) Error() error {
	return ss.BuildError("invalid escape character '%s'", ss.char)
}

func (ss *Tokenizer) errorInvalidEscapeCharacter(char string) IError {
	return &eInvalidEscapeCharacter{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
		},
		char: char,
	}
}

type eInvalidUnicodeEscapeFormat struct {
	*baseError

	char string
}

func (ss *eInvalidUnicodeEscapeFormat) Error() error {
	return ss.BuildError("invalid unicode escape format, unexpected character '%s'", ss.char)
}

func (ss *Tokenizer) errorInvalidUnicodeEscapeFormat(char string) IError {
	return &eInvalidUnicodeEscapeFormat{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
		},
		char: char,
	}
}

type eInvalidUnicodePoint struct {
	*baseError

	hex string
}

func (ss *eInvalidUnicodePoint) Error() error {
	return ss.BuildError("invalid unicode point %s", ss.hex)
}

func (ss *Tokenizer) errorInvalidUnicodePoint(hex string) IError {
	return &eInvalidUnicodePoint{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
		},
		hex: hex,
	}
}
