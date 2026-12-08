package lexer

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"lin/internal/diag"
	"lin/internal/source"
	"lin/internal/token"
)

// Lex tokenizes a Lin source file into a slice of tokens ending with EOF.
func Lex(file *source.File) ([]token.Token, diag.List) {
	l := &lexer{
		file: file,
		src:  file.Text,
		line: 1,
		col:  1,
	}
	l.run()
	return l.tokens, l.diags
}

type lexer struct {
	file   *source.File
	src    string
	off    int
	line   int
	col    int
	tokens []token.Token
	diags  diag.List
}

func (l *lexer) run() {
	for l.off < len(l.src) {
		if l.skipWhitespaceAndComments() {
			continue
		}
		if l.off >= len(l.src) {
			break
		}

		ch := l.src[l.off]
		if ch == '\n' {
			l.consumeNewline()
			continue
		}
		if ch == ';' {
			startOff, startLine, startCol := l.off, l.line, l.col
			l.advanceByte()
			l.emitStmtSep(";", l.makeSpan(startOff, startLine, startCol))
			continue
		}
		if ch == '#' && l.hasRawStringStart() {
			l.lexRawString()
			continue
		}
		if ch == '"' {
			l.lexString()
			continue
		}
		if ch == '\'' {
			l.lexChar()
			continue
		}
		if ch >= '0' && ch <= '9' {
			l.lexNumber()
			continue
		}

		r, _ := utf8.DecodeRuneInString(l.src[l.off:])
		if isIdentStart(r) {
			l.lexIdentOrKeyword()
			continue
		}
		if isPunct(ch) {
			startOff, startLine, startCol := l.off, l.line, l.col
			l.advanceByte()
			l.emit(token.Token{
				Kind: token.Punct,
				Text: string(ch),
				Span: l.makeSpan(startOff, startLine, startCol),
			})
			continue
		}
		if l.tryLexOperator() {
			continue
		}

		startOff, startLine, startCol := l.off, l.line, l.col
		l.advanceRune()
		l.diags.Errorf(l.makeSpan(startOff, startLine, startCol), "LEX001", "无法识别的字符 %q", r)
	}

	eofSpan := diag.Span{
		File:        l.file.Path,
		StartOffset: l.off,
		EndOffset:   l.off,
		StartLine:   l.line,
		StartCol:    l.col,
		EndLine:     l.line,
		EndCol:      l.col,
	}
	l.emit(token.Token{Kind: token.EOF, Span: eofSpan})
}

func (l *lexer) skipWhitespaceAndComments() bool {
	skipped := false
	for l.off < len(l.src) {
		ch := l.src[l.off]
		if ch == ' ' || ch == '\t' || ch == '\r' {
			l.advanceByte()
			skipped = true
			continue
		}
		if ch == '/' && l.off+1 < len(l.src) {
			next := l.src[l.off+1]
			if next == '/' {
				l.advanceByte()
				l.advanceByte()
				for l.off < len(l.src) && l.src[l.off] != '\n' {
					l.advanceRune()
				}
				skipped = true
				continue
			}
			if next == '*' {
				l.skipBlockComment()
				skipped = true
				continue
			}
		}
		break
	}
	return skipped
}

func (l *lexer) skipBlockComment() {
	startOff, startLine, startCol := l.off, l.line, l.col
	l.advanceByte() // '/'
	l.advanceByte() // '*'
	depth := 1
	for l.off < len(l.src) && depth > 0 {
		if l.src[l.off] == '/' && l.off+1 < len(l.src) && l.src[l.off+1] == '*' {
			l.advanceByte()
			l.advanceByte()
			depth++
			continue
		}
		if l.src[l.off] == '*' && l.off+1 < len(l.src) && l.src[l.off+1] == '/' {
			l.advanceByte()
			l.advanceByte()
			depth--
			continue
		}
		l.advanceRune()
	}
	if depth > 0 {
		l.diags.Errorf(l.makeSpan(startOff, startLine, startCol), "LEX002", "未闭合的块注释")
	}
}

func (l *lexer) consumeNewline() {
	startOff, startLine, startCol := l.off, l.line, l.col
	l.advanceByte()
	if l.canTerminateStatement() {
		l.emitStmtSep("\n", l.makeSpan(startOff, startLine, startCol))
	}
}

