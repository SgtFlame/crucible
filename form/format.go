package form

import (
	"strings"
	"unicode/utf8"
)

// Width is the longest line Format writes before it breaks a form.
const Width = 100

// Format lays a source text out in the standard way and keeps every
// comment. Only spaces and line breaks change, so a program means the same
// before and after, and formatting a formatted text changes nothing.
//
// A form that fits on a line is written on one. One that does not is
// broken after its head: each argument on a line of its own, two spaces
// in. The names a let binds and the keys of a map stand one to a line with
// their values, a map's values in a column. Blank lines between forms are
// kept, one at most.
func Format(name, src string) (string, error) {
	f, err := ReadFile(name, src)
	if err != nil {
		return "", err
	}
	p := &printer{f: f}
	p.items(f.Forms, Span{Start: 0, End: len(src)}, 0, "", nil)
	out := strings.TrimRight(p.sb.String(), " \n")
	if out == "" {
		return "", nil
	}
	return out + "\n", nil
}

type printer struct {
	f       *File
	sb      strings.Builder
	col     int  // the column the next byte goes in, from 0
	started bool // something was written
	broke   bool // the last thing written was a comment: nothing may follow on its line
	ci      int  // the next comment not yet written
}

func (p *printer) write(s string) {
	p.sb.WriteString(s)
	p.col += utf8.RuneCountInString(s)
	p.started = true
}

func (p *printer) newline(indent int) {
	// No spaces are left at the end of a line.
	s := strings.TrimRight(p.sb.String(), " ")
	p.sb.Reset()
	p.sb.WriteString(s)
	p.sb.WriteByte('\n')
	p.sb.WriteString(strings.Repeat(" ", indent))
	p.col = indent
	p.broke = false
}

// blankBefore reports whether the text between two places holds an empty
// line.
func (p *printer) blankBefore(from, to int) bool {
	return strings.Count(p.f.Src[from:to], "\n") >= 2
}

// text is a form on one line, and whether it can be written so: it cannot
// when a comment stands inside it.
func (p *printer) text(fm Form) (string, bool) {
	s := p.f.spans[fm]
	for _, c := range p.f.Comments[p.ci:] {
		if c.Start >= s.End {
			break
		}
		if c.Start > s.Start {
			return "", false
		}
	}
	return p.flat(fm), true
}

func (p *printer) flat(fm Form) string {
	items := Items(fm)
	parts := make([]string, len(items))
	for i, it := range items {
		parts[i] = p.flat(it)
	}
	inside := strings.Join(parts, " ")
	switch fm.(type) {
	case *List:
		return "(" + inside + ")"
	case *Vector:
		return "[" + inside + "]"
	case *Map:
		if inside == "" {
			return "{}"
		}
		return "{ " + inside + " }"
	}
	return p.f.Text(fm) // an atom, as it was written
}

// form writes one form starting at the current column.
func (p *printer) form(fm Form, parent Form) {
	if s, ok := p.text(fm); ok && (p.col+utf8.RuneCountInString(s) <= Width || Items(fm) == nil) {
		p.write(s)
		return
	}
	span := p.f.spans[fm]
	inner := Span{Start: span.Start + 1, End: span.End - 1}
	at := p.col
	items := Items(fm)
	switch fm := fm.(type) {
	case *List:
		p.write("(")
		keep := p.kept(fm)
		for i := 0; i < keep; i++ {
			if i > 0 {
				p.write(" ")
			}
			p.form(items[i], fm)
		}
		if keep > 0 {
			inner.Start = p.f.spans[items[keep-1]].End
			p.trailing(inner.Start)
		}
		indent := at + 2
		if keep == 0 {
			indent = at + 1
		}
		p.items(items[keep:], inner, indent, "", fm)
		p.close(")", at, indent, inner.End)
	case *Vector:
		p.write("[")
		pairs := ""
		if l, ok := parent.(*List); ok && len(l.Items) > 1 && l.Items[1] == Form(fm) && headName(l) == "let" {
			pairs = "pairs"
		}
		p.items(items, inner, at+1, pairs, fm)
		p.close("]", at, at+1, inner.End)
	case *Map:
		p.write("{ ")
		p.items(items, inner, at+2, "aligned", fm)
		p.comments(inner.End, at+2)
		if p.broke {
			p.newline(at)
			p.write("}")
		} else {
			p.write(" }")
		}
	}
}

// close writes what comments are left before a closing bracket, and the
// bracket: on the last item's line, unless a comment ended that line.
func (p *printer) close(bracket string, at, indent, end int) {
	p.comments(end, indent)
	if p.broke {
		p.newline(at)
	}
	p.write(bracket)
}

func headName(l *List) string {
	if len(l.Items) == 0 {
		return ""
	}
	if s, ok := l.Items[0].(*Symbol); ok && s.Type == nil {
		return s.Name
	}
	return ""
}

