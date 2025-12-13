package diagnostic_test

import (
	"testing"

	"github.com/mogud/lin/lib/compiler/diagnostic"

	"github.com/stretchr/testify/assert"
)

func TestLevelString(t *testing.T) {
	tests := []struct {
		level  diagnostic.Level
		expect string
	}{
		{diagnostic.LevelNone, ""},
		{diagnostic.LevelError, "error"},
		{diagnostic.LevelWarning, "warning"},
		{diagnostic.LevelNote, "note"},
		{diagnostic.LevelHelp, "help"},
	}

	for _, test := range tests {
		assert.Equal(t, test.expect, test.level.String(), "Level.String() should return the correct string representation")
	}
}

func TestBlock_GetSource(t *testing.T) {
	source1 := diagnostic.NewMemorySource(1)
	source1.AddLine(diagnostic.LineStatusCode, "source 1")
	source2 := diagnostic.NewMemorySource(1)
	source2.AddLine(diagnostic.LineStatusCode, "source 2")

	t.Run("block has source", func(t *testing.T) {
		block := &diagnostic.Block{
			Source: source1,
		}
		result := block.GetSource(source2)
		assert.Equal(t, source1, result)
	})

	t.Run("block source is nil, uses default", func(t *testing.T) {
		block := &diagnostic.Block{
			Source: nil,
		}
		result := block.GetSource(source2)
		assert.Equal(t, source2, result)
	})
}
