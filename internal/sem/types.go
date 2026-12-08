package sem

import (
	"fmt"
	"strings"

	"lin/internal/ast"
)

// Type is the canonical semantic type representation.
type Type interface {
	String() string
	typeMarker()
}

type BasicKind uint8

const (
	BasicInvalid BasicKind = iota
	BasicUnit
	BasicBool
	BasicI8
	BasicI16
	BasicI32
	BasicI64
	BasicU8
	BasicU16
	BasicU32
	BasicU64
	BasicF32
	BasicF64
	BasicChar
	BasicString
)

type BasicType struct {
	Kind BasicKind
	Name string
}

func (t *BasicType) String() string { return t.Name }
func (*BasicType) typeMarker()      {}

var (
	TypInvalid = &BasicType{Kind: BasicInvalid, Name: "<invalid>"}
	TypUnit    = &BasicType{Kind: BasicUnit, Name: "Unit"}
	TypBool    = &BasicType{Kind: BasicBool, Name: "Bool"}
	TypI8      = &BasicType{Kind: BasicI8, Name: "I8"}
	TypI16     = &BasicType{Kind: BasicI16, Name: "I16"}
	TypI32     = &BasicType{Kind: BasicI32, Name: "I32"}
	TypI64     = &BasicType{Kind: BasicI64, Name: "I64"}
	TypU8      = &BasicType{Kind: BasicU8, Name: "U8"}
	TypU16     = &BasicType{Kind: BasicU16, Name: "U16"}
	TypU32     = &BasicType{Kind: BasicU32, Name: "U32"}
	TypU64     = &BasicType{Kind: BasicU64, Name: "U64"}
	TypF32     = &BasicType{Kind: BasicF32, Name: "F32"}
	TypF64     = &BasicType{Kind: BasicF64, Name: "F64"}
	TypChar    = &BasicType{Kind: BasicChar, Name: "Char"}
	TypString  = &BasicType{Kind: BasicString, Name: "String"}
)

var builtinTypes = map[string]Type{
	"Unit":   TypUnit,
	"Bool":   TypBool,
	"I8":     TypI8,
	"I16":    TypI16,
	"I32":    TypI32,
	"I64":    TypI64,
	"U8":     TypU8,
	"U16":    TypU16,
	"U32":    TypU32,
	"U64":    TypU64,
	"F32":    TypF32,
	"F64":    TypF64,
	"Char":   TypChar,
	"String": TypString,
}

// PointerType represents a GC-managed pointer `*T`.
type PointerType struct {
	Elem Type
}

func (t *PointerType) String() string { return "*" + t.Elem.String() }
func (*PointerType) typeMarker()      {}

// FieldInfo describes one resolved field of a StructType.
type FieldInfo struct {
	Name string
	Type Type
	Pub  bool
}

// StructType represents a named value struct.
type StructType struct {
	Name    string
	Fields  []FieldInfo
	Methods map[string]*FuncSig
	Decl    *ast.StructDecl
}

func (t *StructType) String() string { return t.Name }
func (*StructType) typeMarker()      {}

func (t *StructType) FieldIndex(name string) int {
	for i, f := range t.Fields {
		if f.Name == name {
			return i
		}
	}
	return -1
}

// ParamInfo describes one resolved parameter in a FuncSig.
type ParamInfo struct {
	Name   string
	Type   Type
	IsVar  bool
	IsSelf bool
}

// FuncSig describes a resolved function or method signature.
type FuncSig struct {
	Name     string
	Receiver *StructType // Non-nil for methods inside `impl Struct { ... }`
	Params   []ParamInfo
	Return   Type
	Decl     *ast.FuncDecl
}

func (f *FuncSig) String() string {
	var parts []string
	for _, p := range f.Params {
		if p.IsVar {
			parts = append(parts, "var "+p.Type.String())
		} else {
			parts = append(parts, p.Type.String())
		}
	}
	return fmt.Sprintf("(%s) -> %s", strings.Join(parts, ", "), f.Return.String())
}

// Equal reports structural equality of two resolved types.
func Equal(a, b Type) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a == TypInvalid || b == TypInvalid {
		return true
	}
	switch x := a.(type) {
	case *BasicType:
		y, ok := b.(*BasicType)
		return ok && x.Kind == y.Kind
	case *PointerType:
		y, ok := b.(*PointerType)
		return ok && Equal(x.Elem, y.Elem)
	case *StructType:
		y, ok := b.(*StructType)
		return ok && x == y
	default:
		return false
	}
}

func IsInteger(t Type) bool {
	b, ok := t.(*BasicType)
	if !ok {
		return false
	}
	return b.Kind >= BasicI8 && b.Kind <= BasicU64
}

func IsFloat(t Type) bool {
	b, ok := t.(*BasicType)
	if !ok {
		return false
	}
	return b.Kind == BasicF32 || b.Kind == BasicF64
}

func IsNumeric(t Type) bool {
	return IsInteger(t) || IsFloat(t)
}

// IsComparable reports whether values of type t support default `==` / `!=`.
func IsComparable(t Type) bool {
	return isComparableVisited(t, map[*StructType]bool{})
}

func isComparableVisited(t Type, seen map[*StructType]bool) bool {
	switch v := t.(type) {
	case *BasicType:
		return v.Kind != BasicUnit
	case *PointerType:
		return true
	case *StructType:
		if seen[v] {
			return true
		}
		seen[v] = true
		for _, f := range v.Fields {
			if !isComparableVisited(f.Type, seen) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func numericSuffixType(suffix string, isFloat bool) Type {
	switch suffix {
	case "":
		if isFloat {
			return TypF64
		}
		return TypI64
	case "i8":
		return TypI8
	case "i16":
		return TypI16
	case "i32":
		return TypI32
	case "i64":
		return TypI64
	case "u8":
		return TypU8
	case "u16":
		return TypU16
	case "u32":
		return TypU32
	case "u64":
		return TypU64
	case "f32":
		return TypF32
	case "f64":
		return TypF64
	default:
		return TypInvalid
	}
}
