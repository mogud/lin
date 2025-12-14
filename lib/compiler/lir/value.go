package lir

import "fmt"

// Value represents a value in SSA form.
// In SSA, each value is assigned exactly once.
type Value interface {
	// ID returns the unique identifier of this value.
	ID() ValueID
	
	// Type returns the type of this value.
	Type() Type
}

// ValueID is a unique identifier for a value in SSA form.
type ValueID uint32

// Type represents a type in LIR.
type Type uint8

const (
	TypeInvalid Type = iota
	TypeInt64
	TypeInt32
	TypeInt16
	TypeInt8
	TypeUInt64
	TypeUInt32
	TypeUInt16
	TypeUInt8
	TypeFloat64
	TypeFloat32
	TypeBool
	TypeVoid
)

// String returns the string representation of a type.
func (t Type) String() string {
	switch t {
	case TypeInt64:
		return "i64"
	case TypeInt32:
		return "i32"
	case TypeInt16:
		return "i16"
	case TypeInt8:
		return "i8"
	case TypeUInt64:
		return "u64"
	case TypeUInt32:
		return "u32"
	case TypeUInt16:
		return "u16"
	case TypeUInt8:
		return "u8"
	case TypeFloat64:
		return "f64"
	case TypeFloat32:
		return "f32"
	case TypeBool:
		return "bool"
	case TypeVoid:
		return "void"
	default:
		return "invalid"
	}
}

// ValueRef represents a reference to a value.
// It can be either a constant or a variable (SSA value).
type ValueRef struct {
	IsConstant bool
	Constant   int64  // For integer constants
	ValueID    ValueID // For SSA values
	Type       Type
}

// NewConstant creates a new constant value reference.
func NewConstant(value int64, typ Type) *ValueRef {
	return &ValueRef{
		IsConstant: true,
		Constant:   value,
		Type:       typ,
	}
}

// NewValueRef creates a new SSA value reference.
func NewValueRef(id ValueID, typ Type) *ValueRef {
	return &ValueRef{
		IsConstant: false,
		ValueID:    id,
		Type:       typ,
	}
}

// String returns a string representation of the value reference.
func (v *ValueRef) String() string {
	if v.IsConstant {
		return fmt.Sprintf("%d", v.Constant)
	}
	return fmt.Sprintf("v%d", v.ValueID)
}

