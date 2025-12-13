package diagnostic

import (
	"math"
	"sort"

	"github.com/mogud/lin/lib/container"
)

type reportLinesInfo struct {
	keyLines                []*Line
	hasFoldLinesAbove       map[int]bool              // line: hasFoldLinesAbove
	lineHintInfos           map[int][]*hintInfo       // line: hintInfos
	drawHintInfos           map[int]map[int]*hintInfo // line: drawLine: hintInfo
	drawLineCount           map[int]int               // line: drawLineCount
	commonLeadingSpaceCount int
}

func newReportLinesInfo(hints []*Hint, source Source, fullSource bool) *reportLinesInfo {
	rlInfo := &reportLinesInfo{
		keyLines:                nil,
		hasFoldLinesAbove:       nil,
		lineHintInfos:           nil,
		drawHintInfos:           nil,
		drawLineCount:           nil,
		commonLeadingSpaceCount: 0,
	}
	rlInfo.initLinesInfo(hints, source, fullSource)
	rlInfo.initDrawInfo()
	return rlInfo
}

func (r *reportLinesInfo) initLinesInfo(hints []*Hint, source Source, fullSource bool) {
	keyLinesRecord := map[int]*Line{}
	hasFoldLines := map[int]bool{}
	lineHintInfos := map[int][]*hintInfo{}
	for idx, hint := range hints {
		startOffset := hint.Location.Offset
		endOffset := hint.Location.Offset + hint.Location.Length
		startLoc := source.GetLocationByOffset(startOffset, 1)
		endLoc := source.GetLocationByOffset(endOffset-1, 1)
		if startLoc == nil || endLoc == nil {
			// 跳过无效的位置信息
			continue
		}
		startLine := startLoc.Line
		endLine := endLoc.Line
		hInfo := &hintInfo{
			primary:             idx == 0,
			startLine:           startLine,
			startOffset:         startOffset,
			endLine:             endLine,
			endOffset:           endOffset,
			wireColumnOffset:    -1,
			startDrawLineOffset: -1,
			endDrawLineOffset:   -1,
			textLineCount:       -1,
			hint:                hint,
		}

		if _, ok := keyLinesRecord[startLine]; !ok {
			dl := source.GetLine(startLine)
			keyLinesRecord[startLine] = dl
		}

		lineHintInfos[startLine] = append(lineHintInfos[startLine], hInfo)

		if startLine == endLine {
			continue
		}

		if _, ok := keyLinesRecord[endLine]; !ok {
			dl := source.GetLine(endLine)
			keyLinesRecord[endLine] = dl
		}

		lineHintInfos[endLine] = append(lineHintInfos[endLine], hInfo)
	}

	for line, infos := range lineHintInfos {
		sort.Slice(infos, func(i, j int) bool {
			return infos[i].getResolveLineOffset(line) < infos[j].getResolveLineOffset(line)
		})
	}

	var keyLines []*Line
	if fullSource {
		keyLines = source.GetAllLines()
	} else {
		keyLines = make([]*Line, 0, len(keyLinesRecord))
		for _, line := range keyLinesRecord {
			keyLines = append(keyLines, line)
		}
		sort.Slice(keyLines, func(i, j int) bool {
			return keyLines[i].Line < keyLines[j].Line
		})
	}

	// 补充关键行，让代码显示具有连续性
	curKeyLinesCount := len(keyLines)
	for i := 0; i < curKeyLinesCount-1; i++ {
		dl := keyLines[i]
		delta := keyLines[i+1].Line - keyLines[i].Line - 1
		if delta <= 3 {
			// 若中间间隔 3 行及以下，则补充所有行
			for j := 1; j <= delta; j++ {
				line := dl.Line + j
				ndl := source.GetLine(line)
				keyLines = append(keyLines, ndl)
				lineHintInfos[line] = []*hintInfo{}
			}
		} else {
			// 若中间间隔 4 行及以上，则只补充头尾两行
			lineBeforeFold := dl.Line + 1
			dlBeforeFold := source.GetLine(lineBeforeFold)
			keyLines = append(keyLines, dlBeforeFold)
			lineHintInfos[lineBeforeFold] = []*hintInfo{}

			lineAfterFold := keyLines[i+1].Line - 1
			dlAfterFold := source.GetLine(lineAfterFold)
			keyLines = append(keyLines, dlAfterFold)
			lineHintInfos[lineAfterFold] = []*hintInfo{}

			hasFoldLines[lineAfterFold] = true
		}
	}

	sort.Slice(keyLines, func(i, j int) bool {
		return keyLines[i].Line < keyLines[j].Line
	})

	r.keyLines = keyLines
	r.hasFoldLinesAbove = hasFoldLines
	r.lineHintInfos = lineHintInfos
}

