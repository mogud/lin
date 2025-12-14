package tokenizer

import (
	"strings"

	"github.com/mogud/lin/lib/compiler/common"
	"github.com/mogud/lin/lib/compiler/operator"
	"github.com/mogud/lin/lib/compiler/token"
)

func NewTokenizer(filePath string, bytes []byte) *Tokenizer {
	return &Tokenizer{
		filePath:      filePath,
		payload:       bytes,
		line:          1,
		column:        1,
		operatorReg:   operator.NewRegistry(),
		lastTokenLine: 0,
	}
}

type Tokenizer struct {
	filePath    string
	payload     []byte
	offset      int
	line        int
	column      int
	tokens      []*token.Token
	err         IError
	operatorReg *operator.Registry
	// Track the last non-whitespace token's line to detect line start
	lastTokenLine int
}

func (ss *Tokenizer) Peek(n int) (*token.Token, IError) {
	if ss.err != nil {
		return nil, ss.err
	}

	if n < 0 {
		return nil, nil
	}

	need := n - len(ss.tokens) + 1
	for i := 0; i < need; i++ {
		ss.readToken()
	}

	if ss.err != nil {
		return nil, ss.err
	}
	return ss.tokens[n], nil
}

func (ss *Tokenizer) Consume(n int) IError {
	if ss.err != nil {
		return ss.err
	}

	if n <= 0 {
		return nil
	}

	need := n - len(ss.tokens)
	for i := 0; i < need; i++ {
		ss.readToken()
	}

	if ss.err != nil {
		return ss.err
	}
	ss.tokens = ss.tokens[n:]
	return nil
}

func (ss *Tokenizer) SliceByPos(pos *common.Location) []byte {
	return ss.payload[pos.Offset : pos.Offset+pos.Length]
}

func (ss *Tokenizer) Slice(beg, end int) []byte {
	return ss.payload[beg:end]
}

func (ss *Tokenizer) String(tk *token.Token) string {
	pos := tk.Pos()
	return string(ss.payload[pos.Offset : pos.Offset+pos.Length])
}

func (ss *Tokenizer) readToken() {
	for {
		if ss.err != nil {
			return
		}

		if ss.eof() {
			ss.tokens = append(ss.tokens, nil)
			return
		}

		cur := ss.payload[ss.offset]
		switch cur {
		case 0, '\v', '\f', '\t', ' ', '\n', '\r':
			// Check if we're at line start before skipping whitespace
			wasAtLineStart := ss.isAtLineStart()
			ss.advanceWhitespaces()
			// After skipping whitespace, if we were at line start, check for operator precedence directive
			if wasAtLineStart && !ss.eof() {
				cur = ss.payload[ss.offset]
				c, n := ss.peekCharacter()
				if ss.isIdentifierHeadAscii(cur) || (n > 0 && ss.isIdentifierHead(c)) {
					if ss.maybeParseOperatorPrecedenceDirective() {
						continue // Directive parsed, continue to next token
					}
				}
			}
			continue
		case '#':
			ss.sign(token.SignTypePragma)
			return
		case '(':
			ss.sign(token.SignTypeLeftParen)
			return
		case ')':
			ss.sign(token.SignTypeRightParen)
			return
		case ',':
			ss.sign(token.SignTypeComma)
			return
		case ':':
			ss.sign(token.SignTypeColon)
			return
		case ';':
			ss.sign(token.SignTypeSemicolon)
			return
		case '[':
			ss.sign(token.SignTypeLeftBracket)
			return
		case ']':
			ss.sign(token.SignTypeRightBracket)
			return
		case '{':
			ss.sign(token.SignTypeLeftBrace)
			return
		case '}':
			ss.sign(token.SignTypeRightBrace)
			return
		case '/':
			ss.maybeComment()
			return
		case '\'':
			ss.compileTimeChar()
			return
		case '\\':
			ss.singleLineString()
			return
		case '"':
			ss.multipleLineString()
			return
		case '`':
			ss.rawIdentifier()
			return
		case '.':
			ss.dotOperator()
			return
		case '+', '-':
			if ss.offset+1 < len(ss.payload) {
				if next := ss.payload[ss.offset+1]; next >= '0' && next <= '9' {
					ss.number()
					return
				}
			}

			ss.operator()
			return
		default:
			switch {
			case cur >= '0' && cur <= '9':
				ss.number()
				return
			case ss.isOperatorHeadAscii(cur):
				ss.operator()
				return
			case ss.isIdentifierHeadAscii(cur):
				ss.identifier()
				return
			default:
				if cur < 0x80 {
					ss.err = ss.errorInvalidCharacter(ss.peekCharacterString())
					return
				}

				c, n := ss.peekCharacter()
				if n == 0 {
					ss.err = ss.errorFileFormat()
					return
				}

				if ss.isOperatorHead(c) {
					ss.operator()
					return
				} else if ss.isIdentifierChar(c) {
					ss.identifier()
					return
				}

				ss.err = ss.errorInvalidCharacter(ss.peekCharacterString())
				return
			}
		}
	}
}

