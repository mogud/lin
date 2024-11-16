package diagnostic

import (
	"fmt"
	"strings"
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
	lineNumberWidth := 2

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
	// 同 diagnostic 公用的行号宽度，根据每行行号的长度动态确定，不包含两边的空格
	commonLineNumberWidth := ss.CalculateLineNumberWidth()
	ss.reportCurrent(device, commonLineNumberWidth)

	for next := ss.Next; next != nil; next = next.Next {
		next.reportCurrent(device, commonLineNumberWidth)
	}
}

func (ss *Diagnostic) reportCurrent(device RenderDevice, lineNumberWidth int) {
	// 首行
	var firstLineHead string
	if ss.CodeIndex != 0 {
		firstLineHead = fmt.Sprintf("%s[%d]", ss.GetLevel(), ss.CodeIndex)
	} else {
		firstLineHead = ss.GetLevel().String()
	}
	device.WriteTextByLevel(firstLineHead, ss.GetLevel())
	device.WriteText(fmt.Sprintf(": %v\n", ss.Text))

	// 源码位置行
	device.WriteText(strings.Repeat(" ", lineNumberWidth+1))
	device.WriteSymbol(HintSymbolTypePath)
	sourcePath := ss.Source.GetPath()
	if len(sourcePath) == 0 {
		sourcePath = "[Memory]"
	}
	device.WriteText(fmt.Sprintf(" %s:%d:%d\n", sourcePath, ss.GetLine(), ss.GetColumn()))

	previousBlockHasCode := ss.reportBlockBody(device, ss.Hints, ss.Source, lineNumberWidth, false)
	for _, block := range ss.Blocks {
		// 若前面的诊断块有代码，则添加空行
		if previousBlockHasCode {
			device.WriteText(strings.Repeat(" ", lineNumberWidth+2))
			device.WriteSymbol(HintSymbolTypeVertical)
			device.WriteLine()
		}

		blockLevel := block.Message.Level
		blockLevelText := blockLevel.String()
		for idx, text := range block.Message.Texts {
			device.WriteText(strings.Repeat(" ", lineNumberWidth+2))
			if idx == 0 {
				device.WriteSymbol(HintSymbolTypeBlock)
				device.WriteText(" ")
				device.WriteTextByLevel(blockLevelText, blockLevel)
				device.WriteText(": ")
			} else {
				device.WriteSymbol(HintSymbolTypeVertical)
				device.WriteText(strings.Repeat(" ", len(blockLevelText)+3))
			}

			device.WriteText(text)
			device.WriteLine()
		}

		blockSource := block.Source
		if blockSource == nil {
			blockSource = ss.Source
		}
		previousBlockHasCode = ss.reportBlockBody(device, block.Hints, blockSource, lineNumberWidth, block.Source != nil)
	}
}

func (ss *Diagnostic) reportBlockBody(device RenderDevice, hints []*Hint, source Source, lineNumberWidth int, fullSource bool) bool {
	rlInfo := newReportLinesInfo(hints, source, fullSource)

	// 0. 写入代码块前面的空行
	if len(rlInfo.keyLines) > 0 {
		device.WriteText(strings.Repeat(" ", lineNumberWidth+2))
		device.WriteSymbol(HintSymbolTypeVertical)
		device.WriteLine()
	}

	//rangeHintHeadColumnWidth := 0

	_ = rlInfo

	// TODO
	return true
}
