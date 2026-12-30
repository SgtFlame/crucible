// Package ast gives forms their meaning: it turns the lists a program is
// written in into a module of statements and expressions, and refuses a
// program whose special forms (def, let, if, fn, flow, type ...) are not
// shaped as the language requires.
package ast

import "github.com/SgtFlame/crucible/form"

// Module is one source file.
type Module struct {
	Pos   form.Pos
	Name  string // com.example.demo
	Alias string // optional short name
	Stmts []Stmt
}

// Stmt is a top-level statement: *Def, *Run or *Subscribe.
type Stmt interface{ stmt() }

// Def names a value for the whole module.
type Def struct {
	Pos    form.Pos
	Name   string
	Type   *form.Type
	Value  Expr
	Source form.Form // the whole (def ...) form, for get-definition
}

// Run evaluates an expression. A module's result is its last run.
type Run struct {
	Pos  form.Pos
	Expr Expr
}

// Subscribe attaches a handler to a source of events.
type Subscribe struct {
	Pos     form.Pos
	Source  string
	Handler Expr
	Options *MapLit
}

func (*Def) stmt()       {}
func (*Run) stmt()       {}
func (*Subscribe) stmt() {}

// Expr is anything that has a value.
type Expr interface{ At() form.Pos }

// Param is a name with an optional type: a function parameter, a flow
// input, a member of a type.
type Param struct {
	Pos  form.Pos
	Name string
	Type *form.Type
}

type (
	// Literal is a number, string, boolean or key. Form is one of *form.Int,
	// *form.Float, *form.String, *form.Bool, *form.Keyword.
	Literal struct{ Form form.Form }

	// Name reads a name. account.balance reads a member; .balance reads a
	// member of the value an action runs on.
	Name struct {
		Pos  form.Pos
		Name string
	}

	// Call applies Fn to Args.
	Call struct {
		Pos  form.Pos
		Fn   Expr
		Args []Expr
	}

	// Let binds names for the length of Body.
	Let struct {
		Pos      form.Pos
		Bindings []Binding
		Body     Expr
	}

	// If chooses. Else may be nil.
	If struct {
		Pos              form.Pos
		Cond, Then, Else Expr
	}

	// And and Or stop at the first operand that settles the answer.
	And struct {
		Pos      form.Pos
		Operands []Expr
	}
	Or struct {
		Pos      form.Pos
		Operands []Expr
	}

	// Fn is a function.
	Fn struct {
		Pos    form.Pos
		Return *form.Type
		Params []Param
		Body   Expr
	}

	// Pipe passes Init through each step in turn.
	Pipe struct {
		Pos   form.Pos
		Init  Expr
		Steps []Expr
	}

	// Flow is a computation with named, typed inputs and outputs.
	Flow struct {
		Pos     form.Pos
		Inputs  []Param
		Graph   Expr
		Outputs []Output
	}

	// TypeDecl declares a record type and the actions on it.
	TypeDecl struct {
		Pos     form.Pos
		Members []Param
		Actions []*Action
	}

	// Set gives a member a new value inside an action.
	Set struct {
		Pos    form.Pos
		Member string
		Value  Expr
	}

	// Ref is (:name): the value bound to name, as in a flow's (:graph).
	Ref struct {
		Pos  form.Pos
		Name string
	}

	// Quote is (quote form): the form itself, as code, without evaluating it.
	Quote struct {
		Pos  form.Pos
		Form form.Form
	}

	// TraceRun is (trace-run expr): evaluates expr and gives back what
	// happened, as data, whether it worked or failed.
	TraceRun struct {
		Pos  form.Pos
		Expr Expr
	}

	// Contract is a Goal Contract: what a solution must take and give, the
	// examples it must reproduce, and the conditions its result must meet.
	Contract struct {
		Pos         form.Pos
		Inputs      []Param
		Output      Param
		Requires    []Condition // over the inputs alone: what the contract accepts
		Examples    Expr        // a list of maps, or nil
		Constraints []Condition
		Properties  []Condition
		Objective   *Objective
	}

	// MapLit is { :key value ... }.
	MapLit struct {
		Pos     form.Pos
		Entries []Entry
	}

	// VectorLit is [ value ... ].
	VectorLit struct {
		Pos   form.Pos
		Items []Expr
	}
)

// Condition is one constraint or property of a contract, with its source
// kept so that a failure can show it.
type Condition struct {
	Expr   Expr
	Source form.Form
}

// Objective is what a contract asks to be made as small as possible.
type Objective struct {
	Pos    form.Pos
	Metric string // "calls"
}

// Binding is one name in a let.
type Binding struct {
	Param
	Value Expr
}

// Output is one named result of a flow.
type Output struct {
	Param
	Value Expr
}

// Entry is one key of a map literal.
type Entry struct {
	Pos   form.Pos
	Key   string
	Value Expr
}

// Action is an operation declared on a type.
type Action struct {
	Pos    form.Pos
	Name   string
	Params []Param
	Body   Expr
}

func (e *Literal) At() form.Pos   { return e.Form.Pos() }
func (e *Name) At() form.Pos      { return e.Pos }
func (e *Call) At() form.Pos      { return e.Pos }
func (e *Let) At() form.Pos       { return e.Pos }
func (e *If) At() form.Pos        { return e.Pos }
func (e *And) At() form.Pos       { return e.Pos }
func (e *Or) At() form.Pos        { return e.Pos }
func (e *Fn) At() form.Pos        { return e.Pos }
func (e *Pipe) At() form.Pos      { return e.Pos }
func (e *Flow) At() form.Pos      { return e.Pos }
func (e *TypeDecl) At() form.Pos  { return e.Pos }
func (e *Set) At() form.Pos       { return e.Pos }
func (e *Ref) At() form.Pos       { return e.Pos }
func (e *Quote) At() form.Pos     { return e.Pos }
func (e *TraceRun) At() form.Pos  { return e.Pos }
func (e *Contract) At() form.Pos  { return e.Pos }
func (e *MapLit) At() form.Pos    { return e.Pos }
func (e *VectorLit) At() form.Pos { return e.Pos }
