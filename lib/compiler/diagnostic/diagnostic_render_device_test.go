package diagnostic_test

import (
	"bytes"
	"lin/lib/compiler/diagnostic"
	"testing"

	"github.com/stretchr/testify/assert"
)

// mockStringWriter is a mock implementation of io.StringWriter
type mockStringWriter struct {
	bytes.Buffer
}

func (m *mockStringWriter) WriteString(s string) (n int, err error) {
	return m.Buffer.WriteString(s)
}

func TestNewRenderDevice(t *testing.T) {
	rd := diagnostic.NewRenderDevice()
	assert.NotNil(t, rd, "NewRenderDevice should return a non-nil pointer")
	assert.IsType(t, &diagnostic.DefaultRenderDevice{}, rd, "NewRenderDevice should return a DefaultRenderDevice")
}

func TestNewDefaultRenderDevice(t *testing.T) {
	m := &mockStringWriter{}
	rd := diagnostic.NewDefaultRenderDevice(m)
	assert.NotNil(t, rd, "NewDefaultRenderDevice should return a non-nil pointer")
	assert.IsType(t, &diagnostic.DefaultRenderDevice{}, rd, "NewDefaultRenderDevice should return a DefaultRenderDevice")
}

func TestDefaultRenderDevice_WriteLine(t *testing.T) {
	m := &mockStringWriter{}
	ss := diagnostic.NewDefaultRenderDevice(m)

	ss.WriteLine()

	assert.Equal(t, "\n", m.String(), "WriteLine should write a newline character")
}

func TestDefaultRenderDevice_WriteTextWithColor(t *testing.T) {
	tests := []struct {
		color diagnostic.RenderColor
		want  string
	}{
		{diagnostic.RenderColorBlack, "\x1b[30m"},
		{diagnostic.RenderColorRed, "\x1b[31m"},
		{diagnostic.RenderColorGreen, "\x1b[32m"},
		{diagnostic.RenderColorYellow, "\x1b[33m"},
		{diagnostic.RenderColorBlue, "\x1b[34m"},
		{diagnostic.RenderColorMagenta, "\x1b[35m"},
		{diagnostic.RenderColorCyan, "\x1b[36m"},
		{diagnostic.RenderColorWhite, "\x1b[37m"},
		{diagnostic.RenderColorBrightBlack, "\x1b[90m"},
		{diagnostic.RenderColorBrightRed, "\x1b[91m"},
		{diagnostic.RenderColorBrightGreen, "\x1b[92m"},
		{diagnostic.RenderColorBrightYellow, "\x1b[93m"},
		{diagnostic.RenderColorBrightBlue, "\x1b[94m"},
		{diagnostic.RenderColorBrightMagenta, "\x1b[95m"},
		{diagnostic.RenderColorBrightCyan, "\x1b[96m"},
		{diagnostic.RenderColorBrightWhite, "\x1b[97m"},
	}

	for _, tt := range tests {
		t.Run(tt.color.String(), func(t *testing.T) {
			m := &mockStringWriter{}
			ss := diagnostic.NewDefaultRenderDevice(m)

			ss.WriteTextWithColor("Hello", tt.color)

			expected := tt.want + "Hello\x1b[0m"
			assert.Equal(t, expected, m.String(), "WriteTextWithColor should write colored text")
		})
	}
}

func TestDefaultRenderDevice_WriteText(t *testing.T) {
	m := &mockStringWriter{}
	ss := diagnostic.NewDefaultRenderDevice(m)

	ss.WriteText("Hello")

	assert.Equal(t, "Hello", m.String(), "WriteText should write the given text")
}

func TestDefaultRenderDevice_WriteSymbol(t *testing.T) {
	tests := []struct {
		symbol diagnostic.HintSymbolType
		want   string
	}{
		{diagnostic.HintSymbolTypePrimary, "^"},
		{diagnostic.HintSymbolTypeSecondary, "~"},
		{diagnostic.HintSymbolTypeCodeModify, "*"},
		{diagnostic.HintSymbolTypeCodeAdd, "+"},
		{diagnostic.HintSymbolTypePath, "==>"},
		{diagnostic.HintSymbolTypeSpace, " "},
		{diagnostic.HintSymbolTypeIgnore, "."},
		{diagnostic.HintSymbolTypeBlock, "="},
		{diagnostic.HintSymbolTypeCross, "+"},
		{diagnostic.HintSymbolTypeHorizontal, "-"},
		{diagnostic.HintSymbolTypeVertical, "|"},
		{diagnostic.HintSymbolTypeUpLeft, "|"},
		{diagnostic.HintSymbolTypeUpRight, "|"},
		{diagnostic.HintSymbolTypeUpDownRight, "|"},
		{diagnostic.HintSymbolTypeUpLeftRight, "|"},
		{diagnostic.HintSymbolTypeDownRight, "|"},
	}

	for _, tt := range tests {
		t.Run(tt.symbol.String(), func(t *testing.T) {
			m := &mockStringWriter{}
			ss := diagnostic.NewDefaultRenderDevice(m)

			ss.WriteSymbol(tt.symbol)

			assert.Equal(t, tt.want, m.String(), "WriteSymbol should write the correct symbol")
		})
	}
}
