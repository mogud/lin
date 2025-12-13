package diagnostic

import (
	"github.com/mogud/lin/lib/container"
)

// DiagnosticRenderer handles the rendering of diagnostics.
// It separates rendering logic from the Diagnostic data structure.
type DiagnosticRenderer struct{}

// NewDiagnosticRenderer creates a new DiagnosticRenderer.
func NewDiagnosticRenderer() *DiagnosticRenderer {
	return &DiagnosticRenderer{}
}

// RenderDiagnostic renders a single diagnostic to the render target.
func (r *DiagnosticRenderer) RenderDiagnostic(
	d *Diagnostic,
	renderTarget *RenderDiagnosticGroup,
	lineNumberWidth int,
) error {
	if d == nil {
		return ErrNilDiagnostic
	}

	if err := d.Validate(); err != nil {
		return err
	}

	r.renderDiagnostic(renderTarget, d, lineNumberWidth)
	return nil
}

// renderDiagnostic is the internal rendering method.
func (r *DiagnosticRenderer) renderDiagnostic(
	renderTarget *RenderDiagnosticGroup,
	d *Diagnostic,
	lineNumberWidth int,
) {
	renderDiag := renderTarget.AddRenderDiagnostic(
		d.GetPrimaryLevel(),
		d.CodeIndex,
		d.Source.GetPath(),
		d.GetMinLine(),
		d.GetMinColumn(),
		d.Text,
	)

	previousBlockHasCode := r.renderBlockBody(renderDiag, d.Hints, d.Source, false)
	for _, block := range d.Blocks {
		// If the previous diagnostic block has code, add an empty line
		if previousBlockHasCode {
			renderDiag.AddEmptyLine()
		}

		blockLevel := block.Message.Level
		for idx, text := range block.Message.Texts {
			if idx == 0 {
				renderDiag.AddBlockHead(true, blockLevel, text)
			} else {
				renderDiag.AddBlockHead(false, blockLevel, text)
			}
		}

		blockSource := block.GetSource(d.Source)
		previousBlockHasCode = r.renderBlockBody(renderDiag, block.Hints, blockSource, block.Source != nil)
	}
}

// renderBlockBody renders the body of a code block.
func (r *DiagnosticRenderer) renderBlockBody(
	renderDiag *RenderDiagnostic,
	hints []*Hint,
	source Source,
	fullSource bool,
) bool {
	linesInfo := newReportLinesInfo(hints, source, fullSource)

	// Write empty line before code block
	if len(linesInfo.keyLines) > 0 {
		renderDiag.AddEmptyLine()
	}

	// Calculate the wire column width needed for the entire code block
	wireColumnsWidth := 0
	// Record currently unresolved hints, i.e., hints that haven't reached their end line yet
	unresolvedHintInfos := container.NewLinkedList[*hintInfo]()
	// Calculate the wire column width needed for the entire code block, excluding separator spaces
	for _, line := range linesInfo.keyLines {
		wireColumnsWidth = max(wireColumnsWidth, linesInfo.addRangeStartHintInfo(unresolvedHintInfos, line.Line))
		linesInfo.removeRangeEndHintInfo(unresolvedHintInfos, line.Line)
	}

	unresolvedHintInfos.Clear()
	for _, line := range linesInfo.keyLines {
		// There are fold lines above the current line
		if linesInfo.hasFoldLinesAbove[line.Line] {
			renderFoldLine := renderDiag.AddFoldLine()
			r.renderWireColumns(renderFoldLine, line, linesInfo, unresolvedHintInfos, -1, wireColumnsWidth)
		}

		// Write code line
		renderCodeLine := renderDiag.AddCodeLine(line.Line, line.LineStatus, line.Text[linesInfo.commonLeadingSpaceCount:])

		// Wire columns in the middle
		r.renderWireColumns(renderCodeLine, line, linesInfo, unresolvedHintInfos, -1, wireColumnsWidth)

		// Check if it's a pure code line, i.e., a line without hints
		if len(linesInfo.lineHintInfos[line.Line]) == 0 {
			continue
		}

		// Write hint position annotation line
		renderMarkLine := renderDiag.AddGraphLine()

		r.renderWireColumns(renderMarkLine, line, linesInfo, unresolvedHintInfos, -1, wireColumnsWidth)

		r.renderCodeColumnsOfMarkLine(renderMarkLine, line, linesInfo)

		// Add range columns to the unresolved linked list
		linesInfo.addRangeStartHintInfo(unresolvedHintInfos, line.Line)

		// Write remaining lines
		r.renderDrawLines(renderDiag, line, linesInfo, unresolvedHintInfos, wireColumnsWidth)

		// Remove hints resolved on this line
		linesInfo.removeRangeEndHintInfo(unresolvedHintInfos, line.Line)
	}
	return len(linesInfo.keyLines) > 0
}

