package token

func NewEscape(pos *Location, char rune) *Escape {
	return &Escape{
		pos:  pos,
		char: char,
	}
}

type Escape struct {
	pos  *Location
	char rune
}

func (ss *Escape) Pos() *Location {
	return ss.pos
}

func (ss *Escape) Char() rune {
	return ss.char
}
