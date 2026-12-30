// Package value holds what a Crucible program computes with.
package value

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/SgtFlame/crucible/form"
)

// Value is a result. Values never change once made.
type Value interface {
	// Type is the name a program would write for this value's type.
	Type() string
	// String is how the value prints as a program's result.
	String() string
}

type (
	Int    int64
	Float  float64
	String string
	Bool   bool
	// Nil is the absence of a value, such as an if with no else whose
	// condition was false.
	Nil struct{}
)

func (Int) Type() string    { return "int64" }
func (Float) Type() string  { return "float64" }
func (String) Type() string { return "string" }
func (Bool) Type() string   { return "bool" }
func (Nil) Type() string    { return "nil" }

func (v Int) String() string    { return strconv.FormatInt(int64(v), 10) }
func (v Float) String() string  { return fmt.Sprintf("%f", float64(v)) }
func (v String) String() string { return string(v) }
func (v Bool) String() string   { return strconv.FormatBool(bool(v)) }
func (Nil) String() string      { return "nil" }

// Keyword is a key used as a value, such as :name.
type Keyword string

func (Keyword) Type() string     { return "keyword" }
func (k Keyword) String() string { return ":" + string(k) }

// Repr prints a value as it would be written in source, so a string keeps
// its quotes. It is used for values inside maps, lists and records.
func Repr(v Value) string {
	if s, ok := v.(String); ok {
		return form.Quote(string(s))
	}
	return v.String()
}

// List is an ordered run of values.
type List struct{ Items []Value }

func (*List) Type() string { return "list" }
func (l *List) String() string {
	parts := make([]string, len(l.Items))
	for i, it := range l.Items {
		parts[i] = Repr(it)
	}
	return "[" + strings.Join(parts, " ") + "]"
}

// Map holds named values in the order they were given.
type Map struct {
	keys []string
	vals map[string]Value
}

// NewMap makes an empty map.
func NewMap() *Map { return &Map{vals: map[string]Value{}} }

// Set adds a key, or replaces its value and keeps its place.
func (m *Map) Set(key string, v Value) {
	if _, ok := m.vals[key]; !ok {
		m.keys = append(m.keys, key)
	}
	m.vals[key] = v
}

// Get returns the value under key.
func (m *Map) Get(key string) (Value, bool) {
	v, ok := m.vals[key]
	return v, ok
}

// Keys returns the keys in order. The caller must not change the slice.
func (m *Map) Keys() []string { return m.keys }

func (*Map) Type() string { return "map" }
func (m *Map) String() string {
	if len(m.keys) == 0 {
		return "{}"
	}
	var sb strings.Builder
	sb.WriteString("{")
	for _, k := range m.keys {
		sb.WriteString(" :" + k + " " + Repr(m.vals[k]))
	}
	sb.WriteString(" }")
	return sb.String()
}

// Field is one member of a record type.
type Field struct {
	Name string
	Type *form.Type
}

// Record is a value of a declared type.
type Record struct {
	TypeName string
	Fields   []Field
	Values   []Value
}

// Get returns the member called name.
func (r *Record) Get(name string) (Value, bool) {
	for i, f := range r.Fields {
		if f.Name == name {
			return r.Values[i], true
		}
	}
	return nil, false
}

// With returns a copy of the record with one member replaced.
func (r *Record) With(name string, v Value) (*Record, bool) {
	for i, f := range r.Fields {
		if f.Name == name {
			out := *r
			out.Values = append([]Value(nil), r.Values...)
			out.Values[i] = v
			return &out, true
		}
	}
	return nil, false
}

func (r *Record) Type() string { return r.TypeName }

// String prints the record as the call that would make it.
func (r *Record) String() string {
	var sb strings.Builder
	sb.WriteString("(" + r.TypeName)
	for _, v := range r.Values {
		sb.WriteString(" " + Repr(v))
	}
	sb.WriteString(")")
	return sb.String()
}

// Code is a piece of a program held as a value.
type Code struct{ Form form.Form }

