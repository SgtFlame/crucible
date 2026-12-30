package builtins

import (
	"strings"
	"testing"

	"github.com/SgtFlame/crucible/form"
	"github.com/SgtFlame/crucible/value"
)

func readCode(t *testing.T, src string) value.Value {
	t.Helper()
	forms, err := form.Read("t", src)
	if err != nil || len(forms) != 1 {
		t.Fatalf("Read(%q): %v, %v", src, forms, err)
	}
	return value.FromForm(forms[0])
}

func mapOf(kv ...any) *value.Map {
	m := value.NewMap()
	for i := 0; i < len(kv); i += 2 {
		m.Set(kv[i].(string), kv[i+1].(value.Value))
	}
	return m
}

// Each case is a function, its arguments, and how the result prints.
func TestCollectionsStringsAndCode(t *testing.T) {
	I, S, K := func(n int64) V { return value.Int(n) }, func(s string) V { return value.String(s) }, func(s string) V { return value.Keyword(s) }
	l123 := list(I(1), I(2), I(3))
	m := mapOf("a", I(1), "b", S("x"))
	add12 := readCode(t, "(add 1 2)")
	vec := readCode(t, "[a b]")
	rec := &value.Record{TypeName: "P", Fields: []value.Field{{Name: "x"}}, Values: []V{I(5)}}
	cases := []struct {
		fn   string
		args []V
		want string
	}{
		{"len", []V{l123}, "3"},
		{"len", []V{add12}, "3"},
		{"len", []V{m}, "2"},
		{"len", []V{S("")}, "0"},
		{"empty?", []V{list()}, "true"},
		{"empty?", []V{l123}, "false"},
		{"empty?", []V{value.NewMap()}, "true"},
		{"first", []V{l123}, "1"},
		{"first", []V{add12}, "add"},
		{"last", []V{l123}, "3"},
		{"rest", []V{l123}, "[2 3]"},
		{"rest", []V{list()}, "[]"},
		{"rest", []V{add12}, "(1 2)"},
		{"rest", []V{vec}, "[b]"},
		{"nth", []V{l123, I(0)}, "1"},
		{"nth", []V{add12, I(2)}, "2"},
		{"append", []V{l123, I(4), S("x")}, `[1 2 3 4 "x"]`},
		{"append", []V{l123}, "[1 2 3]"},
		{"append", []V{add12, I(3)}, "(add 1 2 3)"},
		{"append", []V{vec, K("k")}, "[a b :k]"},
		{"append", []V{add12, l123}, "(add 1 2 [1 2 3])"},
		{"concat", []V{l123, list(I(4))}, "[1 2 3 4]"},
		{"concat", []V{add12, vec}, "(add 1 2 a b)"},
		{"concat", []V{l123, add12}, "[1 2 3 add 1 2]"},
		{"concat", []V{S("a"), S("b")}, "ab"},
		{"concat", []V{}, ""},
		{"reverse", []V{l123}, "[3 2 1]"},
		{"reverse", []V{add12}, "(2 1 add)"},
		{"sort", []V{list(I(3), value.Float(1.5), I(2))}, "[1.500000 2 3]"},
		{"sort", []V{list(S("b"), S("a"))}, `["a" "b"]`},
		{"sort", []V{list()}, "[]"},
		{"range", []V{I(2), I(5)}, "[2 3 4]"},
		{"range", []V{I(5), I(2)}, "[]"},
		{"range", []V{I(-1), I(1)}, "[-1 0]"},
		{"contains?", []V{l123, I(2)}, "true"},
		{"contains?", []V{l123, value.Float(2)}, "true"},
		{"contains?", []V{l123, S("2")}, "false"},
		{"contains?", []V{S("abc"), S("bc")}, "true"},
		{"contains?", []V{add12, I(2)}, "true"},
		{"get", []V{m, K("a")}, "1"},
		{"get", []V{m, S("b")}, "x"},
		{"get", []V{m, K("z"), I(0)}, "0"},
		{"get", []V{rec, K("x")}, "5"},
		{"assoc", []V{m, K("c"), I(3)}, `{ :a 1 :b "x" :c 3 }`},
		{"assoc", []V{m, K("a"), I(9), S("d"), I(4)}, `{ :a 9 :b "x" :d 4 }`},
		{"dissoc", []V{m, K("a")}, `{ :b "x" }`},
		{"dissoc", []V{m, K("z")}, `{ :a 1 :b "x" }`},
		{"keys", []V{m}, "[:a :b]"},
		{"vals", []V{m}, `[1 "x"]`},
		{"has?", []V{m, K("a")}, "true"},
		{"has?", []V{m, S("z")}, "false"},

		{"str", []V{}, ""},
		{"str", []V{S("a"), I(1), value.Bool(true), l123, K("k"), value.Nil{}}, "a1true[1 2 3]:knil"},
		{"split", []V{S("a,b,,c"), S(",")}, `["a" "b" "" "c"]`},
		{"split", []V{S("abc"), S(",")}, `["abc"]`},
		{"join", []V{list(S("a"), I(1)), S(", ")}, "a, 1"},
		{"join", []V{list(), S(",")}, ""},
		{"upper", []V{S("aé")}, "AÉ"},
		{"lower", []V{S("AB")}, "ab"},
		{"trim", []V{S(" \t a b\n")}, "a b"},
		{"starts-with?", []V{S("abc"), S("ab")}, "true"},
		{"ends-with?", []V{S("abc"), S("ab")}, "false"},
		{"replace", []V{S("a-b-c"), S("-"), S("")}, "abc"},
		{"int", []V{value.Float(-2.9)}, "-2"},
		{"int", []V{S(" 42 ")}, "42"},
		{"int", []V{I(7)}, "7"},
		{"float", []V{I(2)}, "2.000000"},
		{"float", []V{S("1.5")}, "1.500000"},

		{"kind", []V{add12}, "list"},
		{"kind", []V{vec}, "vector"},
		{"kind", []V{readCode(t, "{ :a 1 }")}, "map"},
		{"kind", []V{readCode(t, "x")}, "symbol"},
		{"kind", []V{readCode(t, ":k:int64")}, "keyword"},
		{"kind", []V{K("k")}, "keyword"},
		{"kind", []V{I(1)}, "int"},
		{"kind", []V{value.Float(1)}, "float"},
		{"kind", []V{S("s")}, "string"},
		{"kind", []V{value.Bool(true)}, "bool"},
		{"type-of", []V{rec}, "P"},
		{"type-of", []V{value.Nil{}}, "nil"},
		{"symbol", []V{S("total")}, "total"},
		{"symbol", []V{S("n"), S("int64")}, "n:int64"},
		{"symbol", []V{S("xs"), S("list[string]")}, "xs:list[string]"},
		{"name", []V{readCode(t, "n:int64")}, "n"},
		{"name", []V{K("k")}, "k"},
		{"name", []V{readCode(t, ":r:int64")}, "r"},
		{"declared-type", []V{readCode(t, "n:int64")}, "int64"},
		{"declared-type", []V{readCode(t, "n")}, ""},
		{"code", []V{readCode(t, "add"), I(1), S("x"), l123, m, rec, K("k"), value.Bool(false), value.Float(2)}, `(add 1 "x" [1 2 3] { :a 1 :b "x" } (P 5) :k false 2.0)`},
		{"code", []V{}, "()"},
		{"code-vector", []V{readCode(t, "n:int64"), readCode(t, "m")}, "[n:int64 m]"},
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
		} else if got.String() != c.want {
			t.Errorf("(%s %v) = %s, want %s", c.fn, c.args, got, c.want)
		}
	}
	// What came in is unchanged.
	if l123.String() != "[1 2 3]" || m.String() != `{ :a 1 :b "x" }` || add12.String() != "(add 1 2)" {
		t.Errorf("an argument was changed: %s %s %s", l123, m, add12)
	}
}

