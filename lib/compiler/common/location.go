package common

// Location represents a position in source code.
// It provides both byte-based (Offset, Length) and character-based (Line, Column) information.
//
// Field semantics:
//   - Offset: Byte offset from the start of the source file (0-based)
//   - Length: Byte length of the location
//   - Line: Line number (1-based)
//   - Column: Column number (1-based, character position, NOT byte position)
//
// Important: Column is character-based to support Unicode correctly.
// For example, a 3-byte UTF-8 character like "中" (Chinese character) occupies 1 column but 3 bytes.
// This ensures that column numbers match what users see in their editors.
type Location struct {
	Offset int // Byte offset from start of file
	Length int // Byte length
	Line   int // Line number (1-based)
	Column int // Column number (1-based, character position)
}
