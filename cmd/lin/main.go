package main

import (
	"fmt"
	"io"
	"os"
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
	case "check", "build", "run", "test", "fmt", "gen":
		fmt.Fprintf(stderr, "lin %s: 尚未实现（见 docs/roadmap.md）\n", args[0])
		return 1
	default:
		fmt.Fprintf(stderr, "lin: 未知子命令 %q\n", args[0])
		printUsage(stderr)
		return 2
	}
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