func (l *lexer) canTerminateStatement() bool {
	if len(l.tokens) == 0 {
		return false
	}
	last := l.tokens[len(l.tokens)-1]
	switch last.Kind {
	case token.Ident, token.IntLit, token.FloatLit, token.StringLit, token.CharLit, token.BoolLit:
		return true
	case token.Punct:
		return last.Text == ")" || last.Text == "]" || last.Text == "}"
	case token.Keyword:
		return last.Text == "return" || last.Text == "break" || last.Text == "continue" || last.Text == "self"
	default:
		return false
	}
}

func (l *lexer) emitStmtSep(text string, span diag.Span) {
	if len(l.tokens) > 0 && l.tokens[len(l.tokens)-1].Kind == token.StmtSep {
		return
	}
	l.emit(token.Token{Kind: token.StmtSep, Text: text, Span: span})
}

func (l *lexer) lexIdentOrKeyword() {
	startOff, startLine, startCol := l.off, l.line, l.col
	for l.off < len(l.src) {
		r, _ := utf8.DecodeRuneInString(l.src[l.off:])
		if !isIdentContinue(r) {
			break
		}
		l.advanceRune()
	}
	text := l.src[startOff:l.off]
	span := l.makeSpan(startOff, startLine, startCol)
	switch {
	case text == "true" || text == "false":
		l.emit(token.Token{Kind: token.BoolLit, Text: text, Value: text, Span: span})
	case token.IsKeyword(text):
		l.emit(token.Token{Kind: token.Keyword, Text: text, Span: span})
	default:
		l.emit(token.Token{Kind: token.Ident, Text: text, Span: span})
	}
}

func (l *lexer) lexNumber() {
	startOff, startLine, startCol := l.off, l.line, l.col
	isFloat := false

	if l.src[l.off] == '0' && l.off+1 < len(l.src) {
		switch l.src[l.off+1] {
		case 'x', 'X':
			l.advanceByte()
			l.advanceByte()
			l.consumeDigits(isHexDigit)
			l.finishNumber(startOff, startLine, startCol, false)
			return
		case 'b', 'B':
			l.advanceByte()
			l.advanceByte()
			l.consumeDigits(isBinDigit)
			l.finishNumber(startOff, startLine, startCol, false)
			return
		case 'o', 'O':
			l.advanceByte()
			l.advanceByte()
			l.consumeDigits(isOctDigit)
			l.finishNumber(startOff, startLine, startCol, false)
			return
		}
	}

	l.consumeDigits(isDecDigit)

	// Fractional part: only when '.' is followed by a digit (not '..' or method call).
	if l.off+1 < len(l.src) && l.src[l.off] == '.' && isDecDigit(l.src[l.off+1]) {
		isFloat = true
		l.advanceByte()
		l.consumeDigits(isDecDigit)
	}

	// Exponent part: e/E[+-]digits
	if l.off < len(l.src) && (l.src[l.off] == 'e' || l.src[l.off] == 'E') {
		isFloat = true
		l.advanceByte()
		if l.off < len(l.src) && (l.src[l.off] == '+' || l.src[l.off] == '-') {
			l.advanceByte()
		}
		l.consumeDigits(isDecDigit)
	}

	l.finishNumber(startOff, startLine, startCol, isFloat)
}

func (l *lexer) finishNumber(startOff, startLine, startCol int, isFloat bool) {
	valueEnd := l.off
	suffixStart := l.off
	if l.off < len(l.src) {
		r, _ := utf8.DecodeRuneInString(l.src[l.off:])
		if isIdentStart(r) {
			for l.off < len(l.src) {
				r2, _ := utf8.DecodeRuneInString(l.src[l.off:])
				if !isIdentContinue(r2) {
					break
				}
				l.advanceRune()
			}
		}
	}

	text := l.src[startOff:l.off]
	rawVal := strings.ReplaceAll(l.src[startOff:valueEnd], "_", "")
	suffix := l.src[suffixStart:l.off]
	span := l.makeSpan(startOff, startLine, startCol)

	if suffix != "" && !isValidNumericSuffix(suffix, isFloat) {
		l.diags.Errorf(span, "LEX003", "无效的数字后缀 %q", suffix)
	}

	kind := token.IntLit
	if isFloat || suffix == "f32" || suffix == "f64" {
		kind = token.FloatLit
	}
	l.emit(token.Token{
		Kind:   kind,
		Text:   text,
		Value:  rawVal,
		Suffix: suffix,
		Span:   span,
	})
}

