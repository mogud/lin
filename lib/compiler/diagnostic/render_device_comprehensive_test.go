package diagnostic_test

import (
	"strings"
	"testing"

	"github.com/mogud/lin/lib/compiler/diagnostic"
	"github.com/stretchr/testify/assert"
)

func TestDefaultRenderDevice_EmptyDiagnostic(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	group.AddRenderDiagnostic(diagnostic.LevelError, 0, "", 1, 1, "Test")

	device.WriteDiagnosticGroup(group)
	output := buf.String()
	assert.Contains(t, output, "error")
	assert.Contains(t, output, "Test")
}

func TestDefaultRenderDevice_WithCodeIndex(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	group.AddRenderDiagnostic(diagnostic.LevelError, 1001, "test.go", 10, 5, "Error with code")

	device.WriteDiagnosticGroup(group)
	output := buf.String()
	assert.Contains(t, output, "[1001]")
	assert.Contains(t, output, "test.go")
	assert.Contains(t, output, "10:5")
}

func TestDefaultRenderDevice_EmptyPath(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	group.AddRenderDiagnostic(diagnostic.LevelError, 0, "", 1, 1, "Test")

	device.WriteDiagnosticGroup(group)
	output := buf.String()
	assert.Contains(t, output, "[Memory]")
}

func TestDefaultRenderDevice_LineStatusModify(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "test.go", 1, 1, "Test")
	diag.AddCodeLine(5, diagnostic.LineStatusCodeModify, "modified line")

	device.WriteDiagnosticGroup(group)
	output := buf.String()
	assert.Contains(t, output, "5")
}

func TestDefaultRenderDevice_LineStatusAdd(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "test.go", 1, 1, "Test")
	diag.AddCodeLine(5, diagnostic.LineStatusCodeAdd, "added line")

	device.WriteDiagnosticGroup(group)
	output := buf.String()
	assert.Contains(t, output, "5")
}

func TestDefaultRenderDevice_BlockHeadMultipleLines(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "test.go", 1, 1, "Test")
	diag.AddBlockHead(true, diagnostic.LevelHelp, "First line")
	diag.AddBlockHead(false, diagnostic.LevelHelp, "Second line")
	diag.AddBlockHead(false, diagnostic.LevelHelp, "Third line")

	device.WriteDiagnosticGroup(group)
	output := buf.String()
	assert.Contains(t, output, "First line")
	assert.Contains(t, output, "Second line")
	assert.Contains(t, output, "Third line")
}

func TestDefaultRenderDevice_FoldLine(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "test.go", 1, 1, "Test")
	diag.AddFoldLine()

	device.WriteDiagnosticGroup(group)
	output := buf.String()
	assert.Contains(t, output, "...")
}

func TestDefaultRenderDevice_GraphLineWithMarks(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "test.go", 1, 1, "Test")
	line := diag.AddGraphLine()
	line.AddWireMark(diagnostic.HintRuneMarkVertical, 5)
	line.AddWireMark(diagnostic.HintRuneMarkHorizontal, 3)
	line.AddCodeMark(diagnostic.HintRuneMarkPrimary, diagnostic.LevelError, 2)

	device.WriteDiagnosticGroup(group)
	// Test passes if no panic occurs
}

func TestDefaultRenderDevice_CodeLineWithMarks(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "test.go", 1, 1, "Test")
	line := diag.AddCodeLine(10, diagnostic.LineStatusCode, "code here")
	line.AddWireMark(diagnostic.HintRuneMarkVertical, 2)
	line.AddCodeMark(diagnostic.HintRuneMarkSecondary, diagnostic.LevelWarning, 1)

	device.WriteDiagnosticGroup(group)
	output := buf.String()
	assert.Contains(t, output, "10")
	assert.Contains(t, output, "code here")
}

func TestDefaultRenderDevice_TextLineRendering(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "test.go", 1, 1, "Test")
	line := diag.AddGraphLine()
	line.SetIsFirstLine(true)
	line.SetTextLevel(diagnostic.LevelHelp)
	line.SetText("Help text message")
	line.AddCodeMark(diagnostic.HintRuneMarkUpRight, diagnostic.LevelNone, 1)
	line.AddCodeMark(diagnostic.HintRuneMarkHorizontal, diagnostic.LevelNone, 1)

	device.WriteDiagnosticGroup(group)
	output := buf.String()
	assert.Contains(t, output, "Help text message")
}

func TestDefaultRenderDevice_AllLevels(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	group.AddRenderDiagnostic(diagnostic.LevelError, 0, "test.go", 1, 1, "Error")
	group.AddRenderDiagnostic(diagnostic.LevelWarning, 0, "test.go", 2, 1, "Warning")
	group.AddRenderDiagnostic(diagnostic.LevelNote, 0, "test.go", 3, 1, "Note")
	group.AddRenderDiagnostic(diagnostic.LevelHelp, 0, "test.go", 4, 1, "Help")

	device.WriteDiagnosticGroup(group)
	output := buf.String()
	assert.Contains(t, output, "error")
	assert.Contains(t, output, "warning")
	assert.Contains(t, output, "note")
	assert.Contains(t, output, "help")
}

