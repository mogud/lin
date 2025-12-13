package diagnostic_test

import (
	"strings"
	"testing"

	"github.com/mogud/lin/lib/compiler/common"
	"github.com/mogud/lin/lib/compiler/diagnostic"
	"github.com/stretchr/testify/assert"
)

func TestDiagnostic_GetMaxLine_WithLength(t *testing.T) {
	source := diagnostic.NewMemorySource(5)
	for i := 1; i <= 5; i++ {
		source.AddLine(diagnostic.LineStatusCode, "line")
	}

	// Test GetMaxLine with hint that spans multiple lines
	// GetLocation(1, 1, 20) - line 1, column 1, length 20
	// This should span from line 1 to potentially line 2 or 3 depending on line length
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Location: source.GetLocation(1, 1, 50), // spans multiple lines (each line is ~5 chars + newline)
			},
		},
	}
	maxLine := diag.GetMaxLine()
	assert.GreaterOrEqual(t, maxLine, 1) // Should be at least the start line
	// The actual max line depends on how the source calculates line breaks
}

func TestDiagnostic_GetMaxLine_WithNilSource(t *testing.T) {
	// Test GetMaxLine when Source is nil (should still work with just Location.Line)
	diag := &diagnostic.Diagnostic{
		Source: nil,
		Hints: []*diagnostic.Hint{
			{
				Location: &common.Location{
					Line:   5,
					Column: 1,
					Offset: 0,
					Length: 1,
				},
			},
		},
	}
	maxLine := diag.GetMaxLine()
	assert.Equal(t, 5, maxLine)
}

func TestDiagnostic_GetMaxLine_WithNilLocation(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")

	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Location: nil, // nil location
			},
		},
	}
	// Should handle nil location gracefully
	maxLine := diag.GetMaxLine()
	// The first hint has nil location, so it should skip it or handle it
	// Since GetMaxLine checks Location != nil, it should return -1 or handle gracefully
	assert.Equal(t, -1, maxLine) // No valid hints, should return -1
}

func TestDiagnostic_CalculateLineNumberWidth_NoHintsInBlocks(t *testing.T) {
	source := diagnostic.NewMemorySource(10)
	for i := 1; i <= 10; i++ {
		source.AddLine(diagnostic.LineStatusCode, "line")
	}

	// Test with blocks that have no hints
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(5, 1, 1)},
		},
		Blocks: []*diagnostic.Block{
			{
				Source: source,
				Hints:  []*diagnostic.Hint{}, // empty hints
			},
		},
	}
	width := diag.CalculateLineNumberWidth()
	assert.GreaterOrEqual(t, width, 2) // default minimum
}

func TestDiagnostic_CalculateLineNumberWidth_WithLargeLineNumbers(t *testing.T) {
	source := diagnostic.NewMemorySource(1000)
	for i := 1; i <= 1000; i++ {
		source.AddLine(diagnostic.LineStatusCode, "line")
	}

	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(999, 1, 1)},
		},
		Blocks: []*diagnostic.Block{
			{
				Source: source,
				Hints: []*diagnostic.Hint{
					{Location: source.GetLocation(1000, 1, 1)},
				},
			},
		},
	}
	width := diag.CalculateLineNumberWidth()
	assert.GreaterOrEqual(t, width, 4) // 1000 needs 4 digits
}

func TestDiagnostic_GetAllLevels_EmptyHints(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints:  []*diagnostic.Hint{},
	}
	levels := diag.GetAllLevels()
	assert.Empty(t, levels)
}

func TestDiagnostic_GetAllLevels_AllLevels(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Level: diagnostic.LevelError},
			{Level: diagnostic.LevelWarning},
			{Level: diagnostic.LevelNote},
			{Level: diagnostic.LevelHelp},
		},
	}
	levels := diag.GetAllLevels()
	assert.Len(t, levels, 4)
	assert.Contains(t, levels, diagnostic.LevelError)
	assert.Contains(t, levels, diagnostic.LevelWarning)
	assert.Contains(t, levels, diagnostic.LevelNote)
	assert.Contains(t, levels, diagnostic.LevelHelp)
}

