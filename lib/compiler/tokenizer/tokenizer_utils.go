package tokenizer

import (
	"math/bits"

	"github.com/mogud/lin/lib/compiler/common"
)

func (ss *Tokenizer) getPosByPred(pred func(rune) bool) *common.Location {
	offset := ss.offset
	pos := &common.Location{
		Offset: offset,
		Length: 0,
		Line:   ss.line,
		Column: ss.column,
	}
	for {
		if ss.eof() {
			pos.Length = ss.offset - offset
			return pos
		}

		c, n := ss.peekCharacter()
		if n == 0 {
			return nil
		}

		if !pred(c) {
			pos.Length = ss.offset - offset
			return pos
		}

		ss.offset += n
		ss.column++
	}
}

func (ss *Tokenizer) advanceUnicodePointSingleHex() (bool, int) {
	cur := ss.payload[ss.offset]
	switch {
	case cur >= 'A' && cur <= 'F':
		ss.offset++
		ss.column++
		return true, int(cur - 'A' + 10)
	case cur >= 'a' && cur <= 'f':
		ss.offset++
		ss.column++
		return true, int(cur - 'a' + 10)
	case cur >= '0' && cur <= '9':
		ss.offset++
		ss.column++
		return true, int(cur - '0')
	default:
		return false, 0
	}
}

func (ss *Tokenizer) advanceUntil(b byte, consumeNewLine bool) bool {
	for {
		if ss.eof() {
			return false
		}

		cur := ss.payload[ss.offset]
		if cur == b {
			ss.offset++
			ss.column++
			return true
		} else {
			if cur == '\r' || cur == '\n' {
				if consumeNewLine {
					ss.advanceNewLine()
				} else {
					return false
				}
			} else {
				// Handle Unicode characters correctly
				if cur < 0x80 {
					// Single-byte ASCII character
					ss.offset++
					ss.column++
				} else {
					// Multi-byte UTF-8 character
					_, n := ss.peekCharacter()
					if n == 0 {
						return false // Invalid character, stop
					}
					ss.offset += n
					ss.column++ // Column is character-based, so increment by 1
				}
			}
		}
	}
}

func (ss *Tokenizer) advanceUntilRepeat(b byte, times int, greedy bool, consumeNewLine bool) int {
	n := 0
	for {
		if ss.eof() {
			return n
		}

		cur := ss.payload[ss.offset]
		if cur == b {
			ss.offset++
			ss.column++
			n++
			if n >= times && !greedy {
				return n
			}
		} else {
			if n >= times {
				return n
			}

			if cur == '\r' || cur == '\n' {
				if consumeNewLine {
					ss.advanceNewLine()
				} else {
					return n
				}
			} else {
				// Handle Unicode characters correctly
				if cur < 0x80 {
					// Single-byte ASCII character
					ss.offset++
					ss.column++
				} else {
					// Multi-byte UTF-8 character
					_, charBytes := ss.peekCharacter()
					if charBytes == 0 {
						return n // Invalid character, stop
					}
					ss.offset += charBytes
					ss.column++ // Column is character-based, so increment by 1
				}
			}

			n = 0
		}
	}
}

func (ss *Tokenizer) advanceWhitespaces() {
	for {
		if ss.eof() {
			return
		}

		switch cur := ss.payload[ss.offset]; cur {
		case 0, '\v', '\f', '\t', ' ':
			ss.offset++
			ss.column++
		case '\n':
			ss.offset++
			ss.line++
			ss.column = 1
		case '\r':
			ss.offset++
			ss.line++
			ss.column = 1
			if ss.eof() {
				return
			}

			if ss.payload[ss.offset] == '\n' {
				ss.offset++
			}
		default:
			return
		}
	}
}

