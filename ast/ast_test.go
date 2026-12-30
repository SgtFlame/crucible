package ast

import (
	"errors"
	"strings"
	"testing"

	"github.com/SgtFlame/crucible/form"
)

func parse(t *testing.T, src string) *Module {
	t.Helper()
	m, err := Parse("t", src)
	if err != nil {
		t.Fatalf("Parse: %v\n%s", err, src)
	}
	return m
}

func TestModule(t *testing.T) {
	m := parse(t, `(module com.example.demo d)`)
	if m.Name != "com.example.demo" || m.Alias != "d" || len(m.Stmts) != 0 {
		t.Errorf("got %+v", m)
	}
	if m := parse(t, `(module demo)`); m.Name != "demo" || m.Alias != "" {
		t.Errorf("got %+v", m)
	}
}

func TestDef(t *testing.T) {
	m := parse(t, `(module m) (def total:int64 (add 1 2))`)
	d, ok := m.Stmts[0].(*Def)
	if !ok {
		t.Fatalf("got %T", m.Stmts[0])
	}
	if d.Name != "total" || d.Type.String() != "int64" || d.Source.String() != "(def total:int64 (add 1 2))" {
		t.Errorf("got %+v", d)
	}
	call, ok := d.Value.(*Call)
	if !ok || len(call.Args) != 2 || call.Fn.(*Name).Name != "add" {
		t.Errorf("value is %#v", d.Value)
	}
	if d.Pos.Line != 1 || d.Pos.Col != 12 {
		t.Errorf("def is at %v", d.Pos)
	}
}

func runExpr(t *testing.T, src string) Expr {
	t.Helper()
	m := parse(t, "(module m) (run "+src+")")
	return m.Stmts[0].(*Run).Expr
}

func TestExpressions(t *testing.T) {
	if e, ok := runExpr(t, `(let [a:int64 1 b:int64 2] (add a b))`).(*Let); !ok || len(e.Bindings) != 2 ||
		e.Bindings[0].Name != "a" || e.Bindings[0].Type.String() != "int64" || e.Bindings[1].Type.String() != "int64" {
		t.Errorf("let: %#v", e)
	}
	if e, ok := runExpr(t, `(if c 1)`).(*If); !ok || e.Else != nil {
		t.Errorf("if without else: %#v", e)
	}
	if e, ok := runExpr(t, `(if c 1 2)`).(*If); !ok || e.Else == nil {
		t.Errorf("if with else: %#v", e)
	}
	if e, ok := runExpr(t, `(and a b c)`).(*And); !ok || len(e.Operands) != 3 {
		t.Errorf("and: %#v", e)
	}
	if e, ok := runExpr(t, `(or a b)`).(*Or); !ok || len(e.Operands) != 2 {
		t.Errorf("or: %#v", e)
	}
	if e, ok := runExpr(t, `(fn int64 [n:int64] n)`).(*Fn); !ok || e.Return.String() != "int64" || len(e.Params) != 1 {
		t.Errorf("fn: %#v", e)
	}
	if e, ok := runExpr(t, `(fn list [int64] [a:list[int64] b:int64] a)`).(*Fn); !ok || e.Return.String() != "list[int64]" || len(e.Params) != 2 {
		t.Errorf("fn returning a list: %#v", e)
	}
	if e, ok := runExpr(t, `(pipe 1 inc dec)`).(*Pipe); !ok || len(e.Steps) != 2 {
		t.Errorf("pipe: %#v", e)
	}
	if e, ok := runExpr(t, `(:graph)`).(*Ref); !ok || e.Name != "graph" {
		t.Errorf("ref: %#v", e)
	}
	if e, ok := runExpr(t, `{ :a 1 :b (f) }`).(*MapLit); !ok || len(e.Entries) != 2 || e.Entries[1].Key != "b" {
		t.Errorf("map: %#v", e)
	}
	if e, ok := runExpr(t, `[1 2 3]`).(*VectorLit); !ok || len(e.Items) != 3 {
		t.Errorf("vector: %#v", e)
	}
	if e, ok := runExpr(t, `(quote (add 1 x))`).(*Quote); !ok || e.Form.String() != "(add 1 x)" {
		t.Errorf("quote: %#v", e)
	}
	if e, ok := runExpr(t, `(trace-run (f 1))`).(*TraceRun); !ok {
		t.Errorf("trace-run: %#v", e)
	} else if _, ok := e.Expr.(*Call); !ok {
		t.Errorf("trace-run holds %#v", e.Expr)
	}
	if e, ok := runExpr(t, `:name`).(*Literal); !ok || e.Form.String() != ":name" {
		t.Errorf("keyword: %#v", e)
	}
	if e, ok := runExpr(t, `((f 1) 2)`).(*Call); !ok {
		t.Errorf("call of a call: %#v", e)
	} else if _, ok := e.Fn.(*Call); !ok {
		t.Errorf("function of the call is %#v", e.Fn)
	}
}

