package markdown

import (
	"strconv"
	"strings"
	"unicode"
)

// Edit is a text with its selection, in rune offsets (UTF-16 indices through Apply). OK is false when
// the helper had nothing to do and the surface should run its own default for the key.
type Edit struct {
	Text  string `json:"text"`
	Start int    `json:"start"`
	End   int    `json:"end"`
	OK    bool   `json:"ok"`
}

const (
	OpEnter     = "enter"
	OpIndent    = "indent"
	OpOutdent   = "outdent"
	OpCheckbox  = "checkbox"
	OpBullet    = "bullet"
	OpBold      = "bold"
	OpItalic    = "italic"
	OpCode      = "code"
	OpLink      = "link"
	OpType      = "type"
	OpBackspace = "backspace"
)

// Apply runs the named helper on text with the selection [start, end), a UTF-16 one when utf16 is set.
// arg is the typed character for OpType.
func Apply(op, text string, start, end int, arg string, utf16 bool) Edit {
	u := NewUnits(text)
	if utf16 {
		start, end = u.ToRune(start), u.ToRune(end)
	}
	if start > end {
		start, end = end, start
	}
	rs := []rune(text)
	start, end = min(start, len(rs)), min(end, len(rs))
	var e Edit
	switch op {
	case OpEnter:
		e = Enter(rs, start, end)
	case OpIndent:
		e = Indent(rs, start, end, false)
	case OpOutdent:
		e = Indent(rs, start, end, true)
	case OpCheckbox:
		e = ToggleCheckbox(rs, start, end)
	case OpBullet:
		e = ToggleBullet(rs, start, end)
	case OpBold:
		e = Wrap(rs, start, end, "**")
	case OpItalic:
		e = Wrap(rs, start, end, "*")
	case OpCode:
		e = Wrap(rs, start, end, "`")
	case OpLink:
		e = WrapLink(rs, start, end)
	case OpType:
		e = Type(rs, start, end, []rune(arg))
	case OpBackspace:
		e = Backspace(rs, start, end)
	}
	if !e.OK {
		return Edit{Text: text, Start: start, End: end}
	}
	if utf16 {
		u = NewUnits(e.Text)
		e.Start, e.End = u.ToUTF16(e.Start), u.ToUTF16(e.End)
	}
	return e
}

func done(rs []rune, s, e int) Edit { return Edit{Text: string(rs), Start: s, End: e, OK: true} }

func splice(rs []rune, from, to int, ins string) []rune {
	out := make([]rune, 0, len(rs)-(to-from)+len(ins))
	out = append(out, rs[:from]...)
	out = append(out, []rune(ins)...)
	return append(out, rs[to:]...)
}

func lineStart(rs []rune, at int) int {
	for at > 0 && rs[at-1] != '\n' {
		at--
	}
	return at
}

func lineEnd(rs []rune, at int) int {
	for at < len(rs) && rs[at] != '\n' {
		at++
	}
	return at
}

// lines gives the start of each line the selection touches; a selection ending at a line's very start leaves that line out.
func lines(rs []rune, s, e int) []int {
	var starts []int
	for at := lineStart(rs, s); ; {
		starts = append(starts, at)
		next := lineEnd(rs, at) + 1
		if next > e || next > len(rs) {
			return starts
		}
		at = next
	}
}

type patch struct {
	at, del int
	ins     string
}

// patched applies patches (ascending, not overlapping) and moves the selection along.
func patched(rs []rune, ps []patch, s, e int) Edit {
	move := func(p int) int {
		shift := 0
		for _, c := range ps {
			switch {
			case p >= c.at+c.del:
				shift += len([]rune(c.ins)) - c.del
			case p > c.at:
				return c.at + len([]rune(c.ins)) + shift
			}
		}
		return p + shift
	}
	s, e = move(s), move(e)
	for i := len(ps) - 1; i >= 0; i-- {
		rs = splice(rs, ps[i].at, ps[i].at+ps[i].del, ps[i].ins)
	}
	return done(rs, s, e)
}

// item is the structure of a list or quote line.
type item struct {
	indent  int
	marker  []rune
	gap     int
	task    bool
	done    bool
	box     int
	content int
	ordered bool
	quote   bool
}