func (ss *Tokenizer) compileTimeChar() {
	offset, line, column := ss.offset, ss.line, ss.column

	ss.offset++
	ss.column++

	if ss.eof() {
		ss.err = ss.errorUnexpectedEOF("character or escape characters")
		return
	}

	var char rune
	if ss.payload[ss.offset] == '\\' {
		esc, err := ss.escape(1, false)
		if err != nil {
			ss.err = err
			return
		}
		char = esc.Char()
	} else {
		var n int
		char, n = ss.peekCharacter()
		if n == 0 {
			ss.err = ss.errorFileFormat()
			return
		}

		ss.offset += n
		ss.column++
	}

	if ss.eof() {
		ss.err = ss.errorUnexpectedEOF("'")
		return
	}

	if ss.payload[ss.offset] != '\'' {
		ss.err = ss.errorUnexpectedCharacter("'", ss.peekCharacterString())
		return
	}

	ss.offset++
	ss.column++
	pos := &common.Location{
		Offset: offset,
		Length: ss.offset - offset,
		Line:   line,
		Column: column,
	}
	tk := token.NewChar(pos, char)
	ss.tokens = append(ss.tokens, tk)
}

func (ss *Tokenizer) singleLineString() {
	offset, line, column := ss.offset, ss.line, ss.column
	ss.offset++
	ss.column++
	if ss.eof() {
		ss.err = ss.errorUnexpectedEOF("\\")
		return
	}

	cur := ss.payload[ss.offset]
	if cur != '\\' {
		ss.err = ss.errorInvalidCharacter(ss.peekCharacterString())
		return
	}
	ss.offset++
	ss.column++

	if ss.eof() {
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		tk := token.NewString(pos, false, false, nil)
		ss.tokens = append(ss.tokens, tk)
		return
	}

	escapeN := ss.advanceUntilRepeat('#', 0, true, false) + 1

	var escapes []*token.Escape
	for {
		if ss.eof() {
			pos := &common.Location{
				Offset: offset,
				Length: ss.offset - offset,
				Line:   line,
				Column: column,
			}
			tk := token.NewString(pos, false, false, escapes)
			ss.tokens = append(ss.tokens, tk)
			return
		}

		cur = ss.payload[ss.offset]
		switch cur {
		case '\r', '\n':
			pos := &common.Location{
				Offset: offset,
				Length: ss.offset - offset,
				Line:   line,
				Column: column,
			}
			tk := token.NewString(pos, false, false, escapes)
			ss.tokens = append(ss.tokens, tk)
			return
		case '\\':
			esc, err := ss.escape(escapeN, false)
			if err != nil {
				ss.err = err
				return
			}

			if esc != nil {
				escapes = append(escapes, esc)
			}
		default:
			ss.column++
			if cur < 0x80 {
				ss.offset++
			} else {
				_, n := ss.peekCharacter()
				ss.offset += n
			}
		}
	}
}

