package lir

import (
	"fmt"
	"strings"
)

// LIRToJS converts LIR to JavaScript code.
// The generated JavaScript code is UTF-8 encoded (strings.Builder uses UTF-8 by default).
type LIRToJS struct {
	output strings.Builder
}

// NewLIRToJS creates a new LIR to JavaScript converter.
func NewLIRToJS() *LIRToJS {
	return &LIRToJS{}
}

// Convert converts a LIR to JavaScript code.
func (c *LIRToJS) Convert(lir *LIR) (string, error) {
	if len(lir.Functions) == 0 {
		return "", fmt.Errorf("LIR has no functions")
	}

	c.output.Reset()

	// Generate JavaScript code for each function
	for _, fn := range lir.Functions {
		err := c.convertFunction(fn)
		if err != nil {
			return "", err
		}
	}

	// Generate main call if there's a main function
	for _, fn := range lir.Functions {
		if fn.Name == "main" {
			c.output.WriteString("\n")
			c.output.WriteString("const result = main();\n")
			c.output.WriteString("process.exit(result);\n")
			break
		}
	}

	return c.output.String(), nil
}

// convertFunction converts a LIR function to JavaScript code.
func (c *LIRToJS) convertFunction(fn *Function) error {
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
func (c *LIRToJS) convertBlock(block *BasicBlock) error {
	for _, inst := range block.Instructions {
		err := c.convertInstruction(inst)
		if err != nil {
			return err
		}
	}
	return nil
}

// convertInstruction converts a LIR instruction to JavaScript code.
func (c *LIRToJS) convertInstruction(inst *Instruction) error {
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

	case OpCall:
		// Handle function calls
		if inst.FuncName == "println" {
			// println is a builtin that takes a string and prints it
			if len(inst.Operands) != 1 {
				return fmt.Errorf("println requires 1 argument")
			}
			arg := c.valueRefToJS(inst.Operands[0])
			// Use console.log for JavaScript (like Go's println)
			c.output.WriteString(fmt.Sprintf("    console.log(%s);\n", arg))
			// println returns Unit, so no assignment needed
			return nil
		}
		// Other function calls
		funcName := inst.FuncName
		argsStr := ""
		for i, arg := range inst.Operands {
			if i > 0 {
				argsStr += ", "
			}
			argsStr += c.valueRefToJS(arg)
		}
		if inst.Type != TypeUnit {
			c.output.WriteString(fmt.Sprintf("    let v%d = %s(%s);\n", inst.ID, funcName, argsStr))
		} else {
			c.output.WriteString(fmt.Sprintf("    %s(%s);\n", funcName, argsStr))
		}
		return nil

	default:
		return fmt.Errorf("unsupported instruction: %v", inst.Op)
	}
}

// valueRefToJS converts a ValueRef to JavaScript expression.
func (c *LIRToJS) valueRefToJS(ref *ValueRef) string {
	if ref.IsConstant {
		if ref.Type == TypeString && ref.StringConstant != "" {
			// Use Go's %q which properly escapes strings for JavaScript
			// %q produces a double-quoted string with proper escaping
			return fmt.Sprintf("%q", ref.StringConstant)
		}
		return fmt.Sprintf("%d", ref.Constant)
	}
	return fmt.Sprintf("v%d", ref.ValueID)
}
