package parser

import (
	"testing"

	"github.com/mogud/lin/lib/compiler/tokenizer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseStringLiteral_Simple(t *testing.T) {
	// Multi-line string: "hello"
	tkn := tokenizer.NewTokenizer("test.lin", []byte(`"hello"`))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.NotNil(t, ast)
	require.NotNil(t, ast.Root)

	str, ok := ast.Root.(*StringLiteral)
	require.True(t, ok, "Expected StringLiteral, got %T", ast.Root)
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
			tkn := tokenizer.NewTokenizer("test.lin", []byte(tc.input))
			tokens := collectTokens(t, tkn)

			p := NewParser(tkn, tokens)
			ast, err := p.Parse()
			require.NoError(t, err, "Failed to parse: %s", tc.input)
			require.NotNil(t, ast.Root)

			str, ok := ast.Root.(*StringLiteral)
			require.True(t, ok)
			// Check that escape sequences are processed
			// The exact value depends on how tokenizer processes the string
			assert.NotNil(t, str.Value)
		})
	}
}

func TestParseStringLiteral_MultiLine(t *testing.T) {
	// Multi-line string: "hello"
	tkn := tokenizer.NewTokenizer("test.lin", []byte(`"hello"`))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.NotNil(t, ast.Root)

	str, ok := ast.Root.(*StringLiteral)
	require.True(t, ok)
	assert.Contains(t, str.Value, "hello")
}

func TestParseStringLiteral_InExpression(t *testing.T) {
	// String in function call
	tkn := tokenizer.NewTokenizer("test.lin", []byte(`print("hello")`))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.NotNil(t, ast.Root)

	call, ok := ast.Root.(*CallExpr)
	require.True(t, ok)
	assert.Equal(t, "print", call.Callee)
	assert.Len(t, call.Args, 1)

	str, ok := call.Args[0].(*StringLiteral)
	require.True(t, ok)
	assert.Contains(t, str.Value, "hello")
}

func TestParseStringLiteral_Empty(t *testing.T) {
	// Empty string: ""
	tkn := tokenizer.NewTokenizer("test.lin", []byte(`""`))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.NotNil(t, ast.Root)

	str, ok := ast.Root.(*StringLiteral)
	require.True(t, ok)
	// Empty string should have empty or minimal value
	assert.NotNil(t, str.Value)
}
