package types

// NewString creates a new compiler string type from a byte slice.
func NewString(payload []byte) *String {
	return &String{payload: payload}
}

// String represents a string type used in the compiler.
type String struct {
	payload []byte
}

// Length returns the length of the string as a USize.
func (ss *String) Length() *USize {
	return &USize{payload: int64(len(ss.payload))}
}

// LengthGo returns the length of the string as a Go int.
func (ss *String) LengthGo() int {
	return len(ss.payload)
}
