package parser

import (
	"testing"

	"github.com/mogud/lin/lib/compiler/token"
	"github.com/mogud/lin/lib/compiler/tokenizer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseInteger(t *testing.T) {
	_, funcDecl := parseAsMainFunction(t, "42")
	require.NotNil(t, funcDecl.Body)

	lit, ok := funcDecl.Body.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(42), lit.Value)
}

func TestParseAddition(t *testing.T) {
	_, funcDecl := parseAsMainFunction(t, "1 + 2")
	require.NotNil(t, funcDecl.Body)

	bin, ok := funcDecl.Body.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "+", bin.Operator)

	left, ok := bin.Left.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(1), left.Value)

	right, ok := bin.Right.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(2), right.Value)
}

func TestParseSubtraction(t *testing.T) {
	_, funcDecl := parseAsMainFunction(t, "5 - 3")
	require.NotNil(t, funcDecl.Body)

	bin, ok := funcDecl.Body.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "-", bin.Operator)

	left, ok := bin.Left.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(5), left.Value)

	right, ok := bin.Right.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(3), right.Value)
}

func TestParseMultiplication(t *testing.T) {
	_, funcDecl := parseAsMainFunction(t, "2 * 3")
	require.NotNil(t, funcDecl.Body)

	bin, ok := funcDecl.Body.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "*", bin.Operator)

	left, ok := bin.Left.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(2), left.Value)

	right, ok := bin.Right.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(3), right.Value)
}

func TestParseDivision(t *testing.T) {
	_, funcDecl := parseAsMainFunction(t, "10 / 2")
	require.NotNil(t, funcDecl.Body)

	bin, ok := funcDecl.Body.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "/", bin.Operator)

	left, ok := bin.Left.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(10), left.Value)

	right, ok := bin.Right.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(2), right.Value)
}

func TestParseOperatorPrecedence(t *testing.T) {
	// Test that multiplication has higher precedence than addition
	// 1 + 2 * 3 should be parsed as 1 + (2 * 3)
	_, funcDecl := parseAsMainFunction(t, "1 + 2 * 3")
	require.NotNil(t, funcDecl.Body)

	// Root should be addition
	root, ok := funcDecl.Body.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "+", root.Operator)

	// Left should be 1
	left, ok := root.Left.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(1), left.Value)

	// Right should be multiplication (2 * 3)
	right, ok := root.Right.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "*", right.Operator)

	rightLeft, ok := right.Left.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(2), rightLeft.Value)

	rightRight, ok := right.Right.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(3), rightRight.Value)
}

func TestParseComplexExpression(t *testing.T) {
	// Test: 1 + 2 * 3 - 4 / 2
	// Should be parsed as: (1 + (2 * 3)) - (4 / 2)
	_, funcDecl := parseAsMainFunction(t, "1 + 2 * 3 - 4 / 2")
	require.NotNil(t, funcDecl.Body)

	// Root should be subtraction
	root, ok := funcDecl.Body.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "-", root.Operator)

	// Left should be addition: 1 + (2 * 3)
	left, ok := root.Left.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "+", left.Operator)

	// Right should be division: 4 / 2
	right, ok := root.Right.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "/", right.Operator)
}

func TestParseParentheses(t *testing.T) {
	// Test: (1 + 2) * 3
	// Should be parsed as: (1 + 2) * 3
	_, funcDecl := parseAsMainFunction(t, "(1 + 2) * 3")
	require.NotNil(t, funcDecl.Body)

	// Root should be multiplication
	root, ok := funcDecl.Body.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "*", root.Operator)

	// Left should be parenthesized expression
	left, ok := root.Left.(*ParenExpr)
	require.True(t, ok)

	// Inside parentheses should be addition
	inner, ok := left.Expr.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "+", inner.Operator)

	// Right should be 3
	right, ok := root.Right.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(3), right.Value)
}

func TestParseNestedParentheses(t *testing.T) {
	// Test: ((1 + 2) * 3)
	_, funcDecl := parseAsMainFunction(t, "((1 + 2) * 3)")
	require.NotNil(t, funcDecl.Body)

	// Root should be parenthesized expression
	root, ok := funcDecl.Body.(*ParenExpr)
	require.True(t, ok)

	// Inside should be multiplication
	inner, ok := root.Expr.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "*", inner.Operator)
}

func TestParseLeftAssociativity(t *testing.T) {
	// Test: 1 - 2 - 3
	// Should be parsed as: (1 - 2) - 3 (left associative)
	_, funcDecl := parseAsMainFunction(t, "1 - 2 - 3")
	require.NotNil(t, funcDecl.Body)

	// Root should be subtraction
	root, ok := funcDecl.Body.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "-", root.Operator)

	// Left should be subtraction: 1 - 2
	left, ok := root.Left.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "-", left.Operator)

	// Right should be 3
	right, ok := root.Right.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(3), right.Value)
}

func TestParseSignedInteger(t *testing.T) {
	// Test positive signed integer
	_, funcDecl1 := parseAsMainFunction(t, "+42")
	require.NotNil(t, funcDecl1.Body)

	lit, ok := funcDecl1.Body.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(42), lit.Value)

	// Test negative signed integer
	_, funcDecl2 := parseAsMainFunction(t, "-10")
	require.NotNil(t, funcDecl2.Body)

	lit2, ok := funcDecl2.Body.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(-10), lit2.Value)
}

func collectTokens(t *testing.T, tkn *tokenizer.Tokenizer) []*token.Token {
	var tokens []*token.Token
	for i := 0; ; i++ {
		tk, err := tkn.Peek(i)
		if err != nil {
			require.NoError(t, err)
		}
		if tk == nil {
			break
		}
		// Skip comments
		if tk.TokenType() != token.TypeComment {
			tokens = append(tokens, tk)
		}
	}
	return tokens
}
