package ast

import (
	"strings"

	"github.com/SgtFlame/crucible/form"
)

// Parse reads source text and analyzes it into a module.
func Parse(file, src string) (*Module, error) {
	forms, err := form.Read(file, src)
	if err != nil {
		return nil, err
	}
	return Analyze(file, forms)
}

// Analyze turns the forms of one source file into a module.
func Analyze(file string, forms []form.Form) (*Module, error) {
	m, errs := analyze(file, forms, false)
	if len(errs) > 0 {
		return nil, errs[0]
	}
	return m, nil
}

// AnalyzeAll is Analyze, going on after a statement that is wrong: it
// returns the module made of the statements that are right, and the first
// mistake of each of the others. The module is nil when its first line is
// not (module name).
func AnalyzeAll(file string, forms []form.Form) (*Module, []error) {
	return analyze(file, forms, true)
}

func analyze(file string, forms []form.Form, all bool) (*Module, []error) {
	if len(forms) == 0 {
		return nil, one(form.Errorf(form.Pos{File: file, Line: 1, Col: 1}, "a program starts with (module name)"))
	}
	head, args, ok := special(forms[0])
	if !ok || head != "module" {
		return nil, one(form.Errorf(forms[0].Pos(), "a program starts with (module name), found %s", brief(forms[0])))
	}
	m := &Module{Pos: forms[0].Pos()}
	if len(args) < 1 || len(args) > 2 {
		return nil, one(form.Errorf(m.Pos, "module takes a name and an optional alias: (module com.example.app app)"))
	}
	var err error
	var errs []error
	if m.Name, err = plainName(args[0], "a module name"); err != nil {
		return nil, one(err)
	}
	if len(args) == 2 {
		if m.Alias, err = plainName(args[1], "a module alias"); err != nil {
			return nil, one(err)
		}
	}
	for _, f := range forms[1:] {
		s, err := statement(f)
		if err != nil {
			errs = append(errs, err)
			if !all {
				return nil, errs
			}
			continue
		}
		m.Stmts = append(m.Stmts, s)
	}
	return m, errs
}

func one(err error) []error { return []error{err} }

// special reports the leading name of a list and the forms after it.
func special(f form.Form) (string, []form.Form, bool) {
	l, ok := f.(*form.List)
	if !ok || len(l.Items) == 0 {
		return "", nil, false
	}
	s, ok := l.Items[0].(*form.Symbol)
	if !ok || s.Type != nil {
		return "", nil, false
	}
	return s.Name, l.Items[1:], true
}

// brief is a form cut short for an error message.
func brief(f form.Form) string {
	s := f.String()
	if len(s) > 40 {
		s = s[:37] + "..."
	}
	return s
}

func plainName(f form.Form, what string) (string, error) {
	s, ok := f.(*form.Symbol)
	if !ok || s.Type != nil {
		return "", form.Errorf(f.Pos(), "expected %s, found %s", what, brief(f))
	}
	return s.Name, nil
}

func statement(f form.Form) (Stmt, error) {
	head, args, ok := special(f)
	if !ok {
		return nil, form.Errorf(f.Pos(), "expected (def ...), (run ...) or (subscribe ...), found %s", brief(f))
	}
	pos := f.Pos()
	switch head {
	case "module":
		return nil, form.Errorf(pos, "a program has one module line, at the top")
	case "def":
		if len(args) != 2 {
			return nil, form.Errorf(pos, "def takes a name and a value: (def total:int64 (add 1 2))")
		}
		name, ok := args[0].(*form.Symbol)
		if !ok {
			return nil, form.Errorf(args[0].Pos(), "def needs a name, found %s", brief(args[0]))
		}
		if strings.Contains(name.Name, ".") {
			return nil, form.Errorf(name.At, "a defined name cannot contain a dot: %s", name.Name)
		}
		if name.Type == nil {
			return nil, needsType(name.At, name.Name)
		}
		value, err := expr(args[1])
		if err != nil {
			return nil, err
		}
		return &Def{Pos: pos, Name: name.Name, Type: name.Type, Value: value, Source: f}, nil
	case "run":
		e, err := run(pos, args)
		if err != nil {
			return nil, err
		}
		return &Run{Pos: pos, Expr: e}, nil
	case "subscribe":
		if len(args) != 3 {
			return nil, form.Errorf(pos, "subscribe takes a source, a handler and options: (subscribe events (fn [e] ...) { :topic \"x\" })")
		}
		source, err := plainName(args[0], "the name of an event source")
		if err != nil {
			return nil, err
		}
		handler, err := expr(args[1])
		if err != nil {
			return nil, err
		}
		opts, ok := args[2].(*form.Map)
		if !ok {
			return nil, form.Errorf(args[2].Pos(), "subscribe options are a map, found %s", brief(args[2]))
		}
		m, err := mapLit(opts)
		if err != nil {
			return nil, err
		}
		return &Subscribe{Pos: pos, Source: source, Handler: handler, Options: m}, nil
	}
	return nil, form.Errorf(pos, "%s is not a statement: use (run (%s ...)) to evaluate it", head, head)
}

