package lir

import (
	"fmt"

	"github.com/mogud/lin/lib/compiler/types"
)

// Value represents a value in SSA form.
// In SSA, each value is assigned exactly once.
type Value interface {
	// ID returns the unique identifier of this value.
	ID() ValueID

	// Type returns the type of this value.
	Type() types.Type
}

// ValueID is a unique identifier for a value in SSA form.
type ValueID uint32

// Type is an alias for types.Type for backward compatibility.
// Use types.Type directly in new code.
type Type = types.Type

// Legacy type constants for backward compatibility.
// These map to the new type system.
const (
	TypeInvalid = types.TypeInvalid
	TypeBool    = types.TypeBool
	TypeInt8    = types.TypeInt8
	TypeInt16   = types.TypeInt16
	TypeInt32   = types.TypeInt32
	TypeInt64   = types.TypeInt64
	TypeInt128  = types.TypeInt128
	TypeInt     = types.TypeInt
	TypeUInt8   = types.TypeUInt8
	TypeUInt16  = types.TypeUInt16
	TypeUInt32  = types.TypeUInt32
	TypeUInt64  = types.TypeUInt64
	TypeUInt128 = types.TypeUInt128
	TypeUInt    = types.TypeUInt
	TypeFloat16 = types.TypeFloat16
	TypeFloat32 = types.TypeFloat32
	TypeFloat64 = types.TypeFloat64
	TypeChar    = types.TypeChar
	TypeString  = types.TypeString
	TypeAny     = types.TypeAny
	TypeNever   = types.TypeNever
	TypeUnit    = types.TypeUnit
)

// ValueRef represents a reference to a value.
// It can be either a constant or a variable (SSA value).
type ValueRef struct {
	IsConstant     bool
	Constant       int64      // For integer constants
	StringConstant string     // For string constants
	ValueID        ValueID    // For SSA values
	Type           types.Type // Type of the value
}

// NewConstant creates a new constant value reference.
func NewConstant(value int64, typ types.Type) *ValueRef {
	return &ValueRef{
		IsConstant: true,
		Constant:   value,
		Type:       typ,
	}
}

// NewStringConstant creates a new string constant value reference.
func NewStringConstant(value string, typ types.Type) *ValueRef {
	return &ValueRef{
		IsConstant:     true,
		StringConstant: value,
		Type:           typ,
	}
}

// NewValueRef creates a new SSA value reference.
func NewValueRef(id ValueID, typ types.Type) *ValueRef {
	return &ValueRef{
		IsConstant: false,
		ValueID:    id,
		Type:       typ,
	}
}

// String returns a string representation of the value reference.
func (v *ValueRef) String() string {
	if v.IsConstant {
		if v.Type == TypeString && v.StringConstant != "" {
			return fmt.Sprintf("%q", v.StringConstant)
		}
		return fmt.Sprintf("%d", v.Constant)
	}
	return fmt.Sprintf("v%d", v.ValueID)
}
