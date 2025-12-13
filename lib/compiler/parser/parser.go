package parser

import (
	"fmt"

	"github.com/mogud/lin/lib/compiler/common"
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

// Parse parses the token stream and builds an AST.
// It parses an expression and returns the AST.
func (p *Parser) Parse() (*AST, error) {
	// Skip comments and whitespace at the beginning
	p.skipComments()

	// If no tokens, return empty AST
	if p.pos >= len(p.tokens) {
		return &AST{Root: nil}, nil
	}

	// Parse an expression
	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	// Skip trailing comments
	p.skipComments()

	// Check if there are unexpected tokens
	if p.pos < len(p.tokens) {
		tk := p.current()
		if tk != nil {
			return nil, fmt.Errorf("unexpected token at position %d", p.pos)
		}
	}

	return &AST{Root: expr}, nil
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

// skipComments skips comment tokens.
func (p *Parser) skipComments() {
	for p.pos < len(p.tokens) {
		tk := p.current()
		if tk == nil || tk.TokenType() != token.TypeComment {
			break
		}
		p.advance()
	}
}

// getOperatorString returns the operator string from a token.
func (p *Parser) getOperatorString(tk *token.Token) string {
	if tk == nil || tk.TokenType() != token.TypeOperator {
		return ""
	}
	return p.tokenizer.String(tk)
}

// parseExpression parses an expression with operator precedence.
// Uses recursive descent parsing with precedence climbing.
func (p *Parser) parseExpression() (Expr, error) {
	return p.parseAdditive()
}

// parseAdditive parses additive expressions (+, -).
// This has lower precedence than multiplicative expressions.
func (p *Parser) parseAdditive() (Expr, error) {
	// Parse left side (multiplicative expression)
	left, err := p.parseMultiplicative()
	if err != nil {
		return nil, err
	}

	// Parse right side with same or lower precedence operators
	for {
		tk := p.current()
		if tk == nil {
			break
		}

		op := p.getOperatorString(tk)
		if op != "+" && op != "-" {
			break
		}

		// Consume the operator
		p.advance()

		// Parse right side
		right, err := p.parseMultiplicative()
		if err != nil {
			return nil, err
		}

		// Create binary expression
		loc := &common.Location{
			Offset: left.Location().Offset,
			Length: right.Location().Offset + right.Location().Length - left.Location().Offset,
			Line:   left.Location().Line,
			Column: left.Location().Column,
		}

		left = &BinaryExpr{
			Left:     left,
			Operator: op,
			Right:    right,
			loc:      loc,
		}
	}

	return left, nil
}

// parseMultiplicative parses multiplicative expressions (*, /).
// This has higher precedence than additive expressions.
func (p *Parser) parseMultiplicative() (Expr, error) {
	// Parse left side (primary expression)
	left, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}

	// Parse right side with same or lower precedence operators
	for {
		tk := p.current()
		if tk == nil {
			break
		}

		op := p.getOperatorString(tk)
		if op != "*" && op != "/" {
			break
		}

		// Consume the operator
		p.advance()

		// Parse right side
		right, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}

		// Create binary expression
		loc := &common.Location{
			Offset: left.Location().Offset,
			Length: right.Location().Offset + right.Location().Length - left.Location().Offset,
			Line:   left.Location().Line,
			Column: left.Location().Column,
		}

		left = &BinaryExpr{
			Left:     left,
			Operator: op,
			Right:    right,
			loc:      loc,
		}
	}

	return left, nil
}

// parsePrimary parses primary expressions (integers, parenthesized expressions).
func (p *Parser) parsePrimary() (Expr, error) {
	tk := p.current()
	if tk == nil {
		return nil, fmt.Errorf("unexpected EOF, expected expression")
	}

	switch tk.TokenType() {
	case token.TypeInteger:
		// Parse integer literal
		p.advance()
		// Get integer value from tokenizer string representation
		value, err := p.parseIntegerValue(tk)
		if err != nil {
			return nil, fmt.Errorf("failed to parse integer: %w", err)
		}
		return &IntegerLiteral{
			Value: value,
			loc:   tk.Pos(),
		}, nil

	case token.TypeSign:
		// Check if it's a left parenthesis
		if tk.SignType() == token.SignTypeLeftParen {
			// Parse parenthesized expression
			startLoc := tk.Pos()
			p.advance() // consume '('

			// Parse expression inside parentheses
			expr, err := p.parseExpression()
			if err != nil {
				return nil, err
			}

			// Expect right parenthesis
			rightParen, err := p.expect(token.TypeSign)
			if err != nil {
				return nil, err
			}
			if rightParen.SignType() != token.SignTypeRightParen {
				return nil, fmt.Errorf("expected ')', got %v", rightParen.SignType())
			}

			// Create location spanning from '(' to ')'
			loc := &common.Location{
				Offset: startLoc.Offset,
				Length: rightParen.Pos().Offset + rightParen.Pos().Length - startLoc.Offset,
				Line:   startLoc.Line,
				Column: startLoc.Column,
			}

			return &ParenExpr{
				Expr: expr,
				loc:  loc,
			}, nil
		}
		return nil, fmt.Errorf("unexpected sign type: %v", tk.SignType())

	default:
		return nil, fmt.Errorf("unexpected token type: %v, expected integer or '('", tk.TokenType())
	}
}

// parseIntegerValue parses an integer value from a token's string representation.
func (p *Parser) parseIntegerValue(tk *token.Token) (int64, error) {
	str := p.tokenizer.String(tk)

	// Parse the integer string
	var value int64
	var sign int64 = 1
	start := 0

	// Handle sign
	if len(str) > 0 {
		if str[0] == '+' {
			sign = 1
			start = 1
		} else if str[0] == '-' {
			sign = -1
			start = 1
		}
	}

	// Parse digits
	for i := start; i < len(str); i++ {
		ch := str[i]
		if ch == '_' {
			// Skip underscore separators
			continue
		}
		if ch < '0' || ch > '9' {
			// Stop at non-digit (might be suffix like 'i', 'u', etc.)
			break
		}
		value = value*10 + int64(ch-'0')
	}

	return sign * value, nil
}
