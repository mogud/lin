package types

import (
	"testing"
)

func TestTypeString(t *testing.T) {
	tests := []struct {
		typ      Type
		expected string
	}{
		{TypeBool, "Bool"},
		{TypeInt8, "Int8"},
		{TypeInt16, "Int16"},
		{TypeInt32, "Int32"},
		{TypeInt64, "Int64"},
		{TypeInt128, "Int128"},
		{TypeInt, "Int"},
		{TypeUInt8, "UInt8"},
		{TypeUInt16, "UInt16"},
		{TypeUInt32, "UInt32"},
		{TypeUInt64, "UInt64"},
		{TypeUInt128, "UInt128"},
		{TypeUInt, "UInt"},
		{TypeFloat16, "Float16"},
		{TypeFloat32, "Float32"},
		{TypeFloat64, "Float64"},
		{TypeChar, "Char"},
		{TypeString, "String"},
		{TypeAny, "Any"},
		{TypeNever, "Never"},
		{TypeUnit, "Unit"},
	}

	for _, test := range tests {
		result := test.typ.String()
		if result != test.expected {
			t.Errorf("Type.String() for %v: expected %s, got %s", test.typ, test.expected, result)
		}
	}
}

func TestTypeIsInteger(t *testing.T) {
	if !TypeInt8.IsInteger() {
		t.Error("TypeInt8 should be an integer type")
	}
	if !TypeInt.IsInteger() {
		t.Error("TypeInt should be an integer type")
	}
	if !TypeUInt64.IsInteger() {
		t.Error("TypeUInt64 should be an integer type")
	}
	if TypeBool.IsInteger() {
		t.Error("TypeBool should not be an integer type")
	}
	if TypeFloat32.IsInteger() {
		t.Error("TypeFloat32 should not be an integer type")
	}
}

func TestTypeIsFloat(t *testing.T) {
	if !TypeFloat32.IsFloat() {
		t.Error("TypeFloat32 should be a float type")
	}
	if !TypeFloat64.IsFloat() {
		t.Error("TypeFloat64 should be a float type")
	}
	if TypeInt64.IsFloat() {
		t.Error("TypeInt64 should not be a float type")
	}
}

func TestTypeSize(t *testing.T) {
	if TypeInt8.Size() != 1 {
		t.Errorf("TypeInt8.Size() should be 1, got %d", TypeInt8.Size())
	}
	if TypeInt64.Size() != 8 {
		t.Errorf("TypeInt64.Size() should be 8, got %d", TypeInt64.Size())
	}
	if TypeInt128.Size() != 16 {
		t.Errorf("TypeInt128.Size() should be 16, got %d", TypeInt128.Size())
	}
	if TypeChar.Size() != 4 {
		t.Errorf("TypeChar.Size() should be 4, got %d", TypeChar.Size())
	}
	if TypeString.Size() != 0 {
		t.Errorf("TypeString.Size() should be 0 (variable size), got %d", TypeString.Size())
	}
}

