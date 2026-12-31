// Package worker serves the language to another program over a pipe: one
// request a line in, one answer a line out, both JSON. It is how a host
// runs code it does not trust in a process of its own, which it may limit
// and end.
//
// Every request is answered from a new interpreter, so no request sees
// what another defined. A request names what to do:
//
//	run       check the program and, with no problems, run it
//	check     check the program without running it
//	format    give each source in the standard layout
//	builtins  describe the functions every program starts with
//
// The process ends itself, with exit code 3, when its heap passes
// Limits.Memory or a request takes longer than Limits.Timeout and does not
// stop when asked. A host should still end it from outside when it must.
package worker

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"runtime/debug"
	"runtime/metrics"
	"strings"
	"sync/atomic"
	"time"

	"github.com/SgtFlame/crucible"
	"github.com/SgtFlame/crucible/form"
)

// Version is the protocol's version, given in the first line a worker
// writes and raised when a request or an answer changes its meaning.
const Version = 1

// ExitLimit is the exit code of a worker that ended itself at a limit.
const ExitLimit = 3

// Limits are what a worker holds itself to. Zero is no limit.
type Limits struct {
	Memory  int64         // bytes of heap
	Timeout time.Duration // for one request
	// MaxRequest is the most bytes one request line may have; 0 is 8 MiB.
	MaxRequest int
}

// Source is one module of a program.
type Source struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// Request is one line a host writes.
type Request struct {
	ID      string   `json:"id"`
	Op      string   `json:"op"`
	Sources []Source `json:"sources,omitempty"`
	// Call, for run, is one more expression evaluated after the program,
	// whose value is the result.
	Call string `json:"call,omitempty"`
	// Steps and Cells are the run's budget; 0 is no limit.
	Steps int64 `json:"steps,omitempty"`
	Cells int64 `json:"cells,omitempty"`
	// Trace, for run, asks for a line for every call, up to this many
	// bytes; what is beyond is dropped and Truncated set.
	Trace int `json:"trace,omitempty"`
}

// Problem is a mistake with its place.
type Problem struct {
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	Col     int    `json:"col,omitempty"`
	Message string `json:"message"`
}

