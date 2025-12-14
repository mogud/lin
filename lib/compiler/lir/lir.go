package lir

// LIR represents the Lin Intermediate Representation.
// It contains a collection of functions in SSA form.
type LIR struct {
	Functions []*Function
}

// NewLIR creates a new LIR instance.
func NewLIR() *LIR {
	return &LIR{
		Functions: make([]*Function, 0),
	}
}

// AddFunction adds a function to the LIR.
func (m *LIR) AddFunction(fn *Function) {
	m.Functions = append(m.Functions, fn)
}

// String returns a string representation of the LIR.
func (m *LIR) String() string {
	result := ""
	for i, fn := range m.Functions {
		if i > 0 {
			result += "\n"
		}
		result += fn.String()
	}
	return result
}

