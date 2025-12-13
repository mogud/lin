package mir

import (
	"fmt"
	"strings"
)

// MIRToJS converts MIR to JavaScript code.
type MIRToJS struct {
	output strings.Builder
}

// NewMIRToJS creates a new MIR to JavaScript converter.
func NewMIRToJS() *MIRToJS {
	return &MIRToJS{}
}

// Convert converts a MIR to JavaScript code.
func (c *MIRToJS) Convert(mir *MIR) (string, error) {
	if len(mir.Functions) == 0 {
		return "", fmt.Errorf("MIR has no functions")
	}

	c.output.Reset()

	// Generate JavaScript code for each function
	for _, fn := range mir.Functions {
		err := c.convertFunction(fn)
		if err != nil {
			return "", err
		}
	}

	// Generate main call if there's a main function
	for _, fn := range mir.Functions {
		if fn.Name == "main" {
			c.output.WriteString("\n")
			c.output.WriteString("const result = main();\n")
			c.output.WriteString("console.log(result);\n")
			break
		}
	}

	return c.output.String(), nil
}

// convertFunction converts a MIR function to JavaScript code.
func (c *MIRToJS) convertFunction(fn *Function) error {
	// Generate function signature
	c.output.WriteString(fmt.Sprintf("function %s(", fn.Name))

	// Generate parameters
	for i, param := range fn.Params {
		if i > 0 {
			c.output.WriteString(", ")
		}
		c.output.WriteString(param.Name)
	}
	c.output.WriteString(") {\n")

	// Convert entry block
	err := c.convertBlock(fn.EntryBlock)
	if err != nil {
		return err
	}

	c.output.WriteString("}\n\n")

	return nil
}

// convertBlock converts a basic block to JavaScript code.
func (c *MIRToJS) convertBlock(block *BasicBlock) error {
	for _, inst := range block.Instructions {
		err := c.convertInstruction(inst)
		if err != nil {
			return err
		}
	}
	return nil
}

// convertInstruction converts a MIR instruction to JavaScript code.
func (c *MIRToJS) convertInstruction(inst *Instruction) error {
	switch inst.Op {
	case OpReturn:
		if len(inst.Operands) > 0 {
			value := c.valueRefToJS(inst.Operands[0])
			c.output.WriteString(fmt.Sprintf("    return %s;\n", value))
		} else {
			c.output.WriteString("    return;\n")
		}
		return nil

	case OpAdd, OpSub, OpMul, OpDiv:
		if len(inst.Operands) != 2 {
			return fmt.Errorf("binary operation requires 2 operands")
		}

		left := c.valueRefToJS(inst.Operands[0])
		right := c.valueRefToJS(inst.Operands[1])

		var op string
		switch inst.Op {
		case OpAdd:
			op = "+"
		case OpSub:
			op = "-"
		case OpMul:
			op = "*"
		case OpDiv:
			op = "/"
		}

		c.output.WriteString(fmt.Sprintf("    let v%d = %s %s %s;\n", inst.ID, left, op, right))
		return nil

	default:
		return fmt.Errorf("unsupported instruction: %v", inst.Op)
	}
}

// valueRefToJS converts a ValueRef to JavaScript expression.
func (c *MIRToJS) valueRefToJS(ref *ValueRef) string {
	if ref.IsConstant {
		return fmt.Sprintf("%d", ref.Constant)
	}
	return fmt.Sprintf("v%d", ref.ValueID)
}
