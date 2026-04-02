// Feature matrix strict checker: validates refs for status=implemented features.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"gopkg.in/yaml.v3"
)

type matrixDoc struct {
	Version  int        `yaml:"version"`
	Features []feature  `yaml:"features"`
}

type feature struct {
	ID         string   `yaml:"id"`
	Status     string   `yaml:"status"`
	SpecRefs   []string `yaml:"spec_refs"`
	SyntaxRefs []string `yaml:"syntax_refs"`
	ImplRefs   []string `yaml:"impl_refs"`
	TestsRefs  []string `yaml:"tests_refs"`
}

func main() {
	matrixPath := flag.String("matrix", "docs/superpowers/feature-matrix.yaml", "path to feature-matrix.yaml")
	strict := flag.Bool("strict", false, "enable strict validation")
	flag.Parse()

	if !*strict {
		os.Exit(0)
	}

	data, err := os.ReadFile(*matrixPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[feature-sync] : cannot read matrix: %v\n", err)
		os.Exit(1)
	}

	var doc matrixDoc
	if err := yaml.Unmarshal(data, &doc); err != nil {
		fmt.Fprintf(os.Stderr, "[feature-sync] : invalid YAML: %v\n", err)
		os.Exit(1)
	}

	if err := validate(&doc, filepath.Dir(*matrixPath)); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func validate(doc *matrixDoc, matrixDir string) error {
	var errs []string

	// Global ref uniqueness (string equality)
	allRefs := map[string][]string{} // ref -> feature ids
	for _, f := range doc.Features {
		if f.Status != "implemented" {
			continue
	}
		for _, r := range collectRefs(f) {
			allRefs[r] = append(allRefs[r], f.ID)
		}
	}
	for ref, ids := range allRefs {
		if len(ids) > 1 {
			sort.Strings(ids)
			errs = append(errs, fmt.Sprintf("[feature-sync] %s: duplicate ref %q (also used by %s)", ids[0], ref, strings.Join(ids[1:], ", ")))
		}
	}

	for _, f := range doc.Features {
		if f.Status != "implemented" {
			continue
		}
		if err := validateImplemented(&f, matrixDir); err != nil {
			for _, line := range strings.Split(strings.TrimSpace(err.Error()), "\n") {
				if line != "" {
					errs = append(errs, line)
				}
			}
		}
	}

	if len(errs) > 0 {
		sort.Strings(errs)
		return fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	return nil
}

func collectRefs(f feature) []string {
	var out []string
	out = append(out, f.SpecRefs...)
	out = append(out, f.SyntaxRefs...)
	out = append(out, f.ImplRefs...)
	out = append(out, f.TestsRefs...)
	return out
}

func validateImplemented(f *feature, matrixDir string) error {
	id := f.ID
	var errs []string

	checkNonEmpty := func(name string, refs []string) {
		if len(refs) == 0 {
			errs = append(errs, fmt.Sprintf("[feature-sync] %s: %s must be non-empty for status=implemented", id, name))
		}
	}
	checkNonEmpty("spec_refs", f.SpecRefs)
	checkNonEmpty("syntax_refs", f.SyntaxRefs)
	checkNonEmpty("impl_refs", f.ImplRefs)
	checkNonEmpty("tests_refs", f.TestsRefs)
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "\n"))
	}

	for _, ref := range f.SpecRefs {
		if err := checkAnchorRef(id, ref, matrixDir); err != nil {
			errs = append(errs, err.Error())
		}
	}
	for _, ref := range f.SyntaxRefs {
		if err := checkAnchorRef(id, ref, matrixDir); err != nil {
			errs = append(errs, err.Error())
		}
	}
	for _, ref := range f.ImplRefs {
		if err := checkSymbolRef(id, ref, matrixDir, false); err != nil {
			errs = append(errs, err.Error())
		}
	}
	for _, ref := range f.TestsRefs {
		if err := checkSymbolRef(id, ref, matrixDir, true); err != nil {
			errs = append(errs, err.Error())
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	return nil
}

func resolvePath(matrixDir, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	root := findRepoRoot(matrixDir)
	return filepath.Clean(filepath.Join(root, p))
}

func findRepoRoot(dir string) string {
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return dir
		}
		dir = parent
	}
}