func (l *lexer) consumeDigits(pred func(byte) bool) {
	for l.off < len(l.src) && (pred(l.src[l.off]) || l.src[l.off] == '_') {
		l.advanceByte()
	}
}

func (l *lexer) lexString() {
	startOff, startLine, startCol := l.off, l.line, l.col
	l.advanceByte() // opening '"'
	var b strings.Builder
	for l.off < len(l.src) {
		ch := l.src[l.off]
		if ch == '"' {
			l.advanceByte()
			l.emit(token.Token{
				Kind:  token.StringLit,
				Text:  l.src[startOff:l.off],
				Value: b.String(),
				Span:  l.makeSpan(startOff, startLine, startCol),
			})
			return
		}
		if ch == '\n' {
			l.diags.Errorf(l.makeSpan(startOff, startLine, startCol), "LEX004", "未闭合的字符串字面量")
			return
		}
		if ch == '\\' {
			r, ok := l.lexEscape()
			if ok {
				b.WriteRune(r)
			}
			continue
		}
		r := l.advanceRune()
		b.WriteRune(r)
	}
	l.diags.Errorf(l.makeSpan(startOff, startLine, startCol), "LEX004", "未闭合的字符串字面量")
}

func (l *lexer) hasRawStringStart() bool {
	i := l.off
	for i < len(l.src) && l.src[i] == '#' {
		i++
	}
	return i > l.off && i < len(l.src) && l.src[i] == '"'
}

func (l *lexer) lexRawString() {
	startOff, startLine, startCol := l.off, l.line, l.col
	hashes := 0
	for l.off < len(l.src) && l.src[l.off] == '#' {
		l.advanceByte()
		hashes++
	}
	l.advanceByte() // opening '"'
	contentStart := l.off
	for l.off < len(l.src) {
		if l.src[l.off] == '"' && l.hasClosingHashes(l.off+1, hashes) {
			content := l.src[contentStart:l.off]
			l.advanceByte() // closing '"'
			for range hashes {
				l.advanceByte()
			}
			l.emit(token.Token{
				Kind:  token.StringLit,
				Text:  l.src[startOff:l.off],
				Value: content,
				Span:  l.makeSpan(startOff, startLine, startCol),
			})
			return
		}
		l.advanceRune()
	}
	l.diags.Errorf(l.makeSpan(startOff, startLine, startCol), "LEX004", "未闭合的原始字符串字面量")
}

func (l *lexer) hasClosingHashes(offset, count int) bool {
	if offset+count > len(l.src) {
		return false
	}
	for i := 0; i < count; i++ {
		if l.src[offset+i] != '#' {
			return false
		}
	}
	return true
}

func (l *lexer) lexChar() {
	startOff, startLine, startCol := l.off, l.line, l.col
	l.advanceByte() // opening '\''
	if l.off >= len(l.src) || l.src[l.off] == '\n' {
		l.diags.Errorf(l.makeSpan(startOff, startLine, startCol), "LEX005", "未闭合的字符字面量")
		return
	}
	var val rune
	if l.src[l.off] == '\\' {
		r, ok := l.lexEscape()
		if ok {
			val = r
		}
	} else {
		val = l.advanceRune()
	}
	if l.off >= len(l.src) || l.src[l.off] != '\'' {
		l.diags.Errorf(l.makeSpan(startOff, startLine, startCol), "LEX005", "字符字面量必须以单引号结束")
		return
	}
	l.advanceByte() // closing '\''
	l.emit(token.Token{
		Kind:  token.CharLit,
		Text:  l.src[startOff:l.off],
		Value: string(val),
		Span:  l.makeSpan(startOff, startLine, startCol),
	})
}

