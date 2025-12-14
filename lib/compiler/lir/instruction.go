package lir

import "fmt"

// OpCode represents an operation code in LIR.
type OpCode uint8

const (
	// Arithmetic operations
	OpAdd OpCode = iota
	OpSub
	OpMul
	OpDiv
	OpMod

	// Comparison operations
	OpEq
	OpNe
	OpLt
	OpLe
	OpGt
	OpGe

	// Bitwise operations
	OpAnd
	OpOr
	OpXor
	OpShl
	OpShr

	// Control flow
	OpJump
	OpJumpIf
	OpJumpIfNot
	OpReturn
	OpCall

	// Memory operations
	OpLoad
	OpStore

	// Phi node (SSA specific)
	OpPhi
)

// String returns the string representation of an OpCode.
func (op OpCode) String() string {
	switch op {
	case OpAdd:
		return "add"
	case OpSub:
		return "sub"
	case OpMul:
		return "mul"
	case OpDiv:
		return "div"
	case OpMod:
		return "mod"
	case OpEq:
		return "eq"
	case OpNe:
		return "ne"
	case OpLt:
		return "lt"
	case OpLe:
		return "le"
	case OpGt:
		return "gt"
	case OpGe:
		return "ge"
	case OpAnd:
		return "and"
	case OpOr:
		return "or"
	case OpXor:
		return "xor"
	case OpShl:
		return "shl"
	case OpShr:
		return "shr"
	case OpJump:
		return "jump"
	case OpJumpIf:
		return "jump_if"
	case OpJumpIfNot:
		return "jump_if_not"
	case OpReturn:
		return "return"
	case OpCall:
		return "call"
	case OpLoad:
		return "load"
	case OpStore:
		return "store"
	case OpPhi:
		return "phi"
	default:
		return "unknown"
	}
}

// Instruction represents a single LIR instruction in SSA form.
type Instruction struct {
	ID       ValueID     // Result value ID (for SSA)
	Op       OpCode      // Operation code
	Operands []*ValueRef // Operands
	Type     Type        // Result type
	Block    *BasicBlock // The basic block this instruction belongs to
	FuncName string      // Function name (for OpCall instructions)
}

// NewInstruction creates a new instruction.
func NewInstruction(id ValueID, op OpCode, typ Type, operands ...*ValueRef) *Instruction {
	return &Instruction{
		ID:       id,
		Op:       op,
		Operands: operands,
		Type:     typ,
	}
}

// String returns a string representation of the instruction.
func (inst *Instruction) String() string {
	if inst.Op == OpReturn {
		if len(inst.Operands) == 0 {
			return "return"
		}
		return fmt.Sprintf("return %s", inst.Operands[0])
	}

	if inst.Op == OpJump {
		if len(inst.Operands) > 0 && inst.Operands[0].IsConstant {
			return fmt.Sprintf("jump bb%d", inst.Operands[0].Constant)
		}
		return "jump <block>"
	}

	if inst.Op == OpJumpIf || inst.Op == OpJumpIfNot {
		if len(inst.Operands) >= 2 {
			cond := inst.Operands[0]
			target := inst.Operands[1]
			opStr := "jump_if"
			if inst.Op == OpJumpIfNot {
				opStr = "jump_if_not"
			}
			if target.IsConstant {
				return fmt.Sprintf("%s %s, bb%d", opStr, cond, target.Constant)
			}
			return fmt.Sprintf("%s %s, <block>", opStr, cond)
		}
	}

	if inst.Op == OpPhi {
		result := fmt.Sprintf("v%d = phi(", inst.ID)
		for i, op := range inst.Operands {
			if i > 0 {
				result += ", "
			}
			if i%2 == 0 {
				// Value
				result += op.String()
			} else {
				// Block
				if op.IsConstant {
					result += fmt.Sprintf("bb%d", op.Constant)
				}
			}
		}
		result += ")"
		return result
	}

	// Function call
	if inst.Op == OpCall {
		result := fmt.Sprintf("v%d = call %s(", inst.ID, inst.FuncName)
		for i, op := range inst.Operands {
			if i > 0 {
				result += ", "
			}
			result += op.String()
		}
		result += ")"
		return result
	}

	// Binary operations
	if len(inst.Operands) == 2 {
		return fmt.Sprintf("v%d = %s %s, %s", inst.ID, inst.Op, inst.Operands[0], inst.Operands[1])
	}

	// Unary operations
	if len(inst.Operands) == 1 {
		return fmt.Sprintf("v%d = %s %s", inst.ID, inst.Op, inst.Operands[0])
	}

	// No operands
	return fmt.Sprintf("v%d = %s", inst.ID, inst.Op)
}
