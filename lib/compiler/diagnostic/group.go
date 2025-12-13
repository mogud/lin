package diagnostic

// DiagnosticGroup represents a collection of related diagnostics.
// It replaces the linked list structure (Next pointer) with a slice-based approach.
type DiagnosticGroup struct {
	diagnostics []*Diagnostic
}

// NewDiagnosticGroup creates a new DiagnosticGroup.
func NewDiagnosticGroup(diagnostics ...*Diagnostic) *DiagnosticGroup {
	return &DiagnosticGroup{
		diagnostics: diagnostics,
	}
}

// Add appends a diagnostic to the group.
func (g *DiagnosticGroup) Add(d *Diagnostic) {
	if d != nil {
		g.diagnostics = append(g.diagnostics, d)
	}
}

// AddAll appends multiple diagnostics to the group.
func (g *DiagnosticGroup) AddAll(diagnostics []*Diagnostic) {
	for _, d := range diagnostics {
		if d != nil {
			g.diagnostics = append(g.diagnostics, d)
		}
	}
}

// Count returns the number of diagnostics in the group.
func (g *DiagnosticGroup) Count() int {
	return len(g.diagnostics)
}

// At returns the diagnostic at the specified index, or nil if out of bounds.
func (g *DiagnosticGroup) At(index int) *Diagnostic {
	if index < 0 || index >= len(g.diagnostics) {
		return nil
	}
	return g.diagnostics[index]
}

// Diagnostics returns all diagnostics in the group.
func (g *DiagnosticGroup) Diagnostics() []*Diagnostic {
	return g.diagnostics
}

// CalculateLineNumberWidth calculates the maximum width of the line number field
// across all diagnostics in the group.
func (g *DiagnosticGroup) CalculateLineNumberWidth() int {
	maxWidth := 2 // Default minimum width
	for _, d := range g.diagnostics {
		if d != nil {
			width := d.calculateLineNumberWidthOfSingleDiagnostic()
			if width > maxWidth {
				maxWidth = width
			}
		}
	}
	return maxWidth
}

// Report renders all diagnostics in the group to the specified device.
func (g *DiagnosticGroup) Report(device RenderDevice) error {
	if device == nil {
		return ErrNilRenderDevice
	}

	lineNumberWidth := g.CalculateLineNumberWidth()
	renderTarget := NewRenderDiagnosticGroup(lineNumberWidth)

	renderer := NewDiagnosticRenderer()
	for _, d := range g.diagnostics {
		if d != nil {
			if err := renderer.RenderDiagnostic(d, renderTarget, lineNumberWidth); err != nil {
				return err
			}
		}
	}

	device.WriteDiagnosticGroup(renderTarget)
	return nil
}
