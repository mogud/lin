package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"

	"lin/internal/ast"
	"lin/internal/cgen"
	linfmt "lin/internal/fmt"
	"lin/internal/gen"
	"lin/internal/ir"
	"lin/internal/parser"
	"lin/internal/pkgload"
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
	case "fmt":
		return cmdFmt(args[1:], stdout, stderr)
	case "test":
		return cmdTest(args[1:], stdout, stderr)
	case "gen":
		return cmdGen(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "lin: 未知子命令 %q\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func compileFront(path string, stderr io.Writer) (*sem.Program, *ir.Program, bool) {
	return compileFrontWithTests(path, false, stderr)
}

func compileFrontWithTests(path string, includeTests bool, stderr io.Writer) (*sem.Program, *ir.Program, bool) {
	loaded, ldiags, err := pkgload.LoadEntryWithTests(path, includeTests)
	if err != nil {
		fmt.Fprintf(stderr, "lin: 无法加载 %s: %v\n", path, err)
		return nil, nil, false
	}
	if ldiags.HasErrors() {
		fmt.Fprintln(stderr, ldiags.Error())
		return nil, nil, false
	}
	// Run Source Generators against read-only declaration model and merge generated .lin files.
	model := sem.ExportDeclModel(loaded)
	genFiles, err := gen.Run(model, gen.DefaultGenerators())
	if err != nil {
		fmt.Fprintf(stderr, "lin gen: %v\n", err)
		return nil, nil, false
	}
	for _, gf := range genFiles {
		parsed, pdiags := parser.ParseFile(source.NewFile(gf.Name, gf.Source))
		if pdiags.HasErrors() {
			fmt.Fprintf(stderr, "lin gen (%s): %s\n", gf.Name, pdiags.Error())
			return nil, nil, false
		}
		loaded.Files = append(loaded.Files, parsed)
	}
	checked, sdiags := sem.CheckPackage(loaded)
	if sdiags.HasErrors() {
		fmt.Fprintln(stderr, sdiags.Error())
		return nil, nil, false
	}
	lowered := ir.Lower(checked)
	if !includeTests {
		testMangled := map[string]bool{}
		for _, sig := range checked.FuncOrder {
			if hasAttr(sig.Decl.Attrs, "Test") {
				testMangled[ir.MangleFunc(sig)] = true
			}
		}
		if len(testMangled) > 0 {
			var prodFuncs []*ir.Func
			for _, fn := range lowered.Funcs {
				if !testMangled[fn.MangledName] {
					prodFuncs = append(prodFuncs, fn)
				}
			}
			lowered.Funcs = prodFuncs
		}
	}
	return checked, lowered, true
}

func cmdGen(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 {
		fmt.Fprintln(stderr, "用法: lin gen <file.lin | dir> [-o <outDir>] [--plugin <cmd>]")
		return 2
	}
	input := args[0]
	outDir := ""
	generators := gen.DefaultGenerators()
	for i := 1; i < len(args); i++ {
		if args[i] == "-o" && i+1 < len(args) {
			outDir = args[i+1]
			i++
		} else if args[i] == "--plugin" && i+1 < len(args) {
			generators = append(generators, gen.ExecGenerator{Command: args[i+1]})
			i++
		}
	}
	loaded, ldiags, err := pkgload.LoadEntry(input)
	if err != nil {
		fmt.Fprintf(stderr, "lin gen: 无法加载 %s: %v\n", input, err)
		return 1
	}
	if ldiags.HasErrors() {
		fmt.Fprintln(stderr, ldiags.Error())
		return 1
	}
	if outDir == "" {
		outDir = filepath.Join(loaded.Dir, ".lin", "gen")
	}
	model := sem.ExportDeclModel(loaded)
	files, err := gen.Run(model, generators)
	if err != nil {
		fmt.Fprintf(stderr, "lin gen: %v\n", err)
		return 1
	}
	if len(files) == 0 {
		fmt.Fprintln(stdout, "no files generated")
		return 0
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintf(stderr, "lin gen: 无法创建输出目录 %s: %v\n", outDir, err)
		return 1
	}
	for _, gf := range files {
		dst := filepath.Join(outDir, gf.Name)
		if err := os.WriteFile(dst, []byte(gf.Source), 0o644); err != nil {
			fmt.Fprintf(stderr, "lin gen: 无法写入 %s: %v\n", dst, err)
			return 1
		}
		fmt.Fprintf(stdout, "generated %s\n", dst)
	}
	return 0
}

