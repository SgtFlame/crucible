package crucible

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SgtFlame/crucible/form"
	"github.com/SgtFlame/crucible/value"
)

// Every file in examples/ starts with "; => " and the result it prints.
func TestExamples(t *testing.T) {
	files, err := filepath.Glob("examples/*.cru")
	if err != nil || len(files) == 0 {
		t.Fatalf("no examples found: %v", err)
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			first, _, _ := strings.Cut(string(src), "\n")
			want, ok := strings.CutPrefix(first, "; => ")
			if !ok {
				t.Fatalf("the first line must be \"; => \" and the expected result, found %q", first)
			}
			got, err := Run(context.Background(), file, string(src))
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("got  %s\nwant %s", got, want)
			}
		})
	}
}

// Every program in the language guide ends with "; => " and its result, or
// "; => error: " and part of the message it must be refused with.
func TestGuide(t *testing.T) {
	doc, err := os.ReadFile("docs/language-guide.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := strings.Split(string(doc), "```lisp\n")[1:]
	if len(blocks) < 10 {
		t.Fatalf("found only %d programs in the guide", len(blocks))
	}
	for i, b := range blocks {
		src, _, _ := strings.Cut(b, "```")
		idx := strings.LastIndex(src, "; => ")
		if idx < 0 {
			t.Errorf("program %d of the guide has no \"; => \" line:\n%s", i+1, src)
			continue
		}
		want := strings.TrimSpace(src[idx+len("; => "):])
		got, err := Run(context.Background(), "guide", src)
		if msg, isErr := strings.CutPrefix(want, "error: "); isErr {
			if err == nil || !strings.Contains(err.Error(), msg) {
				t.Errorf("program %d of the guide: got %q, %v; want an error saying %q\n%s", i+1, got, err, msg, src)
			}
		} else if err != nil || got != want {
			t.Errorf("program %d of the guide: got %q, %v; want %q\n%s", i+1, got, err, want, src)
		}
	}
}

func TestInterpreterKeepsDefinitions(t *testing.T) {
	in := New()
	ctx := context.Background()
	if _, err := in.Run(ctx, "a", `(module a) (def inc:function (fn any [n:int64] (add n 1)))`); err != nil {
		t.Fatal(err)
	}
	v, err := in.Run(ctx, "b", `(module b) (run (inc 41))`)
	if err != nil || v != value.Int(42) {
		t.Fatalf("got %v, %v", v, err)
	}
	// Run starts afresh each time.
	if _, err := Run(ctx, "c", `(module c) (run (inc 41))`); err == nil {
		t.Error("Run saw a definition from another interpreter")
	}
}

func TestErrorsNameTheFileAndPlace(t *testing.T) {
	_, err := Run(context.Background(), "ledger.cru", "(module m)\n\n(run (add 1 nope))")
	if err == nil || err.Error() != "ledger.cru:3:13: nope is not defined" {
		t.Errorf("got %v", err)
	}
	if _, ok := err.(*form.Error); !ok {
		t.Errorf("got a %T, want *form.Error", err)
	}
}

func TestWithTrace(t *testing.T) {
	var buf bytes.Buffer
	if _, err := New(WithTrace(&buf)).Run(context.Background(), "t", `(module m) (run (add 1 2))`); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "(add 1 2) => 3\n" {
		t.Errorf("trace is %q", buf.String())
	}
}

// FuzzRun checks the promise in Run's documentation: no program, however
// broken, makes the interpreter panic. Run recovers from a panic and
// reports it as an internal error, so that is what this looks for.
func FuzzRun(f *testing.F) {
	for _, c := range runs {
		f.Add(c.src)
	}
	for _, c := range fails {
		f.Add(c.src)
	}
	for _, c := range gaps {
		f.Add(c.src)
	}
	f.Fuzz(func(t *testing.T, src string) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_, err := Run(ctx, "fuzz", src)
		if err != nil && strings.Contains(err.Error(), "internal error in the interpreter") {
			t.Fatalf("%v\n%s", err, src)
		}
	})
}
