package lexer_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// linPegPath resolves syntax/lin.peg.md from this test package directory.
func linPegPath(t *testing.T) string {
	t.Helper()
	p := filepath.Join("..", "..", "syntax", "lin.peg.md")
	abs, err := filepath.Abs(p)
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	return abs
}

// TestSyntaxLinPeg_AlignedWithLexer 校验 syntax/lin.peg.md 与 lexer 行为一致的可机读标记与关键段落。
// Task 5：先补充本测试再更新文档（先红后绿）。
func TestSyntaxLinPeg_AlignedWithLexer(t *testing.T) {
	b, err := os.ReadFile(linPegPath(t))
	if err != nil {
		t.Fatalf("read lin.peg.md: %v", err)
	}
	doc := string(b)

	// 关键字集合须与 internal/lexer/lexer.go isKeyword 一致（机读一行）。
	wantKW := "if,else,for,func,return,package,import,operator,public,private,internal"
	re := regexp.MustCompile(`<!--\s*lin-peg-sync:\s*keywords=([^\s]+)\s*-->`)
	m := re.FindStringSubmatch(doc)
	if m == nil {
		t.Fatalf("missing machine-readable keyword marker <!-- lin-peg-sync: keywords=... -->")
	}
	if m[1] != wantKW {
		t.Fatalf("keywords marker: got %q want %q", m[1], wantKW)
	}

	if !strings.Contains(doc, "### 续行规则 B") {
		t.Fatalf("missing heading ### 续行规则 B")
	}
	if !strings.Contains(doc, "Spec B") {
		t.Fatalf("doc should name newline continuation Spec B (see lexer keyword/operator/punct rules)")
	}

	if !strings.Contains(doc, "### if 表达式") {
		t.Fatalf("missing heading ### if 表达式")
	}
	if !strings.Contains(doc, "IfRequiresBraces") || !strings.Contains(doc, "ElseRequiresBraces") {
		t.Fatalf("if/else doc should name parser diagnostics IfRequiresBraces / ElseRequiresBraces")
	}
	if !strings.Contains(doc, "ElseIfNotSupported") {
		t.Fatalf("doc should state else-if restriction (ElseIfNotSupported)")
	}

	if !strings.Contains(doc, "布尔字面量") || !strings.Contains(doc, "Identifier") {
		t.Fatalf("doc should explain bool literals vs Identifier token")
	}
}
