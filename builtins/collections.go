package builtins

import (
	"fmt"
	"sort"
	"strings"

	"github.com/SgtFlame/crucible/form"
	"github.com/SgtFlame/crucible/value"
)

func (r registry) collections() {
	r.def(length, "len")
	r.def(isEmpty, "empty?")
	r.def(first, "first")
	r.def(rest, "rest")
	r.def(last, "last")
	r.def(nth, "nth")
	r.def(appendItems, "append")
	r.def(concat, "concat")
	r.def(reverse, "reverse")
	r.def(sortItems, "sort")
	r.def(rangeOf, "range")
	r.def(contains, "contains?")
	r.def(get, "get")
	r.def(assoc, "assoc")
	r.def(dissoc, "dissoc")
	r.def(keys, "keys")
	r.def(vals, "vals")
	r.def(has, "has?")
}

// seq is anything with items in order: a list, or code that is a list or a
// vector. Code keeps being code when items are taken from it or added.
type seq struct {
	items []value.Value
	code  form.Form // nil for a plain list
}

func asSeq(v value.Value) (seq, bool) {
	switch v := v.(type) {
	case *value.List:
		return seq{items: v.Items}, true
	case value.Code:
		var forms []form.Form
		switch f := v.Form.(type) {
		case *form.List:
			forms = f.Items
		case *form.Vector:
			forms = f.Items
		default:
			return seq{}, false
		}
		items := make([]value.Value, len(forms))
		for i, f := range forms {
			items[i] = value.FromForm(f)
		}
		return seq{items: items, code: v.Form}, true
	}
	return seq{}, false
}

// with returns a sequence of the same kind holding items.
func (s seq) with(items []value.Value) (value.Value, error) {
	if s.code == nil {
		return &value.List{Items: items}, nil
	}
	forms := make([]form.Form, len(items))
	for i, it := range items {
		f, err := value.ToForm(it)
		if err != nil {
			return nil, err
		}
		forms[i] = f
	}
	if _, ok := s.code.(*form.Vector); ok {
		return value.Code{Form: &form.Vector{At: s.code.Pos(), Items: forms}}, nil
	}
	return value.Code{Form: &form.List{At: s.code.Pos(), Items: forms}}, nil
}

func wantSeq(args []value.Value, i int) (seq, error) {
	s, ok := asSeq(args[i])
	if !ok {
		return seq{}, fmt.Errorf("argument %d is %s, not a list", i+1, describe(args[i]))
	}
	return s, nil
}

// length counts the characters of a string, or the items of a list or map.
func length(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	switch a := args[0].(type) {
	case value.String:
		return value.Int(len([]rune(string(a)))), nil
	case *value.Map:
		return value.Int(len(a.Keys())), nil
	}
	if s, ok := asSeq(args[0]); ok {
		return value.Int(len(s.items)), nil
	}
	return nil, fmt.Errorf("argument 1 is %s, which has no length", describe(args[0]))
}

func isEmpty(args []value.Value) (value.Value, error) {
	n, err := length(args)
	if err != nil {
		return nil, err
	}
	return value.Bool(n == value.Int(0)), nil
}

func first(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	s, err := wantSeq(args, 0)
	if err != nil {
		return nil, err
	}
	if len(s.items) == 0 {
		return nil, fmt.Errorf("the list is empty")
	}
	return s.items[0], nil
}

func last(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	s, err := wantSeq(args, 0)
	if err != nil {
		return nil, err
	}
	if len(s.items) == 0 {
		return nil, fmt.Errorf("the list is empty")
	}
	return s.items[len(s.items)-1], nil
}

// rest is the list without its first item. The rest of an empty list is empty.
func rest(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	s, err := wantSeq(args, 0)
	if err != nil {
		return nil, err
	}
	if len(s.items) == 0 {
		return s.with(nil)
	}
	return s.with(s.items[1:])
}

