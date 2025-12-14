package lir

import "github.com/mogud/lin/lib/compiler/types"

// BuiltinFunction represents a built-in function in LIR.
type BuiltinFunction struct {
	Name       string
	ParamTypes []types.Type
	ReturnType types.Type
	OpCode     OpCode // Optional: if set, this builtin maps to a direct operation
}

// BuiltinRegistry manages built-in functions.
type BuiltinRegistry struct {
	builtins map[string]*BuiltinFunction
}

// NewBuiltinRegistry creates a new builtin registry with default builtins.
func NewBuiltinRegistry() *BuiltinRegistry {
	reg := &BuiltinRegistry{
		builtins: make(map[string]*BuiltinFunction),
	}
	reg.initDefaults()
	return reg
}

// initDefaults initializes default built-in functions for operators.
func (r *BuiltinRegistry) initDefaults() {
	// Arithmetic operators
	r.Register("__add__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpAdd)
	r.Register("__sub__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpSub)
	r.Register("__mul__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpMul)
	r.Register("__div__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpDiv)
	r.Register("__mod__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpMod)

	// Comparison operators
	r.Register("__eq__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpEq)
	r.Register("__ne__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpNe)
	r.Register("__lt__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpLt)
	r.Register("__le__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpLe)
	r.Register("__gt__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpGt)
	r.Register("__ge__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpGe)

	// Bitwise operators
	r.Register("__and__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpAnd)
	r.Register("__or__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpOr)
	r.Register("__xor__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpXor)
	r.Register("__shl__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpShl)
	r.Register("__shr__", []Type{TypeInt64, TypeInt64}, TypeInt64, OpShr)

	// Built-in functions
	// println accepts a String and returns Unit
	r.Register("println", []Type{TypeString}, TypeUnit, OpCall)
}

// Register registers a built-in function.
func (r *BuiltinRegistry) Register(name string, paramTypes []types.Type, returnType types.Type, opCode OpCode) {
	r.builtins[name] = &BuiltinFunction{
		Name:       name,
		ParamTypes: paramTypes,
		ReturnType: returnType,
		OpCode:     opCode,
	}
}

// Get returns a built-in function by name, or nil if not found.
func (r *BuiltinRegistry) Get(name string) *BuiltinFunction {
	return r.builtins[name]
}

// IsBuiltin checks if a function name is a built-in.
func (r *BuiltinRegistry) IsBuiltin(name string) bool {
	_, ok := r.builtins[name]
	return ok
}

// GetOperatorBuiltin returns the built-in function name for an operator.
func (r *BuiltinRegistry) GetOperatorBuiltin(op string) string {
	switch op {
	case "+":
		return "__add__"
	case "-":
		return "__sub__"
	case "*":
		return "__mul__"
	case "/":
		return "__div__"
	case "%":
		return "__mod__"
	case "==":
		return "__eq__"
	case "!=":
		return "__ne__"
	case "<":
		return "__lt__"
	case "<=":
		return "__le__"
	case ">":
		return "__gt__"
	case ">=":
		return "__ge__"
	case "&":
		return "__and__"
	case "|":
		return "__or__"
	case "^":
		return "__xor__"
	case "<<":
		return "__shl__"
	case ">>":
		return "__shr__"
	default:
		return ""
	}
}
