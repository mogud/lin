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

// Block is a CFG node: phis are represented as block parameters (incoming values from Br).
type Block struct {
	ID     int
	Params []ValueID // SSA names for incoming values (one per Br arg at matching index)
	Instrs []Instr
	Term   Terminator
}

type Instr interface {
	instrNode()
	Span() diag.Span
}

// Terminator ends a basic block.
type Terminator interface {
	termNode()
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

// ConstBool lowers boolean literals true/false (MVP).
type ConstBool struct {
	Result ValueID
	Value  bool
	S      diag.Span
}

func (*ConstBool) instrNode() {}
func (i *ConstBool) Span() diag.Span {
	return i.S
}

// ConstUnit is the SSA value for the unit type () (MVP).
type ConstUnit struct {
	Result ValueID
	S      diag.Span
}

func (*ConstUnit) instrNode() {}
func (i *ConstUnit) Span() diag.Span {
	return i.S
}

// ConstNever is a zero-runtime token value with type Never (e.g. tests, unreachable arms).
type ConstNever struct {
	Result ValueID
	S      diag.Span
}

func (*ConstNever) instrNode() {}
func (i *ConstNever) Span() diag.Span {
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

// Br jumps to Target block, passing Args into that block's Params (by position).
type Br struct {
	Target int
	Args   []ValueID
	S      diag.Span
}

func (*Br) termNode() {}
func (i *Br) Span() diag.Span {
	return i.S
}

// CondBr branches on Cond (Bool SSA value).
type CondBr struct {
	Cond ValueID
	Then int
	Else int
	// CondSpan is the source span of the condition expression (for diagnostics). If zero, use S.
	CondSpan diag.Span
	S        diag.Span
}

func (*CondBr) termNode() {}
func (i *CondBr) Span() diag.Span {
	return i.S
}

// Return terminates the function with Value.
type Return struct {
	Value ValueID
	S     diag.Span
}

func (*Return) termNode() {}
func (i *Return) Span() diag.Span {
	return i.S
}
