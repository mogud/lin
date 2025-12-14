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

func (d defaultRenderOption) GetLevelColor(level Level) RenderColor {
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

func (d defaultRenderOption) GetLineStatusColor(status LineStatus) RenderColor {
	switch status {
	case LineStatusCodeModify:
		return RenderColorYellow
	case LineStatusCodeAdd:
		return RenderColorGreen
	default:
		return RenderColorNone
	}
}

func (d defaultRenderOption) GetMarkRune(mark HintRuneMark) rune {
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

func (d defaultRenderOption) GetMarkText(mark HintTextMark) string {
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
func (g *RenderDiagnosticGroup) AddRenderDiagnostic(level Level, codeIndex int, path string, line int, column int, text string) *RenderDiagnostic {
	renderDiag := &RenderDiagnostic{
		level:     level,
		codeIndex: codeIndex,
		path:      path,
		line:      line,
		column:    column,
		text:      text,
	}
	g.diagnostics = append(g.diagnostics, renderDiag)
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

func (r *RenderDiagnostic) AddEmptyLine() {
	r.lines = append(r.lines, &RenderDiagnosticLine{
		status: LineStatusGraph,
	})
}

func (r *RenderDiagnostic) AddBlockHead(firstLine bool, textLevel Level, text string) {
	r.lines = append(r.lines, &RenderDiagnosticLine{
		status:      LineStatusBlockHead,
		isFirstLine: firstLine,
		textLevel:   textLevel,
		codeOrText:  text,
	})
}

func (r *RenderDiagnostic) AddFoldLine() *RenderDiagnosticLine {
	dl := &RenderDiagnosticLine{
		status: LineStatusFold,
	}
	r.lines = append(r.lines, dl)
	return dl
}

func (r *RenderDiagnostic) AddCodeLine(line int, status LineStatus, code string) *RenderDiagnosticLine {
	dl := &RenderDiagnosticLine{
		line:       line,
		status:     status,
		codeOrText: code,
	}
	r.lines = append(r.lines, dl)
	return dl
}

func (r *RenderDiagnostic) AddGraphLine() *RenderDiagnosticLine {
	dl := &RenderDiagnosticLine{
		status: LineStatusGraph,
	}
	r.lines = append(r.lines, dl)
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

func (l *RenderDiagnosticLine) SetIsHorizontalLine(isHorizontalLine bool) {
	l.isHorizontalLine = isHorizontalLine
}

func (l *RenderDiagnosticLine) SetIsFirstLine(isFirstLine bool) {
	l.isFirstLine = isFirstLine
}

func (l *RenderDiagnosticLine) SetTextLevel(level Level) {
	l.textLevel = level
}

func (l *RenderDiagnosticLine) SetText(text string) {
	l.codeOrText = text
}

func (l *RenderDiagnosticLine) AddWireMark(mark HintRuneMark, n int) {
	if n <= 0 {
		return
	}
	// Pre-allocate capacity to reduce memory reallocation
	if cap(l.wireColumnMarks)-len(l.wireColumnMarks) < n {
		newCap := len(l.wireColumnMarks) + n
		newMarks := make([]HintRuneMark, len(l.wireColumnMarks), newCap)
		copy(newMarks, l.wireColumnMarks)
		l.wireColumnMarks = newMarks
	}
	// Batch add
	for i := 0; i < n; i++ {
		l.wireColumnMarks = append(l.wireColumnMarks, mark)
	}
}

func (l *RenderDiagnosticLine) AddCodeMark(mark HintRuneMark, level Level, n int) {
	if n <= 0 {
		return
	}
	// Pre-allocate capacity to reduce memory reallocation
	if cap(l.codeColumnMarks)-len(l.codeColumnMarks) < n {
		newCap := len(l.codeColumnMarks) + n
		newMarks := make([]HintRuneMark, len(l.codeColumnMarks), newCap)
		copy(newMarks, l.codeColumnMarks)
		l.codeColumnMarks = newMarks

		newLevels := make([]Level, len(l.codeColumnMarkLevels), newCap)
		copy(newLevels, l.codeColumnMarkLevels)
		l.codeColumnMarkLevels = newLevels
	}
	// Batch add
	for i := 0; i < n; i++ {
		l.codeColumnMarks = append(l.codeColumnMarks, mark)
		l.codeColumnMarkLevels = append(l.codeColumnMarkLevels, level)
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

func (d *DefaultRenderDevice) WriteDiagnosticGroup(group *RenderDiagnosticGroup) {
	lineNumberWidth := group.lineNumberWidth
	if lineNumberWidth < 3 {
		lineNumberWidth = 3
	}

	for _, diagnostic := range group.diagnostics {
		d.writeDiagnostic(lineNumberWidth, diagnostic)
	}
	d.writeText("\n")
	d.flush()
}

func (d *DefaultRenderDevice) writeDiagnostic(lineNumberWidth int, diag *RenderDiagnostic) {
	// First line
	var firstLineHead string
	if diag.codeIndex != 0 {
		firstLineHead = fmt.Sprintf("%s[%d]", diag.level, diag.codeIndex)
	} else {
		firstLineHead = diag.level.String()
	}
	d.writeTextByLevel(firstLineHead, diag.level)
	d.writeText(": ")
	d.writeText(diag.text)
	d.writeText("\n")

	// Source location line
	d.writeText(strings.Repeat(" ", lineNumberWidth+1))
	d.writeText(d.opt.GetMarkText(HintTextMarkPath))
	sourcePath := diag.path
	if len(sourcePath) == 0 {
		sourcePath = "[Memory]"
	}
	d.writeText(fmt.Sprintf(" %s:%d:%d\n", sourcePath, diag.line, diag.column))

	// Other lines
	for _, line := range diag.lines {
		d.writeDiagnosticLine(lineNumberWidth, line)
	}
}

func (d *DefaultRenderDevice) writeDiagnosticLine(lineNumberWidth int, line *RenderDiagnosticLine) {
	// Line number and status column
	switch line.status {
	case LineStatusGraph:
		d.writeText(strings.Repeat(" ", lineNumberWidth+2))
		d.writeRuneMark(HintRuneMarkVertical)
	case LineStatusBlockHead:
		d.writeText(strings.Repeat(" ", lineNumberWidth+2))
		if line.isFirstLine {
			d.writeRuneMark(HintRuneMarkBlock)
			d.writeText(" ")
			d.writeTextByLevel(line.textLevel.String(), line.textLevel)
			d.writeText(fmt.Sprintf(": %s\n", line.codeOrText))
		} else {
			d.writeRuneMark(HintRuneMarkVertical)
			d.writeText(strings.Repeat(" ", len(line.textLevel.String())+3))
			d.writeText(line.codeOrText)
			d.writeText("\n")
		}
		return
	case LineStatusFold:
		foldMarkText := d.opt.GetMarkText(HintTextMarkFold)
		if len(foldMarkText) > lineNumberWidth {
			foldMarkText = foldMarkText[:lineNumberWidth]
		}
		d.writeText(fmt.Sprintf(" %*s ", lineNumberWidth, foldMarkText))
		d.writeRuneMark(HintRuneMarkVertical)
	case LineStatusCode:
		d.writeText(fmt.Sprintf(" %*d ", lineNumberWidth, line.line))
		d.writeRuneMark(HintRuneMarkVertical)
	case LineStatusCodeModify:
		d.writeTextByLineStatus(fmt.Sprintf(" %*d ", lineNumberWidth, line.line), LineStatusCodeModify)
		d.writeRuneMarkByLineStatus(HintRuneMarkCodeModify, LineStatusCodeModify)
	case LineStatusCodeAdd:
		d.writeTextByLineStatus(fmt.Sprintf(" %*d ", lineNumberWidth, line.line), LineStatusCodeAdd)
		d.writeRuneMarkByLineStatus(HintRuneMarkCodeAdd, LineStatusCodeAdd)
	}

	if len(line.wireColumnMarks) == 0 && len(line.codeColumnMarks) == 0 && len(line.codeOrText) == 0 {
		d.writeText("\n")
		return
	}

	d.writeRuneMark(HintRuneMarkSpace)

	// Wire column
	for _, mark := range line.wireColumnMarks {
		d.writeRuneMark(mark)
	}

	// Separator column
	if line.isHorizontalLine {
		d.writeRuneMark(HintRuneMarkHorizontal)
	} else {
		d.writeRuneMark(HintRuneMarkSpace)
	}

	// Code column
	for idx, mark := range line.codeColumnMarks {
		d.writeRuneMarkByLevel(mark, line.codeColumnMarkLevels[idx])
	}

	// Lines with code or text
	if len(line.codeOrText) > 0 {
		if line.isFirstLine {
			// Must be a line with text, and it's the first line
			d.writeText(" ")
			if line.textLevel == LevelNone {
				d.writeText(line.codeOrText)
			} else {
				d.writeTextByLevel(line.textLevel.String(), line.textLevel)
				d.writeText(fmt.Sprintf(": %s", line.codeOrText))
			}
		} else if line.status == LineStatusGraph {
			// Must be a line with text, and it's not the first line
			if line.textLevel != LevelNone {
				d.writeText("  ")
			}
			d.writeText(strings.Repeat(" ", len(line.textLevel.String())+1))
			d.writeText(line.codeOrText)
		} else {
			// Must be a code line
			d.writeTextByLineStatus(line.codeOrText, line.status)
		}
	}
	d.writeText("\n")
}

func (d *DefaultRenderDevice) writeTextByLevel(text string, level Level) {
	color := d.opt.GetLevelColor(level)
	d.writeColorText(text, color)
}

func (d *DefaultRenderDevice) writeTextByLineStatus(text string, status LineStatus) {
	color := d.opt.GetLineStatusColor(status)
	d.writeColorText(text, color)
}

func (d *DefaultRenderDevice) writeRuneMarkByLevel(mark HintRuneMark, level Level) {
	d.writeTextByLevel(string(d.opt.GetMarkRune(mark)), level)
}

func (d *DefaultRenderDevice) writeRuneMarkByLineStatus(mark HintRuneMark, status LineStatus) {
	d.writeTextByLineStatus(string(d.opt.GetMarkRune(mark)), status)
}

func (d *DefaultRenderDevice) writeRuneMark(mark HintRuneMark) {
	d.writeText(string(d.opt.GetMarkRune(mark)))
}

func (d *DefaultRenderDevice) writeColorText(text string, color RenderColor) {
	if color == RenderColorNone {
		d.writeText(text)
		return
	}

	// Write the start part of ANSI escape code for subsequent color specification.
	d.writeText("\x1b[")
	// Select the corresponding ANSI escape code based on the provided color parameter for color setting.
	switch color {
	case RenderColorBlack:
		d.writeText("30m")
	case RenderColorRed:
		d.writeText("31m")
	case RenderColorGreen:
		d.writeText("32m")
	case RenderColorYellow:
		d.writeText("33m")
	case RenderColorBlue:
		d.writeText("34m")
	case RenderColorMagenta:
		d.writeText("35m")
	case RenderColorCyan:
		d.writeText("36m")
	case RenderColorWhite:
		d.writeText("37m")
	case RenderColorBrightBlack:
		d.writeText("90m")
	case RenderColorBrightRed:
		d.writeText("91m")
	case RenderColorBrightGreen:
		d.writeText("92m")
	case RenderColorBrightYellow:
		d.writeText("93m")
	case RenderColorBrightBlue:
		d.writeText("94m")
	case RenderColorBrightMagenta:
		d.writeText("95m")
	case RenderColorBrightCyan:
		d.writeText("96m")
	case RenderColorBrightWhite:
		d.writeText("97m")
	case RenderColorNone:
		// RenderColorNone is handled before the switch, so this should not happen
		d.writeText("0m")
	default:
		// Fallback to reset color for unknown color values
		d.writeText("0m")
	}
	// Output the actual text content.
	d.writeText(text)
	// Write ANSI escape code to reset text color.
	d.writeText("\x1b[0m")
}

func (d *DefaultRenderDevice) writeText(text string) {
	d.buffer.WriteString(text)
}

func (d *DefaultRenderDevice) flush() {
	scanner := bufio.NewScanner(strings.NewReader(d.buffer.String()))

	for scanner.Scan() {
		_, _ = d.w.WriteString(strings.TrimRight(scanner.Text(), " \t\v\f\r\n"))
		_, _ = d.w.WriteString("\n")
	}

	d.buffer.Reset()
}

// NewRenderDevice creates a new DefaultRenderDevice that writes to os.Stdout.
func NewRenderDevice() *DefaultRenderDevice {
	return NewDefaultRenderDevice(os.Stdout, DefaultRenderOption)
}

// NewDefaultRenderDevice creates a new DefaultRenderDevice with the specified writer and options.
func NewDefaultRenderDevice(w io.StringWriter, opt RenderOption) *DefaultRenderDevice {
	return &DefaultRenderDevice{w: w, opt: opt, buffer: &strings.Builder{}}
}