func (ss *Tokenizer) multipleLineString() {
	offset, line, column := ss.offset, ss.line, ss.column
	ss.offset++
	ss.column++

	if ss.eof() {
		// Already at EOF, error position is correct
		ss.err = ss.errorUnexpectedEOF("\"")
		return
	}

	indent := false
	cur := ss.payload[ss.offset]
	if cur == '!' { // indent
		ss.offset++
		ss.column++
		indent = true
	}

	escapeN := ss.advanceUntilRepeat('#', 0, true, false) + 1
	begN := ss.advanceUntilRepeat('[', 0, true, false)

	var escapes []*token.Escape
	for {
		if ss.eof() {
			// Report error at the start of the string, not at EOF
			ss.line = line
			ss.column = column
			ss.err = ss.errorUnexpectedEOF("\"")
			return
		}

		cur = ss.payload[ss.offset]
		switch cur {
		case '\r', '\n':
			ss.advanceNewLine()
			continue
		case '"':
			ss.offset++
			ss.column++

			if begN == 0 {
				pos := &common.Location{
					Offset: offset,
					Length: ss.offset - offset,
					Line:   line,
					Column: column,
				}
				tk := token.NewString(pos, false, indent, escapes)
				ss.tokens = append(ss.tokens, tk)
				return
			}
		case '\\':
			esc, err := ss.escape(escapeN, true)
			if err != nil {
				ss.err = err
				return
			}

			if esc != nil {
				escapes = append(escapes, esc)
			}
		case ']':
			endN := ss.advanceUntilRepeat(']', 0, true, false)
			if ss.eof() {
				// Report error at the start of the string, not at EOF
				ss.line = line
				ss.column = column
				ss.err = ss.errorUnexpectedEOF("\"")
				return
			}

			if endN >= begN {
				if ss.payload[ss.offset] == '"' {
					ss.offset++
					ss.column++

					pos := &common.Location{
						Offset: offset,
						Length: ss.offset - offset,
						Line:   line,
						Column: column,
					}
					tk := token.NewString(pos, false, indent, escapes)
					ss.tokens = append(ss.tokens, tk)
					return
				}
			}
		default:
			ss.column++
			if cur < 0x80 {
				ss.offset++
			} else {
				_, n := ss.peekCharacter()
				ss.offset += n
			}
		}
	}
}

func (ss *Tokenizer) advanceHex() bool {
	advanced := false
	for {
		if ss.eof() {
			if advanced {
				return true
			}
			ss.err = ss.errorUnexpectedEOF("'0'..'9' | 'a'..'z'")
			return false
		}

		cur := ss.payload[ss.offset]
		switch {
		case cur >= 'A' && cur <= 'F':
			ss.offset++
			ss.column++
		case cur >= 'a' && cur <= 'f':
			ss.offset++
			ss.column++
		case cur >= '0' && cur <= '9':
			ss.offset++
			ss.column++
		default:
			if !advanced {
				ss.err = ss.errorUnexpectedCharacter("'0'..'9' | 'a'..'z'", string(ss.payload[ss.offset]))
				return false
			}
			return true
		}

		advanced = true
		for !ss.eof() && ss.payload[ss.offset] == '_' {
			ss.offset++
			ss.column++
		}
	}
}

func (ss *Tokenizer) advanceDecimalBySeparator(withSeparator bool) bool {
	advanced := false
	for {
		if ss.eof() {
			if advanced {
				return true
			}
			ss.err = ss.errorUnexpectedEOF("'0'..'9'")
			return false
		}

		cur := ss.payload[ss.offset]
		switch {
		case cur >= '0' && cur <= '9':
			ss.offset++
			ss.column++
		default:
			if !advanced {
				ss.err = ss.errorUnexpectedCharacter("'0'..'9'", string(ss.payload[ss.offset]))
				return false
			}
			return true
		}

		advanced = true
		if withSeparator {
			for !ss.eof() && ss.payload[ss.offset] == '_' {
				ss.offset++
				ss.column++
			}
		}
	}
}

func (ss *Tokenizer) advanceDecimal() bool {
	return ss.advanceDecimalBySeparator(true)
}

func (ss *Tokenizer) advanceOctal() bool {
	advanced := false
	for {
		if ss.eof() {
			if advanced {
				return true
			}
			ss.err = ss.errorUnexpectedEOF("'0'..'7'")
			return false
		}

		cur := ss.payload[ss.offset]
		switch {
		case cur >= '0' && cur <= '7':
			ss.offset++
			ss.column++
		default:
			if !advanced {
				ss.err = ss.errorUnexpectedCharacter("'0'..'7'", string(ss.payload[ss.offset]))
				return false
			}
			return true
		}

		advanced = true
		for !ss.eof() && ss.payload[ss.offset] == '_' {
			ss.offset++
			ss.column++
		}
	}
}

func (ss *Tokenizer) advanceBinary() bool {
	advanced := false
	for {
		if ss.eof() {
			if advanced {
				return true
			}
			ss.err = ss.errorUnexpectedEOF("'0'|'1'")
			return false
		}

		cur := ss.payload[ss.offset]
		switch {
		case cur == '0' || cur == '1':
			ss.offset++
			ss.column++
		default:
			if !advanced {
				ss.err = ss.errorUnexpectedCharacter("'0'|'1'", string(ss.payload[ss.offset]))
				return false
			}
			return true
		}

		advanced = true
		for !ss.eof() && ss.payload[ss.offset] == '_' {
			ss.offset++
			ss.column++
		}
	}
}

