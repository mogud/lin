package bytecode

import (
	"fmt"

	"github.com/mogud/lin/lib/compiler/parser"
)

// Generator generates bytecode from an AST.
type Generator struct {
	instructions []*Instruction
}

// NewGenerator creates a new bytecode generator.
func NewGenerator() *Generator {
	return &Generator{
		instructions: make([]*Instruction, 0),
	}
}

// Generate generates bytecode from an AST.
func (g *Generator) Generate(ast *parser.AST) ([]*Instruction, error) {
	if ast == nil || ast.Root == nil {
		return nil, nil
	}

	g.instructions = make([]*Instruction, 0)
	err := g.generateExpr(ast.Root)
	if err != nil {
		return nil, err
	}

	return g.instructions, nil
}

// generateExpr generates bytecode for an expression.
func (g *Generator) generateExpr(expr parser.Expr) error {
	switch e := expr.(type) {
	case *parser.IntegerLiteral:
		// Push integer value onto stack
		g.instructions = append(g.instructions, &Instruction{
			Op:    OpPush,
			Value: e.Value,
		})
		return nil

	case *parser.BinaryExpr:
		// Generate code for left operand
		err := g.generateExpr(e.Left)
		if err != nil {
			return err
		}

		// Generate code for right operand
		err = g.generateExpr(e.Right)
		if err != nil {
			return err
		}

		// Generate operation instruction
		var op OpCode
		switch e.Operator {
		case "+":
			op = OpAdd
		case "-":
			op = OpSub
		case "*":
			op = OpMul
		case "/":
			op = OpDiv
		default:
			return fmt.Errorf("unsupported operator: %s", e.Operator)
		}

		g.instructions = append(g.instructions, &Instruction{
			Op: op,
		})
		return nil

	case *parser.ParenExpr:
		// Parentheses don't affect bytecode generation
		return g.generateExpr(e.Expr)

	default:
		return fmt.Errorf("unsupported expression type: %T", expr)
	}
}