func TestRunWithInputs(t *testing.T) {
	m := parse(t, `(module m) (run sq { :n 7 })`)
	call, ok := m.Stmts[0].(*Run).Expr.(*Call)
	if !ok || call.Fn.(*Name).Name != "sq" || len(call.Args) != 1 {
		t.Fatalf("got %#v", m.Stmts[0].(*Run).Expr)
	}
	if in, ok := call.Args[0].(*MapLit); !ok || in.Entries[0].Key != "n" {
		t.Errorf("inputs are %#v", call.Args[0])
	}
}

func TestFlow(t *testing.T) {
	e, ok := runExpr(t, `(flow { :inputs [a:int64 b:int64] :graph (add a b) :outputs [:sum:int64 (:graph) :first:int64 a] })`).(*Flow)
	if !ok {
		t.Fatal("not a flow")
	}
	if len(e.Inputs) != 2 || e.Inputs[0].Type.String() != "int64" || e.Inputs[1].Type.String() != "int64" {
		t.Errorf("inputs: %+v", e.Inputs)
	}
	if len(e.Outputs) != 2 || e.Outputs[0].Name != "sum" || e.Outputs[0].Type.String() != "int64" || e.Outputs[1].Name != "first" {
		t.Errorf("outputs: %+v", e.Outputs)
	}
	// The keys may come in any order, and a flow may have no inputs.
	if _, ok := runExpr(t, `(flow { :outputs [:r:int64 (:graph)] :graph 1 })`).(*Flow); !ok {
		t.Error("a flow with its keys in another order is refused")
	}
}

func TestTypeDecl(t *testing.T) {
	e, ok := runExpr(t, `(type [id:string balance:float64]
	  (action deposit [amount:float64] (set .balance (add .balance amount)))
	  (action close [] (set .balance 0)))`).(*TypeDecl)
	if !ok {
		t.Fatal("not a type")
	}
	if len(e.Members) != 2 || len(e.Actions) != 2 || e.Actions[0].Name != "deposit" || len(e.Actions[0].Params) != 1 {
		t.Errorf("got %+v", e)
	}
	if set, ok := e.Actions[0].Body.(*Set); !ok || set.Member != "balance" {
		t.Errorf("body is %#v", e.Actions[0].Body)
	}
}

func TestContract(t *testing.T) {
	e, ok := runExpr(t, `(contract {
	  :inputs [a:int64 b:int64]
	  :output sum:int64
	  :examples [{ :a 1 :b 2 :sum 3 }]
	  :constraints [(ge sum a)]
	  :properties [(eq sum (add b a)) (ge sum b)]
	  :objective (minimize calls) })`).(*Contract)
	if !ok {
		t.Fatal("not a contract")
	}
	if len(e.Inputs) != 2 || e.Output.Name != "sum" || e.Output.Type.String() != "int64" || e.Examples == nil ||
		len(e.Constraints) != 1 || len(e.Properties) != 2 || e.Objective == nil || e.Objective.Metric != "calls" {
		t.Errorf("got %+v", e)
	}
	if e.Constraints[0].Source.String() != "(ge sum a)" {
		t.Errorf("a condition's source is %s", e.Constraints[0].Source)
	}
	// Only the inputs and the output are required.
	if e, ok := runExpr(t, `(contract { :inputs [] :output r:int64 })`).(*Contract); !ok || e.Examples != nil || e.Objective != nil || e.Output.Type.String() != "int64" {
		t.Errorf("smallest contract: %+v", e)
	}
}

func TestSubscribe(t *testing.T) {
	m := parse(t, `(module m) (subscribe events (fn any [e:any] (handle e)) { :topic "x" })`)
	s, ok := m.Stmts[0].(*Subscribe)
	if !ok || s.Source != "events" || len(s.Options.Entries) != 1 {
		t.Fatalf("got %#v", m.Stmts[0])
	}
}

