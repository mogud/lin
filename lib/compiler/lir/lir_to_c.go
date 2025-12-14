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

	// Add necessary headers
	c.output.WriteString("#include <stdio.h>\n")
	c.output.WriteString("#include <stdint.h>\n\n")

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
		// expr_main returns Int (platform-dependent, typically long)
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

	case OpCall:
		// Handle function calls
		if inst.FuncName == "println" {
			// println is a builtin that takes a string and prints it
			if len(inst.Operands) != 1 {
				return fmt.Errorf("println requires 1 argument")
			}
			arg := c.valueRefToC(inst.Operands[0])
			// Use puts for simple string printing (like Go's println)
			// puts automatically adds a newline
			c.output.WriteString(fmt.Sprintf("    puts(%s);\n", arg))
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
			argsStr += c.valueRefToC(arg)
		}
		if inst.Type != TypeUnit {
			varType := c.typeToC(inst.Type)
			c.output.WriteString(fmt.Sprintf("    %s v%d = %s(%s);\n", varType, inst.ID, funcName, argsStr))
		} else {
			c.output.WriteString(fmt.Sprintf("    %s(%s);\n", funcName, argsStr))
		}
		return nil

	default:
		return fmt.Errorf("unsupported instruction: %v", inst.Op)
	}
}

// valueRefToC converts a ValueRef to C expression.
func (c *LIRToC) valueRefToC(ref *ValueRef) string {
	if ref.IsConstant {
		if ref.Type == TypeString && ref.StringConstant != "" {
			// Use Go's %q which properly escapes strings for C
			// %q produces a double-quoted string with proper escaping
			return fmt.Sprintf("%q", ref.StringConstant)
		}
		return fmt.Sprintf("%d", ref.Constant)
	}
	return fmt.Sprintf("v%d", ref.ValueID)
}

// typeToC converts a LIR type to C type.
func (c *LIRToC) typeToC(typ Type) string {
	switch typ {
	case TypeInt8:
		return "int8_t"
	case TypeInt16:
		return "int16_t"
	case TypeInt32:
		return "int32_t"
	case TypeInt64:
		return "int64_t"
	case TypeInt128:
		return "__int128_t"
	case TypeInt:
		return "long" // Platform-dependent, typically 64-bit
	case TypeUInt8:
		return "uint8_t"
	case TypeUInt16:
		return "uint16_t"
	case TypeUInt32:
		return "uint32_t"
	case TypeUInt64:
		return "uint64_t"
	case TypeUInt128:
		return "__uint128_t"
	case TypeUInt:
		return "unsigned long" // Platform-dependent, typically 64-bit
	case TypeFloat16:
		return "_Float16" // C23 _Float16, fallback to float if not available
	case TypeFloat32:
		return "float"
	case TypeFloat64:
		return "double"
	case TypeBool:
		return "_Bool" // C99 _Bool, fallback to int if not available
	case TypeChar:
		return "uint32_t" // Unicode code point (U+0000 to U+10FFFF)
	case TypeString:
		return "char*" // String is a pointer to char array
	case TypeAny:
		return "void*" // Any type represented as void pointer
	case TypeNever:
		return "void" // Never type (unreachable code) represented as void
	case TypeUnit:
		return "void" // Unit type represented as void
	default:
		return "int"
	}
}
