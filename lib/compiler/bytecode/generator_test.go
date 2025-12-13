package bytecode

import (
	"testing"

	"github.com/mogud/lin/lib/compiler/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateInteger(t *testing.T) {
	gen := NewGenerator()
	
	ast := &parser.AST{
		Root: &parser.IntegerLiteral{Value: 42},
	}
	
	instructions, err := gen.Generate(ast)
	require.NoError(t, err)
	require.Len(t, instructions, 1)
	assert.Equal(t, OpPush, instructions[0].Op)
	assert.Equal(t, int64(42), instructions[0].Value)
}

func TestGenerateAddition(t *testing.T) {
	gen := NewGenerator()
	
	ast := &parser.AST{
		Root: &parser.BinaryExpr{
			Left:     &parser.IntegerLiteral{Value: 1},
			Operator: "+",
			Right:    &parser.IntegerLiteral{Value: 2},
		},
	}
	
	instructions, err := gen.Generate(ast)
	require.NoError(t, err)
	require.Len(t, instructions, 3)
	
	assert.Equal(t, OpPush, instructions[0].Op)
	assert.Equal(t, int64(1), instructions[0].Value)
	
	assert.Equal(t, OpPush, instructions[1].Op)
	assert.Equal(t, int64(2), instructions[1].Value)
	
	assert.Equal(t, OpAdd, instructions[2].Op)
}

func TestGenerateComplexExpression(t *testing.T) {
	gen := NewGenerator()
	
	// 1 + 2 * 3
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
	
	instructions, err := gen.Generate(ast)
	require.NoError(t, err)
	
	// Expected: PUSH 1, PUSH 2, PUSH 3, MUL, ADD
	require.Len(t, instructions, 5)
	
	assert.Equal(t, OpPush, instructions[0].Op)
	assert.Equal(t, int64(1), instructions[0].Value)
	
	assert.Equal(t, OpPush, instructions[1].Op)
	assert.Equal(t, int64(2), instructions[1].Value)
	
	assert.Equal(t, OpPush, instructions[2].Op)
	assert.Equal(t, int64(3), instructions[2].Value)
	
	assert.Equal(t, OpMul, instructions[3].Op)
	assert.Equal(t, OpAdd, instructions[4].Op)
}

func TestGenerateParentheses(t *testing.T) {
	gen := NewGenerator()
	
	// (1 + 2) * 3
	ast := &parser.AST{
		Root: &parser.BinaryExpr{
			Left: &parser.ParenExpr{
				Expr: &parser.BinaryExpr{
					Left:     &parser.IntegerLiteral{Value: 1},
					Operator: "+",
					Right:    &parser.IntegerLiteral{Value: 2},
				},
			},
			Operator: "*",
			Right:    &parser.IntegerLiteral{Value: 3},
		},
	}
	
	instructions, err := gen.Generate(ast)
	require.NoError(t, err)
	
	// Expected: PUSH 1, PUSH 2, ADD, PUSH 3, MUL
	require.Len(t, instructions, 5)
	
	assert.Equal(t, OpPush, instructions[0].Op)
	assert.Equal(t, int64(1), instructions[0].Value)
	
	assert.Equal(t, OpPush, instructions[1].Op)
	assert.Equal(t, int64(2), instructions[1].Value)
	
	assert.Equal(t, OpAdd, instructions[2].Op)
	
	assert.Equal(t, OpPush, instructions[3].Op)
	assert.Equal(t, int64(3), instructions[3].Value)
	
	assert.Equal(t, OpMul, instructions[4].Op)
}

// Integration test: generate bytecode and execute it
func TestGenerateAndExecute(t *testing.T) {
	testCases := []struct {
		name     string
		ast      *parser.AST
		expected int64
	}{
		{
			name: "simple addition",
			ast: &parser.AST{
				Root: &parser.BinaryExpr{
					Left:     &parser.IntegerLiteral{Value: 1},
					Operator: "+",
					Right:    &parser.IntegerLiteral{Value: 2},
				},
			},
			expected: 3,
		},
		{
			name: "complex expression",
			ast: &parser.AST{
				Root: &parser.BinaryExpr{
					Left:     &parser.IntegerLiteral{Value: 1},
					Operator: "+",
					Right: &parser.BinaryExpr{
						Left:     &parser.IntegerLiteral{Value: 2},
						Operator: "*",
						Right:    &parser.IntegerLiteral{Value: 3},
					},
				},
			},
			expected: 7,
		},
		{
			name: "with parentheses",
			ast: &parser.AST{
				Root: &parser.BinaryExpr{
					Left: &parser.ParenExpr{
						Expr: &parser.BinaryExpr{
							Left:     &parser.IntegerLiteral{Value: 1},
							Operator: "+",
							Right:    &parser.IntegerLiteral{Value: 2},
						},
					},
					Operator: "*",
					Right:    &parser.IntegerLiteral{Value: 3},
				},
			},
			expected: 9,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Generate bytecode
			gen := NewGenerator()
			instructions, err := gen.Generate(tc.ast)
			require.NoError(t, err)
			
			// Execute bytecode
			vm := NewVM()
			result, err := vm.Execute(instructions)
			require.NoError(t, err)
			
			assert.Equal(t, tc.expected, result)
		})
	}
}

