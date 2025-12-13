package diagnostic

type Diagnostic struct {
	Source    Source
	CodeIndex int
	Text      string
	Hints     []*Hint
	Blocks    []*Block
}

// Validate validates the diagnostic data and returns an error if invalid.
func (d *Diagnostic) Validate() error {
	if d.Source == nil {
		return ErrNilSource
	}
	for _, hint := range d.Hints {
		if hint == nil {
			continue
		}
		if hint.Location == nil {
			return ErrInvalidLocation
		}
	}
	return nil
}

// GetLine returns the starting line number of the first hint.
// Deprecated: Use GetMinLine() for more accurate results.
// If there are no hints (Hints is empty), it returns -1.
func (d *Diagnostic) GetLine() int {
	return d.GetMinLine()
}

// GetColumn returns the starting column number of the first diagnostic hint.
// Deprecated: Use GetMinColumn() for more accurate results.
// If there are no diagnostic hints (i.e., Hints is empty), it returns -1.
func (d *Diagnostic) GetColumn() int {
	return d.GetMinColumn()
}

// GetLevel returns the level of the diagnostic.
// Deprecated: Use GetPrimaryLevel() for more accurate results.
// If there are no hints (Hints is empty), it returns LevelNone.
func (d *Diagnostic) GetLevel() Level {
	return d.GetPrimaryLevel()
}

// GetMinLine returns the minimum line number among all hints.
// Returns -1 if there are no hints.
func (d *Diagnostic) GetMinLine() int {
	if len(d.Hints) == 0 {
		return -1
	}
	// Find first valid hint to initialize minLine
	var minLine int = -1
	for _, hint := range d.Hints {
		if hint != nil && hint.Location != nil {
			if minLine == -1 || hint.Location.Line < minLine {
				minLine = hint.Location.Line
			}
		}
	}
	return minLine
}

// GetMaxLine returns the maximum line number among all hints.
// Returns -1 if there are no hints.
func (d *Diagnostic) GetMaxLine() int {
	if len(d.Hints) == 0 {
		return -1
	}
	// Find first valid hint to initialize maxLine
	var maxLine int = -1
	for _, hint := range d.Hints {
		if hint != nil && hint.Location != nil {
			endLine := hint.Location.Line
			if hint.Location.Length > 0 && d.Source != nil {
				loc := d.Source.GetLocationByOffset(hint.Location.Offset+hint.Location.Length-1, 1)
				if loc != nil {
					endLine = loc.Line
				}
			}
			if maxLine == -1 || endLine > maxLine {
				maxLine = endLine
			}
		}
	}
	return maxLine
}

// GetMinColumn returns the minimum column number among all hints.
// Returns -1 if there are no hints.
func (d *Diagnostic) GetMinColumn() int {
	if len(d.Hints) == 0 {
		return -1
	}
	// Find first valid hint to initialize minCol
	var minCol int = -1
	for _, hint := range d.Hints {
		if hint != nil && hint.Location != nil {
			if minCol == -1 || hint.Location.Column < minCol {
				minCol = hint.Location.Column
			}
		}
	}
	return minCol
}

// GetPrimaryLevel returns the level of the first (primary) hint.
// Returns LevelNone if there are no hints.
func (d *Diagnostic) GetPrimaryLevel() Level {
	if len(d.Hints) == 0 {
		return LevelNone
	}
	if d.Hints[0] != nil {
		return d.Hints[0].Level
	}
	return LevelNone
}

// GetAllLevels returns all unique levels present in the diagnostic's hints.
func (d *Diagnostic) GetAllLevels() []Level {
	levelSet := make(map[Level]bool)
	for _, hint := range d.Hints {
		if hint != nil {
			levelSet[hint.Level] = true
		}
	}
	levels := make([]Level, 0, len(levelSet))
	for level := range levelSet {
		levels = append(levels, level)
	}
	return levels
}

// CalculateLineNumberWidth calculates the line number width required for this diagnostic.
// This is useful for aligning line numbers when printing diagnostic information.
func (d *Diagnostic) CalculateLineNumberWidth() int {
	return d.calculateLineNumberWidthOfSingleDiagnostic()
}

// calculateLineNumberWidthOfSingleDiagnostic calculates the line number width of a single diagnostic.
// This function iterates through all code blocks in the diagnostic, calculates the line number width required for each code block,
// and returns the maximum line number width among all code blocks. The line number width is used to determine the column width required for line numbers when printing diagnostic information.
func (d *Diagnostic) calculateLineNumberWidthOfSingleDiagnostic() int {
	// Initialize line number width to 2, which is an empirical value for handling most cases of one or two digit line numbers.
	lineNumberWidth := 2

	// Iterate through all code blocks in the diagnostic.
	for _, block := range d.Blocks {
		// Get the source code of the current code block, with fallback to diagnostic's source.
		source := block.GetSource(d.Source)

		// Calculate the line number width of the current code block and compare with the existing line number width, take the larger value.
		// This ensures that the final line number width can accommodate the maximum line number among all code blocks.
		lineNumberWidth = max(
			lineNumberWidth,
			d.calculateLineNumberWidthOfCodeBlock(source, block.Hints),
		)
	}

	// Return the calculated maximum line number width.
	return lineNumberWidth
}

// calculateLineNumberWidthOfCodeBlock calculates the line number width of a code block.
// This function analyzes a series of hints to determine the minimum width required to display line numbers.
//
// Parameters:
//
//	source - The source code object used to get location information for specific offsets.
//	hints - An array of hint objects used to calculate the line number width.
//
// Returns:
//
//	The calculated line number width.
func (d *Diagnostic) calculateLineNumberWidthOfCodeBlock(source Source, hints []*Hint) int {
	// Initialize line number width to 0.
	lineNumberWidth := 0

	// Iterate through all hints to find the maximum line number width required.
	for _, hint := range hints {
		// Calculate the start and end offsets of the hint.
		startOffset := hint.Location.Offset
		endOffset := hint.Location.Offset + hint.Location.Length

		// Get the location information corresponding to the start and end offsets.
		startLine := source.GetLocationByOffset(startOffset, 1).Line
		endLine := source.GetLocationByOffset(endOffset-1, 1).Line

		// Update the line number width to ensure it can accommodate the line numbers of the current hint.
		lineNumberWidth = max(
			lineNumberWidth,
			d.calculateLineNumberPrintWidth(startLine),
			d.calculateLineNumberPrintWidth(endLine),
		)
	}

	// Return the final calculated line number width.
	return lineNumberWidth
}

// calculateLineNumberPrintWidth calculates the print width of a line number.
// This function is used to determine the character width required to display a line number in diagnostic messages.
// Parameters:
//
//	n - The maximum line number for which to calculate the print width.
//
// Returns:
//
//	The minimum width required to print the line number.
func (d *Diagnostic) calculateLineNumberPrintWidth(n int) int {
	if n < 1 {
		return 1
	}
	width := 0
	for n > 0 {
		n /= 10
		width++
	}
	return width
}

// Report renders this diagnostic to the specified device.
// Deprecated: Use DiagnosticGroup.Report() for rendering multiple diagnostics together.
func (d *Diagnostic) Report(device RenderDevice) error {
	if device == nil {
		return ErrNilRenderDevice
	}
	group := NewDiagnosticGroup(d)
	return group.Report(device)
}

// All rendering methods have been moved to DiagnosticRenderer.
// The Diagnostic struct now only contains data access methods.
