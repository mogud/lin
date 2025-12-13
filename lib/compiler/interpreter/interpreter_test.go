package interpreter

import (
	"testing"

	"github.com/mogud/lin/lib/compiler/parser"
	"github.com/mogud/lin/lib/compiler/token"
	"github.com/mogud/lin/lib/compiler/tokenizer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInterpretInteger(t *testing.T) {
	interp := NewInterpreter()
	
	// Create AST with integer literal
	ast := &parser.AST{
		Root: &parser.IntegerLiteral{
			Value: 42,
		},
	}

	result, err := interp.Interpret(ast)
	require.NoError(t, err)
	assert.Equal(t, int64(42), result)
}

func TestInterpretAddition(t *testing.T) {
	interp := NewInterpreter()
	
	// Create AST: 1 + 2
	ast := &parser.AST{
		Root: &parser.BinaryExpr{
			Left:     &parser.IntegerLiteral{Value: 1},
			Operator: "+",
			Right:    &parser.IntegerLiteral{Value: 2},
		},
	}

	result, err := interp.Interpret(ast)
	require.NoError(t, err)
	assert.Equal(t, int64(3), result)
}

func TestInterpretSubtraction(t *testing.T) {
	interp := NewInterpreter()
	
	// Create AST: 5 - 3
	ast := &parser.AST{
		Root: &parser.BinaryExpr{
			Left:     &parser.IntegerLiteral{Value: 5},
			Operator: "-",
			Right:    &parser.IntegerLiteral{Value: 3},
		},
	}

	result, err := interp.Interpret(ast)
	require.NoError(t, err)
	assert.Equal(t, int64(2), result)
}

func TestInterpretMultiplication(t *testing.T) {
	interp := NewInterpreter()
	
	// Create AST: 2 * 3
	ast := &parser.AST{
		Root: &parser.BinaryExpr{
			Left:     &parser.IntegerLiteral{Value: 2},
			Operator: "*",
			Right:    &parser.IntegerLiteral{Value: 3},
		},
	}

	result, err := interp.Interpret(ast)
	require.NoError(t, err)
	assert.Equal(t, int64(6), result)
}

func TestInterpretDivision(t *testing.T) {
	interp := NewInterpreter()
	
	// Create AST: 10 / 2
	ast := &parser.AST{
		Root: &parser.BinaryExpr{
			Left:     &parser.IntegerLiteral{Value: 10},
			Operator: "/",
			Right:    &parser.IntegerLiteral{Value: 2},
		},
	}

	result, err := interp.Interpret(ast)
	require.NoError(t, err)
	assert.Equal(t, int64(5), result)
}

func TestInterpretComplexExpression(t *testing.T) {
	interp := NewInterpreter()
	
	// Create AST: 1 + 2 * 3
	// This should evaluate as 1 + (2 * 3) = 7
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

	result, err := interp.Interpret(ast)
	require.NoError(t, err)
	assert.Equal(t, int64(7), result)
}

func TestInterpretParentheses(t *testing.T) {
	interp := NewInterpreter()
	
	// Create AST: (1 + 2) * 3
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

	result, err := interp.Interpret(ast)
	require.NoError(t, err)
	assert.Equal(t, int64(9), result)
}