// run is (run expr) or (run callable { :input value }).
func run(pos form.Pos, args []form.Form) (Expr, error) {
	switch len(args) {
	case 1:
		return expr(args[0])
	case 2:
		fn, err := expr(args[0])
		if err != nil {
			return nil, err
		}
		m, ok := args[1].(*form.Map)
		if !ok {
			return nil, form.Errorf(args[1].Pos(), "the inputs of a run are a map, found %s", brief(args[1]))
		}
		inputs, err := mapLit(m)
		if err != nil {
			return nil, err
		}
		return &Call{Pos: pos, Fn: fn, Args: []Expr{inputs}}, nil
	}
	return nil, form.Errorf(pos, "run takes an expression, or a flow and a map of its inputs")
}

// Expression analyzes one form as an expression, for code built by a
// running program.
func Expression(f form.Form) (Expr, error) { return expr(f) }

func exprs(fs []form.Form) ([]Expr, error) {
	out := make([]Expr, len(fs))
	for i, f := range fs {
		e, err := expr(f)
		if err != nil {
			return nil, err
		}
		out[i] = e
	}
	return out, nil
}

func expr(f form.Form) (Expr, error) {
	switch f := f.(type) {
	case *form.Int, *form.Float, *form.String, *form.Bool:
		return &Literal{Form: f}, nil
	case *form.Symbol:
		if f.Type != nil {
			return nil, form.Errorf(f.At, "%s has a type where a value is expected", f)
		}
		return &Name{Pos: f.At, Name: f.Name}, nil
	case *form.Keyword:
		if f.Type != nil {
			return nil, form.Errorf(f.At, "%s has a type where a value is expected", f)
		}
		return &Literal{Form: f}, nil
	case *form.Map:
		return mapLit(f)
	case *form.Vector:
		items, err := exprs(f.Items)
		if err != nil {
			return nil, err
		}
		return &VectorLit{Pos: f.At, Items: items}, nil
	case *form.List:
		return list(f)
	}
	return nil, form.Errorf(f.Pos(), "unexpected %s", brief(f))
}