func (ss *Tokenizer) advanceNewLine() bool {
	if ss.eof() {
		return false
	}

	switch cur := ss.payload[ss.offset]; cur {
	case '\n':
		ss.offset++
		ss.line++
		ss.column = 1
	case '\r':
		ss.offset++
		ss.line++
		ss.column = 1
		if ss.eof() {
			break
		}

		if ss.payload[ss.offset] == '\n' {
			ss.offset++
		}
	default:
		return false
	}
	return true
}

func (ss *Tokenizer) advanceUntilNewLine() {
	for {
		if ss.eof() {
			return
		}

		cur := ss.payload[ss.offset]
		if cur == '\r' || cur == '\n' {
			return
		}

		// Handle Unicode characters correctly
		if cur < 0x80 {
			// Single-byte ASCII character
			ss.offset++
			ss.column++
		} else {
			// Multi-byte UTF-8 character
			_, n := ss.peekCharacter()
			if n == 0 {
				return // Invalid character, stop
			}
			ss.offset += n
			ss.column++ // Column is character-based, so increment by 1
		}
	}
}

func (ss *Tokenizer) peekCharacterString() string {
	if c, n := ss.peekCharacter(); n > 0 {
		return string(c)
	}
	return string(rune(0xfffd))
}

func (ss *Tokenizer) peekCharacter() (rune, int) {
	head := ss.payload[ss.offset]
	if head < 0x80 { // ansi
		return rune(head), 1
	}

	n := bits.LeadingZeros8(^head)
	if n < 2 || n > 4 {
		return 0, 0
	}

	if ss.offset+n > len(ss.payload) {
		return 0, 0
	}

	var c rune
	if n == 2 {
		c = int32(head&0x1f)<<6 | int32(ss.payload[ss.offset+1]&0x3f)
	} else if n == 3 {
		c = int32(head&0xf)<<12 | int32(ss.payload[ss.offset+1]&0x3f)<<6 | int32(ss.payload[ss.offset+2]&0x3f)
	} else {
		c = int32(head&0x7)<<18 | int32(ss.payload[ss.offset+1]&0x3f)<<12 | int32(ss.payload[ss.offset+2]&0x3f)<<6 | int32(ss.payload[ss.offset+3]&0x3f)
	}
	if c >= 0xD800 && c <= 0xDFFF {
		return 0, 0
	}
	return c, n
}

func (ss *Tokenizer) isOperatorHeadAscii(b byte) bool {
	switch b {
	case '!', '%', '&', '*', '+', '-', '/', '<', '=', '>', '?', '^', '|', '~':
		return true
	}
	return false
}

func (ss *Tokenizer) isOperatorHead(c rune) bool {
	if c < 0x80 {
		return ss.isOperatorHeadAscii(byte(c))
	}

	if c >= 0x00A1 && c <= 0x00A7 ||
		c == 0x00A9 || c == 0x00AB ||
		c == 0x00AC || c == 0x00AE ||
		c >= 0x00B0 && c <= 0x00B1 ||
		c == 0x00B6 || c == 0x00BB || c == 0x00BF || c == 0x00D7 || c == 0x00F7 ||
		c == 0x2016 || c == 0x2017 ||
		c >= 0x2020 && c <= 0x2027 ||
		c >= 0x2030 && c <= 0x203E ||
		c >= 0x2041 && c <= 0x2053 ||
		c >= 0x2055 && c <= 0x205E ||
		c >= 0x2190 && c <= 0x23FF ||
		c >= 0x2500 && c <= 0x2775 ||
		c >= 0x2794 && c <= 0x2BFF ||
		c >= 0x2E00 && c <= 0x2E7F ||
		c >= 0x3001 && c <= 0x3003 ||
		c >= 0x3008 && c <= 0x3020 ||
		c == 0x3030 {

		return true
	}

	return false
}

func (ss *Tokenizer) isOperatorChar(c rune) bool {
	if ss.isOperatorHead(c) {
		return true
	}

	if c >= 0x0300 && c <= 0x036F ||
		c >= 0x1DC0 && c <= 0x1DFF ||
		c >= 0x20D0 && c <= 0x20FF ||
		c >= 0xFE00 && c <= 0xFE0F ||
		c >= 0xFE20 && c <= 0xFE2F ||
		c >= 0xE0100 && c <= 0xE01EF {

		return true
	}

	return false
}

