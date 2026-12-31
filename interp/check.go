package interp

import (
	"strings"

	"github.com/SgtFlame/crucible/ast"
	"github.com/SgtFlame/crucible/form"
)

// Check reads a module without running it and reports the first name or
// type that nothing defines, a name defined twice, or a form used where it
// has no meaning (set outside an action, a type with no name).
func (in *Interp) Check(m *ast.Module) error {
	errs := in.check1(m, false)
	if len(errs) == 0 {
		return nil
	}
	return errs[0]
}

// CheckAll is Check, going on after a mistake: it reports every name and
// type that nothing defines, and the first other mistake of each statement.
func (in *Interp) CheckAll(m *ast.Module) []error { return in.check1(m, true) }

func (in *Interp) check1(m *ast.Module, all bool) []error {
	c := &checker{in: in, types: map[string]bool{}, all: all}
	top := &scope{names: map[string]bool{}}
	for name := range in.globals.vars {
		top.names[name] = true
	}
	// A module may take a built-in's name for its own definition, so adding
	// a built-in never breaks a program. It may not define a name twice.
	defined := map[string]bool{}
	elsewhere := map[string]*ast.Def{} // defined by another module of the program
	for name := range in.sources {
		defined[name] = true
	}
	for name := range in.types {
		c.types[name] = true
	}
	// What another module of the same program will define
	for name, d := range in.declared {
		top.names[name] = true
		if !owns(m, d) {
			defined[name] = true
			elsewhere[name] = d
		}
	}
	for name := range in.declaredTypes {
		c.types[name] = true
	}
	// Every definition of the module is visible to all of it, so a function
	// may call one written further down.
	for _, s := range m.Stmts {
		d, ok := s.(*ast.Def)
		if !ok {
			continue
		}
		if defined[d.Name] {
			if o := elsewhere[d.Name]; o != nil {
				c.errs = append(c.errs, form.Errorf(d.Pos, "%s is already defined in %s, line %d", d.Name, o.Pos.File, o.Pos.Line))
			} else {
				c.errs = append(c.errs, form.Errorf(d.Pos, "%s is already defined", d.Name))
			}
			if !all {
				return c.errs
			}
			continue
		}
		defined[d.Name] = true
		top.names[d.Name] = true
		if _, ok := d.Value.(*ast.TypeDecl); ok {
			c.types[d.Name] = true
		}
	}
	for _, s := range m.Stmts {
		var err error
		switch s := s.(type) {
		case *ast.Def:
			if err = c.typ(s.Pos, s.Type); err != nil {
				break
			}
			if decl, ok := s.Value.(*ast.TypeDecl); ok {
				err = c.typeDecl(decl, top)
			} else {
				err = c.expr(s.Value, top)
			}
		case *ast.Run:
			err = c.expr(s.Expr, top)
		case *ast.Subscribe:
			if err = c.expr(s.Handler, top); err == nil {
				err = c.expr(s.Options, top)
			}
		}
		if err != nil {
			c.errs = append(c.errs, err)
			if !all {
				return c.errs
			}
		}
	}
	return c.errs
}

// owns tells whether d is a statement of m.
func owns(m *ast.Module, d *ast.Def) bool {
	for _, s := range m.Stmts {
		if s == ast.Stmt(d) {
			return true
		}
	}
	return false
}

type checker struct {
	in    *Interp
	types map[string]bool
	all   bool    // go on after a name or a type that nothing defines
	errs  []error // what was found so far
}

// missing reports a name or a type that nothing defines. When every
// mistake is wanted it is noted and the check goes on.
func (c *checker) missing(err error) error {
	if c.all {
		c.errs = append(c.errs, err)
		return nil
	}
	return err
}

// scope is the set of names visible at one point of the program.
type scope struct {
	names   map[string]bool
	parent  *scope
	members map[string]bool // set inside an action: the members of its type
}

func (s *scope) child() *scope { return &scope{names: map[string]bool{}, parent: s} }

func (s *scope) has(name string) bool {
	for ; s != nil; s = s.parent {
		if s.names[name] {
			return true
		}
	}
	return false
}

// action returns the members of the type whose action this scope is in.
func (s *scope) action() map[string]bool {
	for ; s != nil; s = s.parent {
		if s.members != nil {
			return s.members
		}
	}
	return nil
}

func (c *checker) typ(pos form.Pos, t *form.Type) error {
	if t == nil {
		return nil
	}
	if !builtinTypes[t.Name] && !c.types[t.Name] {
		return c.missing(form.Errorf(pos, "%s is not a type", t.Name))
	}
	for _, p := range t.Params {
		if err := c.typ(pos, p); err != nil {
			return err
		}
	}
	return nil
}

func (c *checker) params(ps []ast.Param, s *scope) error {
	for _, p := range ps {
		if err := c.typ(p.Pos, p.Type); err != nil {
			return err
		}
		s.names[p.Name] = true
	}
	return nil
}

