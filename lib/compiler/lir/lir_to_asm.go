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
			c.output.WriteString("	.extern exit\n\n")
		}
	case "linux":
		if c.arch == "amd64" {
			// Linux x64 assembly (GAS syntax)
			c.output.WriteString("	.section	.text\n")
			c.output.WriteString("	.global	main\n")
			c.output.WriteString("	.type	main, @function\n\n")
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
