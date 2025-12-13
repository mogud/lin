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

// GetLine 返回第一个提示信息的起始行号。
// 如果没有提示信息（Hints为空），则返回-1。
// 此方法用于获取诊断信息中第一个提示的行号，以便于快速定位问题位置。
func (ss *Diagnostic) GetLine() int {
	// 检查是否有提示信息
	if len(ss.Hints) == 0 {
		// 如果没有提示信息，返回-1表示未找到
		return -1
	}
	// 返回第一个提示信息的起始行号
	return ss.Hints[0].Location.Line
}

// GetColumn 返回第一个诊断提示的起始列号。
// 如果没有诊断提示（即Hints为空），则返回-1。
// 这个函数有助于获取诊断信息的具体位置。
func (ss *Diagnostic) GetColumn() int {
	// 检查是否有诊断提示
	if len(ss.Hints) == 0 {
		// 如果没有提示，返回-1表示未定义的列号
		return -1
	}
	// 返回第一个诊断提示的起始列号
	return ss.Hints[0].Location.Column
}

// GetLevel 返回诊断的级别。
// 如果没有提示（Hints为空），则返回LevelNone。
// 否则，返回第一个提示的级别。
func (ss *Diagnostic) GetLevel() Level {
	// 检查是否有提示
	if len(ss.Hints) == 0 {
		// 如果没有提示，返回LevelNone
		return LevelNone
	}
	// 如果有提示，返回第一个提示的级别
	return ss.Hints[0].Level
}

// CalculateLineNumberWidth 计算一组诊断信息中行号字段的最大宽度。
// 这个方法通过比较每个诊断信息的行号字段宽度，找到最大的那个。
// 这对于在打印诊断信息时对齐行号非常有用。
func (ss *Diagnostic) CalculateLineNumberWidth() int {
	// 计算单个诊断信息的行号字段宽度。
	lineNumberWidth := ss.calculateLineNumberWidthOfSingleDiagnostic()

	// 遍历所有关联的诊断信息，比较并更新最大行号字段宽度。
	next := ss.Next
	for next != nil {
		lineNumberWidth = max(lineNumberWidth, next.calculateLineNumberWidthOfSingleDiagnostic())
		next = next.Next
	}

	// 返回最大行号字段宽度。
	return lineNumberWidth
}

// calculateLineNumberWidthOfSingleDiagnostic 计算单个诊断的行号宽度。
// 该函数遍历诊断中的所有代码块，计算每个代码块所需的行号宽度，
// 并返回所有代码块中的最大行号宽度。行号宽度用于确定打印诊断信息时行号所需的列宽。
func (ss *Diagnostic) calculateLineNumberWidthOfSingleDiagnostic() int {
	// 初始化行号宽度为2，这是一个经验数值，用于处理大多数情况下的一位或两位行号。
	lineNumberWidth := 2

	// 遍历诊断中的所有代码块。
	for _, block := range ss.Blocks {
		// 获取当前代码块的源代码。
		source := block.Source
		// 如果代码块的源代码为空，则使用诊断的源代码。
		if source == nil {
			source = ss.Source
		}

		// 计算当前代码块的行号宽度，并与已有的行号宽度比较，取较大值。
		// 这是为了确保最终的行号宽度能够容纳所有代码块中的最大行号。
		lineNumberWidth = max(
			lineNumberWidth,
			ss.calculateLineNumberWidthOfCodeBlock(source, block.Hints),
		)
	}

	// 返回计算出的最大行号宽度。
	return lineNumberWidth
}

