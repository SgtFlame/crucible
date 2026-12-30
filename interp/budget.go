package interp

import (
	"github.com/SgtFlame/crucible/form"
	"github.com/SgtFlame/crucible/value"
)

// Budget is the most a run may use. A zero limit is no limit.
//
// A step is one call of a function, a built-in, a flow, a type or an
// action; map, filter and reduce take one for each item.
//
// A cell is one item of a list, one entry of a map, one member of a record
// or 64 bytes of a string that the run made. Cells are counted as they are
// made and never given back, so the count is the same on every run of the
// same program and does not depend on when memory is freed.
type Budget struct {
	Steps int64
	Cells int64
}

// Usage is what a run used.
type Usage struct {
	Steps int64
	Cells int64
}

// WithBudget stops a run that passes b.
func WithBudget(b Budget) Option { return func(in *Interp) { in.budget = b } }

// Used gives what the last run used, whether it finished or was stopped.
func (in *Interp) Used() Usage { return in.used }

// halt stops the run for good: unlike an ordinary error, trace-run and
// check do not turn it into a result, so code under test cannot outlast
// its limits by wrapping itself.
func (in *Interp) halt(pos form.Pos, format string, args ...any) error {
	if in.halted == nil {
		in.halted = form.Errorf(pos, format, args...)
	}
	return in.halted
}

// step counts one call.
func (in *Interp) step(pos form.Pos) error {
	if in.halted != nil {
		return in.halted
	}
	if in.ctx != nil {
		if err := in.ctx.Err(); err != nil {
			return in.halt(pos, "stopped: %v", err)
		}
	}
	in.used.Steps++
	if in.budget.Steps > 0 && in.used.Steps > in.budget.Steps {
		return in.halt(pos, "the run passed its limit of %d steps", in.budget.Steps)
	}
	return nil
}

// made counts the cells of a value the run has just made.
func (in *Interp) made(pos form.Pos, v value.Value) error {
	var n int64
	switch v := v.(type) {
	case *value.List:
		n = int64(len(v.Items))
	case *value.Map:
		n = int64(len(v.Keys()))
	case *value.Record:
		n = int64(len(v.Fields))
	case value.String:
		n = int64(len(v))/64 + 1
	case value.Code:
		n = 1
	default:
		return nil
	}
	in.used.Cells += n
	if in.budget.Cells > 0 && in.used.Cells > in.budget.Cells {
		return in.halt(pos, "the run passed its limit of %d cells of memory", in.budget.Cells)
	}
	return nil
}

// Halted tells whether the last run was stopped for good at a limit.
func (in *Interp) Halted() bool { return in.halted != nil }