func TestCollectionsStringsAndCodeRefusals(t *testing.T) {
	I, S, K := func(n int64) V { return value.Int(n) }, func(s string) V { return value.String(s) }, func(s string) V { return value.Keyword(s) }
	l12 := list(I(1), I(2))
	m := mapOf("a", I(1))
	cases := []struct {
		fn   string
		args []V
		say  string
	}{
		{"len", []V{I(1)}, "no length"},
		{"len", []V{readCode(t, "x")}, "no length"},
		{"empty?", []V{I(1)}, "no length"},
		{"first", []V{list()}, "the list is empty"},
		{"first", []V{S("abc")}, "not a list"},
		{"first", []V{}, "takes 1 argument"},
		{"last", []V{list()}, "the list is empty"},
		{"rest", []V{m}, "not a list"},
		{"nth", []V{l12, I(2)}, "position 2 is outside a list of 2"},
		{"nth", []V{l12, I(-1)}, "outside"},
		{"nth", []V{l12, S("0")}, "not a position"},
		{"append", []V{}, "takes a list"},
		{"append", []V{I(1), I(2)}, "not a list"},
		{"append", []V{readCode(t, "(a)"), all()["add"]}, "cannot be written as code"},
		{"concat", []V{S("a"), I(1)}, "argument 2 is 1 (int64), not a string"},
		{"concat", []V{l12, S("a")}, "argument 2"},
		{"concat", []V{I(1)}, "not a string or a list"},
		{"reverse", []V{S("abc")}, "not a list"},
		{"sort", []V{list(I(1), S("a"))}, "only numbers or only strings"},
		{"sort", []V{list(value.Bool(true), value.Bool(false))}, "only numbers or only strings"},
		{"sort", []V{I(1)}, "not a list"},
		{"range", []V{I(0), I(maxRange + 1)}, "at most"},
		{"range", []V{I(-9223372036854775808), I(9223372036854775807)}, "at most"},
		{"range", []V{I(0), value.Float(2)}, "two whole numbers"},
		{"contains?", []V{I(1), I(1)}, "not a list or a string"},
		{"contains?", []V{S("a"), I(1)}, "not a string"},
		{"get", []V{m, K("b")}, "there is no key :b"},
		{"get", []V{m, I(1)}, "not a key"},
		{"get", []V{l12, K("a")}, "not a map or a record"},
		{"get", []V{m}, "takes a map"},
		{"assoc", []V{m, K("a")}, "in pairs"},
		{"assoc", []V{l12, K("a"), I(1)}, "not a map"},
		{"assoc", []V{m, I(1), I(1)}, "not a key"},
		{"dissoc", []V{m, I(1)}, "not a key"},
		{"keys", []V{l12}, "not a map"},
		{"vals", []V{l12}, "not a map"},
		{"has?", []V{l12, K("a")}, "not a map"},
		{"split", []V{S("abc"), S("")}, "separator is empty"},
		{"split", []V{S("abc"), I(1)}, "not a string"},
		{"join", []V{S("abc"), S(",")}, "not a list"},
		{"join", []V{l12, I(1)}, "not a string"},
		{"upper", []V{I(1)}, "not a string"},
		{"starts-with?", []V{S("a")}, "takes 2 arguments"},
		{"replace", []V{S("a"), S(""), S("b")}, "empty"},
		{"int", []V{S("4.5")}, "not a whole number"},
		{"int", []V{value.Float(1e30)}, "does not fit"},
		{"int", []V{value.Bool(true)}, "not a number or a string"},
		{"float", []V{S("abc")}, "not a number"},
		{"float", []V{S("1e999")}, "not a number"},
		{"float", []V{l12}, "not a number or a string"},
		{"kind", []V{l12}, "not a piece of code"},
		{"symbol", []V{S("two words")}, "not a name"},
		{"symbol", []V{S("5")}, "not a name"},
		{"symbol", []V{S("(a)")}, "not a name"},
		{"symbol", []V{S("")}, "not a name"},
		{"symbol", []V{I(1)}, "not a string"},
		{"symbol", []V{}, "takes a name"},
		{"name", []V{S("x")}, "not a name"},
		{"declared-type", []V{I(1)}, "not a name"},
		{"code", []V{all()["add"]}, "argument 1: <function add> (function) cannot be written as code"},
	}
	fns := All()
	for _, c := range cases {
		got, err := fns[c.fn].Fn(c.args)
		if err == nil {
			t.Errorf("(%s %v) = %s, want an error", c.fn, c.args, got)
		} else if !strings.Contains(err.Error(), c.say) || !strings.HasPrefix(err.Error(), c.fn+": ") {
			t.Errorf("(%s %v): got %q, want it to start with the function's name and say %q", c.fn, c.args, err, c.say)
		}
	}
}

func all() map[string]*value.Builtin { return All() }
