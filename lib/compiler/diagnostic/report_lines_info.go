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
			// Skip invalid location information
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

	// Supplement key lines to make code display continuous
	curKeyLinesCount := len(keyLines)
	for i := 0; i < curKeyLinesCount-1; i++ {
		dl := keyLines[i]
		delta := keyLines[i+1].Line - keyLines[i].Line - 1
		if delta <= 3 {
			// If the gap is 3 lines or less, supplement all lines
			for j := 1; j <= delta; j++ {
				line := dl.Line + j
				ndl := source.GetLine(line)
				keyLines = append(keyLines, ndl)
				lineHintInfos[line] = []*hintInfo{}
			}
		} else {
			// If the gap is 4 lines or more, only supplement the first and last lines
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
	// Record the positions of all Hints in all code lines and drawing lines
	drawHintInfos := map[int]map[int]*hintInfo{}
	// Record the drawing line count corresponding to all code lines
	drawLineCount := map[int]int{}
	// Common leading space count of code in the current code display area, used to eliminate redundant indentation whitespace
	commonLeadingSpaceCount := math.MaxInt

	for _, dl := range r.keyLines {
		commonLeadingSpaceCount = min(commonLeadingSpaceCount, dl.LeadingSpaceCount)

		curLine := dl.Line
		hintInfos := r.lineHintInfos[curLine]

		// Fixed drawing line count, i.e., including range Hint end without text and range Hint start
		fixedDrawLineCount := 0

		// Record the horizontal line rows of range Hints for the current code line, key: horizontal line row offset, value: hintInfo to which the horizontal line belongs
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

		// Number of lines already occupied on the right
		rightOccupiedLineCount := 0
		// Iterate in reverse order to calculate the Column where text needs to be inserted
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

			// Reuse if an empty slot is found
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
