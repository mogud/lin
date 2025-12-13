package diagnostic

type Hint struct {
	Level    Level
	Location *Location
	Messages []*LevelMessage
}

type hintInfo struct {
	primary             bool  // 是否是主提示
	startLine           int   // 开始行号
	startOffset         int   // 开始点偏移
	endLine             int   // 结束行号，为有效值前进一位
	endOffset           int   // 结束点偏移，为有效值前进一位
	wireColumnOffset    int   // 范围 Hint 中间垂直连线的列偏移，默认为 -1
	startDrawLineOffset int   // 范围 Hint 起始横线的行偏移，默认为 -1
	endDrawLineOffset   int   // 范围 Hint 结束横线的行偏移或提示文本的行偏移，-1 代表未计算
	textLineCount       int   // 提示文本的行数
	hint                *Hint // 提示对象
}

func (ss *hintInfo) canResolve(line int) bool {
	return ss.startLine == line || ss.endLine == line
}

func (ss *hintInfo) isWireHint() bool {
	return ss.startLine != ss.endLine
}

func (ss *hintInfo) isWireStart(line int) bool {
	return ss.isWireHint() && ss.startLine == line
}

func (ss *hintInfo) isWireEnd(line int) bool {
	return ss.isWireHint() && ss.endLine == line
}

// getResolveLineOffset 根据给定的行号获取解析线的偏移量。
// 如果给定的行号不是解析线，则返回-1。
// 如果解析线只有一行或当前行是解析线的起始行，则返回起始点偏移量。
// 否则，返回结束点偏移量减一，以表示解析线的结束位置。
func (ss *hintInfo) getResolveLineOffset(line int) int {
	// 检查当前行是否为解析线，如果不是，则返回-1。
	if !ss.canResolve(line) {
		return -1
	}

	// 如果解析线只有一行或当前行是解析线的起始行，返回起始点偏移量。
	if ss.startLine == ss.endLine || ss.startLine == line {
		return ss.startOffset
	}

	// 返回结束点偏移量减一，以表示解析线的结束位置。
	return ss.endOffset - 1
}

// getLineCrossPosition 计算两个 hintInfo 实例在指定行的交点位置。
// 如果交点存在，则返回交点的列偏移量和行偏移量；如果不存在，则返回 -1。
// 参数:
//
//	other *hintInfo: 另一个 hintInfo 实例，用于计算交点。
//	line int: 指定的行号。
//
// 返回值:
//
//	wireColumnOffset int: 交点的列偏移量。
//	drawLineOffset int: 交点的行偏移量。
func (ss *hintInfo) getLineCrossPosition(other *hintInfo, line int) (crossColumnOffset int, crossLineOffset int) {
	// 当两个 hintInfo 实例都是可解析行且都是它们各自范围的结束行时
	if ss.canResolve(line) && other.canResolve(line) {
		if ss.isWireEnd(line) && other.isWireEnd(line) {
			// 如果当前实例的列偏移量小于另一个实例且文本行偏移量也小于另一个实例，返回另一个实例的列偏移量和当前实例的文本行偏移量
			if ss.wireColumnOffset < other.wireColumnOffset && ss.endDrawLineOffset < other.endDrawLineOffset {
				return other.wireColumnOffset, ss.endDrawLineOffset
			}

			// 如果当前实例的列偏移量大于另一个实例且文本行偏移量也大于另一个实例，返回当前实例的列偏移量和另一个实例的文本行偏移量
			if ss.wireColumnOffset > other.wireColumnOffset && ss.endDrawLineOffset > other.endDrawLineOffset {
				return ss.wireColumnOffset, other.endDrawLineOffset
			}
		} else if ss.isWireStart(line) && other.isWireEnd(line) {
			// 如果当前实例是起始行而另一个实例是结束行，并且当前实例的水平行偏移量小于另一个实例的文本行偏移量
			if ss.startDrawLineOffset < other.endDrawLineOffset {
				// 如果当前实例的列偏移量大于另一个实例，返回当前实例的列偏移量和另一个实例的文本行偏移量
				if ss.wireColumnOffset > other.wireColumnOffset {
					return ss.wireColumnOffset, other.endDrawLineOffset
				}
				return other.wireColumnOffset, ss.startDrawLineOffset
			}
		} else if ss.isWireEnd(line) && other.isWireStart(line) {
			// 如果当前实例是结束行而另一个实例是起始行，并且当前实例的文本行偏移量大于另一个实例的水平行偏移量
			if ss.endDrawLineOffset > other.startDrawLineOffset {
				// 如果当前实例的列偏移量大于另一个实例，返回当前实例的列偏移量和另一个实例的水平行偏移量
				if ss.wireColumnOffset > other.wireColumnOffset {
					return ss.wireColumnOffset, other.startDrawLineOffset
				}
				return other.wireColumnOffset, ss.endDrawLineOffset
			}
		}
	} else if ss.canResolve(line) && !other.canResolve(line) {
		// 如果当前实例是可解析行但另一个实例不是，并且当前实例的列偏移量小于另一个实例
		if ss.wireColumnOffset < other.wireColumnOffset {
			// 如果当前实例是起始行，返回另一个实例的列偏移量和当前实例的水平行偏移量
			if ss.isWireStart(line) {
				return other.wireColumnOffset, ss.startDrawLineOffset
			}
			return other.wireColumnOffset, ss.endDrawLineOffset
		}
	} else if !ss.canResolve(line) && other.canResolve(line) {
		// 如果当前实例不是可解析行但另一个实例是，并且当前实例的列偏移量大于另一个实例
		if ss.wireColumnOffset > other.wireColumnOffset {
			// 如果另一个实例是起始行，返回当前实例的列偏移量和另一个实例的水平行偏移量
			if other.isWireStart(line) {
				return ss.wireColumnOffset, other.startDrawLineOffset
			}
			return ss.wireColumnOffset, other.endDrawLineOffset
		}
	}
	// 如果以上条件都不满足，返回 -1 表示没有找到有效的交点位置
	return -1, -1
}
