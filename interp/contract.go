package interp

import (
	"math/rand"

	"github.com/SgtFlame/crucible/ast"
	"github.com/SgtFlame/crucible/form"
	"github.com/SgtFlame/crucible/value"
)

// Contract is a Goal Contract: the definition of "done" for one piece of
// work. A candidate, a function or a flow, is checked against it with
// (check contract candidate).
type Contract struct {
	name     string
	decl     *ast.Contract
	env      *Env
	examples []example
}

type example struct {
	inputs   []value.Value // in the order the contract declares them
	expected value.Value
}

func (*Contract) Type() string { return "contract" }
func (c *Contract) String() string {
	if c.name == "" {
		return "<contract>"
	}
	return "<contract " + c.name + ">"
}

// contract evaluates a contract's examples once, when it is made, and
// refuses one whose examples do not fit its own inputs and output.
func (in *Interp) contract(decl *ast.Contract, env *Env) (value.Value, error) {
	c := &Contract{decl: decl, env: env}
	if decl.Examples == nil {
		return c, nil
	}
	v, err := in.eval(decl.Examples, env)
	if err != nil {
		return nil, err
	}
	list, ok := v.(*value.List)
	if !ok {
		return nil, form.Errorf(decl.Examples.At(), "a contract's :examples are a list of maps, found %s (%s)", value.Repr(v), v.Type())
	}
	for i, it := range list.Items {
		m, ok := it.(*value.Map)
		if !ok {
			return nil, form.Errorf(decl.Examples.At(), "example %d is %s (%s), not a map", i+1, value.Repr(it), it.Type())
		}
		var ex example
		for _, p := range decl.Inputs {
			arg, ok := m.Get(p.Name)
			if !ok {
				return nil, form.Errorf(decl.Examples.At(), "example %d has no :%s", i+1, p.Name)
			}
			if arg, err = in.coerce(decl.Examples.At(), arg, p.Type, "input :"+p.Name+" of example "+itoa(i+1)); err != nil {
				return nil, err
			}
			ex.inputs = append(ex.inputs, arg)
		}
		want, ok := m.Get(decl.Output.Name)
		if !ok {
			return nil, form.Errorf(decl.Examples.At(), "example %d has no :%s, the expected output", i+1, decl.Output.Name)
		}
		if ex.expected, err = in.coerce(decl.Examples.At(), want, decl.Output.Type, ":"+decl.Output.Name+" of example "+itoa(i+1)); err != nil {
			return nil, err
		}
		if len(m.Keys()) != len(decl.Inputs)+1 {
			return nil, form.Errorf(decl.Examples.At(), "example %d has a key the contract does not declare", i+1)
		}
		if broken, err := in.unmet(c, ex.inputs); err != nil {
			return nil, err
		} else if broken != "" {
			return nil, form.Errorf(decl.Examples.At(), "example %d does not meet what the contract requires: %s", i+1, broken)
		}
		c.examples = append(c.examples, ex)
	}
	return c, nil
}

// unmet gives the first of the contract's requirements that the inputs do
// not meet, as it is written, or "" when they meet them all.
func (in *Interp) unmet(c *Contract, inputs []value.Value) (string, error) {
	if len(c.decl.Requires) == 0 {
		return "", nil
	}
	scope := NewEnv(c.env)
	for i, p := range c.decl.Inputs {
		scope.Set(p.Name, inputs[i])
	}
	for _, cond := range c.decl.Requires {
		v, err := in.eval(cond.Expr, scope)
		if err != nil {
			return "", err
		}
		if v != value.Bool(true) {
			return cond.Source.String(), nil
		}
	}
	return "", nil
}

func itoa(n int) string { return value.Int(n).String() }

// generatedCases is how many inputs are made up to test a contract's
// properties. They are the same on every run.
const generatedCases = 25

// generateTries is how often an input is made again when what the contract
// requires turns one down.
const generateTries = 20

// checkContract is (check contract candidate). It runs the candidate on
// every example, and on made-up inputs when the contract has properties,
// and returns a report:
//
//	:ok        whether every case passed
//	:examples  how many examples were run
//	:generated how many made-up inputs were run
//	:skipped   how many more were wanted, and could not be made to meet what the contract requires
//	:failed    how many cases failed
//	:calls     the calls the candidate made over all the examples
//	:failures  one map for each failed case
func checkContract(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	if err := arity(pos, "check", 2, len(args)); err != nil {
		return nil, err
	}
	c, ok := args[0].(*Contract)
	if !ok {
		return nil, form.Errorf(pos, "check takes a contract and a candidate, and was given %s (%s) first", value.Repr(args[0]), args[0].Type())
	}
	return in.check(pos, c, args[1])
}

