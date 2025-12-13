package diagnostic_test

import (
	"strings"
	"testing"

	"github.com/mogud/lin/lib/compiler/diagnostic"
	"github.com/stretchr/testify/assert"
)

// Test comprehensive rendering scenarios to increase coverage

func TestDiagnosticRenderer_RangeHints(t *testing.T) {
	source := diagnostic.NewMemorySource(5)
	source.AddLine(diagnostic.LineStatusCode, "line 1")
	source.AddLine(diagnostic.LineStatusCode, "line 2")
	source.AddLine(diagnostic.LineStatusCode, "line 3")
	source.AddLine(diagnostic.LineStatusCode, "line 4")
	source.AddLine(diagnostic.LineStatusCode, "line 5")

	// Test range hint spanning multiple lines
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: source.GetLocation(1, 1, 20), // spans from line 1 to line 2
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"Range error message"},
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
	assert.Contains(t, buf.String(), "error")
}

func TestDiagnosticRenderer_MultipleMessages(t *testing.T) {
	source := diagnostic.NewMemorySource(3)
	source.AddLine(diagnostic.LineStatusCode, "line 1")
	source.AddLine(diagnostic.LineStatusCode, "line 2")
	source.AddLine(diagnostic.LineStatusCode, "line 3")

	// Test hint with multiple messages (to test text line rendering)
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelWarning,
				Location: source.GetLocation(1, 1, 5),
				Messages: []*diagnostic.LevelMessage{
					{
						Level: diagnostic.LevelNote,
						Texts: []string{"First message line 1", "First message line 2"},
					},
					{
						Level: diagnostic.LevelHelp,
						Texts: []string{"Second message line 1", "Second message line 2", "Second message line 3"},
					},
					{
						Texts: []string{"Third message"},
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
	assert.Contains(t, output, "warning")
	assert.Contains(t, output, "First message")
	assert.Contains(t, output, "Second message")
}

func TestDiagnosticRenderer_MultipleHintsOnSameLine(t *testing.T) {
	source := diagnostic.NewMemorySource(3)
	source.AddLine(diagnostic.LineStatusCode, "line 1 with some text")
	source.AddLine(diagnostic.LineStatusCode, "line 2")
	source.AddLine(diagnostic.LineStatusCode, "line 3")

	// Test multiple hints on the same line (to test wire column rendering)
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: source.GetLocation(1, 1, 4), // "line"
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"Error on 'line'"},
					},
				},
			},
			{
				Level:    diagnostic.LevelWarning,
				Location: source.GetLocation(1, 6, 4), // "with"
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"Warning on 'with'"},
					},
				},
			},
			{
				Level:    diagnostic.LevelNote,
				Location: source.GetLocation(1, 11, 4), // "some"
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"Note on 'some'"},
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
	assert.Contains(t, output, "error")
	assert.Contains(t, output, "warning")
	assert.Contains(t, output, "note")
}

func TestDiagnosticRenderer_RangeHintWithMessages(t *testing.T) {
	source := diagnostic.NewMemorySource(5)
	source.AddLine(diagnostic.LineStatusCode, "line 1")
	source.AddLine(diagnostic.LineStatusCode, "line 2")
	source.AddLine(diagnostic.LineStatusCode, "line 3")
	source.AddLine(diagnostic.LineStatusCode, "line 4")
	source.AddLine(diagnostic.LineStatusCode, "line 5")

	// Test range hint with messages (to test range rendering with text)
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: source.GetLocation(1, 1, 15), // spans lines 1-2
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"Range error", "More details"},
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
}

func TestDiagnosticRenderer_OverlappingHints(t *testing.T) {
	source := diagnostic.NewMemorySource(5)
	source.AddLine(diagnostic.LineStatusCode, "line 1")
	source.AddLine(diagnostic.LineStatusCode, "line 2")
	source.AddLine(diagnostic.LineStatusCode, "line 3")
	source.AddLine(diagnostic.LineStatusCode, "line 4")
	source.AddLine(diagnostic.LineStatusCode, "line 5")

	// Test overlapping hints (to test cross position logic)
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: source.GetLocation(1, 1, 10), // lines 1-2
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"First hint"},
					},
				},
			},
			{
				Level:    diagnostic.LevelWarning,
				Location: source.GetLocation(2, 1, 10), // lines 2-3
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"Second hint"},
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
}

