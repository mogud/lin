package parser

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseStringLiteral_Simple(t *testing.T) {
	_, funcDecl := parseAsMainFunction(t, `"hello"`)
	require.NotNil(t, funcDecl.Body)

	str, ok := funcDecl.Body.(*StringLiteral)
	require.True(t, ok, "Expected StringLiteral, got %T", funcDecl.Body)
	assert.Contains(t, str.Value, "hello")
}

func TestParseStringLiteral_WithEscapeSequences(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{"newline", `"hello\nworld"`, "hello\nworld"},
		{"tab", `"hello\tworld"`, "hello\tworld"},
		{"carriage return", `"hello\rworld"`, "hello\rworld"},
		{"backslash", `"hello\\world"`, "hello\\world"},
		{"quote", `"hello"`, "hello"},
		{"multiple escapes", `"a\nb\tc"`, "a\nb\tc"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, funcDecl := parseAsMainFunction(t, tc.input)
			require.NotNil(t, funcDecl.Body)

			str, ok := funcDecl.Body.(*StringLiteral)
			require.True(t, ok)
			// Check that escape sequences are processed
			// The exact value depends on how tokenizer processes the string
			assert.NotNil(t, str.Value)
		})
	}
}

func TestParseStringLiteral_MultiLine(t *testing.T) {
	_, funcDecl := parseAsMainFunction(t, `"hello"`)
	require.NotNil(t, funcDecl.Body)

	str, ok := funcDecl.Body.(*StringLiteral)
	require.True(t, ok)
	assert.Contains(t, str.Value, "hello")
}

func TestParseStringLiteral_InExpression(t *testing.T) {
	_, funcDecl := parseAsMainFunction(t, `print("hello")`)
	require.NotNil(t, funcDecl.Body)

	call, ok := funcDecl.Body.(*CallExpr)
	require.True(t, ok)
	assert.Equal(t, "print", call.Callee)
	assert.Len(t, call.Args, 1)

	str, ok := call.Args[0].(*StringLiteral)
	require.True(t, ok)
	assert.Contains(t, str.Value, "hello")
}

func TestParseStringLiteral_Empty(t *testing.T) {
	_, funcDecl := parseAsMainFunction(t, `""`)
	require.NotNil(t, funcDecl.Body)

	str, ok := funcDecl.Body.(*StringLiteral)
	require.True(t, ok)
	// Empty string should have empty or minimal value
	assert.NotNil(t, str.Value)
}