func cmdCheck(args []string, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "用法: lin check <file.lin | dir>")
		return 2
	}
	if _, _, ok := compileFront(args[0], stderr); !ok {
		return 1
	}
	return 0
}

func cmdBuild(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 {
		fmt.Fprintln(stderr, "用法: lin build <file.lin | dir> [-o <output>]")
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
	_, prog, ok := compileFront(input, stderr)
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
		fmt.Fprintln(stderr, "用法: lin run <file.lin | dir>")
		return 2
	}
	_, prog, ok := compileFront(args[0], stderr)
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

func cmdFmt(args []string, stdout, stderr io.Writer) int {
	writeBack := false
	var target string
	for _, a := range args {
		if a == "-w" {
			writeBack = true
		} else {
			target = a
		}
	}
	if target == "" {
		fmt.Fprintln(stderr, "用法: lin fmt [-w] <file.lin>")
		return 2
	}
	file, err := source.ReadFile(target)
	if err != nil {
		fmt.Fprintf(stderr, "lin fmt: 无法读取 %s: %v\n", target, err)
		return 1
	}
	formatted, diags := linfmt.Format(file)
	if diags.HasErrors() {
		fmt.Fprintln(stderr, diags.Error())
		return 1
	}
	if writeBack {
		if err := os.WriteFile(target, []byte(formatted), 0o644); err != nil {
			fmt.Fprintf(stderr, "lin fmt: 无法写入 %s: %v\n", target, err)
			return 1
		}
		return 0
	}
	fmt.Fprint(stdout, formatted)
	return 0
}

func cmdTest(args []string, stdout, stderr io.Writer) int {
	if len(args) < 1 {
		fmt.Fprintln(stderr, "用法: lin test <file.lin | dir> [-f <filter> | --filter <filter>]")
		return 2
	}
	var target string
	var filter string
	for i := 0; i < len(args); i++ {
		if (args[i] == "-f" || args[i] == "--filter") && i+1 < len(args) {
			filter = args[i+1]
			i++
		} else if strings.HasPrefix(args[i], "--filter=") {
			filter = strings.TrimPrefix(args[i], "--filter=")
		} else if target == "" {
			target = args[i]
		} else {
			fmt.Fprintln(stderr, "用法: lin test <file.lin | dir> [-f <filter> | --filter <filter>]")
			return 2
		}
	}
	if target == "" {
		fmt.Fprintln(stderr, "用法: lin test <file.lin | dir> [-f <filter> | --filter <filter>]")
		return 2
	}

	checked, lowered, ok := compileFrontWithTests(target, true, stderr)
	if !ok {
		return 1
	}

	var testFuncs []*sem.FuncSig
	for _, sig := range checked.FuncOrder {
		if !hasAttr(sig.Decl.Attrs, "Test") {
			continue
		}
		if sig.Receiver != nil || len(sig.Params) != 0 {
			fmt.Fprintf(stderr, "lin test: @Test 函数 %s 不能有接收者或参数\n", sig.Name)
			return 1
		}
		if filter != "" && !strings.Contains(sig.Name, filter) {
			continue
		}
		testFuncs = append(testFuncs, sig)
	}
	if len(testFuncs) == 0 {
		fmt.Fprintln(stdout, "0 tests found")
		return 0
	}

	// Replace/append synthetic Main() that runs every @Test function via lin_test_run.
	var filtered []*ir.Func
	for _, fn := range lowered.Funcs {
		if fn.Name != "Main" && fn.Name != "main" {
			filtered = append(filtered, fn)
		}
	}
	var body []ir.Stmt
	for _, tf := range testFuncs {
		body = append(body, &ir.ExprStmt{
			Expr: &ir.BuiltinCall{
				Name: "TestRun",
				Arg:  &ir.StringLit{Value: tf.Name},
				Arg2: &ir.StringLit{Value: ir.MangleFunc(tf)},
			},
		})
	}
	body = append(body, &ir.ExprStmt{
		Expr: &ir.BuiltinCall{Name: "TestSummary"},
	})
	lowered.Funcs = append(filtered, &ir.Func{
		Name:        "Main",
		MangledName: "lin_fn_Main",
		Return:      sem.TypUnit,
		Body:        body,
	})

	out, code, err := cgen.Run(lowered)
	if err != nil {
		fmt.Fprintf(stderr, "lin test: %v\n", err)
		return 1
	}
	fmt.Fprint(stdout, out)
	return code
}

func hasAttr(attrs []*ast.Attribute, name string) bool {
	for _, a := range attrs {
		if a.Name == name {
			return true
		}
	}
	return false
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
