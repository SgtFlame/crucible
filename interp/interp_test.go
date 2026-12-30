package interp

import (
	"bytes"
	"context"
	"errors"
	"math/rand"
	"strings"
	"testing"

	"github.com/SgtFlame/crucible/ast"
	"github.com/SgtFlame/crucible/form"
	"github.com/SgtFlame/crucible/value"
)

func parse(t *testing.T, src string) *ast.Module {
	t.Helper()
	m, err := ast.Parse("t", src)
	if err != nil {
		t.Fatalf("Parse: %v\n%s", err, src)
	}
	return m
}

func run(t *testing.T, in *Interp, src string) (value.Value, error) {
	t.Helper()
	return in.Run(context.Background(), parse(t, src))
}

// Check refuses these before any of the program runs. Each has a run that
// would fail loudly first if the program were started.
func TestCheckRefusesBeforeRunning(t *testing.T) {
	cases := []struct{ src, at, say string }{
		{"(run (nope 1))", "t:3:7", "nope is not defined"},
		{"(run (add 1 missing))", "t:3:13", "missing is not defined"},
		{"(run (let [a:int64 1] (add a b)))", "t:3:30", "b is not defined"},
		{"(run (let [a:int64 b b:int64 1] a))", "t:3:20", "b is not defined"},
		{"(run (let [a:strng 1] a))", "t:3:12", "strng is not a type"},
		{"(run (let [a:list[strng] []] a))", "t:3:12", "strng is not a type"},
		{"(def f:function (fn nope [n:int64] n))", "t:3:17", "nope is not a type"},
		{"(def f:function (fn any [n:nope] n))", "t:3:26", "nope is not a type"},
		{"(def x:nope 1)", "t:3:1", "nope is not a type"},
		{"(def x:int64 1)\n(def x:int64 2)", "t:4:1", "x is already defined"},
		{"(run (:graph))", "t:3:6", "(:graph) has no value here"},
		{"(run .x)", "t:3:6", "not inside an action"},
		{"(run (set .x 1))", "t:3:6", "set works only inside an action"},
		{"(run (type [x:int32]))", "t:3:6", "a type needs a name"},
		{"(def T:type (type [x:int32] (action a [] (set .y 1))))", "t:3:42", "no member y"},
		{"(def T:type (type [x:int32] (action a [] .y)))", "t:3:42", "no member y"},
		{"(def T:type (type [x:nope]))", "t:3:20", "nope is not a type"},
		{"(def f:flow (flow { :inputs [n:int64] :graph m :outputs [] }))", "t:3:46", "m is not defined"},
		{"(def f:flow (flow { :inputs [n:int64] :graph n :outputs [:r:nope n] }))", "t:3:58", "nope is not a type"},
		{"(def f:flow (flow { :inputs [n:int64] :graph (:graph) :outputs [] }))", "t:3:46", "(:graph) has no value here"},
		{"(subscribe events (fn any [e:any] (nope e)) { :topic \"x\" })", "t:3:36", "nope is not defined"},
	}
	for _, c := range cases {
		_, err := run(t, New(), "(module m)\n(run (error \"the program was started\"))\n"+c.src)
		var fe *form.Error
		if !errors.As(err, &fe) {
			t.Errorf("%s: got %v, want a *form.Error", c.src, err)
			continue
		}
		if fe.Pos.String() != c.at || !strings.Contains(fe.Msg, c.say) {
			t.Errorf("%s: got %q, want it at %s saying %q", c.src, err, c.at, c.say)
		}
	}
}

// Check accepts these: names that are in scope in less obvious ways.
func TestCheckAccepts(t *testing.T) {
	for _, src := range []string{
		`(def a:function (fn any [n:int64] (b n))) (def b:function (fn any [n:int64] n))`,
		`(def P:type (type [x:int32])) (def f:function (fn P [p:P] p))`,
		`(def f:function (fn any [p:P] p)) (def P:type (type [x:int32]))`,
		`(def T:type (type [x:int32 y:int32] (action a [n:int32] (set .x (add .y n)))))`,
		`(def f:flow (flow { :inputs [n:int64] :graph n :outputs [:a:int64 (:graph) :b:int64 graph :c:int64 n] }))`,
		`(run (let [m:map { :a { :b 1 } }] m.a.b))`,
		`(run (fn any [f:function] (f 1)))`,
	} {
		if err := New().Check(parse(t, "(module m) "+src)); err != nil {
			t.Errorf("%s: %v", src, err)
		}
	}
}

