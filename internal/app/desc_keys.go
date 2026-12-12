package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/ilyasturki/ordo/internal/markdown"
)

// descriptionRange is the editor's text with its selection, or its cursor twice, in rune offsets.
func descriptionRange(a *areaField) (text string, start, end int) {
	text = a.Value()
	layout := newDescLayout(text, a.Width())
	start = layout.offset(a.Line(), a.Column())
	end = start
	if from, to, ok := a.Selection(); ok {
		start, end = layout.offset(from.Row, from.Col), layout.offset(to.Row, to.Col)
	}
	return text, start, end
}

// setDescriptionRange puts text in the editor with [start, end) selected, the cursor at end.
func setDescriptionRange(a *areaField, text string, start, end int) {
	a.SetValue(text)
	a.Model, _ = a.Model.Update(nil)
	layout := newDescLayout(text, a.Width())
	at := func(offset int) (x, y int) {
		line, col := layout.lineCol(offset)
		row, x := layout.locate(line, col)
		return x, row - a.ScrollYOffset()
	}
	x, y := at(start)
	a.BeginSelection(x, y)
	if end != start {
		x, y = at(end)
		a.ExtendSelection(x, y)
	}
	a.EndSelection()
}

func (m *model) applyDescriptionEdit(e markdown.Edit) {
	a := &m.ui.DescriptionEdit.textarea
	a.edits.push(a.snap())
	a.edits.moved()
	setDescriptionRange(a, e.Text, e.Start, e.End)
}

func (m *model) descriptionApply(op, arg string) bool {
	text, start, end := descriptionRange(&m.ui.DescriptionEdit.textarea)
	e := markdown.Apply(op, text, start, end, arg, false)
	if !e.OK {
		return false
	}
	m.applyDescriptionEdit(e)
	return true
}

// descriptionMarkdownKey takes the keys that edit markdown; false leaves the key to the textarea.
func (m *model) descriptionMarkdownKey(msg tea.KeyPressMsg) bool {
	switch key := msg.String(); key {
	case "tab":
		return m.descriptionApply(markdown.OpIndent, "")
	case "shift+tab":
		m.descriptionApply(markdown.OpOutdent, "")
		return true
	case "alt+x":
		m.descriptionApply(markdown.OpCheckbox, "")
		return true
	case "shift+enter", "alt+enter":
		return m.descriptionApply(markdown.OpEnter, "")
	case "backspace":
		return m.descriptionApply(markdown.OpBackspace, "")
	case "ctrl+o":
		m.ui.DescriptionEdit.menu = true
		return true
	case "ctrl+l":
		m.ui.Screen.DescriptionFullPage = !m.ui.Screen.DescriptionFullPage
		a := &m.ui.DescriptionEdit.textarea
		m.fitDescriptionEditor(&a.Model)
		a.Model, _ = a.Model.Update(nil)
		return true
	}
	r := []rune(msg.Text)
	if len(r) != 1 || msg.Mod&(tea.ModCtrl|tea.ModAlt) != 0 {
		return false
	}
	switch {
	case r[0] == '*' || r[0] == '_':
		text, start, end := descriptionRange(&m.ui.DescriptionEdit.textarea)
		if start == end {
			return false
		}
		if e := markdown.Wrap([]rune(text), start, end, msg.Text); e.OK {
			m.applyDescriptionEdit(e)
			return true
		}
	case strings.ContainsRune("`[]()", r[0]):
		return m.descriptionApply(markdown.OpType, msg.Text)
	}
	return false
}

// descriptionFormatKey runs the key that follows ctrl+o.
func (m *model) descriptionFormatKey(key string) {
	switch key {
	case "b":
		m.descriptionApply(markdown.OpBold, "")
	case "i":
		m.descriptionApply(markdown.OpItalic, "")
	case "c":
		m.descriptionApply(markdown.OpCode, "")
	case "k":
		m.descriptionApply(markdown.OpLink, "")
	case "x":
		m.descriptionApply(markdown.OpCheckbox, "")
	case "1", "2", "3":
		m.descriptionLines(func(l []rune) []rune { return withHeading(l, int(key[0]-'0')) })
	case "-":
		m.descriptionLines(toggleBullet)
	}
}

