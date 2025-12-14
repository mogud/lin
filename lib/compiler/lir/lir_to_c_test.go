package lir

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mogud/lin/lib/compiler/parser"
	"github.com/mogud/lin/lib/compiler/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLIRToC_SimpleInteger(t *testing.T) {
	// Create AST for: func main(): Int64 { 42 }
	ast := &parser.AST{
		Declarations: []parser.Decl{
			&parser.FunctionDecl{
				Name:       "main",
				Parameters: []*parser.Parameter{},
				ReturnType: types.TypeInt64,
				Body:       &parser.IntegerLiteral{Value: 42, Type: types.TypeInt64},
			},
		},
	}

	// Convert AST to LIR
	astToLIR := NewASTToLIR()
	lir, err := astToLIR.Convert(ast)
	require.NoError(t, err)

	// Convert LIR to C
	lirToC := NewLIRToC()
	cCode, err := lirToC.Convert(lir)
	require.NoError(t, err)

	// Verify C code contains expected elements
	assert.Contains(t, cCode, "#include <stdio.h>")
	assert.Contains(t, cCode, "int64_t expr_main()")
	assert.Contains(t, cCode, "return 42;")
	assert.Contains(t, cCode, "int main()")
	assert.Contains(t, cCode, "printf")
}

func TestLIRToC_Addition(t *testing.T) {
	// Create AST for: func main(): Int64 { 1 + 2 }
	ast := &parser.AST{
		Declarations: []parser.Decl{
			&parser.FunctionDecl{
				Name:       "main",
				Parameters: []*parser.Parameter{},
				ReturnType: types.TypeInt64,
				Body: &parser.BinaryExpr{
					Left:     &parser.IntegerLiteral{Value: 1, Type: types.TypeInt64},
					Operator: "+",
					Right:    &parser.IntegerLiteral{Value: 2, Type: types.TypeInt64},
				},
			},
		},
	}

	// Convert AST to LIR
	astToLIR := NewASTToLIR()
	lir, err := astToLIR.Convert(ast)
	require.NoError(t, err)

	// Convert LIR to C
	lirToC := NewLIRToC()
	cCode, err := lirToC.Convert(lir)
	require.NoError(t, err)

	// Verify C code contains expected elements
	assert.Contains(t, cCode, "int64_t v0 = 1 + 2;")
	assert.Contains(t, cCode, "return v0;")
}

func TestLIRToC_ComplexExpression(t *testing.T) {
	// Create AST for: func main(): Int64 { 1 + 2 * 3 }
	ast := &parser.AST{
		Declarations: []parser.Decl{
			&parser.FunctionDecl{
				Name:       "main",
				Parameters: []*parser.Parameter{},
				ReturnType: types.TypeInt64,
				Body: &parser.BinaryExpr{
					Left:     &parser.IntegerLiteral{Value: 1, Type: types.TypeInt64},
					Operator: "+",
					Right: &parser.BinaryExpr{
						Left:     &parser.IntegerLiteral{Value: 2, Type: types.TypeInt64},
						Operator: "*",
						Right:    &parser.IntegerLiteral{Value: 3, Type: types.TypeInt64},
					},
				},
			},
		},
	}

	// Convert AST to LIR
	astToLIR := NewASTToLIR()
	lir, err := astToLIR.Convert(ast)
	require.NoError(t, err)

	// Convert LIR to C
	lirToC := NewLIRToC()
	cCode, err := lirToC.Convert(lir)
	require.NoError(t, err)

	// Verify C code contains expected elements
	lines := strings.Split(cCode, "\n")
	
	// Should have multiplication first (v0 = 2 * 3)
	hasMul := false
	hasAdd := false
	for _, line := range lines {
		if strings.Contains(line, "v0 = 2 * 3") {
			hasMul = true
		}
		if strings.Contains(line, "v1 = 1 + v0") {
			hasAdd = true
		}
	}
	assert.True(t, hasMul, "Should contain multiplication")
	assert.True(t, hasAdd, "Should contain addition")
}

func TestLIRToC_AllOperations(t *testing.T) {
	testCases := []struct {
		name     string
		operator string
		expected string
	}{
		{"addition", "+", "+"},
		{"subtraction", "-", "-"},
		{"multiplication", "*", "*"},
		{"division", "/", "/"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ast := &parser.AST{
				Declarations: []parser.Decl{
					&parser.FunctionDecl{
						Name:       "main",
						Parameters: []*parser.Parameter{},
						ReturnType: types.TypeInt64,
						Body: &parser.BinaryExpr{
							Left:     &parser.IntegerLiteral{Value: 10, Type: types.TypeInt64},
							Operator: tc.operator,
							Right:    &parser.IntegerLiteral{Value: 5, Type: types.TypeInt64},
						},
					},
				},
			}

			astToLIR := NewASTToLIR()
			lir, err := astToLIR.Convert(ast)
			require.NoError(t, err)

			lirToC := NewLIRToC()
			cCode, err := lirToC.Convert(lir)
			require.NoError(t, err)

			assert.Contains(t, cCode, fmt.Sprintf("10 %s 5", tc.expected))
		})
	}
}

