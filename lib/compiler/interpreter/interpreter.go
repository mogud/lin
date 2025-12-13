package interpreter

import (
	"fmt"

	"github.com/mogud/lin/lib/compiler/parser"
)

// Interpreter interprets and executes AST nodes.
type Interpreter struct {
}

// NewInterpreter creates a new Interpreter instance.
func NewInterpreter() *Interpreter {
	return &Interpreter{}
}

// Interpret interprets the AST and returns the result.
// For expression ASTs, it evaluates the expression and returns the result.
func (i *Interpreter) Interpret(ast *parser.AST) (interface{}, error) {
	if ast == nil {
		return nil, fmt.Errorf("AST is nil")
	}

	if ast.Root == nil {
		return nil, fmt.Errorf("AST root is nil")
	}

	return i.evaluate(ast.Root)
}

// evaluate evaluates an expression node and returns its value.
func (i *Interpreter) evaluate(expr parser.Expr) (interface{}, error) {
	switch e := expr.(type) {
	case *parser.IntegerLiteral:
		return e.Value, nil

	case *parser.BinaryExpr:
		return i.evaluateBinaryExpr(e)

	case *parser.ParenExpr:
		return i.evaluate(e.Expr)

	default:
		return nil, fmt.Errorf("unsupported expression type: %T", expr)
	}
}

// evaluateBinaryExpr evaluates a binary expression.
func (i *Interpreter) evaluateBinaryExpr(expr *parser.BinaryExpr) (interface{}, error) {
	// Evaluate left operand
	leftVal, err := i.evaluate(expr.Left)
	if err != nil {
		return nil, fmt.Errorf("error evaluating left operand: %w", err)
	}

	// Evaluate right operand
	rightVal, err := i.evaluate(expr.Right)
	if err != nil {
		return nil, fmt.Errorf("error evaluating right operand: %w", err)
	}

	// Convert to int64 for arithmetic operations
	leftInt, ok := leftVal.(int64)
	if !ok {
		return nil, fmt.Errorf("left operand is not an integer: %T", leftVal)
	}

	rightInt, ok := rightVal.(int64)
	if !ok {
		return nil, fmt.Errorf("right operand is not an integer: %T", rightVal)
	}

	// Perform the operation
	switch expr.Operator {
	case "+":
		return leftInt + rightInt, nil
	case "-":
		return leftInt - rightInt, nil
	case "*":
		return leftInt * rightInt, nil
	case "/":
		if rightInt == 0 {
			return nil, fmt.Errorf("division by zero")
		}
		return leftInt / rightInt, nil
	default:
		return nil, fmt.Errorf("unsupported operator: %s", expr.Operator)
	}
}
