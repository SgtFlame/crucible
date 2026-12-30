// Command crucible runs, checks and formats Crucible source.
//
//	crucible program.cru                run it and print its result
//	crucible -trace program.cru         also print every call and its result
//	crucible -steps 100000 program.cru  stop it when it passes a limit
//	crucible -check program.cru         list every mistake, without running it
//	crucible -format program.cru        print it in the standard layout
//	crucible -builtins                  list the functions a program starts with
//	crucible -worker                    answer requests on standard input, for a host
//	echo '(module demo) (run (add 1 2))' | crucible -
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/SgtFlame/crucible"
	"github.com/SgtFlame/crucible/form"
	"github.com/SgtFlame/crucible/worker"
)

type options struct {
	trace    bool
	check    bool
	format   bool
	builtins bool
	budget   crucible.Budget
}

func main() {
	var o options
	flag.BoolVar(&o.trace, "trace", false, "print every call and its result to standard error")
	flag.BoolVar(&o.check, "check", false, "list every mistake in the program without running it")
	flag.BoolVar(&o.format, "format", false, "print the program in the standard layout without running it")
	flag.BoolVar(&o.builtins, "builtins", false, "list the functions every program starts with")
	flag.Int64Var(&o.budget.Steps, "steps", 0, "stop the run after this many calls (0: no limit)")
	flag.Int64Var(&o.budget.Cells, "cells", 0, "stop the run after it has made this many cells of memory (0: no limit)")
	serve := flag.Bool("worker", false, "answer requests, one JSON line each, on standard input until it ends")
	memory := flag.Int64("memory", 0, "with -worker: end the process when its heap passes this many bytes (0: no limit)")
	timeout := flag.Duration("timeout", 0, "with -worker: the longest one request may take, such as 10s (0: no limit)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: crucible [-trace] [-steps n] [-cells n] [-check | -format] <file | ->")
		fmt.Fprintln(os.Stderr, "       crucible -builtins")
		fmt.Fprintln(os.Stderr, "       crucible -worker [-memory bytes] [-timeout 10s]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *serve {
		if flag.NArg() != 0 {
			flag.Usage()
			os.Exit(2)
		}
		if err := worker.Serve(os.Stdin, os.Stdout, worker.Limits{Memory: *memory, Timeout: *timeout}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	path := ""
	switch {
	case o.builtins && flag.NArg() == 0:
	case !o.builtins && flag.NArg() == 1:
		path = flag.Arg(0)
	default:
		flag.Usage()
		os.Exit(2)
	}
	out, err := run(path, o, os.Stdin, os.Stderr)
	if out != "" {
		fmt.Println(out)
	}
	if err != nil {
		if !errors.Is(err, errProblems) {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
}

// errProblems says -check found mistakes; they have been printed.
var errProblems = errors.New("the program has mistakes")

func run(path string, o options, stdin io.Reader, stderr io.Writer) (string, error) {
	if o.builtins {
		var lines []string
		for _, d := range crucible.Builtins() {
			line := d.Signature()
			if len(d.Aliases) > 0 {
				line += "   also " + strings.Join(d.Aliases, ", ")
			}
			lines = append(lines, line, "    "+d.Summary)
		}
		return strings.Join(lines, "\n"), nil
	}
	var src []byte
	var err error
	name := path
	if path == "-" {
		name = "stdin"
		src, err = io.ReadAll(stdin)
	} else {
		src, err = os.ReadFile(path)
	}
	if err != nil {
		return "", err
	}
	switch {
	case o.check:
		problems := crucible.Check(name, string(src))
		for _, p := range problems {
			fmt.Fprintln(stderr, p)
		}
		if len(problems) > 0 {
			return "", errProblems
		}
		return "", nil
	case o.format:
		out, err := form.Format(name, string(src))
		return strings.TrimSuffix(out, "\n"), err
	}
	opts := []crucible.Option{crucible.WithBudget(o.budget)}
	if o.trace {
		opts = append(opts, crucible.WithTrace(stderr))
	}
	v, err := crucible.New(opts...).Run(context.Background(), name, string(src))
	if err != nil {
		return "", err
	}
	return v.String(), nil
}
