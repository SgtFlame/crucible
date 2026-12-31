package crucible_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SgtFlame/crucible"
)

// runaway programs: each would run for ever, or until memory ran out.
var runaways = []struct{ name, src, limit string }{
	{"work inside work: a million calls, never deep", `(module m)
(def inc:function (fn int64 [n:int64] (add n 1)))
(def row:function (fn int64 [n:int64] (len (map inc (range 0 1000)))))
(run (len (map row (range 0 1000))))`, "steps"},
	{"a list of a million", `(module m)
(def inc:function (fn int64 [n:int64] (add n 1)))
(run (len (map inc (range 0 1000000))))`, "cells of memory"},
	{"a string that doubles", `(module m)
(def grow:function (fn string [s:string n:int64] (concat s s)))
(run (len (reduce grow "abcdefgh" (range 0 60))))`, "cells of memory"},
	{"a list that doubles", `(module m)
(def grow:function (fn list [l:list n:int64] (concat l l)))
(run (len (reduce grow [1 2 3 4] (range 0 60))))`, "cells of memory"},
}

func TestBudgetStopsRunaways(t *testing.T) {
	for _, c := range runaways {
		for _, wrap := range []string{"%s", "trace-run", "check"} {
			src := c.src
			switch wrap {
			case "trace-run":
				// The program wraps its own last line; the budget must still stop it.
				i := strings.LastIndex(src, "(run ")
				src = src[:i] + "(run (get (trace-run " + src[i+5:len(src)-1] + ") :ok))"
			case "check":
				i := strings.LastIndex(src, "(run ")
				src = src[:i] + `(def c:contract (contract { :inputs [n:int64] :output r:any :examples [{ :n 1 :r 1 }] }))
(def cand:function (fn any [n:int64] ` + src[i+5:len(src)-1] + `))
(run (get (check c cand) :ok))`
			}
			in := crucible.New(crucible.WithBudget(crucible.Budget{Steps: 20000, Cells: 200000}))
			start := time.Now()
			_, err := in.Run(context.Background(), "m", src)
			if err == nil || !strings.Contains(err.Error(), "the run passed its limit of") || !strings.Contains(err.Error(), c.limit) {
				t.Errorf("%s (%s): got %v, want it stopped on %s", c.name, wrap, err, c.limit)
				continue
			}
			if !strings.HasPrefix(err.Error(), "m:") {
				t.Errorf("%s: the error does not say where: %v", c.name, err)
			}
			if d := time.Since(start); d > time.Second {
				t.Errorf("%s (%s): took %v to stop", c.name, wrap, d)
			}
		}
	}
}

func TestBudgetIsTheSameEveryRun(t *testing.T) {
	src := `(module m)
(def sq:function (fn int64 [n:int64] (mul n n)))
(run (reduce add 0 (map sq (range 0 50))))`
	var first crucible.Usage
	for i := 0; i < 3; i++ {
		in := crucible.New(crucible.WithBudget(crucible.Budget{Steps: 1000, Cells: 1000}))
		if _, err := in.Run(context.Background(), "m", src); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = in.Used()
			// range, 50 of sq with a mul each, map, 50 of add, reduce.
			if first.Steps != 153 || first.Cells != 100 {
				t.Errorf("used %+v", first)
			}
		} else if in.Used() != first {
			t.Errorf("run %d used %+v, the first %+v", i, in.Used(), first)
		}
	}
	// No budget is no limit, and the use is still counted.
	in := crucible.New()
	if _, err := in.Run(context.Background(), "m", src); err != nil || in.Used() != first {
		t.Errorf("without a budget: %+v, %v", in.Used(), err)
	}
	// One step short stops it.
	in = crucible.New(crucible.WithBudget(crucible.Budget{Steps: first.Steps - 1}))
	if _, err := in.Run(context.Background(), "m", src); err == nil {
		t.Error("a budget one step short let the run finish")
	}
	in = crucible.New(crucible.WithBudget(crucible.Budget{Steps: first.Steps, Cells: first.Cells}))
	if _, err := in.Run(context.Background(), "m", src); err != nil {
		t.Errorf("a budget of exactly what is needed: %v", err)
	}
}

func TestACancelledRunCannotBeCaught(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := crucible.New().Run(ctx, "m", `(module m) (run (get (trace-run (add 1 2)) :ok))`)
	if err == nil || !strings.Contains(err.Error(), "stopped") {
		t.Errorf("got %v", err)
	}
}

