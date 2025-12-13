package diagnostic

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// RenderColor represents a color used for rendering diagnostic output.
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

// HintRuneMark represents a rune mark used for rendering hints in diagnostics.
type HintRuneMark uint8

const (
	HintRuneMarkPrimary     HintRuneMark = iota // ^
	HintRuneMarkSecondary                       // ~
	HintRuneMarkCodeModify                      // *
	HintRuneMarkCodeAdd                         // +
	HintRuneMarkSpace                           // ' '
	HintRuneMarkBlock                           // =
	HintRuneMarkCross                           // ┼
	HintRuneMarkHorizontal                      // ─
	HintRuneMarkVertical                        // │
	HintRuneMarkUpLeft                          // ┘
	HintRuneMarkUpRight                         // └
	HintRuneMarkUpDownRight                     // ├
	HintRuneMarkUpLeftRight                     // ┴
	HintRuneMarkDownRight                       // ┌
)

// HintTextMark represents a text mark used for rendering hints in diagnostics.
type HintTextMark uint8

const (
	HintTextMarkPath HintTextMark = iota // ==>
	HintTextMarkFold                     // ...
)

// RenderOption defines the interface for customizing diagnostic rendering options.
type RenderOption interface {
	GetLevelColor(level Level) RenderColor
	GetLineStatusColor(lineStatus LineStatus) RenderColor
	GetMarkRune(mark HintRuneMark) rune
	GetMarkText(mark HintTextMark) string
}

// DefaultRenderOption is the default rendering option used by DefaultRenderDevice.
var DefaultRenderOption = &defaultRenderOption{}

var _ RenderOption = (*defaultRenderOption)(nil)

// defaultRenderOption provides the default implementation of RenderOption.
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

func (ss defaultRenderOption) GetMarkRune(mark HintRuneMark) rune {
	switch mark {
	case HintRuneMarkPrimary:
		return '^'
	case HintRuneMarkSecondary:
		return '~'
	case HintRuneMarkCodeModify:
		return '*'
	case HintRuneMarkCodeAdd:
		return '+'
	case HintRuneMarkSpace:
		return ' '
	case HintRuneMarkBlock:
		return '='
	case HintRuneMarkCross:
		return '┼'
	case HintRuneMarkHorizontal:
		return '─'
	case HintRuneMarkVertical:
		return '│'
	case HintRuneMarkUpLeft:
		return '┘'
	case HintRuneMarkUpRight:
		return '└'
	case HintRuneMarkUpDownRight:
		return '├'
	case HintRuneMarkUpLeftRight:
		return '┴'
	case HintRuneMarkDownRight:
		return '┌'
	default:
		// This should never happen with valid HintRuneMark values
		return '?'
	}
}

func (ss defaultRenderOption) GetMarkText(mark HintTextMark) string {
	switch mark {
	case HintTextMarkPath:
		return "==>"
	case HintTextMarkFold:
		return "..."
	default:
		// This should never happen with valid HintTextMark values
		return ""
	}
}

// RenderDiagnosticGroup groups multiple diagnostics for rendering.
type RenderDiagnosticGroup struct {
	lineNumberWidth int
	diagnostics     []*RenderDiagnostic
}

// NewRenderDiagnosticGroup creates a new RenderDiagnosticGroup with the specified line number width.
func NewRenderDiagnosticGroup(lineNumberWidth int) *RenderDiagnosticGroup {
	return &RenderDiagnosticGroup{
		lineNumberWidth: lineNumberWidth,
	}
}

// AddRenderDiagnostic adds a new diagnostic to the group and returns it.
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

// RenderDiagnostic represents a single diagnostic message with its rendering information.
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

func (ss *RenderDiagnostic) AddCodeLine(line int, status LineStatus, code string) *RenderDiagnosticLine {
	dl := &RenderDiagnosticLine{
		line:       line,
		status:     status,
		codeOrText: code,
	}
	ss.lines = append(ss.lines, dl)
	return dl
}

func (ss *RenderDiagnostic) AddGraphLine() *RenderDiagnosticLine {
	dl := &RenderDiagnosticLine{
		status: LineStatusGraph,
	}
	ss.lines = append(ss.lines, dl)
	return dl
}

