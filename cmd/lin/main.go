package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"

	"lin/internal/cgen"
	"lin/internal/ir"
	"lin/internal/parser"
	"lin/internal/sem"
	"lin/internal/source"
)

const version = "0.1.0-dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}
	switch args[0] {
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "lin %s\n", version)
		return 0
	case "help", "--help", "-h":
		printUsage(stdout)
		return 0
	case "check":
		return cmdCheck(args[1:], stderr)
	case "build":
		return cmdBuild(args[1:], stdout, stderr)
	case "run":
		return cmdRun(args[1:], stdout, stderr)
	case "test", "fmt", "gen":
		fmt.Fprintf(stderr, "lin %s: 尚未实现（见 docs/roadmap.md）\n", args[0])
		return 1
	default:
		fmt.Fprintf(stderr, "lin: 未知子命令 %q\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func compileFront(path string, stderr io.Writer) (*ir.Program, bool) {
	file, err := source.ReadFile(path)
	if err != nil {
		fmt.Fprintf(stderr, "lin: 无法读取 %s: %v\n", path, err)
		return nil, false
	}
	parsed, pdiags := parser.ParseFile(file)
	if pdiags.HasErrors() {
		fmt.Fprintln(stderr, pdiags.Error())
		return nil, false
	}
	checked, sdiags := sem.Check(parsed)
	if sdiags.HasErrors() {
		fmt.Fprintln(stderr, sdiags.Error())
		return nil, false
	}
	return ir.Lower(checked), true
}

func cmdCheck(args []string, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "用法: lin check <file.lin>")
		return 2
	}
	if _, ok := compileFront(args[0], stderr); !ok {
		return 1
	}
	return 0
}

func cmdBuild(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 {
		fmt.Fprintln(stderr, "用法: lin build <file.lin> [-o <output>]")
		return 2
	}
	input := args[0]
	outPath := strings.TrimSuffix(input, filepath.Ext(input))
	if goruntime.GOOS == "windows" {
		outPath += ".exe"
	}
	for i := 1; i < len(args); i++ {
		if args[i] == "-o" && i+1 < len(args) {
			outPath = args[i+1]
			i++
		}
	}
	prog, ok := compileFront(input, stderr)
	if !ok {
		return 1
	}
	if err := cgen.Build(prog, outPath); err != nil {
		fmt.Fprintf(stderr, "lin build: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "built %s\n", outPath)
	return 0
}

func cmdRun(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "用法: lin run <file.lin>")
		return 2
	}
	prog, ok := compileFront(args[0], stderr)
	if !ok {
		return 1
	}
	out, code, err := cgen.Run(prog)
	if err != nil {
		fmt.Fprintf(stderr, "lin run: %v\n", err)
		return 1
	}
	fmt.Fprint(stdout, out)
	return code
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "用法: lin <command> [args]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "命令:")
	fmt.Fprintln(w, "  check    类型检查 Lin 源码")
	fmt.Fprintln(w, "  build    编译 Lin 程序")
	fmt.Fprintln(w, "  run      编译并运行 Lin 程序")
	fmt.Fprintln(w, "  test     运行 Lin 测试")
	fmt.Fprintln(w, "  fmt      格式化 Lin 源码")
	fmt.Fprintln(w, "  gen      运行 Source Generator 插件")
	fmt.Fprintln(w, "  version  显示版本信息")
}