func (ss *Tokenizer) isDotOperatorChar(c rune) bool {
	return c == '.' || ss.isOperatorChar(c)
}

func (ss *Tokenizer) isIdentifierHeadAscii(b byte) bool {
	return b == '_' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func (ss *Tokenizer) isIdentifierHead(c rune) bool {
	if c < 0x80 {
		return ss.isIdentifierHeadAscii(byte(c))
	}

	if c == 0x00A8 || c == 0x00AA || c == 0x00AD || c == 0x00AF || c >= 0x00B2 && c <= 0x00B5 || c >= 0x00B7 && c <= 0x00BA ||
		c >= 0x00BC && c <= 0x00BE || c >= 0x00C0 && c <= 0x00D6 || c >= 0x00D8 && c <= 0x00F6 || c >= 0x00F8 && c <= 0x00FF ||
		c >= 0x0100 && c <= 0x02FF || c >= 0x0370 && c <= 0x167F || c >= 0x1681 && c <= 0x180D || c >= 0x180F && c <= 0x1DBF ||
		c >= 0x1E00 && c <= 0x1FFF ||
		c >= 0x200B && c <= 0x200D || c >= 0x202A && c <= 0x202E || c >= 0x203F && c <= 0x2040 || c == 0x2054 || c >= 0x2060 && c <= 0x206F ||
		c >= 0x2070 && c <= 0x20CF || c >= 0x2100 && c <= 0x218F || c >= 0x2460 && c <= 0x24FF || c >= 0x2776 && c <= 0x2793 ||
		c >= 0x2C00 && c <= 0x2DFF || c >= 0x2E80 && c <= 0x2FFF ||
		c >= 0x3004 && c <= 0x3007 || c >= 0x3021 && c <= 0x302F || c >= 0x3031 && c <= 0x303F || c >= 0x3040 && c <= 0xD7FF ||
		c >= 0xF900 && c <= 0xFD3D || c >= 0xFD40 && c <= 0xFDCF || c >= 0xFDF0 && c <= 0xFE1F || c >= 0xFE30 && c <= 0xFE44 ||
		c >= 0xFE47 && c <= 0xFFFD ||
		c >= 0x10000 && c <= 0x1FFFD || c >= 0x20000 && c <= 0x2FFFD || c >= 0x30000 && c <= 0x3FFFD || c >= 0x40000 && c <= 0x4FFFD ||
		c >= 0x50000 && c <= 0x5FFFD || c >= 0x60000 && c <= 0x6FFFD || c >= 0x70000 && c <= 0x7FFFD || c >= 0x80000 && c <= 0x8FFFD ||
		c >= 0x90000 && c <= 0x9FFFD || c >= 0xA0000 && c <= 0xAFFFD || c >= 0xB0000 && c <= 0xBFFFD || c >= 0xC0000 && c <= 0xCFFFD ||
		c >= 0xD0000 && c <= 0xDFFFD || c >= 0xE0000 && c <= 0xEFFFD {

		return true
	}

	return false
}

func (ss *Tokenizer) isIdentifierChar(c rune) bool {
	if c < 0x80 {
		b := byte(c)
		if b >= '0' && b <= '9' {
			return true
		} else {
			return ss.isIdentifierHeadAscii(b)
		}
	}

	if ss.isIdentifierHead(c) {
		return true
	}

	if c >= 0x0300 && c <= 0x036F || c >= 0x1DC0 && c <= 0x1DFF || c >= 0x20D0 && c <= 0x20FF || c >= 0xFE20 && c <= 0xFE2F {
		return true
	}

	return false
}

func (ss *Tokenizer) eof() bool {
	return ss.offset >= len(ss.payload)
}
