package diagnostic

import (
	"github.com/stretchr/testify/assert"
	"testing"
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
			result := tt.hint.isResolveLine(tt.line)
			assert.Equal(t, tt.expected, result, "isResolveLine(%d) should be %v", tt.line, tt.expected)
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
			result := tt.hintInfo.isRangeStartLine(tt.line)
			assert.Equal(t, tt.expected, result, "isRangeStartLine(%d) should be %v", tt.line, tt.expected)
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
			result := tc.hint.isRangeEndLine(tc.line)
			assert.Equal(t, tc.expected, result, "Expected isRangeEndLine(%d) to be %v", tc.line, tc.expected)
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
				startLine:             1,
				startLineColumnOffset: 0,
				endLine:               3,
				endLineColumnOffset:   4,
			},
			line:           2,
			expectedOffset: -1,
		},
		{
			name: "Resolve line, single line",
			hintInfo: hintInfo{
				startLine:             1,
				startLineColumnOffset: 0,
				endLine:               1,
				endLineColumnOffset:   4,
			},
			line:           1,
			expectedOffset: 0,
		},
		{
			name: "Resolve line, start line",
			hintInfo: hintInfo{
				startLine:             1,
				startLineColumnOffset: 0,
				endLine:               3,
				endLineColumnOffset:   4,
			},
			line:           1,
			expectedOffset: 0,
		},
		{
			name: "Resolve line, end line",
			hintInfo: hintInfo{
				startLine:             1,
				startLineColumnOffset: 0,
				endLine:               3,
				endLineColumnOffset:   4,
			},
			line:           3,
			expectedOffset: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ss := &hintInfo{
				startLine:             tt.hintInfo.startLine,
				startLineColumnOffset: tt.hintInfo.startLineColumnOffset,
				endLine:               tt.hintInfo.endLine,
				endLineColumnOffset:   tt.hintInfo.endLineColumnOffset,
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
				drawColumnOffset:    1,
				startDrawLineOffset: 1,
				textDrawLineOffset:  1,
			},
			otherHintInfo: hintInfo{
				startLine:           2,
				endLine:             5,
				drawColumnOffset:    2,
				startDrawLineOffset: 1,
				textDrawLineOffset:  1,
			},
			line:                   3,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		// else if !ss.isResolveLine(line) && other.isResolveLine(line)
		{
			name: "Self not a resolve line; Other resolve line; Self.drawColumnOffset < Other.drawColumnOffset",
			hintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				drawColumnOffset:    1,
				startDrawLineOffset: 1,
				textDrawLineOffset:  1,
			},
			otherHintInfo: hintInfo{
				startLine:           3,
				endLine:             5,
				drawColumnOffset:    2,
				startDrawLineOffset: 1,
				textDrawLineOffset:  1,
			},
			line:                   3,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		{
			name: "Self not a resolve line; Other resolve line, start line; Self.drawColumnOffset > Other.drawColumnOffset",
			hintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				drawColumnOffset:    2,
				startDrawLineOffset: 5,
				textDrawLineOffset:  6,
			},
			otherHintInfo: hintInfo{
				startLine:           2,
				endLine:             5,
				drawColumnOffset:    1,
				startDrawLineOffset: 7,
				textDrawLineOffset:  8,
			},
			line:                   2,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 7,
		},
		{
			name: "Self not a resolve line; Other resolve line, not start line; Self.drawColumnOffset > Other.drawColumnOffset",
			hintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				drawColumnOffset:    2,
				startDrawLineOffset: 5,
				textDrawLineOffset:  6,
			},
			otherHintInfo: hintInfo{
				startLine:           2,
				endLine:             3,
				drawColumnOffset:    1,
				startDrawLineOffset: 7,
				textDrawLineOffset:  8,
			},
			line:                   3,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 8,
		},
		// else if ss.isResolveLine(line) && !other.isResolveLine(line)
		{
			name: "Self resolve line; Other not a resolve line; Self.drawColumnOffset > Other.drawColumnOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				drawColumnOffset:    2,
				startDrawLineOffset: 1,
				textDrawLineOffset:  1,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             5,
				drawColumnOffset:    1,
				startDrawLineOffset: 1,
				textDrawLineOffset:  1,
			},
			line:                   3,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		{
			name: "Self resolve line, start line; Other not a resolve line; Self.drawColumnOffset < Other.drawColumnOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				drawColumnOffset:    1,
				startDrawLineOffset: 5,
				textDrawLineOffset:  6,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             5,
				drawColumnOffset:    2,
				startDrawLineOffset: 7,
				textDrawLineOffset:  8,
			},
			line:                   2,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 5,
		},
		{
			name: "Self resolve line, not start line; Other not a resolve line; Self.drawColumnOffset < Other.drawColumnOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				drawColumnOffset:    1,
				startDrawLineOffset: 5,
				textDrawLineOffset:  6,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             5,
				drawColumnOffset:    2,
				startDrawLineOffset: 7,
				textDrawLineOffset:  8,
			},
			line:                   4,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 6,
		},
		// if ss.isResolveLine(line) && other.isResolveLine(line)
		//     else
		{
			name: "Self resolve line, start line; Other resolve line, start line",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				drawColumnOffset:    1,
				startDrawLineOffset: 5,
				textDrawLineOffset:  6,
			},
			otherHintInfo: hintInfo{
				startLine:           2,
				endLine:             5,
				drawColumnOffset:    2,
				startDrawLineOffset: 7,
				textDrawLineOffset:  8,
			},
			line:                   2,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		// if ss.isResolveLine(line) && other.isResolveLine(line)
		// 	   if ss.isRangeEndLine(line) && other.isRangeEndLine(line)
		{
			name: "Self resolve line, end line; Other resolve line, end line; Self.drawColumnOffset < Other.drawColumnOffset && Self.textDrawLineOffset < Other.textDrawLineOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				drawColumnOffset:    1,
				startDrawLineOffset: 5,
				textDrawLineOffset:  6,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				drawColumnOffset:    2,
				startDrawLineOffset: 7,
				textDrawLineOffset:  8,
			},
			line:                   4,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 6,
		},
		{
			name: "Self resolve line, end line; Other resolve line, end line; Self.drawColumnOffset > Other.drawColumnOffset && Self.textDrawLineOffset > Other.textDrawLineOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				drawColumnOffset:    2,
				startDrawLineOffset: 5,
				textDrawLineOffset:  8,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				drawColumnOffset:    1,
				startDrawLineOffset: 7,
				textDrawLineOffset:  6,
			},
			line:                   4,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 6,
		},
		{
			name: "Self resolve line, end line; Other resolve line, end line; Self.drawColumnOffset < Other.drawColumnOffset && Self.textDrawLineOffset > Other.textDrawLineOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				drawColumnOffset:    1,
				startDrawLineOffset: 5,
				textDrawLineOffset:  8,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				drawColumnOffset:    2,
				startDrawLineOffset: 7,
				textDrawLineOffset:  6,
			},
			line:                   4,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		{
			name: "Self resolve line, end line; Other resolve line, end line; Self.drawColumnOffset > Other.drawColumnOffset && Self.textDrawLineOffset < Other.textDrawLineOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				drawColumnOffset:    2,
				startDrawLineOffset: 5,
				textDrawLineOffset:  6,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             4,
				drawColumnOffset:    1,
				startDrawLineOffset: 7,
				textDrawLineOffset:  8,
			},
			line:                   4,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		// if ss.isResolveLine(line) && other.isResolveLine(line)
		//     else if ss.isRangeStartLine(line) && other.isRangeEndLine(line)
		{
			name: "Self resolve line, start line; Other resolve line, end line; Self.startDrawLineOffset > Other.textDrawLineOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				drawColumnOffset:    1,
				startDrawLineOffset: 8,
				textDrawLineOffset:  6,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             2,
				drawColumnOffset:    2,
				startDrawLineOffset: 7,
				textDrawLineOffset:  5,
			},
			line:                   2,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		{
			name: "Self resolve line, start line; Other resolve line, end line; Self.startDrawLineOffset < Other.textDrawLineOffset && Self.drawColumnOffset > Other.drawColumnOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				drawColumnOffset:    2,
				startDrawLineOffset: 5,
				textDrawLineOffset:  6,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             2,
				drawColumnOffset:    1,
				startDrawLineOffset: 7,
				textDrawLineOffset:  8,
			},
			line:                   2,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 8,
		},
		{
			name: "Self resolve line, start line; Other resolve line, end line; Self.startDrawLineOffset < Other.textDrawLineOffset && Self.drawColumnOffset < Other.drawColumnOffset",
			hintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				drawColumnOffset:    1,
				startDrawLineOffset: 5,
				textDrawLineOffset:  6,
			},
			otherHintInfo: hintInfo{
				startLine:           1,
				endLine:             2,
				drawColumnOffset:    2,
				startDrawLineOffset: 7,
				textDrawLineOffset:  8,
			},
			line:                   2,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 5,
		},
		// if ss.isResolveLine(line) && other.isResolveLine(line)
		//     else if ss.isRangeEndLine(line) && other.isRangeStartLine(line)
		{
			name: "Self resolve line, end line; Other resolve line, start line; Self.textDrawLineOffset < Other.startDrawLineOffset",
			hintInfo: hintInfo{
				startLine:           1,
				endLine:             2,
				drawColumnOffset:    1,
				startDrawLineOffset: 5,
				textDrawLineOffset:  6,
			},
			otherHintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				drawColumnOffset:    2,
				startDrawLineOffset: 7,
				textDrawLineOffset:  8,
			},
			line:                   2,
			expectedColumnOffset:   -1,
			expectedDrawLineOffset: -1,
		},
		{
			name: "Self resolve line, end line; Other resolve line, start line; Self.textDrawLineOffset > Other.startDrawLineOffset && Self.drawColumnOffset > Other.drawColumnOffset",
			hintInfo: hintInfo{
				startLine:           1,
				endLine:             2,
				drawColumnOffset:    2,
				startDrawLineOffset: 5,
				textDrawLineOffset:  7,
			},
			otherHintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				drawColumnOffset:    1,
				startDrawLineOffset: 6,
				textDrawLineOffset:  8,
			},
			line:                   2,
			expectedColumnOffset:   2,
			expectedDrawLineOffset: 6,
		},
		{
			name: "Self resolve line, end line; Other resolve line, start line; Self.textDrawLineOffset > Other.startDrawLineOffset && Self.drawColumnOffset < Other.drawColumnOffset",
			hintInfo: hintInfo{
				startLine:           1,
				endLine:             2,
				drawColumnOffset:    1,
				startDrawLineOffset: 5,
				textDrawLineOffset:  7,
			},
			otherHintInfo: hintInfo{
				startLine:           2,
				endLine:             4,
				drawColumnOffset:    2,
				startDrawLineOffset: 6,
				textDrawLineOffset:  8,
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
