// Package interp runs a module.
//
// Running has two steps. Check walks the module once and refuses names and
// types that nothing defines, so those mistakes are reported before any of
// the program has run. Then each statement is evaluated in order.
package interp

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/SgtFlame/crucible/ast"
	"github.com/SgtFlame/crucible/builtins"
	"github.com/SgtFlame/crucible/form"
	"github.com/SgtFlame/crucible/value"
)

// MaxDepth is how deeply calls may nest before the program is stopped.
const MaxDepth = 5000

// Interp holds what a running program has defined. One Interp can run
// several modules in turn, and each sees what the earlier ones defined.
type Interp struct {
	globals *Env
	sources map[string]form.Form // the (def ...) form behind each name
	types   map[string]*TypeDef
	trace   io.Writer
	records []*recording // one for each trace-run in progress
	depth   int
	ctx     context.Context
	budget  Budget
	used    Usage
	halted  error // set once the run has been stopped for good
	// declared holds the definitions of modules that were announced with
	// Declare and have not run yet, so a check knows their names.
	declared      map[string]*ast.Def
	declaredTypes map[string]bool
}

// Option changes how an Interp runs.
type Option func(*Interp)

// WithTrace writes one line for every call and its result to w.
func WithTrace(w io.Writer) Option { return func(in *Interp) { in.trace = w } }

// New makes an interpreter that knows the built-in functions.
func New(opts ...Option) *Interp {
	in := &Interp{
		globals: NewEnv(nil),
		sources: map[string]form.Form{},
		types:   map[string]*TypeDef{},
	}
	for name, b := range builtins.All() {
		in.globals.Set(name, b)
	}
	for name, fn := range intrinsics {
		in.globals.Set(name, &intrinsic{name: name, fn: fn})
	}
	for _, o := range opts {
		o(in)
	}
	return in
}

// Run checks and runs a module, and returns the value of its last run
// statement, or Nil when it has none.
func (in *Interp) Run(ctx context.Context, m *ast.Module) (value.Value, error) {
	return in.RunAll(ctx, []*ast.Module{m})
}

// Declare announces the definitions of a module that will run later, so
// that the modules of one program may use each other's names whatever
// their order. A name two modules define is reported when the second is
// checked.
func (in *Interp) Declare(m *ast.Module) {
	if in.declared == nil {
		in.declared, in.declaredTypes = map[string]*ast.Def{}, map[string]bool{}
	}
	for _, s := range m.Stmts {
		d, ok := s.(*ast.Def)
		if !ok {
			continue
		}
		if _, taken := in.declared[d.Name]; taken {
			continue
		}
		in.declared[d.Name] = d
		if _, ok := d.Value.(*ast.TypeDecl); ok {
			in.declaredTypes[d.Name] = true
		}
	}
}

// RunAll checks and runs modules in turn as one run, with one budget, and
// returns the value of the last run statement, or Nil when there is none.
func (in *Interp) RunAll(ctx context.Context, ms []*ast.Module) (value.Value, error) {
	in.ctx = ctx
	in.depth = 0
	in.records = nil
	in.used = Usage{}
	in.halted = nil
	var result value.Value = value.Nil{}
	for _, m := range ms {
		if err := in.Check(m); err != nil {
			return nil, err
		}
		for _, s := range m.Stmts {
			switch s := s.(type) {
			case *ast.Def:
				if err := in.define(s); err != nil {
					return nil, err
				}
			case *ast.Run:
				v, err := in.eval(s.Expr, in.globals)
				if err != nil {
					return nil, err
				}
				result = v
			case *ast.Subscribe:
				return nil, form.Errorf(s.Pos, "subscribe needs a source of events, and none is built yet")
			}
		}
	}
	return result, nil
}

func (in *Interp) define(d *ast.Def) error {
	if _, exists := in.sources[d.Name]; exists {
		return form.Errorf(d.Pos, "%s is already defined", d.Name)
	}
	var v value.Value
	var err error
	if decl, ok := d.Value.(*ast.TypeDecl); ok {
		td := newTypeDef(d.Name, decl, in.globals)
		in.types[d.Name] = td
		v = td
	} else if v, err = in.eval(d.Value, in.globals); err != nil {
		return err
	}
	switch c := v.(type) {
	case *Closure:
		if c.name == "" {
			c.name = d.Name
		}
	case *Flow:
		if c.name == "" {
			c.name = d.Name
		}
	case *Contract:
		if c.name == "" {
			c.name = d.Name
		}
	}
	if v, err = in.coerce(d.Pos, v, d.Type, d.Name); err != nil {
		return err
	}
	in.globals.Set(d.Name, v)
	in.sources[d.Name] = d.Source
	return nil
}

