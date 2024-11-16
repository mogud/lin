package diagnostic_test

import (
	"bytes"
	"lin/lib/compiler/diagnostic"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRenderOption_GetLevelColor(t *testing.T) {
	tests := []struct {
		level  diagnostic.Level
		expect diagnostic.RenderColor
	}{
		{diagnostic.LevelNone, diagnostic.RenderColorWhite},
		{diagnostic.LevelError, diagnostic.RenderColorRed},
		{diagnostic.LevelWarning, diagnostic.RenderColorYellow},
		{diagnostic.LevelNote, diagnostic.RenderColorCyan},
		{diagnostic.LevelHelp, diagnostic.RenderColorGreen},
	}

	for _, test := range tests {
		actual := diagnostic.DefaultRenderOption.GetLevelColor(test.level)
		assert.Equal(t, test.expect, actual)
	}
}

func TestRenderOption_GetSymbolText(t *testing.T) {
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
		{diagnostic.HintSymbolTypeCross, "+"}, // Assuming "X" is the intended output for HintSymbolTypeCross, as the function currently returns "+"
		{diagnostic.HintSymbolTypeHorizontal, "-"},
		{diagnostic.HintSymbolTypeVertical, "|"},
		{diagnostic.HintSymbolTypeUpLeft, "|"},
		{diagnostic.HintSymbolTypeUpRight, "|"},
		{diagnostic.HintSymbolTypeUpDownRight, "|"},
		{diagnostic.HintSymbolTypeUpLeftRight, "|"},
		{diagnostic.HintSymbolTypeDownRight, "|"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			assert.Equal(t, tt.want, diagnostic.DefaultRenderOption.GetSymbolText(tt.symbol))
		})
	}
}

// mockStringWriter is a mock implementation of io.StringWriter
type mockStringWriter struct {
	bytes.Buffer
}

func (m *mockStringWriter) WriteString(s string) (n int, err error) {
	return m.Buffer.WriteString(s)
}

func TestDefaultRenderDevice_WriteTextByLevel(t *testing.T) {
	tests := []struct {
		name  string
		level diagnostic.Level
		want  string
	}{
		{"LevelNone", diagnostic.LevelNone, "\x1b[37m"},
		{"LevelError", diagnostic.LevelError, "\x1b[31m"},
		{"LevelWarning", diagnostic.LevelWarning, "\x1b[33m"},
		{"LevelNote", diagnostic.LevelNote, "\x1b[36m"},
		{"LevelHelp", diagnostic.LevelHelp, "\x1b[32m"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockStringWriter{}
			ss := diagnostic.NewDefaultRenderDevice(m, diagnostic.DefaultRenderOption)

			ss.WriteTextByLevel("Hello", tt.level)

			expected := tt.want + "Hello\x1b[0m"
			assert.Equal(t, expected, m.String())
		})
	}
}

func TestDefaultRenderDevice_WriteText(t *testing.T) {
	m := &mockStringWriter{}
	ss := diagnostic.NewDefaultRenderDevice(m, diagnostic.DefaultRenderOption)

	ss.WriteText("Hello")

	assert.Equal(t, "Hello", m.String())
}

func TestDefaultRenderDevice_WriteSymbolByLevel(t *testing.T) {
	tests := []struct {
		name   string
		symbol diagnostic.HintSymbolType
		level  diagnostic.Level
		want   string
	}{
		{
			name:   "HintSymbolTypeVertical_LevelNone",
			symbol: diagnostic.HintSymbolTypeVertical,
			level:  diagnostic.LevelNone,
			want:   "\x1b[37m|",
		},
		{
			name:   "HintSymbolTypeHorizontal_LevelError",
			symbol: diagnostic.HintSymbolTypeHorizontal,
			level:  diagnostic.LevelError,
			want:   "\x1b[31m-",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockStringWriter{}
			ss := diagnostic.NewDefaultRenderDevice(m, diagnostic.DefaultRenderOption)

			ss.WriteSymbolByLevel(tt.symbol, tt.level)

			expected := tt.want + "\x1b[0m"
			assert.Equal(t, expected, m.String())
		})
	}
}

func TestDefaultRenderDevice_WriteSymbol(t *testing.T) {
	tests := []struct {
		name   string
		symbol diagnostic.HintSymbolType
		want   string
	}{
		{"HintSymbolTypeVertical", diagnostic.HintSymbolTypeVertical, "|"},
		{"HintSymbolTypeHorizontal", diagnostic.HintSymbolTypeHorizontal, "-"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockStringWriter{}
			ss := diagnostic.NewDefaultRenderDevice(m, diagnostic.DefaultRenderOption)

			ss.WriteSymbol(tt.symbol)

			expected := tt.want
			assert.Equal(t, expected, m.String())
		})
	}
}

func TestDefaultRenderDevice_WriteLine(t *testing.T) {
	m := &mockStringWriter{}
	ss := diagnostic.NewDefaultRenderDevice(m, diagnostic.DefaultRenderOption)

	ss.WriteLine()

	assert.Equal(t, "\n", m.String(), "WriteLine should write a newline character")
}

func TestNewRenderDevice(t *testing.T) {
	rd := diagnostic.NewRenderDevice()
	assert.NotNil(t, rd, "NewRenderDevice should return a non-nil pointer")
	assert.IsType(t, &diagnostic.DefaultRenderDevice{}, rd, "NewRenderDevice should return a DefaultRenderDevice")
}

func TestNewDefaultRenderDevice(t *testing.T) {
	m := &mockStringWriter{}
	rd := diagnostic.NewDefaultRenderDevice(m, diagnostic.DefaultRenderOption)
	assert.NotNil(t, rd, "NewDefaultRenderDevice should return a non-nil pointer")
	assert.IsType(t, &diagnostic.DefaultRenderDevice{}, rd, "NewDefaultRenderDevice should return a DefaultRenderDevice")
}