func list(l *form.List) (Expr, error) {
	pos := l.At
	if len(l.Items) == 0 {
		return nil, form.Errorf(pos, "() is empty: a call needs a function")
	}
	// (:graph) reads the value bound to a name.
	if k, ok := l.Items[0].(*form.Keyword); ok {
		if len(l.Items) != 1 || k.Type != nil {
			return nil, form.Errorf(pos, "(:name) takes nothing else, found %s", brief(l))
		}
		return &Ref{Pos: pos, Name: k.Name}, nil
	}
	head, args, isSpecial := special(l)
	if isSpecial {
		switch head {
		case "let":
			return let(pos, args)
		case "if":
			if len(args) < 2 || len(args) > 3 {
				return nil, form.Errorf(pos, "if takes a condition, a value when true and an optional value when false")
			}
			parts, err := exprs(args)
			if err != nil {
				return nil, err
			}
			e := &If{Pos: pos, Cond: parts[0], Then: parts[1]}
			if len(parts) == 3 {
				e.Else = parts[2]
			}
			return e, nil
		case "and", "or":
			if len(args) == 0 {
				return nil, form.Errorf(pos, "%s needs at least one operand", head)
			}
			operands, err := exprs(args)
			if err != nil {
				return nil, err
			}
			if head == "and" {
				return &And{Pos: pos, Operands: operands}, nil
			}
			return &Or{Pos: pos, Operands: operands}, nil
		case "fn":
			return fn(pos, args)
		case "pipe":
			if len(args) < 1 {
				return nil, form.Errorf(pos, "pipe takes a starting value and the functions to pass it through")
			}
			parts, err := exprs(args)
			if err != nil {
				return nil, err
			}
			return &Pipe{Pos: pos, Init: parts[0], Steps: parts[1:]}, nil
		case "flow":
			return flow(pos, args)
		case "type":
			return typeDecl(pos, args)
		case "contract":
			return contract(pos, args)
		case "set":
			if len(args) != 2 {
				return nil, form.Errorf(pos, "set takes a member and its new value: (set .balance (add .balance amount))")
			}
			member, err := plainName(args[0], "a member such as .balance")
			if err != nil {
				return nil, err
			}
			if !strings.HasPrefix(member, ".") || strings.Contains(member[1:], ".") {
				return nil, form.Errorf(args[0].Pos(), "set changes a member of the value the action runs on, written .name; found %s", member)
			}
			value, err := expr(args[1])
			if err != nil {
				return nil, err
			}
			return &Set{Pos: pos, Member: member[1:], Value: value}, nil
		case "run":
			return run(pos, args)
		case "quote":
			if len(args) != 1 {
				return nil, form.Errorf(pos, "quote takes one form: (quote (add 1 2))")
			}
			return &Quote{Pos: pos, Form: args[0]}, nil
		case "trace-run":
			if len(args) != 1 {
				return nil, form.Errorf(pos, "trace-run takes one expression: (trace-run (total 3))")
			}
			inner, err := expr(args[0])
			if err != nil {
				return nil, err
			}
			return &TraceRun{Pos: pos, Expr: inner}, nil
		case "def", "module", "subscribe", "action":
			return nil, form.Errorf(pos, "%s cannot be used inside an expression", head)
		}
	}
	parts, err := exprs(l.Items)
	if err != nil {
		return nil, err
	}
	return &Call{Pos: pos, Fn: parts[0], Args: parts[1:]}, nil
}

// needsType is the error for a name written without its type. Every name a
// program introduces carries one; any is the type that accepts everything.
func needsType(pos form.Pos, name string) error {
	return form.Errorf(pos, "%s needs a type, such as %s:int64", name, name)
}

// params reads [a:int64 b:string] into parameters.
func params(f form.Form, what string) ([]Param, error) {
	v, ok := f.(*form.Vector)
	if !ok {
		return nil, form.Errorf(f.Pos(), "expected %s in [ ], found %s", what, brief(f))
	}
	out := make([]Param, len(v.Items))
	seen := map[string]bool{}
	for i, it := range v.Items {
		s, ok := it.(*form.Symbol)
		if !ok {
			return nil, form.Errorf(it.Pos(), "expected a name in %s, found %s", what, brief(it))
		}
		if strings.Contains(s.Name, ".") {
			return nil, form.Errorf(s.At, "a name in %s cannot contain a dot: %s", what, s.Name)
		}
		if s.Type == nil {
			return nil, needsType(s.At, s.Name)
		}
		if seen[s.Name] {
			return nil, form.Errorf(s.At, "%s appears twice in %s", s.Name, what)
		}
		seen[s.Name] = true
		out[i] = Param{Pos: s.At, Name: s.Name, Type: s.Type}
	}
	return out, nil
}

