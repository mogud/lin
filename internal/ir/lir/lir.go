package lir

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
}

type ConstInt struct {
	Result ValueID
	Value  int64
}

func (*ConstInt) instrNode() {}

type ConstString struct {
	Result ValueID
	Value  string
}

func (*ConstString) instrNode() {}

type Call struct {
	Result        ValueID
	Callee        string
	Args          []ValueID
	IsBracketCall bool
}

func (*Call) instrNode() {}

type Return struct {
	Value ValueID
}

func (*Return) instrNode() {}