func (l *lexer) lexEscape() (rune, bool) {
	escOff, escLine, escCol := l.off, l.line, l.col
	l.advanceByte() // '\'
	if l.off >= len(l.src) {
		l.diags.Errorf(l.makeSpan(escOff, escLine, escCol), "LEX006", "不完整的转义序列")
		return 0, false
	}
	ch := l.advanceRune()
	switch ch {
	case 'n':
		return '\n', true
	case 'r':
		return '\r', true
	case 't':
		return '\t', true
	case '0':
		return 0, true
	case '\\':
		return '\\', true
	case '"':
		return '"', true
	case '\'':
		return '\'', true
	case 'u':
		if l.off >= len(l.src) || l.src[l.off] != '{' {
			l.diags.Errorf(l.makeSpan(escOff, escLine, escCol), "LEX006", "Unicode 转义必须使用 \\u{...} 格式")
			return 0, false
		}
		l.advanceByte() // '{'
		hexStart := l.off
		for l.off < len(l.src) && l.src[l.off] != '}' && l.src[l.off] != '\n' {
			l.advanceByte()
		}
		hexText := l.src[hexStart:l.off]
		if l.off >= len(l.src) || l.src[l.off] != '}' {
			l.diags.Errorf(l.makeSpan(escOff, escLine, escCol), "LEX006", "未闭合的 Unicode 转义序列")
			return 0, false
		}
		l.advanceByte() // '}'
		v, err := strconv.ParseUint(hexText, 16, 32)
		if err != nil || !utf8.ValidRune(rune(v)) {
			l.diags.Errorf(l.makeSpan(escOff, escLine, escCol), "LEX006", "无效的 Unicode 码点 %q", hexText)
			return 0, false
		}
		return rune(v), true
	default:
		l.diags.Errorf(l.makeSpan(escOff, escLine, escCol), "LEX006", "未知的转义字符 \\%c", ch)
		return 0, false
	}
}

var multiCharOps = []string{
	"..=",
	"=>", "->", "..", "==", "!=", "<=", ">=", "&&", "||",
	"+=", "-=", "*=", "/=", "%=", "<<", ">>",
}

func (l *lexer) tryLexOperator() bool {
	startOff, startLine, startCol := l.off, l.line, l.col
	rem := l.src[l.off:]
	for _, op := range multiCharOps {
		if strings.HasPrefix(rem, op) {
			for range len(op) {
				l.advanceByte()
			}
			l.emit(token.Token{
				Kind: token.Operator,
				Text: op,
				Span: l.makeSpan(startOff, startLine, startCol),
			})
			return true
		}
	}
	ch := l.src[l.off]
	if isSingleCharOp(ch) {
		l.advanceByte()
		l.emit(token.Token{
			Kind: token.Operator,
			Text: string(ch),
			Span: l.makeSpan(startOff, startLine, startCol),
		})
		return true
	}
	return false
}

func (l *lexer) emit(tok token.Token) {
	l.tokens = append(l.tokens, tok)
}

func (l *lexer) advanceByte() byte {
	ch := l.src[l.off]
	l.off++
	if ch == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return ch
}

func (l *lexer) advanceRune() rune {
	r, size := utf8.DecodeRuneInString(l.src[l.off:])
	l.off += size
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}

func (l *lexer) makeSpan(startOff, startLine, startCol int) diag.Span {
	return diag.Span{
		File:        l.file.Path,
		StartOffset: startOff,
		EndOffset:   l.off,
		StartLine:   startLine,
		StartCol:    startCol,
		EndLine:     l.line,
		EndCol:      l.col,
	}
}

func isIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentContinue(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func isDecDigit(b byte) bool { return b >= '0' && b <= '9' }
func isHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}
func isOctDigit(b byte) bool { return b >= '0' && b <= '7' }
func isBinDigit(b byte) bool { return b == '0' || b == '1' }

func isPunct(b byte) bool {
	switch b {
	case '(', ')', '{', '}', '[', ']', ',', ':', '@':
		return true
	default:
		return false
	}
}

func isSingleCharOp(b byte) bool {
	switch b {
	case '+', '-', '*', '/', '%', '=', '<', '>', '!', '&', '|', '^', '~', '.', '?':
		return true
	default:
		return false
	}
}

func isValidNumericSuffix(suffix string, isFloat bool) bool {
	if isFloat {
		return suffix == "f32" || suffix == "f64"
	}
	switch suffix {
	case "i8", "i16", "i32", "i64", "u8", "u16", "u32", "u64", "f32", "f64":
		return true
	default:
		return false
	}
}
