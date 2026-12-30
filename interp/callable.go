package interp

import (
	"github.com/SgtFlame/crucible/ast"
	"github.com/SgtFlame/crucible/form"
	"github.com/SgtFlame/crucible/value"
)

// callable is a value the interpreter itself knows how to call. Built-in
// functions are plain *value.Builtin and need none of this.
type callable interface {
	value.Value
	callName() string
	call(in *Interp, pos form.Pos, args []value.Value) (value.Value, error)
}

func arity(pos form.Pos, what string, want, got int) error {
	if want == got {
		return nil
	}
	s := "s"
	if want == 1 {
		s = ""
	}
	return form.Errorf(pos, "%s takes %d argument%s, got %d", what, want, s, got)
}

// Closure is a function written in Crucible, with the scope it was made in.
type Closure struct {
	name string
	fn   *ast.Fn
	env  *Env
}

func (*Closure) Type() string { return "function" }
func (c *Closure) String() string {
	return "<function " + c.callName() + ">"
}
func (c *Closure) callName() string {
	if c.name == "" {
		return "fn"
	}
	return c.name
}

func (c *Closure) call(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	if err := arity(pos, c.callName(), len(c.fn.Params), len(args)); err != nil {
		return nil, err
	}
	scope := NewEnv(c.env)
	for i, p := range c.fn.Params {
		v, err := in.coerce(pos, args[i], p.Type, "argument "+p.Name+" of "+c.callName())
		if err != nil {
			return nil, err
		}
		scope.Set(p.Name, v)
	}
	out, err := in.eval(c.fn.Body, scope)
	if err != nil {
		return nil, err
	}
	return in.coerce(c.fn.Body.At(), out, c.fn.Return, "the result of "+c.callName())
}

// Flow is a computation with named inputs and outputs. It is called with
// one map of its inputs and gives back a map of its outputs.
type Flow struct {
	name string
	decl *ast.Flow
	env  *Env
}

func (*Flow) Type() string { return "flow" }
func (f *Flow) String() string {
	return "<flow " + f.callName() + ">"
}
func (f *Flow) callName() string {
	if f.name == "" {
		return "flow"
	}
	return f.name
}

func (f *Flow) call(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	var inputs *value.Map
	if len(args) == 1 {
		inputs, _ = args[0].(*value.Map)
	}
	if inputs == nil {
		return nil, form.Errorf(pos, "the flow %s is run with one map of its inputs: (run %s { :name value })", f.callName(), f.callName())
	}
	scope := NewEnv(f.env)
	for _, p := range f.decl.Inputs {
		v, ok := inputs.Get(p.Name)
		if !ok {
			return nil, form.Errorf(pos, "the flow %s needs the input :%s", f.callName(), p.Name)
		}
		v, err := in.coerce(pos, v, p.Type, "input :"+p.Name+" of "+f.callName())
		if err != nil {
			return nil, err
		}
		scope.Set(p.Name, v)
	}
	graph, err := in.eval(f.decl.Graph, scope)
	if err != nil {
		return nil, err
	}
	results := NewEnv(scope)
	results.Set("graph", graph)
	out := value.NewMap()
	for _, o := range f.decl.Outputs {
		v, err := in.eval(o.Value, results)
		if err != nil {
			return nil, err
		}
		if v, err = in.coerce(o.Pos, v, o.Type, "output :"+o.Name+" of "+f.callName()); err != nil {
			return nil, err
		}
		out.Set(o.Name, v)
	}
	return out, nil
}

// TypeDef is a declared record type. Calling it makes a record.
type TypeDef struct {
	name    string
	fields  []value.Field
	actions map[string]*ast.Action
	env     *Env
}

func newTypeDef(name string, decl *ast.TypeDecl, env *Env) *TypeDef {
	td := &TypeDef{name: name, env: env, actions: map[string]*ast.Action{}}
	for _, m := range decl.Members {
		td.fields = append(td.fields, value.Field{Name: m.Name, Type: m.Type})
	}
	for _, a := range decl.Actions {
		td.actions[a.Name] = a
	}
	return td
}

func (*TypeDef) Type() string       { return "type" }
func (t *TypeDef) String() string   { return "<type " + t.name + ">" }
func (t *TypeDef) callName() string { return t.name }

func (t *TypeDef) call(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	if err := arity(pos, t.name, len(t.fields), len(args)); err != nil {
		return nil, err
	}
	rec := &value.Record{TypeName: t.name, Fields: t.fields, Values: make([]value.Value, len(args))}
	for i, f := range t.fields {
		v, err := in.coerce(pos, args[i], f.Type, "member "+f.Name+" of "+t.name)
		if err != nil {
			return nil, err
		}
		rec.Values[i] = v
	}
	return rec, nil
}

// boundAction is an action together with the record it will run on, which
// is what account.deposit evaluates to.
type boundAction struct {
	rec    *value.Record
	td     *TypeDef
	action *ast.Action
}

func (*boundAction) Type() string       { return "function" }
func (b *boundAction) String() string   { return "<action " + b.callName() + ">" }
func (b *boundAction) callName() string { return b.td.name + "." + b.action.Name }

func (b *boundAction) call(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	if err := arity(pos, b.callName(), len(b.action.Params), len(args)); err != nil {
		return nil, err
	}
	scope := NewEnv(b.td.env)
	scope.Set(selfKey, b.rec)
	for i, p := range b.action.Params {
		v, err := in.coerce(pos, args[i], p.Type, "argument "+p.Name+" of "+b.callName())
		if err != nil {
			return nil, err
		}
		scope.Set(p.Name, v)
	}
	return in.eval(b.action.Body, scope)
}

// set gives back the record an action runs on with one member replaced.
// Records never change: the action's caller receives the new one.
func (in *Interp) set(e *ast.Set, env *Env) (value.Value, error) {
	self, _ := env.Get(selfKey)
	rec, ok := self.(*value.Record)
	if !ok {
		return nil, form.Errorf(e.Pos, "set works only inside an action")
	}
	v, err := in.eval(e.Value, env)
	if err != nil {
		return nil, err
	}
	for _, f := range rec.Fields {
		if f.Name == e.Member {
			if v, err = in.coerce(e.Pos, v, f.Type, "member "+f.Name+" of "+rec.TypeName); err != nil {
				return nil, err
			}
		}
	}
	out, ok := rec.With(e.Member, v)
	if !ok {
		return nil, form.Errorf(e.Pos, "%s has no member %s", rec.TypeName, e.Member)
	}
	return out, nil
}

// intrinsic is a built-in that needs the interpreter, not only its arguments.
type intrinsic struct {
	name string
	fn   func(in *Interp, pos form.Pos, args []value.Value) (value.Value, error)
}

func (*intrinsic) Type() string       { return "function" }
func (i *intrinsic) String() string   { return "<function " + i.name + ">" }
func (i *intrinsic) callName() string { return i.name }
func (i *intrinsic) call(in *Interp, pos form.Pos, args []value.Value) (value.Value, error) {
	return i.fn(in, pos, args)
}
