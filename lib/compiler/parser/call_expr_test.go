package parser

import (
	"testing"

	"github.com/mogud/lin/lib/compiler/tokenizer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseCallExpr_Simple(t *testing.T) {
	tkn := tokenizer.NewTokenizer("test.lin", []byte("add(1, 2)"))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.NotNil(t, ast)
	require.NotNil(t, ast.Root)

	call, ok := ast.Root.(*CallExpr)
	require.True(t, ok, "Expected CallExpr, got %T", ast.Root)
	assert.Equal(t, "add", call.Callee)
	assert.Len(t, call.Args, 2)

	arg1, ok := call.Args[0].(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(1), arg1.Value)

	arg2, ok := call.Args[1].(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(2), arg2.Value)
}

func TestParseCallExpr_NoArguments(t *testing.T) {
	tkn := tokenizer.NewTokenizer("test.lin", []byte("main()"))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.NotNil(t, ast.Root)

	call, ok := ast.Root.(*CallExpr)
	require.True(t, ok)
	assert.Equal(t, "main", call.Callee)
	assert.Len(t, call.Args, 0)
}

func TestParseCallExpr_MultipleArguments(t *testing.T) {
	tkn := tokenizer.NewTokenizer("test.lin", []byte("calculate(1, 2, 3)"))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.NotNil(t, ast.Root)

	call, ok := ast.Root.(*CallExpr)
	require.True(t, ok)
	assert.Equal(t, "calculate", call.Callee)
	assert.Len(t, call.Args, 3)

	for i, expectedValue := range []int64{1, 2, 3} {
		arg, ok := call.Args[i].(*IntegerLiteral)
		require.True(t, ok)
		assert.Equal(t, expectedValue, arg.Value)
	}
}

func TestParseCallExpr_WithExpressions(t *testing.T) {
	tkn := tokenizer.NewTokenizer("test.lin", []byte("add(1 + 2, 3 * 4)"))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.NotNil(t, ast.Root)

	call, ok := ast.Root.(*CallExpr)
	require.True(t, ok)
	assert.Equal(t, "add", call.Callee)
	assert.Len(t, call.Args, 2)

	// First argument should be a binary expression: 1 + 2
	arg1, ok := call.Args[0].(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "+", arg1.Operator)

	// Second argument should be a binary expression: 3 * 4
	arg2, ok := call.Args[1].(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "*", arg2.Operator)
}

func TestParseCallExpr_NestedCalls(t *testing.T) {
	tkn := tokenizer.NewTokenizer("test.lin", []byte("add(multiply(2, 3), 4)"))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.NotNil(t, ast.Root)

	call, ok := ast.Root.(*CallExpr)
	require.True(t, ok)
	assert.Equal(t, "add", call.Callee)
	assert.Len(t, call.Args, 2)

	// First argument should be a nested function call
	nestedCall, ok := call.Args[0].(*CallExpr)
	require.True(t, ok)
	assert.Equal(t, "multiply", nestedCall.Callee)
	assert.Len(t, nestedCall.Args, 2)

	// Second argument should be an integer
	arg2, ok := call.Args[1].(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(4), arg2.Value)
}

func TestParseCallExpr_WithParentheses(t *testing.T) {
	tkn := tokenizer.NewTokenizer("test.lin", []byte("add((1 + 2), 3)"))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.NotNil(t, ast.Root)

	call, ok := ast.Root.(*CallExpr)
	require.True(t, ok)
	assert.Equal(t, "add", call.Callee)
	assert.Len(t, call.Args, 2)

	// First argument should be a parenthesized expression
	arg1, ok := call.Args[0].(*ParenExpr)
	require.True(t, ok)

	// Inside parentheses should be a binary expression
	inner, ok := arg1.Expr.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "+", inner.Operator)
}

func TestParseCallExpr_InvalidSyntax(t *testing.T) {
	testCases := []struct {
		name  string
		input string
	}{
		{"missing opening parenthesis", "add 1, 2)"},
		{"missing closing parenthesis", "add(1, 2"},
		{"missing comma", "add(1 2)"},
		{"trailing comma", "add(1, 2,)"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tkn := tokenizer.NewTokenizer("test.lin", []byte(tc.input))
			tokens := collectTokens(t, tkn)

			p := NewParser(tkn, tokens)
			_, err := p.Parse()
			require.Error(t, err, "Expected error for invalid syntax: %s", tc.input)
		})
	}
}