func (r *reportLinesInfo) initDrawInfo() {
	// 记录所有 Hint 在所有代码行及绘制行的位置
	drawHintInfos := map[int]map[int]*hintInfo{}
	// 记录所有代码行对应的绘制行行数
	drawLineCount := map[int]int{}
	// 当前代码展示区域共同的代码前置空格数，用以消除多余的缩进空白字符
	commonLeadingSpaceCount := math.MaxInt

	for _, dl := range r.keyLines {
		commonLeadingSpaceCount = min(commonLeadingSpaceCount, dl.LeadingSpaceCount)

		curLine := dl.Line
		hintInfos := r.lineHintInfos[curLine]

		// 固定绘制行数量，即包含无文本的范围 Hint 结束和范围 Hint 开始
		fixedDrawLineCount := 0

		// 记录当前代码行的范围 Hint 的横线行，key：横线所在行偏移 value: 横线所属 hintInfo
		drawLineHintInfos := map[int]*hintInfo{}

		// Iterate in order, first calculate the draw line offset for range hints that end without text
		for _, hInfo := range hintInfos {
			// The text line count will be calculated when processing hint start, so when we encounter the same hint in subsequent lines, it will have a text line count
			if hInfo.textLineCount != 0 || !hInfo.isRangeEnd(curLine) {
				continue
			}

			drawLineHintInfos[fixedDrawLineCount] = hInfo
			hInfo.endDrawLineOffset = fixedDrawLineCount
			fixedDrawLineCount++
		}

		// Iterate in order, calculate the draw line offset for range hint starts; also calculate text line count for all hints
		for _, hInfo := range hintInfos {
			if hInfo.isRangeStart(curLine) {
				drawLineHintInfos[fixedDrawLineCount] = hInfo
				hInfo.startDrawLineOffset = fixedDrawLineCount
				fixedDrawLineCount++
			}

			// Text has already been calculated when hint starts, so don't calculate again when hint ends
			if hInfo.isRangeEnd(curLine) {
				continue
			}

			hInfo.textLineCount = 0
			for _, message := range hInfo.hint.Messages {
				hInfo.textLineCount += len(message.Texts)
			}
		}

		// 右边已经占据的行数量
		rightOccupiedLineCount := 0
		// 逆序遍历，计算需要插入文本的 Column
		for i := len(hintInfos) - 1; i >= 0; i-- {
			hInfo := hintInfos[i]

			// 1. If it's a range hint end, it must occupy lines, so it must be below the fixed horizontal line
			// 2. If it's another type of hint, subsequent hints' text also needs to be below the fixed horizontal line
			// 3. When iterating without encountering a range hint, text can occupy the line where the fixed horizontal line is; once encountered, start counting from below the fixed horizontal line
			if hInfo.isRangeHint() {
				if rightOccupiedLineCount < fixedDrawLineCount {
					rightOccupiedLineCount = fixedDrawLineCount
				}
			}

			// No need to calculate start line for hints without text; range hint start lines are fixed lines and don't need calculation
			if hInfo.isRangeStart(curLine) || hInfo.textLineCount == 0 {
				continue
			}

			hInfo.endDrawLineOffset = rightOccupiedLineCount
			rightOccupiedLineCount += hInfo.textLineCount

			// Here we only have range hint ends with text
			if hInfo.isRangeHint() {
				drawLineHintInfos[hInfo.endDrawLineOffset] = hInfo
			}
		}
		drawLineCount[curLine] = max(rightOccupiedLineCount, fixedDrawLineCount)
		drawHintInfos[curLine] = drawLineHintInfos
	}

	r.drawHintInfos = drawHintInfos
	r.drawLineCount = drawLineCount
	r.commonLeadingSpaceCount = commonLeadingSpaceCount
}

func (r *reportLinesInfo) addRangeStartHintInfo(target *container.LinkedList[*hintInfo], line int) int {
	wireColumnsWidth := 0
	for _, hInfo := range r.lineHintInfos[line] {
		if !hInfo.isRangeStart(line) {
			continue
		}

		if target.GetLength() == 0 {
			hInfo.wireColumnOffset = 0
		} else {
			availOffset := 0
			for node := target.GetFirst(); node != nil; node = node.GetNext() {
				if node.Get().wireColumnOffset != availOffset {
					hInfo.wireColumnOffset = availOffset
					target.AddBefore(node, hInfo)
					availOffset = -1
					break
				}

				availOffset++
			}

			// 找到了空位就复用
			if availOffset == -1 {
				continue
			}

			hInfo.wireColumnOffset = target.GetLast().Get().wireColumnOffset + 1
		}
		target.AddLast(hInfo)
		wireColumnsWidth = max(wireColumnsWidth, hInfo.wireColumnOffset+1)
	}
	return wireColumnsWidth
}

func (r *reportLinesInfo) removeRangeEndHintInfo(target *container.LinkedList[*hintInfo], line int) {
	for node := target.GetFirst(); node != nil; node = node.GetNext() {
		if node.Get().isRangeEnd(line) {
			target.Remove(node)
		}
	}
}