// wrap puts a position on an error that has none.
func wrap(pos form.Pos, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := err.(*form.Error); ok {
		return err
	}
	return &form.Error{Pos: pos, Msg: err.Error()}
}

func (in *Interp) eval(e ast.Expr, env *Env) (value.Value, error) {
	switch e := e.(type) {
	case *ast.Literal:
		switch f := e.Form.(type) {
		case *form.Int:
			return value.Int(f.Value), nil
		case *form.Float:
			return value.Float(f.Value), nil
		case *form.String:
			return value.String(f.Value), nil
		case *form.Bool:
			return value.Bool(f.Value), nil
		case *form.Keyword:
			return value.Keyword(f.Name), nil
		}
	case *ast.Quote:
		return value.FromForm(e.Form), nil
	case *ast.TraceRun:
		return in.traceRun(e, env)
	case *ast.Name:
		return in.lookup(e, env)
	case *ast.Ref:
		if v, ok := env.Get(e.Name); ok {
			return v, nil
		}
		return nil, form.Errorf(e.Pos, "(:%s) has no value here", e.Name)
	case *ast.Call:
		fn, err := in.eval(e.Fn, env)
		if err != nil {
			return nil, err
		}
		args := make([]value.Value, len(e.Args))
		for i, a := range e.Args {
			if args[i], err = in.eval(a, env); err != nil {
				return nil, err
			}
		}
		return in.apply(e.Pos, fn, args)
	case *ast.Let:
		scope := NewEnv(env)
		for _, b := range e.Bindings {
			v, err := in.eval(b.Value, scope)
			if err != nil {
				return nil, err
			}
			if v, err = in.coerce(b.Pos, v, b.Type, b.Name); err != nil {
				return nil, err
			}
			scope.Set(b.Name, v)
		}
		return in.eval(e.Body, scope)
	case *ast.If:
		ok, err := in.truth(e.Cond, env, "the condition of this if")
		if err != nil {
			return nil, err
		}
		if ok {
			return in.eval(e.Then, env)
		}
		if e.Else == nil {
			return value.Nil{}, nil
		}
		return in.eval(e.Else, env)
	case *ast.And:
		for _, o := range e.Operands {
			ok, err := in.truth(o, env, "an operand of and")
			if err != nil || !ok {
				return value.Bool(false), err
			}
		}
		return value.Bool(true), nil
	case *ast.Or:
		for _, o := range e.Operands {
			ok, err := in.truth(o, env, "an operand of or")
			if err != nil {
				return nil, err
			}
			if ok {
				return value.Bool(true), nil
			}
		}
		return value.Bool(false), nil
	case *ast.Fn:
		return &Closure{fn: e, env: env}, nil
	case *ast.Flow:
		return &Flow{decl: e, env: env}, nil
	case *ast.Contract:
		return in.contract(e, env)
	case *ast.Pipe:
		v, err := in.eval(e.Init, env)
		if err != nil {
			return nil, err
		}
		for _, step := range e.Steps {
			fn, err := in.eval(step, env)
			if err != nil {
				return nil, err
			}
			if v, err = in.apply(step.At(), fn, []value.Value{v}); err != nil {
				return nil, err
			}
		}
		return v, nil
	case *ast.Set:
		return in.set(e, env)
	case *ast.MapLit:
		m := value.NewMap()
		for _, entry := range e.Entries {
			v, err := in.eval(entry.Value, env)
			if err != nil {
				return nil, err
			}
			m.Set(entry.Key, v)
		}
		return m, in.made(e.Pos, m)
	case *ast.VectorLit:
		l := &value.List{Items: make([]value.Value, len(e.Items))}
		for i, it := range e.Items {
			v, err := in.eval(it, env)
			if err != nil {
				return nil, err
			}
			l.Items[i] = v
		}
		return l, in.made(e.Pos, l)
	case *ast.TypeDecl:
		return nil, form.Errorf(e.Pos, "a type needs a name: (def Point:type (type [x:int32 y:int32]))")
	}
	return nil, form.Errorf(e.At(), "internal: cannot evaluate %T", e)
}

