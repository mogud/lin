package source

import (
	"os"
	"sort"
	"strings"
)

// File represents a single Lin source file with precomputed line offsets.
type File struct {
	Path       string
	Text       string
	lineStarts []int
}

// NewFile constructs a File from in-memory source text.
func NewFile(path, text string) *File {
	starts := []int{0}
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return &File{
		Path:       path,
		Text:       text,
		lineStarts: starts,
	}
}

// ReadFile loads a source file from disk.
func ReadFile(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return NewFile(path, string(data)), nil
}

// Position maps a byte offset to 1-based (line, col).
func (f *File) Position(offset int) (line, col int) {
	if offset < 0 {
		offset = 0
	}
	if offset > len(f.Text) {
		offset = len(f.Text)
	}
	idx := sort.Search(len(f.lineStarts), func(i int) bool {
		return f.lineStarts[i] > offset
	}) - 1
	if idx < 0 {
		idx = 0
	}
	return idx + 1, offset - f.lineStarts[idx] + 1
}

// LineText returns the 1-based line without trailing newline characters.
func (f *File) LineText(line int) string {
	if line < 1 || line > len(f.lineStarts) {
		return ""
	}
	start := f.lineStarts[line-1]
	end := len(f.Text)
	if line < len(f.lineStarts) {
		end = f.lineStarts[line]
	}
	return strings.TrimRight(f.Text[start:end], "\r\n")
}
