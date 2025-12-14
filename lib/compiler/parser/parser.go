package parser

import (
	"fmt"
	"strings"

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
// A Lin source file consists of:
// 1. Operator precedence directives (handled by tokenizer, not parsed here)
// 2. Function declarations
// The main function (if present) is the entry point, has no parameters, and returns Int.
func (p *Parser) Parse() (*AST, error) {
	ast := &AST{
		Declarations: make([]Decl, 0),
	}

	// Parse all declarations in the file
	for {
		// Skip comments and whitespace
		p.skipComments()

		// If no more tokens, we're done
		if p.pos >= len(p.tokens) {
			break
		}

		// Check if this is a function declaration
		tk := p.current()
		if tk != nil && tk.TokenType() == token.TypeIdentifier {
			// Check if it's the "func" keyword
			identStr := p.tokenizer.String(tk)
			if identStr == "func" {
				// Parse function declaration
				funcDecl, err := p.parseFunctionDecl()
				if err != nil {
					return nil, err
				}

				// Validate main function: must have no parameters and return type must be Int
				if funcDecl.Name == "main" {
					if len(funcDecl.Parameters) > 0 {
						return nil, fmt.Errorf("main function must have no parameters")
					}
					if funcDecl.ReturnType != types.TypeInt {
						return nil, fmt.Errorf("main function must return Int, got %v", funcDecl.ReturnType)
					}
				}

				ast.Declarations = append(ast.Declarations, funcDecl)
				continue
			}
		}

		// If we get here, it's not a recognized declaration
		// This could be an error or we've reached the end
		if tk != nil {
			return nil, fmt.Errorf("unexpected token at position %d: expected function declaration", p.pos)
		}
		break
	}

	return ast, nil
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

// parsePrimary parses primary expressions (integers, identifiers, function calls, parenthesized expressions).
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

	case token.TypeString:
		// Parse string literal
		p.advance()
		// Get string value with escape sequences processed
		value, err := p.parseStringValue(tk)
		if err != nil {
			return nil, fmt.Errorf("failed to parse string: %w", err)
		}
		return &StringLiteral{
			Value: value,
			loc:   tk.Pos(),
		}, nil

	case token.TypeIdentifier:
		// Parse identifier - could be a variable, function call, or return keyword
		identName := p.tokenizer.String(tk)
		identStartLoc := tk.Pos()
		p.advance()

		// Check if it's the "return" keyword
		if identName == "return" {
			return p.parseReturnExpr(identStartLoc)
		}

		// Check if next token is '(' - if so, it's a function call
		nextTk := p.current()
		if nextTk != nil && nextTk.TokenType() == token.TypeSign && nextTk.SignType() == token.SignTypeLeftParen {
			// It's a function call
			return p.parseCallExpr(identName, identStartLoc)
		}

		// Otherwise, it's just an identifier (variable reference)
		// For now, we'll return an error since we don't have variable support yet
		// TODO: Add IdentifierExpr for variable references
		return nil, fmt.Errorf("identifier expressions not yet supported: %s", identName)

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
		return nil, fmt.Errorf("unexpected token type: %v, expected integer, string, identifier, or '('", tk.TokenType())
	}
}

// parseStringValue parses a string value from a token, processing escape sequences.
func (p *Parser) parseStringValue(tk *token.Token) (string, error) {
	// Get the raw string from tokenizer (this includes delimiters and escape sequences)
	rawStr := p.tokenizer.String(tk)
	escapes := tk.Escapes()
	tkPos := tk.Pos()

	// If there are no escape sequences, we still need to remove delimiters
	// For single-line strings: remove leading `\` and trailing `\`
	// For multi-line strings: remove leading `"` and trailing `"`
	if len(escapes) == 0 {
		// Remove delimiters - the raw string includes them
		// For now, return as-is (we'll handle delimiter removal if needed)
		return rawStr, nil
	}

	// Process escape sequences
	// Build the result string by processing the raw string and replacing escapes
	var result strings.Builder
	rawBytes := []byte(rawStr)
	escapeIndex := 0

	for i := 0; i < len(rawBytes); {
		// Check if we're at an escape sequence position
		if escapeIndex < len(escapes) {
			escape := escapes[escapeIndex]
			escapePos := escape.Pos()
			// Calculate offset relative to token start
			escapeOffset := escapePos.Offset - tkPos.Offset

			if i >= escapeOffset && i < escapeOffset+escapePos.Length {
				// We're inside an escape sequence
				// Write the escape character and skip the entire escape sequence
				result.WriteRune(escape.Char())
				i = escapeOffset + escapePos.Length
				escapeIndex++
				continue
			}
		}

		// Not at an escape, copy the character
		// Handle UTF-8 encoding
		if rawBytes[i] < 0x80 {
			result.WriteByte(rawBytes[i])
			i++
		} else {
			// Multi-byte UTF-8 character
			// Find the end of the UTF-8 sequence
			start := i
			for i < len(rawBytes) && (rawBytes[i]&0xC0) == 0x80 {
				i++
			}
			if i < len(rawBytes) {
				i++
			}
			result.Write(rawBytes[start:i])
		}
	}

	return result.String(), nil
}