// calculateLineNumberWidthOfCodeBlock 计算代码块的行号宽度。
// 该函数分析一系列提示，以确定显示行号所需的最小宽度。
//
// 参数:
//
//	source - 源代码对象，用于获取特定偏移量的位置信息。
//	hints - 提示对象数组，用于计算行号宽度。
//
// 返回:
//
//	计算出的行号宽度。
func (ss *Diagnostic) calculateLineNumberWidthOfCodeBlock(source Source, hints []*Hint) int {
	// 初始化行号宽度为2，这是适用于大多数情况的启发式值。
	lineNumberWidth := 0

	// 遍历所有提示，以找到所需的最大行号宽度。
	for _, hint := range hints {
		// 计算提示的起始和结束偏移量。
		startOffset := hint.Location.Offset
		endOffset := hint.Location.Offset + hint.Location.Length

		// 获取与起始和结束偏移量对应的位置信息。
		startLine := source.GetLocationByOffset(startOffset, 1).Line
		endLine := source.GetLocationByOffset(endOffset-1, 1).Line

		// 更新行号宽度，确保它可以容纳当前提示的行号。
		lineNumberWidth = max(
			lineNumberWidth,
			ss.calculateLineNumberPrintWidth(startLine),
			ss.calculateLineNumberPrintWidth(endLine),
		)
	}

	// 返回最终计算出的行号宽度。
	return lineNumberWidth
}

// calculateLineNumberPrintWidth 计算行号的打印宽度。
// 此函数用于确定在诊断消息中显示行号所需的角色宽度。
// 参数:
//
//	n - 需要计算打印宽度的最大行号。
//
// 返回:
//
//	打印行号所需的最小宽度。
func (ss *Diagnostic) calculateLineNumberPrintWidth(n int) int {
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

func (ss *Diagnostic) Report(device RenderDevice) {
	// 同 diagnostic 共同的行号宽度，根据每行行号的长度动态确定，不包含两边的空格
	lineNumberWidth := ss.CalculateLineNumberWidth()
	renderTarget := NewRenderDiagnosticGroup(lineNumberWidth)

	ss.visitDiagnostic(renderTarget, lineNumberWidth)

	for next := ss.Next; next != nil; next = next.Next {
		next.visitDiagnostic(renderTarget, lineNumberWidth)
	}

	device.WriteDiagnosticGroup(renderTarget)
}

func (ss *Diagnostic) visitDiagnostic(renderTarget *RenderDiagnosticGroup, lineNumberWidth int) {
	renderDiag := renderTarget.AddRenderDiagnostic(
		ss.GetLevel(),
		ss.CodeIndex,
		ss.Source.GetPath(),
		ss.GetLine(),
		ss.GetColumn(),
		ss.Text,
	)

	previousBlockHasCode := ss.visitBlockBody(renderDiag, ss.Hints, ss.Source, lineNumberWidth, false)
	for _, block := range ss.Blocks {
		// 若前面的诊断块有代码，则添加空行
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
			blockSource = ss.Source
		}
		previousBlockHasCode = ss.visitBlockBody(renderDiag, block.Hints, blockSource, lineNumberWidth, block.Source != nil)
	}
}

func (ss *Diagnostic) visitBlockBody(renderDiag *RenderDiagnostic, hints []*Hint, source Source, lineNumberWidth int, fullSource bool) bool {
	rlInfo := newReportLinesInfo(hints, source, fullSource)

	// 0. 写入代码块前面的空行
	if len(rlInfo.keyLines) > 0 {
		renderDiag.AddEmptyLine()
	}

	// 整0个代码块需要的连线列宽度
	wireColumnsWidth := 0
	// 记录当前还未解决的 Hint，也即未到结束行时的 Hint
	unresolvedHintInfos := container.NewLinkedList[*hintInfo]()
	// 计算整个代码块需要的连线列宽度，不含分割空格
	for _, dl := range rlInfo.keyLines {
		wireColumnsWidth = max(wireColumnsWidth, rlInfo.addRangeStartHintInfo(unresolvedHintInfos, dl.Line))
		rlInfo.removeRangeEndHintInfo(unresolvedHintInfos, dl.Line)
	}

	unresolvedHintInfos.Clear()
	for _, dl := range rlInfo.keyLines {
		// 当前行前有折叠行
		if rlInfo.hasFoldLinesAbove[dl.Line] {
			renderFoldLine := renderDiag.AddFoldLine()

			ss.visitWireColumns(renderFoldLine, dl, rlInfo, unresolvedHintInfos, -1, wireColumnsWidth)
		}

		// 1. 写入代码行
		renderCodeLine := renderDiag.AddCodeLine(dl.Line, dl.LineStatus, dl.Text[rlInfo.commonLeadingSpaceCount:])

		// 中间的连线列
		ss.visitWireColumns(renderCodeLine, dl, rlInfo, unresolvedHintInfos, -1, wireColumnsWidth)

		// 判断是否是纯代码行，即没有 Hint 的行
		if len(rlInfo.lineHintInfos[dl.Line]) == 0 {
			continue
		}

		// 2. 写入 Hint 的位置标注行
		renderMarkLine := renderDiag.AddGraphLine()

		ss.visitWireColumns(renderMarkLine, dl, rlInfo, unresolvedHintInfos, -1, wireColumnsWidth)

		ss.visitCodeColumnsOfMarkLine(renderMarkLine, dl, rlInfo)

		// 将范围列加入待解决的链表中
		rlInfo.addRangeStartHintInfo(unresolvedHintInfos, dl.Line)

		// 3. 写入剩余的行
		ss.visitDrawLines(renderDiag, dl, rlInfo, unresolvedHintInfos, wireColumnsWidth)

		// 移除在此行解决的 Hint
		rlInfo.removeRangeEndHintInfo(unresolvedHintInfos, dl.Line)
	}
	return len(rlInfo.keyLines) > 0
}