func parseItem(row []rune) (item, bool) {
	if n := quotePrefix(row); n > 0 {
		return item{marker: []rune{'>'}, gap: n - 1, content: n, quote: true}, true
	}
	p, ok := listPrefix(row)
	if !ok {
		return item{}, false
	}
	it := item{indent: p.markStart, marker: row[p.markStart:p.markEnd], ordered: p.ordered, content: p.markEnd}
	for it.content < len(row) && row[it.content] == ' ' {
		it.content++
	}
	it.gap = it.content - p.markEnd
	if n, done := checkboxPrefix(row, it.content); n > 0 {
		it.task, it.done, it.box = true, done, it.content
		it.content += n
	}
	return it, true
}

func (it item) next() string {
	marker := string(it.marker)
	if it.ordered {
		n, _ := strconv.Atoi(marker[:len(marker)-1])
		marker = strconv.Itoa(n+1) + marker[len(marker)-1:]
	}
	prefix := strings.Repeat(" ", it.indent) + marker + strings.Repeat(" ", max(it.gap, 1))
	if it.task {
		prefix += "[ ] "
	}
	return prefix
}

// Enter continues the list, checkbox or quote item under the cursor, and ends it on an empty item.
func Enter(rs []rune, s, e int) Edit {
	if s != e {
		rs, e = splice(rs, s, e, ""), s
	}
	ls := lineStart(rs, s)
	le := lineEnd(rs, s)
	it, ok := parseItem(rs[ls:le])
	if !ok || s < ls+it.content {
		return Edit{}
	}
	if ls+it.content >= le {
		if it.indent > 0 {
			cut := min(it.indent, 2)
			return patched(rs, []patch{{at: ls, del: cut}}, s, s)
		}
		return patched(rs, []patch{{at: ls, del: le - ls}}, s, s)
	}
	return patched(rs, []patch{{at: s, ins: "\n" + it.next()}}, s, s)
}

// Indent moves the list items the selection touches in or out by two spaces.
func Indent(rs []rune, s, e int, out bool) Edit {
	var ps []patch
	for _, at := range lines(rs, s, e) {
		if _, ok := listPrefix(rs[at:lineEnd(rs, at)]); !ok {
			continue
		}
		switch {
		case !out:
			ps = append(ps, patch{at: at, ins: "  "})
		case rs[at] == '\t':
			ps = append(ps, patch{at: at, del: 1})
		default:
			n := 0
			for n < 2 && at+n < len(rs) && rs[at+n] == ' ' {
				n++
			}
			if n > 0 {
				ps = append(ps, patch{at: at, del: n})
			}
		}
	}
	if len(ps) == 0 {
		return Edit{}
	}
	return patched(rs, ps, s, e)
}

// ToggleCheckbox turns the touched lines into open checkboxes, an open one into done, and a done one back to open.
// A heading line is left alone.
func ToggleCheckbox(rs []rune, s, e int) Edit {
	starts := lines(rs, s, e)
	first := rs[starts[0]:lineEnd(rs, starts[0])]
	target := " "
	if it, ok := parseItem(first); ok && it.task && !it.done && !it.quote {
		target = "x"
	}
	var ps []patch
	for _, at := range starts {
		row := rs[at:lineEnd(rs, at)]
		it, ok := parseItem(row)
		if n, _ := headingPrefix(row); n > 0 {
			continue
		}
		switch {
		case ok && !it.quote && it.task:
			ps = append(ps, patch{at: at + it.box + 1, del: 1, ins: target})
		case ok && !it.quote:
			ps = append(ps, patch{at: at + it.content, ins: "[" + target + "] "})
		default:
			indent := 0
			for indent < len(row) && (row[indent] == ' ' || row[indent] == '\t') {
				indent++
			}
			ps = append(ps, patch{at: at + indent, ins: "- [" + target + "] "})
		}
	}
	return patched(rs, ps, s, e)
}

