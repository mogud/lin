package diag

import (
	"fmt"
	"strings"
)

// Span records a half-open byte range and 1-based line/column coordinates.
type Span struct {
	File        string
	StartOffset int
	EndOffset   int
	StartLine   int
	StartCol    int
	EndLine     int
	EndCol      int
}

// Merge returns the smallest span covering both s and other.
func (s Span) Merge(other Span) Span {
	if s.File == "" && s.StartLine == 0 && s.EndOffset == 0 {
		return other
	}
	if other.File == "" && other.StartLine == 0 && other.EndOffset == 0 {
		return s
	}
	out := s
	if other.StartOffset < out.StartOffset {
		out.StartOffset = other.StartOffset
		out.StartLine = other.StartLine
		out.StartCol = other.StartCol
	}
	if other.EndOffset > out.EndOffset {
		out.EndOffset = other.EndOffset
		out.EndLine = other.EndLine
		out.EndCol = other.EndCol
	}
	return out
}

func (s Span) String() string {
	if s.File == "" && s.StartLine == 0 && s.StartCol == 0 {
		return "<unknown>"
	}
	if s.File == "" {
		return fmt.Sprintf("%d:%d", s.StartLine, s.StartCol)
	}
	return fmt.Sprintf("%s:%d:%d", s.File, s.StartLine, s.StartCol)
}

// Severity classifies a diagnostic message.
type Severity uint8

const (
	SeverityError Severity = iota
	SeverityWarning
)

func (s Severity) String() string {
	switch s {
	case SeverityWarning:
		return "warning"
	default:
		return "error"
	}
}

// Diagnostic represents one compiler error or warning.
type Diagnostic struct {
	Severity Severity
	Code     string
	Message  string
	Span     Span
}

func (d Diagnostic) String() string {
	if d.Code == "" {
		return fmt.Sprintf("%s: %s: %s", d.Span.String(), d.Severity.String(), d.Message)
	}
	return fmt.Sprintf("%s: %s[%s]: %s", d.Span.String(), d.Severity.String(), d.Code, d.Message)
}

// List collects diagnostics across compiler stages.
type List []Diagnostic

func (l *List) Errorf(span Span, code, format string, args ...any) {
	*l = append(*l, Diagnostic{
		Severity: SeverityError,
		Code:     code,
		Message:  fmt.Sprintf(format, args...),
		Span:     span,
	})
}

func (l *List) Warnf(span Span, code, format string, args ...any) {
	*l = append(*l, Diagnostic{
		Severity: SeverityWarning,
		Code:     code,
		Message:  fmt.Sprintf(format, args...),
		Span:     span,
	})
}

func (l List) HasErrors() bool {
	for _, d := range l {
		if d.Severity == SeverityError {
			return true
		}
	}
	return false
}

func (l List) Error() string {
	if len(l) == 0 {
		return "no diagnostics"
	}
	var b strings.Builder
	for i, d := range l {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(d.String())
	}
	return b.String()
}
