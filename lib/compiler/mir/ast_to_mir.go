package mir

import (
	"fmt"

	"github.com/mogud/lin/lib/compiler/parser"
)

// ASTToMIR converts an AST to MIR representation.
type ASTToMIR struct {
	mir      *MIR
	function *Function
	builder  *Builder
}

// NewASTToMIR creates a new AST to MIR converter.
func NewASTToMIR() *ASTToMIR {
	return &ASTToMIR{
		mir: NewMIR(),
	}
}

// Convert converts an AST to MIR.
// For now, we treat the entire program as a single expression function.
func (c *ASTToMIR) Convert(ast *parser.AST) (*MIR, error) {
	if ast == nil || ast.Root == nil {
		return c.mir, nil
	}

	// Create a function to hold the expression
	// For now, we'll create a function named "main" that returns the expression result
	c.function = NewFunction("main", TypeInt64)
	c.builder = NewBuilder(c.function, c.function.EntryBlock)

	// Convert the expression
	result, err := c.convertExpr(ast.Root)
	if err != nil {
		return nil, err
	}

	// Return the result
	c.builder.Return(result)

	// Add function to MIR
	c.mir.AddFunction(c.function)

	return c.mir, nil
}

// convertExpr converts an AST expression to MIR values.
func (c *ASTToMIR) convertExpr(expr parser.Expr) (*ValueRef, error) {
	switch e := expr.(type) {
	case *parser.IntegerLiteral:
		// Create a constant value
		return NewConstant(e.Value, TypeInt64), nil

	case *parser.BinaryExpr:
		// Convert left operand
		left, err := c.convertExpr(e.Left)
		if err != nil {
			return nil, err
		}

		// Convert right operand
		right, err := c.convertExpr(e.Right)
		if err != nil {
			return nil, err
		}

		// Create the appropriate operation
		switch e.Operator {
		case "+":
			return c.builder.Add(left, right, TypeInt64), nil
		case "-":
			return c.builder.Sub(left, right, TypeInt64), nil
		case "*":
			return c.builder.Mul(left, right, TypeInt64), nil
		case "/":
			return c.builder.Div(left, right, TypeInt64), nil
		default:
			return nil, fmt.Errorf("unsupported operator: %s", e.Operator)
		}

	case *parser.ParenExpr:
		// Parentheses don't affect MIR generation
		return c.convertExpr(e.Expr)

	default:
		return nil, fmt.Errorf("unsupported expression type: %T", expr)
	}
}
