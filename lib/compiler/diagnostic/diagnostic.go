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
	// 根据行号的范围确定打印宽度。
	switch {
	case n < 10:
		return 1
	case n < 100:
		return 2
	case n < 1000:
		return 3
	case n < 10000:
		return 4
	case n < 100000:
		return 5
	case n < 1000000:
		return 6
	case n < 10000000:
		return 7
	case n < 100000000:
		return 8
	case n < 1000000000:
		return 9
	}
	// 如果行号超过10亿，返回10作为打印宽度。
	return 10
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
		var mark HintRuneMark
		// 目标列在右边，将 indexer 移动到目标列
		if tarHintInfo.wireColumnOffset > wireColumnIndexer {
			mark = HintRuneMarkSpace
			if curDrawLineHintInfo != nil && tarHintInfo.wireColumnOffset > curDrawLineHintInfo.wireColumnOffset {
				mark = HintRuneMarkHorizontal
			}
			renderLine.AddWireMark(mark, tarHintInfo.wireColumnOffset-wireColumnIndexer)
			wireColumnIndexer = tarHintInfo.wireColumnOffset
		}

		if curDrawLineHintInfo != nil {
			mark = HintRuneMarkVertical
			if tarHintInfo.wireColumnOffset == curDrawLineHintInfo.wireColumnOffset {
				// 是当前 Hint
				if tarHintInfo.isWireStart(dl.Line) {
					mark = HintRuneMarkDownRight
				} else {
					mark = HintRuneMarkUpRight
				}
			} else {
				// 不是当前 Hint，因此目标列在左边

				crossColumnOffset, crossLineOffset := curDrawLineHintInfo.getLineCrossPosition(tarHintInfo, dl.Line)
				if crossColumnOffset >= 0 {
					// 在当前代码行存在交叉

					if wireColumnIndexer == crossColumnOffset {
						mark = HintRuneMarkCross
					} else if tarHintInfo.isWireEnd(dl.Line) && curDrawLineOffset > crossLineOffset {
						// 目标 Hint 是结束，当前绘制行又大于交叉行，也即交叉点一定在当前绘制点的右上方
						// |   |
						// |---+----   目标
						// *   |----   当前绘制行
						// 当前绘制点
						mark = HintRuneMarkSpace
					}
				} else if tarHintInfo.wireColumnOffset > curDrawLineHintInfo.wireColumnOffset {
					// 在当前代码行没有交叉，且目标列（当前绘制点的列）大于当前绘制行的 Hint 的所在列
					mark = HintRuneMarkHorizontal
				}
			}
		} else {
			mark = HintRuneMarkSpace
			if curDrawLineOffset < 0 ||
				!tarHintInfo.canResolve(dl.Line) ||
				(tarHintInfo.isWireEnd(dl.Line) && tarHintInfo.endDrawLineOffset > curDrawLineOffset) ||
				tarHintInfo.isWireStart(dl.Line) {

				mark = HintRuneMarkVertical
			}
		}
		renderLine.AddWireMark(mark, 1)
		wireColumnIndexer = tarHintInfo.wireColumnOffset + 1
	}

	if curDrawLineHintInfo == nil {
		renderLine.AddWireMark(HintRuneMarkSpace, wireColumnsWidth-wireColumnIndexer)
	} else {
		renderLine.AddWireMark(HintRuneMarkHorizontal, wireColumnsWidth-wireColumnIndexer)
	}
}

