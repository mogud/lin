package diagnostic_test

import (
	"strings"
	"testing"

	"github.com/mogud/lin/lib/compiler/diagnostic"
	"github.com/stretchr/testify/assert"
)

func TestNewDiagnosticRenderer(t *testing.T) {
	renderer := diagnostic.NewDiagnosticRenderer()
	assert.NotNil(t, renderer)
}

func TestDiagnosticRenderer_RenderDiagnostic(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: source.GetLocation(1, 1, 1),
			},
		},
	}

	t.Run("nil diagnostic", func(t *testing.T) {
		renderer := diagnostic.NewDiagnosticRenderer()
		group := diagnostic.NewRenderDiagnosticGroup(3)
		err := renderer.RenderDiagnostic(nil, group, 3)
		assert.Equal(t, diagnostic.ErrNilDiagnostic, err)
	})

	t.Run("invalid diagnostic", func(t *testing.T) {
		renderer := diagnostic.NewDiagnosticRenderer()
		group := diagnostic.NewRenderDiagnosticGroup(3)
		invalidDiag := &diagnostic.Diagnostic{
			Source: nil, // invalid: nil source
		}
		err := renderer.RenderDiagnostic(invalidDiag, group, 3)
		assert.Equal(t, diagnostic.ErrNilSource, err)
	})

	t.Run("valid diagnostic", func(t *testing.T) {
		renderer := diagnostic.NewDiagnosticRenderer()
		group := diagnostic.NewRenderDiagnosticGroup(3)
		err := renderer.RenderDiagnostic(diag, group, 3)
		assert.NoError(t, err)
		// Verify that rendering succeeded by checking that the group was modified
		// (we can't directly access internal state, but no error means success)
	})

	t.Run("diagnostic with blocks", func(t *testing.T) {
		blockSource := diagnostic.NewMemorySource(1)
		blockSource.AddLine(diagnostic.LineStatusCode, "block line")
		diagWithBlocks := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{
					Level:    diagnostic.LevelError,
					Location: source.GetLocation(1, 1, 1),
				},
			},
			Blocks: []*diagnostic.Block{
				{
					Source: blockSource,
					Message: &diagnostic.LevelMessage{
						Level: diagnostic.LevelHelp,
						Texts: []string{"Help message"},
					},
					Hints: []*diagnostic.Hint{
						{
							Location: blockSource.GetLocation(1, 1, 1),
						},
					},
				},
			},
		}
		renderer := diagnostic.NewDiagnosticRenderer()
		group := diagnostic.NewRenderDiagnosticGroup(3)
		err := renderer.RenderDiagnostic(diagWithBlocks, group, 3)
		assert.NoError(t, err)
	})

	t.Run("diagnostic with block using fallback source", func(t *testing.T) {
		diagWithFallback := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{
					Level:    diagnostic.LevelError,
					Location: source.GetLocation(1, 1, 1),
				},
			},
			Blocks: []*diagnostic.Block{
				{
					Source: nil, // will fallback to diag.Source
					Message: &diagnostic.LevelMessage{
						Level: diagnostic.LevelNote,
						Texts: []string{"Note message"},
					},
					Hints: []*diagnostic.Hint{
						{
							Location: source.GetLocation(1, 1, 1),
						},
					},
				},
			},
		}
		renderer := diagnostic.NewDiagnosticRenderer()
		group := diagnostic.NewRenderDiagnosticGroup(3)
		err := renderer.RenderDiagnostic(diagWithFallback, group, 3)
		assert.NoError(t, err)
	})
}

func TestDiagnosticRenderer_Integration(t *testing.T) {
	source := diagnostic.NewMemorySource(3)
	source.AddLine(diagnostic.LineStatusCode, "line 1")
	source.AddLine(diagnostic.LineStatusCode, "line 2")
	source.AddLine(diagnostic.LineStatusCode, "line 3")

	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{
				Level:    diagnostic.LevelError,
				Location: source.GetLocation(1, 1, 3),
				Messages: []*diagnostic.LevelMessage{
					{
						Texts: []string{"Error message"},
					},
				},
			},
			{
				Level:    diagnostic.LevelWarning,
				Location: source.GetLocation(2, 1, 3),
				Messages: []*diagnostic.LevelMessage{
					{
						Level: diagnostic.LevelNote,
						Texts: []string{"Note message"},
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
	assert.Contains(t, output, "Error message")
}