func TestDiagnosticRenderer_EmptyHints(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")

	// Test diagnostic with no hints
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints:  []*diagnostic.Hint{},
		Blocks: []*diagnostic.Block{
			{
				Message: &diagnostic.LevelMessage{
					Level: diagnostic.LevelHelp,
					Texts: []string{"Help message without hints"},
				},
			},
		},
	}

	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)
	group := diagnostic.NewDiagnosticGroup(diag)
	err := group.Report(device)
	assert.NoError(t, err)
}

func TestDiagnosticRenderer_BlockWithMultipleTexts(t *testing.T) {
	source := diagnostic.NewMemorySource(2)
	source.AddLine(diagnostic.LineStatusCode, "line 1")
	source.AddLine(diagnostic.LineStatusCode, "line 2")

	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: source.GetLocation(1, 1, 1),
			},
		},
		Blocks: []*diagnostic.Block{
			{
				Message: &diagnostic.LevelMessage{
					Level: diagnostic.LevelHelp,
					Texts: []string{
						"First help line",
						"Second help line",
						"Third help line",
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
	assert.Contains(t, output, "First help line")
	assert.Contains(t, output, "Second help line")
}

func TestDiagnosticRenderer_FoldLines(t *testing.T) {
	source := diagnostic.NewMemorySource(10)
	for i := 1; i <= 10; i++ {
		source.AddLine(diagnostic.LineStatusCode, "line")
	}

	// Test with hints that are far apart (to trigger fold lines)
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: source.GetLocation(1, 1, 1),
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"Error at start"},
					},
				},
			},
			{
				Level:    diagnostic.LevelWarning,
				Location: source.GetLocation(10, 1, 1),
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"Warning at end"},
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
}

func TestDiagnosticRenderer_ComplexScenario(t *testing.T) {
	source := diagnostic.NewMemorySource(10)
	for i := 1; i <= 10; i++ {
		source.AddLine(diagnostic.LineStatusCode, "line")
	}

	blockSource := diagnostic.NewMemorySource(5)
	for i := 1; i <= 5; i++ {
		blockSource.AddLine(diagnostic.LineStatusCode, "block line")
	}

	// Complex scenario with multiple hints, blocks, and messages
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: source.GetLocation(1, 1, 5),
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"Error message 1", "Error message 2"},
					},
					{
						Level: diagnostic.LevelNote,
						Texts: []string{"Note message"},
					},
				},
			},
			{
				Level:    diagnostic.LevelWarning,
				Location: source.GetLocation(3, 1, 10), // range hint
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"Warning message"},
					},
				},
			},
		},
		Blocks: []*diagnostic.Block{
			{
				Source: blockSource,
				Message: &diagnostic.LevelMessage{
					Level: diagnostic.LevelHelp,
					Texts: []string{"Help block message 1", "Help block message 2"},
				},
				Hints: []*diagnostic.Hint{
					{
						Level:    diagnostic.LevelNote,
						Location: blockSource.GetLocation(2, 1, 5),
						Messages: []*diagnostic.LevelMessage{
							{
								Texts: []string{"Block hint message"},
							},
						},
					},
				},
			},
			{
				Source: nil, // fallback to main source
				Message: &diagnostic.LevelMessage{
					Level: diagnostic.LevelNote,
					Texts: []string{"Note block"},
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
	assert.Contains(t, output, "error")
	assert.Contains(t, output, "warning")
	assert.Contains(t, output, "help")
}

func TestDiagnosticRenderer_MessageLevelFallback(t *testing.T) {
	source := diagnostic.NewMemorySource(2)
	source.AddLine(diagnostic.LineStatusCode, "line 1")
	source.AddLine(diagnostic.LineStatusCode, "line 2")

	// Test message with LevelNone falls back to hint level
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: source.GetLocation(1, 1, 1),
				Messages: []*diagnostic.LevelMessage{
					{
						Level: diagnostic.LevelNone, // should use hint's level
						Texts: []string{"Message without level"},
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
}

func TestDiagnosticRenderer_PrimaryHint(t *testing.T) {
	source := diagnostic.NewMemorySource(3)
	source.AddLine(diagnostic.LineStatusCode, "line 1")
	source.AddLine(diagnostic.LineStatusCode, "line 2")
	source.AddLine(diagnostic.LineStatusCode, "line 3")

	// Test with primary and secondary hints
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: source.GetLocation(1, 1, 1),
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"Primary hint"},
					},
				},
			},
			{
				Level:    diagnostic.LevelWarning,
				Location: source.GetLocation(2, 1, 1),
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"Secondary hint"},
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
}

