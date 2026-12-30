// Package builtins holds the functions every Crucible program starts with.
//
// A built-in is a plain Go function over values. To add one, write it here
// and list it in All; anything that needs the running program itself (such
// as get-definition) lives in the interpreter instead.
package builtins

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/SgtFlame/crucible/value"
)

// All returns the built-in functions by name. An operator and its word are
// the same function: + is add, < is lt.
func All() map[string]*value.Builtin {
	r := registry{}
	r.numbers()
	r.collections()
	r.strings()
	r.code()
	return r
}

type registry map[string]*value.Builtin

// def lists fn under each of names. The first is the one errors use.
func (r registry) def(fn func([]value.Value) (value.Value, error), names ...string) {
	name := names[0]
	b := &value.Builtin{Name: name, Fn: func(args []value.Value) (value.Value, error) {
		v, err := fn(args)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return v, nil
	}}
	if text, ok := docs[name]; ok {
		d, err := value.ParseDoc(name, text)
		if err != nil {
			panic(err) // a mistake in docs.go, caught by any test
		}
		d.Aliases = names[1:]
		b.Doc = d
	}
	for _, n := range names {
		r[n] = b
	}
}

func (r registry) numbers() {
	r.def(arith(addInt, func(a, b float64) float64 { return a + b }), "add", "+")
	r.def(arith(subInt, func(a, b float64) float64 { return a - b }), "sub", "-")
	r.def(arith(mulInt, func(a, b float64) float64 { return a * b }), "mul", "*")
	r.def(div, "div", "/")
	r.def(mod, "mod")
	r.def(sqrt, "sqrt")
	r.def(compare(func(c int) bool { return c > 0 }), "gt", ">")
	r.def(compare(func(c int) bool { return c < 0 }), "lt", "<")
	r.def(compare(func(c int) bool { return c >= 0 }), "ge", ">=")
	r.def(compare(func(c int) bool { return c <= 0 }), "le", "<=")
	r.def(equal(true), "eq", "=")
	r.def(equal(false), "ne", "!=")
	r.def(not, "not")
	r.def(toInt, "int")
	r.def(toFloat, "float")
	r.def(fail, "error")
}

func want(args []value.Value, n int) error {
	if len(args) != n {
		return fmt.Errorf("takes %d %s, got %d", n, plural(n, "argument"), len(args))
	}
	return nil
}

// describe shows a value with its type, for an error message.
func describe(v value.Value) string {
	return value.Repr(v) + " (" + v.Type() + ")"
}

func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// numbers reads two numbers. floats is true when either is a decimal, and
// then both are returned as decimals.
func numbers(args []value.Value) (ai, bi int64, af, bf float64, floats bool, err error) {
	if err = want(args, 2); err != nil {
		return
	}
	for i, a := range args {
		switch a.(type) {
		case value.Int:
		case value.Float:
			floats = true
		default:
			err = fmt.Errorf("argument %d is %s, not a number", i+1, describe(a))
			return
		}
	}
	num := func(v value.Value) (int64, float64) {
		if n, ok := v.(value.Int); ok {
			return int64(n), float64(n)
		}
		return 0, float64(v.(value.Float))
	}
	ai, af = num(args[0])
	bi, bf = num(args[1])
	return
}

func arith(ints func(a, b int64) (int64, error), floats func(a, b float64) float64) func([]value.Value) (value.Value, error) {
	return func(args []value.Value) (value.Value, error) {
		ai, bi, af, bf, isFloat, err := numbers(args)
		if err != nil {
			return nil, err
		}
		if isFloat {
			return value.Float(floats(af, bf)), nil
		}
		n, err := ints(ai, bi)
		return value.Int(n), err
	}
}

var errOverflow = fmt.Errorf("the result does not fit in 64 bits")

func addInt(a, b int64) (int64, error) {
	c := a + b
	if (c > a) != (b > 0) {
		return 0, errOverflow
	}
	return c, nil
}

func subInt(a, b int64) (int64, error) {
	c := a - b
	if (c < a) != (b > 0) {
		return 0, errOverflow
	}
	return c, nil
}

func mulInt(a, b int64) (int64, error) {
	if a == 0 || b == 0 {
		return 0, nil
	}
	c := a * b
	if c/b != a || (a == -1 && b == math.MinInt64) || (b == -1 && a == math.MinInt64) {
		return 0, errOverflow
	}
	return c, nil
}

