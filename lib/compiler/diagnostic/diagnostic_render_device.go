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

type RenderOption interface {
	GetLevelColor(level Level) RenderColor
	GetSymbolText(symbol HintSymbolType) string
}

var DefaultRenderOption = &defaultRenderOption{}

var _ RenderOption = (*defaultRenderOption)(nil)

type defaultRenderOption struct {
}

func (ss defaultRenderOption) GetLevelColor(level Level) RenderColor {
	switch level {
	case LevelNone:
		return RenderColorWhite
	case LevelError:
		return RenderColorRed
	case LevelWarning:
		return RenderColorYellow
	case LevelNote:
		return RenderColorCyan
	case LevelHelp:
		return RenderColorGreen
	}
	panic("unreachable")
}

func (ss defaultRenderOption) GetSymbolText(symbol HintSymbolType) string {
	switch symbol {
	case HintSymbolTypePrimary:
		return "^"
	case HintSymbolTypeSecondary:
		return "~"
	case HintSymbolTypeCodeModify:
		return "*"
	case HintSymbolTypeCodeAdd:
		return "+"
	case HintSymbolTypePath:
		return "==>"
	case HintSymbolTypeSpace:
		return " "
	case HintSymbolTypeIgnore:
		return "."
	case HintSymbolTypeBlock:
		return "="
	case HintSymbolTypeCross:
		return "+"
	case HintSymbolTypeHorizontal:
		return "-"
	case HintSymbolTypeVertical:
		return "|"
	case HintSymbolTypeUpLeft:
		return "|"
	case HintSymbolTypeUpRight:
		return "|"
	case HintSymbolTypeUpDownRight:
		return "|"
	case HintSymbolTypeUpLeftRight:
		return "|"
	case HintSymbolTypeDownRight:
		return "|"
	}
	panic("unreachable")
}

type RenderDevice interface {
	WriteTextByLevel(text string, level Level)
	WriteText(text string)
	WriteSymbolByLevel(symbol HintSymbolType, level Level)
	WriteSymbol(symbol HintSymbolType)
	WriteLine()
}

var _ RenderDevice = (*DefaultRenderDevice)(nil)

type DefaultRenderDevice struct {
	w   io.StringWriter
	opt RenderOption
}

func (ss *DefaultRenderDevice) WriteTextByLevel(text string, level Level) {
	color := ss.opt.GetLevelColor(level)
	// 写入ANSI转义码的起始部分，用于后续指定颜色。
	ss.WriteText("\x1b[")
	// 根据提供的颜色参数，选择相应的ANSI转义码进行颜色设置。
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
	// 输出实际的文本内容。
	ss.WriteText(text)
	// 写入ANSI转义码以重置文本颜色。
	ss.WriteText("\x1b[0m")
}

func (ss *DefaultRenderDevice) WriteText(text string) {
	_, _ = ss.w.WriteString(text)
}

func (ss *DefaultRenderDevice) WriteSymbolByLevel(symbol HintSymbolType, level Level) {
	ss.WriteTextByLevel(ss.opt.GetSymbolText(symbol), level)
}

func (ss *DefaultRenderDevice) WriteSymbol(symbol HintSymbolType) {
	ss.WriteText(ss.opt.GetSymbolText(symbol))
}

func (ss *DefaultRenderDevice) WriteLine() {
	ss.WriteText("\n")
}

func NewRenderDevice() *DefaultRenderDevice {
	return NewDefaultRenderDevice(os.Stdout, DefaultRenderOption)
}

func NewDefaultRenderDevice(w io.StringWriter, opt RenderOption) *DefaultRenderDevice {
	return &DefaultRenderDevice{w: w, opt: opt}
}