func TestErrors(t *testing.T) {
	cases := []struct{ src, say string }{
		{``, "starts with (module"},
		{`(run 1)`, "starts with (module"},
		{`(module)`, "module takes a name"},
		{`(module a b c)`, "module takes a name"},
		{`(module "a")`, "module name"},
		{`(module m) (module n)`, "one module line"},
		{`(module m) 5`, "expected (def"},
		{`(module m) (add 1 2)`, "not a statement"},
		{`(module m) (def x)`, "def takes"},
		{`(module m) (def 5 1)`, "def needs a name"},
		{`(module m) (def a.b 1)`, "dot"},
		{`(module m) (run)`, "run takes"},
		{`(module m) (run f 1)`, "are a map"},
		{`(module m) (run ())`, "empty"},
		{`(module m) (run x:int64)`, "has a type"},
		{`(module m) (run :key:int64)`, "has a type"},
		{`(module m) (run (quote))`, "quote takes"},
		{`(module m) (run (quote a b))`, "quote takes"},
		{`(module m) (run (trace-run))`, "trace-run takes"},
		{`(module m) (run (:a 1))`, "takes nothing else"},
		{`(module m) (run (let a 1))`, "bindings go in"},
		{`(module m) (run (let [a] 1))`, "pairs"},
		{`(module m) (run (let [1 2] 1))`, "name to bind"},
		{`(module m) (run (let [a:int64 1]))`, "let takes"},
		{`(module m) (run (if c))`, "if takes"},
		{`(module m) (run (if a b c d))`, "if takes"},
		{`(module m) (run (and))`, "at least one"},
		{`(module m) (run (fn [a]))`, "fn takes"},
		{`(module m) (run (fn a 1))`, "in [ ]"},
		{`(module m) (run (fn int64 [a:int64 a:int64] 1))`, "twice"},
		{`(module m) (run (fn int64 [1] 1))`, "expected a name"},
		{`(module m) (run (pipe))`, "pipe takes"},
		{`(module m) (run (flow))`, "flow takes one map"},
		{`(module m) (run (flow { :inputs [] :outputs [] }))`, "no :graph"},
		{`(module m) (run (flow { :graph 1 }))`, "no :outputs"},
		{`(module m) (run (flow { :graph 1 :graph 2 :outputs [] }))`, "twice"},
		{`(module m) (run (flow { :graph 1 :outputs [] :extra 1 }))`, "not :extra"},
		{`(module m) (run (flow { :graph 1 :outputs [:a] }))`, "pairs"},
		{`(module m) (run (flow { :graph 1 :outputs [a 1] }))`, "expected an output"},
		{`(module m) (run (flow { :graph 1 :outputs [:a:int64 1 :a:int64 2] }))`, "twice"},
		{`(module m) (run (type))`, "type takes"},
		{`(module m) (run (type [x:int64] 5))`, "come its actions"},
		{`(module m) (run (type [x:int64] (action a [])))`, "action takes"},
		{`(module m) (run (type [x:int64] (action x [] 1)))`, "already a member"},
		{`(module m) (run (type [x:int64] (action a [] 1) (action a [] 2)))`, "already a member"},
		{`(module m) (run (set x 1))`, "written .name"},
		{`(module m) (run (set .x))`, "set takes"},
		{`(module m) (run (def a 1))`, "inside an expression"},
		{`(module m) (run { :a })`, "pairs"},
		{`(module m) (run { a 1 })`, "expected a key"},
		{`(module m) (run { :a 1 :a 2 })`, "twice"},
		{`(module m) (run (contract))`, "contract takes one map"},
		{`(module m) (run (contract { :output r:int64 }))`, "no :inputs"},
		{`(module m) (run (contract { :inputs [] }))`, "no :output"},
		{`(module m) (run (contract { :inputs [] :output (r) }))`, "is a name and its type"},
		{`(module m) (run (contract { :inputs [r:int64] :output r:int64 }))`, "name of one of its inputs"},
		{`(module m) (run (contract { :inputs [] :output r:int64 :output r:int64 }))`, "twice"},
		{`(module m) (run (contract { :inputs [] :output r:int64 :extra 1 }))`, "not :extra"},
		{`(module m) (run (contract { :inputs [] :output r:int64 :constraints (a) }))`, "go in [ ]"},
		{`(module m) (run (contract { :inputs [] :output r:int64 :properties 5 }))`, "go in [ ]"},
		{`(module m) (run (contract { :inputs [n:int64] :output r:int64 :requires (gt n 0) }))`, ":requires go in [ ]"},
		{`(module m) (run (contract { :inputs [] :output r:int64 :objective (maximize calls) }))`, "(minimize calls)"},
		{`(module m) (run (contract { :inputs [] :output r:int64 :objective (minimize time) }))`, "not time"},
		{`(module m) (subscribe events)`, "subscribe takes"},
		{`(module m) (subscribe events (fn any [e:any] e) 5)`, "are a map"},
	}
	for _, c := range cases {
		_, err := Parse("t", c.src)
		if err == nil {
			t.Errorf("%s: no error", c.src)
			continue
		}
		var fe *form.Error
		if !errors.As(err, &fe) || fe.Pos.File != "t" || fe.Pos.Line == 0 {
			t.Errorf("%s: error %q carries no position", c.src, err)
		}
		if !strings.Contains(err.Error(), c.say) {
			t.Errorf("%s: got %q, want it to say %q", c.src, err, c.say)
		}
	}
}

// FuzzParse checks that no text makes the analysis panic.
func FuzzParse(f *testing.F) {
	for _, s := range []string{
		`(module m) (def f:flow (flow { :inputs [n:int64] :graph n :outputs [:r:int64 (:graph)] })) (run f { :n 1 })`,
		`(module m) (def T:type (type [x:int64] (action a [y:int64] (set .x y))))`,
		`(module m) (run (let [a:int64 1] (if (and a (or a)) (pipe a (fn int64 [x:int64] x)))))`,
		`(module m) (run (let [] ()))`, `(module m) (run (fn))`, `(module m) (def)`, `(module m) (run (flow {}))`,
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) { Parse("fuzz", src) })
}
