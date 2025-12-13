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
		fmt.Fprintf(os.Stderr, "Usage: %s <file>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  <file> - Source file (.lin) or bytecode file (.lbc) to execute\n")
		os.Exit(1)
	}

	filePath := os.Args[1]
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".lbc":
		// Execute bytecode file
		executeBytecode(filePath)
	case ".lin":
		// Compile source to bytecode and execute
		executeSource(filePath)
	default:
		// Default to source file (compile and execute)
		executeSource(filePath)
	}
}

// executeBytecode executes a bytecode file using VM.
func executeBytecode(bytecodeFile string) {
	// Load bytecode from file
	instructions, err := bytecode.LoadFromFile(bytecodeFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading bytecode: %v\n", err)
		os.Exit(1)
	}

	// Execute bytecode using VM
	vm := bytecode.NewVM()
	result, err := vm.Execute(instructions)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Execution error: %v\n", err)
		os.Exit(1)
	}

	// Print the result
	fmt.Println(result)
}

// executeSource compiles source file to bytecode and executes it.
func executeSource(sourceFile string) {
	// Create compiler instance
	c, err := core.NewCompiler(sourceFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Compile source to bytecode
	instructions, err := c.Compile()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Compilation error: %v\n", err)
		os.Exit(1)
	}

	// Execute bytecode using VM
	vm := bytecode.NewVM()
	result, err := vm.Execute(instructions)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Execution error: %v\n", err)
		os.Exit(1)
	}

	// Print the result
	fmt.Println(result)
}