// RenderDiagnosticLine represents a single line in the rendered diagnostic output.
type RenderDiagnosticLine struct {
	line                 int
	status               LineStatus
	wireColumnMarks      []HintRuneMark
	codeColumnMarks      []HintRuneMark
	codeColumnMarkLevels []Level
	isHorizontalLine     bool
	isFirstLine          bool
	textLevel            Level
	codeOrText           string
}

func (ss *RenderDiagnosticLine) SetIsHorizontalLine(isHorizontalLine bool) {
	ss.isHorizontalLine = isHorizontalLine
}

func (ss *RenderDiagnosticLine) SetIsFirstLine(isFirstLine bool) {
	ss.isFirstLine = isFirstLine
}

func (ss *RenderDiagnosticLine) SetTextLevel(level Level) {
	ss.textLevel = level
}

func (ss *RenderDiagnosticLine) SetText(text string) {
	ss.codeOrText = text
}

func (ss *RenderDiagnosticLine) AddWireMark(mark HintRuneMark, n int) {
	if n <= 0 {
		return
	}
	// 预分配容量以减少内存重新分配
	if cap(ss.wireColumnMarks)-len(ss.wireColumnMarks) < n {
		newCap := len(ss.wireColumnMarks) + n
		newMarks := make([]HintRuneMark, len(ss.wireColumnMarks), newCap)
		copy(newMarks, ss.wireColumnMarks)
		ss.wireColumnMarks = newMarks
	}
	// 批量添加
	for i := 0; i < n; i++ {
		ss.wireColumnMarks = append(ss.wireColumnMarks, mark)
	}
}

func (ss *RenderDiagnosticLine) AddCodeMark(mark HintRuneMark, level Level, n int) {
	if n <= 0 {
		return
	}
	// 预分配容量以减少内存重新分配
	if cap(ss.codeColumnMarks)-len(ss.codeColumnMarks) < n {
		newCap := len(ss.codeColumnMarks) + n
		newMarks := make([]HintRuneMark, len(ss.codeColumnMarks), newCap)
		copy(newMarks, ss.codeColumnMarks)
		ss.codeColumnMarks = newMarks
		
		newLevels := make([]Level, len(ss.codeColumnMarkLevels), newCap)
		copy(newLevels, ss.codeColumnMarkLevels)
		ss.codeColumnMarkLevels = newLevels
	}
	// 批量添加
	for i := 0; i < n; i++ {
		ss.codeColumnMarks = append(ss.codeColumnMarks, mark)
		ss.codeColumnMarkLevels = append(ss.codeColumnMarkLevels, level)
	}
}

// RenderDevice defines the interface for rendering diagnostic groups.
type RenderDevice interface {
	WriteDiagnosticGroup(group *RenderDiagnosticGroup)
}

var _ RenderDevice = (*DefaultRenderDevice)(nil)

