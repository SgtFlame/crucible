package value

import (
	"fmt"
	"strings"
)

// Doc describes a function for a person, an editor or a model: what it
// does, what it takes and what it gives.
type Doc struct {
	Name    string
	Aliases []string   // other names of the same function, such as + for add
	Summary string     // one sentence
	Params  []DocParam // in order
	More    bool       // the last parameter may be given any number of times
	Result  string     // the type of what it gives
}

// DocParam is one parameter of a described function.
type DocParam struct {
	Name     string
	Type     string
	Optional bool
}

// Signature shows a described function as it is called:
// (nth list:list index:int64) -> any.
func (d Doc) Signature() string {
	var sb strings.Builder
	sb.WriteString("(" + d.Name)
	for i, p := range d.Params {
		s := p.Name + ":" + p.Type
		if p.Optional {
			s = "[" + s + "]"
		}
		if d.More && i == len(d.Params)-1 {
			s += " ..."
		}
		sb.WriteString(" " + s)
	}
	sb.WriteString(") -> " + d.Result)
	return sb.String()
}

// ParseDoc reads the short form descriptions are written in:
//
//	"list:list index:int64 -> any | The item at index, counting from 0."
//
// A parameter in [ ] is optional, and ... after the last means it repeats.
func ParseDoc(name, text string) (Doc, error) {
	d := Doc{Name: name}
	sig, summary, ok := strings.Cut(text, " | ")
	if !ok {
		return d, fmt.Errorf("%s: no summary after ' | '", name)
	}
	d.Summary = summary
	params, result, ok := strings.Cut(sig, "->")
	if !ok {
		return d, fmt.Errorf("%s: no result after '->'", name)
	}
	d.Result = strings.TrimSpace(result)
	for _, f := range strings.Fields(params) {
		if f == "..." {
			d.More = true
			continue
		}
		p := DocParam{}
		if strings.HasPrefix(f, "[") && strings.HasSuffix(f, "]") {
			p.Optional = true
			f = f[1 : len(f)-1]
		}
		if p.Name, p.Type, ok = strings.Cut(f, ":"); !ok {
			return d, fmt.Errorf("%s: the parameter %s has no type", name, f)
		}
		d.Params = append(d.Params, p)
	}
	return d, nil
}

// Map gives the description as a Crucible map, for (describe f).
func (d Doc) Map() *Map {
	m := NewMap()
	m.Set("name", String(d.Name))
	aliases := &List{}
	for _, a := range d.Aliases {
		aliases.Items = append(aliases.Items, String(a))
	}
	m.Set("aliases", aliases)
	m.Set("summary", String(d.Summary))
	params := &List{}
	for _, p := range d.Params {
		pm := NewMap()
		pm.Set("name", String(p.Name))
		pm.Set("type", String(p.Type))
		pm.Set("optional", Bool(p.Optional))
		params.Items = append(params.Items, pm)
	}
	m.Set("params", params)
	m.Set("more", Bool(d.More))
	m.Set("result", String(d.Result))
	m.Set("signature", String(d.Signature()))
	return m
}
