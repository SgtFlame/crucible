package form

import (
	"fmt"
	"strings"
)

// File is a source text read without losing anything: beside the forms it
// knows where each stands in the text, and where the comments are. String
// gives the text back exactly.
//
// A File is not changed in place. Replace, InsertAfter, InsertBefore and
// Remove each give a new File whose text differs only where the change was
// made, so every comment, blank line and choice of layout elsewhere stays.
// That is what lets a tool change one call in a file a person wrote.
type File struct {
	Name     string
	Src      string
	Forms    []Form // the top-level forms, in order
	Comments []Comment
	spans    map[Form]Span
}

// Span is where a form stands in the text: the bytes from Start up to, not
// including, End.
type Span struct{ Start, End int }

// Comment is a ; comment: the bytes from Start up to the end of its line.
type Comment struct {
	Start, End int
	Line       int
}

// ReadFile reads source text into a File.
func ReadFile(name, src string) (*File, error) {
	f := &File{Name: name, Src: src, spans: map[Form]Span{}}
	r := &reader{file: name, src: src, line: 1, col: 1, keep: f}
	for {
		r.skip()
		if r.eof() {
			return f, nil
		}
		fm, err := r.form()
		if err != nil {
			return nil, err
		}
		f.Forms = append(f.Forms, fm)
	}
}

// String gives the text back as it was read.
func (f *File) String() string { return f.Src }

// Span says where a form of this file stands. ok is false for a form that
// is not this file's.
func (f *File) Span(fm Form) (Span, bool) {
	s, ok := f.spans[fm]
	return s, ok
}

// Text gives a form's own text, as written.
func (f *File) Text(fm Form) string {
	s, ok := f.spans[fm]
	if !ok {
		return ""
	}
	return f.Src[s.Start:s.End]
}

// Items gives the forms inside a list, a vector or a map, and nil for
// anything else.
func Items(fm Form) []Form {
	switch fm := fm.(type) {
	case *List:
		return fm.Items
	case *Vector:
		return fm.Items
	case *Map:
		return fm.Items
	}
	return nil
}

// Form finds a form by its place: Form(2) is the third top-level form,
// Form(2, 0) the first form inside it, and so on. A place stays good from
// one File to the next as long as nothing before it was added or removed,
// which a form's pointer does not. It gives nil for a place that is not
// there.
func (f *File) Form(path ...int) Form {
	items := f.Forms
	var fm Form
	for _, i := range path {
		if i < 0 || i >= len(items) {
			return nil
		}
		fm = items[i]
		items = Items(fm)
	}
	return fm
}

// Path is the opposite of Form: the place of a form of this file.
func (f *File) Path(fm Form) ([]int, bool) {
	target, ok := f.spans[fm]
	if !ok {
		return nil, false
	}
	var path []int
	items := f.Forms
	for {
		found := false
		for i, it := range items {
			if it == fm {
				return append(path, i), true
			}
			if s := f.spans[it]; s.Start <= target.Start && target.End <= s.End {
				path = append(path, i)
				items = Items(it)
				found = true
				break
			}
		}
		if !found {
			return nil, false
		}
	}
}

// At finds the innermost form that covers a line and column, both from 1,
// and nil when none does.
func (f *File) At(line, col int) Form {
	off := f.offset(line, col)
	if off < 0 {
		return nil
	}
	var best Form
	items := f.Forms
	for {
		found := false
		for _, it := range items {
			if s := f.spans[it]; s.Start <= off && off < s.End {
				best, items, found = it, Items(it), true
				break
			}
		}
		if !found {
			return best
		}
	}
}

// offset turns a line and column into a place in the text, or -1.
func (f *File) offset(line, col int) int {
	r := &reader{src: f.Src, line: 1, col: 1}
	for !r.eof() {
		if r.line == line && r.col == col {
			return r.off
		}
		if r.line > line {
			return -1
		}
		r.next()
	}
	return -1
}

func (f *File) spanOf(fm Form, doing string) (Span, error) {
	s, ok := f.spans[fm]
	if !ok {
		return s, fmt.Errorf("%s: the form is not one of this file's", doing)
	}
	return s, nil
}

func (f *File) spliced(start, end int, text string) (*File, error) {
	out, err := ReadFile(f.Name, f.Src[:start]+text+f.Src[end:])
	if err != nil {
		return nil, fmt.Errorf("the change leaves text that cannot be read: %w", err)
	}
	return out, nil
}