func (ss *Diagnostic) visitDrawLines(
	renderDiag *RenderDiagnostic,
	dl *Line,
	rlInfo *reportLinesInfo,
	unresolvedHintInfos *container.LinkedList[*hintInfo],
	wireColumnsWidth int) {

	drawLineCount := rlInfo.drawLineCount[dl.Line]
	for curDrawLineOffset := 0; curDrawLineOffset < drawLineCount; curDrawLineOffset++ {
		renderGraphLine := renderDiag.AddGraphLine()

		ss.visitWireColumns(renderGraphLine, dl, rlInfo, unresolvedHintInfos, curDrawLineOffset, wireColumnsWidth)

		ss.visitCodeColumnsOfGraphLine(renderGraphLine, dl, rlInfo, unresolvedHintInfos, curDrawLineOffset)
	}
}

func (ss *Diagnostic) visitWireColumns(
	renderLine *RenderDiagnosticLine,
	dl *Line,
	rlInfo *reportLinesInfo,
	unresolvedHintInfos *container.LinkedList[*hintInfo],
	curDrawLineOffset int,
	wireColumnsWidth int,
) {
	if wireColumnsWidth == 0 {
		return
	}

	wireColumnIndexer := 0
	// 当前绘制行的连线指示器列，若存在，则代表当前行一定有横线
	curDrawLineHintInfo := rlInfo.drawHintInfos[dl.Line][curDrawLineOffset]
	renderLine.SetIsHorizontalLine(curDrawLineHintInfo != nil)

	for node := unresolvedHintInfos.GetFirst(); node != nil; node = node.GetNext() {
		tarHintInfo := node.Get()

		// 处理目标列在右边的情况
		wireColumnIndexer = ss.handleWireColumnGap(
			renderLine, tarHintInfo, curDrawLineHintInfo, wireColumnIndexer)

		// 确定当前列的标记
		mark := ss.determineWireMark(
			tarHintInfo, curDrawLineHintInfo, dl, curDrawLineOffset, wireColumnIndexer)

		renderLine.AddWireMark(mark, 1)
		wireColumnIndexer = tarHintInfo.wireColumnOffset + 1
	}

	// 填充剩余的列
	ss.fillRemainingWireColumns(renderLine, curDrawLineHintInfo, wireColumnIndexer, wireColumnsWidth)
}

// handleWireColumnGap 处理目标列在右边的情况，返回更新后的 wireColumnIndexer
func (ss *Diagnostic) handleWireColumnGap(
	renderLine *RenderDiagnosticLine,
	tarHintInfo *hintInfo,
	curDrawLineHintInfo *hintInfo,
	wireColumnIndexer int,
) int {
	if tarHintInfo.wireColumnOffset <= wireColumnIndexer {
		return wireColumnIndexer
	}

	var mark HintRuneMark
	if curDrawLineHintInfo != nil && tarHintInfo.wireColumnOffset > curDrawLineHintInfo.wireColumnOffset {
		mark = HintRuneMarkHorizontal
	} else {
		mark = HintRuneMarkSpace
	}

	gap := tarHintInfo.wireColumnOffset - wireColumnIndexer
	renderLine.AddWireMark(mark, gap)
	return tarHintInfo.wireColumnOffset
}