func (in *Interp) check(pos form.Pos, c *Contract, candidate value.Value) (*value.Map, error) {
	switch candidate.(type) {
	case *value.Builtin, callable:
	default:
		return nil, form.Errorf(pos, "a candidate is a function or a flow, and check was given %s (%s)", value.Repr(candidate), candidate.Type())
	}
	failures := &value.List{}
	calls := 0
	for i, ex := range c.examples {
		expected := ex.expected
		n, failed := in.runCase(pos, c, candidate, "example "+itoa(i+1), ex.inputs, &expected, true)
		calls += n
		if in.halted != nil {
			return nil, in.halted
		}
		if failed != nil {
			failures.Items = append(failures.Items, failed)
		}
	}
	generated, skipped := 0, 0
	if len(c.decl.Properties) > 0 {
		rng := rand.New(rand.NewSource(1))
		for i := 0; i < generatedCases; i++ {
			inputs, ok, err := in.generateFor(c, rng)
			if err != nil {
				return nil, err
			}
			if inputs == nil && !ok {
				break // a type no input can be made for
			}
			if !ok {
				skipped++
				continue
			}
			generated++
			_, failed := in.runCase(pos, c, candidate, "generated input "+itoa(generated), inputs, nil, false)
			if in.halted != nil {
				return nil, in.halted
			}
			if failed != nil {
				failures.Items = append(failures.Items, failed)
			}
		}
	}
	report := value.NewMap()
	report.Set("ok", value.Bool(len(failures.Items) == 0))
	report.Set("examples", value.Int(len(c.examples)))
	report.Set("generated", value.Int(generated))
	report.Set("skipped", value.Int(skipped))
	report.Set("failed", value.Int(len(failures.Items)))
	report.Set("calls", value.Int(calls))
	report.Set("failures", failures)
	return report, nil
}

// runCase runs the candidate on one set of inputs and checks the outcome.
// It returns how many calls the candidate made and, when the case failed, a
// map describing the failure, with the trace of the run.
func (in *Interp) runCase(pos form.Pos, c *Contract, candidate value.Value, label string, inputs []value.Value, expected *value.Value, constraints bool) (int, *value.Map) {
	named := value.NewMap()
	for i, p := range c.decl.Inputs {
		named.Set(p.Name, inputs[i])
	}
	rec := &recording{base: in.depth}
	in.records = append(in.records, rec)
	var out value.Value
	var err error
	if flow, isFlow := candidate.(*Flow); isFlow {
		// A flow takes its inputs by name and gives its outputs by name.
		var results value.Value
		if results, err = in.apply(pos, flow, []value.Value{named}); err == nil {
			var ok bool
			if out, ok = results.(*value.Map).Get(c.decl.Output.Name); !ok {
				err = form.Errorf(pos, "the flow has no output :%s", c.decl.Output.Name)
			}
		}
	} else {
		out, err = in.apply(pos, candidate, inputs)
	}
	in.records = in.records[:len(in.records)-1]

	var why []value.Value
	fail := func(s string) { why = append(why, value.String(s)) }
	if err == nil {
		if out, err = in.coerce(pos, out, c.decl.Output.Type, "the output"); err != nil {
			fail(unplaced(err))
		}
	} else {
		fail(err.Error())
	}
	if err == nil {
		if expected != nil && !value.Equal(out, *expected) {
			fail("expected " + value.Repr(*expected) + ", got " + value.Repr(out))
		}
		scope := NewEnv(c.env)
		for i, p := range c.decl.Inputs {
			scope.Set(p.Name, inputs[i])
		}
		scope.Set(c.decl.Output.Name, out)
		conditions := c.decl.Properties
		if constraints {
			conditions = append(append([]ast.Condition(nil), c.decl.Constraints...), conditions...)
		}
		for _, cond := range conditions {
			v, cerr := in.eval(cond.Expr, scope)
			switch {
			case cerr != nil:
				fail(cond.Source.String() + " failed: " + cerr.Error())
			case v != value.Bool(true):
				fail(cond.Source.String() + " is " + value.Repr(v))
			}
		}
	}
	if len(why) == 0 {
		return len(rec.steps), nil
	}
	failed := value.NewMap()
	failed.Set("case", value.String(label))
	failed.Set("inputs", named)
	if err == nil {
		failed.Set("output", out)
	} else {
		failed.Set("output", value.Nil{})
	}
	failed.Set("why", &value.List{Items: why})
	failed.Set("steps", &value.List{Items: rec.steps})
	return len(rec.steps), failed
}

// unplaced gives an error's message without its position.
func unplaced(err error) string {
	if fe, ok := err.(*form.Error); ok {
		return fe.Msg
	}
	return err.Error()
}

