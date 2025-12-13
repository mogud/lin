package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mogud/lin/lib/compiler/bytecode"
	"github.com/mogud/lin/lib/compiler/core"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <file> [output]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  <file>   - Source file to compile\n")
		fmt.Fprintf(os.Stderr, "  [output] - Optional output file for bytecode (default: <file>.lbc)\n")
		os.Exit(1)
	}

	filePath := os.Args[1]

	// Create compiler instance
	c, err := core.NewCompiler(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Compile the source file to bytecode
	instructions, err := c.Compile()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Compilation error: %v\n", err)
		os.Exit(1)
	}

	// Determine output file
	var outputFile string
	if len(os.Args) >= 3 {
		outputFile = os.Args[2]
	} else {
		// Default: replace extension with .lbc
		ext := filepath.Ext(filePath)
		outputFile = strings.TrimSuffix(filePath, ext) + ".lbc"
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
}
