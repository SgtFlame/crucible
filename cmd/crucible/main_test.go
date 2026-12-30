package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SgtFlame/crucible"
)

func TestRunFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.cru")
	if err := os.WriteFile(path, []byte(`(module m) (run (mul 6 7))`), 0o644); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	out, err := run(path, options{}, strings.NewReader(""), &stderr)
	if err != nil || out != "42" || stderr.Len() != 0 {
		t.Errorf("got %q, %v, stderr %q", out, err, stderr.String())
	}
}

func TestRunStdinWithTrace(t *testing.T) {
	var stderr bytes.Buffer
	out, err := run("-", options{trace: true}, strings.NewReader(`(module m) (run (add 1 2))`), &stderr)
	if err != nil || out != "3" {
		t.Errorf("got %q, %v", out, err)
	}
	if stderr.String() != "(add 1 2) => 3\n" {
		t.Errorf("trace is %q", stderr.String())
	}
}

func TestRunReportsErrors(t *testing.T) {
	var stderr bytes.Buffer
	if _, err := run("-", options{}, strings.NewReader("(module m)\n(run (nope))"), &stderr); err == nil || err.Error() != "stdin:2:7: nope is not defined" {
		t.Errorf("got %v", err)
	}
	if _, err := run(filepath.Join(t.TempDir(), "missing.cru"), options{}, strings.NewReader(""), &stderr); err == nil {
		t.Error("a missing file gave no error")
	}
}

func TestCheckListsEveryMistake(t *testing.T) {
	var stderr bytes.Buffer
	out, err := run("-", options{check: true}, strings.NewReader("(module m)\n(run (nope))\n(run (other))"), &stderr)
	if err != errProblems || out != "" {
		t.Errorf("got %q, %v", out, err)
	}
	if stderr.String() != "stdin:2:7: nope is not defined\nstdin:3:7: other is not defined\n" {
		t.Errorf("listed %q", stderr.String())
	}
	stderr.Reset()
	if out, err := run("-", options{check: true}, strings.NewReader("(module m) (run (add 1 2))"), &stderr); err != nil || out != "" || stderr.Len() != 0 {
		t.Errorf("a sound program: %q, %v, %q", out, err, stderr.String())
	}
}

func TestFormat(t *testing.T) {
	var stderr bytes.Buffer
	out, err := run("-", options{format: true}, strings.NewReader("(module m)   ; m\n(run   (add 1,2))"), &stderr)
	if err != nil || out != "(module m)  ; m\n(run (add 1 2))" {
		t.Errorf("got %q, %v", out, err)
	}
	if _, err := run("-", options{format: true}, strings.NewReader("(module m"), &stderr); err == nil {
		t.Error("formatted text that cannot be read")
	}
}

func TestBudgetFlags(t *testing.T) {
	var stderr bytes.Buffer
	src := "(module m) (def inc:function (fn int64 [n:int64] (add n 1))) (run (len (map inc (range 0 100))))"
	if _, err := run("-", options{budget: crucible.Budget{Steps: 50}}, strings.NewReader(src), &stderr); err == nil || !strings.Contains(err.Error(), "limit of 50 steps") {
		t.Errorf("got %v", err)
	}
	if out, err := run("-", options{budget: crucible.Budget{Steps: 500, Cells: 500}}, strings.NewReader(src), &stderr); err != nil || out != "100" {
		t.Errorf("got %q, %v", out, err)
	}
}

func TestListBuiltins(t *testing.T) {
	out, err := run("", options{builtins: true}, strings.NewReader(""), &bytes.Buffer{})
	if err != nil || !strings.Contains(out, "(add a:number b:number) -> number   also +\n    Adds two numbers.") {
		t.Errorf("got %v\n%s", err, out)
	}
}
