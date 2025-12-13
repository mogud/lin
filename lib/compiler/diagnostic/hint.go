package diagnostic

import "github.com/mogud/lin/lib/compiler/common"

type Hint struct {
	Level    Level
	Location *common.Location
	Messages []*LevelMessage
}

type hintInfo struct {
	primary             bool  // Whether this is the primary hint
	startLine           int   // Starting line number
	startOffset         int   // Starting point offset
	endLine             int   // Ending line number, one past the valid value
	endOffset           int   // Ending point offset, one past the valid value
	wireColumnOffset    int   // Column offset of the vertical wire in the middle of a range hint, default is -1
	startDrawLineOffset int   // Line offset of the starting horizontal line of a range hint, default is -1
	endDrawLineOffset   int   // Line offset of the ending horizontal line or hint text of a range hint, -1 means not calculated
	textLineCount       int   // Number of lines in the hint text
	hint                *Hint // The hint object
}

func (h *hintInfo) canResolve(line int) bool {
	return h.startLine == line || h.endLine == line
}

func (h *hintInfo) isRangeHint() bool {
	return h.startLine != h.endLine
}

func (h *hintInfo) isRangeStart(line int) bool {
	return h.isRangeHint() && h.startLine == line
}

func (h *hintInfo) isRangeEnd(line int) bool {
	return h.isRangeHint() && h.endLine == line
}

// getResolveLineOffset gets the offset of the resolve line based on the given line number.
// If the given line number is not a resolve line, it returns -1.
// If the resolve line has only one line or the current line is the starting line of the resolve line, it returns the starting point offset.
// Otherwise, it returns the ending point offset minus one to represent the ending position of the resolve line.
func (h *hintInfo) getResolveLineOffset(line int) int {
	// Check if the current line is a resolve line; if not, return -1.
	if !h.canResolve(line) {
		return -1
	}

	// If the resolve line has only one line or the current line is the starting line of the resolve line, return the starting point offset.
	if h.startLine == h.endLine || h.startLine == line {
		return h.startOffset
	}

	// Return the ending point offset minus one to represent the ending position of the resolve line.
	return h.endOffset - 1
}

// getLineCrossPosition calculates the cross position of two hintInfo instances at the specified line.
// If a cross exists, it returns the column offset and line offset of the cross; if not, it returns -1.
// Parameters:
//
//	other *hintInfo: Another hintInfo instance used to calculate the cross.
//	line int: The specified line number.
//
// Returns:
//
//	crossColumnOffset int: The column offset of the cross.
//	crossLineOffset int: The line offset of the cross.
func (h *hintInfo) getLineCrossPosition(other *hintInfo, line int) (crossColumnOffset int, crossLineOffset int) {
	hCanResolve := h.canResolve(line)
	otherCanResolve := other.canResolve(line)

	// Case 1: Both are resolvable lines
	if hCanResolve && otherCanResolve {
		return h.crossPositionBothResolvable(other, line)
	}

	// Case 2: Only the current one is a resolvable line
	if hCanResolve && !otherCanResolve {
		return h.crossPositionSelfResolvable(other, line)
	}

	// Case 3: Only the other one is a resolvable line
	if !hCanResolve && otherCanResolve {
		return h.crossPositionOtherResolvable(other, line)
	}

	// Case 4: Neither is a resolvable line, no cross
	return -1, -1
}

// crossPositionBothResolvable handles the case where both hintInfo instances are resolvable lines
func (h *hintInfo) crossPositionBothResolvable(other *hintInfo, line int) (int, int) {
	// Both are ending lines
	if h.isRangeEnd(line) && other.isRangeEnd(line) {
		return h.crossPositionBothEnd(other)
	}

	// Current is starting line, other is ending line
	if h.isRangeStart(line) && other.isRangeEnd(line) {
		return h.crossPositionStartEnd(other)
	}

	// Current is ending line, other is starting line
	if h.isRangeEnd(line) && other.isRangeStart(line) {
		return h.crossPositionEndStart(other)
	}

	// Other cases (e.g., both are starting lines) have no cross
	return -1, -1
}

// crossPositionBothEnd handles the case where both hintInfo instances are ending lines
func (h *hintInfo) crossPositionBothEnd(other *hintInfo) (int, int) {
	// Current column offset is less than the other, and text line offset is also less than the other
	if h.wireColumnOffset < other.wireColumnOffset && h.endDrawLineOffset < other.endDrawLineOffset {
		return other.wireColumnOffset, h.endDrawLineOffset
	}

	// Current column offset is greater than the other, and text line offset is also greater than the other
	if h.wireColumnOffset > other.wireColumnOffset && h.endDrawLineOffset > other.endDrawLineOffset {
		return h.wireColumnOffset, other.endDrawLineOffset
	}

	// Other cases have no cross
	return -1, -1
}

// crossPositionStartEnd handles the case where current is starting line and other is ending line
func (h *hintInfo) crossPositionStartEnd(other *hintInfo) (int, int) {
	// Current horizontal line offset must be less than the other's text line offset
	if h.startDrawLineOffset >= other.endDrawLineOffset {
		return -1, -1
	}

	// Current column offset is greater than the other
	if h.wireColumnOffset > other.wireColumnOffset {
		return h.wireColumnOffset, other.endDrawLineOffset
	}

	// Current column offset is less than or equal to the other
	return other.wireColumnOffset, h.startDrawLineOffset
}

// crossPositionEndStart handles the case where current is ending line and other is starting line
func (h *hintInfo) crossPositionEndStart(other *hintInfo) (int, int) {
	// Current text line offset must be greater than the other's horizontal line offset
	if h.endDrawLineOffset <= other.startDrawLineOffset {
		return -1, -1
	}

	// Current column offset is greater than the other
	if h.wireColumnOffset > other.wireColumnOffset {
		return h.wireColumnOffset, other.startDrawLineOffset
	}

	// Current column offset is less than or equal to the other
	return other.wireColumnOffset, h.endDrawLineOffset
}

// crossPositionSelfResolvable handles the case where only the current one is a resolvable line
func (h *hintInfo) crossPositionSelfResolvable(other *hintInfo, line int) (int, int) {
	// Current column offset must be less than the other
	if h.wireColumnOffset >= other.wireColumnOffset {
		return -1, -1
	}

	// Return the corresponding line offset based on whether current is starting or ending line
	if h.isRangeStart(line) {
		return other.wireColumnOffset, h.startDrawLineOffset
	}
	return other.wireColumnOffset, h.endDrawLineOffset
}

// crossPositionOtherResolvable handles the case where only the other one is a resolvable line
func (h *hintInfo) crossPositionOtherResolvable(other *hintInfo, line int) (int, int) {
	// Current column offset must be greater than the other
	if h.wireColumnOffset <= other.wireColumnOffset {
		return -1, -1
	}

	// Return the corresponding line offset based on whether the other is starting or ending line
	if other.isRangeStart(line) {
		return h.wireColumnOffset, other.startDrawLineOffset
	}
	return h.wireColumnOffset, other.endDrawLineOffset
}