// Definition is one name the program defines.
type Definition struct {
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
	File string `json:"file"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
}

// Param is one parameter of a described function.
type Param struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Optional bool   `json:"optional,omitempty"`
}

// Builtin describes one function every program starts with.
type Builtin struct {
	Name      string   `json:"name"`
	Aliases   []string `json:"aliases,omitempty"`
	Summary   string   `json:"summary"`
	Signature string   `json:"signature"`
	Params    []Param  `json:"params,omitempty"`
	More      bool     `json:"more,omitempty"`
	Result    string   `json:"result,omitempty"`
}

// Answer is one line a worker writes.
type Answer struct {
	ID string `json:"id"`
	// Refused says why the request itself could not be taken (not JSON, an
	// op nobody knows). Everything else is then empty.
	Refused string `json:"refused,omitempty"`
	// Problems are the mistakes found without running. With any, a run
	// did not start.
	Problems    []Problem    `json:"problems,omitempty"`
	Definitions []Definition `json:"definitions,omitempty"`
	// Ran says a run started. Value is then its result as the language
	// prints it, or Error why it stopped; Halted says it was stopped at a
	// limit of its budget or its time rather than by a mistake of its own.
	Ran       bool     `json:"ran,omitempty"`
	Value     string   `json:"value,omitempty"`
	Error     *Problem `json:"error,omitempty"`
	Halted    bool     `json:"halted,omitempty"`
	Steps     int64    `json:"steps,omitempty"`
	Cells     int64    `json:"cells,omitempty"`
	Trace     string   `json:"trace,omitempty"`
	Truncated bool     `json:"truncated,omitempty"`
	// Formatted is each source in the standard layout, in order.
	Formatted []Source  `json:"formatted,omitempty"`
	Builtins  []Builtin `json:"builtins,omitempty"`
}

// Hello is the first line a worker writes, before any request.
type Hello struct {
	Crucible int `json:"crucible"` // the protocol's version
}

// capped keeps the first max bytes written to it.
type capped struct {
	sb        strings.Builder
	max       int
	truncated bool
}

func (c *capped) Write(p []byte) (int, error) {
	if room := c.max - c.sb.Len(); room < len(p) {
		c.truncated = true
		if room > 0 {
			c.sb.Write(p[:room])
		}
		return len(p), nil
	}
	return c.sb.Write(p)
}

// Serve answers requests from r on w until r ends, and returns the first
// error of reading or writing. It never panics on a request.
func Serve(r io.Reader, w io.Writer, l Limits) error {
	if l.MaxRequest <= 0 {
		l.MaxRequest = 8 << 20
	}
	var busy atomic.Int64 // when the request in hand started, in ns; 0 for none
	if l.Memory > 0 || l.Timeout > 0 {
		if l.Memory > 0 {
			debug.SetMemoryLimit(l.Memory / 2)
		}
		go watch(l, &busy)
	}
	out := bufio.NewWriter(w)
	write := func(v any) error {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		if _, err = out.Write(append(b, '\n')); err != nil {
			return err
		}
		return out.Flush()
	}
	if err := write(Hello{Crucible: Version}); err != nil {
		return err
	}
	in := bufio.NewReaderSize(r, 1<<16)
	for {
		line, tooLong, err := readLine(in, l.MaxRequest)
		if err == io.EOF && len(line) == 0 && !tooLong {
			return nil
		}
		if err != nil && err != io.EOF {
			return err
		}
		var a Answer
		var req Request
		switch {
		case tooLong:
			a.Refused = "the request is too long"
		case json.Unmarshal(line, &req) != nil:
			a.Refused = "the request is not JSON"
		default:
			busy.Store(time.Now().UnixNano())
			a = Do(req, l.Timeout)
			busy.Store(0)
		}
		if werr := write(a); werr != nil {
			return werr
		}
		if err == io.EOF {
			return nil
		}
	}
}

// readLine reads one line of at most max bytes; a longer one is read to
// its end and reported.
func readLine(in *bufio.Reader, max int) (line []byte, tooLong bool, err error) {
	for {
		part, err := in.ReadSlice('\n')
		if !tooLong {
			line = append(line, part...)
			if len(line) > max {
				line, tooLong = nil, true
			}
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		return line, tooLong, err
	}
}

// watch ends the process when it passes its heap, or when a request has
// run for a second past its time, which a run that honours its context
// never does.
func watch(l Limits, busy *atomic.Int64) {
	sample := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	for range time.Tick(20 * time.Millisecond) {
		if l.Memory > 0 {
			metrics.Read(sample)
			if sample[0].Value.Kind() == metrics.KindUint64 && sample[0].Value.Uint64() > uint64(l.Memory) {
				os.Exit(ExitLimit)
			}
		}
		if s := busy.Load(); l.Timeout > 0 && s != 0 && time.Since(time.Unix(0, s)) > l.Timeout+time.Second {
			os.Exit(ExitLimit)
		}
	}
}

func problemOf(p crucible.Problem) Problem {
	return Problem{File: p.File, Line: p.Line, Col: p.Col, Message: p.Message}
}

// Do answers one request, giving a run at most timeout (0: no limit).
func Do(req Request, timeout time.Duration) (a Answer) {
	a.ID = req.ID
	defer func() {
		if r := recover(); r != nil {
			a = Answer{ID: req.ID, Refused: "internal error in the worker"}
		}
	}()
	switch req.Op {
	case "builtins":
		for _, d := range crucible.Builtins() {
			b := Builtin{Name: d.Name, Aliases: d.Aliases, Summary: d.Summary, Signature: d.Signature(), More: d.More, Result: d.Result}
			for _, p := range d.Params {
				b.Params = append(b.Params, Param{Name: p.Name, Type: p.Type, Optional: p.Optional})
			}
			a.Builtins = append(a.Builtins, b)
		}
		return a
	case "format":
		for _, s := range req.Sources {
			text, err := form.Format(s.Name, s.Text)
			if err != nil {
				a.Problems = append(a.Problems, problemOf(crucible.AsProblem(err)))
				text = s.Text
			}
			a.Formatted = append(a.Formatted, Source{Name: s.Name, Text: text})
		}
		return a
	case "check", "run":
	default:
		a.Refused = "there is no op " + req.Op
		return a
	}
	opts := []crucible.Option{crucible.WithBudget(crucible.Budget{Steps: req.Steps, Cells: req.Cells})}
	var trace *capped
	if req.Op == "run" && req.Trace > 0 {
		trace = &capped{max: req.Trace}
		opts = append(opts, crucible.WithTrace(trace))
	}
	in := crucible.New(opts...)
	sources := make([]crucible.Source, len(req.Sources))
	for i, s := range req.Sources {
		sources[i] = crucible.Source{Name: s.Name, Text: s.Text}
	}
	p := in.Read(sources)
	for _, pr := range p.Problems {
		a.Problems = append(a.Problems, problemOf(pr))
	}
	for _, d := range p.Definitions {
		a.Definitions = append(a.Definitions, Definition{Name: d.Name, Type: d.Type, File: d.File, Line: d.Line, Col: d.Col})
	}
	if req.Op == "check" || len(a.Problems) > 0 {
		return a
	}
	ctx := context.Background()
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	a.Ran = true
	v, err := in.RunProgram(ctx, p, req.Call)
	used := in.Used()
	a.Steps, a.Cells = used.Steps, used.Cells
	if trace != nil {
		a.Trace, a.Truncated = trace.sb.String(), trace.truncated
	}
	if err != nil {
		e := problemOf(crucible.AsProblem(err))
		a.Error = &e
		a.Halted = in.Halted()
		return a
	}
	a.Value = v.String()
	return a
}