// kept is how many items of a broken list stay on its first line.
func (p *printer) kept(l *List) int {
	n := 0
	switch head := headName(l); head {
	case "":
		n = 0
		if len(l.Items) > 0 {
			if _, ok := l.Items[0].(*Symbol); ok {
				n = 1
			}
		}
	case "fn", "action":
		// The return type or the name, up to the parameters.
		n = 1
		for i, it := range l.Items {
			if _, ok := it.(*Vector); ok {
				n = i + 1
				break
			}
		}
	default:
		n = 2
	}
	if n > len(l.Items) {
		n = len(l.Items)
	}
	// Nothing with a comment before it can stay on the first line, and
	// only short things can.
	for i := 0; i < n; i++ {
		s := p.f.spans[l.Items[i]]
		if p.commentBetween(p.prevEnd(l, i), s.Start) {
			return i
		}
		if i > 0 && Items(l.Items[i]) != nil {
			_, isVec := l.Items[i].(*Vector)
			if _, isMap := l.Items[i].(*Map); !isVec && !isMap && i == n-1 && headName(l) != "run" && headName(l) != "quote" && headName(l) != "trace-run" {
				// A nested call as first argument: keep it only when it fits.
				if t, ok := p.text(l.Items[i]); !ok || p.col+len(headName(l))+2+utf8.RuneCountInString(t) > Width {
					return i
				}
			}
		}
	}
	return n
}

func (p *printer) prevEnd(l *List, i int) int {
	if i == 0 {
		return p.f.spans[l].Start + 1
	}
	return p.f.spans[l.Items[i-1]].End
}

func (p *printer) commentBetween(from, to int) bool {
	for _, c := range p.f.Comments[p.ci:] {
		if c.Start >= to {
			return false
		}
		if c.Start >= from {
			return true
		}
	}
	return false
}

// trailing writes a comment that ends the line the last form ended on.
func (p *printer) trailing(end int) {
	if p.ci >= len(p.f.Comments) {
		return
	}
	c := p.f.Comments[p.ci]
	if c.Start < end {
		return
	}
	if strings.ContainsRune(p.f.Src[end:c.Start], '\n') || strings.TrimLeft(p.f.Src[end:c.Start], " \t,") != "" {
		return
	}
	p.write("  " + strings.TrimRight(p.f.Src[c.Start:c.End], " \t\r"))
	p.broke = true
	p.ci++
}

// comments writes, each on a line of its own, the comments that start
// before a place.
func (p *printer) comments(before, indent int) (last int) {
	last = -1
	for p.ci < len(p.f.Comments) && p.f.Comments[p.ci].Start < before {
		c := p.f.Comments[p.ci]
		if p.started {
			if last >= 0 && p.blankBefore(last, c.Start) {
				p.newline(0)
			}
			p.newline(indent)
		}
		p.write(strings.TrimRight(p.f.Src[c.Start:c.End], " \t\r"))
		p.broke = true
		p.ci++
		last = c.End
	}
	return last
}

// items writes forms one to a line at indent, with the comments and blank
// lines between them. In "pairs" and "aligned" a name and its value share
// a line; in "aligned" the values stand in one column.
func (p *printer) items(items []Form, within Span, indent int, mode string, parent Form) {
	valueCol := 0
	if mode == "aligned" {
		for i := 0; i+1 < len(items); i += 2 {
			if Items(items[i]) == nil {
				if w := utf8.RuneCountInString(p.f.Text(items[i])); w > valueCol {
					valueCol = w
				}
			}
		}
	}
	prev := within.Start
	top := parent == nil
	first := true
	for i := 0; i < len(items); i++ {
		it := items[i]
		s := p.f.spans[it]
		// A blank line in the source is kept as one.
		gapFrom := prev
		blank := false
		if p.ci < len(p.f.Comments) && p.f.Comments[p.ci].Start < s.Start {
			blank = p.blankBefore(gapFrom, p.f.Comments[p.ci].Start)
			if blank && p.started && !(first && !top) {
				p.newline(0)
			}
			if last := p.comments(s.Start, indent); last >= 0 {
				gapFrom = last
			}
			blank = p.blankBefore(gapFrom, s.Start)
		} else {
			blank = p.blankBefore(gapFrom, s.Start)
		}
		if blank && p.started && !(first && !top) {
			p.newline(0)
		}
		// The first item of a list follows its opening bracket; every
		// other starts a line.
		onOpener := first && !top && !p.broke && mode != "" || first && !top && !p.broke && p.col == indent
		if !onOpener && p.started {
			p.newline(indent)
		}
		first = false
		p.form(it, parent)
		prev = s.End
		p.trailing(prev)
		if mode != "" && i+1 < len(items) && !p.broke && !p.commentBetween(prev, p.f.spans[items[i+1]].Start) {
			// The value, on its name's line.
			v := items[i+1]
			pad := 1
			if mode == "aligned" && Items(it) == nil {
				pad = valueCol - utf8.RuneCountInString(p.f.Text(it)) + 1
				if pad < 1 {
					pad = 1
				}
			}
			p.write(strings.Repeat(" ", pad))
			p.form(v, parent)
			prev = p.f.spans[v].End
			p.trailing(prev)
			i++
		}
	}
	if top {
		p.comments(within.End, 0)
	}
}
