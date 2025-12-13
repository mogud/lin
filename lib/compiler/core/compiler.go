package core

import (
	"fmt"
	"os"

	"github.com/mogud/lin/lib/compiler/interpreter"
	"github.com/mogud/lin/lib/compiler/parser"
	"github.com/mogud/lin/lib/compiler/token"
	"github.com/mogud/lin/lib/compiler/tokenizer"
)

// Compiler represents the main compiler structure.
// It orchestrates the compilation process: tokenization, parsing, and code generation.
type Compiler struct {
	filePath string
	source   []byte
}

// NewCompiler creates a new Compiler instance for the given file.
func NewCompiler(filePath string) (*Compiler, error) {
	source, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	return &Compiler{
		filePath: filePath,
		source:   source,
	}, nil
}

// Compile performs the compilation process:
// 1. Tokenization - converts source code into tokens
// 2. Parsing - builds an AST from tokens
// 3. Code generation - generates output (currently just prints "hello world")
func (c *Compiler) Compile() error {
	// Step 1: Tokenization
	tkn := tokenizer.NewTokenizer(c.filePath, c.source)

	// Tokenize the entire source
	var tokens []*token.Token
	for i := 0; ; i++ {
		tk, err := tkn.Peek(i)
		if err != nil {
			// Report tokenization error
			return fmt.Errorf("tokenization error: %w", err.Error())
		}
		if tk == nil {
			// EOF
			break
		}
		tokens = append(tokens, tk)
	}

	// Step 2: Parsing
	p := parser.NewParser(tkn, tokens)
	ast, err := p.Parse()
	if err != nil {
		return fmt.Errorf("parsing error: %w", err)
	}

	// Step 3: Interpretation - execute the AST
	return c.interpret(ast)
}

// interpret interprets and executes the AST.
func (c *Compiler) interpret(ast *parser.AST) error {
	interp := interpreter.NewInterpreter()
	result, err := interp.Interpret(ast)
	if err != nil {
		return fmt.Errorf("interpretation error: %w", err)
	}

	// Print the result
	fmt.Println(result)
	return nil
}
