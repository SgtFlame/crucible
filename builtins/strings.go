package builtins

import (
	"fmt"
	"strings"

	"github.com/SgtFlame/crucible/value"
)

func (r registry) strings() {
	r.def(str, "str")
	r.def(split, "split")
	r.def(join, "join")
	r.def(text1(strings.ToUpper), "upper")
	r.def(text1(strings.ToLower), "lower")
	r.def(text1(strings.TrimSpace), "trim")
	r.def(text2(strings.HasPrefix), "starts-with?")
	r.def(text2(strings.HasSuffix), "ends-with?")
	r.def(replace, "replace")
}

func texts(args []value.Value, n int) ([]string, error) {
	if err := want(args, n); err != nil {
		return nil, err
	}
	out := make([]string, n)
	for i, a := range args {
		s, ok := a.(value.String)
		if !ok {
			return nil, fmt.Errorf("argument %d is %s, not a string", i+1, describe(a))
		}
		out[i] = string(s)
	}
	return out, nil
}

func text1(fn func(string) string) func([]value.Value) (value.Value, error) {
	return func(args []value.Value) (value.Value, error) {
		s, err := texts(args, 1)
		if err != nil {
			return nil, err
		}
		return value.String(fn(s[0])), nil
	}
}

func text2(fn func(a, b string) bool) func([]value.Value) (value.Value, error) {
	return func(args []value.Value) (value.Value, error) {
		s, err := texts(args, 2)
		if err != nil {
			return nil, err
		}
		return value.Bool(fn(s[0], s[1])), nil
	}
}

// str writes its arguments one after another as a string. A string goes in
// as it is; anything else as it prints.
func str(args []value.Value) (value.Value, error) {
	var sb strings.Builder
	for _, a := range args {
		sb.WriteString(a.String())
	}
	return value.String(sb.String()), nil
}

// split cuts a string at every separator.
func split(args []value.Value) (value.Value, error) {
	s, err := texts(args, 2)
	if err != nil {
		return nil, err
	}
	if s[1] == "" {
		return nil, fmt.Errorf("the separator is empty")
	}
	out := &value.List{}
	for _, part := range strings.Split(s[0], s[1]) {
		out.Items = append(out.Items, value.String(part))
	}
	return out, nil
}

// join writes the items of a list with a separator between them.
func join(args []value.Value) (value.Value, error) {
	if err := want(args, 2); err != nil {
		return nil, err
	}
	l, ok := args[0].(*value.List)
	if !ok {
		return nil, fmt.Errorf("argument 1 is %s, not a list", describe(args[0]))
	}
	sep, ok := args[1].(value.String)
	if !ok {
		return nil, fmt.Errorf("argument 2 is %s, not a string", describe(args[1]))
	}
	parts := make([]string, len(l.Items))
	for i, it := range l.Items {
		parts[i] = it.String()
	}
	return value.String(strings.Join(parts, string(sep))), nil
}

// replace swaps every occurrence of one string for another.
func replace(args []value.Value) (value.Value, error) {
	s, err := texts(args, 3)
	if err != nil {
		return nil, err
	}
	if s[1] == "" {
		return nil, fmt.Errorf("the text to replace is empty")
	}
	return value.String(strings.ReplaceAll(s[0], s[1], s[2])), nil
}