func (in *Interp) truth(e ast.Expr, env *Env, what string) (bool, error) {
	v, err := in.eval(e, env)
	if err != nil {
		return false, err
	}
	b, ok := v.(value.Bool)
	if !ok {
		return false, form.Errorf(e.At(), "%s is %s (%s), not true or false", what, value.Repr(v), v.Type())
	}
	return bool(b), nil
}

// selfKey is the name the value an action runs on is bound to. No program
// can write it, since a name cannot be a lone dot followed by nothing.
const selfKey = "."

// lookup reads a name: total, point.x, or .balance inside an action.
func (in *Interp) lookup(n *ast.Name, env *Env) (value.Value, error) {
	name := n.Name
	var v value.Value
	var path []string
	if strings.HasPrefix(name, ".") {
		self, ok := env.Get(selfKey)
		if !ok {
			return nil, form.Errorf(n.Pos, "%s reads a member of the value an action runs on, and this is not inside an action", name)
		}
		v, path = self, strings.Split(name[1:], ".")
	} else {
		parts := strings.Split(name, ".")
		found, ok := env.Get(parts[0])
		if !ok {
			return nil, form.Errorf(n.Pos, "%s is not defined", parts[0])
		}
		v, path = found, parts[1:]
	}
	for _, member := range path {
		if member == "" {
			return nil, form.Errorf(n.Pos, "%s is not a name", name)
		}
		switch holder := v.(type) {
		case *value.Record:
			if field, ok := holder.Get(member); ok {
				v = field
				continue
			}
			if td := in.types[holder.TypeName]; td != nil {
				if a, ok := td.actions[member]; ok {
					v = &boundAction{rec: holder, td: td, action: a}
					continue
				}
			}
			return nil, form.Errorf(n.Pos, "%s has no member or action %s", holder.TypeName, member)
		case *value.Map:
			field, ok := holder.Get(member)
			if !ok {
				return nil, form.Errorf(n.Pos, "the map has no key :%s, in %s", member, name)
			}
			v = field
		default:
			return nil, form.Errorf(n.Pos, "%s (%s) has no members, in %s", value.Repr(v), v.Type(), name)
		}
	}
	return v, nil
}

// apply calls fn with args.
func (in *Interp) apply(pos form.Pos, fn value.Value, args []value.Value) (value.Value, error) {
	if err := in.step(pos); err != nil {
		return nil, err
	}
	if in.depth >= MaxDepth {
		return nil, form.Errorf(pos, "calls are nested more than %d deep: is a function calling itself without end?", MaxDepth)
	}
	in.depth++
	defer func() { in.depth-- }()

	var out value.Value
	var err error
	var name string
	switch f := fn.(type) {
	case *value.Builtin:
		name = f.Name
		out, err = f.Fn(args)
	case callable:
		name = f.callName()
		out, err = f.call(in, pos, args)
	default:
		return nil, form.Errorf(pos, "%s (%s) cannot be called", value.Repr(fn), fn.Type())
	}
	err = wrap(pos, err)
	if err == nil {
		err = in.made(pos, out)
	}
	if in.halted != nil {
		return nil, in.halted
	}
	if in.trace != nil {
		in.traceCall(name, args, out, err)
	}
	for _, r := range in.records {
		r.step(in.depth, name, args, out, err)
	}
	return out, err
}

func (in *Interp) traceCall(name string, args []value.Value, out value.Value, err error) {
	var sb strings.Builder
	sb.WriteString(strings.Repeat("  ", in.depth-1))
	sb.WriteString("(" + name)
	for _, a := range args {
		sb.WriteString(" " + value.Repr(a))
	}
	sb.WriteString(") => ")
	if err != nil {
		sb.WriteString("error: " + err.Error())
	} else {
		sb.WriteString(value.Repr(out))
	}
	fmt.Fprintln(in.trace, sb.String())
}

// Env is a scope: the names visible at one point of a running program.
type Env struct {
	vars   map[string]value.Value
	parent *Env
}

// NewEnv makes a scope inside parent, which may be nil.
func NewEnv(parent *Env) *Env { return &Env{vars: map[string]value.Value{}, parent: parent} }

// Get finds a name in this scope or the ones around it.
func (e *Env) Get(name string) (value.Value, bool) {
	for s := e; s != nil; s = s.parent {
		if v, ok := s.vars[name]; ok {
			return v, true
		}
	}
	return nil, false
}

// Set binds a name in this scope.
func (e *Env) Set(name string, v value.Value) { e.vars[name] = v }