func checkAnchorRef(featureID, ref, matrixDir string) error {
	path, anchor, ok := splitAnchorRef(ref)
	if !ok {
		return fmt.Errorf("[feature-sync] %s: invalid anchor ref %q (expected path#anchor)", featureID, ref)
	}
	full := resolvePath(matrixDir, path)
	if st, err := os.Stat(full); err != nil || st.IsDir() {
		return fmt.Errorf("[feature-sync] %s: unresolved ref %q (missing or not a file: %s)", featureID, ref, full)
	}
	body, err := os.ReadFile(full)
	if err != nil {
		return fmt.Errorf("[feature-sync] %s: unresolved ref %q (cannot read %s: %v)", featureID, ref, full, err)
	}
	slugs := headingSlugCounts(body)
	n := slugs[anchor]
	if n == 0 {
		return fmt.Errorf("[feature-sync] %s: unresolved ref %q (anchor %q not found in %s)", featureID, ref, anchor, path)
	}
	if n > 1 {
		return fmt.Errorf("[feature-sync] %s: ambiguous anchor %q (%d headings map to this slug in %s)", featureID, anchor, n, path)
	}
	return nil
}

func checkSymbolRef(featureID, ref, matrixDir string, test bool) error {
	path, sym, ok := splitSymbolRef(ref)
	if !ok {
		return fmt.Errorf("[feature-sync] %s: invalid symbol ref %q (expected path::symbol)", featureID, ref)
	}
	full := resolvePath(matrixDir, path)
	if st, err := os.Stat(full); err != nil || st.IsDir() {
		return fmt.Errorf("[feature-sync] %s: unresolved ref %q (missing or not a file: %s)", featureID, ref, full)
	}
	body, err := os.ReadFile(full)
	if err != nil {
		return fmt.Errorf("[feature-sync] %s: unresolved ref %q (cannot read %s: %v)", featureID, ref, full, err)
	}
	n := countGoSymbolDefs(body, sym, test)
	if n == 0 {
		return fmt.Errorf("[feature-sync] %s: unresolved ref %q (symbol %q not found in %s)", featureID, ref, sym, path)
	}
	if n > 1 {
		return fmt.Errorf("[feature-sync] %s: ambiguous symbol ref %q (%d definitions of %q in %s)", featureID, ref, n, sym, path)
	}
	return nil
}

func splitAnchorRef(ref string) (path, anchor string, ok bool) {
	i := strings.Index(ref, "#")
	if i <= 0 || i == len(ref)-1 {
		return "", "", false
	}
	if strings.Contains(ref, "::") {
		return "", "", false
	}
	return ref[:i], ref[i+1:], true
}

func splitSymbolRef(ref string) (path, sym string, ok bool) {
	i := strings.Index(ref, "::")
	if i <= 0 || i == len(ref)-2 {
		return "", "", false
	}
	if strings.Contains(ref, "#") {
		return "", "", false
	}
	return ref[:i], ref[i+2:], true
}

// githubHeadingSlug approximates GitHub-flavored Markdown heading anchors for this repo.
func githubHeadingSlug(headingText string) string {
	s := strings.TrimSpace(headingText)
	s = strings.TrimLeft(s, "#")
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "`", "")
	var b strings.Builder
	needHyphen := false
	for _, r := range s {
		switch {
		case r == '（' || r == '）' || r == '(' || r == ')':
			continue
		case unicode.IsLetter(r) || unicode.IsDigit(r) || (r >= 0x4e00 && r <= 0x9fff):
			if needHyphen && b.Len() > 0 {
				b.WriteRune('-')
			}
			needHyphen = false
			if unicode.IsLetter(r) && r < 128 {
				b.WriteRune(unicode.ToLower(r))
			} else {
				b.WriteRune(r)
			}
		case unicode.IsSpace(r):
			needHyphen = true
		default:
			needHyphen = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func headingSlugCounts(content []byte) map[string]int {
	counts := map[string]int{}
	lines := strings.Split(string(content), "\n")
	heading := regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	for _, line := range lines {
		m := heading.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		slug := githubHeadingSlug(m[2])
		if slug == "" {
			continue
		}
		counts[slug]++
	}
	return counts
}

func countGoSymbolDefs(src []byte, name string, testFn bool) int {
	lines := strings.Split(string(src), "\n")
	var pat *regexp.Regexp
	if testFn {
		pat = regexp.MustCompile(`^func\s+` + regexp.QuoteMeta(name) + `\s*\(`)
	} else {
		pat = regexp.MustCompile(`^func\s+(?:\([^)]*\)\s+)?` + regexp.QuoteMeta(name) + `\s*\(`)
	}
	n := 0
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "//") {
			continue
		}
		if pat.MatchString(strings.TrimSpace(line)) {
			n++
		}
	}
	return n
}
