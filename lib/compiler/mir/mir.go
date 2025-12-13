package mir

// MIR represents the Medium-level Intermediate Representation.
// It contains a collection of functions in SSA form.
type MIR struct {
	Functions []*Function
}

// NewMIR creates a new MIR instance.
func NewMIR() *MIR {
	return &MIR{
		Functions: make([]*Function, 0),
	}
}

// AddFunction adds a function to the MIR.
func (m *MIR) AddFunction(fn *Function) {
	m.Functions = append(m.Functions, fn)
}

// String returns a string representation of the MIR.
func (m *MIR) String() string {
	result := ""
	for i, fn := range m.Functions {
		if i > 0 {
			result += "\n"
		}
		result += fn.String()
	}
	return result
}

