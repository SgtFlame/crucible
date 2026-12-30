package value

import (
	"strings"
	"testing"
)

func TestParseDoc(t *testing.T) {
	d, err := ParseDoc("get", "map:map key:any [fallback:any] -> any | The value under a key.")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Params) != 3 || !d.Params[2].Optional || d.Params[0].Optional || d.Result != "any" || d.More {
		t.Errorf("%+v", d)
	}
	if got := d.Signature(); got != "(get map:map key:any [fallback:any]) -> any" {
		t.Errorf("signature %q", got)
	}
	d, err = ParseDoc("str", "part:any ... -> string | The parts as one string.")
	if err != nil || !d.More || d.Signature() != "(str part:any ...) -> string" {
		t.Errorf("%+v, %v", d, err)
	}
	d, err = ParseDoc("now", "-> int64 | The time.")
	if err != nil || len(d.Params) != 0 || d.Signature() != "(now) -> int64" {
		t.Errorf("%+v, %v", d, err)
	}
	for text, say := range map[string]string{
		"a:int64 -> int64":           "no summary",
		"a:int64 | Does a thing.":    "no result",
		"a -> int64 | Does a thing.": "has no type",
	} {
		if _, err := ParseDoc("f", text); err == nil || !strings.Contains(err.Error(), say) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestDocMap(t *testing.T) {
	d, _ := ParseDoc("add", "a:number b:number -> number | Adds two numbers.")
	d.Aliases = []string{"+"}
	want := `{ :name "add" :aliases ["+"] :summary "Adds two numbers." :params [{ :name "a" :type "number" :optional false } { :name "b" :type "number" :optional false }] :more false :result "number" :signature "(add a:number b:number) -> number" }`
	if got := d.Map().String(); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
