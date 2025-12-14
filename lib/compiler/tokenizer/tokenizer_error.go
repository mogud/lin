package tokenizer

import (
	"fmt"

	"github.com/mogud/lin/lib/compiler/common"
)

// IError represents a tokenizer error with location information.
// It implements the standard error interface.
type IError interface {
	error
	// Location returns the location where the error occurred.
	Location() *common.Location
	// Message returns the error message without location information.
	Message() string
}

var _ IError = (*baseError)(nil)

type baseError struct {
	filePath string
	line     int
	column   int
	offset   int
}

// Error implements the error interface.
// Returns a formatted error message with location information.
// This method calls Message() to get the error message, which should be overridden by specific error types.
func (ss *baseError) Error() string {
	return fmt.Sprintf("tokenizer error, %s(%d:%d): %s", ss.filePath, ss.line, ss.column, ss.Message())
}

func (ss *baseError) Location() *common.Location {
	return &common.Location{
		Offset: ss.offset,
		Line:   ss.line,
		Column: ss.column,
		Length: 1,
	}
}

func (ss *baseError) Message() string {
	return "Unknown error"
}

type eUnexpectedCharacter struct {
	*baseError

	expected string
	got      string
}

func (ss *eUnexpectedCharacter) Error() string {
	return fmt.Sprintf("tokenizer error, %s(%d:%d): %s", ss.filePath, ss.line, ss.column, ss.Message())
}

func (ss *eUnexpectedCharacter) Message() string {
	return fmt.Sprintf("unexpected character, '%s' expected, got '%s'", ss.expected, ss.got)
}

func (ss *Tokenizer) errorUnexpectedCharacter(expected, got string) IError {
	return &eUnexpectedCharacter{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
			offset:   ss.offset,
		},
		expected: expected,
		got:      got,
	}
}

type eInvalidCharacter struct {
	*baseError

	char string
}

func (ss *eInvalidCharacter) Error() string {
	return fmt.Sprintf("tokenizer error, %s(%d:%d): %s", ss.filePath, ss.line, ss.column, ss.Message())
}

func (ss *eInvalidCharacter) Message() string {
	return fmt.Sprintf("invalid character '%s'", ss.char)
}

func (ss *Tokenizer) errorInvalidCharacter(char string) IError {
	return &eInvalidCharacter{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
			offset:   ss.offset,
		},
		char: char,
	}
}

type eUnexpectedEOF struct {
	*baseError

	expected string
}

func (ss *eUnexpectedEOF) Error() string {
	return fmt.Sprintf("tokenizer error, %s(%d:%d): %s", ss.filePath, ss.line, ss.column, ss.Message())
}

func (ss *eUnexpectedEOF) Message() string {
	return fmt.Sprintf("unexpected EOF, '%s' expected", ss.expected)
}

func (ss *Tokenizer) errorUnexpectedEOF(expected string) IError {
	return &eUnexpectedEOF{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
			offset:   ss.offset,
		},
		expected: expected,
	}
}

type eUnexpectedNewLine struct {
	*baseError

	expected string
}

func (ss *eUnexpectedNewLine) Error() string {
	return fmt.Sprintf("tokenizer error, %s(%d:%d): %s", ss.filePath, ss.line, ss.column, ss.Message())
}

func (ss *eUnexpectedNewLine) Message() string {
	return fmt.Sprintf("unexpected new line, '%s' expected", ss.expected)
}

func (ss *Tokenizer) errorUnexpectedNewLine(expected string) IError {
	return &eUnexpectedNewLine{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
			offset:   ss.offset,
		},
		expected: expected,
	}
}

type eFileFormat struct {
	*baseError
}

func (ss *eFileFormat) Error() string {
	return fmt.Sprintf("tokenizer error, %s(%d:%d): %s", ss.filePath, ss.line, ss.column, ss.Message())
}

func (ss *eFileFormat) Message() string {
	return "unexpected character, invalid file format"
}

func (ss *Tokenizer) errorFileFormat() IError {
	return &eFileFormat{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
			offset:   ss.offset,
		},
	}
}

type eInvalidEscapeCharacter struct {
	*baseError

	char string
}

func (ss *eInvalidEscapeCharacter) Error() string {
	return fmt.Sprintf("tokenizer error, %s(%d:%d): %s", ss.filePath, ss.line, ss.column, ss.Message())
}

func (ss *eInvalidEscapeCharacter) Message() string {
	return fmt.Sprintf("invalid escape character '%s'", ss.char)
}

func (ss *Tokenizer) errorInvalidEscapeCharacter(char string) IError {
	return &eInvalidEscapeCharacter{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
			offset:   ss.offset,
		},
		char: char,
	}
}

type eInvalidUnicodeEscapeFormat struct {
	*baseError

	char string
}

func (ss *eInvalidUnicodeEscapeFormat) Error() string {
	return fmt.Sprintf("tokenizer error, %s(%d:%d): %s", ss.filePath, ss.line, ss.column, ss.Message())
}

func (ss *eInvalidUnicodeEscapeFormat) Message() string {
	return fmt.Sprintf("invalid unicode escape format, unexpected character '%s'", ss.char)
}

func (ss *Tokenizer) errorInvalidUnicodeEscapeFormat(char string) IError {
	return &eInvalidUnicodeEscapeFormat{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
			offset:   ss.offset,
		},
		char: char,
	}
}

type eInvalidUnicodePoint struct {
	*baseError

	hex string
}

func (ss *eInvalidUnicodePoint) Error() string {
	return fmt.Sprintf("tokenizer error, %s(%d:%d): %s", ss.filePath, ss.line, ss.column, ss.Message())
}

func (ss *eInvalidUnicodePoint) Message() string {
	return fmt.Sprintf("invalid unicode point %s", ss.hex)
}

func (ss *Tokenizer) errorInvalidUnicodePoint(hex string) IError {
	return &eInvalidUnicodePoint{
		baseError: &baseError{
			filePath: ss.filePath,
			line:     ss.line,
			column:   ss.column,
			offset:   ss.offset,
		},
		hex: hex,
	}
}
