package builtins

import (
	"math"
	"strings"
	"testing"

	"github.com/SgtFlame/crucible/value"
)

type V = value.Value

func list(vs ...V) *value.List { return &value.List{Items: vs} }

func TestResults(t *testing.T) {
	const max, min = value.Int(math.MaxInt64), value.Int(math.MinInt64)
	I, F, S, B := func(n int64) V { return value.Int(n) }, func(f float64) V { return value.Float(f) },
		func(s string) V { return value.String(s) }, func(b bool) V { return value.Bool(b) }
	cases := []struct {
		fn   string
		args []V
		want V
	}{
		{"add", []V{I(1), I(2)}, I(3)},
		{"+", []V{I(1), I(2)}, I(3)},
		{"add", []V{I(1), F(0.5)}, F(1.5)},
		{"add", []V{F(0.5), F(0.25)}, F(0.75)},
		{"add", []V{max, I(0)}, max},
		{"add", []V{min, max}, I(-1)},
		{"sub", []V{I(3), I(5)}, I(-2)},
		{"-", []V{F(1), I(3)}, F(-2)},
		{"sub", []V{min, I(0)}, min},
		{"mul", []V{I(3), I(4)}, I(12)},
		{"*", []V{I(-3), F(0.5)}, F(-1.5)},
		{"mul", []V{I(0), max}, I(0)},
		{"mul", []V{min, I(1)}, min},
		{"div", []V{I(7), I(2)}, I(3)},
		{"div", []V{I(-7), I(2)}, I(-3)},
		{"/", []V{I(7), F(2)}, F(3.5)},
		{"mod", []V{I(7), I(2)}, I(1)},
		{"mod", []V{I(-7), I(2)}, I(-1)},
		{"mod", []V{min, I(-1)}, I(0)},
		{"sqrt", []V{I(16)}, F(4)},
		{"sqrt", []V{F(2.25)}, F(1.5)},
		{"sqrt", []V{I(0)}, F(0)},
		{"gt", []V{I(2), I(1)}, B(true)},
		{">", []V{I(2), I(2)}, B(false)},
		{"gt", []V{F(2.5), I(2)}, B(true)},
		{"gt", []V{S("b"), S("a")}, B(true)},
		{"lt", []V{I(1), I(2)}, B(true)},
		{"<", []V{S("b"), S("a")}, B(false)},
		{"ge", []V{I(2), I(2)}, B(true)},
		{">=", []V{I(1), I(2)}, B(false)},
		{"le", []V{I(2), I(2)}, B(true)},
		{"<=", []V{I(3), I(2)}, B(false)},
		{"eq", []V{I(2), I(2)}, B(true)},
		{"=", []V{I(2), F(2)}, B(true)},
		{"eq", []V{S("a"), I(2)}, B(false)},
		{"eq", []V{list(I(1)), list(I(1))}, B(true)},
		{"ne", []V{I(2), I(2)}, B(false)},
		{"!=", []V{S("a"), S("b")}, B(true)},
		{"not", []V{B(true)}, B(false)},
		{"concat", []V{}, S("")},
		{"concat", []V{S("a"), S("b"), S("c")}, S("abc")},
		{"len", []V{S("héllo")}, I(5)},
		{"len", []V{list(I(1), I(2))}, I(2)},
		{"len", []V{value.NewMap()}, I(0)},
	}
	all := All()
	for _, c := range cases {
		fn, ok := all[c.fn]
		if !ok {
			t.Errorf("%s is not a built-in", c.fn)
			continue
		}
		got, err := fn.Fn(c.args)
		if err != nil {
			t.Errorf("(%s %v): %v", c.fn, c.args, err)
		} else if got != c.want {
			t.Errorf("(%s %v) = %s (%s), want %s (%s)", c.fn, c.args, got, got.Type(), c.want, c.want.Type())
		}
	}
}

