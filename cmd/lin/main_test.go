package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCheckAndExecuteLinFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hello.lin")
	src := "func Main() {\n\tPrintln(\"hello from lin\")\n}\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"check", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("check failed: code=%d stderr=%q", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"run", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("run failed: code=%d stderr=%q", code, stderr.String())
	}
	if stdout.String() != "hello from lin\n" {
		t.Fatalf("stdout = %q, want %q", stdout.String(), "hello from lin\n")
	}
}

func TestMultiFilePackageImportAndVisibility(t *testing.T) {
	dir := t.TempDir()
	mathPath := filepath.Join(dir, "math.lin")
	mathSrc := `pub const Scale: I64 = 10

pub func Double(x: I64) -> I64 {
	return x * 2
}

func secret() -> I64 {
	return 99
}
`
	mainPath := filepath.Join(dir, "main.lin")
	mainSrc := `import math as m

func Main() {
	Println(m.Double(m.Scale))
}
`
	if err := os.WriteFile(mathPath, []byte(mathSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mainPath, []byte(mainSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"run", mainPath}, &stdout, &stderr); code != 0 {
		t.Fatalf("multi-file run failed: code=%d stderr=%q", code, stderr.String())
	}
	if stdout.String() != "20\n" {
		t.Fatalf("stdout = %q, want %q", stdout.String(), "20\n")
	}

	// Non-pub access must fail with SEM031
	badPath := filepath.Join(dir, "bad.lin")
	badSrc := "import math\nfunc Main() { Println(math.secret()) }\n"
	if err := os.WriteFile(badPath, []byte(badSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"check", badPath}, &stdout, &stderr); code == 0 {
		t.Fatalf("expected visibility error, got exit 0")
	}
	if !strings.Contains(stderr.String(), "SEM031") {
		t.Fatalf("expected SEM031, got %q", stderr.String())
	}
}

func TestLinFmtAndLinTest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.lin")
	src := "@Test\nfunc TestMath() {\nAssert(2 + 2 == 4, \"math works\")\n}\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"fmt", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("fmt failed: code=%d stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "\tAssert(2 + 2 == 4, \"math works\")") {
		t.Fatalf("unexpected formatted output:\n%s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"test", path}, &stdout, &stderr); code != 0 {
		t.Fatalf("test failed: code=%d stderr=%q", code, stderr.String())
	}
	want := "PASS TestMath\n1 passed\n"
	if stdout.String() != want {
		t.Fatalf("test stdout = %q, want %q", stdout.String(), want)
	}
}

func TestSourceGeneratorSerializeE2E(t *testing.T) {
	dir := t.TempDir()
	appDir := filepath.Join(dir, "app")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(appDir, "main.lin")
	src := `@Serialize
struct Meta {
	ver: I64,
}

@Serialize
struct User {
	name: String,
	age: I64,
	active: Bool,
	meta: Meta,
}

func Main() {
	let u = User{ name: "lin", age: 3, active: true, meta: Meta{ ver: 2 } }
	Println(u.ToJson())
}
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. Test `lin gen -o <dir>` emits readable .gen.lin source on disk (module name derived from dir "app").
	genDir := filepath.Join(dir, "generated")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"gen", appDir, "-o", genDir}, &stdout, &stderr); code != 0 {
		t.Fatalf("gen failed: code=%d stderr=%q", code, stderr.String())
	}
	genFile := filepath.Join(genDir, "app_serialize.gen.lin")
	if _, err := os.Stat(genFile); err != nil {
		t.Fatalf("expected generated file %s: %v", genFile, err)
	}

	// 2. Test `lin run` automatically compiles with generated ToJson() and produces exact JSON.
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"run", appDir}, &stdout, &stderr); code != 0 {
		t.Fatalf("run failed: code=%d stderr=%q", code, stderr.String())
	}
	want := "{\"name\":\"lin\",\"age\":3,\"active\":true,\"meta\":{\"ver\":2}}\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestRunVersionAndHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("version exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.HasPrefix(stdout.String(), "lin ") {
		t.Fatalf("unexpected version output: %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("help exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "用法: lin") {
		t.Fatalf("unexpected help output: %q", stdout.String())
	}
}

func TestRunUnknownCommandReturnsError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"nope"}, &stdout, &stderr); code != 2 {
		t.Fatalf("unknown command exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "未知子命令") {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
}