// renderDrawLines renders the draw lines for a code line.
func (r *DiagnosticRenderer) renderDrawLines(
	renderDiag *RenderDiagnostic,
	line *Line,
	linesInfo *reportLinesInfo,
	unresolvedHintInfos *container.LinkedList[*hintInfo],
	wireColumnsWidth int,
) {
	drawLineCount := linesInfo.drawLineCount[line.Line]
	for currentDrawLineOffset := 0; currentDrawLineOffset < drawLineCount; currentDrawLineOffset++ {
		renderGraphLine := renderDiag.AddGraphLine()

		r.renderWireColumns(renderGraphLine, line, linesInfo, unresolvedHintInfos, currentDrawLineOffset, wireColumnsWidth)

		r.renderCodeColumnsOfGraphLine(renderGraphLine, line, linesInfo, unresolvedHintInfos, currentDrawLineOffset)
	}
}

// renderWireColumns renders the wire columns for a render line.
func (r *DiagnosticRenderer) renderWireColumns(
	renderLine *RenderDiagnosticLine,
	line *Line,
	linesInfo *reportLinesInfo,
	unresolvedHintInfos *container.LinkedList[*hintInfo],
	currentDrawLineOffset int,
	wireColumnsWidth int,
) {
	if wireColumnsWidth == 0 {
		return
	}

	wireColumnIndexer := 0
	// The wire indicator column of the current draw line; if it exists, it means the current line must have a horizontal line
	currentDrawLineHintInfo := linesInfo.drawHintInfos[line.Line][currentDrawLineOffset]
	renderLine.SetIsHorizontalLine(currentDrawLineHintInfo != nil)

	for node := unresolvedHintInfos.GetFirst(); node != nil; node = node.GetNext() {
		targetHintInfo := node.Get()

		// Handle the case where the target column is on the right
		wireColumnIndexer = r.handleWireColumnGap(
			renderLine, targetHintInfo, currentDrawLineHintInfo, wireColumnIndexer)

		// Determine the mark for the current column
		mark := r.determineWireMark(
			targetHintInfo, currentDrawLineHintInfo, line, currentDrawLineOffset, wireColumnIndexer)

		renderLine.AddWireMark(mark, 1)
		wireColumnIndexer = targetHintInfo.wireColumnOffset + 1
	}

	// Fill remaining columns
	r.fillRemainingWireColumns(renderLine, currentDrawLineHintInfo, wireColumnIndexer, wireColumnsWidth)
}

// handleWireColumnGap handles the case where the target column is on the right, returns the updated wireColumnIndexer
func (r *DiagnosticRenderer) handleWireColumnGap(
	renderLine *RenderDiagnosticLine,
	targetHintInfo *hintInfo,
	currentDrawLineHintInfo *hintInfo,
	wireColumnIndexer int,
) int {
	if targetHintInfo.wireColumnOffset <= wireColumnIndexer {
		return wireColumnIndexer
	}

	var mark HintRuneMark
	if currentDrawLineHintInfo != nil && targetHintInfo.wireColumnOffset > currentDrawLineHintInfo.wireColumnOffset {
		mark = HintRuneMarkHorizontal
	} else {
		mark = HintRuneMarkSpace
	}

	gap := targetHintInfo.wireColumnOffset - wireColumnIndexer
	renderLine.AddWireMark(mark, gap)
	return targetHintInfo.wireColumnOffset
}

// determineWireMark determines the wire mark for the current column
func (r *DiagnosticRenderer) determineWireMark(
	targetHintInfo *hintInfo,
	currentDrawLineHintInfo *hintInfo,
	line *Line,
	currentDrawLineOffset int,
	wireColumnIndexer int,
) HintRuneMark {
	if currentDrawLineHintInfo != nil {
		return r.determineWireMarkWithCurrentHint(
			targetHintInfo, currentDrawLineHintInfo, line, currentDrawLineOffset, wireColumnIndexer)
	}
	return r.determineWireMarkWithoutCurrentHint(targetHintInfo, line, currentDrawLineOffset)
}

