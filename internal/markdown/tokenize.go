// Package markdown tokenizes a description's text for highlighting and previews, and holds the
// pure edit helpers a surface binds to its own keys. Offsets are rune offsets into the whole text.
package markdown

import (
	"sort"
	"strings"

	"github.com/ilyasturki/ordo/internal/imageref"
)

type Kind string

const (
	Heading  Kind = "heading"
	Quote    Kind = "quote"
	List     Kind = "list"
	Fence    Kind = "fence"
	Rule     Kind = "rule"
	Bold     Kind = "bold"
	Italic   Kind = "italic"
	Strike   Kind = "strike"
	Code     Kind = "code"
	Link     Kind = "link"
	URL      Kind = "url"
	Image    Kind = "image"
	Checkbox Kind = "checkbox"
)

// Range is [Start, End) in rune offsets.
type Range [2]int

type Span struct {
	Kind  Kind    `json:"kind"`
	Start int     `json:"start"`
	End   int     `json:"end"`
	Marks []Range `json:"marks,omitempty"`
	Href  string  `json:"href,omitempty"`
}

type Line struct {
	Start int  `json:"start"`
	End   int  `json:"end"`
	Block Kind `json:"block,omitempty"`
	// Level is the heading level (1-3) or the list item's nesting depth, from 0.
	Level   int     `json:"level,omitempty"`
	Ordered bool    `json:"ordered,omitempty"`
	Task    string  `json:"task,omitempty"`
	Marks   []Range `json:"marks,omitempty"`
	Spans   []Span  `json:"spans,omitempty"`
}

// Doc has a Line for each line of the text, split on "\n".
type Doc struct {
	Lines []Line `json:"lines"`
}

const (
	TaskOpen = "open"
	TaskDone = "done"
)

func Tokenize(text string) Doc {
	rs := []rune(text)
	var doc Doc
	var indents []int
	inFence := false
	start := 0
	for start <= len(rs) {
		end := start
		for end < len(rs) && rs[end] != '\n' {
			end++
		}
		line := Line{Start: start, End: end}
		row := rs[start:end]
		switch {
		case isFence(row):
			inFence = !inFence
			line.Block = Fence
			indents = nil
		case inFence:
			line.Block = Fence
		default:
			tokenizeLine(&line, row, start, &indents)
		}
		doc.Lines = append(doc.Lines, line)
		start = end + 1
	}
	return doc
}

func isFence(row []rune) bool {
	i := 0
	for i < len(row) && (row[i] == ' ' || row[i] == '\t') {
		i++
	}
	return i+3 <= len(row) && row[i] == '`' && row[i+1] == '`' && row[i+2] == '`'
}

func tokenizeLine(line *Line, row []rune, base int, indents *[]int) {
	if len(strings.TrimSpace(string(row))) == 0 {
		return
	}
	content := 0
	if n, level := headingPrefix(row); n > 0 {
		line.Block, line.Level = Heading, level
		line.Marks = []Range{{base, base + n}}
		content = n
		*indents = nil
	} else if isRule(row) {
		line.Block = Rule
		*indents = nil
		return
	} else if n := quotePrefix(row); n > 0 {
		line.Block = Quote
		line.Marks = []Range{{base, base + quoteMark(row)}}
		content = n
		*indents = nil
	} else if p, ok := listPrefix(row); ok {
		line.Block, line.Ordered = List, p.ordered
		line.Level = nest(indents, p.indent)
		line.Marks = []Range{{base + p.markStart, base + p.markEnd}}
		content = p.markEnd
		for content < len(row) && row[content] == ' ' {
			content++
		}
		if c, done := checkboxPrefix(row, content); c > 0 {
			line.Task = TaskOpen
			if done {
				line.Task = TaskDone
			}
			box := Range{base + content, base + content + 3}
			line.Marks = append(line.Marks, box)
			line.Spans = append(line.Spans, Span{Kind: Checkbox, Start: box[0], End: box[1]})
			content += c
		}
	} else {
		*indents = nil
	}
	inline(line, row, content, base)
}

func headingPrefix(row []rune) (n, level int) {
	for level < len(row) && row[level] == '#' {
		level++
	}
	if level == 0 || level > 3 || level >= len(row) || row[level] != ' ' {
		return 0, 0
	}
	n = level + 1
	return n, level
}

