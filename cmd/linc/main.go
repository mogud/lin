package main

import (
	"fmt"
	"os"

	"github.com/mogud/lin/lib/compiler"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <file>\n", os.Args[0])
		os.Exit(1)
	}

	filePath := os.Args[1]

	// Create compiler instance
	c, err := compiler.NewCompiler(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Compile the source file
	if err := c.Compile(); err != nil {
		fmt.Fprintf(os.Stderr, "Compilation error: %v\n", err)
		os.Exit(1)
	}
}
