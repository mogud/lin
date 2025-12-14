package lir

import (
	"fmt"

	"github.com/mogud/lin/lib/compiler/parser"
	"github.com/mogud/lin/lib/compiler/types"
)

// ASTToLIR converts an AST to LIR representation.
type ASTToLIR struct {
	lir             *LIR
	function        *Function
	builder         *Builder
	builtinRegistry *BuiltinRegistry
}

// NewASTToLIR creates a new AST to LIR converter.
func NewASTToLIR() *ASTToLIR {
	return &ASTToLIR{
		lir:             NewLIR(),
		builtinRegistry: NewBuiltinRegistry(),
	}
}

// Convert converts an AST to LIR.
// For now, we treat the entire program as a single expression function.
func (c *ASTToLIR) Convert(ast *parser.AST) (*LIR, error) {
	if ast == nil || ast.Root == nil {
		return c.lir, nil
	}

	// Check if root is an expression or declaration
	expr, ok := ast.Root.(parser.Expr)
	if !ok {
		// For now, we only support expressions at the root level
		return nil, fmt.Errorf("AST root must be an expression, got %T", ast.Root)
	}

	// Create a function to hold the expression
	// For now, we'll create a function named "main" that returns the expression result
	c.function = NewFunction("main", TypeInt64)
	c.builder = NewBuilder(c.function, c.function.EntryBlock)

	// Convert the expression
	result, err := c.convertExpr(expr)
	if err != nil {
		return nil, err
	}

	// Return the result
	c.builder.Return(result)

	// Add function to LIR
	c.lir.AddFunction(c.function)

	return c.lir, nil
}

// convertExpr converts an AST expression to LIR values.
func (c *ASTToLIR) convertExpr(expr parser.Expr) (*ValueRef, error) {
	switch e := expr.(type) {
	case *parser.IntegerLiteral:
		// Create a constant value with the correct type
		// Default to Int64 if type is invalid (for backward compatibility)
		typ := e.Type
		if typ == types.TypeInvalid {
			typ = types.TypeInt64
		}
		return NewConstant(e.Value, typ), nil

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

		// Convert operator to builtin function call
		builtinName := c.builtinRegistry.GetOperatorBuiltin(e.Operator)
		if builtinName == "" {
			return nil, fmt.Errorf("unsupported operator: %s", e.Operator)
		}

		builtin := c.builtinRegistry.Get(builtinName)
		if builtin == nil {
			return nil, fmt.Errorf("builtin function not found: %s", builtinName)
		}

		// For builtin functions with direct OpCode mapping, use the operation directly
		// This is an optimization - we could also always use function calls
		return c.callBuiltin(builtin, []*ValueRef{left, right}), nil

	case *parser.ParenExpr:
		// Parentheses don't affect LIR generation
		return c.convertExpr(e.Expr)

	case *parser.CallExpr:
		// Convert function call
		// Convert arguments
		args := make([]*ValueRef, 0, len(e.Args))
		for _, arg := range e.Args {
			argVal, err := c.convertExpr(arg)
			if err != nil {
				return nil, fmt.Errorf("failed to convert function argument: %w", err)
			}
			args = append(args, argVal)
		}

		// Check if it's a builtin function
		if c.builtinRegistry.IsBuiltin(e.Callee) {
			builtin := c.builtinRegistry.Get(e.Callee)
			if builtin == nil {
				return nil, fmt.Errorf("builtin function not found: %s", e.Callee)
			}
			return c.callBuiltin(builtin, args), nil
		}

		// Regular function call (not yet supported for user-defined functions)
		return nil, fmt.Errorf("function calls not yet supported: %s", e.Callee)

	case *parser.StringLiteral:
		// Create a string constant
		return NewStringConstant(e.Value, TypeString), nil

	default:
		return nil, fmt.Errorf("unsupported expression type: %T", expr)
	}
}

// callBuiltin calls a builtin function, using direct operation if available.
func (c *ASTToLIR) callBuiltin(builtin *BuiltinFunction, args []*ValueRef) *ValueRef {
	// If the builtin has a direct OpCode mapping, use it directly
	// This is an optimization - operators are syntactic sugar for function calls
	if builtin.OpCode != OpCall {
		// Use the direct operation
		switch builtin.OpCode {
		case OpAdd:
			return c.builder.Add(args[0], args[1], builtin.ReturnType)
		case OpSub:
			return c.builder.Sub(args[0], args[1], builtin.ReturnType)
		case OpMul:
			return c.builder.Mul(args[0], args[1], builtin.ReturnType)
		case OpDiv:
			return c.builder.Div(args[0], args[1], builtin.ReturnType)
		case OpMod:
			id := c.function.NextValueID()
			inst := NewInstruction(id, OpMod, builtin.ReturnType, args[0], args[1])
			c.builder.CurrentBlock.AddInstruction(inst)
			return NewValueRef(id, builtin.ReturnType)
		case OpEq:
			return c.builder.Eq(args[0], args[1], builtin.ReturnType)
		case OpNe:
			return c.builder.Ne(args[0], args[1], builtin.ReturnType)
		case OpLt:
			return c.builder.Lt(args[0], args[1], builtin.ReturnType)
		case OpLe:
			return c.builder.Le(args[0], args[1], builtin.ReturnType)
		case OpGt:
			return c.builder.Gt(args[0], args[1], builtin.ReturnType)
		case OpGe:
			return c.builder.Ge(args[0], args[1], builtin.ReturnType)
		case OpAnd:
			id := c.function.NextValueID()
			inst := NewInstruction(id, OpAnd, builtin.ReturnType, args[0], args[1])
			c.builder.CurrentBlock.AddInstruction(inst)
			return NewValueRef(id, builtin.ReturnType)
		case OpOr:
			id := c.function.NextValueID()
			inst := NewInstruction(id, OpOr, builtin.ReturnType, args[0], args[1])
			c.builder.CurrentBlock.AddInstruction(inst)
			return NewValueRef(id, builtin.ReturnType)
		case OpXor:
			id := c.function.NextValueID()
			inst := NewInstruction(id, OpXor, builtin.ReturnType, args[0], args[1])
			c.builder.CurrentBlock.AddInstruction(inst)
			return NewValueRef(id, builtin.ReturnType)
		case OpShl:
			id := c.function.NextValueID()
			inst := NewInstruction(id, OpShl, builtin.ReturnType, args[0], args[1])
			c.builder.CurrentBlock.AddInstruction(inst)
			return NewValueRef(id, builtin.ReturnType)
		case OpShr:
			id := c.function.NextValueID()
			inst := NewInstruction(id, OpShr, builtin.ReturnType, args[0], args[1])
			c.builder.CurrentBlock.AddInstruction(inst)
			return NewValueRef(id, builtin.ReturnType)
		default:
			// Fall back to function call
			return c.builder.Call(builtin.Name, args, builtin.ReturnType)
		}
	}

	// Fall back to function call for builtins without direct OpCode
	// This includes builtins like println that use OpCall
	return c.builder.Call(builtin.Name, args, builtin.ReturnType)
}
