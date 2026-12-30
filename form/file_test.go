package form

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `; A bank account.
(module bank)   ; the module

; Opening balance.
(def opening:float64 100.0)

(def fee:function
  ; charged monthly
  (fn float64 [b:float64]
    (sub b 1.50)))   ; one fifty

(run (fee opening))
`

func mustFile(t *testing.T, src string) *File {
	t.Helper()
	f, err := ReadFile("t", src)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// sources are every Crucible text in the repository: the examples and the
// programs of the guide.
func sources(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{"sample": sample}
	files, _ := filepath.Glob("../examples/*.cru")
	if len(files) == 0 {
		t.Fatal("no examples")
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out[f] = string(b)
	}
	guide, err := os.ReadFile("../docs/language-guide.md")
	if err != nil {
		t.Fatal(err)
	}
	for i, block := range strings.Split(string(guide), "```lisp\n")[1:] {
		out["guide "+string(rune('a'+i%26))+string(rune('a'+i/26))] = strings.SplitN(block, "```", 2)[0]
	}
	return out
}

func TestFileGivesTheTextBack(t *testing.T) {
	for name, src := range sources(t) {
		f := mustFile(t, src)
		if f.String() != src {
			t.Errorf("%s: the text changed", name)
		}
		plain, err := Read("t", src)
		if err != nil || len(plain) != len(f.Forms) {
			t.Fatalf("%s: Read gives %d forms, ReadFile %d (%v)", name, len(plain), len(f.Forms), err)
		}
		for i := range plain {
			if plain[i].String() != f.Forms[i].String() {
				t.Errorf("%s: form %d differs", name, i)
			}
		}
	}
}

func TestSpansTextAndComments(t *testing.T) {
	f := mustFile(t, sample)
	if len(f.Comments) != 5 {
		t.Errorf("%d comments", len(f.Comments))
	}
	if got := f.Src[f.Comments[1].Start:f.Comments[1].End]; got != "; the module" {
		t.Errorf("second comment: %q", got)
	}
	def := f.Form(1)
	if got := f.Text(def); got != "(def opening:float64 100.0)" {
		t.Errorf("text: %q", got)
	}
	// An atom's text is what was written, not how it would be printed.
	amount := f.Form(2, 2, 3, 2)
	if got := f.Text(amount); got != "1.50" {
		t.Errorf("the amount is %q", got)
	}
	if f.Form(9) != nil || f.Form(1, 7) != nil || f.Form(1, 0, 0) != nil {
		t.Error("a place that is not there gave a form")
	}
	if _, ok := f.Span(&Int{}); ok {
		t.Error("a form of another file has a span")
	}
	if f.Text(&Int{}) != "" {
		t.Error("a form of another file has text")
	}
}

func TestPathAndAt(t *testing.T) {
	f := mustFile(t, sample)
	amount := f.Form(2, 2, 3, 2)
	path, ok := f.Path(amount)
	if !ok || len(path) != 4 || path[0] != 2 || path[3] != 2 {
		t.Errorf("path %v", path)
	}
	if _, ok := f.Path(&Int{}); ok {
		t.Error("a path for a form of another file")
	}
	if got := f.At(10, 12); got != amount {
		t.Errorf("at 10:12 is %v", got)
	}
	if got := f.At(10, 6); f.Text(got) != "sub" {
		t.Errorf("at 10:6 is %v", got)
	}
	// On the bracket itself it is the list.
	if got := f.At(10, 5); f.Text(got) != "(sub b 1.50)" {
		t.Errorf("at 10:5 is %v", got)
	}
	for _, at := range [][2]int{{1, 3}, {3, 1}, {99, 1}, {2, 200}} {
		if got := f.At(at[0], at[1]); got != nil {
			t.Errorf("at %v is %v, where no form is", at, got)
		}
	}
}

func TestReplaceChangesOnlyItsForm(t *testing.T) {
	f := mustFile(t, sample)
	out, err := f.Replace(f.Form(2, 2, 3), "(mul b 0.99)")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(sample, "(sub b 1.50)", "(mul b 0.99)", 1)
	if out.String() != want {
		t.Errorf("got\n%s", out)
	}
	// The same place finds the new form in the new file.
	if got := out.Text(out.Form(2, 2, 3)); got != "(mul b 0.99)" {
		t.Errorf("the new form is %q", got)
	}
	if f.String() != sample {
		t.Error("the first file changed")
	}
	for text, say := range map[string]string{
		"(mul b":  "cannot be read",
		"1 2":     "2 forms",
		"":        "0 forms",
		"(a) ; c": "",
	} {
		_, err := f.Replace(f.Form(1), text)
		if say == "" && err != nil || say != "" && (err == nil || !strings.Contains(err.Error(), say)) {
			t.Errorf("replace with %q: %v", text, err)
		}
	}
	if _, err := f.Replace(&Int{}, "1"); err == nil {
		t.Error("replaced a form of another file")
	}
}

func TestInsert(t *testing.T) {
	f := mustFile(t, sample)
	// After a form with lines of its own: a new line, after its comment.
	out, err := f.InsertAfter(f.Form(0), "(def rate:float64 0.05)")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "(module bank)   ; the module\n(def rate:float64 0.05)\n\n; Opening balance.") {
		t.Errorf("got\n%s", out)
	}
	// Inside a line: after a space.
	out, err = f.InsertAfter(f.Form(2, 2, 3, 2), "2")
	if err != nil || !strings.Contains(out.String(), "(sub b 1.50 2)))   ; one fifty") {
		t.Errorf("got %v\n%s", err, out)
	}
	out, err = f.InsertBefore(f.Form(2, 2, 3, 1), "a")
	if err != nil || !strings.Contains(out.String(), "(sub a b 1.50)") {
		t.Errorf("got %v\n%s", err, out)
	}
	// Before an indented form: its own line, the same indentation.
	out, err = f.InsertBefore(f.Form(2, 2), "(note)")
	if err != nil || !strings.Contains(out.String(), "  ; charged monthly\n  (note)\n  (fn float64 [b:float64]") {
		t.Errorf("got %v\n%s", err, out)
	}
	// After the last form of a text with no line break at its end.
	last := mustFile(t, "(a)\n(b) ; note")
	out, err = last.InsertAfter(last.Form(1), "(c)")
	if err != nil || out.String() != "(a)\n(b) ; note\n(c)" {
		t.Errorf("got %v %q", err, out)
	}
	if _, err := f.InsertAfter(f.Form(0), "(a"); err == nil {
		t.Error("inserted code that cannot be read")
	}
	if _, err := f.InsertBefore(&Int{}, "1"); err == nil {
		t.Error("inserted before a form of another file")
	}
}

