package main

import (
	"fmt"
	"os"

	"github.com/mogud/lin/lib/compiler/bytecode"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <bytecode_file>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  <bytecode_file> - Bytecode file (.bc) to execute\n")
		os.Exit(1)
	}

	bytecodeFile := os.Args[1]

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