func (ss *Tokenizer) maybeFloatWithExponent(offset, line, column int) {
	if ss.eof() {
		ss.err = ss.errorUnexpectedEOF("'+'|'-'|number")
		return
	}

	switch ss.payload[ss.offset] {
	case '+', '-':
		ss.offset++
		ss.column++
	}

	if !ss.advanceDecimal() {
		return
	}

	if !ss.eof() && ss.payload[ss.offset] == 'f' {
		ss.offset++
		ss.column++

		if !ss.advanceDecimalBySeparator(false) {
			return
		}
	}

	pos := &common.Location{
		Offset: offset,
		Length: ss.offset - offset,
		Line:   line,
		Column: column,
	}
	tk := token.NewFloat(pos, -1)
	ss.tokens = append(ss.tokens, tk)
}

func (ss *Tokenizer) maybeFloat(advanceFunc func() bool, offset, line, column int) {
	if !advanceFunc() {
		return
	}

	if ss.eof() {
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		tk := token.NewFloat(pos, -1)
		ss.tokens = append(ss.tokens, tk)
		return
	}

	cur := ss.payload[ss.offset]
	switch cur {
	case 'e', 'E':
		ss.offset++
		ss.column++

		ss.maybeFloatWithExponent(offset, line, column)
	case 'p', 'P':
		ss.offset++
		ss.column++

		ss.maybeFloatWithExponent(offset, line, column)
	case 'f': // suffix
		ss.offset++
		ss.column++

		if !ss.advanceDecimalBySeparator(false) {
			return
		}
		fallthrough
	default:
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		tk := token.NewFloat(pos, -1)
		ss.tokens = append(ss.tokens, tk)
		return
	}
}

func (ss *Tokenizer) maybeInteger(advanceFunc func() bool, offset, line, column int) {
	if !advanceFunc() {
		return
	}

	if ss.eof() {
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		tk := token.NewInteger(pos, -1)
		ss.tokens = append(ss.tokens, tk)
		return
	}

	cur := ss.payload[ss.offset]
	switch cur {
	case '.':
		ss.offset++
		ss.column++

		ss.maybeFloat(advanceFunc, offset, line, column)
	case 'e', 'E':
		ss.offset++
		ss.column++

		ss.maybeFloatWithExponent(offset, line, column)
	case 'p', 'P':
		ss.offset++
		ss.column++

		ss.maybeFloatWithExponent(offset, line, column)
	case 'i', 'u': // suffix
		isSigned := cur == 'i'
		ss.offset++
		ss.column++

		if ss.eof() {
			ss.err = ss.errorUnexpectedEOF("integer suffix")
			return
		}

		// Parse suffix: in, un, i8, i16, i32, i64, i128, u8, u16, u32, u64, u128
		bits := -1
		if ss.payload[ss.offset] == 'n' {
			// 'in' or 'un' - platform-dependent integer type
			ss.offset++
			ss.column++
			bits = 0 // 0 means platform-dependent (Int/UInt)
		} else {
			// Parse bit size: 8, 16, 32, 64, 128
			suffixOffset := ss.offset
			if !ss.advanceDecimalBySeparator(false) {
				ss.err = ss.errorUnexpectedCharacter("'0'..'9'", string(ss.payload[ss.offset]))
				return
			}

			// Parse the bit size from the suffix
			suffixStr := string(ss.payload[suffixOffset:ss.offset])
			switch suffixStr {
			case "8":
				bits = 8
			case "16":
				bits = 16
			case "32":
				bits = 32
			case "64":
				bits = 64
			case "128":
				bits = 128
			default:
				// Invalid bit size - allow it for backward compatibility
				// Parser will handle validation and error reporting
				// Use a special value to indicate invalid suffix
				bits = -999 // Special value for invalid suffix
			}
		}

		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}

		// Store signed flag in bits: positive for signed, negative for unsigned
		// bits = 0 means platform-dependent
		if bits == 0 {
			// Platform-dependent: use -1 for signed, -2 for unsigned
			if isSigned {
				bits = -1 // Int
			} else {
				bits = -2 // UInt
			}
		} else if !isSigned {
			// Unsigned: make bits negative
			bits = -bits
		}

		tk := token.NewInteger(pos, bits)
		ss.tokens = append(ss.tokens, tk)
		return
	default:
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		tk := token.NewInteger(pos, -1)
		ss.tokens = append(ss.tokens, tk)
		return
	}
}

