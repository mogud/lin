package bytecode

import (
	"fmt"
)

// VM represents a stack-based virtual machine for executing bytecode.
type VM struct {
	stack []int64
}

// NewVM creates a new virtual machine.
func NewVM() *VM {
	return &VM{
		stack: make([]int64, 0),
	}
}

// Execute executes a sequence of bytecode instructions.
func (vm *VM) Execute(instructions []*Instruction) (int64, error) {
	vm.stack = vm.stack[:0] // Clear stack

	for _, inst := range instructions {
		err := vm.executeInstruction(inst)
		if err != nil {
			return 0, err
		}
	}

	// Result should be on top of stack
	// If stack is empty (e.g., program only has println without return), return 0 (success)
	if len(vm.stack) == 0 {
		return 0, nil
	}

	if len(vm.stack) > 1 {
		return 0, fmt.Errorf("stack has %d elements, expected 1", len(vm.stack))
	}

	return vm.stack[0], nil
}

// executeInstruction executes a single instruction.
func (vm *VM) executeInstruction(inst *Instruction) error {
	switch inst.Op {
	case OpPush:
		vm.stack = append(vm.stack, inst.Value)
		return nil

	case OpAdd:
		return vm.binaryOp(func(a, b int64) int64 { return a + b })

	case OpSub:
		return vm.binaryOp(func(a, b int64) int64 { return b - a })

	case OpMul:
		return vm.binaryOp(func(a, b int64) int64 { return a * b })

	case OpDiv:
		if len(vm.stack) < 2 {
			return fmt.Errorf("stack underflow: need 2 elements, have %d", len(vm.stack))
		}
		// Check for division by zero before popping
		if vm.stack[len(vm.stack)-1] == 0 {
			return fmt.Errorf("division by zero")
		}
		return vm.binaryOp(func(a, b int64) int64 {
			return b / a
		})

	case OpPrintln:
		// Print the string value and a newline
		fmt.Println(inst.StringValue)
		// OpPrintln returns Unit, so nothing is pushed onto the stack
		return nil

	default:
		return fmt.Errorf("unknown opcode: %v", inst.Op)
	}
}

// binaryOp performs a binary operation on the top two stack elements.
func (vm *VM) binaryOp(op func(int64, int64) int64) error {
	if len(vm.stack) < 2 {
		return fmt.Errorf("stack underflow: need 2 elements, have %d", len(vm.stack))
	}

	// Pop two values (right operand is on top)
	a := vm.stack[len(vm.stack)-1]
	b := vm.stack[len(vm.stack)-2]
	vm.stack = vm.stack[:len(vm.stack)-2]

	// Push result
	result := op(a, b)
	vm.stack = append(vm.stack, result)

	return nil
}

// Stack returns the current stack state (for debugging).
func (vm *VM) Stack() []int64 {
	return vm.stack
}
