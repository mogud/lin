package lir

import (
	"fmt"
	"strings"

	"github.com/mogud/lin/lib/compiler/bytecode"
)

// LIRToBytecode converts LIR to bytecode instructions.
type LIRToBytecode struct {
	instructions []*bytecode.Instruction
	valueMap     map[ValueID]*Instruction // Map from value ID to instruction
	emitted      map[ValueID]bool         // Track which values have been emitted
}

// NewLIRToBytecode creates a new LIR to bytecode converter.
func NewLIRToBytecode() *LIRToBytecode {
	return &LIRToBytecode{
		instructions: make([]*bytecode.Instruction, 0),
		valueMap:     make(map[ValueID]*Instruction),
		emitted:      make(map[ValueID]bool),
	}
}

// Convert converts a LIR function to bytecode instructions.
// For now, we only support simple expression functions without control flow.
func (c *LIRToBytecode) Convert(lir *LIR) ([]*bytecode.Instruction, error) {
	if len(lir.Functions) == 0 {
		return nil, nil
	}

	// For now, we only process the first function
	// In the future, we might need to handle multiple functions
	fn := lir.Functions[0]

	c.instructions = make([]*bytecode.Instruction, 0)
	c.valueMap = make(map[ValueID]*Instruction)
	c.emitted = make(map[ValueID]bool)

	// Build value map for dependency tracking
	c.buildValueMap(fn.EntryBlock)

	// Process the entry block
	err := c.convertBlock(fn.EntryBlock)
	if err != nil {
		return nil, err
	}

	return c.instructions, nil
}

// buildValueMap builds a map from value IDs to instructions.
func (c *LIRToBytecode) buildValueMap(block *BasicBlock) {
	for _, inst := range block.Instructions {
		if inst.Op != OpReturn && inst.Op != OpJump && inst.Op != OpJumpIf && inst.Op != OpJumpIfNot {
			c.valueMap[inst.ID] = inst
		}
	}
}

// convertBlock converts a basic block to bytecode.
func (c *LIRToBytecode) convertBlock(block *BasicBlock) error {
	for _, inst := range block.Instructions {
		if inst.Op == OpReturn {
			// For return, we need to convert the return value
			if len(inst.Operands) > 0 {
				retVal := inst.Operands[0]
				err := c.convertOperand(retVal)
				if err != nil {
					return err
				}
			}
			// Return is implicit in bytecode (result is on stack)
			continue
		}

		// For other instructions, convert them
		if inst.Op != OpJump && inst.Op != OpJumpIf && inst.Op != OpJumpIfNot {
			err := c.convertInstruction(inst)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// convertInstruction converts a LIR instruction to bytecode.
// This assumes operands are already on the stack.
func (c *LIRToBytecode) convertInstruction(inst *Instruction) error {
	// Check if already emitted
	if c.emitted[inst.ID] {
		return nil
	}

	switch inst.Op {
	case OpAdd, OpSub, OpMul, OpDiv:
		return c.convertBinaryOp(inst)

	case OpCall:
		return c.convertCall(inst)

	default:
		return fmt.Errorf("unsupported LIR instruction: %v", inst.Op)
	}
}

// convertBinaryOp converts a binary operation to bytecode.
func (c *LIRToBytecode) convertBinaryOp(inst *Instruction) error {
	if len(inst.Operands) != 2 {
		return fmt.Errorf("binary operation requires 2 operands, got %d", len(inst.Operands))
	}

	left := inst.Operands[0]
	right := inst.Operands[1]

	// Convert left operand (will handle dependencies)
	err := c.convertOperand(left)
	if err != nil {
		return err
	}

	// Convert right operand (will handle dependencies)
	err = c.convertOperand(right)
	if err != nil {
		return err
	}

	// Generate the operation
	var op bytecode.OpCode
	switch inst.Op {
	case OpAdd:
		op = bytecode.OpAdd
	case OpSub:
		op = bytecode.OpSub
	case OpMul:
		op = bytecode.OpMul
	case OpDiv:
		op = bytecode.OpDiv
	default:
		return fmt.Errorf("unsupported binary operation: %v", inst.Op)
	}

	c.instructions = append(c.instructions, &bytecode.Instruction{
		Op: op,
	})

	// Mark as emitted
	c.emitted[inst.ID] = true

	return nil
}

// convertCall converts a function call instruction to bytecode.
// For builtin functions like println, we generate appropriate bytecode instructions.
// For other functions, we currently don't support them in bytecode.
func (c *LIRToBytecode) convertCall(inst *Instruction) error {
	// Handle builtin functions
	if inst.FuncName == "println" {
		// println takes a string argument and prints it
		if len(inst.Operands) != 1 {
			return fmt.Errorf("println requires 1 argument")
		}
		arg := inst.Operands[0]
		if arg.Type != TypeString || !arg.IsConstant {
			return fmt.Errorf("println argument must be a string constant")
		}

		// Extract string value (remove escaped quotes)
		strValue := arg.StringConstant
		// Remove surrounding quotes if present
		if len(strValue) >= 2 && strValue[0] == '"' && strValue[len(strValue)-1] == '"' {
			strValue = strValue[1 : len(strValue)-1]
		}
		// Unescape quotes
		strValue = strings.ReplaceAll(strValue, `\"`, `"`)

		// Generate OpPrintln instruction
		c.instructions = append(c.instructions, &bytecode.Instruction{
			Op:          bytecode.OpPrintln,
			StringValue: strValue,
		})

		// Mark as emitted so we don't try to convert it again
		c.emitted[inst.ID] = true
		return nil
	}

	// For other function calls, we currently don't support them in bytecode
	return fmt.Errorf("function call to %s not supported in bytecode", inst.FuncName)
}

// convertOperand converts an operand to bytecode.
// If it's a constant, push it directly.
// If it's a value reference, convert the value (which will handle dependencies).
func (c *LIRToBytecode) convertOperand(operand *ValueRef) error {
	if operand.IsConstant {
		// Only push integer constants (bytecode VM only supports integers)
		if operand.Type == TypeString {
			// String constants are not supported in bytecode
			// This should only happen for println calls, which are handled separately
			return fmt.Errorf("string constants not supported in bytecode")
		}
		// Push integer constant directly
		c.instructions = append(c.instructions, &bytecode.Instruction{
			Op:    bytecode.OpPush,
			Value: operand.Constant,
		})
		return nil
	}

	// Convert the value (will handle dependencies recursively)
	return c.convertValue(operand.ValueID)
}

// convertValue converts a value to bytecode by converting its producer instruction.
func (c *LIRToBytecode) convertValue(valueID ValueID) error {
	// Check if already emitted
	if c.emitted[valueID] {
		return nil
	}

	producerInst, ok := c.valueMap[valueID]
	if !ok {
		// This might be a parameter - for now we'll skip it
		// In a full implementation, we'd need to handle parameters
		return fmt.Errorf("value v%d not found (might be a parameter)", valueID)
	}

	// Convert operands first (dependencies)
	for _, op := range producerInst.Operands {
		if !op.IsConstant {
			err := c.convertValue(op.ValueID)
			if err != nil {
				return err
			}
		}
	}

	// Convert this instruction
	err := c.convertInstruction(producerInst)
	if err != nil {
		return err
	}

	return nil
}