// determineWireMarkWithCurrentHint determines the mark when there is a hint for the current draw line
func (r *DiagnosticRenderer) determineWireMarkWithCurrentHint(
	targetHintInfo *hintInfo,
	currentDrawLineHintInfo *hintInfo,
	line *Line,
	currentDrawLineOffset int,
	wireColumnIndexer int,
) HintRuneMark {
	// It's the current hint
	if targetHintInfo.wireColumnOffset == currentDrawLineHintInfo.wireColumnOffset {
		if targetHintInfo.isRangeStart(line.Line) {
			return HintRuneMarkDownRight
		}
		return HintRuneMarkUpRight
	}

	// It's not the current hint, check if there's a cross
	crossColumnOffset, crossLineOffset := currentDrawLineHintInfo.getLineCrossPosition(targetHintInfo, line.Line)
	if crossColumnOffset >= 0 {
		// There's a cross on the current code line
		if wireColumnIndexer == crossColumnOffset {
			return HintRuneMarkCross
		}
		// Target hint is ending, and current draw line is greater than cross line
		if targetHintInfo.isRangeEnd(line.Line) && currentDrawLineOffset > crossLineOffset {
			return HintRuneMarkSpace
		}
		return HintRuneMarkVertical
	}

	// No cross on the current code line
	if targetHintInfo.wireColumnOffset > currentDrawLineHintInfo.wireColumnOffset {
		return HintRuneMarkHorizontal
	}

	return HintRuneMarkVertical
}

// determineWireMarkWithoutCurrentHint determines the mark when there is no hint for the current draw line
func (r *DiagnosticRenderer) determineWireMarkWithoutCurrentHint(
	targetHintInfo *hintInfo,
	line *Line,
	currentDrawLineOffset int,
) HintRuneMark {
	// Cases that need to draw vertical lines
	if currentDrawLineOffset < 0 ||
		!targetHintInfo.canResolve(line.Line) ||
		(targetHintInfo.isRangeEnd(line.Line) && targetHintInfo.endDrawLineOffset > currentDrawLineOffset) ||
		targetHintInfo.isRangeStart(line.Line) {
		return HintRuneMarkVertical
	}
	return HintRuneMarkSpace
}

// fillRemainingWireColumns fills the remaining wire columns
func (r *DiagnosticRenderer) fillRemainingWireColumns(
	renderLine *RenderDiagnosticLine,
	currentDrawLineHintInfo *hintInfo,
	wireColumnIndexer int,
	wireColumnsWidth int,
) {
	remaining := wireColumnsWidth - wireColumnIndexer
	if remaining <= 0 {
		return
	}

	if currentDrawLineHintInfo == nil {
		renderLine.AddWireMark(HintRuneMarkSpace, remaining)
	} else {
		renderLine.AddWireMark(HintRuneMarkHorizontal, remaining)
	}
}

// renderCodeColumnsOfMarkLine renders the code columns for a mark line.
func (r *DiagnosticRenderer) renderCodeColumnsOfMarkLine(
	renderLine *RenderDiagnosticLine,
	line *Line,
	linesInfo *reportLinesInfo,
) {
	hintSourceOffset := line.Offset + linesInfo.commonLeadingSpaceCount
	for _, hintInfo := range linesInfo.lineHintInfos[line.Line] {
		mark := r.getHintMark(hintInfo)
		hintSourceOffset = r.addCodeMarkForHint(renderLine, hintInfo, line, mark, hintSourceOffset)
	}
}

// getHintMark gets the mark type for a hint
func (r *DiagnosticRenderer) getHintMark(hintInfo *hintInfo) HintRuneMark {
	if hintInfo.primary {
		return HintRuneMarkPrimary
	}
	return HintRuneMarkSecondary
}

