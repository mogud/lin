package diagnostic_test

import (
	"github.com/mogud/lin/lib/compiler/diagnostic"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDefaultRenderOption_GetLevelColor(t *testing.T) {
	opt := diagnostic.DefaultRenderOption

	assert.Equal(t, diagnostic.RenderColorBrightRed, opt.GetLevelColor(diagnostic.LevelError))
	assert.Equal(t, diagnostic.RenderColorBrightYellow, opt.GetLevelColor(diagnostic.LevelWarning))
	assert.Equal(t, diagnostic.RenderColorBrightCyan, opt.GetLevelColor(diagnostic.LevelNote))
	assert.Equal(t, diagnostic.RenderColorBrightGreen, opt.GetLevelColor(diagnostic.LevelHelp))
	assert.Equal(t, diagnostic.RenderColorNone, opt.GetLevelColor(diagnostic.LevelNone))
}

func TestDefaultRenderOption_GetLineStatusColor(t *testing.T) {
	opt := diagnostic.DefaultRenderOption

	assert.Equal(t, diagnostic.RenderColorYellow, opt.GetLineStatusColor(diagnostic.LineStatusCodeModify))
	assert.Equal(t, diagnostic.RenderColorGreen, opt.GetLineStatusColor(diagnostic.LineStatusCodeAdd))
	assert.Equal(t, diagnostic.RenderColorNone, opt.GetLineStatusColor(diagnostic.LineStatusCode))
}

func TestDefaultRenderOption_GetMarkRune(t *testing.T) {
	opt := diagnostic.DefaultRenderOption

	assert.Equal(t, '^', opt.GetMarkRune(diagnostic.HintRuneMarkPrimary))
	assert.Equal(t, '~', opt.GetMarkRune(diagnostic.HintRuneMarkSecondary))
	assert.Equal(t, '*', opt.GetMarkRune(diagnostic.HintRuneMarkCodeModify))
	assert.Equal(t, '+', opt.GetMarkRune(diagnostic.HintRuneMarkCodeAdd))
	assert.Equal(t, ' ', opt.GetMarkRune(diagnostic.HintRuneMarkSpace))
	assert.Equal(t, '=', opt.GetMarkRune(diagnostic.HintRuneMarkBlock))
	assert.Equal(t, '┼', opt.GetMarkRune(diagnostic.HintRuneMarkCross))
	assert.Equal(t, '─', opt.GetMarkRune(diagnostic.HintRuneMarkHorizontal))
	assert.Equal(t, '│', opt.GetMarkRune(diagnostic.HintRuneMarkVertical))
}

func TestDefaultRenderOption_GetMarkText(t *testing.T) {
	opt := diagnostic.DefaultRenderOption

	assert.Equal(t, "==>", opt.GetMarkText(diagnostic.HintTextMarkPath))
	assert.Equal(t, "...", opt.GetMarkText(diagnostic.HintTextMarkFold))
}

func TestNewRenderDiagnosticGroup(t *testing.T) {
	group := diagnostic.NewRenderDiagnosticGroup(5)
	assert.NotNil(t, group)
}

func TestRenderDiagnosticGroup_AddRenderDiagnostic(t *testing.T) {
	group := diagnostic.NewRenderDiagnosticGroup(3)

	diag := group.AddRenderDiagnostic(
		diagnostic.LevelError,
		1001,
		"test.go",
		10,
		5,
		"Test error message",
	)

	assert.NotNil(t, diag)
}

func TestRenderDiagnostic_AddEmptyLine(t *testing.T) {
	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "", 1, 1, "test")

	diag.AddEmptyLine()
	// Test passes if no panic occurs
}

func TestRenderDiagnostic_AddBlockHead(t *testing.T) {
	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "", 1, 1, "test")

	diag.AddBlockHead(true, diagnostic.LevelError, "Block header")
	// Test passes if no panic occurs
}

func TestRenderDiagnostic_AddFoldLine(t *testing.T) {
	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "", 1, 1, "test")

	line := diag.AddFoldLine()
	assert.NotNil(t, line)
}

func TestRenderDiagnostic_AddCodeLine(t *testing.T) {
	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "", 1, 1, "test")

	line := diag.AddCodeLine(5, diagnostic.LineStatusCode, "code line")
	assert.NotNil(t, line)
}

func TestRenderDiagnostic_AddGraphLine(t *testing.T) {
	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "", 1, 1, "test")

	line := diag.AddGraphLine()
	assert.NotNil(t, line)
}

func TestRenderDiagnosticLine_Methods(t *testing.T) {
	group := diagnostic.NewRenderDiagnosticGroup(3)
	diag := group.AddRenderDiagnostic(diagnostic.LevelError, 0, "", 1, 1, "test")
	line := diag.AddGraphLine()

	line.SetIsHorizontalLine(true)
	line.SetIsFirstLine(true)
	line.SetTextLevel(diagnostic.LevelWarning)
	line.SetText("test text")
	line.AddWireMark(diagnostic.HintRuneMarkVertical, 3)
	line.AddCodeMark(diagnostic.HintRuneMarkPrimary, diagnostic.LevelError, 2)

	// Test passes if no panic occurs
}

func TestNewRenderDevice(t *testing.T) {
	device := diagnostic.NewRenderDevice()
	assert.NotNil(t, device)
}

func TestNewDefaultRenderDevice(t *testing.T) {
	var buf strings.Builder
	opt := diagnostic.DefaultRenderOption

	device := diagnostic.NewDefaultRenderDevice(&buf, opt)
	assert.NotNil(t, device)
}

func TestDefaultRenderDevice_WriteDiagnosticGroup(t *testing.T) {
	var buf strings.Builder
	device := diagnostic.NewDefaultRenderDevice(&buf, diagnostic.DefaultRenderOption)

	group := diagnostic.NewRenderDiagnosticGroup(3)
	group.AddRenderDiagnostic(diagnostic.LevelError, 0, "test.go", 1, 1, "Test error")

	device.WriteDiagnosticGroup(group)

	output := buf.String()
	assert.Contains(t, output, "error")
	assert.Contains(t, output, "test.go")
	assert.Contains(t, output, "Test error")
}
