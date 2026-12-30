// Package crucible runs programs written in the Crucible language.
//
// The work is done by these packages, each using only the ones before it:
//
//	form      source text read into lists, vectors, maps and atoms
//	ast       forms given meaning: a module of statements and expressions
//	value     what a program computes with
//	builtins  the functions every program starts with
//	interp    checks a module and runs it
//	worker    serves all of it to a host program over a pipe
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

// Source is one module's text with the name used in messages.
type Source struct {
	Name string
	Text string
}

// Definition is one name a program defines, for an outline.
type Definition struct {
	Name string
	Type string // as written: int64, function, list[string], contract ...
	File string
	Line int
	Col  int
}

// Program is several modules that make one program: each may use what any
// other defines, and no name is defined twice. They run in the order
// given, so a definition whose value is worked out when it is defined can
// only call what an earlier module, or its own, defines.
type Program struct {
	modules []*ast.Module
	// Problems is every mistake found without running, in the order of
	// the sources and then of their text. A program with problems does
	// not run.
	Problems []Problem
	// Definitions is what the program defines, in the same order.
	Definitions []Definition
}

// Read reads and checks the modules of a program on i, without running
// anything. The interpreter should be a new one.
func (i *Interpreter) Read(sources []Source) (p *Program) {
	p = &Program{}
	defer func() {
		if r := recover(); r != nil {
			p.modules = nil
			p.Problems = append(p.Problems, Problem{Line: 1, Col: 1, Message: fmt.Sprintf("internal error in the checker: %v", r)})
		}
	}()
	perFile := make([][]Problem, len(sources))
	mods := make([]*ast.Module, len(sources))
	for n, s := range sources {
		forms, err := form.Read(s.Name, s.Text)
		if err != nil {
			perFile[n] = []Problem{problem(s.Name, err)}
			continue
		}
		m, errs := ast.AnalyzeAll(s.Name, forms)
		for _, e := range errs {
			perFile[n] = append(perFile[n], problem(s.Name, e))
		}
		if m != nil {
			mods[n] = m
			i.in.Declare(m)
		}
	}
	for n, m := range mods {
		if m == nil {
			continue
		}
		for _, e := range i.in.CheckAll(m) {
			perFile[n] = append(perFile[n], problem(sources[n].Name, e))
		}
		for _, s := range m.Stmts {
			if d, ok := s.(*ast.Def); ok {
				typ := ""
				if d.Type != nil {
					typ = d.Type.String()
				}
				p.Definitions = append(p.Definitions, Definition{Name: d.Name, Type: typ, File: d.Pos.File, Line: d.Pos.Line, Col: d.Pos.Col})
			}
		}
	}
	for n := range perFile {
		ps := perFile[n]
		sort.SliceStable(ps, func(a, b int) bool {
			if ps[a].Line != ps[b].Line {
				return ps[a].Line < ps[b].Line
			}
			return ps[a].Col < ps[b].Col
		})
		p.Problems = append(p.Problems, ps...)
	}
	if len(p.Problems) == 0 {
		for _, m := range mods {
			if m != nil {
				p.modules = append(p.modules, m)
			}
		}
	}
	return p
}

// RunProgram runs a program that Read found no problems in, as one run
// with one budget, and returns the value of its last run statement. then,
// when not empty, is one more expression evaluated after everything else,
// whose value is returned instead: how a function of the program is called.
func (i *Interpreter) RunProgram(ctx context.Context, p *Program, then string) (v value.Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			v, err = nil, fmt.Errorf("internal error in the interpreter: %v", r)
		}
	}()
	if len(p.Problems) > 0 {
		pr := p.Problems[0]
		return nil, &form.Error{Pos: form.Pos{File: pr.File, Line: pr.Line, Col: pr.Col}, Msg: pr.Message}
	}
	mods := p.modules
	if then != "" {
		if fs, err := form.Read("call", then); err != nil {
			return nil, err
		} else if len(fs) != 1 {
			return nil, fmt.Errorf("call: one expression is needed, and there are %d", len(fs))
		}
		m, err := ast.Parse("call", "(module call) (run "+then+"\n)")
		if err != nil {
			return nil, err
		}
		mods = append(append([]*ast.Module{}, mods...), m)
	}
	return i.in.RunAll(ctx, mods)
}

// AsProblem gives an error of a run as a problem with its place.
func AsProblem(err error) Problem { return problem("", err) }

// Halted tells whether the last run was stopped at a limit (its budget, or
// its context ending) rather than by finishing or by a mistake of its own.
func (i *Interpreter) Halted() bool { return i.in.Halted() }