// addCodeMarkForHint adds code marks for a hint, returns the updated hintSourceOffset
func (r *DiagnosticRenderer) addCodeMarkForHint(
	renderLine *RenderDiagnosticLine,
	hintInfo *hintInfo,
	line *Line,
	mark HintRuneMark,
	hintSourceOffset int,
) int {
	if hintInfo.isRangeStart(line.Line) {
		renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, hintInfo.startOffset-hintSourceOffset)
		renderLine.AddCodeMark(mark, hintInfo.hint.Level, 1)
		return hintInfo.startOffset + 1
	}

	if hintInfo.isRangeEnd(line.Line) {
		renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, hintInfo.endOffset-1-hintSourceOffset)
		renderLine.AddCodeMark(mark, hintInfo.hint.Level, 1)
		return hintInfo.endOffset
	}

	// Single-line hint
	renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, hintInfo.startOffset-hintSourceOffset)
	renderLine.AddCodeMark(mark, hintInfo.hint.Level, hintInfo.endOffset-hintInfo.startOffset)
	return hintInfo.endOffset
}

// renderCodeColumnsOfGraphLine renders the code columns for a graph line.
func (r *DiagnosticRenderer) renderCodeColumnsOfGraphLine(
	renderLine *RenderDiagnosticLine,
	line *Line,
	linesInfo *reportLinesInfo,
	unresolvedHintInfos *container.LinkedList[*hintInfo],
	currentDrawLineOffset int,
) {
	// The wire hint column of the current draw line; if it exists, it means the current line must have a horizontal line
	currentDrawLineHintInfo := linesInfo.drawHintInfos[line.Line][currentDrawLineOffset]
	// Whether we have already passed the column where the current draw line hint is located
	isPassCurrentDrawLineHint := false
	// The write index for code columns
	codeColumnIndexer := 0

	for _, targetHintInfo := range linesInfo.lineHintInfos[line.Line] {
		drawLineOffset := targetHintInfo.getResolveLineOffset(line.Line) - line.Offset - linesInfo.commonLeadingSpaceCount

		// Handle the case where the target column is on the right
		codeColumnIndexer = r.handleCodeColumnGap(
			renderLine, targetHintInfo, currentDrawLineHintInfo, drawLineOffset, codeColumnIndexer, isPassCurrentDrawLineHint)

		// Update whether we have passed the current draw line hint
		if targetHintInfo == currentDrawLineHintInfo {
			isPassCurrentDrawLineHint = true
		}

		// Process the mark for the current hint
		shouldBreak := r.processCodeColumnHint(
			renderLine, targetHintInfo, currentDrawLineHintInfo, line, currentDrawLineOffset, isPassCurrentDrawLineHint)
		if shouldBreak {
			break
		}

		codeColumnIndexer += 1
	}
}

// handleCodeColumnGap handles gaps between code columns
func (r *DiagnosticRenderer) handleCodeColumnGap(
	renderLine *RenderDiagnosticLine,
	targetHintInfo *hintInfo,
	currentDrawLineHintInfo *hintInfo,
	drawLineOffset int,
	codeColumnIndexer int,
	isPassCurrentDrawLineHint bool,
) int {
	gap := drawLineOffset - codeColumnIndexer
	if gap <= 0 {
		return codeColumnIndexer
	}

	var mark HintRuneMark
	if currentDrawLineHintInfo != nil && !isPassCurrentDrawLineHint {
		mark = HintRuneMarkHorizontal
	} else {
		mark = HintRuneMarkSpace
	}

	renderLine.AddCodeMark(mark, LevelNone, gap)
	return drawLineOffset
}

// processCodeColumnHint processes the hint mark for code columns, returns whether the loop should break
func (r *DiagnosticRenderer) processCodeColumnHint(
	renderLine *RenderDiagnosticLine,
	targetHintInfo *hintInfo,
	currentDrawLineHintInfo *hintInfo,
	line *Line,
	currentDrawLineOffset int,
	isPassCurrentDrawLineHint bool,
) bool {
	if currentDrawLineHintInfo == nil {
		return r.processCodeColumnWithoutCurrentHint(renderLine, targetHintInfo, line, currentDrawLineOffset)
	}

	if currentDrawLineHintInfo == targetHintInfo {
		return r.processCodeColumnCurrentHint(renderLine, targetHintInfo, line, currentDrawLineOffset)
	}

	if isPassCurrentDrawLineHint {
		return r.processCodeColumnRightOfCurrentHint(renderLine, targetHintInfo, currentDrawLineHintInfo, line, currentDrawLineOffset)
	}

	r.processCodeColumnLeftOfCurrentHint(renderLine, targetHintInfo, currentDrawLineHintInfo, line)
	return false
}

