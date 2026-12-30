package builtins

import (
	"fmt"

	"github.com/SgtFlame/crucible/form"
	"github.com/SgtFlame/crucible/value"
)

// The functions here take code apart and build it. Code is a value like any
// other: first, rest, nth, len, append, concat and reverse work on a piece
// of code that is a list, exactly as they do on a list.
func (r registry) code() {
	r.def(kind, "kind")
	r.def(typeOf, "type-of")
	r.def(symbol, "symbol")
	r.def(name, "name")
	r.def(typeName, "declared-type")
	r.def(code, "code")
	r.def(vector, "code-vector")
}

// kind says what a value is as a piece of code: "list", "vector", "map",
// "symbol", "keyword", "int", "float", "string" or "bool".
func kind(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	switch a := args[0].(type) {
	case value.Int:
		return value.String("int"), nil
	case value.Float:
		return value.String("float"), nil
	case value.String:
		return value.String("string"), nil
	case value.Bool:
		return value.String("bool"), nil
	case value.Keyword:
		return value.String("keyword"), nil
	case value.Code:
		switch a.Form.(type) {
		case *form.List:
			return value.String("list"), nil
		case *form.Vector:
			return value.String("vector"), nil
		case *form.Map:
			return value.String("map"), nil
		case *form.Symbol:
			return value.String("symbol"), nil
		case *form.Keyword:
			return value.String("keyword"), nil
		}
	}
	return nil, fmt.Errorf("argument 1 is %s, not a piece of code", describe(args[0]))
}

// typeOf is the name of a value's type.
func typeOf(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	return value.String(args[0].Type()), nil
}

// symbol makes a name from a string, with an optional type: (symbol "n" "int64").
func symbol(args []value.Value) (value.Value, error) {
	if len(args) != 1 && len(args) != 2 {
		return nil, fmt.Errorf("takes a name and an optional type")
	}
	text := ""
	for i, a := range args {
		s, ok := a.(value.String)
		if !ok {
			return nil, fmt.Errorf("argument %d is %s, not a string", i+1, describe(a))
		}
		if i == 1 {
			text += ":"
		}
		text += string(s)
	}
	forms, err := form.Read("", text)
	if err != nil || len(forms) != 1 {
		return nil, fmt.Errorf("%q is not a name", text)
	}
	if _, ok := forms[0].(*form.Symbol); !ok {
		return nil, fmt.Errorf("%q is not a name", text)
	}
	return value.Code{Form: forms[0]}, nil
}

func named(v value.Value) (string, *form.Type, bool) {
	switch a := v.(type) {
	case value.Keyword:
		return string(a), nil, true
	case value.Code:
		switch f := a.Form.(type) {
		case *form.Symbol:
			return f.Name, f.Type, true
		case *form.Keyword:
			return f.Name, f.Type, true
		}
	}
	return "", nil, false
}

// name is the text of a symbol or a keyword, without its type.
func name(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	n, _, ok := named(args[0])
	if !ok {
		return nil, fmt.Errorf("argument 1 is %s, not a name", describe(args[0]))
	}
	return value.String(n), nil
}

// typeName is the type written after a name's colon, or "" when none is.
func typeName(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	_, t, ok := named(args[0])
	if !ok {
		return nil, fmt.Errorf("argument 1 is %s, not a name", describe(args[0]))
	}
	return value.String(t.String()), nil
}

func forms(args []value.Value) ([]form.Form, error) {
	out := make([]form.Form, len(args))
	for i, a := range args {
		f, err := value.ToForm(a)
		if err != nil {
			return nil, fmt.Errorf("argument %d: %w", i+1, err)
		}
		out[i] = f
	}
	return out, nil
}

// code builds a list of code from its arguments: (code (quote add) 1 2) is
// the code (add 1 2).
func code(args []value.Value) (value.Value, error) {
	items, err := forms(args)
	if err != nil {
		return nil, err
	}
	return value.Code{Form: &form.List{Items: items}}, nil
}

// vector builds a vector of code, such as a parameter list.
func vector(args []value.Value) (value.Value, error) {
	items, err := forms(args)
	if err != nil {
		return nil, err
	}
	return value.Code{Form: &form.Vector{Items: items}}, nil
}
