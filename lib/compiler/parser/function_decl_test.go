package parser

import (
	"testing"

	"github.com/mogud/lin/lib/compiler/tokenizer"
	"github.com/mogud/lin/lib/compiler/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseFunctionDecl_Simple(t *testing.T) {
	// For now, function body is just an expression (no return statement yet)
	tkn := tokenizer.NewTokenizer("test.lin", []byte("func add(x: Int64, y: Int64): Int64 { 42 }"))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.NotNil(t, ast)
	require.Len(t, ast.Declarations, 1)

	funcDecl, ok := ast.Declarations[0].(*FunctionDecl)
	require.True(t, ok, "Expected FunctionDecl, got %T", ast.Declarations[0])
	assert.Equal(t, "add", funcDecl.Name)
	assert.Equal(t, types.TypeInt64, funcDecl.ReturnType)
	assert.Len(t, funcDecl.Parameters, 2)
	assert.Equal(t, "x", funcDecl.Parameters[0].Name)
	assert.Equal(t, types.TypeInt64, funcDecl.Parameters[0].Type)
	assert.Equal(t, "y", funcDecl.Parameters[1].Name)
	assert.Equal(t, types.TypeInt64, funcDecl.Parameters[1].Type)
}

func TestParseFunctionDecl_NoParameters(t *testing.T) {
	// main function has no parameters and returns Int
	tkn := tokenizer.NewTokenizer("test.lin", []byte("func main(): Int { 42 }"))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.Len(t, ast.Declarations, 1)

	funcDecl, ok := ast.Declarations[0].(*FunctionDecl)
	require.True(t, ok)
	assert.Equal(t, "main", funcDecl.Name)
	assert.Equal(t, types.TypeInt, funcDecl.ReturnType)
	assert.Len(t, funcDecl.Parameters, 0)
}

func TestParseFunctionDecl_MultipleParameters(t *testing.T) {
	// For now, function body is just an expression
	tkn := tokenizer.NewTokenizer("test.lin", []byte("func calculate(a: Int32, b: Int32, c: Float64): Float64 { 0 }"))
	tokens := collectTokens(t, tkn)

	p := NewParser(tkn, tokens)
	ast, err := p.Parse()
	require.NoError(t, err)
	require.Len(t, ast.Declarations, 1)

	funcDecl, ok := ast.Declarations[0].(*FunctionDecl)
	require.True(t, ok)
	assert.Equal(t, "calculate", funcDecl.Name)
	assert.Equal(t, types.TypeFloat64, funcDecl.ReturnType)
	assert.Len(t, funcDecl.Parameters, 3)
	assert.Equal(t, "a", funcDecl.Parameters[0].Name)
	assert.Equal(t, types.TypeInt32, funcDecl.Parameters[0].Type)
	assert.Equal(t, "b", funcDecl.Parameters[1].Name)
	assert.Equal(t, types.TypeInt32, funcDecl.Parameters[1].Type)
	assert.Equal(t, "c", funcDecl.Parameters[2].Name)
	assert.Equal(t, types.TypeFloat64, funcDecl.Parameters[2].Type)
}

func TestParseFunctionDecl_DifferentReturnTypes(t *testing.T) {
	testCases := []struct {
		name       string
		input      string
		returnType types.Type
	}{
		{"Int64", "func test(): Int64 { }", types.TypeInt64},
		{"Int32", "func test(): Int32 { }", types.TypeInt32},
		{"Float64", "func test(): Float64 { }", types.TypeFloat64},
		{"Bool", "func test(): Bool { }", types.TypeBool},
		{"String", "func test(): String { }", types.TypeString},
		{"Unit", "func test(): Unit { }", types.TypeUnit},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tkn := tokenizer.NewTokenizer("test.lin", []byte(tc.input))
			tokens := collectTokens(t, tkn)

			p := NewParser(tkn, tokens)
			ast, err := p.Parse()
			require.NoError(t, err)
			require.Len(t, ast.Declarations, 1)

			funcDecl, ok := ast.Declarations[0].(*FunctionDecl)
			require.True(t, ok)
			assert.Equal(t, tc.returnType, funcDecl.ReturnType)
		})
	}
}

func TestParseFunctionDecl_InvalidSyntax(t *testing.T) {
	testCases := []struct {
		name  string
		input string
	}{
		{"missing func keyword", "add(x: Int64): Int64 { }"},
		{"missing function name", "func (x: Int64): Int64 { }"},
		{"missing colon before return type", "func add(x: Int64) Int64 { }"},
		{"missing return type", "func add(x: Int64): { }"},
		{"missing opening brace", "func add(x: Int64): Int64 }"},
		{"missing closing brace", "func add(x: Int64): Int64 { "},
		{"invalid parameter syntax", "func add(x Int64): Int64 { }"},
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