func (ss *Tokenizer) numberWithoutSign(hasSign bool, offset, line, column int) {
	cur := ss.payload[ss.offset]
	if cur == '0' {
		ss.offset++
		ss.column++
		if ss.eof() {
			pos := &common.Location{
				Offset: offset,
				Length: 1,
				Line:   line,
				Column: column,
			}
			tk := token.NewInteger(pos, -1)
			ss.tokens = append(ss.tokens, tk)
			return
		}

		cur = ss.payload[ss.offset]
		switch cur {
		case 'x':
			ss.offset++
			ss.column++

			ss.maybeInteger(ss.advanceHex, offset, line, column)
		case 'o':
			ss.offset++
			ss.column++

			ss.maybeInteger(ss.advanceOctal, offset, line, column)
		case 'b':
			ss.offset++
			ss.column++

			ss.maybeInteger(ss.advanceBinary, offset, line, column)
		default:
			ss.offset = offset
			ss.column = column
			if hasSign {
				ss.offset++
				ss.column++
			}

			ss.maybeInteger(ss.advanceDecimal, offset, line, column)
		}
	} else { //  cur >= '1' && cur <= '9'
		ss.maybeInteger(ss.advanceDecimal, offset, line, column)
	}
}

func (ss *Tokenizer) number() {
	offset, line, column := ss.offset, ss.line, ss.column
	cur := ss.payload[ss.offset]
	switch cur {
	case '+', '-':
		ss.offset++
		ss.column++
		ss.numberWithoutSign(true, offset, line, column)
		return
	}

	ss.numberWithoutSign(false, offset, line, column)
}

func (ss *Tokenizer) maybeComment() {
	if ss.offset+1 >= len(ss.payload) {
		ss.operator()
		return
	}

	ss.offset++
	ss.column++
	cur := ss.payload[ss.offset]
	switch cur {
	case '/':
		ss.offset++
		ss.column++
		ss.singleLineComment()
	case '*':
		ss.offset++
		ss.column++
		ss.multipleLineComment()
	default:
		ss.offset--
		ss.column--
		ss.operator()
		return
	}
}

func (ss *Tokenizer) singleLineComment() {
	pos := &common.Location{
		Offset: ss.offset - 2,
		Length: 2,
		Line:   ss.line,
		Column: ss.column - 2,
	}
	start := 2

	if ss.eof() {
		tk := token.NewComment(pos, false, false, start)
		ss.tokens = append(ss.tokens, tk)
		return
	}

	document := false
	if ss.payload[ss.offset] == '!' {
		// document comments
		document = true
		start++
		ss.offset++
		ss.column++
	}

	ss.advanceUntilNewLine()

	pos.Length = ss.offset - pos.Offset

	ss.advanceNewLine()

	tk := token.NewComment(pos, false, document, start)
	ss.tokens = append(ss.tokens, tk)
}

func (ss *Tokenizer) multipleLineComment() {
	offset := ss.offset - 2
	line, column := ss.line, ss.column-2

	starBeg := ss.advanceUntilRepeat('*', 0, true, false) + 1
	start := starBeg + 1

	if ss.eof() {
		ss.err = ss.errorUnexpectedEOF(strings.Repeat("*", starBeg) + "/")
		return
	}

	document := false
	if cur := ss.payload[ss.offset]; cur == '!' {
		document = true
		start++
	}

	var starEnd int
	for {
		starEnd = ss.advanceUntilRepeat('*', starBeg, true, true)
		if starEnd < starBeg || ss.eof() {
			ss.err = ss.errorUnexpectedEOF(strings.Repeat("*", starBeg-starEnd) + "/")
			return
		}

		if cur := ss.payload[ss.offset]; cur == '/' {
			ss.offset++
			ss.column++
			break
		}
	}

	pos := &common.Location{
		Offset: offset,
		Length: ss.offset - offset,
		Line:   line,
		Column: column,
	}
	tk := token.NewComment(pos, true, document, start)
	ss.tokens = append(ss.tokens, tk)
}