// generateFor makes one set of inputs the contract accepts. ok is false
// with nil inputs when one of the types cannot be made up at all, and false
// with inputs when every try was turned down by what the contract requires.
func (in *Interp) generateFor(c *Contract, rng *rand.Rand) (inputs []value.Value, ok bool, err error) {
	for try := 0; try < generateTries; try++ {
		inputs = make([]value.Value, len(c.decl.Inputs))
		for i, p := range c.decl.Inputs {
			v, made := in.generate(rng, p.Type, 0)
			if !made {
				return nil, false, nil
			}
			inputs[i] = v
		}
		broken, err := in.unmet(c, inputs)
		if in.halted != nil {
			return nil, false, in.halted
		}
		// A requirement that fails on an input, such as a division by a
		// made-up zero, turns that input down like one that is false.
		if err == nil && broken == "" {
			return inputs, true, nil
		}
	}
	return inputs, false, nil
}

// canGenerate reports whether a value of a type can be made up.
func (in *Interp) canGenerate(t *form.Type, depth int) bool {
	_, ok := in.generate(rand.New(rand.NewSource(0)), t, depth)
	return ok
}

// madeKeys are the keys a made-up map and a made-up keyword draw from.
var madeKeys = []string{"a", "b", "c", "d"}

// generate makes up a value of a type. It gives false for a type nothing
// says how to fill: any, a function, code.
func (in *Interp) generate(rng *rand.Rand, t *form.Type, depth int) (value.Value, bool) {
	if t == nil || depth > 4 {
		return nil, false
	}
	switch t.Name {
	case "int64", "int", "int32":
		return value.Int(rng.Intn(201) - 100), true
	case "float64":
		return value.Float(float64(rng.Intn(2001)-1000) / 10), true
	case "bool":
		return value.Bool(rng.Intn(2) == 1), true
	case "string":
		b := make([]byte, rng.Intn(9))
		for i := range b {
			b[i] = byte('a' + rng.Intn(26))
		}
		return value.String(b), true
	case "keyword":
		return value.Keyword(madeKeys[rng.Intn(len(madeKeys))]), true
	case "map":
		// A map says nothing of what it holds: some of the fixed keys,
		// each with a whole number or a string.
		m := value.NewMap()
		for _, k := range madeKeys {
			switch rng.Intn(3) {
			case 0:
				m.Set(k, value.Int(rng.Intn(201)-100))
			case 1:
				v, _ := in.generate(rng, &form.Type{Name: "string"}, depth+1)
				m.Set(k, v)
			}
		}
		return m, true
	case "list":
		if len(t.Params) != 1 {
			return nil, false
		}
		// An empty list would do for any type: make none where an item
		// could not be made.
		if !in.canGenerate(t.Params[0], depth+1) {
			return nil, false
		}
		l := &value.List{}
		for n := rng.Intn(9); n > 0; n-- {
			v, ok := in.generate(rng, t.Params[0], depth+1)
			if !ok {
				return nil, false
			}
			l.Items = append(l.Items, v)
		}
		return l, true
	}
	// A record: each member made up by its own type.
	if td := in.types[t.Name]; td != nil {
		rec := &value.Record{TypeName: td.name, Fields: td.fields, Values: make([]value.Value, len(td.fields))}
		for i, f := range td.fields {
			v, ok := in.generate(rng, f.Type, depth+1)
			if !ok {
				return nil, false
			}
			rec.Values[i] = v
		}
		return rec, true
	}
	return nil, false
}

// chooseCandidate is (choose contract candidates): checks each candidate
// and returns the one that passes with the fewest calls, as a map of :ok,
// :index (its place in the list, or -1), :calls and :reports.
func chooseCandidate(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	if err := arity(pos, "choose", 2, len(args)); err != nil {
		return nil, err
	}
	c, ok := args[0].(*Contract)
	if !ok {
		return nil, form.Errorf(pos, "choose takes a contract and a list of candidates, and was given %s (%s) first", value.Repr(args[0]), args[0].Type())
	}
	candidates, ok := args[1].(*value.List)
	if !ok {
		return nil, form.Errorf(pos, "choose takes a contract and a list of candidates, and was given %s (%s) second", value.Repr(args[1]), args[1].Type())
	}
	best, bestCalls := -1, value.Int(0)
	reports := &value.List{}
	for i, cand := range candidates.Items {
		report, err := in.check(pos, c, cand)
		if err != nil {
			return nil, err
		}
		reports.Items = append(reports.Items, report)
		passed, _ := report.Get("ok")
		calls, _ := report.Get("calls")
		if passed == value.Bool(true) && (best < 0 || calls.(value.Int) < bestCalls) {
			best, bestCalls = i, calls.(value.Int)
		}
	}
	out := value.NewMap()
	out.Set("ok", value.Bool(best >= 0))
	out.Set("index", value.Int(best))
	out.Set("calls", bestCalls)
	out.Set("reports", reports)
	return out, nil
}
