package types

// USize represents an unsigned size value used in the compiler.
type USize struct {
	payload int64
}

// SizeGo returns the size in bytes for Go representation.
func (ss *USize) SizeGo() int {
	return 8
}
