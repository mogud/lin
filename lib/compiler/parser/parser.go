package parser

import (
	"fmt"

	"github.com/mogud/lin/lib/compiler/common"
	"github.com/mogud/lin/lib/compiler/token"
	"github.com/mogud/lin/lib/compiler/tokenizer"
	"github.com/mogud/lin/lib/compiler/types"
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
		// Get integer value and type from tokenizer string representation
		value, intType, err := p.parseIntegerValue(tk)
		if err != nil {
			return nil, fmt.Errorf("failed to parse integer: %w", err)
		}
		return &IntegerLiteral{
			Value: value,
			Type:  intType,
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

// parseIntegerValue parses an integer value and type from a token's string representation.
// Returns the value, the integer type, and an error.
func (p *Parser) parseIntegerValue(tk *token.Token) (int64, types.Type, error) {
	str := p.tokenizer.String(tk)
	bits := tk.Bits()

	// Determine the integer type from the suffix
	var intType types.Type
	switch bits {
	case 8:
		intType = types.TypeInt8
	case 16:
		intType = types.TypeInt16
	case 32:
		intType = types.TypeInt32
	case 64:
		intType = types.TypeInt64
	case 128:
		intType = types.TypeInt128
	case -1:
		// Check if string ends with 'in' (platform-dependent signed) or no suffix
		if len(str) >= 2 && str[len(str)-2:] == "in" {
			intType = types.TypeInt // Platform-dependent signed integer (in suffix)
		} else {
			intType = types.TypeInt64 // No suffix, default to Int64
		}
	case -2:
		intType = types.TypeUInt // Platform-dependent unsigned integer (un suffix)
	case -8:
		intType = types.TypeUInt8
	case -16:
		intType = types.TypeUInt16
	case -32:
		intType = types.TypeUInt32
	case -64:
		intType = types.TypeUInt64
	case -128:
		intType = types.TypeUInt128
	case -999:
		// Invalid suffix - report error
		return 0, types.TypeInvalid, fmt.Errorf("invalid integer suffix, expected one of: i8, i16, i32, i64, i128, in, u8, u16, u32, u64, u128, un")
	default:
		// Unknown bits value, default to Int64
		intType = types.TypeInt64
	}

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

	// Determine base (decimal, hex, octal, binary)
	base := 10
	baseStart := start

	if len(str) > start+1 {
		if str[start] == '0' {
			switch str[start+1] {
			case 'x', 'X':
				base = 16
				baseStart = start + 2
			case 'o', 'O':
				base = 8
				baseStart = start + 2
			case 'b', 'B':
				base = 2
				baseStart = start + 2
			}
		}
	}

	// Parse digits according to base
	// Stop when we encounter suffix characters 'i' or 'u'
	for i := baseStart; i < len(str); i++ {
		ch := str[i]

		// Stop at suffix characters
		if ch == 'i' || ch == 'u' {
			break
		}

		if ch == '_' {
			// Skip underscore separators
			continue
		}

		var digit int64
		var validDigit bool
		switch base {
		case 16:
			if ch >= '0' && ch <= '9' {
				digit = int64(ch - '0')
				validDigit = true
			} else if ch >= 'a' && ch <= 'f' {
				digit = int64(ch - 'a' + 10)
				validDigit = true
			} else if ch >= 'A' && ch <= 'F' {
				digit = int64(ch - 'A' + 10)
				validDigit = true
			}
		case 8:
			if ch >= '0' && ch <= '7' {
				digit = int64(ch - '0')
				validDigit = true
			}
		case 2:
			if ch >= '0' && ch <= '1' {
				digit = int64(ch - '0')
				validDigit = true
			}
		default: // decimal
			if ch >= '0' && ch <= '9' {
				digit = int64(ch - '0')
				validDigit = true
			}
		}

		if !validDigit {
			// Stop at invalid character (might be suffix or error)
			break
		}

		value = value*int64(base) + digit
	}

	return sign * value, intType, nil
}
