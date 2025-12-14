package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/mogud/lin/lib/compiler/bytecode"
	"github.com/mogud/lin/lib/compiler/core"
	"github.com/mogud/lin/lib/compiler/lir"
)

func main() {
	var formatFlag = flag.String("format", "lbc", "Output format: lbc (bytecode), c, js, lir, asm, or exe")
	var outputFlag = flag.String("output", "", "Output file path (default: <file>.<ext> based on format)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <file>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nOptions:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nFormats:\n")
		fmt.Fprintf(os.Stderr, "  lbc        - Bytecode (default)\n")
		fmt.Fprintf(os.Stderr, "  c          - C source code\n")
		fmt.Fprintf(os.Stderr, "  js         - JavaScript source code\n")
		fmt.Fprintf(os.Stderr, "  lir        - LIR intermediate representation\n")
		fmt.Fprintf(os.Stderr, "  asm        - Assembly source code (.s file)\n")
		fmt.Fprintf(os.Stderr, "  exe        - Executable binary (Windows .exe or Linux binary)\n")
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	filePath := flag.Arg(0)
	format := strings.ToLower(*formatFlag)

	// Validate format
	validFormats := map[string]bool{
		"lbc": true,
		"c":   true,
		"js":  true,
		"lir": true,
		"asm": true,
		"exe": true,
	}
	if !validFormats[format] {
		fmt.Fprintf(os.Stderr, "Error: invalid format '%s'. Valid formats: lbc, c, js, lir, asm, exe\n", format)
		os.Exit(1)
	}

	// Create compiler instance
	c, err := core.NewCompiler(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Determine output file
	var outputFile string
	if *outputFlag != "" {
		outputFile = *outputFlag
	} else {
		// Default: replace extension based on format
		ext := filepath.Ext(filePath)
		baseName := strings.TrimSuffix(filePath, ext)
		switch format {
		case "lbc":
			outputFile = baseName + ".lbc"
		case "c":
			outputFile = baseName + ".c"
		case "js":
			outputFile = baseName + ".js"
		case "lir":
			outputFile = baseName + ".lir"
		case "asm":
			outputFile = baseName + ".s"
		case "exe":
			if runtime.GOOS == "windows" {
				outputFile = baseName + ".exe"
			} else {
				outputFile = baseName
			}
		}
	}

	// Compile to LIR first (needed for all formats)
	lirRep, err := c.CompileToLIR()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Compilation error: %v\n", err)
		os.Exit(1)
	}

	// Generate output based on format
	var outputContent string
	switch format {
	case "lbc":
		// LIR to Bytecode
		lirToBytecode := lir.NewLIRToBytecode()
		instructions, err := lirToBytecode.Convert(lirRep)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting LIR to bytecode: %v\n", err)
			os.Exit(1)
		}

		// Save bytecode to file
		err = bytecode.SaveToFile(instructions, outputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error saving bytecode: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Compiled successfully. Bytecode saved to: %s\n", outputFile)
		fmt.Println("\nBytecode:")
		fmt.Println(bytecode.FormatInstructions(instructions))
		return

	case "c":
		lirToC := lir.NewLIRToC()
		outputContent, err = lirToC.Convert(lirRep)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting LIR to C: %v\n", err)
			os.Exit(1)
		}

	case "js":
		// For now, use a simple JavaScript generator
		// TODO: Use lir.NewLIRToJS() when the file is properly recognized
		outputContent = generateJavaScript(lirRep)

	case "lir":
		outputContent = lirRep.String()

	case "asm":
		lirToASM := lir.NewLIRToASM()
		outputContent, err = lirToASM.Convert(lirRep)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting LIR to assembly: %v\n", err)
			os.Exit(1)
		}

	case "exe":
		// Convert LIR to binary executable
		lirToBinary := lir.NewLIRToBinary()
		err = lirToBinary.Convert(lirRep, outputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error compiling to binary: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Compiled successfully. Executable saved to: %s\n", outputFile)
		return
	}

	// Save text output to file
	// Note: os.WriteFile writes UTF-8 by default in Go, and no BOM is added.
	// All generated files (C, JavaScript, LIR) are UTF-8 encoded without BOM.
	err = os.WriteFile(outputFile, []byte(outputContent), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error saving file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Compiled successfully. Output saved to: %s\n", outputFile)
}

// generateJavaScript generates JavaScript code from LIR (temporary implementation)
func generateJavaScript(lirRep *lir.LIR) string {
	if len(lirRep.Functions) == 0 {
		return ""
	}

	var output strings.Builder
	for _, fn := range lirRep.Functions {
		output.WriteString(fmt.Sprintf("function %s(", fn.Name))
		for i, param := range fn.Params {
			if i > 0 {
				output.WriteString(", ")
			}
			output.WriteString(param.Name)
		}
		output.WriteString(") {\n")

		// Convert instructions
		for _, inst := range fn.EntryBlock.Instructions {
			if inst.Op == lir.OpReturn && len(inst.Operands) > 0 {
				val := inst.Operands[0]
				if val.IsConstant {
					output.WriteString(fmt.Sprintf("    return %d;\n", val.Constant))
				} else {
					output.WriteString(fmt.Sprintf("    return v%d;\n", val.ValueID))
				}
			} else if inst.Op == lir.OpAdd || inst.Op == lir.OpSub || inst.Op == lir.OpMul || inst.Op == lir.OpDiv {
				if len(inst.Operands) == 2 {
					left := inst.Operands[0]
					right := inst.Operands[1]
					leftStr := ""
					rightStr := ""
					if left.IsConstant {
						leftStr = fmt.Sprintf("%d", left.Constant)
					} else {
						leftStr = fmt.Sprintf("v%d", left.ValueID)
					}
					if right.IsConstant {
						rightStr = fmt.Sprintf("%d", right.Constant)
					} else {
						rightStr = fmt.Sprintf("v%d", right.ValueID)
					}
					op := ""
					switch inst.Op {
					case lir.OpAdd:
						op = "+"
					case lir.OpSub:
						op = "-"
					case lir.OpMul:
						op = "*"
					case lir.OpDiv:
						op = "/"
					}
					output.WriteString(fmt.Sprintf("    let v%d = %s %s %s;\n", inst.ID, leftStr, op, rightStr))
				}
			}
		}
		output.WriteString("}\n\n")
	}

	// Add main call
	for _, fn := range lirRep.Functions {
		if fn.Name == "main" {
			output.WriteString("const result = main();\n")
			output.WriteString("console.log(result);\n")
			break
		}
	}

	return output.String()
}