func TestRuntimeErrorsSayWhere(t *testing.T) {
	cases := []struct{ src, at, say string }{
		{"(run (add 1\n  (div 1 0)))", "t:3:3", "div: division by zero"},
		{"(run (let [a:string 2] a))", "t:2:12", "a is declared string, and was given 2 (int64)"},
		{"(def inc:function (fn int64 [n:int64] (add n 1)))\n(run (inc \"x\"))", "t:3:6", `argument n of inc is declared int64, and was given "x" (string)`},
		{"(def f:function (fn string [n:int64] (add n 1)))\n(run (f 1))", "t:2:38", "the result of f is declared string"},
		{"(def f:function (fn any [n:int64] n))\n(run (f))", "t:3:6", "f takes 1 argument, got 0"},
		{"(def P:type (type [x:int32 y:int32]))\n(run (P 1))", "t:3:6", "P takes 2 arguments, got 1"},
		{"(def P:type (type [x:int32]))\n(run (P 2147483648))", "t:3:6", "does not fit in 32 bits"},
		{"(def P:type (type [x:int32]))\n(run (let [p:P (P 1)] p.z))", "t:3:23", "P has no member or action z"},
		{"(run (let [m:map { :a 1 }] m.b))", "t:2:28", "the map has no key :b"},
		{"(run (let [n:int64 1] n.b))", "t:2:23", "1 (int64) has no members"},
		{"(run (let [x:int64 1] (x 2)))", "t:2:23", "1 (int64) cannot be called"},
		{"(run (if 1 2 3))", "t:2:10", "the condition of this if is 1 (int64), not true or false"},
		{"(run (and true 5))", "t:2:16", "an operand of and is 5 (int64)"},
		{"(def f:flow (flow { :inputs [n:int64] :graph n :outputs [:r:int64 n] }))\n(run f { })", "t:3:1", "the flow f needs the input :n"},
		{"(def f:flow (flow { :inputs [n:int64] :graph n :outputs [:r:int64 n] }))\n(run f { :n \"x\" })", "t:3:1", "input :n of f is declared int64"},
		{"(def f:flow (flow { :inputs [n:int64] :graph n :outputs [:r:string n] }))\n(run f { :n 1 })", "t:2:58", "output :r of f is declared string"},
		{"(def f:flow (flow { :inputs [] :graph 1 :outputs [] }))\n(run (f 1 2))", "t:3:6", "is run with one map"},
		{"(run (get-definition \"nope\"))", "t:2:6", "nope is not defined"},
		{"(run (get-definition 5))", "t:2:6", "get-definition takes a name"},
		{"(def x:string 10)", "t:2:1", "x is declared string"},
		{"(subscribe events (fn any [e:any] e) { :topic \"x\" })", "t:2:1", "needs a source of events"},
		{"(def T:type (type [b:float64] (action spend [n:float64] (if (>= .b n) (set .b (- .b n)) (error \"not enough\")))))\n(run (let [t:T (T 1)] (t.spend 5)))", "t:2:89", "error: not enough"},
	}
	for _, c := range cases {
		_, err := run(t, New(), "(module m)\n"+c.src)
		var fe *form.Error
		if !errors.As(err, &fe) {
			t.Errorf("%s: got %v, want a *form.Error", c.src, err)
			continue
		}
		if fe.Pos.String() != c.at || !strings.Contains(fe.Msg, c.say) {
			t.Errorf("%s: got %q, want it at %s saying %q", c.src, err, c.at, c.say)
		}
	}
}

func TestABuiltinNameCanBeTaken(t *testing.T) {
	in := New()
	v, err := run(t, in, `(module m) (def first:function (fn any [l:list[int64]] "mine")) (run (first [1 2]))`)
	if err != nil || v != value.String("mine") {
		t.Fatalf("got %v, %v", v, err)
	}
	// Once taken it is a definition like any other.
	if _, err := run(t, in, `(module n) (def first:int64 1)`); err == nil {
		t.Error("first was defined a second time")
	}
}

func TestTraceRun(t *testing.T) {
	v, err := run(t, New(), `(module m)
(def double:function (fn any [n:int64] (mul n 2)))
(run (trace-run (add (double 3) 1)))`)
	if err != nil {
		t.Fatal(err)
	}
	want := `{ :ok true :result 7 :error "" :steps [` +
		`{ :call "mul" :args [3 2] :depth 2 :ok true :result 6 :error "" } ` +
		`{ :call "double" :args [3] :depth 1 :ok true :result 6 :error "" } ` +
		`{ :call "add" :args [6 1] :depth 1 :ok true :result 7 :error "" }] }`
	if v.String() != want {
		t.Errorf("got  %s\nwant %s", v, want)
	}
}

// A failure inside trace-run is reported in its result, and the program goes on.
func TestTraceRunCatchesFailure(t *testing.T) {
	v, err := run(t, New(), `(module m)
(run (let [t:map (trace-run (add 1 (div 1 0)))]
  [t.ok t.result t.error (len t.steps) (add 1 1)]))`)
	if err != nil {
		t.Fatal(err)
	}
	if want := `[false nil "t:2:36: div: division by zero" 1 2]`; v.String() != want {
		t.Errorf("got  %s\nwant %s", v, want)
	}
}

