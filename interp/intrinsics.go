package interp

import (
	"sort"
	"strings"

	"github.com/SgtFlame/crucible/ast"
	"github.com/SgtFlame/crucible/builtins"
	"github.com/SgtFlame/crucible/form"
	"github.com/SgtFlame/crucible/value"
)

type intrinsicFn = func(in *Interp, pos form.Pos, args []value.Value) (value.Value, error)

// intrinsics are the built-ins that need the interpreter: to call a function
// they were handed, or to read what the program has defined.
var intrinsics map[string]intrinsicFn

func init() {
	intrinsics = map[string]intrinsicFn{
		"map":              mapOver,
		"filter":           filter,
		"reduce":           reduce,
		"apply":            applyTo,
		"get-definition":   getDefinition,
		"list-definitions": listDefinitions,
		"eval":             evalCode,
		"check":            checkContract,
		"choose":           chooseCandidate,
		"describe":         describe,
	}
}

// intrinsicDocs describes the functions above, in the short form
// value.ParseDoc reads.
var intrinsicDocs = map[string]string{
	"map":              "f:function list:list -> list | The list of f applied to each item.",
	"filter":           "f:function list:list -> list | The items for which f gives true.",
	"reduce":           "f:function start:any list:list -> any | One value from a list: f is given the result so far and each item in turn.",
	"apply":            "f:function arguments:list -> any | Calls f with the items of a list as its arguments.",
	"get-definition":   "name:any -> form | The code of a definition, by its name as a string or as quoted code.",
	"list-definitions": "-> list | The names the program has defined, in order.",
	"eval":             "code:form -> any | Runs a piece of code. It sees the program's definitions, and not the names around the call.",
	"check":            "contract:contract candidate:function -> map | Tries a function or a flow against a contract and reports what passed and what failed.",
	"choose":           "contract:contract candidates:list -> map | Checks each candidate and picks the passing one that is best by the contract's objective.",
	"describe":         "of:any -> map | What a function, a flow, a type or a contract takes and gives. A string names a definition or a built-in.",
}

