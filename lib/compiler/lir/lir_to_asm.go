package lir

import (
	"fmt"
	"runtime"
	"strings"
)

// LIRToASM converts LIR to platform-specific assembly code.
type LIRToASM struct {
	output strings.Builder
	os     string
	arch   string
}

// NewLIRToASM creates a new LIR to assembly converter.
func NewLIRToASM() *LIRToASM {
	return &LIRToASM{
		os:   runtime.GOOS,
		arch: runtime.GOARCH,
	}
}

// Convert converts LIR to assembly code.
func (c *LIRToASM) Convert(lir *LIR) (string, error) {
	if len(lir.Functions) == 0 {
		return "", fmt.Errorf("LIR has no functions")
	}

	c.output.Reset()

	// Generate platform-specific assembly header
	c.generateHeader()

	// Generate assembly code for each function
	for _, fn := range lir.Functions {
		err := c.convertFunction(fn)
		if err != nil {
			return "", err
		}
	}

	return c.output.String(), nil
}

// generateHeader generates platform-specific assembly header.
func (c *LIRToASM) generateHeader() {
	switch c.os {
	case "windows":
		if c.arch == "amd64" {
			// Windows x64 assembly (MASM/GAS syntax)
			c.output.WriteString("	.text\n")
			c.output.WriteString("	.code64\n")
			c.output.WriteString("	.global main\n")
			c.output.WriteString("	.extern printf\n")
			c.output.WriteString("	.extern puts\n")
			c.output.WriteString("	.extern exit\n\n")
		}
	case "linux":
		if c.arch == "amd64" {
			// Linux x64 assembly (GAS syntax)
			c.output.WriteString("	.section	.text\n")
			c.output.WriteString("	.global	main\n")
			c.output.WriteString("	.type	main, @function\n\n")
			// Declare external functions
			c.output.WriteString("	.extern	printf\n")
			c.output.WriteString("	.extern	puts\n")
			c.output.WriteString("	.extern	exit\n\n")
		}
	}
}

// convertFunction converts a LIR function to assembly code.
func (c *LIRToASM) convertFunction(fn *Function) error {
	switch c.os {
	case "windows":
		return c.convertFunctionWindows(fn)
	case "linux":
		return c.convertFunctionLinux(fn)
	default:
		return fmt.Errorf("unsupported OS: %s", c.os)
	}
}

// convertFunctionWindows converts a function to Windows x64 assembly.
func (c *LIRToASM) convertFunctionWindows(fn *Function) error {
	if fn.Name == "main" {
		// Generate format string first
		c.output.WriteString("	.section	.rdata\n")
		c.output.WriteString("format_str:\n")
		c.output.WriteString("	.asciz	\"%ld\\n\"\n\n")

		// Generate main function that calls expr_main and prints result
		c.output.WriteString("	.text\n")
		c.output.WriteString("	.global	main\n")
		c.output.WriteString("main:\n")
		c.output.WriteString("	push	rbp\n")
		c.output.WriteString("	mov	rbp, rsp\n")
		c.output.WriteString("	sub	rsp, 32\n")
		c.output.WriteString("	call	expr_main\n")
		c.output.WriteString("	lea	rcx, format_str[rip]\n")
		c.output.WriteString("	mov	rdx, rax\n")
		c.output.WriteString("	call	printf\n")
		c.output.WriteString("	xor	rcx, rcx\n")
		c.output.WriteString("	call	exit\n")
		c.output.WriteString("	leave\n")
		c.output.WriteString("	ret\n\n")

		// Generate expr_main function
		c.output.WriteString("	.text\n")
		c.output.WriteString("expr_main:\n")
		c.output.WriteString("	push	rbp\n")
		c.output.WriteString("	mov	rbp, rsp\n")
		// Allocate space for local variables (simplified: assume max 16 values)
		c.output.WriteString("	sub	rsp, 128\n")
	} else {
		c.output.WriteString(fmt.Sprintf("%s:\n", fn.Name))
		c.output.WriteString("	push	rbp\n")
		c.output.WriteString("	mov	rbp, rsp\n")
		c.output.WriteString("	sub	rsp, 128\n")
	}

	// Convert entry block
	err := c.convertBlockWindows(fn.EntryBlock)
	if err != nil {
		return err
	}

	// Function epilogue (only if not already terminated)
	// Check if last instruction is return
	block := fn.EntryBlock
	if len(block.Instructions) == 0 || block.Instructions[len(block.Instructions)-1].Op != OpReturn {
		c.output.WriteString("	leave\n")
		c.output.WriteString("	ret\n\n")
	} else {
		c.output.WriteString("\n")
	}
	return nil
}

