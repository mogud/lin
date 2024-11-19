package diagnostic

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type RenderColor uint8

const (
	RenderColorNone RenderColor = iota
	RenderColorBlack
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

type HintRuneMarkType uint8

const (
	HintRuneMarkTypePrimary HintRuneMarkType = iota
	HintRuneMarkTypeSecondary
	HintRuneMarkTypeCodeModify
	HintRuneMarkTypeCodeAdd
	HintRuneMarkTypeSpace
	HintRuneMarkTypeBlock
	HintRuneMarkTypeCross
	HintRuneMarkTypeHorizontal
	HintRuneMarkTypeVertical
	HintRuneMarkTypeUpLeft
	HintRuneMarkTypeUpRight
	HintRuneMarkTypeUpDownRight
	HintRuneMarkTypeUpLeftRight
	HintRuneMarkTypeDownRight
)

type HintTextMarkType uint8

const (
	HintTextMarkTypePath HintTextMarkType = iota
	HintTextMarkTypeFold
)

type RenderOption interface {
	GetLevelColor(level Level) RenderColor
	GetLineStatusColor(lineStatus LineStatus) RenderColor
	GetMarkRune(mark HintRuneMarkType) rune
	GetMarkText(mark HintTextMarkType) string
}

var DefaultRenderOption = &defaultRenderOption{}

var _ RenderOption = (*defaultRenderOption)(nil)

type defaultRenderOption struct {
}

func (ss defaultRenderOption) GetLevelColor(level Level) RenderColor {
	switch level {
	case LevelError:
		return RenderColorBrightRed
	case LevelWarning:
		return RenderColorBrightYellow
	case LevelNote:
		return RenderColorBrightCyan
	case LevelHelp:
		return RenderColorBrightGreen
	default:
		return RenderColorNone
	}
}

func (ss defaultRenderOption) GetLineStatusColor(status LineStatus) RenderColor {
	switch status {
	case LineStatusCodeModify:
		return RenderColorYellow
	case LineStatusCodeAdd:
		return RenderColorGreen
	default:
		return RenderColorNone
	}
}

func (ss defaultRenderOption) GetMarkRune(mark HintRuneMarkType) rune {
	switch mark {
	case HintRuneMarkTypePrimary:
		return '^'
	case HintRuneMarkTypeSecondary:
		return '~'
	case HintRuneMarkTypeCodeModify:
		return '*'
	case HintRuneMarkTypeCodeAdd:
		return '+'
	case HintRuneMarkTypeSpace:
		return ' '
	case HintRuneMarkTypeBlock:
		return '='
	case HintRuneMarkTypeCross:
		return '+'
	case HintRuneMarkTypeHorizontal:
		return '-'
	case HintRuneMarkTypeVertical:
		return '|'
	case HintRuneMarkTypeUpLeft:
		return '|'
	case HintRuneMarkTypeUpRight:
		return '|'
	case HintRuneMarkTypeUpDownRight:
		return '|'
	case HintRuneMarkTypeUpLeftRight:
		return '|'
	case HintRuneMarkTypeDownRight:
		return '|'
	}
	panic("unreachable")
}

func (ss defaultRenderOption) GetMarkText(mark HintTextMarkType) string {
	switch mark {
	case HintTextMarkTypePath:
		return "==>"
	case HintTextMarkTypeFold:
		return "..."
	}
	panic("unreachable")
}

type RenderDiagnosticGroup struct {
	lineNumberWidth int
	diagnostics     []*RenderDiagnostic
}

func NewRenderDiagnosticGroup(lineNumberWidth int) *RenderDiagnosticGroup {
	return &RenderDiagnosticGroup{
		lineNumberWidth: lineNumberWidth,
	}
}

func (ss *RenderDiagnosticGroup) AddRenderDiagnostic(level Level, codeIndex int, path string, line int, column int, text string) *RenderDiagnostic {
	renderDiag := &RenderDiagnostic{
		level:     level,
		codeIndex: codeIndex,
		path:      path,
		line:      line,
		column:    column,
		text:      text,
	}
	ss.diagnostics = append(ss.diagnostics, renderDiag)
	return renderDiag
}

type RenderDiagnostic struct {
	level     Level
	codeIndex int
	path      string
	line      int
	column    int
	text      string
	lines     []*RenderDiagnosticLine
}

func (ss *RenderDiagnostic) AddEmptyLine() {
	ss.lines = append(ss.lines, &RenderDiagnosticLine{
		status: LineStatusGraph,
	})
}

func (ss *RenderDiagnostic) AddBlockHead(firstLine bool, textLevel Level, text string) {
	ss.lines = append(ss.lines, &RenderDiagnosticLine{
		status:      LineStatusBlockHead,
		isFirstLine: firstLine,
		textLevel:   textLevel,
		codeOrText:  text,
	})
}

func (ss *RenderDiagnostic) AddFoldLine() *RenderDiagnosticLine {
	dl := &RenderDiagnosticLine{
		status: LineStatusFold,
	}
	ss.lines = append(ss.lines, dl)
	return dl
}

func (ss *RenderDiagnostic) AddCodeLine(line int, status LineStatus) *RenderDiagnosticLine {
	dl := &RenderDiagnosticLine{
		line:   line,
		status: status,
	}
	ss.lines = append(ss.lines, dl)
	return dl
}

func (ss *RenderDiagnostic) AddMarkLine() *RenderDiagnosticLine {
	dl := &RenderDiagnosticLine{
		status: LineStatusGraph,
	}
	ss.lines = append(ss.lines, dl)
	return dl
}

type RenderDiagnosticLine struct {
	line                 int
	status               LineStatus
	hasHorizontalLine    bool
	wireColumnMarks      []HintRuneMarkType
	codeColumnMarks      []HintRuneMarkType
	codeColumnMarkLevels []Level
	codeOrText           string
	isFirstLine          bool
	textLevel            Level
}

func (ss *RenderDiagnosticLine) AddCode(code string) {
	ss.codeOrText = code
}

type RenderDevice interface {
	WriteDiagnosticGroup(group *RenderDiagnosticGroup)
}

var _ RenderDevice = (*DefaultRenderDevice)(nil)

type DefaultRenderDevice struct {
	w      io.StringWriter
	opt    RenderOption
	buffer *strings.Builder
}

func (ss *DefaultRenderDevice) WriteDiagnosticGroup(group *RenderDiagnosticGroup) {
	lineNumberWidth := group.lineNumberWidth
	if lineNumberWidth < 3 {
		lineNumberWidth = 3
	}

	for _, diagnostic := range group.diagnostics {
		ss.writeDiagnostic(lineNumberWidth, diagnostic)
	}
	ss.flush()
}

func (ss *DefaultRenderDevice) writeDiagnostic(lineNumberWidth int, diag *RenderDiagnostic) {
	// 首行
	var firstLineHead string
	if diag.codeIndex != 0 {
		firstLineHead = fmt.Sprintf("%s[%d]", diag.level, diag.codeIndex)
	} else {
		firstLineHead = diag.level.String()
	}
	ss.writeTextByLevel(firstLineHead, diag.level)
	ss.writeText(diag.text)

	// 源码位置行
	ss.writeText(strings.Repeat(" ", lineNumberWidth+1))
	ss.writeText(ss.opt.GetMarkText(HintTextMarkTypePath))
	sourcePath := diag.path
	if len(sourcePath) == 0 {
		sourcePath = "[Memory]"
	}
	ss.writeText(fmt.Sprintf(" %s:%d:%d\n", sourcePath, diag.line, diag.column))

	// 其他行
	for _, line := range diag.lines {
		ss.writeDiagnosticLine(lineNumberWidth, line)
	}
}

func (ss *DefaultRenderDevice) writeDiagnosticLine(lineNumberWidth int, line *RenderDiagnosticLine) {
	// 行号及状态列
	switch line.status {
	case LineStatusGraph:
		ss.writeText(strings.Repeat(" ", lineNumberWidth+2))
		ss.writeRuneMark(HintRuneMarkTypeVertical)
	case LineStatusBlockHead:
		ss.writeText(strings.Repeat(" ", lineNumberWidth+2))
		if line.isFirstLine {
			ss.writeRuneMark(HintRuneMarkTypeBlock)
			ss.writeText(" ")
			ss.writeTextByLevel(line.textLevel.String(), line.textLevel)
			ss.writeText(fmt.Sprintf(": %s\n", line.codeOrText))
		} else {
			ss.writeRuneMark(HintRuneMarkTypeVertical)
			ss.writeText(strings.Repeat(" ", len(line.textLevel.String())+3))
			ss.writeText(line.codeOrText)
			ss.writeText("\n")
		}
		return
	case LineStatusFold:
		foldMarkText := ss.opt.GetMarkText(HintTextMarkTypeFold)
		if len(foldMarkText) > lineNumberWidth {
			foldMarkText = foldMarkText[:lineNumberWidth]
		}
		ss.writeText(fmt.Sprintf(" %-*s ", lineNumberWidth, foldMarkText))
		ss.writeRuneMark(HintRuneMarkTypeVertical)
	case LineStatusCode:
		ss.writeText(fmt.Sprintf(" %-*d ", lineNumberWidth, line.line))
		ss.writeRuneMark(HintRuneMarkTypeVertical)
	case LineStatusCodeModify:
		ss.writeTextByLineStatus(fmt.Sprintf(" %-*d ", lineNumberWidth, line.line), LineStatusCodeModify)
		ss.writeRuneMarkByLineStatus(HintRuneMarkTypeCodeModify, LineStatusCodeModify)
	case LineStatusCodeAdd:
		ss.writeTextByLineStatus(fmt.Sprintf(" %-*d ", lineNumberWidth, line.line), LineStatusCodeAdd)
		ss.writeRuneMarkByLineStatus(HintRuneMarkTypeCodeAdd, LineStatusCodeAdd)
	}

	// 连线列
	for _, mark := range line.wireColumnMarks {
		ss.writeRuneMark(mark)
	}

	// 分割列
	if line.hasHorizontalLine {
		ss.writeRuneMark(HintRuneMarkTypeHorizontal)
	} else {
		ss.writeRuneMark(HintRuneMarkTypeSpace)
	}

	// 代码列
	for idx, mark := range line.codeColumnMarks {
		ss.writeRuneMarkByLevel(mark, line.codeColumnMarkLevels[idx])
	}

	// 有代码或文本的行
	if len(line.codeOrText) > 0 {
		if line.isFirstLine {
			// 一定是带文本的行，且是第一行
			ss.writeText(" ")
			ss.writeTextByLevel(line.textLevel.String(), line.textLevel)
			ss.writeText(fmt.Sprintf(": %s\n", line.codeOrText))
		} else if line.status == LineStatusGraph {
			// 一定是带文本的行，且不是第一行
			ss.writeText(strings.Repeat(" ", len(line.textLevel.String())+3))
			ss.writeText(line.codeOrText)
			ss.writeText("\n")
		} else {
			// 一定是代码行
			ss.writeTextByLineStatus(line.codeOrText, line.status)
			ss.writeText("\n")
		}
	} else {
		ss.writeText("\n")
	}
}

func (ss *DefaultRenderDevice) writeTextByLevel(text string, level Level) {
	color := ss.opt.GetLevelColor(level)
	ss.writeColorText(text, color)
}

func (ss *DefaultRenderDevice) writeTextByLineStatus(text string, status LineStatus) {
	color := ss.opt.GetLineStatusColor(status)
	ss.writeColorText(text, color)
}

func (ss *DefaultRenderDevice) writeRuneMarkByLevel(mark HintRuneMarkType, level Level) {
	ss.writeTextByLevel(string(ss.opt.GetMarkRune(mark)), level)
}

func (ss *DefaultRenderDevice) writeRuneMarkByLineStatus(mark HintRuneMarkType, status LineStatus) {
	ss.writeTextByLineStatus(string(ss.opt.GetMarkRune(mark)), status)
}

func (ss *DefaultRenderDevice) writeRuneMark(mark HintRuneMarkType) {
	ss.writeText(string(ss.opt.GetMarkRune(mark)))
}

func (ss *DefaultRenderDevice) writeColorText(text string, color RenderColor) {
	if color == RenderColorNone {
		ss.writeText(text)
		return
	}

	// 写入ANSI转义码的起始部分，用于后续指定颜色。
	ss.writeText("\x1b[")
	// 根据提供的颜色参数，选择相应的ANSI转义码进行颜色设置。
	switch color {
	case RenderColorBlack:
		ss.writeText("30m")
	case RenderColorRed:
		ss.writeText("31m")
	case RenderColorGreen:
		ss.writeText("32m")
	case RenderColorYellow:
		ss.writeText("33m")
	case RenderColorBlue:
		ss.writeText("34m")
	case RenderColorMagenta:
		ss.writeText("35m")
	case RenderColorCyan:
		ss.writeText("36m")
	case RenderColorWhite:
		ss.writeText("37m")
	case RenderColorBrightBlack:
		ss.writeText("90m")
	case RenderColorBrightRed:
		ss.writeText("91m")
	case RenderColorBrightGreen:
		ss.writeText("92m")
	case RenderColorBrightYellow:
		ss.writeText("93m")
	case RenderColorBrightBlue:
		ss.writeText("94m")
	case RenderColorBrightMagenta:
		ss.writeText("95m")
	case RenderColorBrightCyan:
		ss.writeText("96m")
	case RenderColorBrightWhite:
		ss.writeText("97m")
	default:
		panic("unreachable")
	}
	// 输出实际的文本内容。
	ss.writeText(text)
	// 写入ANSI转义码以重置文本颜色。
	ss.writeText("\x1b[0m")
}

func (ss *DefaultRenderDevice) writeText(text string) {
	ss.buffer.WriteString(text)
}

func (ss *DefaultRenderDevice) flush() {
	_, _ = ss.w.WriteString(ss.buffer.String())
	ss.buffer.Reset()
}

func NewRenderDevice() *DefaultRenderDevice {
	return NewDefaultRenderDevice(os.Stdout, DefaultRenderOption)
}

func NewDefaultRenderDevice(w io.StringWriter, opt RenderOption) *DefaultRenderDevice {
	return &DefaultRenderDevice{w: w, opt: opt, buffer: &strings.Builder{}}
}