func (ss *Diagnostic) visitCodeColumnsOfMarkLine(renderLine *RenderDiagnosticLine, dl *Line, rlInfo *reportLinesInfo) {
	hintSourceOffset := dl.Offset + rlInfo.commonLeadingSpaceCount
	for _, hInfo := range rlInfo.lineHintInfos[dl.Line] {
		var mark HintRuneMark
		if hInfo.primary {
			mark = HintRuneMarkPrimary
		} else {
			mark = HintRuneMarkSecondary
		}

		if hInfo.isWireStart(dl.Line) {
			renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, hInfo.startOffset-hintSourceOffset)
			renderLine.AddCodeMark(mark, hInfo.hint.Level, 1)
			hintSourceOffset = hInfo.startOffset + 1
		} else if hInfo.isWireEnd(dl.Line) {
			renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, hInfo.endOffset-1-hintSourceOffset)
			renderLine.AddCodeMark(mark, hInfo.hint.Level, 1)
			hintSourceOffset = hInfo.endOffset
		} else {
			renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, hInfo.startOffset-hintSourceOffset)
			renderLine.AddCodeMark(mark, hInfo.hint.Level, hInfo.endOffset-hInfo.startOffset)
			hintSourceOffset = hInfo.endOffset
		}
	}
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
		// 目标列在右边，将 indexer 移动到目标列
		if drawLineOffset-codeColumnIndexer > 0 {
			var mark HintRuneMark
			if curDrawLineHintInfo != nil && !isPassCurDrawLineHint {
				mark = HintRuneMarkHorizontal
			} else {
				mark = HintRuneMarkSpace
			}

			renderLine.AddCodeMark(mark, LevelNone, drawLineOffset-codeColumnIndexer)
			codeColumnIndexer = drawLineOffset
		}

		if tarHintInfo == curDrawLineHintInfo {
			isPassCurDrawLineHint = true
		}

		if curDrawLineHintInfo == nil {
			if tarHintInfo.textLineCount == 0 || tarHintInfo.isWireStart(dl.Line) {
				// 当前是空行，因为空行一定在开始占据的行或无文本的结束占据的行下面，所以一定为空
				renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 1)
			} else {
				if curDrawLineOffset < tarHintInfo.endDrawLineOffset {
					renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
				} else {
					// 注意，空行一定会撞到文本所在列，且右边的文本所在列的行偏移始终小于左边，一定不存在当前为空行且偏移超过文本列的情况
					// 且必定 curDrawLineOffset < tarHintInfo.endDrawLineOffset + tarHintInfo.textLineCount
					ss.visitWireColumnsText(renderLine, curDrawLineOffset, tarHintInfo)
					break
				}
			}
		} else {
			if curDrawLineHintInfo == tarHintInfo {
				// 列存在连线，因此一定不为单行列
				if tarHintInfo.isWireEnd(dl.Line) && tarHintInfo.textLineCount > 0 {
					ss.visitWireColumnsText(renderLine, curDrawLineOffset, tarHintInfo)
					break
				}

				renderLine.AddCodeMark(HintRuneMarkUpLeft, LevelNone, 1)
			} else if isPassCurDrawLineHint {
				// 当前列在连线列右边
				// 注意，有文本的连线结束右边不会有可打印列，因此不会运行到这里来

				if tarHintInfo.isWireEnd(dl.Line) {
					if curDrawLineHintInfo.isWireStart(dl.Line) || curDrawLineOffset < tarHintInfo.endDrawLineOffset {
						renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
					} else {
						renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 1)
					}
				} else if tarHintInfo.isWireStart(dl.Line) {
					renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
				} else if tarHintInfo.textLineCount == 0 {
					renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 1)
				} else if tarHintInfo.endDrawLineOffset+tarHintInfo.textLineCount <= curDrawLineOffset {
					break
				} else if tarHintInfo.endDrawLineOffset > curDrawLineOffset {
					renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
				} else {
					ss.visitWireColumnsText(renderLine, curDrawLineOffset, tarHintInfo)
					break
				}
			} else {
				// 当前列在连线列左边

				if curDrawLineHintInfo.isWireEnd(dl.Line) {
					if (tarHintInfo.isWireStart(dl.Line) && tarHintInfo.startDrawLineOffset > curDrawLineHintInfo.endDrawLineOffset) ||
						(!tarHintInfo.isWireStart(dl.Line) && tarHintInfo.endDrawLineOffset > curDrawLineHintInfo.endDrawLineOffset) {

						renderLine.AddCodeMark(HintRuneMarkCross, LevelNone, 1)
					} else {
						renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
					}
				} else {
					if tarHintInfo.textLineCount > 0 && !tarHintInfo.isWireStart(dl.Line) &&
						tarHintInfo.endDrawLineOffset > curDrawLineHintInfo.startDrawLineOffset {

						renderLine.AddCodeMark(HintRuneMarkCross, LevelNone, 1)
					} else {
						renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
					}
				}
			}
		}

		codeColumnIndexer += 1
	}
}

func (ss *Diagnostic) visitWireColumnsText(renderLine *RenderDiagnosticLine, curDrawLineOffset int, hInfo *hintInfo) {
	// 所有消息的第一行
	isFirstLineOfAllMessages := false
	// 最后一条消息的第一行
	isStartLineOfLastMessage := false
	// 最后一条消息的非首行
	isAfterStartLineOfLastMessage := false
	// 中间消息的第一行
	isIntermediateStartLineOfMessage := false

	lineDelta := curDrawLineOffset - hInfo.endDrawLineOffset
	hintMessageCount := len(hInfo.hint.Messages)
	for i := 0; i < hintMessageCount; i++ {
		message := hInfo.hint.Messages[i]
		for j := 0; j < len(message.Texts); j++ {
			if lineDelta == 0 {
				isFirstLineOfAllMessages = j == 0 && i == 0
				isStartLineOfLastMessage = j == 0 && i == hintMessageCount-1
				isAfterStartLineOfLastMessage = j > 0 && i == hintMessageCount-1
				isIntermediateStartLineOfMessage = j == 0 && i > 0 && i < hintMessageCount-1

				renderLine.SetIsFirstLine(j == 0)
				renderLine.SetText(message.Texts[j])
				if message.Level != LevelNone {
					renderLine.SetTextLevel(message.Level)
				} else {
					renderLine.SetTextLevel(hInfo.hint.Level)
				}

				goto outer
			}

			lineDelta--
		}
	}

outer:
	if isFirstLineOfAllMessages {
		var mark HintRuneMark
		if isStartLineOfLastMessage {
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
	} else if isIntermediateStartLineOfMessage {
		renderLine.AddCodeMark(HintRuneMarkUpDownRight, LevelNone, 1)
		renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
	} else if isStartLineOfLastMessage {
		renderLine.AddCodeMark(HintRuneMarkUpRight, LevelNone, 1)
		renderLine.AddCodeMark(HintRuneMarkHorizontal, LevelNone, 1)
	} else if isAfterStartLineOfLastMessage {
		renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 2)
	} else {
		renderLine.AddCodeMark(HintRuneMarkVertical, LevelNone, 1)
		renderLine.AddCodeMark(HintRuneMarkSpace, LevelNone, 1)
	}
}
