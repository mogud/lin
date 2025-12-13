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

// NewMemorySource 创建一个新的 MemorySource 实例，用于处理给定的字符串切片。
// 这个函数接收一个字符串切片 lines 作为参数，每个字符串代表一行文本。
// 返回值是一个指向 MemorySource 的指针，它包含了处理后的文本行信息。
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
		Line:              line,                                                     // 行号，从1开始计数。
		Offset:            offset,                                                   // 当前行的文件偏移量。
		LeadingSpaceCount: len(stringLine) - len(strings.TrimLeft(stringLine, " ")), // 行首空格数量。
		Text:              stringLine,                                               // 原始文本内容。
		UnicodeLength:     len([]rune(stringLine)) + 1,                              // Unicode字符长度，包括行尾符。
		LineStatus:        lineStatus,                                               // 行状态初始化为正常。
	})
}

func (m *MemorySource) GetPath() string {
	return ""
}

// GetLocationByOffset 根据给定的偏移量返回位置信息。
// 此方法通过二分查找 MemorySource 中的所有行，找到包含给定偏移量的行，并计算出具体的位置信息。
// 参数:
//
//	offset - 文本中字符的索引位置。
//	length - 待查找文本的长度。
//
// 返回值:
//
//	*Location - 如果找到对应偏移量的位置信息，则返回位置信息的指针；否则返回nil。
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

// GetLocation 获取给定行号和列号的位置信息。
// 此函数通过行号获取对应的行数据，然后根据列号计算偏移量，
// 最终返回一个包含位置信息的 Location 结构体指针。
// 如果指定的行不存在，则返回nil。
//
// 参数:
//
//	line - 行号，表示需要获取位置信息的行。
//	column - 列号，表示需要获取位置信息的列。
//	length - 位置的长度，用于标识代码片段的长度。
//
// 返回值:
//
//	*Location - 指向Location结构体的指针，包含详细的代码位置信息。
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

// GetFirstLineFrom 根据给定的位置信息查找并返回包含该位置的第一行。
// 此函数通过二分查找内存中的所有行，比较给定位置的偏移量与每行的偏移量及长度，
// 来确定哪一行包含该位置。如果找到这样的行，则返回该行；否则返回nil。
// 参数:
//
//	loc (*Location): 一个指向源代码中某个位置的指针，包含足够的信息以定位到具体位置。
//
// 返回值:
//
//	*Line: 包含给定位置的第一行的指针，如果没有找到则返回 nil。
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
			// 找到包含给定位置的行
			return dl
		}
	}

	// 如果没有找到包含给定位置的行，返回nil。
	return nil
}

func (m *MemorySource) GetAllLines() []*Line {
	return m.lines
}
