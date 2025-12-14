package core

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/mogud/lin/lib/compiler/bytecode"
	"github.com/mogud/lin/lib/compiler/common"
	"github.com/mogud/lin/lib/compiler/diagnostic"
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

// UTF-8 BOM (Byte Order Mark) bytes: 0xEF 0xBB 0xBF
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// NewCompiler creates a new Compiler instance for the given file.
// It validates that the source file does not contain a BOM (Byte Order Mark).
// If a BOM is detected, it returns an error with diagnostic information.
func NewCompiler(filePath string) (*Compiler, error) {
	source, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	// Check for UTF-8 BOM
	if len(source) >= 3 && source[0] == utf8BOM[0] && source[1] == utf8BOM[1] && source[2] == utf8BOM[2] {
		// Create a temporary compiler to generate diagnostic
		tempCompiler := &Compiler{
			filePath: filePath,
			source:   source,
		}
		diagSource := tempCompiler.createSource()
		diagnostics := diagnostic.NewDiagnosticGroup()

		// Create diagnostic for BOM error
		diag := &diagnostic.Diagnostic{
			Source: diagSource,
			Text:   "source file contains UTF-8 BOM (Byte Order Mark) at the beginning, which is not allowed",
			Hints: []*diagnostic.Hint{
				{
					Level:    diagnostic.LevelError,
					Location: diagSource.GetLocation(1, 1, 3),
					Messages: []*diagnostic.LevelMessage{
						{
							Texts: []string{"UTF-8 BOM (0xEF 0xBB 0xBF) detected at the beginning of the file"},
						},
					},
				},
			},
		}
		diagnostics.Add(diag)
		tempCompiler.reportDiagnostics(diagnostics)
		return nil, fmt.Errorf("file %s contains UTF-8 BOM, which is not allowed", filePath)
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
	// Check for UTF-8 BOM (defensive check, should already be validated in NewCompiler)
	if len(c.source) >= 3 && c.source[0] == utf8BOM[0] && c.source[1] == utf8BOM[1] && c.source[2] == utf8BOM[2] {
		// Create source for diagnostics
		source := c.createSource()
		diagnostics := diagnostic.NewDiagnosticGroup()

		// Create diagnostic for BOM error
		diag := &diagnostic.Diagnostic{
			Source: source,
			Text:   "source file contains UTF-8 BOM (Byte Order Mark) at the beginning, which is not allowed",
			Hints: []*diagnostic.Hint{
				{
					Level:    diagnostic.LevelError,
					Location: source.GetLocation(1, 1, 3),
					Messages: []*diagnostic.LevelMessage{
						{
							Texts: []string{"UTF-8 BOM detected at the beginning of the file"},
						},
					},
				},
			},
		}
		diagnostics.Add(diag)
		c.reportDiagnostics(diagnostics)
		return nil, fmt.Errorf("source file contains UTF-8 BOM, which is not allowed")
	}

	// Create source for diagnostics
	source := c.createSource()
	diagnostics := diagnostic.NewDiagnosticGroup()

	// Step 1: Tokenization
	tkn := tokenizer.NewTokenizer(c.filePath, c.source)

	// Tokenize the entire source
	var tokens []*token.Token
	for i := 0; ; i++ {
		tk, err := tkn.Peek(i)
		if err != nil {
			// Convert tokenizer error to diagnostic
			diag := c.tokenizerErrorToDiagnostic(err, source)
			diagnostics.Add(diag)
			// Report diagnostics and return error
			c.reportDiagnostics(diagnostics)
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
		// Convert parser error to diagnostic
		diag := c.parserErrorToDiagnostic(err, source, p, tokens)
		diagnostics.Add(diag)
		// Report diagnostics and return error
		c.reportDiagnostics(diagnostics)
		return nil, fmt.Errorf("parsing error: %w", err)
	}

	// Step 3: AST to MIR
	astToMir := mir.NewASTToMIR()
	mirRep, err := astToMir.Convert(ast)
	if err != nil {
		// For AST to MIR errors, we may not have location info, so use simple error
		return nil, fmt.Errorf("AST to MIR conversion error: %w", err)
	}

	return mirRep, nil
}

// fileSource wraps a MemorySource to provide file path information.
type fileSource struct {
	diagnostic.Source
	filePath string
}

func (f *fileSource) GetPath() string {
	return f.filePath
}

// createSource creates a MemorySource from the source code bytes with file path.
func (c *Compiler) createSource() diagnostic.Source {
	lines := strings.Split(string(c.source), "\n")
	memSource := diagnostic.NewMemorySource(len(lines))
	for _, line := range lines {
		memSource.AddLine(diagnostic.LineStatusCode, line)
	}
	return &fileSource{
		Source:   memSource,
		filePath: c.filePath,
	}
}

// tokenizerErrorToDiagnostic converts a tokenizer error to a diagnostic.
func (c *Compiler) tokenizerErrorToDiagnostic(err tokenizer.IError, source diagnostic.Source) *diagnostic.Diagnostic {
	// Extract error information
	errMsg := err.Error().Error()

	// Parse error message to extract line and column
	// Error format: "tokenizer error, <filePath>(<line>:<column>): <message>"
	line := 1
	column := 1

	// Try to extract line and column from error message using regex
	re := regexp.MustCompile(`\((\d+):(\d+)\):`)
	matches := re.FindStringSubmatch(errMsg)
	if len(matches) >= 3 {
		if l, err := strconv.Atoi(matches[1]); err == nil {
			line = l
		}
		if col, err := strconv.Atoi(matches[2]); err == nil {
			column = col
		}
	}

	// Get location from source
	loc := source.GetLocation(line, column, 1)
	if loc == nil {
		// Fallback: create location from line/column
		loc = &common.Location{
			Line:   line,
			Column: column,
			Length: 1,
		}
	}

	return &diagnostic.Diagnostic{
		Source: source,
		Text:   errMsg,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: loc,
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{errMsg},
					},
				},
			},
		},
	}
}