// DefaultRenderDevice provides the default implementation of RenderDevice.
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
	ss.writeText("\n")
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
	ss.writeText(": ")
	ss.writeText(diag.text)
	ss.writeText("\n")

	// 源码位置行
	ss.writeText(strings.Repeat(" ", lineNumberWidth+1))
	ss.writeText(ss.opt.GetMarkText(HintTextMarkPath))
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
		ss.writeRuneMark(HintRuneMarkVertical)
	case LineStatusBlockHead:
		ss.writeText(strings.Repeat(" ", lineNumberWidth+2))
		if line.isFirstLine {
			ss.writeRuneMark(HintRuneMarkBlock)
			ss.writeText(" ")
			ss.writeTextByLevel(line.textLevel.String(), line.textLevel)
			ss.writeText(fmt.Sprintf(": %s\n", line.codeOrText))
		} else {
			ss.writeRuneMark(HintRuneMarkVertical)
			ss.writeText(strings.Repeat(" ", len(line.textLevel.String())+3))
			ss.writeText(line.codeOrText)
			ss.writeText("\n")
		}
		return
	case LineStatusFold:
		foldMarkText := ss.opt.GetMarkText(HintTextMarkFold)
		if len(foldMarkText) > lineNumberWidth {
			foldMarkText = foldMarkText[:lineNumberWidth]
		}
		ss.writeText(fmt.Sprintf(" %*s ", lineNumberWidth, foldMarkText))
		ss.writeRuneMark(HintRuneMarkVertical)
	case LineStatusCode:
		ss.writeText(fmt.Sprintf(" %*d ", lineNumberWidth, line.line))
		ss.writeRuneMark(HintRuneMarkVertical)
	case LineStatusCodeModify:
		ss.writeTextByLineStatus(fmt.Sprintf(" %*d ", lineNumberWidth, line.line), LineStatusCodeModify)
		ss.writeRuneMarkByLineStatus(HintRuneMarkCodeModify, LineStatusCodeModify)
	case LineStatusCodeAdd:
		ss.writeTextByLineStatus(fmt.Sprintf(" %*d ", lineNumberWidth, line.line), LineStatusCodeAdd)
		ss.writeRuneMarkByLineStatus(HintRuneMarkCodeAdd, LineStatusCodeAdd)
	}

	if len(line.wireColumnMarks) == 0 && len(line.codeColumnMarks) == 0 && len(line.codeOrText) == 0 {
		ss.writeText("\n")
		return
	}

	ss.writeRuneMark(HintRuneMarkSpace)

	// 连线列
	for _, mark := range line.wireColumnMarks {
		ss.writeRuneMark(mark)
	}

	// 分割列
	if line.isHorizontalLine {
		ss.writeRuneMark(HintRuneMarkHorizontal)
	} else {
		ss.writeRuneMark(HintRuneMarkSpace)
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
			if line.textLevel == LevelNone {
				ss.writeText(line.codeOrText)
			} else {
				ss.writeTextByLevel(line.textLevel.String(), line.textLevel)
				ss.writeText(fmt.Sprintf(": %s", line.codeOrText))
			}
		} else if line.status == LineStatusGraph {
			// 一定是带文本的行，且不是第一行
			if line.textLevel != LevelNone {
				ss.writeText("  ")
			}
			ss.writeText(strings.Repeat(" ", len(line.textLevel.String())+1))
			ss.writeText(line.codeOrText)
		} else {
			// 一定是代码行
			ss.writeTextByLineStatus(line.codeOrText, line.status)
		}
	}
	ss.writeText("\n")
}

func (ss *DefaultRenderDevice) writeTextByLevel(text string, level Level) {
	color := ss.opt.GetLevelColor(level)
	ss.writeColorText(text, color)
}

func (ss *DefaultRenderDevice) writeTextByLineStatus(text string, status LineStatus) {
	color := ss.opt.GetLineStatusColor(status)
	ss.writeColorText(text, color)
}

func (ss *DefaultRenderDevice) writeRuneMarkByLevel(mark HintRuneMark, level Level) {
	ss.writeTextByLevel(string(ss.opt.GetMarkRune(mark)), level)
}

func (ss *DefaultRenderDevice) writeRuneMarkByLineStatus(mark HintRuneMark, status LineStatus) {
	ss.writeTextByLineStatus(string(ss.opt.GetMarkRune(mark)), status)
}

func (ss *DefaultRenderDevice) writeRuneMark(mark HintRuneMark) {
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
	case RenderColorNone:
		// RenderColorNone is handled before the switch, so this should not happen
		ss.writeText("0m")
	default:
		// Fallback to reset color for unknown color values
		ss.writeText("0m")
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
	scanner := bufio.NewScanner(strings.NewReader(ss.buffer.String()))

	for scanner.Scan() {
		_, _ = ss.w.WriteString(strings.TrimRight(scanner.Text(), " \t\v\f\r\n"))
		_, _ = ss.w.WriteString("\n")
	}

	ss.buffer.Reset()
}

// NewRenderDevice creates a new DefaultRenderDevice that writes to os.Stdout.
func NewRenderDevice() *DefaultRenderDevice {
	return NewDefaultRenderDevice(os.Stdout, DefaultRenderOption)
}

// NewDefaultRenderDevice creates a new DefaultRenderDevice with the specified writer and options.
func NewDefaultRenderDevice(w io.StringWriter, opt RenderOption) *DefaultRenderDevice {
	return &DefaultRenderDevice{w: w, opt: opt, buffer: &strings.Builder{}}
}
