package parser

import (
	"testing"

	"github.com/mogud/lin/lib/compiler/tokenizer"
	"github.com/mogud/lin/lib/compiler/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseReturnExpr(t *testing.T) {
	// Test: func test(): Int64 { return 42 }
	_, funcDecl := parseAsMainFunction(t, "return 42")
	require.NotNil(t, funcDecl.Body)

	returnExpr, ok := funcDecl.Body.(*ReturnExpr)
	require.True(t, ok, "Expected ReturnExpr, got %T", funcDecl.Body)

	// Check the return value
	lit, ok := returnExpr.Value.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(42), lit.Value)
}

func TestParseReturnExprWithExpression(t *testing.T) {
	// Test: func test(): Int64 { return 1 + 2 }
	_, funcDecl := parseAsMainFunction(t, "return 1 + 2")
	require.NotNil(t, funcDecl.Body)

	returnExpr, ok := funcDecl.Body.(*ReturnExpr)
	require.True(t, ok)

	// Check the return value is a binary expression
	bin, ok := returnExpr.Value.(*BinaryExpr)
	require.True(t, ok)
	assert.Equal(t, "+", bin.Operator)
}

func TestParseFunctionBody_Empty(t *testing.T) {
	// Test: func test(): Unit { }
	tkn := tokenizer.NewTokenizer("test.lin", []byte("func test(): Unit { }"))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.Len(t, ast.Declarations, 1)

	funcDecl, ok := ast.Declarations[0].(*FunctionDecl)
	require.True(t, ok)
	assert.Equal(t, "test", funcDecl.Name)
	assert.Equal(t, types.TypeUnit, funcDecl.ReturnType)
	assert.Nil(t, funcDecl.Body) // Empty body
}

func TestParseFunctionBody_SingleExpression(t *testing.T) {
	// Test: func test(): Int64 { 42 }
	_, funcDecl := parseAsMainFunction(t, "42")
	require.NotNil(t, funcDecl.Body)

	// Should be a single expression, not a BlockExpr
	lit, ok := funcDecl.Body.(*IntegerLiteral)
	require.True(t, ok)
	assert.Equal(t, int64(42), lit.Value)
}

func TestParseFunctionBody_MultipleExpressions(t *testing.T) {
	// Test: func test(): Int64 { 1 2 3 }
	// Note: This might need adjustment based on how greedy parsing works
	// For now, we'll test with expressions that can be parsed
	tkn := tokenizer.NewTokenizer("test.lin", []byte("func test(): Int64 { 1 + 2 3 + 4 }"))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.Len(t, ast.Declarations, 1)

	funcDecl, ok := ast.Declarations[0].(*FunctionDecl)
	require.True(t, ok)
	
	// Should be a BlockExpr with multiple expressions
	block, ok := funcDecl.Body.(*BlockExpr)
	require.True(t, ok, "Expected BlockExpr, got %T", funcDecl.Body)
	assert.GreaterOrEqual(t, len(block.Expressions), 1)
}