// ToggleBullet turns the touched lines into bullet items, or takes the marker off when the first one is a list item.
func ToggleBullet(rs []rune, s, e int) Edit {
	starts := lines(rs, s, e)
	first, ok := parseItem(rs[starts[0]:lineEnd(rs, starts[0])])
	strip := ok && !first.quote
	var ps []patch
	for _, at := range starts {
		row := rs[at:lineEnd(rs, at)]
		it, isItem := parseItem(row)
		switch {
		case strip && isItem && !it.quote:
			ps = append(ps, patch{at: at + it.indent, del: it.content - it.indent})
		case strip:
		case isItem && !it.quote:
		default:
			indent := 0
			for indent < len(row) && (row[indent] == ' ' || row[indent] == '\t') {
				indent++
			}
			ps = append(ps, patch{at: at + indent, ins: "- "})
		}
	}
	if len(ps) == 0 {
		return Edit{}
	}
	return patched(rs, ps, s, e)
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// Wrap puts marker around the selection, or the word at the cursor, and takes it off again when it is already there.
func Wrap(rs []rune, s, e int, marker string) Edit {
	m := []rune(marker)
	n := len(m)
	at := func(i int) bool { return i >= 0 && i+n <= len(rs) && string(rs[i:i+n]) == marker }
	single := marker == "*"
	around := func(i int) bool {
		if !at(i) {
			return false
		}
		if single {
			return !(i > 0 && rs[i-1] == '*') && !(i+n < len(rs) && rs[i+n] == '*')
		}
		return true
	}
	if s == e {
		if around(s-n) && around(s) {
			return patched(rs, []patch{{at: s - n, del: n}, {at: s, del: n}}, s, s)
		}
		ws, we := s, s
		for ws > 0 && isWordRune(rs[ws-1]) {
			ws--
		}
		for we < len(rs) && isWordRune(rs[we]) {
			we++
		}
		if ws == we {
			return done(splice(rs, s, s, marker+marker), s+n, s+n)
		}
		s, e = ws, we
	}
	switch {
	case around(s-n) && around(e):
		return patched(rs, []patch{{at: s - n, del: n}, {at: e, del: n}}, s, e)
	case e-s >= 2*n && around(s) && at(e-n):
		return patched(rs, []patch{{at: s, del: n}, {at: e - n, del: n}}, s, e)
	}
	r := patched(rs, []patch{{at: s, ins: marker}, {at: e, ins: marker}}, s, e)
	r.End -= n
	return r
}

// WrapLink makes the selection a link's text, or its target when it is a URL, and unwraps a link it covers.
func WrapLink(rs []rune, s, e int) Edit {
	if s == e {
		ws, we := s, s
		for ws > 0 && !unicode.IsSpace(rs[ws-1]) {
			ws--
		}
		for we < len(rs) && !unicode.IsSpace(rs[we]) {
			we++
		}
		if ws == we {
			return done(splice(rs, s, s, "[]()"), s+1, s+1)
		}
		s, e = ws, we
	}
	sel := string(rs[s:e])
	if doc := Tokenize(sel); len(doc.Lines) == 1 && len(doc.Lines[0].Spans) == 1 && doc.Lines[0].Spans[0].Kind == Link &&
		doc.Lines[0].Spans[0].Start == 0 && doc.Lines[0].Spans[0].End == e-s {
		text := string(rs[s+1 : s+1+strings.Index(sel[1:], "](")])
		out := splice(rs, s, e, text)
		return done(out, s, s+len([]rune(text)))
	}
	if strings.HasPrefix(sel, "http://") || strings.HasPrefix(sel, "https://") {
		return done(splice(rs, s, e, "[]("+sel+")"), s+1, s+1)
	}
	out := splice(rs, e, e, "]()")
	out = splice(out, s, s, "[")
	return done(out, e+3, e+3)
}

var pairs = map[rune]rune{'(': ')', '[': ']', '`': '`'}

func closer(r rune) bool { return r == ')' || r == ']' || r == '`' }

// Type auto-closes the pair a typed character opens, wraps a selection in it, or steps over a closer already there.
func Type(rs []rune, s, e int, typed []rune) Edit {
	if len(typed) != 1 {
		return Edit{}
	}
	c := typed[0]
	if s != e {
		if cl, ok := pairs[c]; ok {
			out := splice(rs, e, e, string(cl))
			out = splice(out, s, s, string(c))
			return done(out, s+1, e+1)
		}
		return Edit{}
	}
	if closer(c) && s < len(rs) && rs[s] == c {
		return done(rs, s+1, s+1)
	}
	cl, ok := pairs[c]
	if !ok {
		return Edit{}
	}
	if c == '`' && s > 0 && rs[s-1] == '`' {
		return Edit{}
	}
	if s < len(rs) && !unicode.IsSpace(rs[s]) && !closer(rs[s]) {
		return Edit{}
	}
	return done(splice(rs, s, s, string([]rune{c, cl})), s+1, s+1)
}

// Backspace removes both halves of an empty pair the cursor sits in.
func Backspace(rs []rune, s, e int) Edit {
	if s != e || s == 0 || s >= len(rs) {
		return Edit{}
	}
	if cl, ok := pairs[rs[s-1]]; ok && rs[s] == cl {
		return done(splice(rs, s-1, s+1, ""), s-1, s-1)
	}
	return Edit{}
}