// convertFunctionLinux converts a function to Linux x64 assembly.
func (c *LIRToASM) convertFunctionLinux(fn *Function) error {
	if fn.Name == "main" {
		// Generate format string first
		c.output.WriteString("	.section	.rodata\n")
		c.output.WriteString("format_str:\n")
		c.output.WriteString("	.string	\"%ld\\n\"\n\n")

		// Generate main function that calls expr_main and prints result
		c.output.WriteString("	.section	.text\n")
		c.output.WriteString("	.global	main\n")
		c.output.WriteString("main:\n")
		c.output.WriteString("	push	rbp\n")
		c.output.WriteString("	mov	rbp, rsp\n")
		c.output.WriteString("	sub	rsp, 16\n")
		c.output.WriteString("	call	expr_main\n")
		c.output.WriteString("	mov	rdi, rax\n")
		c.output.WriteString("	lea	rsi, [rip+format_str]\n")
		c.output.WriteString("	xor	rax, rax\n")
		c.output.WriteString("	call	printf@PLT\n")
		c.output.WriteString("	xor	rdi, rdi\n")
		c.output.WriteString("	call	exit@PLT\n")
		c.output.WriteString("	leave\n")
		c.output.WriteString("	ret\n\n")

		// Generate expr_main function
		c.output.WriteString("	.section	.text\n")
		c.output.WriteString("expr_main:\n")
		c.output.WriteString("	push	rbp\n")
		c.output.WriteString("	mov	rbp, rsp\n")
		// Allocate space for local variables
		c.output.WriteString("	sub	rsp, 128\n")
	} else {
		c.output.WriteString(fmt.Sprintf("%s:\n", fn.Name))
		c.output.WriteString("	push	rbp\n")
		c.output.WriteString("	mov	rbp, rsp\n")
		c.output.WriteString("	sub	rsp, 128\n")
	}

	// Convert entry block
	err := c.convertBlockLinux(fn.EntryBlock)
	if err != nil {
		return err
	}

	// Function epilogue (only if not already terminated)
	block := fn.EntryBlock
	if len(block.Instructions) == 0 || block.Instructions[len(block.Instructions)-1].Op != OpReturn {
		c.output.WriteString("	leave\n")
		c.output.WriteString("	ret\n\n")
	} else {
		c.output.WriteString("\n")
	}
	return nil
}

// convertBlockWindows converts a basic block to Windows x64 assembly.
func (c *LIRToASM) convertBlockWindows(block *BasicBlock) error {
	for _, inst := range block.Instructions {
		err := c.convertInstructionWindows(inst)
		if err != nil {
			return err
		}
	}
	return nil
}

// convertBlockLinux converts a basic block to Linux x64 assembly.
func (c *LIRToASM) convertBlockLinux(block *BasicBlock) error {
	for _, inst := range block.Instructions {
		err := c.convertInstructionLinux(inst)
		if err != nil {
			return err
		}
	}
	return nil
}