// parseCallExpr parses a function call expression.
// Syntax: functionName(arg1, arg2, arg3)
func (p *Parser) parseCallExpr(callee string, startLoc *common.Location) (Expr, error) {
	// Expect left parenthesis (already checked in parsePrimary)
	leftParen, err := p.expect(token.TypeSign)
	if err != nil {
		return nil, err
	}
	if leftParen.SignType() != token.SignTypeLeftParen {
		return nil, fmt.Errorf("expected '(', got %v", leftParen.SignType())
	}

	var args []Expr
	var rightParenLoc *common.Location

	// Check if argument list is empty
	tk := p.current()
	if tk != nil && tk.TokenType() == token.TypeSign && tk.SignType() == token.SignTypeRightParen {
		// Empty argument list
		rightParenLoc = tk.Pos()
		p.advance()
	} else {
		// Parse arguments
		for {
			// Parse argument expression
			arg, err := p.parseExpression()
			if err != nil {
				return nil, fmt.Errorf("failed to parse function argument: %w", err)
			}
			args = append(args, arg)

			// Check for comma or right parenthesis
			tk = p.current()
			if tk == nil {
				return nil, fmt.Errorf("unexpected EOF in function call arguments")
			}
			if tk.TokenType() == token.TypeSign {
				if tk.SignType() == token.SignTypeRightParen {
					// End of argument list
					rightParenLoc = tk.Pos()
					p.advance()
					break
				} else if tk.SignType() == token.SignTypeComma {
					// More arguments
					p.advance()
					continue
				}
			}
			return nil, fmt.Errorf("expected ',' or ')', got %v", tk.TokenType())
		}
	}

	// Create location spanning from function name to closing ')'
	loc := &common.Location{
		Offset: startLoc.Offset,
		Length: rightParenLoc.Offset + rightParenLoc.Length - startLoc.Offset,
		Line:   startLoc.Line,
		Column: startLoc.Column,
	}

	return &CallExpr{
		Callee: callee,
		Args:   args,
		loc:    loc,
	}, nil
}

