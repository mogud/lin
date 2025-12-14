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

func TestLIRToJS_SimpleInteger(t *testing.T) {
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

	astToLIR := NewASTToLIR()
	lir, err := astToLIR.Convert(ast)
	require.NoError(t, err)

	lirToJS := NewLIRToJS()
	jsCode, err := lirToJS.Convert(lir)
	require.NoError(t, err)

	assert.Contains(t, jsCode, "function main()")
	assert.Contains(t, jsCode, "return 42;")
	assert.Contains(t, jsCode, "const result = main();")
	assert.Contains(t, jsCode, "console.log(result);")
}

func TestLIRToJS_Addition(t *testing.T) {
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

	astToLIR := NewASTToLIR()
	lir, err := astToLIR.Convert(ast)
	require.NoError(t, err)

	lirToJS := NewLIRToJS()
	jsCode, err := lirToJS.Convert(lir)
	require.NoError(t, err)

	assert.Contains(t, jsCode, "let v0 = 1 + 2;")
	assert.Contains(t, jsCode, "return v0;")
}

func TestLIRToJS_ComplexExpression(t *testing.T) {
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

	astToLIR := NewASTToLIR()
	lir, err := astToLIR.Convert(ast)
	require.NoError(t, err)

	lirToJS := NewLIRToJS()
	jsCode, err := lirToJS.Convert(lir)
	require.NoError(t, err)

	lines := strings.Split(jsCode, "\n")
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

func TestLIRToJS_AllOperations(t *testing.T) {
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

			lirToJS := NewLIRToJS()
			jsCode, err := lirToJS.Convert(lir)
			require.NoError(t, err)

			assert.Contains(t, jsCode, fmt.Sprintf("10 %s 5", tc.expected))
		})
	}
}
