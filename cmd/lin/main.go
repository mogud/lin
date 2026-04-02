package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: lin <file.lin>")
	fmt.Fprintln(w, "       lin -h")
}

func run(stdout, stderr io.Writer, args []string) int {
	fs := flag.NewFlagSet("lin", flag.ContinueOnError)
	fs.SetOutput(stderr)

	showHelp := fs.Bool("h", false, "show help")
	fs.BoolVar(showHelp, "help", false, "show help")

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

	_ = fs.Arg(0)
	_, _ = fmt.Fprintln(stderr, errors.New("compiler not implemented").Error())
	return 1
}

func main() {
	os.Exit(run(os.Stdout, os.Stderr, os.Args[1:]))
}

