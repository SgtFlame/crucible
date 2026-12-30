// Package form holds Crucible source as data: the lists, vectors, maps and
// atoms a program is written in, before anything gives them meaning.
//
// Everything later in the pipeline is built from forms, and a running program
// can be handed its own forms (get-definition), which is what the design
// means by "code is data".
package form

import (
	"fmt"
	"strconv"
	"strings"
)

// Pos is a place in a source file. Line and Col count from 1.
type Pos struct {
	File string
	Line int
	Col  int
}

func (p Pos) String() string {
	if p.Line == 0 {
		return p.File
	}
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col)
}

// Error is a problem at a place in the source. Every stage reports its
// errors as one of these, so a message always says where.
type Error struct {
	Pos Pos
	Msg string
}

func (e *Error) Error() string {
	if e.Pos.File == "" && e.Pos.Line == 0 {
		return e.Msg
	}
	return e.Pos.String() + ": " + e.Msg
}

// Errorf makes an Error at pos.
func Errorf(pos Pos, format string, args ...any) *Error {
	return &Error{Pos: pos, Msg: fmt.Sprintf(format, args...)}
}

// Type is a type annotation, such as int64 or list[string].
type Type struct {
	Name   string
	Params []*Type
}

func (t *Type) String() string {
	if t == nil {
		return ""
	}
	if len(t.Params) == 0 {
		return t.Name
	}
	parts := make([]string, len(t.Params))
	for i, p := range t.Params {
		parts[i] = p.String()
	}
	return t.Name + "[" + strings.Join(parts, ",") + "]"
}

// Form is one piece of source.
type Form interface {
	Pos() Pos
	String() string
}

type (
	// Symbol is a name, with the type written after its colon if any:
	// total, n:int64, account.balance, .balance.
	Symbol struct {
		At   Pos
		Name string
		Type *Type
	}
	// Keyword is a name that starts with a colon, used as a key: :inputs,
	// :result:int64.
	Keyword struct {
		At   Pos
		Name string
		Type *Type
	}
	Int struct {
		At    Pos
		Value int64
	}
	Float struct {
		At    Pos
		Value float64
	}
	String struct {
		At    Pos
		Value string
	}
	Bool struct {
		At    Pos
		Value bool
	}
	// List is ( ... ).
	List struct {
		At    Pos
		Items []Form
	}
	// Vector is [ ... ].
	Vector struct {
		At    Pos
		Items []Form
	}
	// Map is { ... }. Items are kept as written, keys and values in turn.
	Map struct {
		At    Pos
		Items []Form
	}
)

func (f *Symbol) Pos() Pos  { return f.At }
func (f *Keyword) Pos() Pos { return f.At }
func (f *Int) Pos() Pos     { return f.At }
func (f *Float) Pos() Pos   { return f.At }
func (f *String) Pos() Pos  { return f.At }
func (f *Bool) Pos() Pos    { return f.At }
func (f *List) Pos() Pos    { return f.At }
func (f *Vector) Pos() Pos  { return f.At }
func (f *Map) Pos() Pos     { return f.At }

func typed(name string, t *Type) string {
	if t == nil {
		return name
	}
	return name + ":" + t.String()
}

func (f *Symbol) String() string  { return typed(f.Name, f.Type) }
func (f *Keyword) String() string { return ":" + typed(f.Name, f.Type) }
func (f *Int) String() string     { return strconv.FormatInt(f.Value, 10) }
func (f *String) String() string  { return Quote(f.Value) }
func (f *Bool) String() string    { return strconv.FormatBool(f.Value) }

// Quote writes s as a string literal the reader reads back to s. Only what
// the reader has an escape for is escaped; every other byte is kept as it is.
func Quote(s string) string {
	var sb strings.Builder
	sb.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '"', '\\':
			sb.WriteByte('\\')
			sb.WriteByte(c)
		case '\n':
			sb.WriteString(`\n`)
		case '\t':
			sb.WriteString(`\t`)
		case '\r':
			sb.WriteString(`\r`)
		default:
			sb.WriteByte(c)
		}
	}
	sb.WriteByte('"')
	return sb.String()
}

func (f *Float) String() string {
	s := strconv.FormatFloat(f.Value, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

func join(items []Form) string {
	parts := make([]string, len(items))
	for i, it := range items {
		parts[i] = it.String()
	}
	return strings.Join(parts, " ")
}

func (f *List) String() string   { return "(" + join(f.Items) + ")" }
func (f *Vector) String() string { return "[" + join(f.Items) + "]" }

func (f *Map) String() string {
	if len(f.Items) == 0 {
		return "{}"
	}
	return "{ " + join(f.Items) + " }"
}
