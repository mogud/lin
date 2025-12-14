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
// A Lin source file consists of function declarations.
// The main function (if present) is the entry point, has no parameters, and returns Int.
func (c *ASTToLIR) Convert(ast *parser.AST) (*LIR, error) {
	if ast == nil || len(ast.Declarations) == 0 {
		return c.lir, nil
	}

	// Convert all function declarations
	for _, decl := range ast.Declarations {
		funcDecl, ok := decl.(*parser.FunctionDecl)
		if !ok {
			return nil, fmt.Errorf("unsupported declaration type: %T", decl)
		}

		// Convert function declaration to LIR function
		err := c.convertFunctionDecl(funcDecl)
		if err != nil {
			return nil, fmt.Errorf("failed to convert function %s: %w", funcDecl.Name, err)
		}
	}

	return c.lir, nil
}

// convertFunctionDecl converts a function declaration to LIR.
func (c *ASTToLIR) convertFunctionDecl(funcDecl *parser.FunctionDecl) error {
	// Create LIR function
	returnType := c.typeToLIR(funcDecl.ReturnType)
	c.function = NewFunction(funcDecl.Name, returnType)
	c.builder = NewBuilder(c.function, c.function.EntryBlock)

	// Add parameters
	for _, param := range funcDecl.Parameters {
		paramType := c.typeToLIR(param.Type)
		c.function.AddParameter(param.Name, paramType)
	}

	// Convert function body
	if funcDecl.Body != nil {
		// Check if body is a ReturnExpr
		if returnExpr, ok := funcDecl.Body.(*parser.ReturnExpr); ok {
			// Return expression: convert the value and return it
			result, err := c.convertExpr(returnExpr.Value)
			if err != nil {
				return fmt.Errorf("failed to convert return value: %w", err)
			}
			c.builder.Return(result)
		} else {
			// Regular expression or BlockExpr: convert and return
			result, err := c.convertExpr(funcDecl.Body)
			if err != nil {
				return fmt.Errorf("failed to convert function body: %w", err)
			}
			c.builder.Return(result)
		}
	} else {
		// Empty body -> returns Unit
		if returnType == TypeUnit {
			c.builder.Return(nil) // Unit return
		} else {
			// Non-Unit return type with empty body is an error
			return fmt.Errorf("function with non-Unit return type must have a body")
		}
	}

	// Add function to LIR
	c.lir.AddFunction(c.function)

	return nil
}

// typeToLIR converts a parser type to LIR type.
func (c *ASTToLIR) typeToLIR(typ types.Type) Type {
	return Type(typ) // Types are the same
}

// getZeroValue returns a zero value for the given type.
func (c *ASTToLIR) getZeroValue(typ Type) *ValueRef {
	switch typ {
	case TypeInt8, TypeInt16, TypeInt32, TypeInt64, TypeInt128, TypeInt,
		TypeUInt8, TypeUInt16, TypeUInt32, TypeUInt64, TypeUInt128, TypeUInt:
		return NewConstant(0, typ)
	case TypeBool:
		return NewConstant(0, typ) // false is 0
	case TypeString:
		return NewStringConstant("", typ)
	case TypeUnit:
		// Unit has no value - return nil (handled specially in Return)
		return nil
	default:
		return NewConstant(0, TypeInt64)
	}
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

	case *parser.ReturnExpr:
		// ReturnExpr should not appear in convertExpr - it's handled in convertFunctionDecl
		// But if it does, convert the value
		return c.convertExpr(e.Value)

	case *parser.BlockExpr:
		// BlockExpr: execute all expressions, return the last one's value
		if len(e.Expressions) == 0 {
			return nil, fmt.Errorf("BlockExpr must have at least one expression")
		}
		// Convert all expressions (side effects)
		for i := 0; i < len(e.Expressions)-1; i++ {
			_, err := c.convertExpr(e.Expressions[i])
			if err != nil {
				return nil, fmt.Errorf("failed to convert expression in block: %w", err)
			}
		}
		// Return the last expression's value
		return c.convertExpr(e.Expressions[len(e.Expressions)-1])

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
