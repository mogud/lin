package types

type XUSize struct {
	payload int64
}

func (ss *XUSize) SizeGo() int {
	return 8
}
