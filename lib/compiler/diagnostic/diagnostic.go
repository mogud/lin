package diagnostic

import (
	"github.com/mogud/lin/lib/container"
)

type Diagnostic struct {
	Source    Source
	CodeIndex int
	Text      string
	Hints     []*Hint
	Blocks    []*Block
	Next      *Diagnostic
}

// GetLine returns the starting line number of the first hint.
// If there are no hints (Hints is empty), it returns -1.
// This method is used to get the line number of the first hint in the diagnostic for quick problem location.
func (d *Diagnostic) GetLine() int {
	// Check if there are any hints
	if len(d.Hints) == 0 {
		// If there are no hints, return -1 to indicate not found
		return -1
	}
	// Return the starting line number of the first hint
	return d.Hints[0].Location.Line
}

// GetColumn returns the starting column number of the first diagnostic hint.
// If there are no diagnostic hints (i.e., Hints is empty), it returns -1.
// This function helps get the specific location of the diagnostic information.
func (d *Diagnostic) GetColumn() int {
	// Check if there are any diagnostic hints
	if len(d.Hints) == 0 {
		// If there are no hints, return -1 to indicate undefined column
		return -1
	}
	// Return the starting column number of the first diagnostic hint
	return d.Hints[0].Location.Column
}

// GetLevel returns the level of the diagnostic.
// If there are no hints (Hints is empty), it returns LevelNone.
// Otherwise, it returns the level of the first hint.
func (d *Diagnostic) GetLevel() Level {
	// Check if there are any hints
	if len(d.Hints) == 0 {
		// If there are no hints, return LevelNone
		return LevelNone
	}
	// If there are hints, return the level of the first hint
	return d.Hints[0].Level
}

// CalculateLineNumberWidth calculates the maximum width of the line number field in a group of diagnostics.
// This method finds the maximum by comparing the line number field width of each diagnostic.
// This is very useful for aligning line numbers when printing diagnostic information.
func (d *Diagnostic) CalculateLineNumberWidth() int {
	// Calculate the line number field width of a single diagnostic.
	lineNumberWidth := d.calculateLineNumberWidthOfSingleDiagnostic()

	// Iterate through all associated diagnostics, compare and update the maximum line number field width.
	next := d.Next
	for next != nil {
		lineNumberWidth = max(lineNumberWidth, next.calculateLineNumberWidthOfSingleDiagnostic())
		next = next.Next
	}

	// Return the maximum line number field width.
	return lineNumberWidth
}

// calculateLineNumberWidthOfSingleDiagnostic calculates the line number width of a single diagnostic.
// This function iterates through all code blocks in the diagnostic, calculates the line number width required for each code block,
// and returns the maximum line number width among all code blocks. The line number width is used to determine the column width required for line numbers when printing diagnostic information.
func (d *Diagnostic) calculateLineNumberWidthOfSingleDiagnostic() int {
	// Initialize line number width to 2, which is an empirical value for handling most cases of one or two digit line numbers.
	lineNumberWidth := 2

	// Iterate through all code blocks in the diagnostic.
	for _, block := range d.Blocks {
		// Get the source code of the current code block.
		source := block.Source
		// If the code block's source is nil, use the diagnostic's source.
		if source == nil {
			source = d.Source
		}

		// Calculate the line number width of the current code block and compare with the existing line number width, take the larger value.
		// This ensures that the final line number width can accommodate the maximum line number among all code blocks.
		lineNumberWidth = max(
			lineNumberWidth,
			d.calculateLineNumberWidthOfCodeBlock(source, block.Hints),
		)
	}

	// Return the calculated maximum line number width.
	return lineNumberWidth
}

// calculateLineNumberWidthOfCodeBlock calculates the line number width of a code block.
// This function analyzes a series of hints to determine the minimum width required to display line numbers.
//
// Parameters:
//
//	source - The source code object used to get location information for specific offsets.
//	hints - An array of hint objects used to calculate the line number width.
//
// Returns:
//
//	The calculated line number width.
func (d *Diagnostic) calculateLineNumberWidthOfCodeBlock(source Source, hints []*Hint) int {
	// Initialize line number width to 0.
	lineNumberWidth := 0

	// Iterate through all hints to find the maximum line number width required.
	for _, hint := range hints {
		// Calculate the start and end offsets of the hint.
		startOffset := hint.Location.Offset
		endOffset := hint.Location.Offset + hint.Location.Length

		// Get the location information corresponding to the start and end offsets.
		startLine := source.GetLocationByOffset(startOffset, 1).Line
		endLine := source.GetLocationByOffset(endOffset-1, 1).Line

		// Update the line number width to ensure it can accommodate the line numbers of the current hint.
		lineNumberWidth = max(
			lineNumberWidth,
			d.calculateLineNumberPrintWidth(startLine),
			d.calculateLineNumberPrintWidth(endLine),
		)
	}

	// Return the final calculated line number width.
	return lineNumberWidth
}

