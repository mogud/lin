package lir

import "fmt"

// BasicBlock represents a basic block in the control flow graph.
// A basic block is a sequence of instructions with a single entry and exit point.
type BasicBlock struct {
	ID           BlockID
	Name         string
	Instructions []*Instruction
	Predecessors []*BasicBlock
	Successors   []*BasicBlock
	Function     *Function
}

// BlockID is a unique identifier for a basic block.
type BlockID uint32

// NewBasicBlock creates a new basic block.
func NewBasicBlock(id BlockID, name string) *BasicBlock {
	return &BasicBlock{
		ID:           id,
		Name:         name,
		Instructions: make([]*Instruction, 0),
		Predecessors: make([]*BasicBlock, 0),
		Successors:   make([]*BasicBlock, 0),
	}
}

// AddInstruction adds an instruction to the basic block.
func (bb *BasicBlock) AddInstruction(inst *Instruction) {
	inst.Block = bb
	bb.Instructions = append(bb.Instructions, inst)
}

// AddPredecessor adds a predecessor block.
func (bb *BasicBlock) AddPredecessor(pred *BasicBlock) {
	bb.Predecessors = append(bb.Predecessors, pred)
}

// AddSuccessor adds a successor block.
func (bb *BasicBlock) AddSuccessor(succ *BasicBlock) {
	bb.Successors = append(bb.Successors, succ)
}

// IsTerminated returns true if the block has a terminator instruction.
func (bb *BasicBlock) IsTerminated() bool {
	if len(bb.Instructions) == 0 {
		return false
	}
	last := bb.Instructions[len(bb.Instructions)-1]
	return last.Op == OpJump || last.Op == OpJumpIf || last.Op == OpJumpIfNot || last.Op == OpReturn
}

// String returns a string representation of the basic block.
func (bb *BasicBlock) String() string {
	result := fmt.Sprintf("bb%d %s:\n", bb.ID, bb.Name)
	for _, inst := range bb.Instructions {
		result += fmt.Sprintf("  %s\n", inst.String())
	}
	return result
}
