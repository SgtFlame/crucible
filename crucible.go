// Package crucible runs programs written in the Crucible language.
//
// The work is done by four packages, each using only the ones before it:
//
//	form      source text read into lists, vectors, maps and atoms
//	ast       forms given meaning: a module of statements and expressions
//	value     what a program computes with
//	builtins  the functions every program starts with
//	interp    checks a module and runs it
//
// Most callers need only Run. An Interpreter keeps what earlier modules
// defined, for running several in turn.
package crucible

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"

	"github.com/SgtFlame/crucible/ast"
	"github.com/SgtFlame/crucible/form"
	"github.com/SgtFlame/crucible/interp"
	"github.com/SgtFlame/crucible/value"
)

// Run parses and runs one module and returns the printed form of the value
// of its last run statement. name is used in error messages.
func Run(ctx context.Context, name, source string) (string, error) {
	v, err := New().Run(ctx, name, source)
	if err != nil {
		return "", err
	}
	return v.String(), nil
}

// Interpreter runs modules one after another. Each sees the definitions of
// those before it.
type Interpreter struct{ in *interp.Interp }

// Option changes how an Interpreter runs.
type Option = interp.Option

// WithTrace writes a line for every call and its result to w.
func WithTrace(w io.Writer) Option { return interp.WithTrace(w) }

// New makes an interpreter.
func New(opts ...Option) *Interpreter { return &Interpreter{in: interp.New(opts...)} }

// Run parses, checks and runs one module, and returns the value of its
// last run statement. A mistake in the program comes back as an error that
// says where it is; Run does not panic on any input.
func (i *Interpreter) Run(ctx context.Context, name, source string) (v value.Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			v, err = nil, fmt.Errorf("%s: internal error in the interpreter: %v", name, r)
		}
	}()
	m, err := ast.Parse(name, source)
	if err != nil {
		return nil, err
	}
	return i.in.Run(ctx, m)
}

// Budget is the most a run may use; see interp.Budget.
type Budget = interp.Budget

// Usage is what a run used.
type Usage = interp.Usage

// WithBudget stops a run that passes b, with an error that says which
// limit and where the program was. Code under test cannot catch it.
func WithBudget(b Budget) Option { return interp.WithBudget(b) }

// Used gives the steps and cells of the last run, finished or stopped.
func (i *Interpreter) Used() Usage { return i.in.Used() }

// Problem is one mistake in a source text.
type Problem struct {
	File    string
	Line    int // from 1
	Col     int // from 1
	Message string
}

func (p Problem) String() string {
	return fmt.Sprintf("%s:%d:%d: %s", p.File, p.Line, p.Col, p.Message)
}

// Check reads and checks a module without running it, and returns every
// mistake it can find, in the order they stand in the text: each statement
// that is not written correctly, and each name and type that nothing
// defines. A text that cannot be read (a string or a bracket never closed)
// gives that one problem. No problems means Run would start the program.
func Check(name, source string) []Problem { return New().Check(name, source) }

// Check is the package's Check for a module that may use what this
// interpreter's earlier modules defined. It defines nothing.
func (i *Interpreter) Check(name, source string) (problems []Problem) {
	defer func() {
		if r := recover(); r != nil {
			problems = append(problems, Problem{File: name, Line: 1, Col: 1, Message: fmt.Sprintf("internal error in the checker: %v", r)})
		}
	}()
	forms, err := form.Read(name, source)
	if err != nil {
		return []Problem{problem(name, err)}
	}
	m, errs := ast.AnalyzeAll(name, forms)
	if m != nil {
		errs = append(errs, i.in.CheckAll(m)...)
	}
	for _, e := range errs {
		problems = append(problems, problem(name, e))
	}
	sort.SliceStable(problems, func(a, b int) bool {
		if problems[a].Line != problems[b].Line {
			return problems[a].Line < problems[b].Line
		}
		return problems[a].Col < problems[b].Col
	})
	return problems
}

func problem(name string, err error) Problem {
	var fe *form.Error
	if errors.As(err, &fe) {
		return Problem{File: fe.Pos.File, Line: fe.Pos.Line, Col: fe.Pos.Col, Message: fe.Msg}
	}
	return Problem{File: name, Line: 1, Col: 1, Message: err.Error()}
}

// Doc describes a function: what it does, what it takes and what it gives.
type Doc = value.Doc

// Builtins describes every function a program starts with, sorted by name,
// for an editor's completion, a catalogue of nodes or a model's prompt. An
// operator such as + is listed under its word, add.
func Builtins() []Doc { return interp.Docs() }