func (ss *Tokenizer) sign(ty token.SignType) {
	if ty == token.SignTypePragma {
		ss.parsePragma()
		return
	}

	pos := &common.Location{
		Offset: ss.offset,
		Length: 1,
		Line:   ss.line,
		Column: ss.column,
	}
	tk := token.NewSign(pos, ty)
	ss.tokens = append(ss.tokens, tk)
	ss.offset++
	ss.column++
}

// parsePragma parses a pragma token (just the '#' symbol)
// Operator precedence directives are handled separately by maybeParseOperatorPrecedenceDirective()
func (ss *Tokenizer) parsePragma() {
	pos := &common.Location{
		Offset: ss.offset,
		Length: 1,
		Line:   ss.line,
		Column: ss.column,
	}
	tk := token.NewSign(pos, token.SignTypePragma)
	ss.tokens = append(ss.tokens, tk)
	ss.offset++
	ss.column++
}

// GetOperatorRegistry returns the operator registry
func (ss *Tokenizer) GetOperatorRegistry() *operator.Registry {
	return ss.operatorReg
}

// isAtLineStart checks if the current position is at the start of a line
// (only whitespace characters before it on the current line)
func (ss *Tokenizer) isAtLineStart() bool {
	// Check if we're at the beginning of the file
	if ss.offset == 0 {
		return true
	}

	// Check backwards to see if we're at the start of a line
	// Look for newline or start of file
	for i := ss.offset - 1; i >= 0; i-- {
		cur := ss.payload[i]
		if cur == '\n' || cur == '\r' {
			// Found a newline, check if there's only whitespace between it and current position
			for j := i + 1; j < ss.offset; j++ {
				c := ss.payload[j]
				if c != ' ' && c != '\t' && c != '\v' && c != '\f' {
					return false
				}
			}
			return true
		}
		if cur != ' ' && cur != '\t' && cur != '\v' && cur != '\f' {
			return false
		}
	}

	// Reached start of file, so we're at line start
	return true
}

