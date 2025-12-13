package core

import (
	"fmt"
	"os"

	"github.com/mogud/lin/lib/compiler/bytecode"
	"github.com/mogud/lin/lib/compiler/mir"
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
// 3. AST to MIR - converts AST to Medium-level Intermediate Representation
// 4. MIR to Bytecode - generates bytecode from MIR
func (c *Compiler) Compile() ([]*bytecode.Instruction, error) {
	mirRep, err := c.CompileToMIR()
	if err != nil {
		return nil, err
	}

	// MIR to Bytecode
	mirToBytecode := mir.NewMIRToBytecode()
	instructions, err := mirToBytecode.Convert(mirRep)
	if err != nil {
		return nil, fmt.Errorf("MIR to bytecode conversion error: %w", err)
	}

	return instructions, nil
}

// CompileToMIR compiles the source to MIR representation.
// This is useful when you need MIR for other code generation targets.
func (c *Compiler) CompileToMIR() (*mir.MIR, error) {
	// Step 1: Tokenization
	tkn := tokenizer.NewTokenizer(c.filePath, c.source)

	// Tokenize the entire source
	var tokens []*token.Token
	for i := 0; ; i++ {
		tk, err := tkn.Peek(i)
		if err != nil {
			// Report tokenization error
			return nil, fmt.Errorf("tokenization error: %w", err.Error())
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
		return nil, fmt.Errorf("parsing error: %w", err)
	}

	// Step 3: AST to MIR
	astToMir := mir.NewASTToMIR()
	mirRep, err := astToMir.Convert(ast)
	if err != nil {
		return nil, fmt.Errorf("AST to MIR conversion error: %w", err)
	}

	return mirRep, nil
}