// parseReturnExpr parses a return expression.
// Syntax: return expression
// The return type of ReturnExpr is Never.
func (p *Parser) parseReturnExpr(startLoc *common.Location) (Expr, error) {
	// Parse the expression to return
	value, err := p.parseExpression()
	if err != nil {
		return nil, fmt.Errorf("failed to parse return value: %w", err)
	}

	// Create location spanning from "return" to the end of the expression
	loc := &common.Location{
		Offset: startLoc.Offset,
		Length: value.Location().Offset + value.Location().Length - startLoc.Offset,
		Line:   startLoc.Line,
		Column: startLoc.Column,
	}

	return &ReturnExpr{
		Value: value,
		loc:   loc,
	}, nil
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

// parseType parses a type name from the token stream.
func (p *Parser) parseType() (types.Type, error) {
	tk := p.current()
	if tk == nil {
		return types.TypeInvalid, fmt.Errorf("unexpected EOF, expected type")
	}

	if tk.TokenType() != token.TypeIdentifier {
		return types.TypeInvalid, fmt.Errorf("unexpected token type %v, expected identifier for type", tk.TokenType())
	}

	typeName := p.tokenizer.String(tk)
	p.advance()

	// Map type name to Type enum
	switch typeName {
	case "Bool":
		return types.TypeBool, nil
	case "Int8":
		return types.TypeInt8, nil
	case "Int16":
		return types.TypeInt16, nil
	case "Int32":
		return types.TypeInt32, nil
	case "Int64":
		return types.TypeInt64, nil
	case "Int128":
		return types.TypeInt128, nil
	case "Int":
		return types.TypeInt, nil
	case "UInt8":
		return types.TypeUInt8, nil
	case "UInt16":
		return types.TypeUInt16, nil
	case "UInt32":
		return types.TypeUInt32, nil
	case "UInt64":
		return types.TypeUInt64, nil
	case "UInt128":
		return types.TypeUInt128, nil
	case "UInt":
		return types.TypeUInt, nil
	case "Float16":
		return types.TypeFloat16, nil
	case "Float32":
		return types.TypeFloat32, nil
	case "Float64":
		return types.TypeFloat64, nil
	case "Char":
		return types.TypeChar, nil
	case "String":
		return types.TypeString, nil
	case "Any":
		return types.TypeAny, nil
	case "Never":
		return types.TypeNever, nil
	case "Unit":
		return types.TypeUnit, nil
	default:
		return types.TypeInvalid, fmt.Errorf("unknown type: %s", typeName)
	}
}

// parseParameterList parses a parameter list: (param1: Type1, param2: Type2)
func (p *Parser) parseParameterList() ([]*Parameter, error) {
	// Expect left parenthesis
	leftParen, err := p.expect(token.TypeSign)
	if err != nil {
		return nil, err
	}
	if leftParen.SignType() != token.SignTypeLeftParen {
		return nil, fmt.Errorf("expected '(', got %v", leftParen.SignType())
	}

	var params []*Parameter

	// Check if parameter list is empty
	tk := p.current()
	if tk != nil && tk.TokenType() == token.TypeSign && tk.SignType() == token.SignTypeRightParen {
		// Empty parameter list
		p.advance()
		return params, nil
	}

	// Parse parameters
	for {
		// Parse parameter name
		nameTk := p.current()
		if nameTk == nil || nameTk.TokenType() != token.TypeIdentifier {
			return nil, fmt.Errorf("expected parameter name, got %v", nameTk)
		}
		paramName := p.tokenizer.String(nameTk)
		paramStartLoc := nameTk.Pos()
		p.advance()

		// Expect colon
		colon, err := p.expect(token.TypeSign)
		if err != nil {
			return nil, err
		}
		if colon.SignType() != token.SignTypeColon {
			return nil, fmt.Errorf("expected ':', got %v", colon.SignType())
		}

		// Parse parameter type
		paramType, err := p.parseType()
		if err != nil {
			return nil, fmt.Errorf("failed to parse parameter type: %w", err)
		}

		// Create parameter
		paramLoc := &common.Location{
			Offset: paramStartLoc.Offset,
			Length: colon.Pos().Offset + colon.Pos().Length - paramStartLoc.Offset,
			Line:   paramStartLoc.Line,
			Column: paramStartLoc.Column,
		}
		params = append(params, &Parameter{
			Name: paramName,
			Type: paramType,
			loc:  paramLoc,
		})

		// Check for comma or right parenthesis
		tk = p.current()
		if tk == nil {
			return nil, fmt.Errorf("unexpected EOF in parameter list")
		}
		if tk.TokenType() == token.TypeSign {
			if tk.SignType() == token.SignTypeRightParen {
				// End of parameter list
				p.advance()
				break
			} else if tk.SignType() == token.SignTypeComma {
				// More parameters
				p.advance()
				continue
			}
		}
		return nil, fmt.Errorf("expected ',' or ')', got %v", tk.TokenType())
	}

	return params, nil
}

// parseFunctionDecl parses a function declaration.
// Syntax: func functionName(param1: Type1, param2: Type2): ReturnType { body }
func (p *Parser) parseFunctionDecl() (*FunctionDecl, error) {
	startLoc := p.current().Pos()

	// Expect "func" keyword
	funcTk, err := p.expect(token.TypeIdentifier)
	if err != nil {
		return nil, err
	}
	funcStr := p.tokenizer.String(funcTk)
	if funcStr != "func" {
		return nil, fmt.Errorf("expected 'func', got %s", funcStr)
	}

	// Parse function name
	nameTk := p.current()
	if nameTk == nil || nameTk.TokenType() != token.TypeIdentifier {
		return nil, fmt.Errorf("expected function name, got %v", nameTk)
	}
	funcName := p.tokenizer.String(nameTk)
	p.advance()

	// Parse parameter list
	params, err := p.parseParameterList()
	if err != nil {
		return nil, fmt.Errorf("failed to parse parameter list: %w", err)
	}

	// Expect colon for return type
	colon, err := p.expect(token.TypeSign)
	if err != nil {
		return nil, err
	}
	if colon.SignType() != token.SignTypeColon {
		return nil, fmt.Errorf("expected ':' before return type, got %v", colon.SignType())
	}

	// Parse return type
	returnType, err := p.parseType()
	if err != nil {
		return nil, fmt.Errorf("failed to parse return type: %w", err)
	}

	// Parse function body (expecting { expression })
	bodyStartLoc := p.current()
	if bodyStartLoc == nil {
		return nil, fmt.Errorf("unexpected EOF, expected function body")
	}
	if bodyStartLoc.TokenType() != token.TypeSign || bodyStartLoc.SignType() != token.SignTypeLeftBrace {
		return nil, fmt.Errorf("expected '{' for function body, got %v", bodyStartLoc.TokenType())
	}

	p.advance() // consume '{'

	// Parse function body: a sequence of expressions (greedy parsing)
	// Rules:
	// - Empty body -> returns Unit (body = nil)
	// - Single expression -> that expression's value is the return value
	// - Multiple expressions -> BlockExpr containing all expressions
	// - return expression -> ReturnExpr (returns Never, but the value is the function's return value)
	var body Expr
	var expressions []Expr

	// Skip comments and whitespace
	p.skipComments()

	// Check if body is empty
	if p.pos < len(p.tokens) {
		tk := p.current()
		if tk != nil && tk.TokenType() == token.TypeSign && tk.SignType() == token.SignTypeRightBrace {
			// Empty body -> returns Unit
			body = nil
		} else {
			// Parse expressions greedily until we hit '}'
			// Rules:
			// - Multiple expressions cannot be on the same line
			// - If multiple expressions are on the same line, they must be separated by ';'
			// - Expressions on different lines are automatically separated
			bodyStartLoc := tk.Pos()

			for {
				// Check if we've reached the end
				tk := p.current()
				if tk == nil {
					return nil, fmt.Errorf("unexpected EOF in function body")
				}
				if tk.TokenType() == token.TypeSign && tk.SignType() == token.SignTypeRightBrace {
					break
				}

				// Parse an expression (greedy - will consume as much as possible)
				expr, err := p.parseExpression()
				if err != nil {
					return nil, fmt.Errorf("failed to parse expression in function body: %w", err)
				}
				expressions = append(expressions, expr)

				// Get the line number of the expression end
				exprEndLine := expr.Location().Line

				// Skip comments after expression
				p.skipComments()

				// Check what comes after the expression
				tk = p.current()
				if tk == nil {
					return nil, fmt.Errorf("unexpected EOF in function body")
				}
				if tk.TokenType() == token.TypeSign && tk.SignType() == token.SignTypeRightBrace {
					break
				}

				// Check if we need a semicolon separator
				nextLine := tk.Pos().Line
				if nextLine == exprEndLine {
					// Next expression is on the same line - must have semicolon
					if tk.TokenType() != token.TypeSign || tk.SignType() != token.SignTypeSemicolon {
						return nil, fmt.Errorf("multiple expressions on the same line must be separated by ';'")
					}
					// Consume the semicolon
					p.advance()
					p.skipComments()
				} else {
					// Next expression is on a different line - no semicolon needed
					// But if there's a semicolon, consume it (optional trailing semicolon)
					if tk.TokenType() == token.TypeSign && tk.SignType() == token.SignTypeSemicolon {
						p.advance()
						p.skipComments()
					}
				}
			}

			// Determine body structure based on number of expressions
			if len(expressions) == 0 {
				// Empty body -> returns Unit
				body = nil
			} else if len(expressions) == 1 {
				// Single expression -> that expression's value is the return value
				body = expressions[0]
			} else {
				// Multiple expressions -> BlockExpr
				// The last expression's value is the return value
				bodyEndLoc := expressions[len(expressions)-1].Location()
				loc := &common.Location{
					Offset: bodyStartLoc.Offset,
					Length: bodyEndLoc.Offset + bodyEndLoc.Length - bodyStartLoc.Offset,
					Line:   bodyStartLoc.Line,
					Column: bodyStartLoc.Column,
				}
				body = &BlockExpr{
					Expressions: expressions,
					loc:         loc,
				}
			}
		}
	}

	// Expect closing '}'
	p.skipComments()
	rightBrace, expectErr := p.expect(token.TypeSign)
	if expectErr != nil {
		return nil, fmt.Errorf("expected '}' after function body: %w", expectErr)
	}
	if rightBrace.SignType() != token.SignTypeRightBrace {
		return nil, fmt.Errorf("expected '}', got %v", rightBrace.SignType())
	}

	// Create location spanning the entire function
	loc := &common.Location{
		Offset: startLoc.Offset,
		Length: rightBrace.Pos().Offset + rightBrace.Pos().Length - startLoc.Offset,
		Line:   startLoc.Line,
		Column: startLoc.Column,
	}

	return &FunctionDecl{
		Name:       funcName,
		Parameters: params,
		ReturnType: returnType,
		Body:       body,
		loc:        loc,
	}, nil
}