func (Code) Type() string     { return "form" }
func (c Code) String() string { return c.Form.String() }

// FromForm turns a piece of code into the value a program sees when it
// takes code apart. Numbers, strings, booleans and keys become themselves;
// names, lists, vectors and maps stay code.
func FromForm(f form.Form) Value {
	switch f := f.(type) {
	case *form.Int:
		return Int(f.Value)
	case *form.Float:
		return Float(f.Value)
	case *form.String:
		return String(f.Value)
	case *form.Bool:
		return Bool(f.Value)
	case *form.Keyword:
		if f.Type == nil {
			return Keyword(f.Name)
		}
	}
	return Code{Form: f}
}

// ToForm turns a value into the code that writes it, for building code from
// values. A function or a flow has no such code.
func ToForm(v Value) (form.Form, error) {
	switch v := v.(type) {
	case Int:
		return &form.Int{Value: int64(v)}, nil
	case Float:
		return &form.Float{Value: float64(v)}, nil
	case String:
		return &form.String{Value: string(v)}, nil
	case Bool:
		return &form.Bool{Value: bool(v)}, nil
	case Keyword:
		return &form.Keyword{Name: string(v)}, nil
	case Code:
		return v.Form, nil
	case *List:
		out := &form.Vector{}
		for _, it := range v.Items {
			f, err := ToForm(it)
			if err != nil {
				return nil, err
			}
			out.Items = append(out.Items, f)
		}
		return out, nil
	case *Map:
		out := &form.Map{}
		for _, k := range v.keys {
			f, err := ToForm(v.vals[k])
			if err != nil {
				return nil, err
			}
			out.Items = append(out.Items, &form.Keyword{Name: k}, f)
		}
		return out, nil
	case *Record:
		out := &form.List{Items: []form.Form{&form.Symbol{Name: v.TypeName}}}
		for _, it := range v.Values {
			f, err := ToForm(it)
			if err != nil {
				return nil, err
			}
			out.Items = append(out.Items, f)
		}
		return out, nil
	}
	return nil, fmt.Errorf("%s (%s) cannot be written as code", Repr(v), v.Type())
}

// Builtin is a function written in Go.
type Builtin struct {
	Name string
	Fn   func(args []Value) (Value, error)
	Doc  Doc
}

func (*Builtin) Type() string     { return "function" }
func (b *Builtin) String() string { return "<function " + b.Name + ">" }

// Equal reports whether two values are the same.
func Equal(a, b Value) bool {
	switch a := a.(type) {
	case Int:
		switch b := b.(type) {
		case Int:
			return a == b
		case Float:
			return Float(a) == b
		}
	case Float:
		switch b := b.(type) {
		case Float:
			return a == b
		case Int:
			return a == Float(b)
		}
	case String:
		b, ok := b.(String)
		return ok && a == b
	case Bool:
		b, ok := b.(Bool)
		return ok && a == b
	case Keyword:
		b, ok := b.(Keyword)
		return ok && a == b
	case Nil:
		_, ok := b.(Nil)
		return ok
	case *List:
		b, ok := b.(*List)
		if !ok || len(a.Items) != len(b.Items) {
			return false
		}
		for i := range a.Items {
			if !Equal(a.Items[i], b.Items[i]) {
				return false
			}
		}
		return true
	case *Map:
		b, ok := b.(*Map)
		if !ok || len(a.keys) != len(b.keys) {
			return false
		}
		for _, k := range a.keys {
			bv, ok := b.vals[k]
			if !ok || !Equal(a.vals[k], bv) {
				return false
			}
		}
		return true
	case *Record:
		b, ok := b.(*Record)
		if !ok || a.TypeName != b.TypeName || len(a.Values) != len(b.Values) {
			return false
		}
		for i := range a.Values {
			if !Equal(a.Values[i], b.Values[i]) {
				return false
			}
		}
		return true
	case Code:
		b, ok := b.(Code)
		return ok && a.Form.String() == b.Form.String()
	}
	return a == b
}
