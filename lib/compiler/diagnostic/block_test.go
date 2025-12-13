package diagnostic_test

import (
	"github.com/mogud/lin/lib/compiler/diagnostic"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLevelString(t *testing.T) {
	tests := []struct {
		level  diagnostic.Level
		expect string
	}{
		{diagnostic.LevelError, "error"},
		{diagnostic.LevelWarning, "warning"},
		{diagnostic.LevelNote, "note"},
		{diagnostic.LevelHelp, "help"},
	}

	for _, test := range tests {
		assert.Equal(t, test.expect, test.level.String(), "Level.String() should return the correct string representation")
	}
}
