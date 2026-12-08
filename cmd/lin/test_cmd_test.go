package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinTestCommandAssertionsAndIsolation(t *testing.T) {
	dir := t.TempDir()
	src := `@Test
func TestPassOne() {
	Assert(true)
	Assert(2 + 2 == 4, "math works")
	AssertEq(10, 10)
	AssertEq("lin", "lin")
	AssertEq(true, true)
	AssertNe(1, 2)
	AssertNe("a", "b")
}

@Test
func TestFailIsolated() {
	AssertEq(3, 4)
}

@Test
func TestPassAfterFail() {
	AssertEq("ok", "ok")
}
`
	file := filepath.Join(dir, "sample_test.lin")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"test", file}, &stdout, &stderr)
	out := stdout.String()
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d\nstdout:\n%s\nstderr:\n%s", code, out, stderr.String())
	}
	for _, want := range []string{
		"PASS TestPassOne",
		"FAIL TestFailIsolated: AssertEq failed: actual=3, expected=4",
		"PASS TestPassAfterFail",
		"2 passed, 1 failed",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected output to contain %q, got:\n%s", want, out)
		}
	}
}

func TestLinTestFilterAndTestFileIsolation(t *testing.T) {
	dir := t.TempDir()
	mainSrc := `func Double(x: I64) -> I64 { x * 2 }

@Test
func TestInlineInMain() {
	AssertEq(Double(10), 20)
}

pub func Main() -> I64 {
	Println(Double(21))
	0
}
`
	testSrc := `@Test
func TestDoublePositive() {
	AssertEq(Double(21), 42)
}

@Test
func TestDoubleZero() {
	AssertEq(Double(0), 0)
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.lin"), []byte(mainSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "math_test.lin"), []byte(testSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	// Normal `lin run dir` must exclude *_test.lin and run Main().
	var runOut, runErr bytes.Buffer
	if code := run([]string{"run", dir}, &runOut, &runErr); code != 0 {
		t.Fatalf("lin run failed (code %d): %s", code, runErr.String())
	}
	if strings.TrimSpace(runOut.String()) != "42" {
		t.Fatalf("expected lin run output 42, got %q", runOut.String())
	}

	// `lin test dir --filter Zero` must include *_test.lin and run only TestDoubleZero.
	var testOut, testErr bytes.Buffer
	if code := run([]string{"test", dir, "--filter", "Zero"}, &testOut, &testErr); code != 0 {
		t.Fatalf("lin test failed (code %d): %s\n%s", code, testOut.String(), testErr.String())
	}
	out := testOut.String()
	if !strings.Contains(out, "PASS TestDoubleZero") || strings.Contains(out, "TestDoublePositive") || !strings.Contains(out, "1 passed") {
		t.Fatalf("unexpected filtered test output:\n%s", out)
	}
}

func TestLinTestRejectsInvalidSignature(t *testing.T) {
	dir := t.TempDir()
	src := `@Test
func BadTest(x: I64) {
	AssertEq(x, 1)
}
`
	file := filepath.Join(dir, "bad_test.lin")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"test", file}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1 for invalid @Test signature, got %d", code)
	}
	if !strings.Contains(stderr.String(), "不能有接收者或参数") {
		t.Fatalf("expected signature error in stderr, got: %s", stderr.String())
	}
}