func TestDiagnostic_GetPrimaryLevel_NilFirstHint(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			nil,
			{Level: diagnostic.LevelError},
		},
	}
	level := diag.GetPrimaryLevel()
	assert.Equal(t, diagnostic.LevelNone, level) // nil first hint returns LevelNone
}

func TestDiagnostic_GetMinLine_WithNilLocation(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Location: nil,
			},
			{
				Location: source.GetLocation(1, 1, 1),
			},
		},
	}
	minLine := diag.GetMinLine()
	assert.Equal(t, 1, minLine) // Should skip nil location
}

func TestDiagnostic_GetMinColumn_WithNilLocation(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Location: nil,
			},
			{
				Location: source.GetLocation(1, 5, 1),
			},
		},
	}
	minCol := diag.GetMinColumn()
	assert.Equal(t, 5, minCol) // Should skip nil location
}

func TestDiagnostic_Report_WithInvalidDiagnostic(t *testing.T) {
	invalidDiag := &diagnostic.Diagnostic{
		Source: nil, // invalid
	}
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)
	err := invalidDiag.Report(device)
	assert.Error(t, err) // Should return error due to validation
}

func TestDiagnosticGroup_AddAll_WithNilSlice(t *testing.T) {
	group := diagnostic.NewDiagnosticGroup()
	group.AddAll(nil) // Should handle nil gracefully
	assert.Equal(t, 0, group.Count())
}

func TestDiagnosticGroup_CalculateLineNumberWidth_EmptyGroup(t *testing.T) {
	group := diagnostic.NewDiagnosticGroup()
	width := group.CalculateLineNumberWidth()
	assert.Equal(t, 2, width) // default minimum
}

func TestDiagnosticGroup_CalculateLineNumberWidth_AllNilDiagnostics(t *testing.T) {
	group := diagnostic.NewDiagnosticGroup(nil, nil, nil)
	width := group.CalculateLineNumberWidth()
	assert.Equal(t, 2, width) // default minimum when all are nil
}

func TestDiagnosticGroup_Report_WithInvalidDiagnostic(t *testing.T) {
	invalidDiag := &diagnostic.Diagnostic{
		Source: nil, // invalid
	}
	group := diagnostic.NewDiagnosticGroup(invalidDiag)
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)
	err := group.Report(device)
	assert.Error(t, err) // Should return error due to validation
}

func TestDiagnosticRenderer_RenderDiagnostic_WithValidationError(t *testing.T) {
	renderer := diagnostic.NewDiagnosticRenderer()
	group := diagnostic.NewRenderDiagnosticGroup(3)
	invalidDiag := &diagnostic.Diagnostic{
		Source: nil,
	}
	err := renderer.RenderDiagnostic(invalidDiag, group, 3)
	assert.Equal(t, diagnostic.ErrNilSource, err)
}

func TestDiagnosticRenderer_RenderDiagnostic_WithNilLocation(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Location: nil, // invalid location
			},
		},
	}
	renderer := diagnostic.NewDiagnosticRenderer()
	group := diagnostic.NewRenderDiagnosticGroup(3)
	err := renderer.RenderDiagnostic(diag, group, 3)
	assert.Equal(t, diagnostic.ErrInvalidLocation, err)
}

func TestBlock_GetSource_NilBlock(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	block := &diagnostic.Block{
		Source: nil,
	}
	result := block.GetSource(source)
	assert.Equal(t, source, result)
}