// nth is the item at a position, counted from 0.
func nth(args []value.Value) (value.Value, error) {
	if err := want(args, 2); err != nil {
		return nil, err
	}
	s, err := wantSeq(args, 0)
	if err != nil {
		return nil, err
	}
	i, ok := args[1].(value.Int)
	if !ok {
		return nil, fmt.Errorf("argument 2 is %s, not a position", describe(args[1]))
	}
	if i < 0 || int(i) >= len(s.items) {
		return nil, fmt.Errorf("position %d is outside a list of %d", i, len(s.items))
	}
	return s.items[i], nil
}

// appendItems gives a list with more items at its end.
func appendItems(args []value.Value) (value.Value, error) {
	if len(args) < 1 {
		return nil, fmt.Errorf("takes a list and the items to add")
	}
	s, err := wantSeq(args, 0)
	if err != nil {
		return nil, err
	}
	return s.with(append(append([]value.Value(nil), s.items...), args[1:]...))
}

// concat joins strings into a string, or lists into a list.
func concat(args []value.Value) (value.Value, error) {
	if len(args) == 0 {
		return value.String(""), nil
	}
	if _, ok := args[0].(value.String); ok {
		var sb strings.Builder
		for i, a := range args {
			s, ok := a.(value.String)
			if !ok {
				return nil, fmt.Errorf("argument %d is %s, not a string", i+1, describe(a))
			}
			sb.WriteString(string(s))
		}
		return value.String(sb.String()), nil
	}
	head, err := wantSeq(args, 0)
	if err != nil {
		return nil, fmt.Errorf("argument 1 is %s, not a string or a list", describe(args[0]))
	}
	var items []value.Value
	for i := range args {
		s, err := wantSeq(args, i)
		if err != nil {
			return nil, err
		}
		items = append(items, s.items...)
	}
	return head.with(items)
}

func reverse(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	s, err := wantSeq(args, 0)
	if err != nil {
		return nil, err
	}
	out := make([]value.Value, len(s.items))
	for i, it := range s.items {
		out[len(out)-1-i] = it
	}
	return s.with(out)
}

// sortItems orders a list of numbers or a list of strings, smallest first.
func sortItems(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	l, ok := args[0].(*value.List)
	if !ok {
		return nil, fmt.Errorf("argument 1 is %s, not a list", describe(args[0]))
	}
	out := append([]value.Value(nil), l.Items...)
	less := compare(func(c int) bool { return c < 0 })
	var bad error
	sort.SliceStable(out, func(i, j int) bool {
		v, err := less([]value.Value{out[i], out[j]})
		if err != nil {
			bad = fmt.Errorf("a list is sorted when it holds only numbers or only strings")
			return false
		}
		return bool(v.(value.Bool))
	})
	if bad != nil {
		return nil, bad
	}
	return &value.List{Items: out}, nil
}

// maxRange bounds range, so a mistake cannot ask for all the memory there is.
const maxRange = 1_000_000

// rangeOf lists the whole numbers from the first up to, not including, the second.
func rangeOf(args []value.Value) (value.Value, error) {
	if err := want(args, 2); err != nil {
		return nil, err
	}
	from, ok1 := args[0].(value.Int)
	to, ok2 := args[1].(value.Int)
	if !ok1 || !ok2 {
		return nil, fmt.Errorf("takes two whole numbers")
	}
	out := &value.List{}
	if to <= from {
		return out, nil
	}
	if uint64(to-from) > maxRange {
		return nil, fmt.Errorf("a range holds at most %d numbers", maxRange)
	}
	for i := from; i < to; i++ {
		out.Items = append(out.Items, i)
	}
	return out, nil
}