func TestRemove(t *testing.T) {
	f := mustFile(t, sample)
	// A definition goes with the comment above it.
	out, err := f.Remove(f.Form(1))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "Opening balance") || strings.Contains(out.String(), "opening:float64") {
		t.Errorf("got\n%s", out)
	}
	if !strings.Contains(out.String(), "; the module\n\n\n(def fee:function") {
		t.Errorf("the lines around it changed:\n%s", out)
	}
	// An argument goes with the space before it.
	out, err = f.Remove(f.Form(2, 2, 3, 2))
	if err != nil || !strings.Contains(out.String(), "(sub b)))   ; one fifty") {
		t.Errorf("got %v\n%s", err, out)
	}
	// The first of a list goes with the space after it.
	out, err = f.Remove(f.Form(2, 2, 3, 0))
	if err != nil || !strings.Contains(out.String(), "(b 1.50)") {
		t.Errorf("got %v\n%s", err, out)
	}
	// The last line of a text.
	last := mustFile(t, "(a)\n; about b\n(b)")
	out, err = last.Remove(last.Form(1))
	if err != nil || out.String() != "(a)" {
		t.Errorf("got %v %q", err, out)
	}
	if _, err := f.Remove(&Int{}); err == nil {
		t.Error("removed a form of another file")
	}
}

func TestFormatKeepsMeaningAndIsStable(t *testing.T) {
	for name, src := range sources(t) {
		out, err := Format("t", src)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		again, err := Format("t", out)
		if err != nil || again != out {
			t.Errorf("%s: formatting twice differs (%v):\n%s\n---\n%s", name, err, out, again)
		}
		checkSame(t, name, src, out)
		for i, line := range strings.Split(out, "\n") {
			if strings.TrimRight(line, " ") != line {
				t.Errorf("%s: line %d ends in a space", name, i+1)
			}
		}
	}
}