func TestTraceRunsNest(t *testing.T) {
	v, err := run(t, New(), `(module m)
(run (let [outer:map (trace-run (let [inner:map (trace-run (add 1 2))] (mul (len inner.steps) 10)))]
  [(len outer.steps) outer.result]))`)
	if err != nil {
		t.Fatal(err)
	}
	// The outer trace sees add, len and mul; the inner one saw only add.
	if v.String() != "[3 10]" {
		t.Errorf("got %s", v)
	}
	in := New()
	run(t, in, `(module m) (run (trace-run (add 1 2)))`)
	if len(in.records) != 0 {
		t.Errorf("%d recordings left open", len(in.records))
	}
}

func TestEval(t *testing.T) {
	cases := []struct{ src, want string }{
		{`(run (eval (quote (add 1 2))))`, "3"},
		{`(run (eval (code (quote mul) 3 4)))`, "12"},
		{`(run (eval 5))`, "5"},
		{`(def x:int64 10) (run (eval (quote (add x 1))))`, "11"},
		{`(run ((eval (quote (fn any [n:int64] (add n 1)))) 41))`, "42"},
		// eval sees definitions, not the names around the call.
		{`(run (let [y:int64 1] (trace-run (eval (quote y)))))`, `{ :ok false :result nil :error "t:1:58: y is not defined" :steps [{ :call "eval" :args [y] :depth 1 :ok false :result nil :error "t:1:58: y is not defined" }] }`},
	}
	for _, c := range cases {
		v, err := run(t, New(), "(module m) "+c.src)
		if err != nil || v.String() != c.want {
			t.Errorf("%s\n got  %v, %v\n want %s", c.src, v, err, c.want)
		}
	}
	for src, say := range map[string]string{
		`(run (eval (quote (nope 1))))`:    "nope is not defined",
		`(run (eval (quote (let [a] a))))`: "let bindings come in pairs",
		`(run (eval (quote (def a 1))))`:   "def cannot be used inside an expression",
		`(run (eval (quote (div 1 0))))`:   "div: division by zero",
		`(run (eval add))`:                 "t:1:17: eval: <function add> (function) cannot be written as code",
		// Code a program built has no place of its own, so the eval is named.
		`(run (eval (code (quote div) 1 0)))`: "t:1:17: eval: div: division by zero",
		// A quoted name keeps the place it was written.
		`(run (eval (code (quote nope) 1)))`:      "t:1:36: nope is not defined",
		`(run (eval (quote (set .x 1))))`:         "set works only inside an action",
		`(run (eval (quote (let [a:nope 1] a))))`: "nope is not a type",
	} {
		_, err := run(t, New(), "(module m) "+src)
		if err == nil || !strings.Contains(err.Error(), say) {
			t.Errorf("%s: got %v, want it to say %q", src, err, say)
		}
	}
}

func TestHigherOrder(t *testing.T) {
	cases := []struct{ src, want string }{
		{`(run (map (fn any [n:int64] (mul n n)) [1 2 3]))`, "[1 4 9]"},
		{`(run (map sqrt []))`, "[]"},
		{`(run (filter (fn any [n:int64] (gt n 1)) [1 2 3]))`, "[2 3]"},
		{`(run (reduce add 0 [1 2 3 4]))`, "10"},
		{`(run (reduce add 5 []))`, "5"},
		{`(run (reduce (fn string [acc:string s:string] (concat acc s)) "" ["a" "b"]))`, "ab"},
		{`(run (apply add [1 2]))`, "3"},
		{`(run (map kind (quote (add 1 "x" [a] { :k 1 } :key 2.5 true))))`, `["symbol" "int" "string" "vector" "map" "keyword" "float" "bool"]`},
		{`(def a:int64 1) (def b:function (fn any [] 1)) (run (list-definitions))`, `["a" "b"]`},
		{`(def inc:function (fn any [n:int64] (add n 1))) (run (get-definition (quote inc)))`, "(def inc:function (fn any [n:int64] (add n 1)))"},
	}
	for _, c := range cases {
		v, err := run(t, New(), "(module m) "+c.src)
		if err != nil || v.String() != c.want {
			t.Errorf("%s\n got  %v, %v\n want %s", c.src, v, err, c.want)
		}
	}
	for src, say := range map[string]string{
		`(run (map sqrt 5))`:                      "map takes a list",
		`(run (map sqrt))`:                        "map takes 2 arguments",
		`(run (map 5 [1]))`:                       "cannot be called",
		`(run (map sqrt ["a"]))`:                  "sqrt: argument 1",
		`(run (filter (fn any [n:int64] n) [1]))`: "not true or false",
		`(run (filter sqrt (quote x)))`:           "filter takes a list",
		`(run (reduce add 0 5))`:                  "reduce takes a list",
		`(run (reduce add 0 ["a"]))`:              "add: argument 2",
		`(run (apply add [1]))`:                   "add: takes 2 arguments",
		`(run (list-definitions 1))`:              "takes 0 arguments",
		`(run (get-definition (quote (a b))))`:    "get-definition takes a name",
	} {
		_, err := run(t, New(), "(module m) "+src)
		if err == nil || !strings.Contains(err.Error(), say) {
			t.Errorf("%s: got %v, want it to say %q", src, err, say)
		}
	}
}

