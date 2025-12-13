package main

import (
	"fmt"
	"os"

	"github.com/mogud/lin/lib/compiler/interpreter"
	"github.com/mogud/lin/lib/compiler/parser"
	"github.com/mogud/lin/lib/compiler/token"
	"github.com/mogud/lin/lib/compiler/tokenizer"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <file>\n", os.Args[0])
		os.Exit(1)
	}

	filePath := os.Args[1]

	// Read source file
	source, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file %s: %v\n", filePath, err)
		os.Exit(1)
	}

	// Step 1: Tokenization
	tkn := tokenizer.NewTokenizer(filePath, source)

	// Tokenize the entire source
	var tokens []*token.Token
	for i := 0; ; i++ {
		tk, err := tkn.Peek(i)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Tokenization error: %v\n", err.Error())
			os.Exit(1)
		}
		if tk == nil {
			// EOF
			break
		}
		// Skip comments
		if tk.TokenType() != token.TypeComment {
			tokens = append(tokens, tk)
		}
	}

	// Step 2: Parsing
	p := parser.NewParser(tkn, tokens)
	ast, err := p.Parse()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Parsing error: %v\n", err)
		os.Exit(1)
	}

	// Step 3: Interpretation
	interp := interpreter.NewInterpreter()
	result, err := interp.Interpret(ast)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Interpretation error: %v\n", err)
		os.Exit(1)
	}

	// Print the result
	fmt.Println(result)
}

