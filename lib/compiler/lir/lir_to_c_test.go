package lir

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mogud/lin/lib/compiler/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLIRToC_SimpleInteger(t *testing.T) {
	// Create AST for: 42
	ast := &parser.AST{
		Root: &parser.IntegerLiteral{Value: 42},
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
	// Create AST for: 1 + 2
	ast := &parser.AST{
		Root: &parser.BinaryExpr{
			Left:     &parser.IntegerLiteral{Value: 1},
			Operator: "+",
			Right:    &parser.IntegerLiteral{Value: 2},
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
	// Create AST for: 1 + 2 * 3
	ast := &parser.AST{
		Root: &parser.BinaryExpr{
			Left:     &parser.IntegerLiteral{Value: 1},
			Operator: "+",
			Right: &parser.BinaryExpr{
				Left:     &parser.IntegerLiteral{Value: 2},
				Operator: "*",
				Right:    &parser.IntegerLiteral{Value: 3},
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
				Root: &parser.BinaryExpr{
					Left:     &parser.IntegerLiteral{Value: 10},
					Operator: tc.operator,
					Right:    &parser.IntegerLiteral{Value: 5},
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

