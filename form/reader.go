package form

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// Read turns source text into forms. file is used in positions only.
func Read(file, src string) ([]Form, error) {
	r := &reader{file: file, src: src, line: 1, col: 1}
	var forms []Form
	for {
		r.skip()
		if r.eof() {
			return forms, nil
		}
		f, err := r.form()
		if err != nil {
			return nil, err
		}
		forms = append(forms, f)
	}
}

type reader struct {
	file      string
	src       string
	off       int
	line, col int
	keep      *File // when set, where each form and comment stands is noted here
}

func (r *reader) eof() bool { return r.off >= len(r.src) }
func (r *reader) pos() Pos  { return Pos{File: r.file, Line: r.line, Col: r.col} }
func (r *reader) peek() byte {
	if r.eof() {
		return 0
	}
	return r.src[r.off]
}

func (r *reader) next() byte {
	c := r.src[r.off]
	r.off++
	if c == '\n' {
		r.line++
		r.col = 1
	} else if c < utf8.RuneSelf || utf8.RuneStart(c) {
		r.col++
	}
	return c
}

// skip passes whitespace, commas and comments.
func (r *reader) skip() {
	for !r.eof() {
		switch c := r.peek(); {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == ',':
			r.next()
		case c == ';':
			start, line := r.off, r.line
			for !r.eof() && r.peek() != '\n' {
				r.next()
			}
			if r.keep != nil {
				r.keep.Comments = append(r.keep.Comments, Comment{Start: start, End: r.off, Line: line})
			}
		default:
			return
		}
	}
}

func (r *reader) form() (Form, error) {
	start := r.off
	f, err := r.form1()
	if err == nil && r.keep != nil {
		r.keep.spans[f] = Span{Start: start, End: r.off}
	}
	return f, err
}

func (r *reader) form1() (Form, error) {
	at := r.pos()
	switch c := r.peek(); c {
	case '(':
		items, err := r.seq(')')
		return &List{At: at, Items: items}, err
	case '[':
		items, err := r.seq(']')
		return &Vector{At: at, Items: items}, err
	case '{':
		items, err := r.seq('}')
		return &Map{At: at, Items: items}, err
	case ')', ']', '}':
		return nil, Errorf(at, "unexpected %q", string(c))
	case '"':
		return r.str()
	}
	return r.atom()
}

func (r *reader) seq(close byte) ([]Form, error) {
	open := r.pos()
	opener := r.next()
	var items []Form
	for {
		r.skip()
		if r.eof() {
			return nil, Errorf(open, "%q is never closed: expected %q before the end", string(opener), string(close))
		}
		if c := r.peek(); c == close {
			r.next()
			return items, nil
		} else if c == ')' || c == ']' || c == '}' {
			return nil, Errorf(r.pos(), "unexpected %q: the %q opened at %d:%d needs %q", string(c), string(opener), open.Line, open.Col, string(close))
		}
		f, err := r.form()
		if err != nil {
			return nil, err
		}
		items = append(items, f)
	}
}

func (r *reader) str() (Form, error) {
	at := r.pos()
	r.next()
	var sb strings.Builder
	for {
		if r.eof() {
			return nil, Errorf(at, "string is never closed")
		}
		c := r.next()
		switch c {
		case '"':
			return &String{At: at, Value: sb.String()}, nil
		case '\\':
			if r.eof() {
				return nil, Errorf(at, "string is never closed")
			}
			switch e := r.next(); e {
			case 'n':
				sb.WriteByte('\n')
			case 't':
				sb.WriteByte('\t')
			case 'r':
				sb.WriteByte('\r')
			case '"', '\\':
				sb.WriteByte(e)
			default:
				return nil, Errorf(at, `unknown escape \%s in string`, string(e))
			}
		default:
			sb.WriteByte(c)
		}
	}
}

func delimiter(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '\r', ',', ';', '(', ')', '[', ']', '{', '}', '"':
		return true
	}
	return false
}

func (r *reader) atom() (Form, error) {
	at := r.pos()
	start := r.off
	for !r.eof() && !delimiter(r.peek()) {
		r.next()
	}
	text := r.src[start:r.off]

	if n, err := strconv.ParseInt(text, 10, 64); err == nil {
		return &Int{At: at, Value: n}, nil
	}
	if looksNumeric(text) {
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, Errorf(at, "%q is not a number", text)
		}
		return &Float{At: at, Value: f}, nil
	}
	switch text {
	case "true":
		return &Bool{At: at, Value: true}, nil
	case "false":
		return &Bool{At: at, Value: false}, nil
	}

	keyword := strings.HasPrefix(text, ":")
	body := strings.TrimPrefix(text, ":")
	name, typeName, hasType := strings.Cut(body, ":")
	if name == "" || !validName(name) {
		return nil, Errorf(at, "%q is not a name, a number or a string", text)
	}
	var t *Type
	if hasType {
		if !validName(typeName) || strings.Contains(typeName, ":") {
			return nil, Errorf(at, "%q is not a type, in %q", typeName, text)
		}
		t = &Type{Name: typeName}
		// list[string]: parameters follow the name with no space.
		if r.peek() == '[' {
			params, err := r.typeParams()
			if err != nil {
				return nil, err
			}
			t.Params = params
		}
	}
	if keyword {
		return &Keyword{At: at, Name: name, Type: t}, nil
	}
	return &Symbol{At: at, Name: name, Type: t}, nil
}

func (r *reader) typeParams() ([]*Type, error) {
	open := r.pos()
	r.next()
	var params []*Type
	for {
		r.skip()
		if r.eof() {
			return nil, Errorf(open, "type parameters are never closed")
		}
		if r.peek() == ']' {
			r.next()
			if len(params) == 0 {
				return nil, Errorf(open, "type parameters are empty")
			}
			return params, nil
		}
		at := r.pos()
		start := r.off
		for !r.eof() && !delimiter(r.peek()) {
			r.next()
		}
		name := r.src[start:r.off]
		if !validName(name) {
			return nil, Errorf(at, "%q is not a type", name)
		}
		t := &Type{Name: name}
		if r.peek() == '[' {
			inner, err := r.typeParams()
			if err != nil {
				return nil, err
			}
			t.Params = inner
		}
		params = append(params, t)
	}
}

func looksNumeric(s string) bool {
	if s == "" {
		return false
	}
	i := 0
	if s[0] == '-' || s[0] == '+' {
		i = 1
	}
	return i < len(s) && s[i] >= '0' && s[i] <= '9'
}

func nameStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || strings.IndexByte("_+-*/<>=!?.", c) >= 0
}

func validName(s string) bool {
	if s == "" || !nameStart(s[0]) {
		return false
	}
	for i := 1; i < len(s); i++ {
		if c := s[i]; !nameStart(c) && !(c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}