// checked reads text as exactly one form, so that a change cannot break
// the brackets around it.
func checked(text string) error {
	forms, err := Read("new", text)
	if err != nil {
		return fmt.Errorf("the new code cannot be read: %w", err)
	}
	if len(forms) != 1 {
		return fmt.Errorf("the new code is %d forms, and one is wanted", len(forms))
	}
	return nil
}

// Replace gives a File with one form's text replaced by text, which must
// read as one form. Nothing else in the file changes.
func (f *File) Replace(old Form, text string) (*File, error) {
	s, err := f.spanOf(old, "replace")
	if err != nil {
		return nil, err
	}
	if err := checked(text); err != nil {
		return nil, err
	}
	return f.spliced(s.Start, s.End, text)
}

// lineStart gives where the line holding off begins, and the spaces and
// tabs it begins with.
func (f *File) lineStart(off int) (int, string) {
	start := strings.LastIndexByte(f.Src[:off], '\n') + 1
	end := start
	for end < len(f.Src) && (f.Src[end] == ' ' || f.Src[end] == '\t') {
		end++
	}
	return start, f.Src[start:end]
}

// alone reports whether a form is the first thing on its line.
func (f *File) alone(s Span) bool {
	start, indent := f.lineStart(s.Start)
	return start+len(indent) == s.Start
}

// InsertAfter gives a File with text, one form, added after a form: on a
// line of its own with the same indentation when that form starts its
// line, and after one space otherwise.
func (f *File) InsertAfter(after Form, text string) (*File, error) {
	s, err := f.spanOf(after, "insert")
	if err != nil {
		return nil, err
	}
	if err := checked(text); err != nil {
		return nil, err
	}
	if f.alone(s) {
		_, indent := f.lineStart(s.Start)
		// Go past a comment that ends the form's line: it belongs to it.
		end := s.End
		if nl := strings.IndexByte(f.Src[end:], '\n'); nl >= 0 {
			if rest := strings.TrimLeft(f.Src[end:end+nl], " \t"); rest == "" || rest[0] == ';' {
				end += nl
			}
		} else if rest := strings.TrimLeft(f.Src[end:], " \t"); rest == "" || rest[0] == ';' {
			end = len(f.Src)
		}
		return f.spliced(end, end, "\n"+indent+text)
	}
	return f.spliced(s.End, s.End, " "+text)
}

// InsertBefore gives a File with text, one form, added before a form, laid
// out as InsertAfter does.
func (f *File) InsertBefore(before Form, text string) (*File, error) {
	s, err := f.spanOf(before, "insert")
	if err != nil {
		return nil, err
	}
	if err := checked(text); err != nil {
		return nil, err
	}
	if f.alone(s) {
		_, indent := f.lineStart(s.Start)
		return f.spliced(s.Start, s.Start, text+"\n"+indent)
	}
	return f.spliced(s.Start, s.Start, text+" ")
}

// Remove gives a File without a form. A form that had lines to itself
// takes them with it, along with the comment lines directly above it,
// which are about it. Otherwise the space before it goes.
func (f *File) Remove(fm Form) (*File, error) {
	s, err := f.spanOf(fm, "remove")
	if err != nil {
		return nil, err
	}
	start, end := s.Start, s.End
	rest := f.Src[end:]
	nl := strings.IndexByte(rest, '\n')
	tail := rest
	if nl >= 0 {
		tail = rest[:nl]
	}
	endsLine := strings.TrimLeft(tail, " \t") == ""
	if f.alone(s) && endsLine {
		start, _ = f.lineStart(s.Start)
		// The comment lines directly above, with no blank line between.
		for start > 0 {
			prev, indent := f.lineStart(start - 1)
			line := f.Src[prev+len(indent) : start-1]
			if !strings.HasPrefix(line, ";") {
				break
			}
			start = prev
		}
		if nl >= 0 {
			end += nl + 1
		} else {
			end = len(f.Src)
			if start > 0 {
				start-- // the line break before a last line
			}
		}
	} else {
		for start > 0 && (f.Src[start-1] == ' ' || f.Src[start-1] == '\t') {
			start--
		}
		// At the start of a list, the space after goes instead.
		if start > 0 && strings.IndexByte("([{", f.Src[start-1]) >= 0 {
			for end < len(f.Src) && (f.Src[end] == ' ' || f.Src[end] == '\t') {
				end++
			}
		}
	}
	return f.spliced(start, end, "")
}