// maybeParseOperatorPrecedenceDirective tries to parse an operator precedence directive
// Syntax: (infix | prefix | postfix)\s+\{operator}\s*:\s*\{precedence_level}\s*(\n|\r\n|EOF)
// Returns true if a directive was parsed, false otherwise
func (ss *Tokenizer) maybeParseOperatorPrecedenceDirective() bool {
	offset := ss.offset
	column := ss.column

	// Peek ahead to see if this is "infix", "prefix", or "postfix"
	// We need to read the identifier first
	identStart := ss.offset
	for !ss.eof() {
		cur := ss.payload[ss.offset]
		if !ss.isIdentifierChar(rune(cur)) {
			break
		}
		ss.offset++
		ss.column++
	}

	if ss.offset == identStart {
		return false
	}

	identStr := string(ss.payload[identStart:ss.offset])
	var fixity operator.Fixity
	switch identStr {
	case "infix":
		fixity = operator.FixityInfix
	case "prefix":
		fixity = operator.FixityPrefix
	case "postfix":
		fixity = operator.FixityPostfix
	default:
		// Not a directive, restore offset
		ss.offset = offset
		ss.column = column
		return false
	}

	// Skip whitespace
	ss.advanceWhitespaces()

	// Parse operator (until colon or newline)
	opStart := ss.offset
	for !ss.eof() {
		cur := ss.payload[ss.offset]
		if cur == ':' || cur == '\r' || cur == '\n' {
			break
		}
		if cur < 0x80 {
			ss.offset++
			ss.column++
		} else {
			_, n := ss.peekCharacter()
			if n == 0 {
				break
			}
			ss.offset += n
			ss.column++
		}
	}

	opStr := strings.TrimSpace(string(ss.payload[opStart:ss.offset]))
	if opStr == "" {
		// Operator is required after infix/prefix/postfix
		ss.err = ss.errorUnexpectedCharacter("operator", ss.peekCharacterString())
		return true
	}

	// Skip whitespace
	ss.advanceWhitespaces()

	// Expect colon (required)
	if ss.eof() || ss.payload[ss.offset] != ':' {
		ss.err = ss.errorUnexpectedCharacter(":", ss.peekCharacterString())
		return true
	}

	ss.offset++
	ss.column++

	// Skip whitespace
	ss.advanceWhitespaces()

	// Parse precedence level (until newline or EOF)
	precStart := ss.offset
	for !ss.eof() {
		cur := ss.payload[ss.offset]
		if cur == '\r' || cur == '\n' {
			break
		}
		if cur < 0x80 {
			ss.offset++
			ss.column++
		} else {
			_, n := ss.peekCharacter()
			if n == 0 {
				break
			}
			ss.offset += n
			ss.column++
		}
	}

	precStr := strings.TrimSpace(string(ss.payload[precStart:ss.offset]))
	if precStr == "" {
		// PrecedenceLevel is required after colon
		ss.err = ss.errorUnexpectedEOF("PrecedenceLevel")
		return true
	}

	// Map precedence string to PrecedenceLevel (only full enum names are supported)
	var precedence operator.PrecedenceLevel
	switch precStr {
	case "PrecedenceAssignment":
		precedence = operator.PrecedenceAssignment
	case "PrecedenceConditional":
		precedence = operator.PrecedenceConditional
	case "PrecedenceLogicalOr":
		precedence = operator.PrecedenceLogicalOr
	case "PrecedenceLogicalAnd":
		precedence = operator.PrecedenceLogicalAnd
	case "PrecedenceBitwiseOr":
		precedence = operator.PrecedenceBitwiseOr
	case "PrecedenceBitwiseXor":
		precedence = operator.PrecedenceBitwiseXor
	case "PrecedenceBitwiseAnd":
		precedence = operator.PrecedenceBitwiseAnd
	case "PrecedenceEquality":
		precedence = operator.PrecedenceEquality
	case "PrecedenceComparison":
		precedence = operator.PrecedenceComparison
	case "PrecedenceShift":
		precedence = operator.PrecedenceShift
	case "PrecedenceAdditive":
		precedence = operator.PrecedenceAdditive
	case "PrecedenceMultiplicative":
		precedence = operator.PrecedenceMultiplicative
	case "PrecedenceExponentiation":
		precedence = operator.PrecedenceExponentiation
	case "PrecedenceUnary":
		precedence = operator.PrecedenceUnary
	case "PrecedencePostfix":
		precedence = operator.PrecedencePostfix
	case "PrecedencePrimary":
		precedence = operator.PrecedencePrimary
	default:
		// Invalid precedence level name
		ss.err = ss.errorInvalidCharacter("PrecedenceLevel enum name")
		return true
	}

	// Determine associativity based on precedence
	var associativity operator.Associativity
	switch precedence {
	case operator.PrecedenceAssignment, operator.PrecedenceExponentiation:
		associativity = operator.AssocRight
	case operator.PrecedenceEquality, operator.PrecedenceComparison:
		associativity = operator.AssocNone
	default:
		associativity = operator.AssocLeft
	}

	// Register the operator
	err := ss.operatorReg.Register(opStr, fixity, precedence, associativity)
	if err != nil {
		// Error registering operator
		ss.err = ss.errorInvalidCharacter(err.Error())
		return true
	}

	// Skip optional whitespace before line end
	ss.advanceWhitespaces()

	// Must be at line end (newline or EOF)
	if !ss.eof() {
		cur := ss.payload[ss.offset]
		if cur != '\r' && cur != '\n' {
			// Not at line end, this is an error
			ss.err = ss.errorUnexpectedCharacter("newline", ss.peekCharacterString())
			return true
		}
		// Consume newline
		ss.advanceNewLine()
	}

	// Directive parsed successfully, don't create a token (it's a directive, not a token)
	return true
}

func (ss *Tokenizer) rawIdentifier() {
	offset, line, column := ss.offset, ss.line, ss.column
	if !ss.advanceUntil('`', false) {
		if ss.eof() {
			ss.err = ss.errorUnexpectedEOF("`")
			return
		}

		ss.err = ss.errorUnexpectedNewLine("`")
		return
	}

	pos := &common.Location{
		Offset: offset,
		Length: ss.offset - offset,
		Line:   line,
		Column: column,
	}
	tk := token.NewIdentifier(pos, true, false)
	ss.tokens = append(ss.tokens, tk)
}

func (ss *Tokenizer) identifier() {
	pos := ss.getPosByPred(ss.isIdentifierChar)
	if pos == nil {
		ss.err = ss.errorFileFormat()
		return
	}

	for {
		// allow a, a'
		if ss.eof() || ss.payload[ss.offset] != '\'' {
			break
		}

		ss.offset++
		ss.column++
		pos.Length++
	}

	tk := token.NewIdentifier(pos, false, false)
	ss.tokens = append(ss.tokens, tk)
}