func TestInterpretNestedParentheses(t *testing.T) {
	interp := NewInterpreter()
	
	// Create AST: ((1 + 2) * 3)
	ast := &parser.AST{
		Root: &parser.ParenExpr{
			Expr: &parser.BinaryExpr{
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
	}

	result, err := interp.Interpret(ast)
	require.NoError(t, err)
	assert.Equal(t, int64(9), result)
}

func TestInterpretDivisionByZero(t *testing.T) {
	interp := NewInterpreter()
	
	// Create AST: 10 / 0
	ast := &parser.AST{
		Root: &parser.BinaryExpr{
			Left:     &parser.IntegerLiteral{Value: 10},
			Operator: "/",
			Right:    &parser.IntegerLiteral{Value: 0},
		},
	}

	result, err := interp.Interpret(ast)
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "division by zero")
}

func TestInterpretComplexExpression2(t *testing.T) {
	interp := NewInterpreter()
	
	// Create AST: 1 + 2 * 3 - 4 / 2
	// Should evaluate as: 1 + (2 * 3) - (4 / 2) = 1 + 6 - 2 = 5
	ast := &parser.AST{
		Root: &parser.BinaryExpr{
			Left: &parser.BinaryExpr{
				Left:     &parser.IntegerLiteral{Value: 1},
				Operator: "+",
				Right: &parser.BinaryExpr{
					Left:     &parser.IntegerLiteral{Value: 2},
					Operator: "*",
					Right:    &parser.IntegerLiteral{Value: 3},
				},
			},
			Operator: "-",
			Right: &parser.BinaryExpr{
				Left:     &parser.IntegerLiteral{Value: 4},
				Operator: "/",
				Right:    &parser.IntegerLiteral{Value: 2},
			},
		},
	}

	result, err := interp.Interpret(ast)
	require.NoError(t, err)
	assert.Equal(t, int64(5), result)
}

func TestInterpretLeftAssociativity(t *testing.T) {
	interp := NewInterpreter()
	
	// Create AST: 1 - 2 - 3
	// Should evaluate as: (1 - 2) - 3 = -1 - 3 = -4
	ast := &parser.AST{
		Root: &parser.BinaryExpr{
			Left: &parser.BinaryExpr{
				Left:     &parser.IntegerLiteral{Value: 1},
				Operator: "-",
				Right:    &parser.IntegerLiteral{Value: 2},
			},
			Operator: "-",
			Right:    &parser.IntegerLiteral{Value: 3},
		},
	}

	result, err := interp.Interpret(ast)
	require.NoError(t, err)
	assert.Equal(t, int64(-4), result)
}

func TestInterpretNilAST(t *testing.T) {
	interp := NewInterpreter()
	
	result, err := interp.Interpret(nil)
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "AST is nil")
}

func TestInterpretNilRoot(t *testing.T) {
	interp := NewInterpreter()
	
	ast := &parser.AST{
		Root: nil,
	}

	result, err := interp.Interpret(ast)
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "AST root is nil")
}

// Integration test: parse and interpret
func TestParseAndInterpret(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected int64
	}{
		{"simple addition", "1 + 2", 3},
		{"simple subtraction", "5 - 3", 2},
		{"simple multiplication", "2 * 3", 6},
		{"simple division", "10 / 2", 5},
		{"precedence", "1 + 2 * 3", 7},
		{"parentheses", "(1 + 2) * 3", 9},
		{"complex", "1 + 2 * 3 - 4 / 2", 5},
		{"left associativity", "10 - 3 - 2", 5},
		{"nested parentheses", "((1 + 2) * 3)", 9},
		{"signed integer", "+42", 42},
		{"negative integer", "-10", -10},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Parse
			tkn := tokenizer.NewTokenizer("test.lin", []byte(tc.input))
			tokens := collectTokens(t, tkn)
			
			p := parser.NewParser(tkn, tokens)
			ast, err := p.Parse()
			require.NoError(t, err, "parsing failed for: %s", tc.input)
			
			// Interpret
			interp := NewInterpreter()
			result, err := interp.Interpret(ast)
			require.NoError(t, err, "interpretation failed for: %s", tc.input)
			
			assert.Equal(t, tc.expected, result, "wrong result for: %s", tc.input)
		})
	}
}

func collectTokens(t *testing.T, tkn *tokenizer.Tokenizer) []*token.Token {
	var tokens []*token.Token
	for i := 0; ; i++ {
		tk, err := tkn.Peek(i)
		if err != nil {
			require.NoError(t, err.Error())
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