// parserErrorToDiagnostic converts a parser error to a diagnostic.
func (c *Compiler) parserErrorToDiagnostic(err error, source diagnostic.Source, p *parser.Parser, tokens []*token.Token) *diagnostic.Diagnostic {
	errMsg := err.Error()

	// Try to get location from tokens
	// Since we can't access p.pos directly, we'll use the last token or first token
	var loc *common.Location

	// Try to find a token that might be related to the error
	// Use the last token as a reasonable guess for where the error occurred
	if len(tokens) > 0 {
		// Try to find the last non-nil token
		for i := len(tokens) - 1; i >= 0; i-- {
			if tokens[i] != nil {
				tk := tokens[i]
				tkLoc := tk.Pos()
				loc = source.GetLocationByOffset(tkLoc.Offset, tkLoc.Length)
				if loc == nil {
					loc = tkLoc
				}
				break
			}
		}
	}

	// If we still don't have a location, use fallback
	if loc == nil {
		// Ultimate fallback
		loc = source.GetLocation(1, 1, 1)
		if loc == nil {
			loc = &common.Location{
				Line:   1,
				Column: 1,
				Length: 1,
			}
		}
	}

	return &diagnostic.Diagnostic{
		Source: source,
		Text:   errMsg,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: loc,
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{errMsg},
					},
				},
			},
		},
	}
}

// reportDiagnostics reports diagnostics to stderr using the default render device.
func (c *Compiler) reportDiagnostics(group *diagnostic.DiagnosticGroup) {
	if group.Count() == 0 {
		return
	}

	device := diagnostic.NewDefaultRenderDevice(os.Stderr, diagnostic.DefaultRenderOption)
	if err := group.Report(device); err != nil {
		// If reporting fails, fall back to simple error output
		fmt.Fprintf(os.Stderr, "Error reporting diagnostics: %v\n", err)
	}
}
