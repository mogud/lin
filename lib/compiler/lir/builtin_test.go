package lir

import (
	"testing"
)

func TestBuiltinRegistry(t *testing.T) {
	reg := NewBuiltinRegistry()

	// Test that builtin functions are registered
	builtin := reg.Get("__add__")
	if builtin == nil {
		t.Fatal("__add__ builtin not found")
	}
	if builtin.ReturnType != TypeInt64 {
		t.Errorf("expected return type TypeInt64, got %v", builtin.ReturnType)
	}
	if len(builtin.ParamTypes) != 2 {
		t.Errorf("expected 2 parameters, got %d", len(builtin.ParamTypes))
	}
	if builtin.OpCode != OpAdd {
		t.Errorf("expected OpAdd, got %v", builtin.OpCode)
	}

	// Test operator to builtin mapping
	builtinName := reg.GetOperatorBuiltin("+")
	if builtinName != "__add__" {
		t.Errorf("expected __add__, got %s", builtinName)
	}

	builtinName = reg.GetOperatorBuiltin("*")
	if builtinName != "__mul__" {
		t.Errorf("expected __mul__, got %s", builtinName)
	}

	// Test IsBuiltin
	if !reg.IsBuiltin("__add__") {
		t.Error("__add__ should be a builtin")
	}
	if reg.IsBuiltin("unknown") {
		t.Error("unknown should not be a builtin")
	}
}