func let(pos form.Pos, args []form.Form) (Expr, error) {
	if len(args) != 2 {
		return nil, form.Errorf(pos, "let takes its bindings in [ ] and one body: (let [a:int64 1] (add a 1))")
	}
	v, ok := args[0].(*form.Vector)
	if !ok {
		return nil, form.Errorf(args[0].Pos(), "let bindings go in [ ], found %s", brief(args[0]))
	}
	if len(v.Items)%2 != 0 {
		return nil, form.Errorf(v.At, "let bindings come in pairs, a name then its value")
	}
	e := &Let{Pos: pos}
	for i := 0; i < len(v.Items); i += 2 {
		s, ok := v.Items[i].(*form.Symbol)
		if !ok || strings.Contains(s.Name, ".") {
			return nil, form.Errorf(v.Items[i].Pos(), "expected a name to bind, found %s", brief(v.Items[i]))
		}
		if s.Type == nil {
			return nil, needsType(s.At, s.Name)
		}
		value, err := expr(v.Items[i+1])
		if err != nil {
			return nil, err
		}
		e.Bindings = append(e.Bindings, Binding{Param: Param{Pos: s.At, Name: s.Name, Type: s.Type}, Value: value})
	}
	body, err := expr(args[1])
	if err != nil {
		return nil, err
	}
	e.Body = body
	return e, nil
}

// fn is (fn returnType [params] body).
func fn(pos form.Pos, args []form.Form) (Expr, error) {
	const shape = "fn takes a return type, parameters in [ ] and one body: (fn int64 [n:int64] (add n 1))"
	// A return type with parameters, list[int64], reads as a name and then
	// a vector, so it takes two of the forms.
	typeForms := 1
	if len(args) == 4 {
		typeForms = 2
	}
	if len(args) != typeForms+2 {
		return nil, form.Errorf(pos, shape)
	}
	ret, err := typeOf(args[:typeForms])
	if err != nil {
		return nil, form.Errorf(pos, shape)
	}
	e := &Fn{Pos: pos, Return: ret}
	if e.Params, err = params(args[typeForms], "the parameters"); err != nil {
		return nil, err
	}
	if e.Body, err = expr(args[typeForms+1]); err != nil {
		return nil, err
	}
	return e, nil
}

// typeOf reads one type from a name, or from a name and the vector of its
// parameters: list [int64].
func typeOf(fs []form.Form) (*form.Type, error) {
	s, ok := fs[0].(*form.Symbol)
	if !ok || s.Type != nil || strings.Contains(s.Name, ".") {
		return nil, form.Errorf(fs[0].Pos(), "expected a type, found %s", brief(fs[0]))
	}
	t := &form.Type{Name: s.Name}
	if len(fs) == 1 {
		return t, nil
	}
	v, ok := fs[1].(*form.Vector)
	if !ok || len(v.Items) == 0 {
		return nil, form.Errorf(fs[1].Pos(), "expected a type's parameters, found %s", brief(fs[1]))
	}
	for i := 0; i < len(v.Items); i++ {
		n := 1
		if i+1 < len(v.Items) {
			if _, isVec := v.Items[i+1].(*form.Vector); isVec {
				n = 2
			}
		}
		p, err := typeOf(v.Items[i : i+n])
		if err != nil {
			return nil, err
		}
		t.Params = append(t.Params, p)
		i += n - 1
	}
	return t, nil
}

func flow(pos form.Pos, args []form.Form) (Expr, error) {
	const shape = "flow takes one map: (flow { :inputs [n:int64] :graph (mul n n) :outputs [:result:int64 (:graph)] })"
	if len(args) != 1 {
		return nil, form.Errorf(pos, shape)
	}
	m, ok := args[0].(*form.Map)
	if !ok || len(m.Items)%2 != 0 {
		return nil, form.Errorf(args[0].Pos(), shape)
	}
	e := &Flow{Pos: pos}
	seen := map[string]bool{}
	for i := 0; i < len(m.Items); i += 2 {
		k, ok := m.Items[i].(*form.Keyword)
		if !ok || k.Type != nil {
			return nil, form.Errorf(m.Items[i].Pos(), "expected :inputs, :graph or :outputs, found %s", brief(m.Items[i]))
		}
		if seen[k.Name] {
			return nil, form.Errorf(k.At, ":%s appears twice in the flow", k.Name)
		}
		seen[k.Name] = true
		v := m.Items[i+1]
		var err error
		switch k.Name {
		case "inputs":
			e.Inputs, err = params(v, "the flow's inputs")
		case "graph":
			e.Graph, err = expr(v)
		case "outputs":
			e.Outputs, err = outputs(v)
		default:
			err = form.Errorf(k.At, "a flow has :inputs, :graph and :outputs, not :%s", k.Name)
		}
		if err != nil {
			return nil, err
		}
	}
	if e.Graph == nil {
		return nil, form.Errorf(pos, "the flow has no :graph")
	}
	if !seen["outputs"] {
		return nil, form.Errorf(pos, "the flow has no :outputs")
	}
	return e, nil
}

