package markdown

import "strings"

// Rendered is a description as a preview reads it: no markers, bullets and checkboxes drawn as glyphs.
type Rendered struct {
	Text  string `json:"text"`
	Spans []Span `json:"spans,omitempty"`
}

const (
	bullet  = '•'
	boxOpen = '☐'
	boxDone = '☑'
)

// Render drops the markers of text and returns its styled spans, offsets in the new text.
// Heading, quote and list lines carry a span of their own kind over the line's content.
func Render(text string) Rendered {
	doc := Tokenize(text)
	rs := []rune(text)
	var out []rune
	at := make([]int, len(rs)+1)
	type styled struct {
		kind       Kind
		start, end int
		href       string
	}
	var spans []styled
	drop := make([]bool, len(rs))
	repl := map[int]rune{}
	for _, l := range doc.Lines {
		for _, m := range l.Marks {
			for i := m[0]; i < m[1]; i++ {
				drop[i] = true
			}
		}
		if l.Block == List && l.Ordered {
			for i := l.Marks[0][0]; i < l.Marks[0][1]; i++ {
				drop[i] = false
			}
		}
		for _, s := range l.Spans {
			for _, m := range s.Marks {
				for i := m[0]; i < m[1]; i++ {
					drop[i] = true
				}
			}
		}
		if l.Block == List && len(l.Marks) > 0 {
			first := l.Marks[0]
			if !l.Ordered {
				drop[first[0]] = false
				repl[first[0]] = bullet
			}
			if len(l.Marks) > 1 {
				box := l.Marks[1]
				drop[box[0]] = false
				repl[box[0]] = boxOpen
				if l.Task == TaskDone {
					repl[box[0]] = boxDone
				}
			}
		}
		if l.Block == Fence {
			if isFence(rs[l.Start:l.End]) {
				for i := l.Start; i < l.End; i++ {
					drop[i] = true
				}
				if l.End < len(rs) {
					drop[l.End] = true
				}
			}
		}
	}
	for i := range rs {
		at[i] = len(out)
		if drop[i] {
			continue
		}
		if r, ok := repl[i]; ok {
			out = append(out, r)
			continue
		}
		out = append(out, rs[i])
	}
	at[len(rs)] = len(out)
	for _, l := range doc.Lines {
		switch l.Block {
		case Heading, Quote, List, Rule:
			spans = append(spans, styled{kind: l.Block, start: at[l.Start], end: at[l.End]})
		case Fence:
			if !isFence(rs[l.Start:l.End]) {
				spans = append(spans, styled{kind: Code, start: at[l.Start], end: at[l.End]})
			}
		}
		for _, s := range l.Spans {
			spans = append(spans, styled{kind: s.Kind, start: at[s.Start], end: at[s.End], href: s.Href})
		}
	}
	r := Rendered{Text: string(out)}
	for _, s := range spans {
		if s.end > s.start {
			r.Spans = append(r.Spans, Span{Kind: s.kind, Start: s.start, End: s.end, Href: s.href})
		}
	}
	return r
}

// Counts gives the checkboxes done and in all, those inside code fences left out.
func Counts(text string) (done, total int) {
	if !strings.Contains(text, "[") {
		return 0, 0
	}
	for _, l := range Tokenize(text).Lines {
		switch l.Task {
		case TaskDone:
			done++
			total++
		case TaskOpen:
			total++
		}
	}
	return done, total
}