func TestCheckFindsEveryProblem(t *testing.T) {
	src := `(module m)
(def a 1)
(def b:int64 (add missing 1))
(def c:strng "x")
(run (let [x:int64 1] (nope x other)))
(def d:int64 2)
(def d:int64 3)
(frobnicate)
(run (add b d))`
	got := crucible.Check("m", src)
	want := []string{
		"m:2:6: a needs a type, such as a:int64",
		"m:3:19: missing is not defined",
		"m:4:1: strng is not a type",
		"m:5:24: nope is not defined",
		"m:5:31: other is not defined",
		"m:7:1: d is already defined",
		"m:8:1: ",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d problems, want %d:\n%v", len(got), len(want), got)
	}
	for i, p := range got {
		if !strings.HasPrefix(p.String(), want[i]) {
			t.Errorf("problem %d: got %s, want %s", i+1, p, want[i])
		}
	}
	// Run still stops at the first.
	if _, err := crucible.Run(context.Background(), "m", src); err == nil || !strings.HasPrefix(err.Error(), want[0]) {
		t.Errorf("Run: %v", err)
	}
}

func TestCheckOfTextThatCannotBeRead(t *testing.T) {
	for _, src := range []string{`(module m) (run "abc)`, `(module m) (run (add 1 2)`, ``, `(run 1)`} {
		if got := crucible.Check("m", src); len(got) != 1 || got[0].Line < 1 {
			t.Errorf("%q: %v", src, got)
		}
	}
}

func TestCheckPassesEveryExample(t *testing.T) {
	files, _ := filepath.Glob("examples/*.cru")
	if len(files) == 0 {
		t.Fatal("no examples")
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if got := crucible.Check(f, string(src)); len(got) != 0 {
			t.Errorf("%s: %v", f, got)
		}
	}
}

// An interpreter's Check sees what its earlier modules defined, and
// defines nothing itself.
func TestInterpreterCheck(t *testing.T) {
	in := crucible.New()
	if _, err := in.Run(context.Background(), "a", `(module a) (def base:int64 2)`); err != nil {
		t.Fatal(err)
	}
	second := `(module b) (def twice:int64 (mul base 2)) (run twice)`
	if got := in.Check("b", second); len(got) != 0 {
		t.Errorf("%v", got)
	}
	if got := crucible.Check("b", second); len(got) != 1 {
		t.Errorf("a fresh check should miss base: %v", got)
	}
	if v, err := in.Run(context.Background(), "b", second); err != nil || v.String() != "4" {
		t.Errorf("after a check the module still runs: %v, %v", v, err)
	}
}

func TestBuiltinsAreListedAndDescribed(t *testing.T) {
	docs := crucible.Builtins()
	if len(docs) < 55 {
		t.Fatalf("only %d functions described", len(docs))
	}
	for i, d := range docs {
		if d.Summary == "" || !strings.HasSuffix(d.Summary, ".") || d.Result == "" {
			t.Errorf("%s is not fully described: %+v", d.Name, d)
		}
		if i > 0 && docs[i-1].Name >= d.Name {
			t.Errorf("%s comes after %s", d.Name, docs[i-1].Name)
		}
		// The language gives the same description.
		got, err := crucible.Run(context.Background(), "m", `(module m) (run (get (describe "`+d.Name+`") :signature))`)
		if err != nil || got != d.Signature() {
			t.Errorf("(describe %q): %s, %v; want %s", d.Name, got, err, d.Signature())
		}
	}
}