func isRule(row []rune) bool {
	t := strings.TrimSpace(string(row))
	if len(t) < 3 {
		return false
	}
	c := t[0]
	if c != '-' && c != '*' && c != '_' {
		return false
	}
	for i := 0; i < len(t); i++ {
		if t[i] != c && t[i] != ' ' {
			return false
		}
	}
	return strings.Count(t, string(c)) >= 3
}

func quoteMark(row []rune) int {
	if len(row) > 1 && row[1] == ' ' {
		return 2
	}
	return 1
}

func quotePrefix(row []rune) int {
	if len(row) == 0 || row[0] != '>' {
		return 0
	}
	return quoteMark(row)
}

type listMark struct {
	indent, markStart, markEnd int
	ordered                    bool
}

func listPrefix(row []rune) (listMark, bool) {
	i, width := 0, 0
	for i < len(row) && (row[i] == ' ' || row[i] == '\t') {
		if row[i] == '\t' {
			width += 4
		} else {
			width++
		}
		i++
	}
	if i >= len(row) {
		return listMark{}, false
	}
	p := listMark{indent: width, markStart: i}
	switch c := row[i]; {
	case c == '-' || c == '*' || c == '+':
		p.markEnd = i + 1
	case c >= '0' && c <= '9':
		j := i
		for j < len(row) && row[j] >= '0' && row[j] <= '9' {
			j++
		}
		if j >= len(row) || (row[j] != '.' && row[j] != ')') {
			return listMark{}, false
		}
		p.markEnd, p.ordered = j+1, true
	default:
		return listMark{}, false
	}
	if p.markEnd < len(row) && row[p.markEnd] != ' ' {
		return listMark{}, false
	}
	return p, true
}

// nest gives an item's depth among the items above it that it is indented under.
func nest(indents *[]int, width int) int {
	s := *indents
	for len(s) > 0 && s[len(s)-1] >= width {
		s = s[:len(s)-1]
	}
	level := len(s)
	*indents = append(s, width)
	return level
}

func checkboxPrefix(row []rune, at int) (n int, done bool) {
	if at+3 > len(row) || row[at] != '[' || row[at+2] != ']' {
		return 0, false
	}
	switch row[at+1] {
	case ' ':
	case 'x', 'X':
		done = true
	default:
		return 0, false
	}
	if at+3 < len(row) && row[at+3] != ' ' {
		return 0, false
	}
	n = 3
	if at+3 < len(row) {
		n = 4
	}
	return n, done
}

func inline(line *Line, row []rune, from, base int) {
	images := imageSpans(row, base)
	line.Spans = append(line.Spans, images...)
	scan(line, row, from, len(row), base, images)
	sort.SliceStable(line.Spans, func(a, b int) bool { return line.Spans[a].Start < line.Spans[b].Start })
}

func imageSpans(row []rune, base int) []Span {
	s := string(row)
	if !strings.Contains(s, "![") {
		return nil
	}
	var spans []Span
	for _, m := range imageref.Pattern.FindAllStringSubmatchIndex(s, -1) {
		start := len([]rune(s[:m[0]]))
		end := start + len([]rune(s[m[0]:m[1]]))
		labelEnd := start + 2 + len([]rune(s[m[2]:m[3]]))
		spans = append(spans, Span{
			Kind: Image, Start: base + start, End: base + end,
			Marks: []Range{{base + start, base + start + 2}, {base + labelEnd, base + end}},
			Href:  strings.TrimSpace(s[m[4]:m[5]]),
		})
	}
	return spans
}

func inside(spans []Span, at, base int) (int, bool) {
	for _, s := range spans {
		if base+at >= s.Start && base+at < s.End {
			return s.End - base, true
		}
	}
	return 0, false
}

// scan finds the inline spans of row[from:to], skipping what an image already covers.
func scan(line *Line, row []rune, from, to, base int, images []Span) {
	for i := from; i < to; {
		if end, ok := inside(images, i, base); ok {
			i = end
			continue
		}
		c := row[i]
		switch {
		case c == '`':
			if j := find(row, i+1, to, "`"); j > i+1 {
				add(line, Span{Kind: Code, Start: base + i, End: base + j + 1, Marks: []Range{{base + i, base + i + 1}, {base + j, base + j + 1}}})
				i = j + 1
				continue
			}
		case c == '[':
			if end, ok := link(line, row, i, to, base); ok {
				i = end
				continue
			}
		case c == '*' || c == '_':
			if end, ok := emphasis(line, row, i, to, base, images); ok {
				i = end
				continue
			}
		case c == '~':
			if end, ok := strike(line, row, i, to, base, images); ok {
				i = end
				continue
			}
		case c == 'h':
			if end, ok := bareURL(line, row, i, to, base); ok {
				i = end
				continue
			}
		}
		i++
	}
}