// outputs reads [:name:type value ...].
func outputs(f form.Form) ([]Output, error) {
	v, ok := f.(*form.Vector)
	if !ok || len(v.Items)%2 != 0 {
		return nil, form.Errorf(f.Pos(), "a flow's outputs are pairs in [ ]: [:result:int64 (:graph)]")
	}
	var out []Output
	seen := map[string]bool{}
	for i := 0; i < len(v.Items); i += 2 {
		k, ok := v.Items[i].(*form.Keyword)
		if !ok {
			return nil, form.Errorf(v.Items[i].Pos(), "expected an output such as :result:int64, found %s", brief(v.Items[i]))
		}
		if k.Type == nil {
			return nil, form.Errorf(k.At, "the output :%s needs a type, such as :%s:int64", k.Name, k.Name)
		}
		if seen[k.Name] {
			return nil, form.Errorf(k.At, "the output :%s appears twice", k.Name)
		}
		seen[k.Name] = true
		value, err := expr(v.Items[i+1])
		if err != nil {
			return nil, err
		}
		out = append(out, Output{Param: Param{Pos: k.At, Name: k.Name, Type: k.Type}, Value: value})
	}
	return out, nil
}

func contract(pos form.Pos, args []form.Form) (Expr, error) {
	const shape = "contract takes one map: (contract { :inputs [n:int64] :output result:int64 :examples [{ :n 2 :result 4 }] })"
	if len(args) != 1 {
		return nil, form.Errorf(pos, shape)
	}
	m, ok := args[0].(*form.Map)
	if !ok || len(m.Items)%2 != 0 {
		return nil, form.Errorf(args[0].Pos(), shape)
	}
	e := &Contract{Pos: pos}
	seen := map[string]bool{}
	for i := 0; i < len(m.Items); i += 2 {
		k, ok := m.Items[i].(*form.Keyword)
		if !ok || k.Type != nil {
			return nil, form.Errorf(m.Items[i].Pos(), "expected a section of the contract such as :inputs, found %s", brief(m.Items[i]))
		}
		if seen[k.Name] {
			return nil, form.Errorf(k.At, ":%s appears twice in the contract", k.Name)
		}
		seen[k.Name] = true
		v := m.Items[i+1]
		var err error
		switch k.Name {
		case "inputs":
			e.Inputs, err = params(v, "the contract's inputs")
		case "output":
			s, ok := v.(*form.Symbol)
			if !ok || strings.Contains(s.Name, ".") {
				return nil, form.Errorf(v.Pos(), "a contract's :output is a name and its type, such as result:int64; found %s", brief(v))
			}
			if s.Type == nil {
				return nil, needsType(s.At, s.Name)
			}
			e.Output = Param{Pos: s.At, Name: s.Name, Type: s.Type}
		case "examples":
			e.Examples, err = expr(v)
		case "requires":
			e.Requires, err = conditions(v, "requires")
		case "constraints":
			e.Constraints, err = conditions(v, "constraints")
		case "properties":
			e.Properties, err = conditions(v, "properties")
		case "objective":
			head, rest, ok := special(v)
			if !ok || head != "minimize" || len(rest) != 1 {
				return nil, form.Errorf(v.Pos(), "a contract's :objective is (minimize calls), found %s", brief(v))
			}
			metric, merr := plainName(rest[0], "what to minimize")
			if merr != nil {
				return nil, merr
			}
			if metric != "calls" {
				return nil, form.Errorf(rest[0].Pos(), "a contract can minimize calls, not %s", metric)
			}
			e.Objective = &Objective{Pos: v.Pos(), Metric: metric}
		default:
			err = form.Errorf(k.At, "a contract has :inputs, :output, :requires, :examples, :constraints, :properties and :objective, not :%s", k.Name)
		}
		if err != nil {
			return nil, err
		}
	}
	if !seen["inputs"] {
		return nil, form.Errorf(pos, "the contract has no :inputs")
	}
	if !seen["output"] {
		return nil, form.Errorf(pos, "the contract has no :output")
	}
	for _, in := range e.Inputs {
		if in.Name == e.Output.Name {
			return nil, form.Errorf(e.Output.Pos, "the contract's output has the name of one of its inputs, %s", in.Name)
		}
	}
	return e, nil
}