// calculateLineNumberPrintWidth calculates the print width of a line number.
// This function is used to determine the character width required to display a line number in diagnostic messages.
// Parameters:
//
//	n - The maximum line number for which to calculate the print width.
//
// Returns:
//
//	The minimum width required to print the line number.
func (d *Diagnostic) calculateLineNumberPrintWidth(n int) int {
	if n < 1 {
		return 1
	}
	width := 0
	for n > 0 {
		n /= 10
		width++
	}
	return width
}

func (d *Diagnostic) Report(device RenderDevice) {
	// Common line number width for all diagnostics, dynamically determined based on the length of each line number, excluding spaces on both sides
	lineNumberWidth := d.CalculateLineNumberWidth()
	renderTarget := NewRenderDiagnosticGroup(lineNumberWidth)

	d.visitDiagnostic(renderTarget, lineNumberWidth)

	for next := d.Next; next != nil; next = next.Next {
		next.visitDiagnostic(renderTarget, lineNumberWidth)
	}

	device.WriteDiagnosticGroup(renderTarget)
}

func (d *Diagnostic) visitDiagnostic(renderTarget *RenderDiagnosticGroup, lineNumberWidth int) {
	renderDiag := renderTarget.AddRenderDiagnostic(
		d.GetLevel(),
		d.CodeIndex,
		d.Source.GetPath(),
		d.GetLine(),
		d.GetColumn(),
		d.Text,
	)

	previousBlockHasCode := d.visitBlockBody(renderDiag, d.Hints, d.Source, lineNumberWidth, false)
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

		blockSource := block.Source
		if blockSource == nil {
			blockSource = d.Source
		}
		previousBlockHasCode = d.visitBlockBody(renderDiag, block.Hints, blockSource, lineNumberWidth, block.Source != nil)
	}
}

func (d *Diagnostic) visitBlockBody(renderDiag *RenderDiagnostic, hints []*Hint, source Source, lineNumberWidth int, fullSource bool) bool {
	linesInfo := newReportLinesInfo(hints, source, fullSource)

	// 0. Write empty line before code block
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

			d.visitWireColumns(renderFoldLine, line, linesInfo, unresolvedHintInfos, -1, wireColumnsWidth)
		}

		// 1. Write code line
		renderCodeLine := renderDiag.AddCodeLine(line.Line, line.LineStatus, line.Text[linesInfo.commonLeadingSpaceCount:])

		// Wire columns in the middle
		d.visitWireColumns(renderCodeLine, line, linesInfo, unresolvedHintInfos, -1, wireColumnsWidth)

		// Check if it's a pure code line, i.e., a line without hints
		if len(linesInfo.lineHintInfos[line.Line]) == 0 {
			continue
		}

		// 2. Write hint position annotation line
		renderMarkLine := renderDiag.AddGraphLine()

		d.visitWireColumns(renderMarkLine, line, linesInfo, unresolvedHintInfos, -1, wireColumnsWidth)

		d.visitCodeColumnsOfMarkLine(renderMarkLine, line, linesInfo)

		// Add range columns to the unresolved linked list
		linesInfo.addRangeStartHintInfo(unresolvedHintInfos, line.Line)

		// 3. Write remaining lines
		d.visitDrawLines(renderDiag, line, linesInfo, unresolvedHintInfos, wireColumnsWidth)

		// Remove hints resolved on this line
		linesInfo.removeRangeEndHintInfo(unresolvedHintInfos, line.Line)
	}
	return len(linesInfo.keyLines) > 0
}

func (d *Diagnostic) visitDrawLines(
	renderDiag *RenderDiagnostic,
	line *Line,
	linesInfo *reportLinesInfo,
	unresolvedHintInfos *container.LinkedList[*hintInfo],
	wireColumnsWidth int) {

	drawLineCount := linesInfo.drawLineCount[line.Line]
	for currentDrawLineOffset := 0; currentDrawLineOffset < drawLineCount; currentDrawLineOffset++ {
		renderGraphLine := renderDiag.AddGraphLine()

		d.visitWireColumns(renderGraphLine, line, linesInfo, unresolvedHintInfos, currentDrawLineOffset, wireColumnsWidth)

		d.visitCodeColumnsOfGraphLine(renderGraphLine, line, linesInfo, unresolvedHintInfos, currentDrawLineOffset)
	}
}

