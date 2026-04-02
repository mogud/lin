package lexer

import (
	"fmt"
	"unicode"
	"unicode/utf8"

	"lin/internal/diag"
	"lin/internal/token"
)

type Lexer struct {
	file string
	src  string

	off  int // byte offset into src
	line int // 1-based
	col  int // 1-based (rune columns)
}

func Lex(file, src string) ([]token.Token, error) {
	l := &Lexer{
		file: file,
		src:  src,
		off:  0,
		line: 1,
		col:  1,
	}

	var out []token.Token
	for {
		tok, err := l.next()
		if err != nil {
			return nil, err
		}
		out = append(out, tok)
		if tok.Kind == token.EOF {
			return out, nil
		}
	}
}

func (l *Lexer) next() (token.Token, error) {
	if err := l.skipIgnored(); err != nil {
		return token.Token{}, err
	}

	start := l.pos()
	r, size := l.peekRune()
	if r == 0 {
		return token.Token{Kind: token.EOF, Span: l.span(start, l.pos())}, nil
	}

	// String literal.
	if r == '"' {
		l.advance(size) // consume opening quote
		var b []rune
		for {
			r2, s2 := l.peekRune()
			if r2 == 0 {
				return token.Token{}, l.errAt(start, "unterminated string literal")
			}
			if r2 == '\n' || r2 == '\r' {
				return token.Token{}, l.errAt(start, "unterminated string literal")
			}
			if r2 == '"' {
				l.advance(s2) // closing quote
				return token.Token{Kind: token.StringLit, Text: string(b), Span: l.span(start, l.pos())}, nil
			}
			if r2 == '\\' {
				l.advance(s2)
				esc, es := l.peekRune()
				if esc == 0 {
					return token.Token{}, l.errAt(start, "unterminated escape sequence")
				}
				l.advance(es)
				switch esc {
				case 'n':
					b = append(b, '\n')
				case 't':
					b = append(b, '\t')
				case 'r':
					b = append(b, '\r')
				case '"':
					b = append(b, '"')
				case '\\':
					b = append(b, '\\')
				default:
					return token.Token{}, l.errAt(start, fmt.Sprintf("unknown escape sequence: \\%c", esc))
				}
				continue
			}
			l.advance(s2)
			b = append(b, r2)
		}
	}

	// Punctuation.
	if isPunct(r) {
		l.advance(size)
		return token.Token{Kind: token.Punct, Text: string(r), Span: l.span(start, l.pos())}, nil
	}

	// Integer literal.
	if unicode.IsDigit(r) {
		i0 := l.off
		l.advance(size)
		for {
			r2, s2 := l.peekRune()
			if r2 == 0 || !unicode.IsDigit(r2) {
				break
			}
			l.advance(s2)
		}
		txt := l.src[i0:l.off]
		return token.Token{Kind: token.IntLit, Text: txt, Span: l.span(start, l.pos())}, nil
	}

	// Identifier / keyword.
	if isIdentStart(r) {
		i0 := l.off
		l.advance(size)
		for {
			r2, s2 := l.peekRune()
			if r2 == 0 || !isIdentCont(r2) {
				break
			}
			l.advance(s2)
		}
		txt := l.src[i0:l.off]
		kind := token.Identifier
		if isKeyword(txt) {
			kind = token.Keyword
		}
		return token.Token{Kind: kind, Text: txt, Span: l.span(start, l.pos())}, nil
	}

	// Operator token: greedy longest-match over operator-char runs.
	if isOperatorChar(r) {
		i0 := l.off
		l.advance(size)
		for {
			r2, s2 := l.peekRune()
			if r2 == 0 || !isOperatorChar(r2) {
				break
			}
			l.advance(s2)
		}
		txt := l.src[i0:l.off]
		return token.Token{Kind: token.Operator, Text: txt, Span: l.span(start, l.pos())}, nil
	}

	return token.Token{}, l.errAt(start, fmt.Sprintf("unexpected character: %q", r))
}

func (l *Lexer) skipIgnored() error {
	for {
		// Whitespace.
		r, size := l.peekRune()
		if r != 0 {
			switch r {
			case ' ', '\t', '\n', '\r':
				l.advance(size)
				continue
			}
		}

		// Line comment: // ... (to end of line, supports \n and \r\n).
		if l.hasPrefix("//") {
			l.advance(1)
			l.advance(1)
			for {
				r2, s2 := l.peekRune()
				if r2 == 0 {
					return nil
				}
				if r2 == '\n' || r2 == '\r' {
					l.advance(s2)
					break
				}
				l.advance(s2)
			}
			continue
		}

		// Block comment: /* ... */ (no nesting, may span lines).
		if l.hasPrefix("/*") {
			start := l.pos()
			l.advance(1)
			l.advance(1)
			for {
				if l.off >= len(l.src) {
					return l.errAt(start, "unterminated block comment")
				}
				if l.hasPrefix("*/") {
					l.advance(1)
					l.advance(1)
					break
				}
				r2, s2 := l.peekRune()
				if r2 == 0 {
					return l.errAt(start, "unterminated block comment")
				}
				l.advance(s2)
			}
			continue
		}

		return nil
	}
}

func (l *Lexer) peekRune() (rune, int) {
	if l.off >= len(l.src) {
		return 0, 0
	}
	r, size := utf8.DecodeRuneInString(l.src[l.off:])
	if r == utf8.RuneError && size == 1 {
		// Treat invalid UTF-8 as a single-byte rune to avoid infinite loops.
		return rune(l.src[l.off]), 1
	}
	return r, size
}

func (l *Lexer) advance(size int) {
	if size <= 0 {
		return
	}

	// Normalize newline handling to support \n and \r\n (and lone \r).
	if l.src[l.off] == '\r' {
		if l.off+1 < len(l.src) && l.src[l.off+1] == '\n' {
			l.off += 2
		} else {
			l.off++
		}
		l.line++
		l.col = 1
		return
	}

	r, _ := utf8.DecodeRuneInString(l.src[l.off:])
	l.off += size
	if r == '\n' {
		l.line++
		l.col = 1
		return
	}
	l.col++
}

type position struct {
	offset int
	line   int
	col    int
}

func (l *Lexer) pos() position {
	return position{offset: l.off, line: l.line, col: l.col}
}

func (l *Lexer) span(start, end position) diag.Span {
	return diag.Span{
		File:        l.file,
		StartOffset: start.offset,
		EndOffset:   end.offset,
		StartLine:   start.line,
		StartCol:    start.col,
		EndLine:     end.line,
		EndCol:      end.col,
	}
}

func (l *Lexer) errAt(start position, msg string) error {
	sp := l.span(start, l.pos())
	return fmt.Errorf("%s: %s", sp.String(), msg)
}

func (l *Lexer) hasPrefix(s string) bool {
	if len(l.src)-l.off < len(s) {
		return false
	}
	return l.src[l.off:l.off+len(s)] == s
}

func isPunct(r rune) bool {
	switch r {
	case '(', ')', '{', '}', '[', ']', ',', ':', ';':
		return true
	default:
		return false
	}
}

func isIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentCont(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func isOperatorChar(r rune) bool {
	switch r {
	case '+', '-', '*', '/', '%', '=', '<', '>', '!', '&', '|', '^', '.', '~', '?':
		return true
	default:
		return false
	}
}

func isKeyword(s string) bool {
	switch s {
	case "func", "return", "package", "import", "operator", "public", "private", "internal":
		return true
	default:
		return false
	}
}

