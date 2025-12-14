package lir

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLIR(t *testing.T) {
	lir := NewLIR()
	require.NotNil(t, lir)
	assert.Empty(t, lir.Functions)
}

func TestNewFunction(t *testing.T) {
	fn := NewFunction("test", TypeInt64)
	require.NotNil(t, fn)
	assert.Equal(t, "test", fn.Name)
	assert.Equal(t, TypeInt64, fn.ReturnType)
	assert.NotNil(t, fn.EntryBlock)
	assert.Equal(t, "entry", fn.EntryBlock.Name)
}

func TestFunctionAddParameter(t *testing.T) {
	fn := NewFunction("test", TypeInt64)
	param := fn.AddParameter("x", TypeInt64)
	
	require.NotNil(t, param)
	assert.Equal(t, "x", param.Name)
	assert.Equal(t, TypeInt64, param.Type)
	assert.Equal(t, ValueID(0), param.ID)
	assert.Len(t, fn.Params, 1)
}

func TestFunctionNewBlock(t *testing.T) {
	fn := NewFunction("test", TypeInt64)
	bb := fn.NewBlock("loop")
	
	require.NotNil(t, bb)
	assert.Equal(t, "loop", bb.Name)
	assert.Equal(t, BlockID(1), bb.ID) // Entry block is 0
	assert.Len(t, fn.Blocks, 2) // Entry + new block
}

func TestBasicBlockAddInstruction(t *testing.T) {
	fn := NewFunction("test", TypeInt64)
	bb := fn.EntryBlock
	
	id := fn.NextValueID()
	inst := NewInstruction(id, OpAdd, TypeInt64,
		NewConstant(1, TypeInt64),
		NewConstant(2, TypeInt64))
	
	bb.AddInstruction(inst)
	
	assert.Len(t, bb.Instructions, 1)
	assert.Equal(t, bb, inst.Block)
}

func TestBuilderAdd(t *testing.T) {
	fn := NewFunction("test", TypeInt64)
	bb := fn.EntryBlock
	builder := NewBuilder(fn, bb)
	
	left := NewConstant(1, TypeInt64)
	right := NewConstant(2, TypeInt64)
	result := builder.Add(left, right, TypeInt64)
	
	require.NotNil(t, result)
	assert.False(t, result.IsConstant)
	assert.Equal(t, ValueID(0), result.ValueID)
	assert.Len(t, bb.Instructions, 1)
	assert.Equal(t, OpAdd, bb.Instructions[0].Op)
}

func TestBuilderSub(t *testing.T) {
	fn := NewFunction("test", TypeInt64)
	bb := fn.EntryBlock
	builder := NewBuilder(fn, bb)
	
	left := NewConstant(5, TypeInt64)
	right := NewConstant(3, TypeInt64)
	result := builder.Sub(left, right, TypeInt64)
	
	require.NotNil(t, result)
	assert.Equal(t, OpSub, bb.Instructions[0].Op)
}

func TestBuilderMul(t *testing.T) {
	fn := NewFunction("test", TypeInt64)
	bb := fn.EntryBlock
	builder := NewBuilder(fn, bb)
	
	left := NewConstant(2, TypeInt64)
	right := NewConstant(3, TypeInt64)
	result := builder.Mul(left, right, TypeInt64)
	
	require.NotNil(t, result)
	assert.Equal(t, OpMul, bb.Instructions[0].Op)
}

func TestBuilderDiv(t *testing.T) {
	fn := NewFunction("test", TypeInt64)
	bb := fn.EntryBlock
	builder := NewBuilder(fn, bb)
	
	left := NewConstant(10, TypeInt64)
	right := NewConstant(2, TypeInt64)
	result := builder.Div(left, right, TypeInt64)
	
	require.NotNil(t, result)
	assert.Equal(t, OpDiv, bb.Instructions[0].Op)
}