const sortedContract = `(module m)
(def sorted:contract (contract {
  :inputs      [input:list[int64]]
  :output      output:list[int64]
  :examples    [{ :input [3 1 2] :output [1 2 3] } { :input [] :output [] }]
  :constraints [(eq (len output) (len input))]
  :properties  [(eq output (sort input))]
  :objective   (minimize calls) }))
(def good:function (fn any [l:list[int64]] (sort l)))
(def slow:function (fn any [l:list[int64]] (sort (reverse (reverse l)))))
(def lazy:function (fn any [l:list[int64]] l))
(def short:function (fn any [l:list[int64]] (rest l)))
(def broken:function (fn any [l:list[int64]] (div 1 0)))
(def wrong-type:function (fn any [l:list[int64]] "sorted"))
`

func TestCheckPasses(t *testing.T) {
	v, err := run(t, New(), sortedContract+`(run (check sorted good))`)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{ :ok true :examples 2 :generated 25 :skipped 0 :failed 0 :calls 4 :failures [] }`; v.String() != want {
		t.Errorf("got  %s\nwant %s", v, want)
	}
	// A built-in is a candidate too, and the report is the same every time.
	for i := 0; i < 3; i++ {
		v, err := run(t, New(), sortedContract+`(run (check sorted sort))`)
		if err != nil || v.String() != `{ :ok true :examples 2 :generated 25 :skipped 0 :failed 0 :calls 2 :failures [] }` {
			t.Errorf("run %d: %v, %v", i, v, err)
		}
	}
}

func TestCheckExplainsFailures(t *testing.T) {
	cases := []struct{ candidate, want string }{
		{"lazy", `{ :case "example 1" :inputs { :input [3 1 2] } :output [3 1 2] :why ["expected [1 2 3], got [3 1 2]" "(eq output (sort input)) is false"] :steps [{ :call "lazy" :args [[3 1 2]] :depth 1 :ok true :result [3 1 2] :error "" }] }`},
		{"short", `{ :case "example 1" :inputs { :input [3 1 2] } :output [1 2] :why ["expected [1 2 3], got [1 2]" "(eq (len output) (len input)) is false" "(eq output (sort input)) is false"] :steps [{ :call "rest" :args [[3 1 2]] :depth 2 :ok true :result [1 2] :error "" } { :call "short" :args [[3 1 2]] :depth 1 :ok true :result [1 2] :error "" }] }`},
		{"broken", `{ :case "example 1" :inputs { :input [3 1 2] } :output nil :why ["t:13:46: div: division by zero"] :steps [{ :call "div" :args [1 0] :depth 2 :ok false :result nil :error "t:13:46: div: division by zero" } { :call "broken" :args [[3 1 2]] :depth 1 :ok false :result nil :error "t:13:46: div: division by zero" }] }`},
		{"wrong-type", `{ :case "example 1" :inputs { :input [3 1 2] } :output nil :why ["the output is declared list[int64], and was given \"sorted\" (string)"] :steps [{ :call "wrong-type" :args [[3 1 2]] :depth 1 :ok true :result "sorted" :error "" }] }`},
	}
	for _, c := range cases {
		v, err := run(t, New(), sortedContract+`(run (let [r:map (check sorted `+c.candidate+`)] [r.ok (first r.failures)]))`)
		if err != nil {
			t.Errorf("%s: %v", c.candidate, err)
			continue
		}
		if want := "[false " + c.want + "]"; v.String() != want {
			t.Errorf("%s:\n got  %s\n want %s", c.candidate, v, want)
		}
	}
	// The generated inputs catch what the examples alone would not: a
	// candidate that knows only the examples.
	v, err := run(t, New(), sortedContract+`
(def memorized:function (fn any [l:list[int64]] (if (eq l [3 1 2]) [1 2 3] l)))
(run (let [r:map (check sorted memorized)] [r.ok (gt r.failed 0) (get (first r.failures) :case)]))`)
	if err != nil || !strings.HasPrefix(v.String(), `[false true "generated input `) {
		t.Errorf("got %v, %v", v, err)
	}
}