// determineWireMark 确定当前列的连线标记
func (ss *Diagnostic) determineWireMark(
	tarHintInfo *hintInfo,
	curDrawLineHintInfo *hintInfo,
	dl *Line,
	curDrawLineOffset int,
	wireColumnIndexer int,
) HintRuneMark {
	if curDrawLineHintInfo != nil {
		return ss.determineWireMarkWithCurrentHint(
			tarHintInfo, curDrawLineHintInfo, dl, curDrawLineOffset, wireColumnIndexer)
	}
	return ss.determineWireMarkWithoutCurrentHint(tarHintInfo, dl, curDrawLineOffset)
}

// determineWireMarkWithCurrentHint 当存在当前绘制行的 Hint 时确定标记
func (ss *Diagnostic) determineWireMarkWithCurrentHint(
	tarHintInfo *hintInfo,
	curDrawLineHintInfo *hintInfo,
	dl *Line,
	curDrawLineOffset int,
	wireColumnIndexer int,
) HintRuneMark {
	// 是当前 Hint
	if tarHintInfo.wireColumnOffset == curDrawLineHintInfo.wireColumnOffset {
		if tarHintInfo.isWireStart(dl.Line) {
			return HintRuneMarkDownRight
		}
		return HintRuneMarkUpRight
	}

	// 不是当前 Hint，检查是否有交叉
	crossColumnOffset, crossLineOffset := curDrawLineHintInfo.getLineCrossPosition(tarHintInfo, dl.Line)
	if crossColumnOffset >= 0 {
		// 在当前代码行存在交叉
		if wireColumnIndexer == crossColumnOffset {
			return HintRuneMarkCross
		}
		// 目标 Hint 是结束，当前绘制行又大于交叉行
		if tarHintInfo.isWireEnd(dl.Line) && curDrawLineOffset > crossLineOffset {
			return HintRuneMarkSpace
		}
		return HintRuneMarkVertical
	}

	// 在当前代码行没有交叉
	if tarHintInfo.wireColumnOffset > curDrawLineHintInfo.wireColumnOffset {
		return HintRuneMarkHorizontal
	}

	return HintRuneMarkVertical
}

// determineWireMarkWithoutCurrentHint 当不存在当前绘制行的 Hint 时确定标记
func (ss *Diagnostic) determineWireMarkWithoutCurrentHint(
	tarHintInfo *hintInfo,
	dl *Line,
	curDrawLineOffset int,
) HintRuneMark {
	// 需要绘制垂直线的情况
	if curDrawLineOffset < 0 ||
		!tarHintInfo.canResolve(dl.Line) ||
		(tarHintInfo.isWireEnd(dl.Line) && tarHintInfo.endDrawLineOffset > curDrawLineOffset) ||
		tarHintInfo.isWireStart(dl.Line) {
		return HintRuneMarkVertical
	}
	return HintRuneMarkSpace
}

// fillRemainingWireColumns 填充剩余的连线列
func (ss *Diagnostic) fillRemainingWireColumns(
	renderLine *RenderDiagnosticLine,
	curDrawLineHintInfo *hintInfo,
	wireColumnIndexer int,
	wireColumnsWidth int,
) {
	remaining := wireColumnsWidth - wireColumnIndexer
	if remaining <= 0 {
		return
	}

	if curDrawLineHintInfo == nil {
		renderLine.AddWireMark(HintRuneMarkSpace, remaining)
	} else {
		renderLine.AddWireMark(HintRuneMarkHorizontal, remaining)
	}
}

func (ss *Diagnostic) visitCodeColumnsOfMarkLine(renderLine *RenderDiagnosticLine, dl *Line, rlInfo *reportLinesInfo) {
	hintSourceOffset := dl.Offset + rlInfo.commonLeadingSpaceCount
	for _, hInfo := range rlInfo.lineHintInfos[dl.Line] {
		mark := ss.getHintMark(hInfo)
		hintSourceOffset = ss.addCodeMarkForHint(renderLine, hInfo, dl, mark, hintSourceOffset)
	}
}

