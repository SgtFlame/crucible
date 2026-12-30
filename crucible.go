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
	"fmt"
	"io"

	"github.com/SgtFlame/crucible/ast"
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
