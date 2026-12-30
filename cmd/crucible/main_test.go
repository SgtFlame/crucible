package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.cru")
	if err := os.WriteFile(path, []byte(`(module m) (run (mul 6 7))`), 0o644); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	out, err := run(path, false, strings.NewReader(""), &stderr)
	if err != nil || out != "42" || stderr.Len() != 0 {
		t.Errorf("got %q, %v, stderr %q", out, err, stderr.String())
	}
}

func TestRunStdinWithTrace(t *testing.T) {
	var stderr bytes.Buffer
	out, err := run("-", true, strings.NewReader(`(module m) (run (add 1 2))`), &stderr)
	if err != nil || out != "3" {
		t.Errorf("got %q, %v", out, err)
	}
	if stderr.String() != "(add 1 2) => 3\n" {
		t.Errorf("trace is %q", stderr.String())
	}
}

func TestRunReportsErrors(t *testing.T) {
	var stderr bytes.Buffer
	if _, err := run("-", false, strings.NewReader("(module m)\n(run (nope))"), &stderr); err == nil || err.Error() != "stdin:2:7: nope is not defined" {
		t.Errorf("got %v", err)
	}
	if _, err := run(filepath.Join(t.TempDir(), "missing.cru"), false, strings.NewReader(""), &stderr); err == nil {
		t.Error("a missing file gave no error")
	}
}
