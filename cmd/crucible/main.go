// Command crucible runs a Crucible source file and prints its result.
//
//	crucible program.cru
//	crucible -trace program.cru
//	echo '(module demo) (run (add 1 2))' | crucible -
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/SgtFlame/crucible"
)

func main() {
	trace := flag.Bool("trace", false, "print every call and its result to standard error")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: crucible [-trace] <file | ->")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	out, err := run(flag.Arg(0), *trace, os.Stdin, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(out)
}

func run(path string, trace bool, stdin io.Reader, stderr io.Writer) (string, error) {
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
	var opts []crucible.Option
	if trace {
		opts = append(opts, crucible.WithTrace(stderr))
	}
	v, err := crucible.New(opts...).Run(context.Background(), name, string(src))
	if err != nil {
		return "", err
	}
	return v.String(), nil
}
