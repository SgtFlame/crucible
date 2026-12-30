package value

import (
	"testing"

	"github.com/SgtFlame/crucible/form"
)

func TestPrinting(t *testing.T) {
	m := NewMap()
	m.Set("a", Int(1))
	m.Set("b", String("two"))
	rec := &Record{TypeName: "Point", Fields: []Field{{Name: "x"}, {Name: "y"}}, Values: []Value{Int(1), Float(2.5)}}
	code, _ := form.Read("t", "(def x:int64 10)")
	cases := []struct {
		v              Value
		typ, str, repr string
	}{
		{Int(-3), "int64", "-3", "-3"},
		{Float(4), "float64", "4.000000", "4.000000"},
		{String("hi"), "string", "hi", `"hi"`},
		{Bool(true), "bool", "true", "true"},
		{Nil{}, "nil", "nil", "nil"},
		{&List{Items: []Value{Int(1), String("x")}}, "list", `[1 "x"]`, `[1 "x"]`},
		{&List{}, "list", "[]", "[]"},
		{m, "map", `{ :a 1 :b "two" }`, `{ :a 1 :b "two" }`},
		{NewMap(), "map", "{}", "{}"},
		{rec, "Point", "(Point 1 2.500000)", "(Point 1 2.500000)"},
		{Code{Form: code[0]}, "form", "(def x:int64 10)", "(def x:int64 10)"},
		{&Builtin{Name: "add"}, "function", "<function add>", "<function add>"},
	}
	for _, c := range cases {
		if c.v.Type() != c.typ || c.v.String() != c.str || Repr(c.v) != c.repr {
			t.Errorf("%#v: type %q, string %q, repr %q", c.v, c.v.Type(), c.v.String(), Repr(c.v))
		}
	}
}

func TestMapKeepsOrder(t *testing.T) {
	m := NewMap()
	for _, k := range []string{"z", "a", "m"} {
		m.Set(k, Int(1))
	}
	m.Set("a", Int(2)) // replacing keeps the key's place
	if got := m.String(); got != "{ :z 1 :a 2 :m 1 }" {
		t.Errorf("got %s", got)
	}
	if v, ok := m.Get("a"); !ok || v != Int(2) {
		t.Errorf("Get(a) = %v, %v", v, ok)
	}
	if _, ok := m.Get("nope"); ok {
		t.Error("Get(nope) found something")
	}
}

func TestRecordWith(t *testing.T) {
	a := &Record{TypeName: "P", Fields: []Field{{Name: "x"}, {Name: "y"}}, Values: []Value{Int(1), Int(2)}}
	b, ok := a.With("y", Int(9))
	if !ok || b.String() != "(P 1 9)" {
		t.Fatalf("With gave %v, %v", b, ok)
	}
	if a.String() != "(P 1 2)" {
		t.Errorf("the original changed to %s", a)
	}
	if _, ok := a.With("z", Int(0)); ok {
		t.Error("With accepted a member the record does not have")
	}
	if v, ok := a.Get("x"); !ok || v != Int(1) {
		t.Errorf("Get(x) = %v, %v", v, ok)
	}
	if _, ok := a.Get("z"); ok {
		t.Error("Get(z) found something")
	}
}

func TestEqual(t *testing.T) {
	m1, m2, m3 := NewMap(), NewMap(), NewMap()
	m1.Set("a", Int(1))
	m1.Set("b", Int(2))
	m2.Set("b", Int(2))
	m2.Set("a", Int(1))
	m3.Set("a", Int(1))
	p := func(x int64) *Record {
		return &Record{TypeName: "P", Fields: []Field{{Name: "x"}}, Values: []Value{Int(x)}}
	}
	q := &Record{TypeName: "Q", Fields: []Field{{Name: "x"}}, Values: []Value{Int(1)}}
	cases := []struct {
		a, b Value
		want bool
	}{
		{Int(1), Int(1), true},
		{Int(1), Int(2), false},
		{Int(1), Float(1), true},
		{Float(1.5), Int(1), false},
		{Int(1), String("1"), false},
		{String("a"), String("a"), true},
		{Bool(true), Bool(false), false},
		{Nil{}, Nil{}, true},
		{Nil{}, Int(0), false},
		{&List{Items: []Value{Int(1)}}, &List{Items: []Value{Int(1)}}, true},
		{&List{Items: []Value{Int(1)}}, &List{Items: []Value{Int(2)}}, false},
		{&List{Items: []Value{Int(1)}}, &List{}, false},
		{m1, m2, true}, // order does not matter for equality
		{m1, m3, false},
		{p(1), p(1), true},
		{p(1), p(2), false},
		{p(1), q, false},
	}
	for _, c := range cases {
		if got := Equal(c.a, c.b); got != c.want {
			t.Errorf("Equal(%s, %s) = %v", Repr(c.a), Repr(c.b), got)
		}
		if got := Equal(c.b, c.a); got != c.want {
			t.Errorf("Equal(%s, %s) = %v", Repr(c.b), Repr(c.a), got)
		}
	}
}

// A value written as code and read back is the same value, and code keeps
// its shape.
func TestFormRoundTrip(t *testing.T) {
	for _, src := range []string{`1`, `-2.5`, `"a\"b"`, `true`, `:key`, `name`, `n:int64`, `:r:int64`, `(add 1 [2 x] { :k "v" })`, `[]`, `{}`} {
		forms, err := form.Read("t", src)
		if err != nil {
			t.Fatal(err)
		}
		v := FromForm(forms[0])
		back, err := ToForm(v)
		if err != nil || back.String() != src {
			t.Errorf("%s came back as %v, %v", src, back, err)
		}
	}
	// Plain values come out of code as themselves, names and lists as code.
	kinds := map[string]string{`1`: "int64", `2.5`: "float64", `"s"`: "string", `false`: "bool", `:k`: "keyword",
		`x`: "form", `(a)`: "form", `[a]`: "form", `{ :a 1 }`: "form", `:k:int64`: "form"}
	for src, want := range kinds {
		forms, _ := form.Read("t", src)
		if got := FromForm(forms[0]).Type(); got != want {
			t.Errorf("%s is a %s, want %s", src, got, want)
		}
	}
}

func TestToForm(t *testing.T) {
	m := NewMap()
	m.Set("a", Int(1))
	m.Set("b", &List{Items: []Value{String("x"), Keyword("k")}})
	rec := &Record{TypeName: "P", Fields: []Field{{Name: "x"}, {Name: "m"}}, Values: []Value{Float(2), m}}
	f, err := ToForm(rec)
	if err != nil || f.String() != `(P 2.0 { :a 1 :b ["x" :k] })` {
		t.Errorf("got %v, %v", f, err)
	}
	for _, v := range []Value{&Builtin{Name: "add"}, Nil{}, &List{Items: []Value{Nil{}}}, rec2(Nil{})} {
		if f, err := ToForm(v); err == nil {
			t.Errorf("%s was written as %s, want an error", Repr(v), f)
		}
	}
	m.Set("bad", Nil{})
	if _, err := ToForm(m); err == nil {
		t.Error("a map holding nil was written as code")
	}
}

func rec2(v Value) *Record {
	return &Record{TypeName: "Q", Fields: []Field{{Name: "x"}}, Values: []Value{v}}
}

func TestKeyword(t *testing.T) {
	k := Keyword("name")
	if k.Type() != "keyword" || k.String() != ":name" || Repr(k) != ":name" {
		t.Errorf("got %s %s", k.Type(), k)
	}
	if !Equal(k, Keyword("name")) || Equal(k, String("name")) || Equal(k, Keyword("other")) {
		t.Error("keyword equality is wrong")
	}
}