func (c *checker) typeDecl(d *ast.TypeDecl, s *scope) error {
	members := map[string]bool{}
	for _, m := range d.Members {
		if err := c.typ(m.Pos, m.Type); err != nil {
			return err
		}
		members[m.Name] = true
	}
	for _, a := range d.Actions {
		inner := s.child()
		inner.members = members
		if err := c.params(a.Params, inner); err != nil {
			return err
		}
		if err := c.expr(a.Body, inner); err != nil {
			return err
		}
	}
	return nil
}

func (c *checker) exprs(es []ast.Expr, s *scope) error {
	for _, e := range es {
		if err := c.expr(e, s); err != nil {
			return err
		}
	}
	return nil
}

func (c *checker) expr(e ast.Expr, s *scope) error {
	switch e := e.(type) {
	case *ast.Literal, *ast.Quote:
		return nil
	case *ast.TraceRun:
		return c.expr(e.Expr, s)
	case *ast.Name:
		if strings.HasPrefix(e.Name, ".") {
			members := s.action()
			if members == nil {
				return form.Errorf(e.Pos, "%s reads a member of the value an action runs on, and this is not inside an action", e.Name)
			}
			first, _, _ := strings.Cut(e.Name[1:], ".")
			if !members[first] {
				return form.Errorf(e.Pos, "the type has no member %s", first)
			}
			return nil
		}
		base, _, _ := strings.Cut(e.Name, ".")
		if !s.has(base) {
			return c.missing(form.Errorf(e.Pos, "%s is not defined", base))
		}
		return nil
	case *ast.Ref:
		if !s.has(e.Name) {
			return form.Errorf(e.Pos, "(:%s) has no value here", e.Name)
		}
		return nil
	case *ast.Call:
		if err := c.expr(e.Fn, s); err != nil {
			return err
		}
		return c.exprs(e.Args, s)
	case *ast.Let:
		inner := s.child()
		for _, b := range e.Bindings {
			if err := c.typ(b.Pos, b.Type); err != nil {
				return err
			}
			if err := c.expr(b.Value, inner); err != nil {
				return err
			}
			inner.names[b.Name] = true
		}
		return c.expr(e.Body, inner)
	case *ast.If:
		if err := c.expr(e.Cond, s); err != nil {
			return err
		}
		if err := c.expr(e.Then, s); err != nil {
			return err
		}
		if e.Else != nil {
			return c.expr(e.Else, s)
		}
		return nil
	case *ast.And:
		return c.exprs(e.Operands, s)
	case *ast.Or:
		return c.exprs(e.Operands, s)
	case *ast.Fn:
		inner := s.child()
		if err := c.typ(e.Pos, e.Return); err != nil {
			return err
		}
		if err := c.params(e.Params, inner); err != nil {
			return err
		}
		return c.expr(e.Body, inner)
	case *ast.Pipe:
		if err := c.expr(e.Init, s); err != nil {
			return err
		}
		return c.exprs(e.Steps, s)
	case *ast.Flow:
		inner := s.child()
		if err := c.params(e.Inputs, inner); err != nil {
			return err
		}
		if err := c.expr(e.Graph, inner); err != nil {
			return err
		}
		results := inner.child()
		results.names["graph"] = true
		for _, o := range e.Outputs {
			if err := c.typ(o.Pos, o.Type); err != nil {
				return err
			}
			if err := c.expr(o.Value, results); err != nil {
				return err
			}
		}
		return nil
	case *ast.Contract:
		inner := s.child()
		if err := c.params(e.Inputs, inner); err != nil {
			return err
		}
		if err := c.typ(e.Output.Pos, e.Output.Type); err != nil {
			return err
		}
		// What the contract requires is said of its inputs alone.
		for _, cond := range e.Requires {
			if err := c.expr(cond.Expr, inner); err != nil {
				return err
			}
		}
		inner.names[e.Output.Name] = true
		if e.Examples != nil {
			if err := c.expr(e.Examples, s); err != nil {
				return err
			}
		}
		for _, cond := range append(append([]ast.Condition(nil), e.Constraints...), e.Properties...) {
			if err := c.expr(cond.Expr, inner); err != nil {
				return err
			}
		}
		return nil
	case *ast.Set:
		members := s.action()
		if members == nil {
			return form.Errorf(e.Pos, "set works only inside an action")
		}
		if !members[e.Member] {
			return form.Errorf(e.Pos, "the type has no member %s", e.Member)
		}
		return c.expr(e.Value, s)
	case *ast.MapLit:
		for _, entry := range e.Entries {
			if err := c.expr(entry.Value, s); err != nil {
				return err
			}
		}
		return nil
	case *ast.VectorLit:
		return c.exprs(e.Items, s)
	case *ast.TypeDecl:
		return form.Errorf(e.Pos, "a type needs a name: (def Point:type (type [x:int32 y:int32]))")
	}
	return form.Errorf(e.At(), "internal: cannot check %T", e)
}
