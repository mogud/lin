package diagnostic

import (
	"io"
	"os"
)

type RenderColor uint8

const (
	RenderColorBlack RenderColor = iota
	RenderColorRed
	RenderColorGreen
	RenderColorYellow
	RenderColorBlue
	RenderColorMagenta
	RenderColorCyan
	RenderColorWhite
	RenderColorBrightBlack
	RenderColorBrightRed
	RenderColorBrightGreen
	RenderColorBrightYellow
	RenderColorBrightBlue
	RenderColorBrightMagenta
	RenderColorBrightCyan
	RenderColorBrightWhite
)

func (ss RenderColor) String() string {
	switch ss {
	case RenderColorBlack:
		return "Black"
	case RenderColorRed:
		return "Red"
	case RenderColorGreen:
		return "Green"
	case RenderColorYellow:
		return "Yellow"
	case RenderColorBlue:
		return "Blue"
	case RenderColorMagenta:
		return "Magenta"
	case RenderColorCyan:
		return "Cyan"
	case RenderColorWhite:
		return "White"
	case RenderColorBrightBlack:
		return "BrightBlack"
	case RenderColorBrightRed:
		return "BrightRed"
	case RenderColorBrightGreen:
		return "BrightGreen"
	case RenderColorBrightYellow:
		return "BrightYellow"
	case RenderColorBrightBlue:
		return "BrightBlue"
	case RenderColorBrightMagenta:
		return "BrightMagenta"
	case RenderColorBrightCyan:
		return "BrightCyan"
	case RenderColorBrightWhite:
		return "BrightWhite"
	}
	panic("unreachable")
}

type HintSymbolType uint8

const (
	HintSymbolTypePrimary HintSymbolType = iota
	HintSymbolTypeSecondary
	HintSymbolTypeCodeModify
	HintSymbolTypeCodeAdd
	HintSymbolTypePath
	HintSymbolTypeSpace
	HintSymbolTypeIgnore
	HintSymbolTypeBlock
	HintSymbolTypeCross
	HintSymbolTypeHorizontal
	HintSymbolTypeVertical
	HintSymbolTypeUpLeft
	HintSymbolTypeUpRight
	HintSymbolTypeUpDownRight
	HintSymbolTypeUpLeftRight
	HintSymbolTypeDownRight
)

func (ss HintSymbolType) String() string {
	switch ss {
	case HintSymbolTypePrimary:
		return "Primary"
	case HintSymbolTypeSecondary:
		return "Secondary"
	case HintSymbolTypeCodeModify:
		return "CodeModify"
	case HintSymbolTypeCodeAdd:
		return "CodeAdd"
	case HintSymbolTypePath:
		return "Path"
	case HintSymbolTypeSpace:
		return "Space"
	case HintSymbolTypeIgnore:
		return "Ignore"
	case HintSymbolTypeBlock:
		return "Block"
	case HintSymbolTypeCross:
		return "Cross"
	case HintSymbolTypeHorizontal:
		return "Horizontal"
	case HintSymbolTypeVertical:
		return "Vertical"
	case HintSymbolTypeUpLeft:
		return "UpLeft"
	case HintSymbolTypeUpRight:
		return "UpRight"
	case HintSymbolTypeUpDownRight:
		return "UpDownRight"
	case HintSymbolTypeUpLeftRight:
		return "UpLeftRight"
	case HintSymbolTypeDownRight:
		return "DownRight"
	}
	panic("unreachable")
}

type RenderDevice interface {
	WriteLine()
	WriteTextWithColor(text string, color RenderColor)
	WriteText(text string)
	WriteSymbol(symbol HintSymbolType)
}

var _ RenderDevice = (*DefaultRenderDevice)(nil)

type DefaultRenderDevice struct {
	w io.StringWriter
}

func NewRenderDevice() *DefaultRenderDevice {
	return NewDefaultRenderDevice(os.Stdout)
}

func NewDefaultRenderDevice(w io.StringWriter) *DefaultRenderDevice {
	return &DefaultRenderDevice{w: w}
}

func (ss *DefaultRenderDevice) WriteLine() {
	ss.WriteText("\n")
}

func (ss *DefaultRenderDevice) WriteTextWithColor(text string, color RenderColor) {
	ss.WriteText("\x1b[")
	switch color {
	case RenderColorBlack:
		ss.WriteText("30m")
	case RenderColorRed:
		ss.WriteText("31m")
	case RenderColorGreen:
		ss.WriteText("32m")
	case RenderColorYellow:
		ss.WriteText("33m")
	case RenderColorBlue:
		ss.WriteText("34m")
	case RenderColorMagenta:
		ss.WriteText("35m")
	case RenderColorCyan:
		ss.WriteText("36m")
	case RenderColorWhite:
		ss.WriteText("37m")
	case RenderColorBrightBlack:
		ss.WriteText("90m")
	case RenderColorBrightRed:
		ss.WriteText("91m")
	case RenderColorBrightGreen:
		ss.WriteText("92m")
	case RenderColorBrightYellow:
		ss.WriteText("93m")
	case RenderColorBrightBlue:
		ss.WriteText("94m")
	case RenderColorBrightMagenta:
		ss.WriteText("95m")
	case RenderColorBrightCyan:
		ss.WriteText("96m")
	case RenderColorBrightWhite:
		ss.WriteText("97m")
	}
	ss.WriteText(text)
	ss.WriteText("\x1b[0m")
}

func (ss *DefaultRenderDevice) WriteText(text string) {
	_, _ = ss.w.WriteString(text)
}

func (ss *DefaultRenderDevice) WriteSymbol(symbol HintSymbolType) {
	switch symbol {
	case HintSymbolTypePrimary:
		ss.WriteText("^")
	case HintSymbolTypeSecondary:
		ss.WriteText("~")
	case HintSymbolTypeCodeModify:
		ss.WriteText("*")
	case HintSymbolTypeCodeAdd:
		ss.WriteText("+")
	case HintSymbolTypePath:
		ss.WriteText("==>")
	case HintSymbolTypeSpace:
		ss.WriteText(" ")
	case HintSymbolTypeIgnore:
		ss.WriteText(".")
	case HintSymbolTypeBlock:
		ss.WriteText("=")
	case HintSymbolTypeCross:
		ss.WriteText("+")
	case HintSymbolTypeHorizontal:
		ss.WriteText("-")
	case HintSymbolTypeVertical:
		ss.WriteText("|")
	case HintSymbolTypeUpLeft:
		ss.WriteText("|")
	case HintSymbolTypeUpRight:
		ss.WriteText("|")
	case HintSymbolTypeUpDownRight:
		ss.WriteText("|")
	case HintSymbolTypeUpLeftRight:
		ss.WriteText("|")
	case HintSymbolTypeDownRight:
		ss.WriteText("|")
	}
}