func (ss *Tokenizer) operator() {
	pos := ss.getPosByPred(ss.isOperatorChar)
	if pos == nil {
		ss.err = ss.errorFileFormat()
		return
	}

	tk := token.NewOperator(pos)
	ss.tokens = append(ss.tokens, tk)
}

func (ss *Tokenizer) dotOperator() {
	pos := ss.getPosByPred(ss.isDotOperatorChar)
	if pos == nil {
		ss.err = ss.errorFileFormat()
		return
	}

	tk := token.NewOperator(pos)
	ss.tokens = append(ss.tokens, tk)
}

// escape returns false if escape syntax error
func (ss *Tokenizer) escape(n int, inDoubleQuote bool) (*token.Escape, IError) {
	offset, line, column := ss.offset, ss.line, ss.column
	for i := 0; i < n; i++ {
		if ss.eof() {
			return nil, nil
		}

		if ss.payload[ss.offset] != '\\' {
			return nil, nil
		}

		ss.offset++
		ss.column++
	}

	if ss.eof() {
		return nil, ss.errorUnexpectedEOF("escape character")
	}

	cur := ss.payload[ss.offset]
	switch cur {
	case '\'':
		ss.offset++
		ss.column++
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		return token.NewEscape(pos, '\''), nil
	case '"':
		if !inDoubleQuote {
			return nil, ss.errorInvalidEscapeCharacter(ss.peekCharacterString())
		}

		ss.offset++
		ss.column++
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		return token.NewEscape(pos, '"'), nil
	case '[':
		if !inDoubleQuote {
			return nil, ss.errorInvalidEscapeCharacter(ss.peekCharacterString())
		}

		ss.offset++
		ss.column++
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		return token.NewEscape(pos, '['), nil
	case ']':
		if !inDoubleQuote {
			return nil, ss.errorInvalidEscapeCharacter(ss.peekCharacterString())
		}

		ss.offset++
		ss.column++
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		return token.NewEscape(pos, ']'), nil
	case '!':
		if !inDoubleQuote {
			return nil, ss.errorInvalidEscapeCharacter(ss.peekCharacterString())
		}

		ss.offset++
		ss.column++
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		return token.NewEscape(pos, '!'), nil
	case '\\':
		ss.offset++
		ss.column++
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		return token.NewEscape(pos, '\\'), nil
	case '0':
		ss.offset++
		ss.column++
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		return token.NewEscape(pos, 0), nil
	case 'r':
		ss.offset++
		ss.column++
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		return token.NewEscape(pos, '\r'), nil
	case 'n':
		ss.offset++
		ss.column++
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		return token.NewEscape(pos, '\n'), nil
	case 't':
		ss.offset++
		ss.column++
		pos := &common.Location{
			Offset: offset,
			Length: ss.offset - offset,
			Line:   line,
			Column: column,
		}
		return token.NewEscape(pos, '\t'), nil
	case 'u':
		ss.offset++
		ss.column++

		if ss.eof() {
			return nil, ss.errorUnexpectedEOF("{")
		}

		cur = ss.payload[ss.offset]
		if cur != '{' {
			return nil, ss.errorInvalidUnicodeEscapeFormat(ss.peekCharacterString())
		}

		ss.offset++
		ss.column++

		unicodeStart := ss.offset
		v := rune(0)
		n := 0
		for {
			if ss.eof() {
				if n == 0 {
					return nil, ss.errorUnexpectedEOF("hex character")
				}
				return nil, ss.errorUnexpectedEOF("}")
			}

			ok, value := ss.advanceUnicodePointSingleHex()
			if !ok {
				if n == 0 || ss.payload[ss.offset] != '}' {
					return nil, ss.errorInvalidUnicodeEscapeFormat(ss.peekCharacterString())
				}

				if v >= 0xD800 && v <= 0xDFFF || v > 0x10FFFF {
					return nil, ss.errorInvalidUnicodePoint(string(ss.payload[unicodeStart:ss.offset]))
				}

				ss.offset++
				ss.column++
				pos := &common.Location{
					Offset: offset,
					Length: ss.offset - offset,
					Line:   line,
					Column: column,
				}
				return token.NewEscape(pos, v), nil
			}

			v = v<<4 + rune(value)
			n++

			if v > 0x10FFFF {
				return nil, ss.errorInvalidUnicodePoint(string(ss.payload[unicodeStart:ss.offset]))
			}
		}
	default:
		return nil, ss.errorInvalidEscapeCharacter(ss.peekCharacterString())
	}
}
