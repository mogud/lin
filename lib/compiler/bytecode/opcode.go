package bytecode

import "fmt"

// OpCode represents a bytecode operation code.
type OpCode uint8

const (
	// OpPush pushes an integer literal onto the stack.
	OpPush OpCode = iota

	// OpAdd pops two values from the stack, adds them, and pushes the result.
	OpAdd

	// OpSub pops two values from the stack, subtracts them, and pushes the result.
	OpSub

	// OpMul pops two values from the stack, multiplies them, and pushes the result.
	OpMul

	// OpDiv pops two values from the stack, divides them, and pushes the result.
	OpDiv

	// OpPrintln prints a string and a newline. Uses StringValue field.
	OpPrintln
)

// String returns the string representation of an OpCode.
func (op OpCode) String() string {
	switch op {
	case OpPush:
		return "PUSH"
	case OpAdd:
		return "ADD"
	case OpSub:
		return "SUB"
	case OpMul:
		return "MUL"
	case OpDiv:
		return "DIV"
	case OpPrintln:
		return "PRINTLN"
	default:
		return "UNKNOWN"
	}
}

// Instruction represents a bytecode instruction.
type Instruction struct {
	Op          OpCode
	Value       int64  // Used for OpPush
	StringValue string // Used for OpPrintln
}

// String returns a string representation of the instruction.
func (inst *Instruction) String() string {
	if inst.Op == OpPush {
		return fmt.Sprintf("%s %d", inst.Op.String(), inst.Value)
	}
	if inst.Op == OpPrintln {
		return fmt.Sprintf("%s %q", inst.Op.String(), inst.StringValue)
	}
	return inst.Op.String()
}

// FormatInstructions returns a human-readable string representation of instructions.
func FormatInstructions(instructions []*Instruction) string {
	if len(instructions) == 0 {
		return "[]"
	}

	result := ""
	for i, inst := range instructions {
		if i > 0 {
			result += "\n"
		}
		result += inst.String()
	}
	return result
}