// convertInstructionWindows converts a LIR instruction to Windows x64 assembly.
func (c *LIRToASM) convertInstructionWindows(inst *Instruction) error {
	switch inst.Op {
	case OpReturn:
		if len(inst.Operands) > 0 {
			// Load return value into rax
			operand := inst.Operands[0]
			if operand.IsConstant {
				c.output.WriteString(fmt.Sprintf("	mov	rax, %d\n", operand.Constant))
			} else {
				// Load from stack
				c.output.WriteString(fmt.Sprintf("	mov	rax, [rsp+%d]\n", int(operand.ValueID)*8))
			}
		}
		c.output.WriteString("	leave\n")
		c.output.WriteString("	ret\n")
		return nil

	case OpAdd, OpSub, OpMul, OpDiv:
		return c.convertBinaryOpWindows(inst)

	case OpCall:
		return c.convertCallWindows(inst)

	default:
		return fmt.Errorf("unsupported instruction: %v", inst.Op)
	}
}

// convertInstructionLinux converts a LIR instruction to Linux x64 assembly.
func (c *LIRToASM) convertInstructionLinux(inst *Instruction) error {
	switch inst.Op {
	case OpReturn:
		if len(inst.Operands) > 0 {
			// Load return value into rax
			operand := inst.Operands[0]
			if operand.IsConstant {
				c.output.WriteString(fmt.Sprintf("	mov	rax, %d\n", operand.Constant))
			} else {
				// Load from stack
				c.output.WriteString(fmt.Sprintf("	mov	rax, [rsp+%d]\n", int(operand.ValueID)*8))
			}
		}
		c.output.WriteString("	leave\n")
		c.output.WriteString("	ret\n")
		return nil

	case OpAdd, OpSub, OpMul, OpDiv:
		return c.convertBinaryOpLinux(inst)

	case OpCall:
		return c.convertCallLinux(inst)

	default:
		return fmt.Errorf("unsupported instruction: %v", inst.Op)
	}
}

// convertBinaryOpWindows converts a binary operation to Windows x64 assembly.
func (c *LIRToASM) convertBinaryOpWindows(inst *Instruction) error {
	if len(inst.Operands) != 2 {
		return fmt.Errorf("binary operation requires 2 operands")
	}

	left := inst.Operands[0]
	right := inst.Operands[1]

	// Load left operand into rax
	if left.IsConstant {
		c.output.WriteString(fmt.Sprintf("	mov	rax, %d\n", left.Constant))
	} else {
		c.output.WriteString(fmt.Sprintf("	mov	rax, [rsp+%d]\n", int(left.ValueID)*8))
	}

	// Load right operand into rbx (or use immediate)
	if right.IsConstant {
		c.output.WriteString(fmt.Sprintf("	mov	rbx, %d\n", right.Constant))
	} else {
		c.output.WriteString(fmt.Sprintf("	mov	rbx, [rsp+%d]\n", int(right.ValueID)*8))
	}

	// Perform operation
	switch inst.Op {
	case OpAdd:
		c.output.WriteString("	add	rax, rbx\n")
	case OpSub:
		c.output.WriteString("	sub	rax, rbx\n")
	case OpMul:
		c.output.WriteString("	imul	rax, rbx\n")
	case OpDiv:
		c.output.WriteString("	cqo\n")      // Sign extend rax to rdx:rax
		c.output.WriteString("	idiv	rbx\n") // Divide rdx:rax by rbx, result in rax
	}

	// Store result (simplified - in real implementation, we'd use proper register allocation)
	c.output.WriteString(fmt.Sprintf("	mov	[rsp+%d], rax\n", int(inst.ID)*8))

	return nil
}

// convertBinaryOpLinux converts a binary operation to Linux x64 assembly.
func (c *LIRToASM) convertBinaryOpLinux(inst *Instruction) error {
	if len(inst.Operands) != 2 {
		return fmt.Errorf("binary operation requires 2 operands")
	}

	left := inst.Operands[0]
	right := inst.Operands[1]

	// Load left operand into rax
	if left.IsConstant {
		c.output.WriteString(fmt.Sprintf("	mov	rax, %d\n", left.Constant))
	} else {
		c.output.WriteString(fmt.Sprintf("	mov	rax, [rsp+%d]\n", int(left.ValueID)*8))
	}

	// Load right operand into rbx
	if right.IsConstant {
		c.output.WriteString(fmt.Sprintf("	mov	rbx, %d\n", right.Constant))
	} else {
		c.output.WriteString(fmt.Sprintf("	mov	rbx, [rsp+%d]\n", int(right.ValueID)*8))
	}

	// Perform operation
	switch inst.Op {
	case OpAdd:
		c.output.WriteString("	add	rax, rbx\n")
	case OpSub:
		c.output.WriteString("	sub	rax, rbx\n")
	case OpMul:
		c.output.WriteString("	imul	rax, rbx\n")
	case OpDiv:
		c.output.WriteString("	cqo\n")      // Sign extend rax to rdx:rax
		c.output.WriteString("	idiv	rbx\n") // Divide rdx:rax by rbx, result in rax
	}

	// Store result
	c.output.WriteString(fmt.Sprintf("	mov	[rsp+%d], rax\n", int(inst.ID)*8))

	return nil
}

