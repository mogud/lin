package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"lin/internal/backend/goemit"
	"lin/internal/ir/lir"
	"lin/internal/lexer"
	"lin/internal/parser"
	"lin/internal/sem"
)

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: lin [--out <path>] [--run] <file.lin>")
	fmt.Fprintln(w, "       lin -h")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "flags:")
	fmt.Fprintln(w, "  --out <path>   write generated Go to path (default: stdout, unless --run)")
	fmt.Fprintln(w, "  --run          compile to temp out.go and `go run` it (stdout/stderr passthrough)")
}

func findRepoRootFromCWD() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("repo root not found (missing go.mod)")
		}
		dir = parent
	}
}

func run(stdout, stderr io.Writer, args []string) int {
	fs := flag.NewFlagSet("lin", flag.ContinueOnError)
	fs.SetOutput(stderr)

	showHelp := fs.Bool("h", false, "show help")
	fs.BoolVar(showHelp, "help", false, "show help")
	outPath := fs.String("out", "", "write generated Go to <path>")
	doRun := fs.Bool("run", false, "compile and run generated Go (via `go run`)")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *showHelp {
		usage(stdout)
		return 0
	}

	if fs.NArg() != 1 {
		usage(stderr)
		return 2
	}

	srcPath := fs.Arg(0)

	srcBytes, err := os.ReadFile(srcPath)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err.Error())
		return 1
	}
	src := string(srcBytes)

	goSrc, err := compileToGo(srcPath, src)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err.Error())
		return 1
	}

	// Default output behavior:
	// - if --out is set: write there
	// - else if --run: write temp out.go
	// - else: stdout
	writeTo := *outPath
	var tempDir string
	if writeTo == "" && *doRun {
		td, err := os.MkdirTemp("", "lin-go-*")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, err.Error())
			return 1
		}
		tempDir = td
		writeTo = filepath.Join(tempDir, "out.go")
	}

	if writeTo != "" {
		if err := os.MkdirAll(filepath.Dir(writeTo), 0o755); err != nil {
			_, _ = fmt.Fprintln(stderr, err.Error())
			return 1
		}
		if err := os.WriteFile(writeTo, []byte(goSrc), 0o600); err != nil {
			_, _ = fmt.Fprintln(stderr, err.Error())
			return 1
		}
	} else {
		_, _ = io.WriteString(stdout, goSrc)
		if !strings.HasSuffix(goSrc, "\n") {
			_, _ = io.WriteString(stdout, "\n")
		}
	}

	if *doRun {
		if writeTo == "" {
			_, _ = fmt.Fprintln(stderr, errors.New("internal: missing output path for --run").Error())
			return 1
		}
		defer func() {
			if tempDir != "" {
				_ = os.RemoveAll(tempDir)
			}
		}()

		absOut, err := filepath.Abs(writeTo)
		if err != nil {
			_, _ = fmt.Fprintln(stderr, err.Error())
			return 1
		}

		// Safety: avoid hanging forever if user runs something blocking.
		// Use CommandContext so timeout cleanly cancels the process tree.
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "go", "run", absOut)
		repoRoot, err := findRepoRootFromCWD()
		if err != nil {
			_, _ = fmt.Fprintln(stderr, err.Error())
			return 1
		}
		cmd.Dir = repoRoot
		cmd.Stdout = stdout
		cmd.Stderr = stderr

		if err := cmd.Run(); err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				_, _ = fmt.Fprintln(stderr, "timed out")
			}
			_, _ = fmt.Fprintln(stderr, err.Error())
			return 1
		}
	}

	return 0
}

func compileToGo(filename, src string) (string, error) {
	toks, err := lexer.Lex(filename, src)
	if err != nil {
		return "", err
	}

	p := parser.NewParser(toks, parser.ParserOptions{})
	prog := p.ParseProgram()
	if ds := p.Diags(); len(ds) != 0 {
		return "", errors.New(ds.Error())
	}

	lm, ds := lir.LowerProgram(prog)
	if len(ds) != 0 {
		return "", errors.New(ds.Error())
	}

	tm, ds := sem.Analyze(lm, sem.Options{})
	if len(ds) != 0 {
		return "", errors.New(ds.Error())
	}

	return goemit.EmitModule(tm)
}

func main() {
	os.Exit(run(os.Stdout, os.Stderr, os.Args[1:]))
}