// checkSame fails when two texts differ in more than layout: the forms and
// the comments must be the same, in the same order.
func checkSame(t *testing.T, name, a, b string) {
	t.Helper()
	fa, err := ReadFile("t", a)
	if err != nil {
		t.Fatal(err)
	}
	fb, err := ReadFile("t", b)
	if err != nil {
		t.Errorf("%s: the formatted text cannot be read: %v\n%s", name, err, b)
		return
	}
	if len(fa.Forms) != len(fb.Forms) {
		t.Errorf("%s: %d forms became %d", name, len(fa.Forms), len(fb.Forms))
		return
	}
	for i := range fa.Forms {
		if fa.Forms[i].String() != fb.Forms[i].String() {
			t.Errorf("%s: form %d changed:\n%s\n%s", name, i, fa.Forms[i], fb.Forms[i])
		}
	}
	if len(fa.Comments) != len(fb.Comments) {
		t.Errorf("%s: %d comments became %d\n%s", name, len(fa.Comments), len(fb.Comments), b)
		return
	}
	for i := range fa.Comments {
		ca := strings.TrimRight(a[fa.Comments[i].Start:fa.Comments[i].End], " \t\r")
		cb := b[fb.Comments[i].Start:fb.Comments[i].End]
		if ca != cb {
			t.Errorf("%s: comment %d changed: %q, %q", name, i, ca, cb)
		}
	}
}

func TestFormatLayout(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"spaces", "(add   1,2 )", "(add 1 2)\n"},
		{"nothing", "  \n\n", ""},
		{"blank lines, one kept", "(a)\n\n\n\n(b)\n(c)", "(a)\n\n(b)\n(c)\n"},
		{"a comment on its form's line", "(a)   ; note\n(b)", "(a)  ; note\n(b)\n"},
		{"a comment on its own line", "(a)\n  ; note\n(b)", "(a)\n; note\n(b)\n"},
		{"a comment at the end", "(a)\n; bye", "(a)\n; bye\n"},
		{"only a comment", "; hello", "; hello\n"},
		{"numbers as written", "(add 1.50 +2 1e3)", "(add 1.50 +2 1e3)\n"},
		{"a long call breaks after its first argument",
			"(def total:int64 (add (mul first-number second-number) (mul third-number fourth-number) (mul fifth-number sixth-number)))",
			"(def total:int64\n  (add (mul first-number second-number)\n    (mul third-number fourth-number)\n    (mul fifth-number sixth-number)))\n"},
		{"a comment inside breaks the form", "(add 1 ; one\n 2)", "(add 1  ; one\n  2)\n"},
		{"a map's values in a column", "(def c:map { :name \"a long enough name to push this line over the limit of one hundred\" :n 1 :longer-key [1 2 3] })",
			"(def c:map\n  { :name       \"a long enough name to push this line over the limit of one hundred\"\n    :n          1\n    :longer-key [1 2 3] })\n"},
		{"let binds one name a line", "(run (let [alpha:int64 (add 1000000 2000000 3000000) beta:int64 (mul alpha alpha alpha alpha) gamma:int64 5] (add alpha beta gamma)))",
			"(run (let [alpha:int64 (add 1000000 2000000 3000000)\n           beta:int64 (mul alpha alpha alpha alpha)\n           gamma:int64 5]\n       (add alpha beta gamma)))\n"},
		{"a comment before a closing bracket", "(a\n  1\n  ; last\n)", "(a 1\n  ; last\n)\n"},
	}
	for _, c := range cases {
		got, err := Format("t", c.src)
		if err != nil || got != c.want {
			t.Errorf("%s: %v\n got  %q\n want %q", c.name, err, got, c.want)
		}
		if again, _ := Format("t", got); again != got {
			t.Errorf("%s: not stable:\n%q\n%q", c.name, got, again)
		}
	}
	if _, err := Format("t", "(a"); err == nil {
		t.Error("formatted text that cannot be read")
	}
}

func FuzzFile(f *testing.F) {
	for _, s := range []string{sample, "(a ; c\n b)", "{ :a 1 ; x\n :b }", "[1 2\n\n 3]", "(let [a 1 b] c)", "((a) b)", "; c\n\n; d\n(a)", "(fn list [int64] [l:list[int64]] l)"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		file, err := ReadFile("t", src)
		if err != nil {
			return
		}
		if file.String() != src {
			t.Fatal("the text changed")
		}
		out, err := Format("t", src)
		if err != nil {
			t.Fatalf("format: %v", err)
		}
		checkSame(t, "fuzz", src, out)
		again, err := Format("t", out)
		if err != nil || again != out {
			t.Fatalf("not stable (%v):\n%q\n%q", err, out, again)
		}
		// Every form can be found again by its place, and replaced by itself.
		if len(file.Forms) > 0 {
			first := file.Forms[0]
			if p, ok := file.Path(first); !ok || file.Form(p...) != first {
				t.Fatal("path")
			}
			same, err := file.Replace(first, file.Text(first))
			if err != nil || same.String() != src {
				t.Fatalf("replace by itself: %v", err)
			}
		}
	})
}
