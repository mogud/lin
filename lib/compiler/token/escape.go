package token

func NewEscape(pos *Position, char rune) *Escape {
	return &Escape{
		pos:  pos,
		char: char,
	}
}

type Escape struct {
	pos  *Position
	char rune
}

func (ss *Escape) Pos() *Position {
	return ss.pos
}

func (ss *Escape) Char() rune {
	return ss.char
}