// processCodeColumnWithoutCurrentHint handles the case where there is no hint for the current draw line
func (r *DiagnosticRenderer) processCodeColumnWithoutCurrentHint(
	renderLine *RenderDiagnosticLine,
	targetHintInfo *hintInfo,
	line *Line,
	currentDrawLineOffset int,
) bool {
	if targetHintInfo.textLineCount == 0 || targetHintInfo.isRangeStart(line.Line) {
		renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 1)
		return false
	}

	if currentDrawLineOffset < targetHintInfo.endDrawLineOffset {
		renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
		return false
	}

	// Process text columns
	r.renderWireColumnsText(renderLine, currentDrawLineOffset, targetHintInfo)
	return true
}

// processCodeColumnCurrentHint handles the case of the current hint
func (r *DiagnosticRenderer) processCodeColumnCurrentHint(
	renderLine *RenderDiagnosticLine,
	targetHintInfo *hintInfo,
	line *Line,
	currentDrawLineOffset int,
) bool {
	// The column has a wire connection, so it must not be a single-line column
	if targetHintInfo.isRangeEnd(line.Line) && targetHintInfo.textLineCount > 0 {
		r.renderWireColumnsText(renderLine, currentDrawLineOffset, targetHintInfo)
		return true
	}

	renderLine.AddCodeMark(HintRuneMarkUpLeft, LevelNone, 1)
	return false
}

// processCodeColumnRightOfCurrentHint handles the case where it's to the right of the wire column
func (r *DiagnosticRenderer) processCodeColumnRightOfCurrentHint(
	renderLine *RenderDiagnosticLine,
	targetHintInfo *hintInfo,
	currentDrawLineHintInfo *hintInfo,
	line *Line,
	currentDrawLineOffset int,
) bool {
	if targetHintInfo.isRangeEnd(line.Line) {
		if currentDrawLineHintInfo.isRangeStart(line.Line) || currentDrawLineOffset < targetHintInfo.endDrawLineOffset {
			renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
		} else {
			renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 1)
		}
		return false
	}

	if targetHintInfo.isRangeStart(line.Line) {
		renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
		return false
	}

	if targetHintInfo.textLineCount == 0 {
		renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 1)
		return false
	}

	if targetHintInfo.endDrawLineOffset+targetHintInfo.textLineCount <= currentDrawLineOffset {
		return true
	}

	if targetHintInfo.endDrawLineOffset > currentDrawLineOffset {
		renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
		return false
	}

	r.renderWireColumnsText(renderLine, currentDrawLineOffset, targetHintInfo)
	return true
}

// processCodeColumnLeftOfCurrentHint handles the case where it's to the left of the wire column
func (r *DiagnosticRenderer) processCodeColumnLeftOfCurrentHint(
	renderLine *RenderDiagnosticLine,
	targetHintInfo *hintInfo,
	currentDrawLineHintInfo *hintInfo,
	line *Line,
) {
	if currentDrawLineHintInfo.isRangeEnd(line.Line) {
		shouldCross := (targetHintInfo.isRangeStart(line.Line) && targetHintInfo.startDrawLineOffset > currentDrawLineHintInfo.endDrawLineOffset) ||
			(!targetHintInfo.isRangeStart(line.Line) && targetHintInfo.endDrawLineOffset > currentDrawLineHintInfo.endDrawLineOffset)

		if shouldCross {
			renderLine.AddCodeMark(HintRuneMarkCross, LevelNone, 1)
		} else {
			renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
		}
	} else {
		shouldCross := targetHintInfo.textLineCount > 0 &&
			!targetHintInfo.isRangeStart(line.Line) &&
			targetHintInfo.endDrawLineOffset > currentDrawLineHintInfo.startDrawLineOffset

		if shouldCross {
			renderLine.AddCodeMark(HintRuneMarkCross, LevelNone, 1)
		} else {
			renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
		}
	}
}

// textLineInfo stores information about a text line
type textLineInfo struct {
	isFirstLineOfAllMessages      bool
	isStartLineOfLastMessage      bool
	isAfterStartLineOfLastMessage bool
	isIntermediateStartLine       bool
	text                          string
	level                         Level
	isFirstLine                   bool
}

