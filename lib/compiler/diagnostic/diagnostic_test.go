package diagnostic_test

import (
	"strings"
	"testing"

	"github.com/mogud/lin/lib/compiler/diagnostic"
	"github.com/stretchr/testify/assert"
)

func TestDiagnostic_Validate(t *testing.T) {
	t.Run("valid diagnostic", func(t *testing.T) {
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
		assert.NoError(t, diag.Validate())
	})

	t.Run("nil source", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: nil,
		}
		assert.Equal(t, diagnostic.ErrNilSource, diag.Validate())
	})

	t.Run("nil location in hint", func(t *testing.T) {
		source := diagnostic.NewMemorySource(1)
		source.AddLine(diagnostic.LineStatusCode, "test")
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{
					Level:    diagnostic.LevelError,
					Location: nil,
				},
			},
		}
		assert.Equal(t, diagnostic.ErrInvalidLocation, diag.Validate())
	})

	t.Run("nil hint in slice", func(t *testing.T) {
		source := diagnostic.NewMemorySource(1)
		source.AddLine(diagnostic.LineStatusCode, "test")
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				nil,
				{
					Level:    diagnostic.LevelError,
					Location: source.GetLocation(1, 1, 1),
				},
			},
		}
		assert.NoError(t, diag.Validate()) // nil hints are skipped
	})
}

func TestDiagnostic_GetMinLine(t *testing.T) {
	source := diagnostic.NewMemorySource(3)
	source.AddLine(diagnostic.LineStatusCode, "line 1")
	source.AddLine(diagnostic.LineStatusCode, "line 2")
	source.AddLine(diagnostic.LineStatusCode, "line 3")

	t.Run("no hints", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints:  []*diagnostic.Hint{},
		}
		assert.Equal(t, -1, diag.GetMinLine())
	})

	t.Run("single hint", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{Location: source.GetLocation(2, 1, 1)},
			},
		}
		assert.Equal(t, 2, diag.GetMinLine())
	})

	t.Run("multiple hints", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{Location: source.GetLocation(3, 1, 1)},
				{Location: source.GetLocation(1, 1, 1)},
				{Location: source.GetLocation(2, 1, 1)},
			},
		}
		assert.Equal(t, 1, diag.GetMinLine())
	})

	t.Run("with nil hints", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{Location: source.GetLocation(3, 1, 1)},
				nil,
				{Location: source.GetLocation(1, 1, 1)},
			},
		}
		assert.Equal(t, 1, diag.GetMinLine())
	})
}

func TestDiagnostic_GetMaxLine(t *testing.T) {
	source := diagnostic.NewMemorySource(3)
	source.AddLine(diagnostic.LineStatusCode, "line 1")
	source.AddLine(diagnostic.LineStatusCode, "line 2")
	source.AddLine(diagnostic.LineStatusCode, "line 3")

	t.Run("no hints", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints:  []*diagnostic.Hint{},
		}
		assert.Equal(t, -1, diag.GetMaxLine())
	})

	t.Run("single hint", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{Location: source.GetLocation(2, 1, 5)},
			},
		}
		assert.Equal(t, 2, diag.GetMaxLine())
	})

	t.Run("multiple hints with length", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{Location: source.GetLocation(1, 1, 10)}, // spans to line 2
				{Location: source.GetLocation(2, 1, 5)},
			},
		}
		// The first hint spans multiple lines, so max should be 2
		assert.Equal(t, 2, diag.GetMaxLine())
	})
}

func TestDiagnostic_GetMinColumn(t *testing.T) {
	source := diagnostic.NewMemorySource(2)
	source.AddLine(diagnostic.LineStatusCode, "line 1")
	source.AddLine(diagnostic.LineStatusCode, "line 2")

	t.Run("no hints", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints:  []*diagnostic.Hint{},
		}
		assert.Equal(t, -1, diag.GetMinColumn())
	})

	t.Run("single hint", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{Location: source.GetLocation(1, 3, 1)},
			},
		}
		assert.Equal(t, 3, diag.GetMinColumn())
	})

	t.Run("multiple hints", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{Location: source.GetLocation(1, 5, 1)},
				{Location: source.GetLocation(1, 2, 1)},
				{Location: source.GetLocation(1, 7, 1)},
			},
		}
		assert.Equal(t, 2, diag.GetMinColumn())
	})
}