// getHintMark 获取 Hint 的标记类型
func (ss *Diagnostic) getHintMark(hInfo *hintInfo) HintRuneMark {
	if hInfo.primary {
		return HintRuneMarkPrimary
	}
	return HintRuneMarkSecondary
}

// addCodeMarkForHint 为 Hint 添加代码标记，返回更新后的 hintSourceOffset
func (ss *Diagnostic) addCodeMarkForHint(
	renderLine *RenderDiagnosticLine,
	hInfo *hintInfo,
	dl *Line,
	mark HintRuneMark,
	hintSourceOffset int,
) int {
	if hInfo.isWireStart(dl.Line) {
		renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, hInfo.startOffset-hintSourceOffset)
		renderLine.AddCodeMark(mark, hInfo.hint.Level, 1)
		return hInfo.startOffset + 1
	}

	if hInfo.isWireEnd(dl.Line) {
		renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, hInfo.endOffset-1-hintSourceOffset)
		renderLine.AddCodeMark(mark, hInfo.hint.Level, 1)
		return hInfo.endOffset
	}

	// 单行 Hint
	renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, hInfo.startOffset-hintSourceOffset)
	renderLine.AddCodeMark(mark, hInfo.hint.Level, hInfo.endOffset-hInfo.startOffset)
	return hInfo.endOffset
}

func (ss *Diagnostic) visitCodeColumnsOfGraphLine(
	renderLine *RenderDiagnosticLine,
	dl *Line,
	rlInfo *reportLinesInfo,
	unresolvedHintInfos *container.LinkedList[*hintInfo],
	curDrawLineOffset int) {

	// 当前绘制行的连线 Hint 列，若存在，则代表当前行一定有横线
	curDrawLineHintInfo := rlInfo.drawHintInfos[dl.Line][curDrawLineOffset]
	// 是否已经遍历到当前绘制行所在列
	isPassCurDrawLineHint := false
	// 代码列的写入索引
	codeColumnIndexer := 0

	for _, tarHintInfo := range rlInfo.lineHintInfos[dl.Line] {
		drawLineOffset := tarHintInfo.getResolveLineOffset(dl.Line) - dl.Offset - rlInfo.commonLeadingSpaceCount

		// 处理目标列在右边的情况
		codeColumnIndexer = ss.handleCodeColumnGap(
			renderLine, tarHintInfo, curDrawLineHintInfo, drawLineOffset, codeColumnIndexer, isPassCurDrawLineHint)

		// 更新是否已通过当前绘制行 Hint
		if tarHintInfo == curDrawLineHintInfo {
			isPassCurDrawLineHint = true
		}

		// 处理当前 Hint 的标记
		shouldBreak := ss.processCodeColumnHint(
			renderLine, tarHintInfo, curDrawLineHintInfo, dl, curDrawLineOffset, isPassCurDrawLineHint)
		if shouldBreak {
			break
		}

		codeColumnIndexer += 1
	}
}

// handleCodeColumnGap 处理代码列之间的间隙
func (ss *Diagnostic) handleCodeColumnGap(
	renderLine *RenderDiagnosticLine,
	tarHintInfo *hintInfo,
	curDrawLineHintInfo *hintInfo,
	drawLineOffset int,
	codeColumnIndexer int,
	isPassCurDrawLineHint bool,
) int {
	gap := drawLineOffset - codeColumnIndexer
	if gap <= 0 {
		return codeColumnIndexer
	}

	var mark HintRuneMark
	if curDrawLineHintInfo != nil && !isPassCurDrawLineHint {
		mark = HintRuneMarkHorizontal
	} else {
		mark = HintRuneMarkSpace
	}

	renderLine.AddCodeMark(mark, LevelNone, gap)
	return drawLineOffset
}

// processCodeColumnHint 处理代码列的 Hint 标记，返回是否应该中断循环
func (ss *Diagnostic) processCodeColumnHint(
	renderLine *RenderDiagnosticLine,
	tarHintInfo *hintInfo,
	curDrawLineHintInfo *hintInfo,
	dl *Line,
	curDrawLineOffset int,
	isPassCurDrawLineHint bool,
) bool {
	if curDrawLineHintInfo == nil {
		return ss.processCodeColumnWithoutCurrentHint(renderLine, tarHintInfo, dl, curDrawLineOffset)
	}

	if curDrawLineHintInfo == tarHintInfo {
		return ss.processCodeColumnCurrentHint(renderLine, tarHintInfo, dl, curDrawLineOffset)
	}

	if isPassCurDrawLineHint {
		return ss.processCodeColumnRightOfCurrentHint(renderLine, tarHintInfo, curDrawLineHintInfo, dl, curDrawLineOffset)
	}

	ss.processCodeColumnLeftOfCurrentHint(renderLine, tarHintInfo, curDrawLineHintInfo, dl)
	return false
}