func TestCheckAFlow(t *testing.T) {
	v, err := run(t, New(), `(module m)
(def doubled:contract (contract { :inputs [n:int64] :output twice:int64 :examples [{ :n 2 :twice 4 }] :properties [(eq twice (add n n))] }))
(def good:flow (flow { :inputs [n:int64] :graph (mul n 2) :outputs [:twice:int64 (:graph)] }))
(def misnamed:flow (flow { :inputs [n:int64] :graph (mul n 2) :outputs [:result:int64 (:graph)] }))
(run [(get (check doubled good) :ok) (get (first (get (check doubled misnamed) :failures)) :why)])`)
	if err != nil {
		t.Fatal(err)
	}
	if want := `[true ["t:5:55: the flow has no output :twice"]]`; v.String() != want {
		t.Errorf("got  %s\nwant %s", v, want)
	}
}

func TestChoose(t *testing.T) {
	v, err := run(t, New(), sortedContract+`(run (let [c:map (choose sorted [lazy slow good broken])] [c.ok c.index c.calls (map (fn any [r:map] r.ok) c.reports)]))`)
	if err != nil {
		t.Fatal(err)
	}
	if v.String() != "[true 2 4 [false true true false]]" {
		t.Errorf("got %s", v)
	}
	v, err = run(t, New(), sortedContract+`(run (let [c:map (choose sorted [lazy broken])] [c.ok c.index]))`)
	if err != nil || v.String() != "[false -1]" {
		t.Errorf("no candidate passes: %v, %v", v, err)
	}
	v, err = run(t, New(), sortedContract+`(run (get (choose sorted []) :ok))`)
	if err != nil || v.String() != "false" {
		t.Errorf("no candidates: %v, %v", v, err)
	}
}

func TestContractWithoutProperties(t *testing.T) {
	v, err := run(t, New(), `(module m)
(def c:contract (contract { :inputs [a:int64 b:int64] :output r:int64 :examples [{ :a 1 :b 2 :r 3 }] }))
(run (check c add))`)
	if err != nil || v.String() != `{ :ok true :examples 1 :generated 0 :skipped 0 :failed 0 :calls 1 :failures [] }` {
		t.Errorf("got %v, %v", v, err)
	}
	// Properties over inputs declared any cannot be given made-up inputs.
	v, err = run(t, New(), `(module m)
(def c:contract (contract { :inputs [a:any b:any] :output r:int64 :examples [{ :a 1 :b 2 :r 3 }] :properties [(ge r a)] }))
(run (get (check c add) :generated))`)
	if err != nil || v.String() != "0" {
		t.Errorf("got %v, %v", v, err)
	}
}

func TestContractRefusals(t *testing.T) {
	head := `(module m)
(def P:type (type [x:int32]))
`
	for src, say := range map[string]string{
		`(def c:contract (contract { :inputs [n:int64] :output r:int64 :examples 5 }))`:                    "are a list of maps",
		`(def c:contract (contract { :inputs [n:int64] :output r:int64 :examples [5] }))`:                  "example 1 is 5 (int64), not a map",
		`(def c:contract (contract { :inputs [n:int64] :output r:int64 :examples [{ :r 1 }] }))`:           "example 1 has no :n",
		`(def c:contract (contract { :inputs [n:int64] :output r:int64 :examples [{ :n 1 }] }))`:           "example 1 has no :r, the expected output",
		`(def c:contract (contract { :inputs [n:int64] :output r:int64 :examples [{ :n "x" :r 1 }] }))`:    "input :n of example 1 is declared int64",
		`(def c:contract (contract { :inputs [n:int64] :output r:int64 :examples [{ :n 1 :r "x" }] }))`:    ":r of example 1 is declared int64",
		`(def c:contract (contract { :inputs [n:int64] :output r:int64 :examples [{ :n 1 :r 1 :z 1 }] }))`: "a key the contract does not declare",
		`(def c:contract (contract { :inputs [n:nope] :output r:int64 }))`:                                 "nope is not a type",
		`(def c:contract (contract { :inputs [n:int64] :output r:nope }))`:                                 "nope is not a type",
		`(def c:contract (contract { :inputs [n:int64] :output r:int64 :constraints [(gt r m)] }))`:        "m is not defined",
		`(def c:contract (contract { :inputs [n:int64] :output r:int64 :examples [{ :n k :r 1 }] }))`:      "k is not defined",
		`(def c:int64 (contract { :inputs [] :output r:int64 }))`:                                          "c is declared int64",
		`(def c:contract 5)`: "c is declared contract",
		`(def c:contract (contract { :inputs [] :output r:int64 })) (run (check c 5))`:    "a candidate is a function or a flow",
		`(def c:contract (contract { :inputs [] :output r:int64 })) (run (check 5 add))`:  "check takes a contract",
		`(def c:contract (contract { :inputs [] :output r:int64 })) (run (check c))`:      "check takes 2 arguments",
		`(def c:contract (contract { :inputs [] :output r:int64 })) (run (choose c add))`: "a list of candidates",
		`(def c:contract (contract { :inputs [] :output r:int64 })) (run (choose 5 []))`:  "choose takes a contract",
		`(def c:contract (contract { :inputs [] :output r:int64 })) (run (choose c [5]))`: "a candidate is a function or a flow",
	} {
		_, err := run(t, New(), head+src)
		if err == nil || !strings.Contains(err.Error(), say) {
			t.Errorf("%s: got %v, want it to say %q", src, err, say)
		}
	}
}

