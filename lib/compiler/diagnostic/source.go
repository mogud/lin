package diagnostic

import (
	"strings"

	"github.com/mogud/lin/lib/compiler/common"
)

// Location is an alias for common.Location to maintain backward compatibility.
// Deprecated: Use common.Location directly.
type Location = common.Location

type LineStatus uint8

const (
	LineStatusGraph LineStatus = iota
	LineStatusBlockHead
	LineStatusFold
	LineStatusCode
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
	GetLocationByOffset(offset int, length int) *common.Location
	GetLocation(line int, column int, length int) *common.Location
	GetLine(line int) *Line
	GetFirstLineFrom(loc *common.Location) *Line
	GetAllLines() []*Line
}

var _ Source = (*MemorySource)(nil)

type MemorySource struct {
	lines []*Line
}

// NewMemorySource creates a new MemorySource instance for processing the given string slice.
// This function takes a string slice lines as a parameter, where each string represents a line of text.
// Returns a pointer to MemorySource that contains the processed text line information.
func NewMemorySource(capacity int) *MemorySource {
	if capacity <= 0 {
		return &MemorySource{}
	}

	return &MemorySource{lines: make([]*Line, 0, capacity)}
}

func (m *MemorySource) AddLine(lineStatus LineStatus, stringLine string) {
	var line int
	var offset int
	if len(m.lines) == 0 {
		line = 1
		offset = 0
	} else {
		line = m.lines[len(m.lines)-1].Line + 1
		offset = m.lines[len(m.lines)-1].Offset + m.lines[len(m.lines)-1].UnicodeLength
	}

	m.lines = append(m.lines, &Line{
		Line:              line,                                                     // Line number, starting from 1.
		Offset:            offset,                                                   // File offset of the current line.
		LeadingSpaceCount: len(stringLine) - len(strings.TrimLeft(stringLine, " ")), // Number of leading spaces.
		Text:              stringLine,                                               // Original text content.
		UnicodeLength:     len([]rune(stringLine)) + 1,                              // Unicode character length, including line terminator.
		LineStatus:        lineStatus,                                               // Line status initialized to normal.
	})
}

func (m *MemorySource) GetPath() string {
	return ""
}

// GetLocationByOffset returns location information based on the given offset.
// This method uses binary search to find the line containing the given offset in all lines of MemorySource,
// and calculates the specific location information.
// Parameters:
//
//	offset - The index position of the character in the text.
//	length - The length of the text to be found.
//
// Returns:
//
//	*Location - Returns a pointer to location information if found for the corresponding offset; otherwise returns nil.
func (m *MemorySource) GetLocationByOffset(offset int, length int) *common.Location {
	// Use binary search to optimize performance
	left, right := 0, len(m.lines)-1
	for left <= right {
		mid := (left + right) / 2
		dl := m.lines[mid]
		
		if offset < dl.Offset {
			right = mid - 1
		} else if offset >= dl.Offset+dl.UnicodeLength {
			left = mid + 1
		} else {
			// Found the line containing the given offset
			return &common.Location{
				Offset: offset,
				Length: length,
				Line:   dl.Line,
				Column: offset - dl.Offset + 1,
			}
		}
	}

	// If no line contains the given offset, return nil.
	return nil
}

// GetLocation gets location information for the given line and column numbers.
// This function gets the corresponding line data by line number, then calculates the offset based on the column number,
// and finally returns a pointer to a Location struct containing location information.
// Returns nil if the specified line does not exist.
//
// Parameters:
//
//	line - Line number, indicating the line for which location information needs to be obtained.
//	column - Column number, indicating the column for which location information needs to be obtained.
//	length - The length of the location, used to identify the length of the code fragment.
//
// Returns:
//
//	*Location - Pointer to Location struct containing detailed code location information.
func (m *MemorySource) GetLocation(line int, column int, length int) *common.Location {
	// Get the line data for the specified line number.
	dl := m.GetLine(line)
	// Check if the line data is not nil.
	if dl != nil {
		// If the line data is not nil, calculate the offset based on the line data and column number, and create a Location struct.
		// The offset calculation is: line data offset + column number - 1.
		return &common.Location{
			Offset: dl.Offset + column - 1,
			Length: length,
			Line:   dl.Line,
			Column: column,
		}
	}

	// If the specified line does not exist, return nil.
	return nil
}

func (m *MemorySource) GetLine(line int) *Line {
	if line < 1 || line > len(m.lines) {
		return nil
	}

	return m.lines[line-1]
}

// GetFirstLineFrom finds and returns the first line containing the given location based on the provided location information.
// This function uses binary search to compare the offset of the given location with the offset and length of each line
// in memory to determine which line contains the location. Returns the line if found; otherwise returns nil.
// Parameters:
//
//	loc (*Location): A pointer to a location in the source code, containing sufficient information to locate the specific position.
//
// Returns:
//
//	*Line: Pointer to the first line containing the given location, or nil if not found.
func (m *MemorySource) GetFirstLineFrom(loc *common.Location) *Line {
	if loc == nil {
		return nil
	}
	
	// Use binary search to optimize performance
	left, right := 0, len(m.lines)-1
	for left <= right {
		mid := (left + right) / 2
		dl := m.lines[mid]
		
		if loc.Offset < dl.Offset {
			right = mid - 1
		} else if loc.Offset >= dl.Offset+dl.UnicodeLength {
			left = mid + 1
		} else {
			// Found the line containing the given location
			return dl
		}
	}

	// If no line containing the given location is found, return nil.
	return nil
}

func (m *MemorySource) GetAllLines() []*Line {
	return m.lines
}