func TestDiagnostic_GetPrimaryLevel(t *testing.T) {
	t.Run("no hints", func(t *testing.T) {
		source := diagnostic.NewMemorySource(1)
		source.AddLine(diagnostic.LineStatusCode, "test")
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints:  []*diagnostic.Hint{},
		}
		assert.Equal(t, diagnostic.LevelNone, diag.GetPrimaryLevel())
	})

	t.Run("with hint", func(t *testing.T) {
		source := diagnostic.NewMemorySource(1)
		source.AddLine(diagnostic.LineStatusCode, "test")
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{Level: diagnostic.LevelError},
			},
		}
		assert.Equal(t, diagnostic.LevelError, diag.GetPrimaryLevel())
	})

	t.Run("nil first hint", func(t *testing.T) {
		source := diagnostic.NewMemorySource(1)
		source.AddLine(diagnostic.LineStatusCode, "test")
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				nil,
				{Level: diagnostic.LevelWarning},
			},
		}
		assert.Equal(t, diagnostic.LevelNone, diag.GetPrimaryLevel())
	})
}

func TestDiagnostic_GetAllLevels(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")

	t.Run("no hints", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints:  []*diagnostic.Hint{},
		}
		levels := diag.GetAllLevels()
		assert.Empty(t, levels)
	})

	t.Run("single level", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{Level: diagnostic.LevelError},
				{Level: diagnostic.LevelError},
			},
		}
		levels := diag.GetAllLevels()
		assert.Len(t, levels, 1)
		assert.Contains(t, levels, diagnostic.LevelError)
	})

	t.Run("multiple levels", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{Level: diagnostic.LevelError},
				{Level: diagnostic.LevelWarning},
				{Level: diagnostic.LevelNote},
				{Level: diagnostic.LevelError}, // duplicate
			},
		}
		levels := diag.GetAllLevels()
		assert.Len(t, levels, 3)
		assert.Contains(t, levels, diagnostic.LevelError)
		assert.Contains(t, levels, diagnostic.LevelWarning)
		assert.Contains(t, levels, diagnostic.LevelNote)
	})

	t.Run("with nil hints", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				nil,
				{Level: diagnostic.LevelError},
			},
		}
		levels := diag.GetAllLevels()
		assert.Len(t, levels, 1)
		assert.Contains(t, levels, diagnostic.LevelError)
	})
}

func TestDiagnostic_GetLine(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(1, 2, 1)},
		},
	}
	assert.Equal(t, 1, diag.GetLine())
}

func TestDiagnostic_GetColumn(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(1, 3, 1)},
		},
	}
	assert.Equal(t, 3, diag.GetColumn())
}

func TestDiagnostic_GetLevel(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Level: diagnostic.LevelWarning},
		},
	}
	assert.Equal(t, diagnostic.LevelWarning, diag.GetLevel())
}

func TestDiagnostic_CalculateLineNumberWidth(t *testing.T) {
	source := diagnostic.NewMemorySource(10)
	for i := 1; i <= 10; i++ {
		source.AddLine(diagnostic.LineStatusCode, "line")
	}

	t.Run("no blocks", func(t *testing.T) {
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{Location: source.GetLocation(5, 1, 1)},
			},
		}
		width := diag.CalculateLineNumberWidth()
		assert.GreaterOrEqual(t, width, 1)
	})

	t.Run("with blocks", func(t *testing.T) {
		blockSource := diagnostic.NewMemorySource(100)
		for i := 1; i <= 100; i++ {
			blockSource.AddLine(diagnostic.LineStatusCode, "line")
		}
		diag := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{Location: source.GetLocation(5, 1, 1)},
			},
			Blocks: []*diagnostic.Block{
				{
					Source: blockSource,
					Hints: []*diagnostic.Hint{
						{Location: blockSource.GetLocation(100, 1, 1)},
					},
				},
			},
		}
		width := diag.CalculateLineNumberWidth()
		assert.GreaterOrEqual(t, width, 3) // 100 needs 3 digits
	})
}

func TestDiagnostic_Report(t *testing.T) {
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

	t.Run("nil device", func(t *testing.T) {
		err := diag.Report(nil)
		assert.Equal(t, diagnostic.ErrNilRenderDevice, err)
	})

	t.Run("valid device", func(t *testing.T) {
		var buf strings.Builder
		device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)
		err := diag.Report(device)
		assert.NoError(t, err)
		assert.Contains(t, buf.String(), "error")
	})
}

