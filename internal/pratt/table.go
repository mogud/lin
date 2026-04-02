package pratt

import (
	"fmt"

	"lin/internal/diag"
)

type Assoc uint8

const (
	AssocNone Assoc = iota
	AssocLeft
	AssocRight
)

type Fixity uint8

const (
	FixityInfix Fixity = iota
)

type OperatorSpec struct {
	Text   string
	Prec   int
	Assoc  Assoc
	Fixity Fixity
	Span   diag.Span
}

type Table map[string]OperatorSpec

func Builtins() Table {
	return Table{
		"*": {Text: "*", Prec: 70, Assoc: AssocLeft, Fixity: FixityInfix},
		"/": {Text: "/", Prec: 70, Assoc: AssocLeft, Fixity: FixityInfix},
		"+": {Text: "+", Prec: 60, Assoc: AssocLeft, Fixity: FixityInfix},
		"-": {Text: "-", Prec: 60, Assoc: AssocLeft, Fixity: FixityInfix},
	}
}

func MergeOperatorTables(builtins, importedPublic, localDecls Table) (Table, error) {
	var ds diag.Diags
	out := Table{}

	add := func(src string, t Table) {
		for k, v := range t {
			if k == "" {
				ds = append(ds, diag.Diag{
					Code:    "OperatorEmptyText",
					Message: fmt.Sprintf("%s: operator text must be non-empty", src),
				})
				continue
			}
			if _, ok := out[k]; ok {
				ds = append(ds, diag.Diag{
					Code:    "OperatorConflict",
					Message: fmt.Sprintf("operator %q defined multiple times (conflict from %s)", k, src),
					Span:    v.Span,
				})
				continue
			}
			out[k] = v
		}
	}

	add("builtins", builtins)
	add("importedPublic", importedPublic)
	add("localDecls", localDecls)

	if len(ds) > 0 {
		return nil, ds
	}
	return out, nil
}

func (t Table) Has(text string) bool {
	_, ok := t[text]
	return ok
}

func (t Table) Lookup(text string) (OperatorSpec, bool) {
	sp, ok := t[text]
	return sp, ok
}

