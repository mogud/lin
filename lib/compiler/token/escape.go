package token

import "github.com/mogud/lin/lib/compiler/common"

func NewEscape(pos *common.Location, char rune) *Escape {
	return &Escape{
		pos:  pos,
		char: char,
	}
}

type Escape struct {
	pos  *common.Location
	char rune
}

func (e *Escape) Pos() *common.Location {
	return e.pos
}

func (e *Escape) Char() rune {
	return e.char
}