func TestDefaultRenderDevice_EmptyLine(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "test.go", 1, 1, "Test")
	diag.AddEmptyLine()
	diag.AddCodeLine(5, diagnostic.LineStatusCode, "code")

	device.WriteDiagnosticGroup(group)
	// Test passes if no panic occurs
}

func TestDefaultRenderDevice_ComplexRendering(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(5)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 1001, "test.go", 10, 5, "Complex error")

	// Add fold line
	diag.AddFoldLine()

	// Add code lines with different statuses
	diag.AddCodeLine(8, diagnostic.LineStatusCodeModify, "modified")
	diag.AddCodeLine(9, diagnostic.LineStatusCode, "normal")
	diag.AddCodeLine(10, diagnostic.LineStatusCodeAdd, "added")

	// Add graph lines with marks
	graphLine1 := diag.AddGraphLine()
	graphLine1.SetIsHorizontalLine(true)
	graphLine1.AddWireMark(diagnostic.HintRuneMarkVertical, 3)
	graphLine1.AddWireMark(diagnostic.HintRuneMarkCross, 1)
	graphLine1.AddCodeMark(diagnostic.HintRuneMarkPrimary, diagnostic.LevelError, 1)

	graphLine2 := diag.AddGraphLine()
	graphLine2.SetIsFirstLine(true)
	graphLine2.SetTextLevel(diagnostic.LevelHelp)
	graphLine2.SetText("Help message")
	graphLine2.AddCodeMark(diagnostic.HintRuneMarkUpRight, diagnostic.LevelNone, 1)

	// Add block head
	diag.AddBlockHead(true, diagnostic.LevelNote, "Note block")
	diag.AddBlockHead(false, diagnostic.LevelNote, "Note block line 2")

	device.WriteDiagnosticGroup(group)
	output := buf.String()
	assert.Contains(t, output, "Complex error")
	assert.Contains(t, output, "[1001]")
	assert.Contains(t, output, "test.go:10:5")
}

func TestDefaultRenderDevice_LineNumberWidth(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	// Test with different line number widths
	group1 := diagnostic.NewRenderDiagnosticGroup(1)
	diag1 := group1.AddRenderDiagnostic(diagnostic.LevelError, 0, "test.go", 1, 1, "Test")
	diag1.AddCodeLine(5, diagnostic.LineStatusCode, "code")
	device.WriteDiagnosticGroup(group1)

	group2 := diagnostic.NewRenderDiagnosticGroup(10)
	diag2 := group2.AddRenderDiagnostic(diagnostic.LevelError, 0, "test.go", 1, 1, "Test")
	diag2.AddCodeLine(12345, diagnostic.LineStatusCode, "code")
	device.WriteDiagnosticGroup(group2)

	// Test passes if no panic occurs
}

func TestDefaultRenderDevice_AllMarkTypes(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "test.go", 1, 1, "Test")
	line := diag.AddGraphLine()

	// Test all mark types
	line.AddWireMark(diagnostic.HintRuneMarkSpace, 1)
	line.AddWireMark(diagnostic.HintRuneMarkVertical, 1)
	line.AddWireMark(diagnostic.HintRuneMarkHorizontal, 1)
	line.AddWireMark(diagnostic.HintRuneMarkCross, 1)
	line.AddWireMark(diagnostic.HintRuneMarkUpRight, 1)
	line.AddWireMark(diagnostic.HintRuneMarkDownRight, 1)
	line.AddWireMark(diagnostic.HintRuneMarkUpLeft, 1)
	line.AddWireMark(diagnostic.HintRuneMarkUpLeftRight, 1)
	line.AddWireMark(diagnostic.HintRuneMarkUpDownRight, 1)

	line.AddCodeMark(diagnostic.HintRuneMarkPrimary, diagnostic.LevelError, 1)
	line.AddCodeMark(diagnostic.HintRuneMarkSecondary, diagnostic.LevelWarning, 1)
	line.AddCodeMark(diagnostic.HintRuneMarkCodeModify, diagnostic.LevelNone, 1)
	line.AddCodeMark(diagnostic.HintRuneMarkCodeAdd, diagnostic.LevelNone, 1)

	device.WriteDiagnosticGroup(group)
	// Test passes if no panic occurs
}

func TestDefaultRenderDevice_EmptyDiagnosticGroup(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	device.WriteDiagnosticGroup(group)

	// Should not panic even with empty group
}

func TestDefaultRenderDevice_MultipleDiagnostics(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	group.AddRenderDiagnostic(diagnostic.LevelError, 0, "file1.go", 1, 1, "Error 1")
	group.AddRenderDiagnostic(diagnostic.LevelWarning, 0, "file2.go", 2, 2, "Warning 1")
	group.AddRenderDiagnostic(diagnostic.LevelNote, 0, "file3.go", 3, 3, "Note 1")

	device.WriteDiagnosticGroup(group)
	output := buf.String()
	assert.Contains(t, output, "Error 1")
	assert.Contains(t, output, "Warning 1")
	assert.Contains(t, output, "Note 1")
}

