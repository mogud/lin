package compiler

import (
	"fmt"
	"os"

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

	// Step 3: Code generation (currently just outputs "hello world")
	return c.generateCode(ast)
}

// generateCode generates output from the AST.
// Currently, it just outputs "hello world" as a placeholder.
func (c *Compiler) generateCode(ast *parser.AST) error {
	fmt.Println("hello world")
	return nil
}
