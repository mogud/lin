package types

import "fmt"

// Type represents a type in the lin type system.
// lin is statically typed.
type Type uint16

const (
	// Invalid type
	TypeInvalid Type = iota

	// Boolean type
	TypeBool

	// Signed integer types
	TypeInt8
	TypeInt16
	TypeInt32
	TypeInt64
	TypeInt128
	TypeInt // Platform-dependent signed integer (typically Int64)

	// Unsigned integer types
	TypeUInt8
	TypeUInt16
	TypeUInt32
	TypeUInt64
	TypeUInt128
	TypeUInt // Platform-dependent unsigned integer (typically UInt64)

	// Floating point types
	TypeFloat16
	TypeFloat32
	TypeFloat64

	// Character type (can hold a Unicode code point)
	TypeChar

	// String type (supports interpolation)
	TypeString

	// Special types
	TypeAny   // Top type: can hold any value
	TypeNever // Bottom type: represents unreachable code
	TypeUnit  // Unit type: represents no meaningful value (like void, but as a type)
)

// String returns the string representation of a type.
func (t Type) String() string {
	switch t {
	case TypeInvalid:
		return "Invalid"
	case TypeBool:
		return "Bool"
	case TypeInt8:
		return "Int8"
	case TypeInt16:
		return "Int16"
	case TypeInt32:
		return "Int32"
	case TypeInt64:
		return "Int64"
	case TypeInt128:
		return "Int128"
	case TypeInt:
		return "Int"
	case TypeUInt8:
		return "UInt8"
	case TypeUInt16:
		return "UInt16"
	case TypeUInt32:
		return "UInt32"
	case TypeUInt64:
		return "UInt64"
	case TypeUInt128:
		return "UInt128"
	case TypeUInt:
		return "UInt"
	case TypeFloat16:
		return "Float16"
	case TypeFloat32:
		return "Float32"
	case TypeFloat64:
		return "Float64"
	case TypeChar:
		return "Char"
	case TypeString:
		return "String"
	case TypeAny:
		return "Any"
	case TypeNever:
		return "Never"
	case TypeUnit:
		return "Unit"
	default:
		return fmt.Sprintf("Unknown(%d)", t)
	}
}

// IsInteger returns true if the type is an integer type (signed or unsigned).
func (t Type) IsInteger() bool {
	return (t >= TypeInt8 && t <= TypeInt) || (t >= TypeUInt8 && t <= TypeUInt)
}

// IsSignedInteger returns true if the type is a signed integer type.
func (t Type) IsSignedInteger() bool {
	return t >= TypeInt8 && t <= TypeInt
}

// IsUnsignedInteger returns true if the type is an unsigned integer type.
func (t Type) IsUnsignedInteger() bool {
	return t >= TypeUInt8 && t <= TypeUInt
}

// IsFloat returns true if the type is a floating point type.
func (t Type) IsFloat() bool {
	return t >= TypeFloat16 && t <= TypeFloat64
}

// IsNumeric returns true if the type is a numeric type (integer or float).
func (t Type) IsNumeric() bool {
	return t.IsInteger() || t.IsFloat()
}

// Size returns the size in bytes of the type.
// Returns 0 for variable-size types like String.
func (t Type) Size() int {
	switch t {
	case TypeBool:
		return 1
	case TypeInt8, TypeUInt8:
		return 1
	case TypeInt16, TypeUInt16, TypeFloat16:
		return 2
	case TypeInt32, TypeUInt32, TypeFloat32:
		return 4
	case TypeInt64, TypeUInt64, TypeFloat64:
		return 8
	case TypeInt128, TypeUInt128:
		return 16
	case TypeInt, TypeUInt:
		// Platform-dependent, typically 8 bytes (64-bit)
		return 8
	case TypeChar:
		// Char holds a Unicode code point (U+0000 to U+10FFFF)
		// Typically stored as 32-bit (4 bytes) to accommodate all code points
		return 4
	case TypeString:
		// Variable size, return 0
		return 0
	case TypeAny:
		// Any type can hold any value, size depends on the actual value
		return 0
	case TypeNever:
		// Never type represents unreachable code, no size
		return 0
	case TypeUnit:
		// Unit type has no meaningful value, but still takes 0 bytes
		return 0
	default:
		return 0
	}
}
