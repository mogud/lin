package diagnostic

import "strings"

type Location struct {
	Offset int
	Length int
	Line   int
	Column int
}

type LineStatus uint8

const (
	LineStatusNormal LineStatus = iota
	LineStatusCodeModify
	LineStatusCodeAdd
)

type Line struct {
	Line              int
	Offset            int
	LeadingSpaceCount int
	Text              string
	UnicodeLength     int
	LineStatus        LineStatus
}

type Source interface {
	GetPath() string
	GetLocationByOffset(offset int) *Location
	GetLocation(line int, column int, length int) *Location
	GetLine(line int) *Line
	GetFirstLineFrom(loc *Location) *Line
	GetAllLines() func(yield func(index int, line *Line) bool)
}

var _ Source = (*MemorySource)(nil)

type MemorySource struct {
	lines []*Line
}

func NewMemorySource(lines []string) *MemorySource {
	dl := make([]*Line, 0, len(lines))
	offset := 0
	for idx, l := range lines {
		dl = append(dl, &Line{
			Line:              idx + 1,
			Offset:            offset,
			LeadingSpaceCount: len(l) - len(strings.TrimLeft(l, " ")),
			Text:              l,
			UnicodeLength:     len([]rune(l)) + 1,
			LineStatus:        LineStatusNormal,
		})
		offset += len(l) + 1
	}

	return &MemorySource{lines: dl}
}

func (ss *MemorySource) GetPath() string {
	return ""
}

func (ss *MemorySource) GetLocationByOffset(offset int) *Location {
	for _, dl := range ss.lines {
		if offset >= dl.Offset && offset < dl.Offset+dl.UnicodeLength {
			return &Location{
				Offset: offset,
				Length: 1,
				Line:   dl.Line,
				Column: offset - dl.Offset + 1,
			}
		}
	}

	return nil
}

func (ss *MemorySource) GetLocation(line int, column int, length int) *Location {
	dl := ss.GetLine(line)
	if dl != nil {
		return &Location{
			Offset: dl.Offset + column - 1,
			Length: length,
			Line:   dl.Line,
			Column: column,
		}
	}

	return nil
}

func (ss *MemorySource) GetLine(line int) *Line {
	if line < 1 || line > len(ss.lines) {
		return nil
	}

	return ss.lines[line-1]
}

func (ss *MemorySource) GetFirstLineFrom(loc *Location) *Line {
	for _, dl := range ss.lines {
		if loc.Offset >= dl.Offset && loc.Offset < dl.Offset+dl.UnicodeLength {
			return dl
		}
	}

	return nil
}

func (ss *MemorySource) GetAllLines() func(yield func(index int, line *Line) bool) {
	return func(yield func(index int, line *Line) bool) {
		for idx, dl := range ss.lines {
			if !yield(idx, dl) {
				return
			}
		}
	}
}