// processCodeColumnWithoutCurrentHint 处理没有当前绘制行 Hint 的情况
func (ss *Diagnostic) processCodeColumnWithoutCurrentHint(
	renderLine *RenderDiagnosticLine,
	tarHintInfo *hintInfo,
	dl *Line,
	curDrawLineOffset int,
) bool {
	if tarHintInfo.textLineCount == 0 || tarHintInfo.isWireStart(dl.Line) {
		renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 1)
		return false
	}

	if curDrawLineOffset < tarHintInfo.endDrawLineOffset {
		renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
		return false
	}

	// 处理文本列
	ss.visitWireColumnsText(renderLine, curDrawLineOffset, tarHintInfo)
	return true
}

// processCodeColumnCurrentHint 处理当前 Hint 的情况
func (ss *Diagnostic) processCodeColumnCurrentHint(
	renderLine *RenderDiagnosticLine,
	tarHintInfo *hintInfo,
	dl *Line,
	curDrawLineOffset int,
) bool {
	// 列存在连线，因此一定不为单行列
	if tarHintInfo.isWireEnd(dl.Line) && tarHintInfo.textLineCount > 0 {
		ss.visitWireColumnsText(renderLine, curDrawLineOffset, tarHintInfo)
		return true
	}

	renderLine.AddCodeMark(HintRuneMarkUpLeft, LevelNone, 1)
	return false
}

// processCodeColumnRightOfCurrentHint 处理在连线列右边的情况
func (ss *Diagnostic) processCodeColumnRightOfCurrentHint(
	renderLine *RenderDiagnosticLine,
	tarHintInfo *hintInfo,
	curDrawLineHintInfo *hintInfo,
	dl *Line,
	curDrawLineOffset int,
) bool {
	if tarHintInfo.isWireEnd(dl.Line) {
		if curDrawLineHintInfo.isWireStart(dl.Line) || curDrawLineOffset < tarHintInfo.endDrawLineOffset {
			renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
		} else {
			renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 1)
		}
		return false
	}

	if tarHintInfo.isWireStart(dl.Line) {
		renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
		return false
	}

	if tarHintInfo.textLineCount == 0 {
		renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 1)
		return false
	}

	if tarHintInfo.endDrawLineOffset+tarHintInfo.textLineCount <= curDrawLineOffset {
		return true
	}

	if tarHintInfo.endDrawLineOffset > curDrawLineOffset {
		renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
		return false
	}

	ss.visitWireColumnsText(renderLine, curDrawLineOffset, tarHintInfo)
	return true
}

// processCodeColumnLeftOfCurrentHint 处理在连线列左边的情况
func (ss *Diagnostic) processCodeColumnLeftOfCurrentHint(
	renderLine *RenderDiagnosticLine,
	tarHintInfo *hintInfo,
	curDrawLineHintInfo *hintInfo,
	dl *Line,
) {
	if curDrawLineHintInfo.isWireEnd(dl.Line) {
		shouldCross := (tarHintInfo.isWireStart(dl.Line) && tarHintInfo.startDrawLineOffset > curDrawLineHintInfo.endDrawLineOffset) ||
			(!tarHintInfo.isWireStart(dl.Line) && tarHintInfo.endDrawLineOffset > curDrawLineHintInfo.endDrawLineOffset)

		if shouldCross {
			renderLine.AddCodeMark(HintRuneMarkCross, LevelNone, 1)
		} else {
			renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
		}
	} else {
		shouldCross := tarHintInfo.textLineCount > 0 &&
			!tarHintInfo.isWireStart(dl.Line) &&
			tarHintInfo.endDrawLineOffset > curDrawLineHintInfo.startDrawLineOffset

		if shouldCross {
			renderLine.AddCodeMark(HintRuneMarkCross, LevelNone, 1)
		} else {
			renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
		}
	}
}

