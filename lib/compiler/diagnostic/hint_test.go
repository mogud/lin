// Package diagnostic is used here instead of diagnostic_test because we need to test
// unexported types (hintInfo) and their methods. This is a common pattern in Go
// when testing internal implementation details.
package diagnostic

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHintInfo_isRangeHint(t *testing.T) {
	testCases := []struct {
		name     string
		hint     hintInfo
		expected bool
	}{
		{"RangeHint", hintInfo{startLine: 1, endLine: 5}, true},
		{"NoRangeHint", hintInfo{startLine: 3, endLine: 3}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.hint.isRangeHint()
			assert.Equal(t, tc.expected, result, "isRangeHint should return the correct value")
		})
	}
}

func TestHintInfo_isResolveLine(t *testing.T) {
	tests := []struct {
		name     string
		hint     hintInfo
		line     int
		expected bool
	}{
		{"line is startLine", hintInfo{startLine: 1, endLine: 5}, 1, true},
		{"line is endLine", hintInfo{startLine: 2, endLine: 6}, 6, true},
		{"line is between", hintInfo{startLine: 3, endLine: 9}, 5, false},
		{"line is outside", hintInfo{startLine: 4, endLine: 8}, 10, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.hint.canResolve(tt.line)
			assert.Equal(t, tt.expected, result, "canResolve(%d) should be %v", tt.line, tt.expected)
		})
	}
}

func TestHintInfo_isRangeStartLine(t *testing.T) {
	tests := []struct {
		name     string
		hintInfo *hintInfo
		line     int
		expected bool
	}{
		{
			name: "Range hint starting line",
			hintInfo: &hintInfo{
				startLine: 10,
			},
			line:     10,
			expected: true,
		},
		{
			name: "Range hint not starting line",
			hintInfo: &hintInfo{
				startLine: 10,
			},
			line:     20,
			expected: false,
		},
		{
			name: "Non-range hint line",
			hintInfo: &hintInfo{
				startLine: 10,
				endLine:   10,
			},
			line:     10,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.hintInfo.isRangeStart(tt.line)
			assert.Equal(t, tt.expected, result, "isRangeStart(%d) should be %v", tt.line, tt.expected)
		})
	}
}

func TestHintInfo_isRangeEndLine(t *testing.T) {
	testCases := []struct {
		name     string
		hint     hintInfo
		line     int
		expected bool
	}{
		{"Range hint, correct end line", hintInfo{startLine: 1, endLine: 10}, 10, true},
		{"Range hint, incorrect end line", hintInfo{startLine: 1, endLine: 10}, 5, false},
		{"Not range hint, correct end line", hintInfo{startLine: 5, endLine: 5}, 5, false},
		{"Not range hint, any line", hintInfo{startLine: 5, endLine: 5}, 10, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.hint.isRangeEnd(tc.line)
			assert.Equal(t, tc.expected, result, "Expected isRangeEnd(%d) to be %v", tc.line, tc.expected)
		})
	}
}

func TestHintInfo_getResolveLineOffset(t *testing.T) {
	tests := []struct {
		name           string
		hintInfo       hintInfo
		line           int
		expectedOffset int
	}{
		{
			name: "Not a resolve line",
			hintInfo: hintInfo{
				startLine:   1,
				startOffset: 0,
				endLine:     3,
				endOffset:   4,
			},
			line:           2,
			expectedOffset: -1,
		},
		{
			name: "Resolve line, single line",
			hintInfo: hintInfo{
				startLine:   1,
				startOffset: 0,
				endLine:     1,
				endOffset:   4,
			},
			line:           1,
			expectedOffset: 0,
		},
		{
			name: "Resolve line, start line",
			hintInfo: hintInfo{
				startLine:   1,
				startOffset: 0,
				endLine:     3,
				endOffset:   4,
			},
			line:           1,
			expectedOffset: 0,
		},
		{
			name: "Resolve line, end line",
			hintInfo: hintInfo{
				startLine:   1,
				startOffset: 0,
				endLine:     3,
				endOffset:   4,
			},
			line:           3,
			expectedOffset: 3, // endOffset - 1 = 4 - 1 = 3
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ss := &hintInfo{
				startLine:   tt.hintInfo.startLine,
				startOffset: tt.hintInfo.startOffset,
				endLine:     tt.hintInfo.endLine,
				endOffset:   tt.hintInfo.endOffset,
			}
			offset := ss.getResolveLineOffset(tt.line)
			assert.Equal(t, tt.expectedOffset, offset)
		})
	}
}

