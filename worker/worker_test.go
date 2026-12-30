package worker

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func src(name, text string) Source { return Source{Name: name, Text: text} }

// serve sends requests through Serve and returns the answers after the
// first line.
func serve(t *testing.T, lines ...string) []Answer {
	t.Helper()
	var out bytes.Buffer
	if err := Serve(strings.NewReader(strings.Join(lines, "\n")+"\n"), &out, Limits{}); err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 1<<20)
	if !sc.Scan() {
		t.Fatal("no first line")
	}
	var h Hello
	if err := json.Unmarshal(sc.Bytes(), &h); err != nil || h.Crucible != Version {
		t.Fatalf("the first line is %s", sc.Text())
	}
	var as []Answer
	for sc.Scan() {
		var a Answer
		if err := json.Unmarshal(sc.Bytes(), &a); err != nil {
			t.Fatalf("%s: %v", sc.Text(), err)
		}
		as = append(as, a)
	}
	return as
}

func line(t *testing.T, r Request) string {
	t.Helper()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRunAcrossModules(t *testing.T) {
	a := Do(Request{ID: "r", Op: "run", Trace: 4000, Call: "(twice 4)", Sources: []Source{
		src("b.cru", "(module b) (def twice:function (fn int64 [x:int64] (mul 2 (one x))))"),
		src("a.cru", "(module a) (def one:function (fn int64 [x:int64] (add x 1)))"),
	}}, 0)
	if !a.Ran || a.Value != "10" || a.Error != nil || a.ID != "r" {
		t.Fatalf("%+v", a)
	}
	if a.Steps != 4 || !strings.Contains(a.Trace, "(one 4) => 5") || a.Truncated {
		t.Fatalf("steps %d, trace %q", a.Steps, a.Trace)
	}
	if len(a.Definitions) != 2 || a.Definitions[0].Name != "twice" || a.Definitions[1].File != "a.cru" || a.Definitions[0].Type != "function" {
		t.Fatalf("%+v", a.Definitions)
	}
}

func TestRunGivesLastRunWithoutCall(t *testing.T) {
	a := Do(Request{Op: "run", Sources: []Source{src("m.cru", "(module m) (run 1) (run (add 1 2))")}}, 0)
	if a.Value != "3" || a.Trace != "" {
		t.Fatalf("%+v", a)
	}
}

func TestProblemsKeepARunFromStarting(t *testing.T) {
	a := Do(Request{Op: "run", Sources: []Source{
		src("a.cru", "(module a) (def one:int64 1)"),
		src("b.cru", "(module b)\n(def one:int64 2)\n(run (nope 1))"),
	}}, 0)
	if a.Ran || len(a.Problems) != 2 {
		t.Fatalf("%+v", a)
	}
	if p := a.Problems[0]; p.File != "b.cru" || p.Line != 2 || !strings.Contains(p.Message, "already defined in a.cru, line 1") {
		t.Fatalf("%+v", p)
	}
	if p := a.Problems[1]; p.Line != 3 || p.Message != "nope is not defined" {
		t.Fatalf("%+v", p)
	}
}

func TestCheckNeverRuns(t *testing.T) {
	a := Do(Request{Op: "check", Sources: []Source{src("m.cru", "(module m) (def f:function (fn int64 [x:int64] (f x))) (run (f 1))")}}, 0)
	if a.Ran || len(a.Problems) != 0 || len(a.Definitions) != 1 {
		t.Fatalf("%+v", a)
	}
	a = Do(Request{Op: "check", Sources: []Source{src("m.cru", "(module m) (def s:string \"open")}}, 0)
	if len(a.Problems) != 1 || a.Problems[0].Line != 1 {
		t.Fatalf("%+v", a)
	}
}

func TestBudgetHalts(t *testing.T) {
	loop := src("l.cru", "(module l) (def loop:function (fn int64 [x:int64] (loop (add x 1)))) (run (trace-run (loop 0)))")
	a := Do(Request{Op: "run", Steps: 500, Sources: []Source{loop}}, 0)
	if !a.Ran || !a.Halted || a.Error == nil || !strings.Contains(a.Error.Message, "limit of 500 steps") || a.Error.File != "l.cru" {
		t.Fatalf("%+v", a)
	}
	a = Do(Request{Op: "run", Cells: 50, Sources: []Source{src("c.cru", "(module c) (run (map (fn list[int64] [x:int64] [x x x]) (range 0 100)))")}}, 0)
	if !a.Halted || !strings.Contains(a.Error.Message, "cells of memory") {
		t.Fatalf("%+v", a)
	}
}

func TestTimeoutHalts(t *testing.T) {
	slow := src("s.cru", "(module s) (def spin:function (fn int64 [x:int64] (if (lt x 0) x (spin (sub x 1)))))\n(def go:function (fn int64 [n:int64] (reduce (fn int64 [a:int64 i:int64] (add a (spin 2000))) 0 (range 0 n))))\n(run (go 1000000))")
	start := time.Now()
	a := Do(Request{Op: "run", Sources: []Source{slow}}, 100*time.Millisecond)
	if !a.Halted || a.Error == nil || time.Since(start) > 5*time.Second {
		t.Fatalf("%+v after %s", a, time.Since(start))
	}
}

func TestAMistakeOfTheProgramIsNotAHalt(t *testing.T) {
	a := Do(Request{Op: "run", Sources: []Source{src("m.cru", "(module m)\n(run (div 1 0))")}}, 0)
	if !a.Ran || a.Halted || a.Error == nil || a.Error.Line != 2 {
		t.Fatalf("%+v", a)
	}
}

func TestCallMustBeOneExpression(t *testing.T) {
	m := src("m.cru", "(module m) (def f:function (fn int64 [x:int64] x))")
	for _, call := range []string{"(f 1) (f 2)", "(f 1", ") (run (f 2)"} {
		a := Do(Request{Op: "run", Call: call, Sources: []Source{m}}, 0)
		if a.Error == nil || a.Value != "" {
			t.Errorf("%q: %+v", call, a)
		}
	}
}

func TestTraceIsCut(t *testing.T) {
	a := Do(Request{Op: "run", Trace: 40, Sources: []Source{src("m.cru", "(module m) (run (map (fn int64 [x:int64] (add x 1)) (range 0 50)))")}}, 0)
	if !a.Truncated || len(a.Trace) != 40 {
		t.Fatalf("%d bytes, truncated %v", len(a.Trace), a.Truncated)
	}
}

func TestFormat(t *testing.T) {
	a := Do(Request{Op: "format", Sources: []Source{src("m.cru", "(module   m) ; a note\n(def   x:int64   1)"), src("bad.cru", "(module m")}}, 0)
	if len(a.Formatted) != 2 || a.Formatted[0].Text != "(module m)  ; a note\n(def x:int64 1)\n" {
		t.Fatalf("%+v", a)
	}
	if a.Formatted[1].Text != "(module m" || len(a.Problems) != 1 || a.Problems[0].File != "bad.cru" {
		t.Fatalf("a text that cannot be read: %+v", a)
	}
}

func TestBuiltins(t *testing.T) {
	a := Do(Request{Op: "builtins"}, 0)
	var nth *Builtin
	for i := range a.Builtins {
		if a.Builtins[i].Name == "nth" {
			nth = &a.Builtins[i]
		}
	}
	if nth == nil || nth.Summary == "" || len(nth.Params) != 2 || !strings.HasPrefix(nth.Signature, "(nth ") {
		t.Fatalf("%+v", nth)
	}
}

func TestServeAnswersEveryLine(t *testing.T) {
	as := serve(t,
		line(t, Request{ID: "1", Op: "run", Sources: []Source{src("m.cru", "(module m) (def x:int64 5) (run x)")}}),
		"not json",
		line(t, Request{ID: "3", Op: "dance"}),
		// a new interpreter each time: x is not known here
		line(t, Request{ID: "4", Op: "run", Sources: []Source{src("n.cru", "(module n) (run x)")}}),
	)
	if len(as) != 4 {
		t.Fatalf("%d answers", len(as))
	}
	if as[0].Value != "5" || as[1].Refused == "" || as[2].Refused != "there is no op dance" || as[2].ID != "3" {
		t.Fatalf("%+v", as)
	}
	if as[3].Ran || len(as[3].Problems) != 1 {
		t.Fatalf("a request saw another's definitions: %+v", as[3])
	}
}

func TestServeRefusesALongLine(t *testing.T) {
	var out bytes.Buffer
	long := strings.Repeat("x", 300)
	ok := line(t, Request{ID: "2", Op: "builtins"})
	if err := Serve(strings.NewReader(long+"\n"+ok+"\n"), &out, Limits{MaxRequest: 200}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 || !strings.Contains(lines[1], "too long") || !strings.Contains(lines[2], `"id":"2"`) {
		t.Fatalf("%q", lines)
	}
}

// TestMain lets the test binary be the worker of TestProcessEndsAtItsMemory.
func TestMain(m *testing.M) {
	if os.Getenv("CRUCIBLE_TEST_WORKER") == "1" {
		_ = Serve(os.Stdin, os.Stdout, Limits{Memory: 48 << 20, Timeout: 20 * time.Second})
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestProcessEndsAtItsMemory(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	// No budget of cells: a string doubled until the heap is past its limit
	hog := src("h.cru", "(module h) (def grow:function (fn string [s:string n:int64] (if (eq n 0) s (grow (str s s) (sub n 1)))))\n(run (len (grow \"0123456789abcdef\" 26)))")
	cmd := exec.Command(exe)
	cmd.Env = []string{"CRUCIBLE_TEST_WORKER=1"}
	cmd.Stdin = strings.NewReader(line(t, Request{ID: "1", Op: "run", Sources: []Source{hog}}) + "\n")
	out, err := cmd.Output()
	ee, ok := err.(*exec.ExitError)
	if !ok || ee.ExitCode() != ExitLimit {
		t.Fatalf("the worker ended with %v, output %s", err, out)
	}
}