// A condition that itself fails is a failure of the case, not of the check.
func TestConditionThatFails(t *testing.T) {
	v, err := run(t, New(), `(module m)
(def c:contract (contract { :inputs [n:int64] :output r:int64 :examples [{ :n 0 :r 0 }] :constraints [(gt (div r n) 0) 5] }))
(run (get (first (get (check c (fn any [n:int64] n)) :failures)) :why))`)
	if err != nil {
		t.Fatal(err)
	}
	if want := `["(gt (div r n) 0) failed: t:2:107: div: division by zero" "5 is 5"]`; v.String() != want {
		t.Errorf("got  %s\nwant %s", v, want)
	}
}

func TestGenerate(t *testing.T) {
	typ := func(s string) *form.Type {
		forms, _ := form.Read("t", "x:"+s)
		return forms[0].(*form.Symbol).Type
	}
	in := New()
	if _, err := run(t, in, `(module m)
(def Point:type (type [x:int32 y:int32]))
(def Line:type (type [from:Point to:Point label:string tags:list[keyword]]))
(def Odd:type (type [f:function]))`); err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewSource(7))
	for _, name := range []string{"int64", "int32", "int", "float64", "bool", "string", "keyword", "map", "list[int64]", "list[list[string]]", "list[map]", "Point", "Line", "list[Line]"} {
		for i := 0; i < 200; i++ {
			v, ok := in.generate(rng, typ(name), 0)
			if !ok {
				t.Fatalf("cannot generate a %s", name)
			}
			if _, err := in.coerce(form.Pos{}, v, typ(name), "it"); err != nil {
				t.Fatalf("generated %s for %s: %v", value.Repr(v), name, err)
			}
		}
	}
	for _, name := range []string{"any", "list", "function", "form", "P", "Odd", "list[Odd]"} {
		if v, ok := in.generate(rng, typ(name), 0); ok {
			t.Errorf("generated %s for %s", value.Repr(v), name)
		}
	}
	if _, ok := in.generate(rng, nil, 0); ok {
		t.Error("generated a value for no type")
	}
}

func TestEndlessRecursionIsStopped(t *testing.T) {
	_, err := run(t, New(), `(module m) (def loop:function (fn any [n:int64] (loop (add n 1)))) (run (loop 1))`)
	if err == nil || !strings.Contains(err.Error(), "nested more than") {
		t.Fatalf("got %v", err)
	}
	// The interpreter is usable afterwards.
	in := New()
	run(t, in, `(module m) (def loop:function (fn any [n:int64] (loop n))) (run (loop 1))`)
	if v, err := run(t, in, `(module n) (run (add 1 2))`); err != nil || v != value.Int(3) {
		t.Errorf("after a stopped run: %v, %v", v, err)
	}
}

func TestDeepButFiniteRecursionRuns(t *testing.T) {
	v, err := run(t, New(), `(module m)
(def count:function (fn int64 [n:int64] (if (<= n 0) 0 (add 1 (count (sub n 1))))))
(run (count 1000))`)
	if err != nil || v != value.Int(1000) {
		t.Errorf("got %v, %v", v, err)
	}
}

func TestCancelledContextStopsTheRun(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := New().Run(ctx, parse(t, `(module m) (run (add 1 2))`))
	if err == nil || !strings.Contains(err.Error(), "stopped") {
		t.Errorf("got %v", err)
	}
}

func TestLaterModulesSeeEarlierOnes(t *testing.T) {
	in := New()
	if _, err := run(t, in, `(module a) (def P:type (type [x:int32])) (def inc:function (fn any [n:int64] (add n 1)))`); err != nil {
		t.Fatal(err)
	}
	v, err := run(t, in, `(module b) (run (let [p:P (P (inc 1))] p.x))`)
	if err != nil || v != value.Int(2) {
		t.Errorf("got %v, %v", v, err)
	}
	if _, err := run(t, in, `(module c) (def inc:int64 1)`); err == nil || !strings.Contains(err.Error(), "already defined") {
		t.Errorf("defining inc again: %v", err)
	}
	if v, err := run(t, in, `(module d) (run (get-definition "inc"))`); err != nil || v.String() != "(def inc:function (fn any [n:int64] (add n 1)))" {
		t.Errorf("get-definition across modules: %v, %v", v, err)
	}
}