// renderWireColumnsText renders the text for wire columns.
func (r *DiagnosticRenderer) renderWireColumnsText(
	renderLine *RenderDiagnosticLine,
	currentDrawLineOffset int,
	hintInfo *hintInfo,
) {
	lineInfo := r.findTextLineInfo(hintInfo, currentDrawLineOffset)
	r.renderTextLineMarks(renderLine, hintInfo, lineInfo)
}

// findTextLineInfo finds information about a text line
func (r *DiagnosticRenderer) findTextLineInfo(hintInfo *hintInfo, currentDrawLineOffset int) textLineInfo {
	lineDelta := currentDrawLineOffset - hintInfo.endDrawLineOffset
	hintMessageCount := len(hintInfo.hint.Messages)

	for i := 0; i < hintMessageCount; i++ {
		message := hintInfo.hint.Messages[i]
		for j := 0; j < len(message.Texts); j++ {
			if lineDelta == 0 {
				level := message.Level
				if level == LevelNone {
					level = hintInfo.hint.Level
				}

				return textLineInfo{
					isFirstLineOfAllMessages:      j == 0 && i == 0,
					isStartLineOfLastMessage:      j == 0 && i == hintMessageCount-1,
					isAfterStartLineOfLastMessage: j > 0 && i == hintMessageCount-1,
					isIntermediateStartLine:       j == 0 && i > 0 && i < hintMessageCount-1,
					text:                          message.Texts[j],
					level:                         level,
					isFirstLine:                   j == 0,
				}
			}
			lineDelta--
		}
	}

	// Default return (should not reach here)
	return textLineInfo{}
}

// renderTextLineMarks renders the marks for a text line
func (r *DiagnosticRenderer) renderTextLineMarks(
	renderLine *RenderDiagnosticLine,
	hintInfo *hintInfo,
	lineInfo textLineInfo,
) {
	renderLine.SetIsFirstLine(lineInfo.isFirstLine)
	renderLine.SetText(lineInfo.text)
	renderLine.SetTextLevel(lineInfo.level)

	if lineInfo.isFirstLineOfAllMessages {
		r.renderFirstLineOfAllMessages(renderLine, hintInfo, lineInfo.isStartLineOfLastMessage)
	} else if lineInfo.isIntermediateStartLine {
		r.renderIntermediateStartLine(renderLine)
	} else if lineInfo.isStartLineOfLastMessage {
		r.renderStartLineOfLastMessage(renderLine)
	} else if lineInfo.isAfterStartLineOfLastMessage {
		r.renderAfterStartLineOfLastMessage(renderLine)
	} else {
		r.renderDefaultTextLine(renderLine)
	}
}

// renderFirstLineOfAllMessages renders the first line of all messages
func (r *DiagnosticRenderer) renderFirstLineOfAllMessages(
	renderLine *RenderDiagnosticLine,
	hintInfo *hintInfo,
	isLastMessage bool,
) {
	var mark HintRuneMark
	if isLastMessage {
		if hintInfo.isRangeHint() {
			mark = HintRuneMarkUpLeftRight
		} else {
			mark = HintRuneMarkUpRight
		}
	} else {
		if hintInfo.isRangeHint() {
			mark = HintRuneMarkCross
		} else {
			mark = HintRuneMarkUpDownRight
		}
	}
	renderLine.AddCodeMark(mark, LevelNone, 1)
	renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
}

// renderIntermediateStartLine renders the first line of intermediate messages
func (r *DiagnosticRenderer) renderIntermediateStartLine(renderLine *RenderDiagnosticLine) {
	renderLine.AddCodeMark(HintRuneMarkUpDownRight, LevelNone, 1)
	renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
}

// renderStartLineOfLastMessage renders the first line of the last message
func (r *DiagnosticRenderer) renderStartLineOfLastMessage(renderLine *RenderDiagnosticLine) {
	renderLine.AddCodeMark(HintRuneMarkUpRight, LevelNone, 1)
	renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
}

// renderAfterStartLineOfLastMessage renders non-first lines of the last message
func (r *DiagnosticRenderer) renderAfterStartLineOfLastMessage(renderLine *RenderDiagnosticLine) {
	renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 2)
}

// renderDefaultTextLine renders a default text line
func (r *DiagnosticRenderer) renderDefaultTextLine(renderLine *RenderDiagnosticLine) {
	renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
	renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 1)
}
