package mir

import "fmt"

// Function represents a function in MIR.
type Function struct {
	Name         string
	Params       []*Parameter
	ReturnType   Type
	Blocks       []*BasicBlock
	EntryBlock   *BasicBlock
	ValueCounter ValueID // Counter for generating unique value IDs
	BlockCounter BlockID // Counter for generating unique block IDs
}

// Parameter represents a function parameter.
type Parameter struct {
	Name string
	Type Type
	ID   ValueID // SSA value ID for the parameter
}

// NewFunction creates a new function.
func NewFunction(name string, returnType Type) *Function {
	fn := &Function{
		Name:         name,
		ReturnType:   returnType,
		Params:       make([]*Parameter, 0),
		Blocks:       make([]*BasicBlock, 0),
		ValueCounter: 0,
		BlockCounter: 0,
	}

	// Create entry block
	entry := fn.NewBlock("entry")
	fn.EntryBlock = entry
	return fn
}

// AddParameter adds a parameter to the function.
func (f *Function) AddParameter(name string, typ Type) *Parameter {
	id := f.NextValueID()
	param := &Parameter{
		Name: name,
		Type: typ,
		ID:   id,
	}
	f.Params = append(f.Params, param)
	return param
}

// NewBlock creates a new basic block in this function.
func (f *Function) NewBlock(name string) *BasicBlock {
	id := f.NextBlockID()
	bb := NewBasicBlock(id, name)
	bb.Function = f
	f.Blocks = append(f.Blocks, bb)
	return bb
}

// NextValueID returns the next available value ID.
func (f *Function) NextValueID() ValueID {
	id := f.ValueCounter
	f.ValueCounter++
	return id
}

// NextBlockID returns the next available block ID.
func (f *Function) NextBlockID() BlockID {
	id := f.BlockCounter
	f.BlockCounter++
	return id
}

// String returns a string representation of the function.
func (f *Function) String() string {
	result := fmt.Sprintf("fn %s(", f.Name)
	for i, param := range f.Params {
		if i > 0 {
			result += ", "
		}
		result += fmt.Sprintf("%s: %s", param.Name, param.Type)
	}
	result += fmt.Sprintf(") -> %s {\n", f.ReturnType)

	for _, block := range f.Blocks {
		result += block.String()
	}

	result += "}\n"
	return result
}