// A module that fails its check defines nothing.
func TestFailedCheckLeavesNothingBehind(t *testing.T) {
	in := New()
	if _, err := run(t, in, `(module a) (def x:int64 1) (run (nope))`); err == nil {
		t.Fatal("no error")
	}
	if _, err := run(t, in, `(module b) (def x:int64 2) (run x)`); err != nil {
		t.Errorf("x was left defined by a module that never ran: %v", err)
	}
}

func TestTrace(t *testing.T) {
	var buf bytes.Buffer
	in := New(WithTrace(&buf))
	_, err := run(t, in, `(module m)
(def double:function (fn any [n:int64] (mul n 2)))
(run (add (double 3) 1))
(run (div 1 0))`)
	if err == nil {
		t.Fatal("no error")
	}
	want := `  (mul 3 2) => 6
(double 3) => 6
(add 6 1) => 7
(div 1 0) => error: t:4:6: div: division by zero
`
	if buf.String() != want {
		t.Errorf("trace is\n%s\nwant\n%s", buf.String(), want)
	}
}

func TestNoTraceByDefault(t *testing.T) {
	// Nothing to assert on output: this guards against a nil writer being used.
	if _, err := run(t, New(), `(module m) (run (add 1 2))`); err != nil {
		t.Fatal(err)
	}
}

func TestCoerce(t *testing.T) {
	in := New()
	if _, err := run(t, in, `(module m) (def P:type (type [x:int32])) (def Q:type (type [x:int32])) (def f:flow (flow { :inputs [] :graph 1 :outputs [] }))`); err != nil {
		t.Fatal(err)
	}
	get := func(name string) value.Value { v, _ := in.globals.Get(name); return v }
	p, _ := in.apply(form.Pos{}, get("P"), []value.Value{value.Int(1)})
	code, _ := form.Read("t", "(a)")
	typ := func(s string) *form.Type {
		forms, err := form.Read("t", "x:"+s)
		if err != nil {
			t.Fatal(err)
		}
		return forms[0].(*form.Symbol).Type
	}
	list := func(vs ...value.Value) value.Value { return &value.List{Items: vs} }
	cases := []struct {
		v    value.Value
		typ  string
		want string // "" when it must be refused
	}{
		{value.Int(1), "int64", "1"},
		{value.Int(1), "int", "1"},
		{value.Int(1), "int32", "1"},
		{value.Int(1 << 40), "int32", ""},
		{value.Int(-(1 << 40)), "int32", ""},
		{value.Float(1.5), "int64", ""},
		{value.Int(1), "float64", "1.000000"},
		{value.Float(1.5), "float64", "1.500000"},
		{value.String("1"), "float64", ""},
		{value.String("a"), "string", "a"},
		{value.Int(1), "string", ""},
		{value.Bool(true), "bool", "true"},
		{value.Int(1), "bool", ""},
		{value.Nil{}, "int64", ""},
		{value.Nil{}, "any", "nil"},
		{value.Int(1), "any", "1"},
		{get("add"), "function", "<function add>"},
		{get("get-definition"), "function", "<function get-definition>"},
		{value.Int(1), "function", ""},
		{get("f"), "flow", "<flow f>"},
		{get("add"), "flow", ""},
		{get("P"), "type", "<type P>"},
		{p, "type", ""},
		{p, "P", "(P 1)"},
		{p, "Q", ""},
		{value.Int(1), "P", ""},
		{value.NewMap(), "map", "{}"},
		{list(), "map", ""},
		{value.Code{Form: code[0]}, "form", "(a)"},
		{value.String("(a)"), "form", ""},
		{list(value.Int(1), value.String("x")), "list", `[1 "x"]`},
		{list(value.Int(1), value.Int(2)), "list[float64]", "[1.000000 2.000000]"},
		{list(value.Int(1), value.String("x")), "list[int64]", ""},
		{value.Int(1), "list", ""},
	}
	for _, c := range cases {
		got, err := in.coerce(form.Pos{}, c.v, typ(c.typ), "it")
		switch {
		case c.want == "" && err == nil:
			t.Errorf("%s as %s: accepted as %s, want it refused", value.Repr(c.v), c.typ, got)
		case c.want != "" && err != nil:
			t.Errorf("%s as %s: %v", value.Repr(c.v), c.typ, err)
		case c.want != "" && got.String() != c.want:
			t.Errorf("%s as %s: got %s, want %s", value.Repr(c.v), c.typ, got, c.want)
		}
	}
	if got, err := in.coerce(form.Pos{}, value.Int(1), nil, "it"); err != nil || got != value.Int(1) {
		t.Errorf("no declared type: %v, %v", got, err)
	}
}

