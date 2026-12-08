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
	BasicStringBuilder
	BasicTask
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
	TypChar          = &BasicType{Kind: BasicChar, Name: "Char"}
	TypString        = &BasicType{Kind: BasicString, Name: "String"}
	TypStringBuilder = &BasicType{Kind: BasicStringBuilder, Name: "StringBuilder"}
	TypTask          = &BasicType{Kind: BasicTask, Name: "Task"}
)

var builtinTypes = map[string]Type{
	"Unit":          TypUnit,
	"Bool":          TypBool,
	"I8":            TypI8,
	"I16":           TypI16,
	"I32":           TypI32,
	"I64":           TypI64,
	"U8":            TypU8,
	"U16":           TypU16,
	"U32":           TypU32,
	"U64":           TypU64,
	"F32":           TypF32,
	"F64":           TypF64,
	"Char":          TypChar,
	"String":        TypString,
	"StringBuilder": TypStringBuilder,
	"Task":          TypTask,
}

// ListType represents the built-in GC-managed dynamic list `List[T]` (reference semantics).
type ListType struct {
	Elem Type
}

func (t *ListType) String() string { return "List[" + t.Elem.String() + "]" }
func (*ListType) typeMarker()      {}

// SliceType represents the built-in 2-word zero-copy contiguous view `Slice[T]`.
type SliceType struct {
	Elem Type
}

func (t *SliceType) String() string { return "Slice[" + t.Elem.String() + "]" }
func (*SliceType) typeMarker()      {}

// MapType represents the built-in GC-managed hash map `Map[K, V]`.
type MapType struct {
	Key Type
	Val Type
}

func (t *MapType) String() string { return "Map[" + t.Key.String() + ", " + t.Val.String() + "]" }
func (*MapType) typeMarker()      {}

// SetType represents the built-in GC-managed hash set `Set[T]`.
type SetType struct {
	Elem Type
}

func (t *SetType) String() string { return "Set[" + t.Elem.String() + "]" }
func (*SetType) typeMarker()      {}

// ChannelType represents the built-in GC-managed concurrent channel `Channel[T]`.
type ChannelType struct {
	Elem Type
}

func (t *ChannelType) String() string { return "Channel[" + t.Elem.String() + "]" }
func (*ChannelType) typeMarker()      {}

// MutexType represents the built-in GC-managed mutex `Mutex[T]` wrapping a protected value.
type MutexType struct {
	Elem Type
}

func (t *MutexType) String() string { return "Mutex[" + t.Elem.String() + "]" }
func (*MutexType) typeMarker()      {}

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

// TypeParamType represents a declared generic type parameter `T` during single-pass checking.
type TypeParamType struct {
	Name        string
	Index       int
	Constraints []*TraitType
}

func (t *TypeParamType) String() string { return t.Name }
func (*TypeParamType) typeMarker()      {}

// StructType represents a named value struct (or a concrete instantiation of a generic struct).
type StructType struct {
	Name       string
	TypeParams []*TypeParamType
	Origin     *StructType // Non-nil when instantiated from a generic struct
	TypeArgs   []Type
	Fields     []FieldInfo
	Methods    map[string]*FuncSig
	Decl       *ast.StructDecl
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

// VariantInfo describes one resolved variant of an EnumType.
type VariantInfo struct {
	Name   string
	Tag    int
	Fields []Type
}

// EnumType represents a tagged union ADT (or a concrete instantiation of a generic enum).
type EnumType struct {
	Name       string
	TypeParams []*TypeParamType
	Origin     *EnumType // Non-nil when instantiated from a generic enum
	TypeArgs   []Type
	Variants   []VariantInfo
	Methods    map[string]*FuncSig
	Decl       *ast.EnumDecl
}

func (t *EnumType) String() string { return t.Name }
func (*EnumType) typeMarker()      {}

func (t *EnumType) VariantIndex(name string) int {
	for i, v := range t.Variants {
		if v.Name == name {
			return i
		}
	}
	return -1
}

// TraitType represents a declared trait interface.
type TraitType struct {
	Name      string
	Methods   []*FuncSig
	MethodMap map[string]*FuncSig
	Decl      *ast.TraitDecl
}

func (t *TraitType) String() string { return t.Name }
func (*TraitType) typeMarker()      {}

// DynType represents a dynamically dispatched trait object `dyn Trait`.
type DynType struct {
	Trait *TraitType
}

func (t *DynType) String() string { return "dyn " + t.Trait.Name }
func (*DynType) typeMarker()      {}

// FuncType represents a first-class function/closure type `(T1, T2) -> R`.
type FuncType struct {
	Params []Type
	Return Type
}

func (t *FuncType) String() string {
	parts := make([]string, len(t.Params))
	for i, p := range t.Params {
		parts[i] = p.String()
	}
	return fmt.Sprintf("(%s) -> %s", strings.Join(parts, ", "), t.Return.String())
}
func (*FuncType) typeMarker() {}

// TraitImpl records `impl Trait for Target`.
type TraitImpl struct {
	Trait   *TraitType
	Target  Type
	Methods map[string]*FuncSig
	Decl    *ast.ImplDecl
}

// FuncSig describes a resolved function or method signature.
type FuncSig struct {
	Name       string
	TypeParams []*TypeParamType
	Receiver   Type       // *StructType, *EnumType, or *TraitType
	Trait      *TraitType // Non-nil for methods inside `impl Trait for Target`
	Params     []ParamInfo
	Return     Type
	Decl       *ast.FuncDecl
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
	case *ListType:
		y, ok := b.(*ListType)
		return ok && Equal(x.Elem, y.Elem)
	case *SliceType:
		y, ok := b.(*SliceType)
		return ok && Equal(x.Elem, y.Elem)
	case *MapType:
		y, ok := b.(*MapType)
		return ok && Equal(x.Key, y.Key) && Equal(x.Val, y.Val)
	case *SetType:
		y, ok := b.(*SetType)
		return ok && Equal(x.Elem, y.Elem)
	case *ChannelType:
		y, ok := b.(*ChannelType)
		return ok && Equal(x.Elem, y.Elem)
	case *MutexType:
		y, ok := b.(*MutexType)
		return ok && Equal(x.Elem, y.Elem)
	case *StructType:
		y, ok := b.(*StructType)
		return ok && x == y
	case *EnumType:
		y, ok := b.(*EnumType)
		return ok && x == y
	case *TraitType:
		y, ok := b.(*TraitType)
		return ok && x == y
	case *DynType:
		y, ok := b.(*DynType)
		return ok && x.Trait == y.Trait
	case *TypeParamType:
		y, ok := b.(*TypeParamType)
		return ok && x == y
	case *FuncType:
		y, ok := b.(*FuncType)
		if !ok || len(x.Params) != len(y.Params) || !Equal(x.Return, y.Return) {
			return false
		}
		for i := range x.Params {
			if !Equal(x.Params[i], y.Params[i]) {
				return false
			}
		}
		return true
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
	case *EnumType:
		for _, variant := range v.Variants {
			for _, ft := range variant.Fields {
				if !isComparableVisited(ft, seen) {
					return false
				}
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
