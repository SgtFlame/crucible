package interp

import (
	"math"

	"github.com/SgtFlame/crucible/form"
	"github.com/SgtFlame/crucible/value"
)

// builtinTypes are the type names a program can write without declaring them.
var builtinTypes = map[string]bool{
	"int64": true, "int32": true, "int": true, "float64": true, "string": true, "bool": true,
	"any": true, "function": true, "flow": true, "type": true, "map": true, "list": true, "form": true, "contract": true, "keyword": true,
}

// coerce checks v against the type t written for what, and returns the
// value to store. A whole number is accepted where a decimal is declared;
// nothing else is converted. A nil t means no type was written.
func (in *Interp) coerce(pos form.Pos, v value.Value, t *form.Type, what string) (value.Value, error) {
	if t == nil {
		return v, nil
	}
	mismatch := func() (value.Value, error) {
		return nil, form.Errorf(pos, "%s is declared %s, and was given %s (%s)", what, t, value.Repr(v), v.Type())
	}
	switch t.Name {
	case "any":
		return v, nil
	case "int64", "int":
		if _, ok := v.(value.Int); ok {
			return v, nil
		}
	case "int32":
		if n, ok := v.(value.Int); ok {
			if n < math.MinInt32 || n > math.MaxInt32 {
				return nil, form.Errorf(pos, "%s is declared int32, and %s does not fit in 32 bits", what, n)
			}
			return v, nil
		}
	case "float64":
		switch n := v.(type) {
		case value.Float:
			return v, nil
		case value.Int:
			return value.Float(n), nil
		}
	case "string":
		if _, ok := v.(value.String); ok {
			return v, nil
		}
	case "bool":
		if _, ok := v.(value.Bool); ok {
			return v, nil
		}
	case "function":
		switch v.(type) {
		case *value.Builtin, *Closure, *boundAction, *intrinsic:
			return v, nil
		}
	case "flow":
		if _, ok := v.(*Flow); ok {
			return v, nil
		}
	case "type":
		if _, ok := v.(*TypeDef); ok {
			return v, nil
		}
	case "map":
		if _, ok := v.(*value.Map); ok {
			return v, nil
		}
	case "contract":
		if _, ok := v.(*Contract); ok {
			return v, nil
		}
	case "keyword":
		if _, ok := v.(value.Keyword); ok {
			return v, nil
		}
	case "form":
		if _, ok := v.(value.Code); ok {
			return v, nil
		}
	case "list":
		l, ok := v.(*value.List)
		if !ok {
			return mismatch()
		}
		if len(t.Params) != 1 {
			return v, nil
		}
		out := &value.List{Items: make([]value.Value, len(l.Items))}
		for i, it := range l.Items {
			item, err := in.coerce(pos, it, t.Params[0], what)
			if err != nil {
				return nil, err
			}
			out.Items[i] = item
		}
		return out, nil
	default:
		if rec, ok := v.(*value.Record); ok && rec.TypeName == t.Name {
			return v, nil
		}
	}
	return mismatch()
}