func TestEnv(t *testing.T) {
	outer := NewEnv(nil)
	outer.Set("a", value.Int(1))
	outer.Set("b", value.Int(2))
	inner := NewEnv(outer)
	inner.Set("a", value.Int(10))
	if v, _ := inner.Get("a"); v != value.Int(10) {
		t.Errorf("inner a = %v", v)
	}
	if v, _ := inner.Get("b"); v != value.Int(2) {
		t.Errorf("inner b = %v", v)
	}
	if v, _ := outer.Get("a"); v != value.Int(1) {
		t.Errorf("outer a = %v", v)
	}
	if _, ok := inner.Get("c"); ok {
		t.Error("found c")
	}
}

const positive = `(module m)
(def root:contract (contract {
  :inputs     [n:float64]
  :output     r:float64
  :requires   [(ge n 0.0)]
  :examples   [{ :n 4.0 :r 2.0 }]
  :properties [(lt (sub (mul r r) n) 0.001) (gt (sub (mul r r) n) -0.001)] }))
`

// What a contract requires keeps made-up inputs it does not accept away
// from the candidate: sqrt is never handed a negative number.
func TestRequiresTurnsInputsDown(t *testing.T) {
	v, err := run(t, New(), positive+`(run (check root sqrt))`)
	if err != nil || v.String() != `{ :ok true :examples 1 :generated 25 :skipped 0 :failed 0 :calls 1 :failures [] }` {
		t.Errorf("got %v, %v", v, err)
	}
	// Without it the same candidate fails on the first negative number.
	without := strings.Replace(positive, ":requires   [(ge n 0.0)]", "", 1)
	v, err = run(t, New(), without+`(run (get (check root sqrt) :ok))`)
	if err != nil || v.String() != "false" {
		t.Errorf("without :requires: %v, %v", v, err)
	}
}

func TestRequiresThatFewInputsMeet(t *testing.T) {
	// Nothing made up is ever greater than a thousand: every one is skipped,
	// and the report says so.
	v, err := run(t, New(), `(module m)
(def big:contract (contract { :inputs [n:int64] :output r:int64 :requires [(gt n 1000)] :examples [{ :n 2000 :r 2001 }] :properties [(gt r n)] }))
(def inc:function (fn int64 [n:int64] (add n 1)))
(run (let [r:map (check big inc)] [r.ok r.generated r.skipped]))`)
	if err != nil || v.String() != "[true 0 25]" {
		t.Errorf("got %v, %v", v, err)
	}
	// A requirement that fails on an input turns that input down.
	v, err = run(t, New(), `(module m)
(def c:contract (contract { :inputs [n:int64] :output r:int64 :requires [(gt (div 100 n) 1)] :properties [(eq r n)] }))
(def same:function (fn int64 [n:int64] n))
(run (let [r:map (check c same)] [r.ok (gt r.generated 0)]))`)
	if err != nil || v.String() != "[true true]" {
		t.Errorf("got %v, %v", v, err)
	}
}

func TestRequiresMistakes(t *testing.T) {
	for src, say := range map[string]string{
		`(def c:contract (contract { :inputs [n:int64] :output r:int64 :requires [(gt n 0)] :examples [{ :n -1 :r 1 }] }))`:  "example 1 does not meet what the contract requires: (gt n 0)",
		`(def c:contract (contract { :inputs [n:int64] :output r:int64 :requires [(gt r 0)] }))`:                             "r is not defined",
		`(def c:contract (contract { :inputs [n:int64] :output r:int64 :requires [(gt n "a")] :examples [{ :n 1 :r 1 }] }))`: "gt",
	} {
		if _, err := run(t, New(), "(module m) "+src); err == nil || !strings.Contains(err.Error(), say) {
			t.Errorf("%s\n got %v, want it to say %q", src, err, say)
		}
	}
}

// Properties are tried on made-up records and maps.
func TestGeneratedRecordsAndMaps(t *testing.T) {
	v, err := run(t, New(), `(module m)
(def Point:type (type [x:int32 y:int32]))
(def sum:contract (contract { :inputs [p:Point] :output r:int64 :properties [(eq r (add p.x p.y))] }))
(def right:function (fn int64 [p:Point] (add p.x p.y)))
(def wrong:function (fn int64 [p:Point] p.x))
(def size:contract (contract { :inputs [m:map] :output r:int64 :properties [(eq r (len (keys m)))] }))
(def count:function (fn int64 [m:map] (len m)))
(run [(get (check sum right) :generated) (get (check sum right) :ok) (get (check sum wrong) :ok) (get (check size count) :generated) (get (check size count) :ok)])`)
	if err != nil || v.String() != "[25 true false 25 true]" {
		t.Errorf("got %v, %v", v, err)
	}
}