func TestRefusals(t *testing.T) {
	const max, min = value.Int(math.MaxInt64), value.Int(math.MinInt64)
	I, S := func(n int64) V { return value.Int(n) }, func(s string) V { return value.String(s) }
	cases := []struct {
		fn   string
		args []V
		say  string
	}{
		{"add", []V{I(1)}, "takes 2 arguments, got 1"},
		{"add", []V{I(1), I(2), I(3)}, "takes 2 arguments, got 3"},
		{"add", []V{S("a"), I(1)}, `argument 1 is "a" (string), not a number`},
		{"add", []V{I(1), value.Bool(true)}, "argument 2 is true (bool), not a number"},
		{"add", []V{max, I(1)}, "does not fit"},
		{"add", []V{min, I(-1)}, "does not fit"},
		{"sub", []V{min, I(1)}, "does not fit"},
		{"sub", []V{max, I(-1)}, "does not fit"},
		{"mul", []V{max, I(2)}, "does not fit"},
		{"mul", []V{min, I(-1)}, "does not fit"},
		{"mul", []V{I(-1), min}, "does not fit"},
		{"div", []V{I(1), I(0)}, "division by zero"},
		{"div", []V{I(1), value.Float(0)}, "division by zero"},
		{"div", []V{min, I(-1)}, "does not fit"},
		{"mod", []V{I(1), I(0)}, "division by zero"},
		{"mod", []V{value.Float(1), I(2)}, "whole numbers"},
		{"sqrt", []V{I(-1)}, "negative"},
		{"sqrt", []V{S("x")}, "not a number"},
		{"sqrt", []V{}, "takes 1 argument, got 0"},
		{"gt", []V{S("a"), I(1)}, "cannot compare a string with 1 (int64)"},
		{"gt", []V{I(1), S("a")}, "not a number"},
		{"lt", []V{value.Bool(true), value.Bool(false)}, "not a number"},
		{"eq", []V{I(1)}, "takes 2 arguments"},
		{"not", []V{I(1)}, "not true or false"},
		{"concat", []V{S("a"), I(1)}, "argument 2 is 1 (int64), not a string"},
		{"len", []V{I(1)}, "no length"},
		{"error", []V{S("it broke")}, "it broke"},
		{"error", []V{I(1)}, "not a message"},
	}
	all := All()
	for _, c := range cases {
		got, err := all[c.fn].Fn(c.args)
		if err == nil {
			t.Errorf("(%s %v) = %s, want an error", c.fn, c.args, got)
		} else if !strings.Contains(err.Error(), c.say) || !strings.HasPrefix(err.Error(), all[c.fn].Name+": ") {
			t.Errorf("(%s %v): got %q, want it to start with the function's name and say %q", c.fn, c.args, err, c.say)
		}
	}
}

// An operator is its word: both names give the same function.
func TestOperatorsAreWords(t *testing.T) {
	all := All()
	for op, word := range map[string]string{"+": "add", "-": "sub", "*": "mul", "/": "div", ">": "gt", "<": "lt", ">=": "ge", "<=": "le", "=": "eq", "!=": "ne"} {
		if all[op] == nil || all[word] == nil || all[op].Name != word {
			t.Errorf("%s should be %s", op, word)
		}
	}
	for name, b := range all {
		if b.Fn == nil || b.Name == "" {
			t.Errorf("%s is not complete", name)
		}
	}
}

// Every built-in says what it does, what it takes and what it gives.
func TestEveryBuiltinIsDescribed(t *testing.T) {
	seen := map[string]bool{}
	for name, b := range All() {
		d := b.Doc
		seen[b.Name] = true
		if d.Name != b.Name || d.Summary == "" {
			t.Errorf("%s has no description in docs.go", name)
			continue
		}
		if !strings.HasSuffix(d.Summary, ".") {
			t.Errorf("%s: the summary does not end in a full stop: %q", name, d.Summary)
		}
		if d.Result == "" {
			t.Errorf("%s: no result type", name)
		}
		for _, p := range d.Params {
			if p.Name == "" || p.Type == "" {
				t.Errorf("%s: a parameter without a name or a type: %+v", name, p)
			}
		}
		// A function that takes a fixed number of arguments refuses one more.
		if !d.More {
			args := make([]value.Value, len(d.Params)+1)
			for i := range args {
				args[i] = value.Int(1)
			}
			if _, err := b.Fn(args); err == nil {
				t.Errorf("%s is described with %d parameters and accepted %d", name, len(d.Params), len(args))
			}
		}
	}
	for name := range docs {
		if !seen[name] {
			t.Errorf("docs.go describes %s, which is not a built-in's first name", name)
		}
	}
}

func TestSignature(t *testing.T) {
	all := All()
	for name, want := range map[string]string{
		"nth":    "(nth list:list index:int64) -> any",
		"get":    "(get map:map key:any [fallback:any]) -> any",
		"append": "(append list:list item:any ...) -> list",
		"+":      "(add a:number b:number) -> number",
	} {
		if got := all[name].Doc.Signature(); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
	if a := all["add"].Doc.Aliases; len(a) != 1 || a[0] != "+" {
		t.Errorf("add's other names: %v", a)
	}
}