// Docs lists a description of every function a program starts with,
// built-in or not, sorted by name. An operator such as + is listed under
// its word, add, with the operator among its other names.
func Docs() []value.Doc {
	var out []value.Doc
	seen := map[string]bool{}
	for _, b := range builtins.All() {
		if !seen[b.Name] {
			seen[b.Name] = true
			out = append(out, b.Doc)
		}
	}
	for name := range intrinsics {
		out = append(out, intrinsicDoc(name))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func intrinsicDoc(name string) value.Doc {
	d, err := value.ParseDoc(name, intrinsicDocs[name])
	if err != nil {
		panic(err) // a mistake in intrinsicDocs, caught by any test
	}
	return d
}

func typeName(t *form.Type) string {
	if t == nil {
		return "any"
	}
	return t.String()
}

func paramDocs(ps []ast.Param) []value.DocParam {
	out := make([]value.DocParam, len(ps))
	for i, p := range ps {
		out[i] = value.DocParam{Name: p.Name, Type: typeName(p.Type)}
	}
	return out
}

// docOf describes anything that can be called, and a contract.
func (in *Interp) docOf(v value.Value) (value.Doc, bool) {
	switch f := v.(type) {
	case *value.Builtin:
		return f.Doc, true
	case *intrinsic:
		return intrinsicDoc(f.name), true
	case *Closure:
		return value.Doc{Name: f.callName(), Summary: "A function of the program.", Params: paramDocs(f.fn.Params), Result: typeName(f.fn.Return)}, true
	case *Flow:
		outs := make([]string, len(f.decl.Outputs))
		for i, o := range f.decl.Outputs {
			outs[i] = ":" + o.Name + ":" + typeName(o.Type)
		}
		return value.Doc{Name: f.callName(), Summary: "A flow of the program. It is called with one map of its inputs and gives a map of its outputs: " + strings.Join(outs, " ") + ".", Params: paramDocs(f.decl.Inputs), Result: "map"}, true
	case *TypeDef:
		ps := make([]value.DocParam, len(f.fields))
		for i, fd := range f.fields {
			ps[i] = value.DocParam{Name: fd.Name, Type: typeName(fd.Type)}
		}
		return value.Doc{Name: f.name, Summary: "A type of the program. Calling it makes a record.", Params: ps, Result: f.name}, true
	case *boundAction:
		return value.Doc{Name: f.callName(), Summary: "An action of the type " + f.td.name + ". It gives back a new record.", Params: paramDocs(f.action.Params), Result: f.td.name}, true
	case *Contract:
		return value.Doc{Name: f.name, Summary: "A contract of the program: what a function must take and give to meet it.", Params: paramDocs(f.decl.Inputs), Result: typeName(f.decl.Output.Type)}, true
	}
	return value.Doc{}, false
}

// describe is (describe f): a map of what f takes and gives.
func describe(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	if err := arity(pos, "describe", 1, len(args)); err != nil {
		return nil, err
	}
	v := args[0]
	if s, ok := v.(value.String); ok {
		found, ok := in.globals.Get(string(s))
		if !ok {
			return nil, form.Errorf(pos, "describe: %s is not defined", string(s))
		}
		v = found
	}
	d, ok := in.docOf(v)
	if !ok {
		return nil, form.Errorf(pos, "describe takes something that can be called, a contract or a name, and was given %s (%s)", value.Repr(v), v.Type())
	}
	return d.Map(), nil
}

func items(pos form.Pos, what string, v value.Value) ([]value.Value, error) {
	switch l := v.(type) {
	case *value.List:
		return l.Items, nil
	case value.Code:
		var forms []form.Form
		switch f := l.Form.(type) {
		case *form.List:
			forms = f.Items
		case *form.Vector:
			forms = f.Items
		default:
			return nil, form.Errorf(pos, "%s takes a list, and was given %s (%s)", what, value.Repr(v), v.Type())
		}
		out := make([]value.Value, len(forms))
		for i, f := range forms {
			out[i] = value.FromForm(f)
		}
		return out, nil
	}
	return nil, form.Errorf(pos, "%s takes a list, and was given %s (%s)", what, value.Repr(v), v.Type())
}

// mapOver is (map f list): the list of f applied to each item.
func mapOver(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	if err := arity(pos, "map", 2, len(args)); err != nil {
		return nil, err
	}
	list, err := items(pos, "map", args[1])
	if err != nil {
		return nil, err
	}
	out := &value.List{Items: make([]value.Value, len(list))}
	for i, it := range list {
		if out.Items[i], err = in.apply(pos, args[0], []value.Value{it}); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// filter is (filter f list): the items for which f gives true.
func filter(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	if err := arity(pos, "filter", 2, len(args)); err != nil {
		return nil, err
	}
	list, err := items(pos, "filter", args[1])
	if err != nil {
		return nil, err
	}
	out := &value.List{}
	for _, it := range list {
		keep, err := in.apply(pos, args[0], []value.Value{it})
		if err != nil {
			return nil, err
		}
		b, ok := keep.(value.Bool)
		if !ok {
			return nil, form.Errorf(pos, "filter's function gave %s (%s), not true or false", value.Repr(keep), keep.Type())
		}
		if b {
			out.Items = append(out.Items, it)
		}
	}
	return out, nil
}

// reduce is (reduce f start list): f applied to the running result and each
// item in turn.
func reduce(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	if err := arity(pos, "reduce", 3, len(args)); err != nil {
		return nil, err
	}
	list, err := items(pos, "reduce", args[2])
	if err != nil {
		return nil, err
	}
	acc := args[1]
	for _, it := range list {
		if acc, err = in.apply(pos, args[0], []value.Value{acc, it}); err != nil {
			return nil, err
		}
	}
	return acc, nil
}

// applyTo is (apply f list): f called with the items as its arguments.
func applyTo(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	if err := arity(pos, "apply", 2, len(args)); err != nil {
		return nil, err
	}
	list, err := items(pos, "apply", args[1])
	if err != nil {
		return nil, err
	}
	return in.apply(pos, args[0], list)
}

// getDefinition returns the source of a definition, as code. The name is
// given as a string or as a quoted name.
func getDefinition(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	if err := arity(pos, "get-definition", 1, len(args)); err != nil {
		return nil, err
	}
	var name string
	switch a := args[0].(type) {
	case value.String:
		name = string(a)
	case value.Code:
		s, ok := a.Form.(*form.Symbol)
		if !ok {
			return nil, form.Errorf(pos, `get-definition takes a name: (get-definition "total")`)
		}
		name = s.Name
	default:
		return nil, form.Errorf(pos, `get-definition takes a name: (get-definition "total")`)
	}
	src, ok := in.sources[name]
	if !ok {
		return nil, form.Errorf(pos, "get-definition: %s is not defined", name)
	}
	return value.Code{Form: src}, nil
}

// listDefinitions returns the names the program has defined, in order of
// the alphabet.
func listDefinitions(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	if err := arity(pos, "list-definitions", 0, len(args)); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(in.sources))
	for name := range in.sources {
		names = append(names, name)
	}
	sort.Strings(names)
	out := &value.List{}
	for _, name := range names {
		out.Items = append(out.Items, value.String(name))
	}
	return out, nil
}

// evalCode is (eval code): the value of a piece of code as an expression.
// It sees the program's definitions and nothing local, and it cannot define
// anything: changing a program is the work of a transaction.
func evalCode(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	if err := arity(pos, "eval", 1, len(args)); err != nil {
		return nil, err
	}
	f, err := value.ToForm(args[0])
	if err != nil {
		return nil, form.Errorf(pos, "eval: %v", err)
	}
	e, err := ast.Expression(f)
	if err != nil {
		return nil, built(pos, err)
	}
	c := &checker{in: in, types: map[string]bool{}}
	top := &scope{names: map[string]bool{}}
	for name := range in.globals.vars {
		top.names[name] = true
	}
	for name := range in.types {
		c.types[name] = true
	}
	if err := c.expr(e, top); err != nil {
		return nil, built(pos, err)
	}
	v, err := in.eval(e, in.globals)
	return v, built(pos, err)
}

// built places an error from evaluated code. Quoted code keeps the place it
// was written, and an error there says so already. Code a program put
// together has no place in any file, so its errors are placed at the eval.
func built(pos form.Pos, err error) error {
	if fe, ok := err.(*form.Error); ok && fe.Pos.Line == 0 {
		return form.Errorf(pos, "eval: %s", fe.Msg)
	}
	return err
}

// recording collects the calls made during one trace-run.
type recording struct {
	base  int
	steps []value.Value
}

func (r *recording) step(depth int, name string, args []value.Value, out value.Value, err error) {
	m := value.NewMap()
	m.Set("call", value.String(name))
	m.Set("args", &value.List{Items: append([]value.Value(nil), args...)})
	m.Set("depth", value.Int(depth-r.base))
	setOutcome(m, out, err)
	r.steps = append(r.steps, m)
}

func setOutcome(m *value.Map, out value.Value, err error) {
	if err != nil {
		m.Set("ok", value.Bool(false))
		m.Set("result", value.Nil{})
		m.Set("error", value.String(err.Error()))
		return
	}
	m.Set("ok", value.Bool(true))
	m.Set("result", out)
	m.Set("error", value.String(""))
}

// traceRun evaluates an expression and returns a map of what happened:
// :ok, :result, :error and :steps, one step for each call in the order they
// finished. A failure is reported in the map, not raised.
func (in *Interp) traceRun(e *ast.TraceRun, env *Env) (value.Value, error) {
	rec := &recording{base: in.depth}
	in.records = append(in.records, rec)
	out, err := in.eval(e.Expr, env)
	in.records = in.records[:len(in.records)-1]
	if in.halted != nil {
		return nil, in.halted
	}
	m := value.NewMap()
	setOutcome(m, out, err)
	m.Set("steps", &value.List{Items: rec.steps})
	return m, nil
}