// conditions reads the expressions of a contract's :constraints or :properties.
func conditions(f form.Form, what string) ([]Condition, error) {
	v, ok := f.(*form.Vector)
	if !ok {
		return nil, form.Errorf(f.Pos(), "a contract's :%s go in [ ], found %s", what, brief(f))
	}
	out := make([]Condition, len(v.Items))
	for i, it := range v.Items {
		e, err := expr(it)
		if err != nil {
			return nil, err
		}
		out[i] = Condition{Expr: e, Source: it}
	}
	return out, nil
}

func typeDecl(pos form.Pos, args []form.Form) (Expr, error) {
	if len(args) < 1 {
		return nil, form.Errorf(pos, "type takes its members in [ ], then any actions: (type [x:int32 y:int32])")
	}
	e := &TypeDecl{Pos: pos}
	var err error
	if e.Members, err = params(args[0], "the type's members"); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, m := range e.Members {
		seen[m.Name] = true
	}
	for _, f := range args[1:] {
		head, rest, ok := special(f)
		if !ok || head != "action" {
			return nil, form.Errorf(f.Pos(), "after a type's members come its actions, found %s", brief(f))
		}
		if len(rest) != 3 {
			return nil, form.Errorf(f.Pos(), "action takes a name, parameters in [ ] and one body: (action deposit [amount:float64] (set .balance (add .balance amount)))")
		}
		a := &Action{Pos: f.Pos()}
		if a.Name, err = plainName(rest[0], "the action's name"); err != nil {
			return nil, err
		}
		if strings.Contains(a.Name, ".") {
			return nil, form.Errorf(rest[0].Pos(), "an action's name cannot contain a dot: %s", a.Name)
		}
		if seen[a.Name] {
			return nil, form.Errorf(rest[0].Pos(), "%s is already a member or an action of this type", a.Name)
		}
		seen[a.Name] = true
		if a.Params, err = params(rest[1], "the action's parameters"); err != nil {
			return nil, err
		}
		if a.Body, err = expr(rest[2]); err != nil {
			return nil, err
		}
		e.Actions = append(e.Actions, a)
	}
	return e, nil
}

func mapLit(m *form.Map) (*MapLit, error) {
	if len(m.Items)%2 != 0 {
		return nil, form.Errorf(m.At, "a map holds pairs, a :key then its value")
	}
	e := &MapLit{Pos: m.At}
	seen := map[string]bool{}
	for i := 0; i < len(m.Items); i += 2 {
		k, ok := m.Items[i].(*form.Keyword)
		if !ok || k.Type != nil {
			return nil, form.Errorf(m.Items[i].Pos(), "expected a key such as :name, found %s", brief(m.Items[i]))
		}
		if seen[k.Name] {
			return nil, form.Errorf(k.At, "the key :%s appears twice", k.Name)
		}
		seen[k.Name] = true
		value, err := expr(m.Items[i+1])
		if err != nil {
			return nil, err
		}
		e.Entries = append(e.Entries, Entry{Pos: k.At, Key: k.Name, Value: value})
	}
	return e, nil
}
