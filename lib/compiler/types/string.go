package types

func NewXString(payload []byte) *XString {
	return &XString{payload: payload}
}

type XString struct {
	payload []byte
}

func (ss *XString) Length() *XUSize {
	return &XUSize{payload: int64(len(ss.payload))}
}

func (ss *XString) LengthGo() int {
	return len(ss.payload)
}