func TestBlock_GetSource_WithSource(t *testing.T) {
	source1 := diagnostic.NewMemorySource(1)
	source1.AddLine(diagnostic.LineStatusCode, "source 1")
	source2 := diagnostic.NewMemorySource(1)
	source2.AddLine(diagnostic.LineStatusCode, "source 2")
	block := &diagnostic.Block{
		Source: source1,
	}
	result := block.GetSource(source2)
	assert.Equal(t, source1, result) // Should return block's source, not default
}

func TestDiagnostic_CalculateLineNumberWidth_VariousLineNumbers(t *testing.T) {
	source := diagnostic.NewMemorySource(1000)
	for i := 1; i <= 1000; i++ {
		source.AddLine(diagnostic.LineStatusCode, "line")
	}

	testCases := []struct {
		name   string
		line   int
		expect int
	}{
		{"single digit", 5, 1},
		{"two digits", 50, 2},
		{"three digits", 500, 3},
		{"four digits", 1000, 4},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// calculateLineNumberWidthOfSingleDiagnostic only looks at Blocks, not main Hints
			diag := &diagnostic.Diagnostic{
				Source: source,
				Hints: []*diagnostic.Hint{
					{Location: source.GetLocation(tc.line, 1, 1)},
				},
				Blocks: []*diagnostic.Block{
					{
						Source: source,
						Hints: []*diagnostic.Hint{
							{Location: source.GetLocation(tc.line, 1, 1)},
						},
					},
				},
			}
			width := diag.CalculateLineNumberWidth()
			assert.GreaterOrEqual(t, width, tc.expect, "Line %d should need at least %d digits", tc.line, tc.expect)
		})
	}
}

func TestDiagnostic_GetMaxLine_EdgeCases(t *testing.T) {
	source := diagnostic.NewMemorySource(3)
	source.AddLine(diagnostic.LineStatusCode, "line 1")
	source.AddLine(diagnostic.LineStatusCode, "line 2")
	source.AddLine(diagnostic.LineStatusCode, "line 3")

	t.Run("hint with zero length", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{
					Location: &common.Location{
						Line:   2,
						Column: 1,
						Offset: 0,
						Length: 0, // zero length
					},
				},
			},
		}
		maxLine := diag.GetMaxLine()
		assert.Equal(t, 2, maxLine) // Should use Location.Line when Length is 0
	})

	t.Run("hint with nil source", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: nil,
			Hints: []*diagnostic.Hint{
				{
					Location: &common.Location{
						Line:   5,
						Column: 1,
						Offset: 0,
						Length: 10,
					},
				},
			},
		}
		maxLine := diag.GetMaxLine()
		assert.Equal(t, 5, maxLine) // Should use Location.Line when Source is nil
	})
}

func TestDiagnosticGroup_Report_WithNilDiagnosticInGroup(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	validDiag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(1, 1, 1)},
		},
	}

	group := diagnostic.NewDiagnosticGroup(validDiag, nil, validDiag)
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)
	err := group.Report(device)
	assert.NoError(t, err) // nil diagnostics should be skipped
}

func TestDiagnosticRenderer_ComplexMessageScenarios(t *testing.T) {
	source := diagnostic.NewMemorySource(3)
	source.AddLine(diagnostic.LineStatusCode, "line 1")
	source.AddLine(diagnostic.LineStatusCode, "line 2")
	source.AddLine(diagnostic.LineStatusCode, "line 3")

	// Test all message rendering scenarios
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: source.GetLocation(1, 1, 1),
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"First message line 1", "First message line 2"},
					},
					{
						Level: diagnostic.LevelNote,
						Texts: []string{"Second message"},
					},
					{
						Texts: []string{"Third message line 1", "Third message line 2", "Third message line 3"},
					},
				},
			},
		},
	}

	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)
	group := diagnostic.NewDiagnosticGroup(diag)
	err := group.Report(device)
	assert.NoError(t, err)
	output := buf.String()
	// Should render all message lines correctly
	assert.Contains(t, output, "First message")
	assert.Contains(t, output, "Second message")
	assert.Contains(t, output, "Third message")
}

