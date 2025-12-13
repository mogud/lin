package diagnostic_test

import (
	"github.com/mogud/lin/lib/compiler/common"
	"github.com/mogud/lin/lib/compiler/diagnostic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMemorySource_GetPath(t *testing.T) {
	ss := diagnostic.NewMemorySource(2)
	ss.AddLine(diagnostic.LineStatusCode, "line 1")
	ss.AddLine(diagnostic.LineStatusCode, "line 2")
	assert.Equal(t, "", ss.GetPath())
}

func TestMemorySource_GetLocationByOffset(t *testing.T) {
	ss := diagnostic.NewMemorySource(2)
	ss.AddLine(diagnostic.LineStatusCode, "line 1")
	ss.AddLine(diagnostic.LineStatusCode, "line 2")

	// Test a valid offset
	loc := ss.GetLocationByOffset(6, 1)
	require.NotNil(t, loc)
	assert.Equal(t, 1, loc.Line)
	assert.Equal(t, 7, loc.Column)

	loc = ss.GetLocationByOffset(7, 1)
	require.NotNil(t, loc)
	assert.Equal(t, 2, loc.Line)
	assert.Equal(t, 1, loc.Column)

	// Test an invalid offset
	loc = ss.GetLocationByOffset(99, 1)
	assert.Nil(t, loc)
}

func TestMemorySource_GetLocation(t *testing.T) {
	ss := diagnostic.NewMemorySource(2)
	ss.AddLine(diagnostic.LineStatusCode, "line 1")
	ss.AddLine(diagnostic.LineStatusCode, "line 2")

	// Test a valid line and column
	loc := ss.GetLocation(2, 1, 5)
	require.NotNil(t, loc)
	assert.Equal(t, &common.Location{Offset: 7, Length: 5, Line: 2, Column: 1}, loc)

	// Test an invalid line
	loc = ss.GetLocation(99, 1, 5)
	assert.Nil(t, loc)
}

func TestMemorySource_GetLine(t *testing.T) {
	ss := diagnostic.NewMemorySource(2)
	ss.AddLine(diagnostic.LineStatusCode, "line 1")
	ss.AddLine(diagnostic.LineStatusCode, "line 2")

	// Test a valid line
	line := ss.GetLine(2)
	require.NotNil(t, line)
	assert.Equal(t, &diagnostic.Line{Line: 2, Offset: 7, UnicodeLength: 7, Text: "line 2", LineStatus: diagnostic.LineStatusCode}, line)

	// Test an invalid line
	line = ss.GetLine(99)
	assert.Nil(t, line)
}

func TestMemorySource_GetFirstLineFrom(t *testing.T) {
	ss := diagnostic.NewMemorySource(2)
	ss.AddLine(diagnostic.LineStatusCode, "line 1")
	ss.AddLine(diagnostic.LineStatusCode, "line 2")

	// Test a valid location
	loc := &common.Location{Offset: 6, Length: 1}
	firstLine := ss.GetFirstLineFrom(loc)
	require.NotNil(t, firstLine)
	assert.Equal(t, 1, firstLine.Line)
	assert.Equal(t, 0, firstLine.Offset)
	assert.Equal(t, "line 1", firstLine.Text)

	loc = &common.Location{Offset: 7, Length: 1}
	firstLine = ss.GetFirstLineFrom(loc)
	require.NotNil(t, firstLine)
	assert.Equal(t, 2, firstLine.Line)
	assert.Equal(t, 7, firstLine.Offset)
	assert.Equal(t, "line 2", firstLine.Text)

	// Test an invalid location
	loc = &common.Location{Offset: 99, Length: 1}
	firstLine = ss.GetFirstLineFrom(loc)
	assert.Nil(t, firstLine)
}

func TestMemorySource_GetAllLines(t *testing.T) {
	ss := diagnostic.NewMemorySource(2)
	ss.AddLine(diagnostic.LineStatusCode, "line 1")
	ss.AddLine(diagnostic.LineStatusCode, "line 2")
	expectedLines := []*diagnostic.Line{
		{Line: 1, Offset: 0, LeadingSpaceCount: 0, Text: "line 1", UnicodeLength: 7, LineStatus: diagnostic.LineStatusCode},
		{Line: 2, Offset: 7, LeadingSpaceCount: 0, Text: "line 2", UnicodeLength: 7, LineStatus: diagnostic.LineStatusCode},
	}

	for idx, line := range ss.GetAllLines() {
		assert.Equal(t, expectedLines[idx], line)
	}
}

