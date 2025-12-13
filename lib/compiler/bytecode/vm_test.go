package bytecode

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVMPush(t *testing.T) {
	vm := NewVM()

	instructions := []*Instruction{
		{Op: OpPush, Value: 42},
	}

	result, err := vm.Execute(instructions)
	require.NoError(t, err)
	assert.Equal(t, int64(42), result)
}

func TestVMAdd(t *testing.T) {
	vm := NewVM()

	instructions := []*Instruction{
		{Op: OpPush, Value: 1},
		{Op: OpPush, Value: 2},
		{Op: OpAdd},
	}

	result, err := vm.Execute(instructions)
	require.NoError(t, err)
	assert.Equal(t, int64(3), result)
}

func TestVMSub(t *testing.T) {
	vm := NewVM()

	instructions := []*Instruction{
		{Op: OpPush, Value: 5},
		{Op: OpPush, Value: 3},
		{Op: OpSub},
	}

	result, err := vm.Execute(instructions)
	require.NoError(t, err)
	assert.Equal(t, int64(2), result) // 5 - 3 = 2
}

func TestVMMul(t *testing.T) {
	vm := NewVM()

	instructions := []*Instruction{
		{Op: OpPush, Value: 2},
		{Op: OpPush, Value: 3},
		{Op: OpMul},
	}

	result, err := vm.Execute(instructions)
	require.NoError(t, err)
	assert.Equal(t, int64(6), result)
}

func TestVMDiv(t *testing.T) {
	vm := NewVM()

	instructions := []*Instruction{
		{Op: OpPush, Value: 10},
		{Op: OpPush, Value: 2},
		{Op: OpDiv},
	}

	result, err := vm.Execute(instructions)
	require.NoError(t, err)
	assert.Equal(t, int64(5), result)
}

func TestVMDivisionByZero(t *testing.T) {
	vm := NewVM()

	instructions := []*Instruction{
		{Op: OpPush, Value: 10},
		{Op: OpPush, Value: 0},
		{Op: OpDiv},
	}

	result, err := vm.Execute(instructions)
	require.Error(t, err)
	assert.Equal(t, int64(0), result)
	assert.Contains(t, err.Error(), "division by zero")
}

func TestVMComplexExpression(t *testing.T) {
	vm := NewVM()

	// 1 + 2 * 3
	// Bytecode: PUSH 1, PUSH 2, PUSH 3, MUL, ADD
	instructions := []*Instruction{
		{Op: OpPush, Value: 1},
		{Op: OpPush, Value: 2},
		{Op: OpPush, Value: 3},
		{Op: OpMul},
		{Op: OpAdd},
	}

	result, err := vm.Execute(instructions)
	require.NoError(t, err)
	assert.Equal(t, int64(7), result)
}

func TestVMStackUnderflow(t *testing.T) {
	vm := NewVM()

	instructions := []*Instruction{
		{Op: OpPush, Value: 1},
		{Op: OpAdd}, // Not enough operands
	}

	result, err := vm.Execute(instructions)
	require.Error(t, err)
	assert.Equal(t, int64(0), result)
	assert.Contains(t, err.Error(), "stack underflow")
}

func TestVMEmptyStack(t *testing.T) {
	vm := NewVM()

	instructions := []*Instruction{}

	result, err := vm.Execute(instructions)
	require.Error(t, err)
	assert.Equal(t, int64(0), result)
	assert.Contains(t, err.Error(), "stack is empty")
}

func TestVMTooManyValues(t *testing.T) {
	vm := NewVM()

	instructions := []*Instruction{
		{Op: OpPush, Value: 1},
		{Op: OpPush, Value: 2},
		{Op: OpPush, Value: 3},
	}

	result, err := vm.Execute(instructions)
	require.Error(t, err)
	assert.Equal(t, int64(0), result)
	assert.Contains(t, err.Error(), "expected 1")
}