func TestDescribe(t *testing.T) {
	cases := []struct{ src, want string }{
		{`(run (get (describe add) :summary))`, "Adds two numbers."},
		{`(run (get (describe +) :aliases))`, `["+"]`},
		{`(def area:function (fn int64 [w:int64 h:int64] (mul w h))) (run (get (describe area) :signature))`, "(area w:int64 h:int64) -> int64"},
		{`(def area:function (fn int64 [w:int64 h:int64] (mul w h))) (run (get (describe "area") :params))`,
			`[{ :name "w" :type "int64" :optional false } { :name "h" :type "int64" :optional false }]`},
		{`(def sq:flow (flow { :inputs [n:int64] :graph (mul n n) :outputs [:result:int64 (:graph)] })) (run (get (describe sq) :summary))`,
			"A flow of the program. It is called with one map of its inputs and gives a map of its outputs: :result:int64."},
		{`(def Point:type (type [x:int32 y:int32])) (run (get (describe Point) :signature))`, "(Point x:int32 y:int32) -> Point"},
		{`(def c:contract (contract { :inputs [l:list[int64]] :output r:int64 })) (run (get (describe c) :signature))`, "(c l:list[int64]) -> int64"},
		{`(run (get (describe (fn bool [s:string] true)) :signature))`, "(fn s:string) -> bool"},
	}
	for _, c := range cases {
		got, err := crucible.Run(context.Background(), "m", "(module m) "+c.src)
		if err != nil || got != c.want {
			t.Errorf("%s\n got  %s, %v\n want %s", c.src, got, err, c.want)
		}
	}
	for src, say := range map[string]string{
		`(run (describe 5))`:      "describe takes something that can be called",
		`(run (describe "nope"))`: "nope is not defined",
		`(run (describe))`:        "describe takes 1 argument",
	} {
		if _, err := crucible.Run(context.Background(), "m", "(module m) "+src); err == nil || !strings.Contains(err.Error(), say) {
			t.Errorf("%s: %v", src, err)
		}
	}
}

func TestProgramOfSeveralModules(t *testing.T) {
	in := crucible.New(crucible.WithBudget(crucible.Budget{Steps: 1000}))
	p := in.Read([]crucible.Source{
		{Name: "shapes.cru", Text: "(module shapes)\n(def area:function (fn int64 [w:int64 h:int64] (mul w (same h))))"},
		{Name: "util.cru", Text: "(module util)\n(def same:function (fn int64 [x:int64] x))\n(run (area 2 3))"},
	})
	if len(p.Problems) != 0 {
		t.Fatalf("%v", p.Problems)
	}
	if len(p.Definitions) != 2 || p.Definitions[1].Name != "same" || p.Definitions[1].File != "util.cru" || p.Definitions[1].Line != 2 {
		t.Fatalf("%+v", p.Definitions)
	}
	v, err := in.RunProgram(context.Background(), p, "")
	if err != nil || v.String() != "6" {
		t.Fatalf("%v %v", v, err)
	}
	if in.Used().Steps != 3 || in.Halted() {
		t.Fatalf("used %+v", in.Used())
	}
	// then is evaluated last, on a new interpreter since a program runs once
	in = crucible.New()
	v, err = in.RunProgram(context.Background(), in.Read([]crucible.Source{{Name: "a.cru", Text: "(module a) (def inc:function (fn int64 [x:int64] (add x 1)))"}}), "(inc 41)")
	if err != nil || v.String() != "42" {
		t.Fatalf("%v %v", v, err)
	}
}

func TestProgramProblems(t *testing.T) {
	in := crucible.New()
	p := in.Read([]crucible.Source{
		{Name: "a.cru", Text: "(module a)\n(def one:int64 1)\n(run (missing))"},
		{Name: "b.cru", Text: "(module b)\n(def one:int64 2)"},
		{Name: "c.cru", Text: "(module c"},
	})
	var got []string
	for _, pr := range p.Problems {
		got = append(got, pr.String())
	}
	want := []string{
		"a.cru:3:7: missing is not defined",
		"b.cru:2:1: one is already defined in a.cru, line 2",
		"c.cru:1:1: \"(\" is never closed: expected \")\" before the end",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s", strings.Join(got, "\n"))
	}
	if _, err := in.RunProgram(context.Background(), p, ""); err == nil || !strings.Contains(err.Error(), "missing is not defined") {
		t.Fatalf("a program with problems ran: %v", err)
	}
	// A definition worked out when it is defined can call only what is
	// defined by then: the modules run in the order given
	in = crucible.New()
	p = in.Read([]crucible.Source{
		{Name: "a.cru", Text: "(module a)\n(def x:int64 (later 1))"},
		{Name: "b.cru", Text: "(module b)\n(def later:function (fn int64 [n:int64] n))"},
	})
	if len(p.Problems) != 0 {
		t.Fatalf("%v", p.Problems)
	}
	if _, err := in.RunProgram(context.Background(), p, ""); err == nil || !strings.Contains(err.Error(), "a.cru:2") {
		t.Fatalf("%v", err)
	}
}
