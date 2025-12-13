package diagnostic_test

import (
	"strings"
	"testing"

	"github.com/mogud/lin/lib/compiler/diagnostic"
	"github.com/stretchr/testify/assert"
)

func TestNewDiagnosticGroup(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag1 := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(1, 1, 1)},
		},
	}

	t.Run("empty group", func(t *testing.T) {
		group := diagnostic.NewDiagnosticGroup()
		assert.NotNil(t, group)
		assert.Equal(t, 0, group.Count())
	})

	t.Run("with diagnostics", func(t *testing.T) {
		group := diagnostic.NewDiagnosticGroup(diag1)
		assert.NotNil(t, group)
		assert.Equal(t, 1, group.Count())
	})
}

func TestDiagnosticGroup_Add(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag1 := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(1, 1, 1)},
		},
	}
	diag2 := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(1, 2, 1)},
		},
	}

	t.Run("add single diagnostic", func(t *testing.T) {
		group := diagnostic.NewDiagnosticGroup()
		group.Add(diag1)
		assert.Equal(t, 1, group.Count())
	})

	t.Run("add nil diagnostic", func(t *testing.T) {
		group := diagnostic.NewDiagnosticGroup()
		group.Add(nil)
		assert.Equal(t, 0, group.Count())
	})

	t.Run("add multiple diagnostics", func(t *testing.T) {
		group := diagnostic.NewDiagnosticGroup()
		group.Add(diag1)
		group.Add(diag2)
		assert.Equal(t, 2, group.Count())
	})
}

func TestDiagnosticGroup_AddAll(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag1 := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(1, 1, 1)},
		},
	}
	diag2 := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(1, 2, 1)},
		},
	}

	t.Run("add all diagnostics", func(t *testing.T) {
		group := diagnostic.NewDiagnosticGroup()
		group.AddAll([]*diagnostic.Diagnostic{diag1, diag2})
		assert.Equal(t, 2, group.Count())
	})

	t.Run("add all with nil", func(t *testing.T) {
		group := diagnostic.NewDiagnosticGroup()
		group.AddAll([]*diagnostic.Diagnostic{diag1, nil, diag2})
		assert.Equal(t, 2, group.Count()) // nil is skipped
	})

	t.Run("add empty slice", func(t *testing.T) {
		group := diagnostic.NewDiagnosticGroup()
		group.AddAll([]*diagnostic.Diagnostic{})
		assert.Equal(t, 0, group.Count())
	})
}

func TestDiagnosticGroup_Count(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag1 := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(1, 1, 1)},
		},
	}

	group := diagnostic.NewDiagnosticGroup()
	assert.Equal(t, 0, group.Count())
	group.Add(diag1)
	assert.Equal(t, 1, group.Count())
}

func TestDiagnosticGroup_At(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag1 := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(1, 1, 1)},
		},
	}
	diag2 := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(1, 2, 1)},
		},
	}

	group := diagnostic.NewDiagnosticGroup(diag1, diag2)

	t.Run("valid index", func(t *testing.T) {
		assert.Equal(t, diag1, group.At(0))
		assert.Equal(t, diag2, group.At(1))
	})

	t.Run("negative index", func(t *testing.T) {
		assert.Nil(t, group.At(-1))
	})

	t.Run("out of bounds", func(t *testing.T) {
		assert.Nil(t, group.At(2))
		assert.Nil(t, group.At(100))
	})
}

func TestDiagnosticGroup_Diagnostics(t *testing.T) {
	source := diagnostic.NewMemorySource(1)
	source.AddLine(diagnostic.LineStatusCode, "test")
	diag1 := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(1, 1, 1)},
		},
	}
	diag2 := &diagnostic.Diagnostic{
		Source: source,
		Hints: []*diagnostic.Hint{
			{Location: source.GetLocation(1, 2, 1)},
		},
	}

	group := diagnostic.NewDiagnosticGroup(diag1, diag2)
	diagnostics := group.Diagnostics()
	assert.Len(t, diagnostics, 2)
	assert.Equal(t, diag1, diagnostics[0])
	assert.Equal(t, diag2, diagnostics[1])
}

func TestDiagnosticGroup_CalculateLineNumberWidth(t *testing.T) {
	source1 := diagnostic.NewMemorySource(10)
	for i := 1; i <= 10; i++ {
		source1.AddLine(diagnostic.LineStatusCode, "line")
	}
	diag1 := &diagnostic.Diagnostic{
		Source: source1,
		Hints: []*diagnostic.Hint{
			{Location: source1.GetLocation(5, 1, 1)},
		},
		Blocks: []*diagnostic.Block{
			{
				Source: source1,
				Hints: []*diagnostic.Hint{
					{Location: source1.GetLocation(10, 1, 1)},
				},
			},
		},
	}

	source2 := diagnostic.NewMemorySource(100)
	for i := 1; i <= 100; i++ {
		source2.AddLine(diagnostic.LineStatusCode, "line")
	}
	diag2 := &diagnostic.Diagnostic{
		Source: source2,
		Hints: []*diagnostic.Hint{
			{Location: source2.GetLocation(50, 1, 1)},
		},
		Blocks: []*diagnostic.Block{
			{
				Source: source2,
				Hints: []*diagnostic.Hint{
					{Location: source2.GetLocation(100, 1, 1)},
				},
			},
		},
	}

	t.Run("single diagnostic", func(t *testing.T) {
		group := diagnostic.NewDiagnosticGroup(diag1)
		width := group.CalculateLineNumberWidth()
		assert.GreaterOrEqual(t, width, 1)
	})

	t.Run("multiple diagnostics", func(t *testing.T) {
		group := diagnostic.NewDiagnosticGroup(diag1, diag2)
		width := group.CalculateLineNumberWidth()
		// diag2 has a block with a hint at line 100, which needs 3 digits
		assert.GreaterOrEqual(t, width, 3)
	})

	t.Run("with nil diagnostic", func(t *testing.T) {
		group := diagnostic.NewDiagnosticGroup(diag1, nil, diag2)
		width := group.CalculateLineNumberWidth()
		assert.GreaterOrEqual(t, width, 3)
	})
}

func TestDiagnosticGroup_Report(t *testing.T) {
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
		group := diagnostic.NewDiagnosticGroup(diag)
		err := group.Report(nil)
		assert.Equal(t, diagnostic.ErrNilRenderDevice, err)
	})

	t.Run("valid device", func(t *testing.T) {
		var buf strings.Builder
		device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)
		group := diagnostic.NewDiagnosticGroup(diag)
		err := group.Report(device)
		assert.NoError(t, err)
		assert.Contains(t, buf.String(), "error")
	})

	t.Run("multiple diagnostics", func(t *testing.T) {
		diag2 := &diagnostic.Diagnostic{
			Source: source,
			Hints: []*diagnostic.Hint{
				{
					Level:    diagnostic.LevelWarning,
					Location: source.GetLocation(1, 2, 1),
				},
			},
		}
		var buf strings.Builder
		device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)
		group := diagnostic.NewDiagnosticGroup(diag, diag2)
		err := group.Report(device)
		assert.NoError(t, err)
		output := buf.String()
		assert.Contains(t, output, "error")
		assert.Contains(t, output, "warning")
	})

	t.Run("with nil diagnostic", func(t *testing.T) {
		var buf strings.Builder
		device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)
		group := diagnostic.NewDiagnosticGroup(diag, nil)
		err := group.Report(device)
		assert.NoError(t, err) // nil diagnostics are skipped
	})
}
