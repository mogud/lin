package diag

import (
	"fmt"
	"strings"
)

type Diag struct {
	Code    string
	Message string
	Span    Span
}

func (d Diag) String() string {
	loc := d.Span.String()
	if d.Code == "" {
		return fmt.Sprintf("%s: %s", loc, d.Message)
	}
	return fmt.Sprintf("%s: %s: %s", loc, d.Code, d.Message)
}

type Diags []Diag

func (ds Diags) Error() string {
	if len(ds) == 0 {
		return "no diagnostics"
	}
	var b strings.Builder
	for i, d := range ds {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(d.String())
	}
	return b.String()
}