func (m *model) descriptionLines(fn func([]rune) []rune) {
	text, start, end := descriptionRange(&m.ui.DescriptionEdit.textarea)
	out, ns, ne := mapLines([]rune(text), start, end, fn)
	if out == text {
		return
	}
	m.applyDescriptionEdit(markdown.Edit{Text: out, Start: ns, End: ne, OK: true})
}

// mapLines rewrites the lines [start, end) touches, a selection ending at a line's start leaving that line alone, and carries both ends along.
func mapLines(rs []rune, start, end int, fn func([]rune) []rune) (string, int, int) {
	var out []rune
	ns, ne := start, end
	pos := 0
	for pos <= len(rs) {
		next := pos
		for next < len(rs) && rs[next] != '\n' {
			next++
		}
		line := rs[pos:next]
		touched := pos <= end && (start <= next) && !(end == pos && start < pos)
		if touched {
			changed := fn(append([]rune{}, line...))
			delta := len(changed) - len(line)
			base := len(out)
			if start >= pos && start <= next {
				ns = base + max(start-pos+delta, 0)
			}
			if end >= pos && end <= next {
				ne = base + max(end-pos+delta, 0)
			}
			line = changed
		} else {
			if start >= pos && start <= next {
				ns = len(out) + start - pos
			}
			if end >= pos && end <= next {
				ne = len(out) + end - pos
			}
		}
		out = append(out, line...)
		if next < len(rs) {
			out = append(out, '\n')
		}
		pos = next + 1
	}
	return string(out), ns, ne
}

func leadingSpaces(l []rune) int {
	i := 0
	for i < len(l) && (l[i] == ' ' || l[i] == '\t') {
		i++
	}
	return i
}

func withHeading(l []rune, level int) []rune {
	i := leadingSpaces(l)
	if i+1 < len(l) && strings.ContainsRune("-*+", l[i]) && l[i+1] == ' ' {
		return l
	}
	n := 0
	for i+n < len(l) && l[i+n] == '#' {
		n++
	}
	rest := l[i:]
	if n > 0 && n <= 6 && i+n < len(l) && l[i+n] == ' ' {
		rest = l[i+n+1:]
	}
	if n == level {
		return append(append([]rune{}, l[:i]...), rest...)
	}
	return append(append(append([]rune{}, l[:i]...), []rune(strings.Repeat("#", level)+" ")...), rest...)
}

func toggleBullet(l []rune) []rune {
	i := leadingSpaces(l)
	if i == len(l) {
		return l
	}
	if i+1 < len(l) && (l[i] == '-' || l[i] == '*' || l[i] == '+') && l[i+1] == ' ' {
		return append(append([]rune{}, l[:i]...), l[i+2:]...)
	}
	return append(append(append([]rune{}, l[:i]...), '-', ' '), l[i:]...)
}

// linkSelectionTo turns the selected text into a link to url when the paste is a lone URL.
func (m *model) linkSelectionTo(pasted string) bool {
	url := strings.TrimSpace(pasted)
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") || strings.ContainsAny(url, " \t\r\n") {
		return false
	}
	text, start, end := descriptionRange(&m.ui.DescriptionEdit.textarea)
	if start == end {
		return false
	}
	rs := []rune(text)
	link := "[" + string(rs[start:end]) + "](" + url + ")"
	out := append(append(append([]rune{}, rs[:start]...), []rune(link)...), rs[end:]...)
	at := start + len([]rune(link))
	m.applyDescriptionEdit(markdown.Edit{Text: string(out), Start: at, End: at, OK: true})
	return true
}