func TestBuilderReturn(t *testing.T) {
	fn := NewFunction("test", TypeInt64)
	bb := fn.EntryBlock
	builder := NewBuilder(fn, bb)
	
	value := NewConstant(42, TypeInt64)
	builder.Return(value)
	
	assert.Len(t, bb.Instructions, 1)
	assert.Equal(t, OpReturn, bb.Instructions[0].Op)
	assert.True(t, bb.IsTerminated())
}

func TestBuilderJump(t *testing.T) {
	fn := NewFunction("test", TypeInt64)
	bb1 := fn.EntryBlock
	bb2 := fn.NewBlock("target")
	builder := NewBuilder(fn, bb1)
	
	builder.Jump(bb2)
	
	assert.True(t, bb1.IsTerminated())
	assert.Len(t, bb1.Successors, 1)
	assert.Equal(t, bb2, bb1.Successors[0])
	assert.Len(t, bb2.Predecessors, 1)
	assert.Equal(t, bb1, bb2.Predecessors[0])
}

func TestBuilderJumpIf(t *testing.T) {
	fn := NewFunction("test", TypeInt64)
	bb1 := fn.EntryBlock
	bb2 := fn.NewBlock("then")
	bb3 := fn.NewBlock("else")
	builder := NewBuilder(fn, bb1)
	
	cond := NewConstant(1, TypeBool)
	builder.JumpIf(cond, bb2, bb3)
	
	assert.True(t, bb1.IsTerminated())
	assert.Len(t, bb1.Successors, 2)
	assert.Contains(t, bb1.Successors, bb2)
	assert.Contains(t, bb1.Successors, bb3)
}

func TestBuilderPhi(t *testing.T) {
	fn := NewFunction("test", TypeInt64)
	bb1 := fn.NewBlock("merge")
	builder := NewBuilder(fn, bb1)
	
	bb2 := fn.NewBlock("block1")
	bb3 := fn.NewBlock("block2")
	val1 := NewConstant(1, TypeInt64)
	val2 := NewConstant(2, TypeInt64)
	
	result := builder.Phi(TypeInt64, []*ValueRef{val1, val2}, []*BasicBlock{bb2, bb3})
	
	require.NotNil(t, result)
	assert.Len(t, bb1.Instructions, 1)
	assert.Equal(t, OpPhi, bb1.Instructions[0].Op)
}

func TestValueRefConstant(t *testing.T) {
	val := NewConstant(42, TypeInt64)
	assert.True(t, val.IsConstant)
	assert.Equal(t, int64(42), val.Constant)
	assert.Equal(t, TypeInt64, val.Type)
	assert.Equal(t, "42", val.String())
}

func TestValueRefSSA(t *testing.T) {
	val := NewValueRef(5, TypeInt64)
	assert.False(t, val.IsConstant)
	assert.Equal(t, ValueID(5), val.ValueID)
	assert.Equal(t, TypeInt64, val.Type)
	assert.Equal(t, "v5", val.String())
}

func TestInstructionString(t *testing.T) {
	fn := NewFunction("test", TypeInt64)
	id := fn.NextValueID()
	
	inst := NewInstruction(id, OpAdd, TypeInt64,
		NewConstant(1, TypeInt64),
		NewConstant(2, TypeInt64))
	
	str := inst.String()
	assert.Contains(t, str, "add")
	assert.Contains(t, str, "1")
	assert.Contains(t, str, "2")
}

func TestFunctionString(t *testing.T) {
	fn := NewFunction("add", TypeInt64)
	fn.AddParameter("x", TypeInt64)
	fn.AddParameter("y", TypeInt64)
	
	builder := NewBuilder(fn, fn.EntryBlock)
	x := NewValueRef(fn.Params[0].ID, TypeInt64)
	y := NewValueRef(fn.Params[1].ID, TypeInt64)
	result := builder.Add(x, y, TypeInt64)
	builder.Return(result)
	
	str := fn.String()
	assert.Contains(t, str, "fn add")
	assert.Contains(t, str, "x: Int64")
	assert.Contains(t, str, "y: Int64")
	assert.Contains(t, str, "-> Int64")
}

