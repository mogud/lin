package tir

import "lin/internal/diag"

// ValueID identifies a typed SSA value definition.
// ValueID 0 is reserved as "no value".
type ValueID uint32

type Type uint8

const (
	TypeInvalid Type = iota
	TypeInt
	TypeString
	TypeVoid
	TypeBool
	TypeUnit
	TypeNever
)

type Module struct {
	Functions []*Function
}

type Function struct {
	Name   string
	Blocks []*Block
}

type Block struct {
	ID     int
	Params []ValueID
	Instrs []Instr
}

type Instr interface {
	instrNode()
	Span() diag.Span
}

type ConstInt struct {
	Result ValueID
	Value  int64
	Ty     Type
	S      diag.Span
}

func (*ConstInt) instrNode() {}
func (i *ConstInt) Span() diag.Span { return i.S }

type ConstString struct {
	Result ValueID
	Value  string
	Ty     Type
	S      diag.Span
}

func (*ConstString) instrNode() {}
func (i *ConstString) Span() diag.Span { return i.S }

type ConstBool struct {
	Result ValueID
	Value  bool
	Ty     Type
	S      diag.Span
}

func (*ConstBool) instrNode() {}
func (i *ConstBool) Span() diag.Span { return i.S }

type ConstUnit struct {
	Result ValueID
	Ty     Type
	S      diag.Span
}

func (*ConstUnit) instrNode() {}
func (i *ConstUnit) Span() diag.Span { return i.S }

type ConstNever struct {
	Result ValueID
	Ty     Type
	S      diag.Span
}

func (*ConstNever) instrNode() {}
func (i *ConstNever) Span() diag.Span { return i.S }

type BinOp struct {
	Result ValueID
	Op     string
	Left   ValueID
	Right  ValueID
	Ty     Type
	S      diag.Span
}

func (*BinOp) instrNode() {}
func (i *BinOp) Span() diag.Span { return i.S }

type Ref struct {
	Result ValueID
	Name   string
	Ty     Type
	S      diag.Span
}

func (*Ref) instrNode() {}
func (i *Ref) Span() diag.Span { return i.S }

type Call struct {
	Result        ValueID
	Callee        string
	Args          []ValueID
	RetTy         Type
	IsBracketCall bool
	S             diag.Span
}

func (*Call) instrNode() {}
func (i *Call) Span() diag.Span { return i.S }

type Return struct {
	Value *ValueID
	Ty    Type
	S     diag.Span
}

func (*Return) instrNode() {}
func (i *Return) Span() diag.Span { return i.S }

// Br jumps to Target block, passing Args into that block's Params (by position).
type Br struct {
	Target int
	Args   []ValueID
	S      diag.Span
}

func (*Br) instrNode() {}
func (i *Br) Span() diag.Span { return i.S }

// CondBr branches on Cond (must be Bool).
type CondBr struct {
	Cond ValueID
	Then int
	Else int
	S    diag.Span
}

func (*CondBr) instrNode() {}
func (i *CondBr) Span() diag.Span { return i.S }