// contains reports whether a list holds an item, or a string holds another.
func contains(args []value.Value) (value.Value, error) {
	if err := want(args, 2); err != nil {
		return nil, err
	}
	if s, ok := args[0].(value.String); ok {
		sub, ok := args[1].(value.String)
		if !ok {
			return nil, fmt.Errorf("argument 2 is %s, not a string", describe(args[1]))
		}
		return value.Bool(strings.Contains(string(s), string(sub))), nil
	}
	s, err := wantSeq(args, 0)
	if err != nil {
		return nil, fmt.Errorf("argument 1 is %s, not a list or a string", describe(args[0]))
	}
	for _, it := range s.items {
		if value.Equal(it, args[1]) {
			return value.Bool(true), nil
		}
	}
	return value.Bool(false), nil
}

// key reads a map key given as :name or "name".
func key(v value.Value, i int) (string, error) {
	switch k := v.(type) {
	case value.Keyword:
		return string(k), nil
	case value.String:
		return string(k), nil
	}
	return "", fmt.Errorf("argument %d is %s, not a key such as :name", i, describe(v))
}

func wantMap(args []value.Value) (*value.Map, error) {
	m, ok := args[0].(*value.Map)
	if !ok {
		return nil, fmt.Errorf("argument 1 is %s, not a map", describe(args[0]))
	}
	return m, nil
}

// get reads a key of a map or a member of a record. A third argument is
// given back when the key is not there; without one that is an error.
func get(args []value.Value) (value.Value, error) {
	if len(args) != 2 && len(args) != 3 {
		return nil, fmt.Errorf("takes a map, a key and an optional value to give when the key is missing")
	}
	k, err := key(args[1], 2)
	if err != nil {
		return nil, err
	}
	var v value.Value
	var ok bool
	switch holder := args[0].(type) {
	case *value.Map:
		v, ok = holder.Get(k)
	case *value.Record:
		v, ok = holder.Get(k)
	default:
		return nil, fmt.Errorf("argument 1 is %s, not a map or a record", describe(args[0]))
	}
	if ok {
		return v, nil
	}
	if len(args) == 3 {
		return args[2], nil
	}
	return nil, fmt.Errorf("there is no key :%s", k)
}

func copyMap(m *value.Map, skip string) *value.Map {
	out := value.NewMap()
	for _, k := range m.Keys() {
		if k != skip {
			v, _ := m.Get(k)
			out.Set(k, v)
		}
	}
	return out
}

// assoc gives a map with keys added or replaced.
func assoc(args []value.Value) (value.Value, error) {
	if len(args) < 3 || len(args)%2 != 1 {
		return nil, fmt.Errorf("takes a map, then keys and values in pairs")
	}
	m, err := wantMap(args)
	if err != nil {
		return nil, err
	}
	out := copyMap(m, "")
	for i := 1; i < len(args); i += 2 {
		k, err := key(args[i], i+1)
		if err != nil {
			return nil, err
		}
		out.Set(k, args[i+1])
	}
	return out, nil
}

// dissoc gives a map without a key.
func dissoc(args []value.Value) (value.Value, error) {
	if err := want(args, 2); err != nil {
		return nil, err
	}
	m, err := wantMap(args)
	if err != nil {
		return nil, err
	}
	k, err := key(args[1], 2)
	if err != nil {
		return nil, err
	}
	return copyMap(m, k), nil
}

func keys(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	m, err := wantMap(args)
	if err != nil {
		return nil, err
	}
	out := &value.List{}
	for _, k := range m.Keys() {
		out.Items = append(out.Items, value.Keyword(k))
	}
	return out, nil
}

func vals(args []value.Value) (value.Value, error) {
	if err := want(args, 1); err != nil {
		return nil, err
	}
	m, err := wantMap(args)
	if err != nil {
		return nil, err
	}
	out := &value.List{}
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		out.Items = append(out.Items, v)
	}
	return out, nil
}

func has(args []value.Value) (value.Value, error) {
	if err := want(args, 2); err != nil {
		return nil, err
	}
	m, err := wantMap(args)
	if err != nil {
		return nil, err
	}
	k, err := key(args[1], 2)
	if err != nil {
		return nil, err
	}
	_, ok := m.Get(k)
	return value.Bool(ok), nil
}