func TestHintInfo_getLineCrossPosition(t *testing.T) {
	tests := []struct {
		name                   string
		hintInfo               hintInfo
		otherHintInfo          hintInfo
		line                   int
		expectedColumnOffset   int
		expectedDrawLineOffset int
	}{
		// return -1, -1
		{
			name: "Self not a resolve line; Other not a resolve line",
			hintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				wireColumnOffset:    1,
				startDrawLineOffset: 1,
				endDrawLineOffset:   1,
			},
			otherHintInfo: hintInfo{
				startLine:           2,
				endLine:             5,
				wireColumnOffset:    2,
				startDrawLineOffset: 1,
				endDrawLineOffset:   1,
			},
			line:                   3,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		// else if !ss.canResolve(line) && other.canResolve(line)
		{
			name: "Self not a resolve line; Other resolve line; Self.wireColumnOffset < Other.wireColumnOffset",
			hintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				wireColumnOffset:    1,
				startDrawLineOffset: 1,
				endDrawLineOffset:   1,
			},
			otherHintInfo: hintInfo{
				startLine:           3,
				endLine:             5,
				wireColumnOffset:    2,
				startDrawLineOffset: 1,
				endDrawLineOffset:   1,
			},
			line:                   3,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		{
			name: "Self not a resolve line; Other resolve line, start line; Self.wireColumnOffset > Other.wireColumnOffset",
			hintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				wireColumnOffset:    2,
				startDrawLineOffset: 5,
				endDrawLineOffset:   6,
			},
			otherHintInfo: hintInfo{
				startLine:           2,
				endLine:             5,
				wireColumnOffset:    1,
				startDrawLineOffset: 7,
				endDrawLineOffset:   8,
			},
			line:                   2,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 7,
		},
		{
			name: "Self not a resolve line; Other resolve line, not start line; Self.wireColumnOffset > Other.wireColumnOffset",
			hintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				wireColumnOffset:    2,
				startDrawLineOffset: 5,
				endDrawLineOffset:   6,
			},
			otherHintInfo: hintInfo{
				startLine:           2,
				endLine:             3,
				wireColumnOffset:    1,
				startDrawLineOffset: 7,
				endDrawLineOffset:   8,
			},
			line:                   3,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 8,
		},
		// else if ss.canResolve(line) && !other.canResolve(line)
		{
			name: "Self resolve line; Other not a resolve line; Self.wireColumnOffset > Other.wireColumnOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				wireColumnOffset:    2,
				startDrawLineOffset: 1,
				endDrawLineOffset:   1,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             5,
				wireColumnOffset:    1,
				startDrawLineOffset: 1,
				endDrawLineOffset:   1,
			},
			line:                   3,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		{
			name: "Self resolve line, start line; Other not a resolve line; Self.wireColumnOffset < Other.wireColumnOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				wireColumnOffset:    1,
				startDrawLineOffset: 5,
				endDrawLineOffset:   6,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             5,
				wireColumnOffset:    2,
				startDrawLineOffset: 7,
				endDrawLineOffset:   8,
			},
			line:                   2,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 5,
		},
		{
			name: "Self resolve line, not start line; Other not a resolve line; Self.wireColumnOffset < Other.wireColumnOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				wireColumnOffset:    1,
				startDrawLineOffset: 5,
				endDrawLineOffset:   6,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             5,
				wireColumnOffset:    2,
				startDrawLineOffset: 7,
				endDrawLineOffset:   8,
			},
			line:                   4,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 6,
		},
		// if ss.canResolve(line) && other.canResolve(line)
		//     else
		{
			name: "Self resolve line, start line; Other resolve line, start line",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				wireColumnOffset:    1,
				startDrawLineOffset: 5,
				endDrawLineOffset:   6,
			},
			otherHintInfo: hintInfo{
				startLine:           2,
				endLine:             5,
				wireColumnOffset:    2,
				startDrawLineOffset: 7,
				endDrawLineOffset:   8,
			},
			line:                   2,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		// if ss.canResolve(line) && other.canResolve(line)
		// 	   if ss.isWireEnd(line) && other.isWireEnd(line)
		{
			name: "Self resolve line, end line; Other resolve line, end line; Self.wireColumnOffset < Other.wireColumnOffset && Self.endDrawLineOffset < Other.endDrawLineOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				wireColumnOffset:    1,
				startDrawLineOffset: 5,
				endDrawLineOffset:   6,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				wireColumnOffset:    2,
				startDrawLineOffset: 7,
				endDrawLineOffset:   8,
			},
			line:                   4,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 6,
		},
		{
			name: "Self resolve line, end line; Other resolve line, end line; Self.wireColumnOffset > Other.wireColumnOffset && Self.endDrawLineOffset > Other.endDrawLineOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				wireColumnOffset:    2,
				startDrawLineOffset: 5,
				endDrawLineOffset:   8,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				wireColumnOffset:    1,
				startDrawLineOffset: 7,
				endDrawLineOffset:   6,
			},
			line:                   4,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 6,
		},
		{
			name: "Self resolve line, end line; Other resolve line, end line; Self.wireColumnOffset < Other.wireColumnOffset && Self.endDrawLineOffset > Other.endDrawLineOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				wireColumnOffset:    1,
				startDrawLineOffset: 5,
				endDrawLineOffset:   8,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				wireColumnOffset:    2,
				startDrawLineOffset: 7,
				endDrawLineOffset:   6,
			},
			line:                   4,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		{
			name: "Self resolve line, end line; Other resolve line, end line; Self.wireColumnOffset > Other.wireColumnOffset && Self.endDrawLineOffset < Other.endDrawLineOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				wireColumnOffset:    2,
				startDrawLineOffset: 5,
				endDrawLineOffset:   6,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				wireColumnOffset:    1,
				startDrawLineOffset: 7,
				endDrawLineOffset:   8,
			},
			line:                   4,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		// if ss.canResolve(line) && other.canResolve(line)
		//     else if ss.isWireStart(line) && other.isWireEnd(line)
		{
			name: "Self resolve line, start line; Other resolve line, end line; Self.startDrawLineOffset > Other.endDrawLineOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				wireColumnOffset:    1,
				startDrawLineOffset: 8,
				endDrawLineOffset:   6,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             2,
				wireColumnOffset:    2,
				startDrawLineOffset: 7,
				endDrawLineOffset:   5,
			},
			line:                   2,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		{
			name: "Self resolve line, start line; Other resolve line, end line; Self.startDrawLineOffset < Other.endDrawLineOffset && Self.wireColumnOffset > Other.wireColumnOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				wireColumnOffset:    2,
				startDrawLineOffset: 5,
				endDrawLineOffset:   6,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             2,
				wireColumnOffset:    1,
				startDrawLineOffset: 7,
				endDrawLineOffset:   8,
			},
			line:                   2,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 8,
		},
		{
			name: "Self resolve line, start line; Other resolve line, end line; Self.startDrawLineOffset < Other.endDrawLineOffset && Self.wireColumnOffset < Other.wireColumnOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				wireColumnOffset:    1,
				startDrawLineOffset: 5,
				endDrawLineOffset:   6,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             2,
				wireColumnOffset:    2,
				startDrawLineOffset: 7,
				endDrawLineOffset:   8,
			},
			line:                   2,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 5,
		},
		// if ss.canResolve(line) && other.canResolve(line)
		//     else if ss.isWireEnd(line) && other.isWireStart(line)
		{
			name: "Self resolve line, end line; Other resolve line, start line; Self.endDrawLineOffset < Other.startDrawLineOffset",
			hintInfo: hintInfo{
				startLine:           1,
				endLine:             2,
				wireColumnOffset:    1,
				startDrawLineOffset: 5,
				endDrawLineOffset:   6,
			},
			otherHintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				wireColumnOffset:    2,
				startDrawLineOffset: 7,
				endDrawLineOffset:   8,
			},
			line:                   2,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		{
			name: "Self resolve line, end line; Other resolve line, start line; Self.endDrawLineOffset > Other.startDrawLineOffset && Self.wireColumnOffset > Other.wireColumnOffset",
			hintInfo: hintInfo{
				startLine:           1,
				endLine:             2,
				wireColumnOffset:    2,
				startDrawLineOffset: 5,
				endDrawLineOffset:   7,
			},
			otherHintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				wireColumnOffset:    1,
				startDrawLineOffset: 6,
				endDrawLineOffset:   8,
			},
			line:                   2,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 6,
		},
		{
			name: "Self resolve line, end line; Other resolve line, start line; Self.endDrawLineOffset > Other.startDrawLineOffset && Self.wireColumnOffset < Other.wireColumnOffset",
			hintInfo: hintInfo{
				startLine:           1,
				endLine:             2,
				wireColumnOffset:    1,
				startDrawLineOffset: 5,
				endDrawLineOffset:   7,
			},
			otherHintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				wireColumnOffset:    2,
				startDrawLineOffset: 6,
				endDrawLineOffset:   8,
			},
			line:                   2,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			drawColumnOffset, drawLineOffset := tt.hintInfo.getLineCrossPosition(&tt.otherHintInfo, tt.line)
			assert.Equal(t, tt.expectedColumnOffset, drawColumnOffset)
			assert.Equal(t, tt.expectedDrawLineOffset, drawLineOffset)
		})
	}
}
