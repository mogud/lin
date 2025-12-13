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
	ssCanResolve := ss.canResolve(line)
	otherCanResolve := other.canResolve(line)

	// 情况1: 两个都是可解析行
	if ssCanResolve && otherCanResolve {
		return ss.crossPositionBothResolvable(other, line)
	}

	// 情况2: 只有当前是可解析行
	if ssCanResolve && !otherCanResolve {
		return ss.crossPositionSelfResolvable(other, line)
	}

	// 情况3: 只有另一个是可解析行
	if !ssCanResolve && otherCanResolve {
		return ss.crossPositionOtherResolvable(other, line)
	}

	// 情况4: 两个都不是可解析行，没有交点
	return -1, -1
}

// crossPositionBothResolvable 处理两个 hintInfo 都是可解析行的情况
func (ss *hintInfo) crossPositionBothResolvable(other *hintInfo, line int) (int, int) {
	// 两个都是结束行
	if ss.isWireEnd(line) && other.isWireEnd(line) {
		return ss.crossPositionBothEnd(other)
	}

	// 当前是起始行，另一个是结束行
	if ss.isWireStart(line) && other.isWireEnd(line) {
		return ss.crossPositionStartEnd(other)
	}

	// 当前是结束行，另一个是起始行
	if ss.isWireEnd(line) && other.isWireStart(line) {
		return ss.crossPositionEndStart(other)
	}

	// 其他情况（如两个都是起始行）没有交点
	return -1, -1
}

// crossPositionBothEnd 处理两个 hintInfo 都是结束行的情况
func (ss *hintInfo) crossPositionBothEnd(other *hintInfo) (int, int) {
	// 当前列偏移量小于另一个，且文本行偏移量也小于另一个
	if ss.wireColumnOffset < other.wireColumnOffset && ss.endDrawLineOffset < other.endDrawLineOffset {
		return other.wireColumnOffset, ss.endDrawLineOffset
	}

	// 当前列偏移量大于另一个，且文本行偏移量也大于另一个
	if ss.wireColumnOffset > other.wireColumnOffset && ss.endDrawLineOffset > other.endDrawLineOffset {
		return ss.wireColumnOffset, other.endDrawLineOffset
	}

	// 其他情况没有交点
	return -1, -1
}

// crossPositionStartEnd 处理当前是起始行，另一个是结束行的情况
func (ss *hintInfo) crossPositionStartEnd(other *hintInfo) (int, int) {
	// 当前的水平行偏移量必须小于另一个的文本行偏移量
	if ss.startDrawLineOffset >= other.endDrawLineOffset {
		return -1, -1
	}

	// 当前列偏移量大于另一个
	if ss.wireColumnOffset > other.wireColumnOffset {
		return ss.wireColumnOffset, other.endDrawLineOffset
	}

	// 当前列偏移量小于或等于另一个
	return other.wireColumnOffset, ss.startDrawLineOffset
}

// crossPositionEndStart 处理当前是结束行，另一个是起始行的情况
func (ss *hintInfo) crossPositionEndStart(other *hintInfo) (int, int) {
	// 当前的文本行偏移量必须大于另一个的水平行偏移量
	if ss.endDrawLineOffset <= other.startDrawLineOffset {
		return -1, -1
	}

	// 当前列偏移量大于另一个
	if ss.wireColumnOffset > other.wireColumnOffset {
		return ss.wireColumnOffset, other.startDrawLineOffset
	}

	// 当前列偏移量小于或等于另一个
	return other.wireColumnOffset, ss.endDrawLineOffset
}

// crossPositionSelfResolvable 处理只有当前是可解析行的情况
func (ss *hintInfo) crossPositionSelfResolvable(other *hintInfo, line int) (int, int) {
	// 当前列偏移量必须小于另一个
	if ss.wireColumnOffset >= other.wireColumnOffset {
		return -1, -1
	}

	// 根据当前是起始行还是结束行返回相应的行偏移量
	if ss.isWireStart(line) {
		return other.wireColumnOffset, ss.startDrawLineOffset
	}
	return other.wireColumnOffset, ss.endDrawLineOffset
}

// crossPositionOtherResolvable 处理只有另一个是可解析行的情况
func (ss *hintInfo) crossPositionOtherResolvable(other *hintInfo, line int) (int, int) {
	// 当前列偏移量必须大于另一个
	if ss.wireColumnOffset <= other.wireColumnOffset {
		return -1, -1
	}

	// 根据另一个是起始行还是结束行返回相应的行偏移量
	if other.isWireStart(line) {
		return ss.wireColumnOffset, other.startDrawLineOffset
	}
	return ss.wireColumnOffset, other.endDrawLineOffset
}