// convertCallWindows converts a function call instruction to Windows x64 assembly.
func (c *LIRToASM) convertCallWindows(inst *Instruction) error {
	if inst.FuncName == "println" {
		// println is a builtin that takes a string and prints it
		if len(inst.Operands) != 1 {
			return fmt.Errorf("println requires 1 argument")
		}
		arg := inst.Operands[0]
		if arg.Type != TypeString || !arg.IsConstant {
			return fmt.Errorf("println argument must be a string constant")
		}

		// Generate string constant in .rdata section
		strLabel := fmt.Sprintf("str_%d", inst.ID)
		c.output.WriteString("	.section	.rdata\n")
		c.output.WriteString(fmt.Sprintf("%s:\n", strLabel))
		// Remove escaped quotes from string constant
		strValue := arg.StringConstant
		// Remove surrounding quotes if present
		if len(strValue) >= 2 && strValue[0] == '"' && strValue[len(strValue)-1] == '"' {
			strValue = strValue[1 : len(strValue)-1]
		}
		// Unescape quotes
		strValue = strings.ReplaceAll(strValue, `\"`, `"`)
		c.output.WriteString(fmt.Sprintf("	.asciz	%q\n\n", strValue))

		// Call puts (which automatically adds newline)
		c.output.WriteString("	.text\n")
		c.output.WriteString(fmt.Sprintf("	lea	rcx, %s[rip]\n", strLabel))
		c.output.WriteString("	call	puts\n")
		// println returns Unit, so no result to store
		return nil
	}

	// Other function calls not yet supported
	return fmt.Errorf("function call to %s not supported in assembly", inst.FuncName)
}

// convertCallLinux converts a function call instruction to Linux x64 assembly.
func (c *LIRToASM) convertCallLinux(inst *Instruction) error {
	if inst.FuncName == "println" {
		// println is a builtin that takes a string and prints it
		if len(inst.Operands) != 1 {
			return fmt.Errorf("println requires 1 argument")
		}
		arg := inst.Operands[0]
		if arg.Type != TypeString || !arg.IsConstant {
			return fmt.Errorf("println argument must be a string constant")
		}

		// Generate string constant in .rodata section
		strLabel := fmt.Sprintf("str_%d", inst.ID)
		c.output.WriteString("	.section	.rodata\n")
		c.output.WriteString(fmt.Sprintf("%s:\n", strLabel))
		// Remove escaped quotes from string constant
		strValue := arg.StringConstant
		// Remove surrounding quotes if present
		if len(strValue) >= 2 && strValue[0] == '"' && strValue[len(strValue)-1] == '"' {
			strValue = strValue[1 : len(strValue)-1]
		}
		// Unescape quotes
		strValue = strings.ReplaceAll(strValue, `\"`, `"`)
		c.output.WriteString(fmt.Sprintf("	.string	%q\n\n", strValue))

		// Call puts (which automatically adds newline)
		c.output.WriteString("	.section	.text\n")
		c.output.WriteString(fmt.Sprintf("	lea	rdi, [rip+%s]\n", strLabel))
		c.output.WriteString("	call	puts@PLT\n")
		// println returns Unit, so no result to store
		return nil
	}

	// Other function calls not yet supported
	return fmt.Errorf("function call to %s not supported in assembly", inst.FuncName)
}
