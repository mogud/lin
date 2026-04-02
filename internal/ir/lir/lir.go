package lir

import "lin/internal/diag"

// ValueID identifies an SSA value definition.
// ValueID 0 is reserved as "no value".
type ValueID uint32

type Module struct {
	Functions []*Function
}

type Function struct {
	Name   string
	Blocks []*Block
}

type Block struct {
	ID     int
	Instrs []Instr
}

type Instr interface {
	instrNode()
	Span() diag.Span
}

// Ref is a symbolic reference to a value (variable/constant/function value).
// For MVP, it's primarily used to represent identifiers in expression position
// so semantic analysis can report undefined symbols.
type Ref struct {
	Result ValueID
	Name   string
	S      diag.Span
}

func (*Ref) instrNode() {}
func (i *Ref) Span() diag.Span {
	return i.S
}

type ConstInt struct {
	Result ValueID
	Value  int64
	S      diag.Span
}

func (*ConstInt) instrNode() {}
func (i *ConstInt) Span() diag.Span {
	return i.S
}

type ConstString struct {
	Result ValueID
	Value  string
	S      diag.Span
}

func (*ConstString) instrNode() {}
func (i *ConstString) Span() diag.Span {
	return i.S
}

type BinOp struct {
	Result ValueID
	Op     string
	Left   ValueID
	Right  ValueID
	S      diag.Span
}

func (*BinOp) instrNode() {}
func (i *BinOp) Span() diag.Span {
	return i.S
}

type Call struct {
	Result        ValueID
	Callee        string
	Args          []ValueID
	IsBracketCall bool
	S             diag.Span
}

func (*Call) instrNode() {}
func (i *Call) Span() diag.Span {
	return i.S
}

type Return struct {
	Value ValueID
	S     diag.Span
}

func (*Return) instrNode() {}
func (i *Return) Span() diag.Span {
	return i.S
}

