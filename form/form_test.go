package form

import (
	"errors"
	"strings"
	"testing"
)

func read1(t *testing.T, src string) Form {
	t.Helper()
	forms, err := Read("t", src)
	if err != nil {
		t.Fatalf("Read(%q): %v", src, err)
	}
	if len(forms) != 1 {
		t.Fatalf("Read(%q) gave %d forms, want 1", src, len(forms))
	}
	return forms[0]
}

func TestAtoms(t *testing.T) {
	if f, ok := read1(t, "42").(*Int); !ok || f.Value != 42 {
		t.Errorf("42 read as %#v", read1(t, "42"))
	}
	if f, ok := read1(t, "-5").(*Int); !ok || f.Value != -5 {
		t.Errorf("-5 read as %#v", read1(t, "-5"))
	}
	if f, ok := read1(t, "+5").(*Int); !ok || f.Value != 5 {
		t.Errorf("+5 read as %#v", read1(t, "+5"))
	}
	if f, ok := read1(t, "2.5").(*Float); !ok || f.Value != 2.5 {
		t.Errorf("2.5 read as %#v", read1(t, "2.5"))
	}
	if f, ok := read1(t, "-0.5").(*Float); !ok || f.Value != -0.5 {
		t.Errorf("-0.5 read as %#v", read1(t, "-0.5"))
	}
	if f, ok := read1(t, "true").(*Bool); !ok || !f.Value {
		t.Errorf("true read as %#v", read1(t, "true"))
	}
	if f, ok := read1(t, "false").(*Bool); !ok || f.Value {
		t.Errorf("false read as %#v", read1(t, "false"))
	}
	if f, ok := read1(t, `"a\"b\n"`).(*String); !ok || f.Value != "a\"b\n" {
		t.Errorf("string read as %#v", read1(t, `"a\"b\n"`))
	}
}

func TestNames(t *testing.T) {
	cases := []struct {
		src, name, typ string
		keyword        bool
	}{
		{"total", "total", "", false},
		{"get-definition", "get-definition", "", false},
		{"-", "-", "", false},
		{"+", "+", "", false},
		{"<=", "<=", "", false},
		{"!=", "!=", "", false},
		{"a.b.c", "a.b.c", "", false},
		{".balance", ".balance", "", false},
		{"n:int64", "n", "int64", false},
		{"p:Point", "p", "Point", false},
		{"xs:list[string]", "xs", "list[string]", false},
		{"m:map[string,list[int64]]", "m", "map[string,list[int64]]", false},
		{":inputs", "inputs", "", true},
		{":result:int64", "result", "int64", true},
	}
	for _, c := range cases {
		var name string
		var typ *Type
		keyword := false
		switch f := read1(t, c.src).(type) {
		case *Symbol:
			name, typ = f.Name, f.Type
		case *Keyword:
			name, typ, keyword = f.Name, f.Type, true
		default:
			t.Errorf("%s read as %T", c.src, f)
			continue
		}
		if name != c.name || typ.String() != c.typ || keyword != c.keyword {
			t.Errorf("%s read as name %q type %q keyword %v", c.src, name, typ.String(), keyword)
		}
	}
}

// What is read prints back as it was written, apart from spacing.
func TestRoundTrip(t *testing.T) {
	for _, src := range []string{
		`(def x:int64 10)`,
		`(run (add 1 -2))`,
		`(let [a:int64 1 b "two"] (mul a 2.5))`,
		`(def sq:flow (flow { :inputs [n:int64] :graph (mul n n) :outputs [:result:int64 (:graph)] }))`,
		`(type [id:string xs:list[string]] (action rename [to:string] (set .id to)))`,
		`{}`,
		`[]`,
		`()`,
		`[true false "a\"b\\c\n\t\r" 1.0]`,
		"\"caf\u00e9 \xd3 \x00\"",
	} {
		f := read1(t, src)
		if got := f.String(); got != src {
			t.Errorf("printed %s\n   want %s", got, src)
		}
		again := read1(t, f.String())
		if again.String() != f.String() {
			t.Errorf("reading %s a second time gave %s", f, again)
		}
	}
}

func TestLayout(t *testing.T) {
	forms, err := Read("t", "; first\n(a 1) ;; trailing\n\n  (b,\n\t2)\n; end")
	if err != nil {
		t.Fatal(err)
	}
	if len(forms) != 2 || forms[0].String() != "(a 1)" || forms[1].String() != "(b 2)" {
		t.Fatalf("got %v", forms)
	}
	if p := forms[1].Pos(); p.Line != 4 || p.Col != 3 || p.File != "t" {
		t.Errorf("second form is at %v, want t:4:3", p)
	}
	inner := forms[1].(*List).Items[1]
	if p := inner.Pos(); p.Line != 5 || p.Col != 2 {
		t.Errorf("2 is at %v, want 5:2", p)
	}
	if forms, err := Read("t", "  \n ; nothing\n"); err != nil || len(forms) != 0 {
		t.Errorf("an empty file gave %v, %v", forms, err)
	}
}

func TestReadErrors(t *testing.T) {
	cases := []struct{ src, at, say string }{
		{"(add 1 2", "t:1:1", "never closed"},
		{"(add 1 2))", "t:1:10", "unexpected"},
		{"(add [1 2)", "t:1:10", "needs"},
		{"\n\n  }", "t:3:3", "unexpected"},
		{`"abc`, "t:1:1", "never closed"},
		{`"a\qb"`, "t:1:1", "escape"},
		{"(run (@ 1))", "t:1:7", "not a name"},
		{"1abc", "t:1:1", "not a number"},
		{"1.2.3", "t:1:1", "not a number"},
		{"a:", "t:1:1", "not a type"},
		{":", "t:1:1", "not a name"},
		{"a:b:c", "t:1:1", "not a type"},
		{"x:list[", "t:1:7", "never closed"},
		{"x:list[]", "t:1:7", "empty"},
		{"x:list[1]", "t:1:8", "not a type"},
	}
	for _, c := range cases {
		_, err := Read("t", c.src)
		if err == nil {
			t.Errorf("Read(%q) gave no error", c.src)
			continue
		}
		var fe *Error
		if !errors.As(err, &fe) {
			t.Errorf("Read(%q) gave a %T, want *form.Error", c.src, err)
			continue
		}
		if fe.Pos.String() != c.at || !strings.Contains(fe.Msg, c.say) {
			t.Errorf("Read(%q) gave %q, want it at %s saying %q", c.src, err, c.at, c.say)
		}
	}
}

func TestErrorText(t *testing.T) {
	if got := Errorf(Pos{File: "a.cru", Line: 3, Col: 7}, "bad %s", "thing").Error(); got != "a.cru:3:7: bad thing" {
		t.Errorf("got %q", got)
	}
	if got := Errorf(Pos{}, "bad").Error(); got != "bad" {
		t.Errorf("got %q", got)
	}
}

// FuzzRead checks that no text makes the reader panic, and that what it
// accepts prints back to something it reads the same way.
func FuzzRead(f *testing.F) {
	for _, s := range []string{`(module m) (run (add 1 2))`, `{ :a [1 "x" 2.5] }`, `(a:b[c,d] .e)`, `"\`, `((([[[{{{`, "x:list[", ";\n", ":a:b"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		forms, err := Read("fuzz", src)
		if err != nil {
			return
		}
		for _, form := range forms {
			again, err := Read("fuzz", form.String())
			if err != nil || len(again) != 1 || again[0].String() != form.String() {
				t.Fatalf("%q printed as %q, which reads back as %v (%v)", src, form.String(), again, err)
			}
		}
	})
}
