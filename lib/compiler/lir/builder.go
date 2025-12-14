package lir

// Builder provides a convenient API for building LIR instructions.
type Builder struct {
	CurrentBlock *BasicBlock
	Function     *Function
}

// NewBuilder creates a new builder for the given function and block.
func NewBuilder(fn *Function, block *BasicBlock) *Builder {
	return &Builder{
		CurrentBlock: block,
		Function:     fn,
	}
}

// SetBlock sets the current basic block.
func (b *Builder) SetBlock(block *BasicBlock) {
	b.CurrentBlock = block
}

// Add creates an add instruction.
func (b *Builder) Add(left, right *ValueRef, typ Type) *ValueRef {
	id := b.Function.NextValueID()
	inst := NewInstruction(id, OpAdd, typ, left, right)
	b.CurrentBlock.AddInstruction(inst)
	return NewValueRef(id, typ)
}

// Sub creates a subtract instruction.
func (b *Builder) Sub(left, right *ValueRef, typ Type) *ValueRef {
	id := b.Function.NextValueID()
	inst := NewInstruction(id, OpSub, typ, left, right)
	b.CurrentBlock.AddInstruction(inst)
	return NewValueRef(id, typ)
}

// Mul creates a multiply instruction.
func (b *Builder) Mul(left, right *ValueRef, typ Type) *ValueRef {
	id := b.Function.NextValueID()
	inst := NewInstruction(id, OpMul, typ, left, right)
	b.CurrentBlock.AddInstruction(inst)
	return NewValueRef(id, typ)
}

// Div creates a divide instruction.
func (b *Builder) Div(left, right *ValueRef, typ Type) *ValueRef {
	id := b.Function.NextValueID()
	inst := NewInstruction(id, OpDiv, typ, left, right)
	b.CurrentBlock.AddInstruction(inst)
	return NewValueRef(id, typ)
}

// Return creates a return instruction.
func (b *Builder) Return(value *ValueRef) {
	id := b.Function.NextValueID()
	inst := NewInstruction(id, OpReturn, TypeVoid, value)
	b.CurrentBlock.AddInstruction(inst)
}

// Jump creates a jump instruction.
func (b *Builder) Jump(target *BasicBlock) {
	id := b.Function.NextValueID()
	blockRef := NewConstant(int64(target.ID), TypeInt32)
	inst := NewInstruction(id, OpJump, TypeVoid, blockRef)
	b.CurrentBlock.AddInstruction(inst)
	b.CurrentBlock.AddSuccessor(target)
	target.AddPredecessor(b.CurrentBlock)
}

// JumpIf creates a conditional jump instruction.
func (b *Builder) JumpIf(cond *ValueRef, thenBlock, elseBlock *BasicBlock) {
	id := b.Function.NextValueID()
	thenRef := NewConstant(int64(thenBlock.ID), TypeInt32)
	elseRef := NewConstant(int64(elseBlock.ID), TypeInt32)
	inst := NewInstruction(id, OpJumpIf, TypeVoid, cond, thenRef, elseRef)
	b.CurrentBlock.AddInstruction(inst)
	b.CurrentBlock.AddSuccessor(thenBlock)
	b.CurrentBlock.AddSuccessor(elseBlock)
	thenBlock.AddPredecessor(b.CurrentBlock)
	elseBlock.AddPredecessor(b.CurrentBlock)
}

// Eq creates an equality comparison instruction.
func (b *Builder) Eq(left, right *ValueRef, typ Type) *ValueRef {
	id := b.Function.NextValueID()
	inst := NewInstruction(id, OpEq, TypeBool, left, right)
	b.CurrentBlock.AddInstruction(inst)
	return NewValueRef(id, TypeBool)
}

// Ne creates a not-equal comparison instruction.
func (b *Builder) Ne(left, right *ValueRef, typ Type) *ValueRef {
	id := b.Function.NextValueID()
	inst := NewInstruction(id, OpNe, TypeBool, left, right)
	b.CurrentBlock.AddInstruction(inst)
	return NewValueRef(id, TypeBool)
}

// Lt creates a less-than comparison instruction.
func (b *Builder) Lt(left, right *ValueRef, typ Type) *ValueRef {
	id := b.Function.NextValueID()
	inst := NewInstruction(id, OpLt, TypeBool, left, right)
	b.CurrentBlock.AddInstruction(inst)
	return NewValueRef(id, TypeBool)
}

// Le creates a less-than-or-equal comparison instruction.
func (b *Builder) Le(left, right *ValueRef, typ Type) *ValueRef {
	id := b.Function.NextValueID()
	inst := NewInstruction(id, OpLe, TypeBool, left, right)
	b.CurrentBlock.AddInstruction(inst)
	return NewValueRef(id, TypeBool)
}

// Gt creates a greater-than comparison instruction.
func (b *Builder) Gt(left, right *ValueRef, typ Type) *ValueRef {
	id := b.Function.NextValueID()
	inst := NewInstruction(id, OpGt, TypeBool, left, right)
	b.CurrentBlock.AddInstruction(inst)
	return NewValueRef(id, TypeBool)
}

// Ge creates a greater-than-or-equal comparison instruction.
func (b *Builder) Ge(left, right *ValueRef, typ Type) *ValueRef {
	id := b.Function.NextValueID()
	inst := NewInstruction(id, OpGe, TypeBool, left, right)
	b.CurrentBlock.AddInstruction(inst)
	return NewValueRef(id, TypeBool)
}

// Phi creates a phi node (SSA merge point).
func (b *Builder) Phi(typ Type, values []*ValueRef, blocks []*BasicBlock) *ValueRef {
	if len(values) != len(blocks) {
		panic("phi node: number of values must match number of blocks")
	}

	id := b.Function.NextValueID()
	operands := make([]*ValueRef, 0, len(values)*2)
	for i := range values {
		operands = append(operands, values[i])
		blockRef := NewConstant(int64(blocks[i].ID), TypeInt32)
		operands = append(operands, blockRef)
	}

	inst := NewInstruction(id, OpPhi, typ, operands...)
	b.CurrentBlock.AddInstruction(inst)
	return NewValueRef(id, typ)
}

// Call creates a function call instruction.
// funcName is the name of the function to call.
// args are the arguments to pass to the function.
// returnType is the return type of the function.
func (b *Builder) Call(funcName string, args []*ValueRef, returnType Type) *ValueRef {
	id := b.Function.NextValueID()
	// For function calls, we'll use a special convention:
	// The first operand is a constant string reference to the function name
	// (for now, we'll use a placeholder value ID that represents the function name)
	// Followed by the actual arguments
	operands := make([]*ValueRef, 0, len(args)+1)
	// TODO: In a full implementation, we'd need a way to represent function names
	// For now, we'll use a special convention where we store the function name
	// in the instruction somehow, or use a different approach
	operands = append(operands, args...)

	inst := NewInstruction(id, OpCall, returnType, operands...)
	b.CurrentBlock.AddInstruction(inst)
	return NewValueRef(id, returnType)
}
