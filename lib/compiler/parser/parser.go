package parser

import (
	"fmt"

	"github.com/mogud/lin/lib/compiler/token"
	"github.com/mogud/lin/lib/compiler/tokenizer"
)

// Parser performs syntax analysis on tokens.
// It builds an Abstract Syntax Tree (AST) from the token stream
// produced by the tokenizer.
type Parser struct {
	tokenizer *tokenizer.Tokenizer
	tokens    []*token.Token
	pos       int
}

// NewParser creates a new Parser instance.
func NewParser(tkn *tokenizer.Tokenizer, tokens []*token.Token) *Parser {
	return &Parser{
		tokenizer: tkn,
		tokens:    tokens,
		pos:       0,
	}
}

// AST represents the Abstract Syntax Tree.
// This is a placeholder structure for now.
type AST struct {
	// Root node of the AST
	// Will be expanded as the parser is implemented
}

// Parse parses the token stream and builds an AST.
// Currently, it's a minimal implementation that just validates the token stream.
func (p *Parser) Parse() (*AST, error) {
	// Basic validation: check if we have any tokens
	if len(p.tokens) == 0 {
		return &AST{}, nil
	}

	// For now, just validate that we can read all tokens
	// In a full implementation, this would build a proper AST
	for p.pos < len(p.tokens) {
		tk := p.tokens[p.pos]
		if tk == nil {
			break
		}
		p.pos++
	}

	// Return a simple AST
	return &AST{}, nil
}

// current returns the current token without advancing.
func (p *Parser) current() *token.Token {
	if p.pos >= len(p.tokens) {
		return nil
	}
	return p.tokens[p.pos]
}

// peek returns the token at the specified offset without advancing.
func (p *Parser) peek(offset int) *token.Token {
	idx := p.pos + offset
	if idx >= len(p.tokens) {
		return nil
	}
	return p.tokens[idx]
}

// advance advances the parser position and returns the current token.
func (p *Parser) advance() *token.Token {
	if p.pos >= len(p.tokens) {
		return nil
	}
	tk := p.tokens[p.pos]
	p.pos++
	return tk
}

// expect checks if the current token matches the expected type and advances.
// Returns an error if the token doesn't match.
func (p *Parser) expect(ty token.Type) (*token.Token, error) {
	tk := p.current()
	if tk == nil {
		return nil, fmt.Errorf("unexpected EOF, expected %v", ty)
	}
	if tk.TokenType() != ty {
		return nil, fmt.Errorf("unexpected token type %v, expected %v", tk.TokenType(), ty)
	}
	return p.advance(), nil
}