func add(line *Line, s Span) { line.Spans = append(line.Spans, s) }

func find(row []rune, from, to int, sep string) int {
	pat := []rune(sep)
	for i := from; i+len(pat) <= to; i++ {
		if string(row[i:i+len(pat)]) == sep {
			return i
		}
	}
	return -1
}

func isSpace(r rune) bool { return r == ' ' || r == '\t' }

func isWord(r rune) bool {
	return r == '_' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r > 127
}

func emphasis(line *Line, row []rune, i, to, base int, images []Span) (int, bool) {
	c := row[i]
	n := 1
	if i+1 < to && row[i+1] == c {
		n = 2
	}
	if c == '_' && i > 0 && isWord(row[i-1]) {
		return 0, false
	}
	open := i + n
	if open >= to || isSpace(row[open]) {
		return 0, false
	}
	marker := strings.Repeat(string(c), n)
	for j := open; j < to; j++ {
		if row[j] == '`' {
			if k := find(row, j+1, to, "`"); k > j+1 {
				j = k
				continue
			}
		}
		if row[j] != c || isSpace(row[j-1]) || j == open {
			continue
		}
		if j+n > to || string(row[j:j+n]) != marker {
			continue
		}
		if n == 1 && j+1 < to && row[j+1] == c {
			continue
		}
		if c == '_' && j+n < to && isWord(row[j+n]) {
			continue
		}
		kind := Italic
		if n == 2 {
			kind = Bold
		}
		add(line, Span{Kind: kind, Start: base + i, End: base + j + n, Marks: []Range{{base + i, base + open}, {base + j, base + j + n}}})
		scan(line, row, open, j, base, images)
		return j + n, true
	}
	return 0, false
}

func strike(line *Line, row []rune, i, to, base int, images []Span) (int, bool) {
	open := i + 2
	if open >= to || row[i+1] != '~' || isSpace(row[open]) {
		return 0, false
	}
	for j := open; j+1 < to; j++ {
		if row[j] == '`' {
			if k := find(row, j+1, to, "`"); k > j+1 {
				j = k
				continue
			}
		}
		if row[j] != '~' || row[j+1] != '~' || j == open || isSpace(row[j-1]) {
			continue
		}
		add(line, Span{Kind: Strike, Start: base + i, End: base + j + 2, Marks: []Range{{base + i, base + open}, {base + j, base + j + 2}}})
		scan(line, row, open, j, base, images)
		return j + 2, true
	}
	return 0, false
}

func link(line *Line, row []rune, i, to, base int) (int, bool) {
	if i > 0 && row[i-1] == '!' {
		return 0, false
	}
	close := -1
	for j := i + 1; j < to; j++ {
		if row[j] == '[' {
			return 0, false
		}
		if row[j] == ']' {
			close = j
			break
		}
	}
	if close <= i+1 || close+1 >= to || row[close+1] != '(' {
		return 0, false
	}
	end := -1
	for j := close + 2; j < to; j++ {
		if row[j] == ')' {
			end = j
			break
		}
		if row[j] == '(' || isSpace(row[j]) {
			return 0, false
		}
	}
	if end < 0 {
		return 0, false
	}
	add(line, Span{
		Kind: Link, Start: base + i, End: base + end + 1,
		Marks: []Range{{base + i, base + i + 1}, {base + close, base + end + 1}},
		Href:  string(row[close+2 : end]),
	})
	return end + 1, true
}

func hasRunePrefix(rs []rune, prefix string) bool {
	if len(rs) < len(prefix) {
		return false
	}
	for k, c := range []byte(prefix) {
		if rs[k] != rune(c) {
			return false
		}
	}
	return true
}

func bareURL(line *Line, row []rune, i, to, base int) (int, bool) {
	if !hasRunePrefix(row[i:to], "http://") && !hasRunePrefix(row[i:to], "https://") {
		return 0, false
	}
	if i > 0 && isWord(row[i-1]) {
		return 0, false
	}
	j := i
	for j < to && !isSpace(row[j]) && row[j] != '<' && row[j] != '>' {
		j++
	}
	for j > i && strings.ContainsRune(".,;:!?)]'\"", row[j-1]) {
		j--
	}
	if j-i <= len("https://") {
		return 0, false
	}
	add(line, Span{Kind: URL, Start: base + i, End: base + j, Href: string(row[i:j])})
	return j, true
}
