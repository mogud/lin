package lir

import (
	"fmt"
	"strings"
)

// LIRToC converts LIR to C code.
// The generated C code is UTF-8 encoded (strings.Builder uses UTF-8 by default).
type LIRToC struct {
	output strings.Builder
}

// NewLIRToC creates a new LIR to C converter.
func NewLIRToC() *LIRToC {
	return &LIRToC{}
}

// Convert converts a LIR to C code.
func (c *LIRToC) Convert(lir *LIR) (string, error) {
	if len(lir.Functions) == 0 {
		return "", fmt.Errorf("LIR has no functions")
	}

	c.output.Reset()

	// Add stdio.h for printf
	c.output.WriteString("#include <stdio.h>\n\n")

	// Generate C code for each function
	hasMain := false
	for _, fn := range lir.Functions {
		err := c.convertFunction(fn)
		if err != nil {
			return "", err
		}
		if fn.Name == "main" {
			hasMain = true
		}
	}

	// Generate main function if there's a main function in LIR
	if hasMain {
		c.output.WriteString("int main() {\n")
		c.output.WriteString("    long result = expr_main();\n")
		c.output.WriteString("    printf(\"%ld\\n\", result);\n")
		c.output.WriteString("    return 0;\n")
		c.output.WriteString("}\n")
	}

	return c.output.String(), nil
}

// convertFunction converts a LIR function to C code.
func (c *LIRToC) convertFunction(fn *Function) error {
	// Generate function signature
	returnType := c.typeToC(fn.ReturnType)

	// Rename "main" to "expr_main" to avoid conflict with C main function
	funcName := fn.Name
	if funcName == "main" {
		funcName = "expr_main"
	}

	c.output.WriteString(fmt.Sprintf("%s %s(", returnType, funcName))

	// Generate parameters
	for i, param := range fn.Params {
		if i > 0 {
			c.output.WriteString(", ")
		}
		paramType := c.typeToC(param.Type)
		c.output.WriteString(fmt.Sprintf("%s %s", paramType, param.Name))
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

// convertBlock converts a basic block to C code.
func (c *LIRToC) convertBlock(block *BasicBlock) error {
	for _, inst := range block.Instructions {
		err := c.convertInstruction(inst)
		if err != nil {
			return err
		}
	}
	return nil
}

// convertInstruction converts a LIR instruction to C code.
func (c *LIRToC) convertInstruction(inst *Instruction) error {
	switch inst.Op {
	case OpReturn:
		if len(inst.Operands) > 0 {
			// Store return value in a variable for main function
			value := c.valueRefToC(inst.Operands[0])
			c.output.WriteString(fmt.Sprintf("    return %s;\n", value))
		} else {
			c.output.WriteString("    return;\n")
		}
		return nil

	case OpAdd, OpSub, OpMul, OpDiv:
		if len(inst.Operands) != 2 {
			return fmt.Errorf("binary operation requires 2 operands")
		}

		left := c.valueRefToC(inst.Operands[0])
		right := c.valueRefToC(inst.Operands[1])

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

		varType := c.typeToC(inst.Type)
		c.output.WriteString(fmt.Sprintf("    %s v%d = %s %s %s;\n", varType, inst.ID, left, op, right))
		return nil

	default:
		return fmt.Errorf("unsupported instruction: %v", inst.Op)
	}
}

// valueRefToC converts a ValueRef to C expression.
func (c *LIRToC) valueRefToC(ref *ValueRef) string {
	if ref.IsConstant {
		return fmt.Sprintf("%d", ref.Constant)
	}
	return fmt.Sprintf("v%d", ref.ValueID)
}

// typeToC converts a LIR type to C type.
func (c *LIRToC) typeToC(typ Type) string {
	switch typ {
	case TypeInt64:
		return "long"
	case TypeInt32:
		return "int"
	case TypeInt16:
		return "short"
	case TypeInt8:
		return "char"
	case TypeUInt64:
		return "unsigned long"
	case TypeUInt32:
		return "unsigned int"
	case TypeUInt16:
		return "unsigned short"
	case TypeUInt8:
		return "unsigned char"
	case TypeFloat64:
		return "double"
	case TypeFloat32:
		return "float"
	case TypeBool:
		return "int"
	case TypeVoid:
		return "void"
	default:
		return "int"
	}
}