func (d *Diagnostic) visitWireColumns(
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
		wireColumnIndexer = d.handleWireColumnGap(
			renderLine, targetHintInfo, currentDrawLineHintInfo, wireColumnIndexer)

		// Determine the mark for the current column
		mark := d.determineWireMark(
			targetHintInfo, currentDrawLineHintInfo, line, currentDrawLineOffset, wireColumnIndexer)

		renderLine.AddWireMark(mark, 1)
		wireColumnIndexer = targetHintInfo.wireColumnOffset + 1
	}

	// Fill remaining columns
	d.fillRemainingWireColumns(renderLine, currentDrawLineHintInfo, wireColumnIndexer, wireColumnsWidth)
}

// handleWireColumnGap handles the case where the target column is on the right, returns the updated wireColumnIndexer
func (d *Diagnostic) handleWireColumnGap(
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
func (d *Diagnostic) determineWireMark(
	targetHintInfo *hintInfo,
	currentDrawLineHintInfo *hintInfo,
	line *Line,
	currentDrawLineOffset int,
	wireColumnIndexer int,
) HintRuneMark {
	if currentDrawLineHintInfo != nil {
		return d.determineWireMarkWithCurrentHint(
			targetHintInfo, currentDrawLineHintInfo, line, currentDrawLineOffset, wireColumnIndexer)
	}
	return d.determineWireMarkWithoutCurrentHint(targetHintInfo, line, currentDrawLineOffset)
}

// determineWireMarkWithCurrentHint determines the mark when there is a hint for the current draw line
func (d *Diagnostic) determineWireMarkWithCurrentHint(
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
func (d *Diagnostic) determineWireMarkWithoutCurrentHint(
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
func (d *Diagnostic) fillRemainingWireColumns(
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

func (d *Diagnostic) visitCodeColumnsOfMarkLine(renderLine *RenderDiagnosticLine, line *Line, linesInfo *reportLinesInfo) {
	hintSourceOffset := line.Offset + linesInfo.commonLeadingSpaceCount
	for _, hintInfo := range linesInfo.lineHintInfos[line.Line] {
		mark := d.getHintMark(hintInfo)
		hintSourceOffset = d.addCodeMarkForHint(renderLine, hintInfo, line, mark, hintSourceOffset)
	}
}

// getHintMark gets the mark type for a hint
func (d *Diagnostic) getHintMark(hintInfo *hintInfo) HintRuneMark {
	if hintInfo.primary {
		return HintRuneMarkPrimary
	}
	return HintRuneMarkSecondary
}

// addCodeMarkForHint adds code marks for a hint, returns the updated hintSourceOffset
func (d *Diagnostic) addCodeMarkForHint(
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

func (d *Diagnostic) visitCodeColumnsOfGraphLine(
	renderLine *RenderDiagnosticLine,
	line *Line,
	linesInfo *reportLinesInfo,
	unresolvedHintInfos *container.LinkedList[*hintInfo],
	currentDrawLineOffset int) {

	// The wire hint column of the current draw line; if it exists, it means the current line must have a horizontal line
	currentDrawLineHintInfo := linesInfo.drawHintInfos[line.Line][currentDrawLineOffset]
	// Whether we have already passed the column where the current draw line hint is located
	isPassCurrentDrawLineHint := false
	// The write index for code columns
	codeColumnIndexer := 0

	for _, targetHintInfo := range linesInfo.lineHintInfos[line.Line] {
		drawLineOffset := targetHintInfo.getResolveLineOffset(line.Line) - line.Offset - linesInfo.commonLeadingSpaceCount

		// Handle the case where the target column is on the right
		codeColumnIndexer = d.handleCodeColumnGap(
			renderLine, targetHintInfo, currentDrawLineHintInfo, drawLineOffset, codeColumnIndexer, isPassCurrentDrawLineHint)

		// Update whether we have passed the current draw line hint
		if targetHintInfo == currentDrawLineHintInfo {
			isPassCurrentDrawLineHint = true
		}

		// Process the mark for the current hint
		shouldBreak := d.processCodeColumnHint(
			renderLine, targetHintInfo, currentDrawLineHintInfo, line, currentDrawLineOffset, isPassCurrentDrawLineHint)
		if shouldBreak {
			break
		}

		codeColumnIndexer += 1
	}
}

// handleCodeColumnGap handles gaps between code columns
func (d *Diagnostic) handleCodeColumnGap(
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
func (d *Diagnostic) processCodeColumnHint(
	renderLine *RenderDiagnosticLine,
	targetHintInfo *hintInfo,
	currentDrawLineHintInfo *hintInfo,
	line *Line,
	currentDrawLineOffset int,
	isPassCurrentDrawLineHint bool,
) bool {
	if currentDrawLineHintInfo == nil {
		return d.processCodeColumnWithoutCurrentHint(renderLine, targetHintInfo, line, currentDrawLineOffset)
	}

	if currentDrawLineHintInfo == targetHintInfo {
		return d.processCodeColumnCurrentHint(renderLine, targetHintInfo, line, currentDrawLineOffset)
	}

	if isPassCurrentDrawLineHint {
		return d.processCodeColumnRightOfCurrentHint(renderLine, targetHintInfo, currentDrawLineHintInfo, line, currentDrawLineOffset)
	}

	d.processCodeColumnLeftOfCurrentHint(renderLine, targetHintInfo, currentDrawLineHintInfo, line)
	return false
}

// processCodeColumnWithoutCurrentHint handles the case where there is no hint for the current draw line
func (d *Diagnostic) processCodeColumnWithoutCurrentHint(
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
	d.visitWireColumnsText(renderLine, currentDrawLineOffset, targetHintInfo)
	return true
}

// processCodeColumnCurrentHint handles the case of the current hint
func (d *Diagnostic) processCodeColumnCurrentHint(
	renderLine *RenderDiagnosticLine,
	targetHintInfo *hintInfo,
	line *Line,
	currentDrawLineOffset int,
) bool {
	// The column has a wire connection, so it must not be a single-line column
	if targetHintInfo.isRangeEnd(line.Line) && targetHintInfo.textLineCount > 0 {
		d.visitWireColumnsText(renderLine, currentDrawLineOffset, targetHintInfo)
		return true
	}

	renderLine.AddCodeMark(HintRuneMarkUpLeft, LevelNone, 1)
	return false
}

// processCodeColumnRightOfCurrentHint handles the case where it's to the right of the wire column
func (d *Diagnostic) processCodeColumnRightOfCurrentHint(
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

	d.visitWireColumnsText(renderLine, currentDrawLineOffset, targetHintInfo)
	return true
}

// processCodeColumnLeftOfCurrentHint handles the case where it's to the left of the wire column
func (d *Diagnostic) processCodeColumnLeftOfCurrentHint(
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

func (d *Diagnostic) visitWireColumnsText(renderLine *RenderDiagnosticLine, currentDrawLineOffset int, hintInfo *hintInfo) {
	lineInfo := d.findTextLineInfo(hintInfo, currentDrawLineOffset)
	d.renderTextLineMarks(renderLine, hintInfo, lineInfo)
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

// findTextLineInfo finds information about a text line
func (d *Diagnostic) findTextLineInfo(hintInfo *hintInfo, currentDrawLineOffset int) textLineInfo {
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
func (d *Diagnostic) renderTextLineMarks(renderLine *RenderDiagnosticLine, hintInfo *hintInfo, lineInfo textLineInfo) {
	renderLine.SetIsFirstLine(lineInfo.isFirstLine)
	renderLine.SetText(lineInfo.text)
	renderLine.SetTextLevel(lineInfo.level)

	if lineInfo.isFirstLineOfAllMessages {
		d.renderFirstLineOfAllMessages(renderLine, hintInfo, lineInfo.isStartLineOfLastMessage)
	} else if lineInfo.isIntermediateStartLine {
		d.renderIntermediateStartLine(renderLine)
	} else if lineInfo.isStartLineOfLastMessage {
		d.renderStartLineOfLastMessage(renderLine)
	} else if lineInfo.isAfterStartLineOfLastMessage {
		d.renderAfterStartLineOfLastMessage(renderLine)
	} else {
		d.renderDefaultTextLine(renderLine)
	}
}

// renderFirstLineOfAllMessages renders the first line of all messages
func (d *Diagnostic) renderFirstLineOfAllMessages(renderLine *RenderDiagnosticLine, hintInfo *hintInfo, isLastMessage bool) {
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
func (d *Diagnostic) renderIntermediateStartLine(renderLine *RenderDiagnosticLine) {
	renderLine.AddCodeMark(HintRuneMarkUpDownRight, LevelNone, 1)
	renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
}

// renderStartLineOfLastMessage renders the first line of the last message
func (d *Diagnostic) renderStartLineOfLastMessage(renderLine *RenderDiagnosticLine) {
	renderLine.AddCodeMark(HintRuneMarkUpRight, LevelNone, 1)
	renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
}

// renderAfterStartLineOfLastMessage renders non-first lines of the last message
func (d *Diagnostic) renderAfterStartLineOfLastMessage(renderLine *RenderDiagnosticLine) {
	renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 2)
}

// renderDefaultTextLine renders a default text line
func (d *Diagnostic) renderDefaultTextLine(renderLine *RenderDiagnosticLine) {
	renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
	renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 1)
}