// div divides. Two whole numbers give a whole number, rounded toward zero.
func div(args []value.Value) (value.Value, error) {
	ai, bi, af, bf, isFloat, err := numbers(args)
	if err != nil {
		return nil, err
	}
	if isFloat {
		if bf == 0 {
			return nil, fmt.Errorf("division by zero")
		}
		return value.Float(af / bf), nil
	}
	if bi == 0 {
		return nil, fmt.Errorf("division by zero")
	}
	if ai == math.MinInt64 && bi == -1 {
		return nil, errOverflow
	}
	return value.Int(ai / bi), nil
}

func mod(args []value.Value) (value.Value, error) {
	ai, bi, _, _, isFloat, err := numbers(args)
	if err != nil {
		return nil, err
	}
	if isFloat {
		return nil, fmt.Errorf("takes whole numbers")
	}
	if bi == 0 {
		return nil, fmt.Errorf("division by zero")
	}
	if bi == -1 {
		return value.Int(0), nil
	}
	return value.Int(ai % bi), nil
}

func sqrt(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	var x float64
	switch a := args[0].(type) {
	case value.Int:
		x = float64(a)
	case value.Float:
		x = float64(a)
	default:
		return nil, fmt.Errorf("argument 1 is %s, not a number", describe(a))
	}
	if x < 0 {
		return nil, fmt.Errorf("%s is negative", args[0])
	}
	return value.Float(math.Sqrt(x)), nil
}

// compare orders two numbers or two strings.
func compare(keep func(c int) bool) func([]value.Value) (value.Value, error) {
	return func(args []value.Value) (value.Value, error) {
		if err := want(args, 2); err != nil {
			return nil, err
		}
		if a, ok := args[0].(value.String); ok {
			b, ok := args[1].(value.String)
			if !ok {
				return nil, fmt.Errorf("cannot compare a string with %s", describe(args[1]))
			}
			return value.Bool(keep(strings.Compare(string(a), string(b)))), nil
		}
		ai, bi, af, bf, isFloat, err := numbers(args)
		if err != nil {
			return nil, err
		}
		c := 0
		switch {
		case isFloat && af < bf, !isFloat && ai < bi:
			c = -1
		case isFloat && af > bf, !isFloat && ai > bi:
			c = 1
		}
		return value.Bool(keep(c)), nil
	}
}

func equal(want_ bool) func([]value.Value) (value.Value, error) {
	return func(args []value.Value) (value.Value, error) {
		if err := want(args, 2); err != nil {
			return nil, err
		}
		return value.Bool(value.Equal(args[0], args[1]) == want_), nil
	}
}

func not(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	b, ok := args[0].(value.Bool)
	if !ok {
		return nil, fmt.Errorf("argument 1 is %s, not true or false", describe(args[0]))
	}
	return !b, nil
}

// toInt makes a whole number from a decimal (dropping the fraction) or from
// a string of digits.
func toInt(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	switch a := args[0].(type) {
	case value.Int:
		return a, nil
	case value.Float:
		f := math.Trunc(float64(a))
		if math.IsNaN(f) || f < -9.2233720368547758e18 || f >= 9.2233720368547758e18 {
			return nil, errOverflow
		}
		return value.Int(int64(f)), nil
	case value.String:
		n, err := strconv.ParseInt(strings.TrimSpace(string(a)), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%s is not a whole number", describe(a))
		}
		return value.Int(n), nil
	}
	return nil, fmt.Errorf("argument 1 is %s, not a number or a string", describe(args[0]))
}

// toFloat makes a decimal from a whole number or from a string.
func toFloat(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	switch a := args[0].(type) {
	case value.Float:
		return a, nil
	case value.Int:
		return value.Float(a), nil
	case value.String:
		f, err := strconv.ParseFloat(strings.TrimSpace(string(a)), 64)
		if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
			return nil, fmt.Errorf("%s is not a number", describe(a))
		}
		return value.Float(f), nil
	}
	return nil, fmt.Errorf("argument 1 is %s, not a number or a string", describe(args[0]))
}

// fail stops the program with a message.
func fail(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	s, ok := args[0].(value.String)
	if !ok {
		return nil, fmt.Errorf("argument 1 is %s, not a message", describe(args[0]))
	}
	return nil, fmt.Errorf("%s", string(s))
}