func (ss *Diagnostic) visitWireColumnsText(renderLine *RenderDiagnosticLine, curDrawLineOffset int, hInfo *hintInfo) {
	lineInfo := ss.findTextLineInfo(hInfo, curDrawLineOffset)
	ss.renderTextLineMarks(renderLine, hInfo, lineInfo)
}

// textLineInfo 存储文本行的信息
type textLineInfo struct {
	isFirstLineOfAllMessages      bool
	isStartLineOfLastMessage      bool
	isAfterStartLineOfLastMessage bool
	isIntermediateStartLine       bool
	text                          string
	level                         Level
	isFirstLine                   bool
}

// findTextLineInfo 查找文本行的信息
func (ss *Diagnostic) findTextLineInfo(hInfo *hintInfo, curDrawLineOffset int) textLineInfo {
	lineDelta := curDrawLineOffset - hInfo.endDrawLineOffset
	hintMessageCount := len(hInfo.hint.Messages)

	for i := 0; i < hintMessageCount; i++ {
		message := hInfo.hint.Messages[i]
		for j := 0; j < len(message.Texts); j++ {
			if lineDelta == 0 {
				level := message.Level
				if level == LevelNone {
					level = hInfo.hint.Level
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

	// 默认返回（不应该到达这里）
	return textLineInfo{}
}

// renderTextLineMarks 渲染文本行的标记
func (ss *Diagnostic) renderTextLineMarks(renderLine *RenderDiagnosticLine, hInfo *hintInfo, lineInfo textLineInfo) {
	renderLine.SetIsFirstLine(lineInfo.isFirstLine)
	renderLine.SetText(lineInfo.text)
	renderLine.SetTextLevel(lineInfo.level)

	if lineInfo.isFirstLineOfAllMessages {
		ss.renderFirstLineOfAllMessages(renderLine, hInfo, lineInfo.isStartLineOfLastMessage)
	} else if lineInfo.isIntermediateStartLine {
		ss.renderIntermediateStartLine(renderLine)
	} else if lineInfo.isStartLineOfLastMessage {
		ss.renderStartLineOfLastMessage(renderLine)
	} else if lineInfo.isAfterStartLineOfLastMessage {
		ss.renderAfterStartLineOfLastMessage(renderLine)
	} else {
		ss.renderDefaultTextLine(renderLine)
	}
}

// renderFirstLineOfAllMessages 渲染所有消息的第一行
func (ss *Diagnostic) renderFirstLineOfAllMessages(renderLine *RenderDiagnosticLine, hInfo *hintInfo, isLastMessage bool) {
	var mark HintRuneMark
	if isLastMessage {
		if hInfo.isWireHint() {
			mark = HintRuneMarkUpLeftRight
		} else {
			mark = HintRuneMarkUpRight
		}
	} else {
		if hInfo.isWireHint() {
			mark = HintRuneMarkCross
		} else {
			mark = HintRuneMarkUpDownRight
		}
	}
	renderLine.AddCodeMark(mark, LevelNone, 1)
	renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
}

// renderIntermediateStartLine 渲染中间消息的第一行
func (ss *Diagnostic) renderIntermediateStartLine(renderLine *RenderDiagnosticLine) {
	renderLine.AddCodeMark(HintRuneMarkUpDownRight, LevelNone, 1)
	renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
}

// renderStartLineOfLastMessage 渲染最后一条消息的第一行
func (ss *Diagnostic) renderStartLineOfLastMessage(renderLine *RenderDiagnosticLine) {
	renderLine.AddCodeMark(HintRuneMarkUpRight, LevelNone, 1)
	renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
}

// renderAfterStartLineOfLastMessage 渲染最后一条消息的非首行
func (ss *Diagnostic) renderAfterStartLineOfLastMessage(renderLine *RenderDiagnosticLine) {
	renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 2)
}

// renderDefaultTextLine 渲染默认文本行
func (ss *Diagnostic) renderDefaultTextLine(renderLine *RenderDiagnosticLine) {
	renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
	renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 1)
}
