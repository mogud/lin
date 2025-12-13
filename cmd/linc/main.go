package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mogud/lin/lib/compiler/bytecode"
	"github.com/mogud/lin/lib/compiler/core"
	"github.com/mogud/lin/lib/compiler/mir"
)

func main() {
	var formatFlag = flag.String("format", "lbc", "Output format: lbc (bytecode), c, javascript, or mir")
	var outputFlag = flag.String("output", "", "Output file path (default: <file>.<ext> based on format)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <file>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nOptions:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nFormats:\n")
		fmt.Fprintf(os.Stderr, "  lbc        - Bytecode (default)\n")
		fmt.Fprintf(os.Stderr, "  c          - C source code\n")
		fmt.Fprintf(os.Stderr, "  javascript - JavaScript source code\n")
		fmt.Fprintf(os.Stderr, "  mir        - MIR intermediate representation\n")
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
		"lbc":        true,
		"c":          true,
		"javascript": true,
		"js":         true,
		"mir":        true,
	}
	if !validFormats[format] {
		fmt.Fprintf(os.Stderr, "Error: invalid format '%s'. Valid formats: lbc, c, javascript, mir\n", format)
		os.Exit(1)
	}

	// Normalize format aliases
	if format == "js" {
		format = "javascript"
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
		case "javascript":
			outputFile = baseName + ".js"
		case "mir":
			outputFile = baseName + ".mir"
		}
	}

	// Compile to MIR first (needed for all formats)
	mirRep, err := c.CompileToMIR()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Compilation error: %v\n", err)
		os.Exit(1)
	}

	// Generate output based on format
	var outputContent string
	switch format {
	case "lbc":
		// MIR to Bytecode
		mirToBytecode := mir.NewMIRToBytecode()
		instructions, err := mirToBytecode.Convert(mirRep)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting MIR to bytecode: %v\n", err)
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
		mirToC := mir.NewMIRToC()
		outputContent, err = mirToC.Convert(mirRep)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting MIR to C: %v\n", err)
			os.Exit(1)
		}

	case "javascript", "js":
		// For now, use a simple JavaScript generator
		// TODO: Use mir.NewMIRToJS() when the file is properly recognized
		outputContent = generateJavaScript(mirRep)

	case "mir":
		outputContent = mirRep.String()
	}

	// Save text output to file
	err = os.WriteFile(outputFile, []byte(outputContent), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error saving file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Compiled successfully. Output saved to: %s\n", outputFile)
}

// generateJavaScript generates JavaScript code from MIR (temporary implementation)
func generateJavaScript(mirRep *mir.MIR) string {
	if len(mirRep.Functions) == 0 {
		return ""
	}

	var output strings.Builder
	for _, fn := range mirRep.Functions {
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
			if inst.Op == mir.OpReturn && len(inst.Operands) > 0 {
				val := inst.Operands[0]
				if val.IsConstant {
					output.WriteString(fmt.Sprintf("    return %d;\n", val.Constant))
				} else {
					output.WriteString(fmt.Sprintf("    return v%d;\n", val.ValueID))
				}
			} else if inst.Op == mir.OpAdd || inst.Op == mir.OpSub || inst.Op == mir.OpMul || inst.Op == mir.OpDiv {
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
					case mir.OpAdd:
						op = "+"
					case mir.OpSub:
						op = "-"
					case mir.OpMul:
						op = "*"
					case mir.OpDiv:
						op = "/"
					}
					output.WriteString(fmt.Sprintf("    let v%d = %s %s %s;\n", inst.ID, leftStr, op, rightStr))
				}
			}
		}
		output.WriteString("}\n\n")
	}

	// Add main call
	for _, fn := range mirRep.Functions {
		if fn.Name == "main" {
			output.WriteString("const result = main();\n")
			output.WriteString("console.log(result);\n")
			break
		}
	}

	return output.String()
}
