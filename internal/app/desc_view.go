package app

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"

	"github.com/ilyasturki/ordo/internal/markdown"
	"github.com/ilyasturki/ordo/internal/ui"
)

type descMark uint16

const (
	markFaint descMark = 1 << iota
	markHeading
	markBold
	markItalic
	markCode
	markLink
	markQuote
	markBoxOpen
	markBoxDone
	markStrike
)

// descMarks is the style of every rune of text, by the markdown it sits in.
func descMarks(text string) []descMark {
	marks := make([]descMark, len([]rune(text)))
	paint := func(from, to int, m descMark) {
		for i := max(from, 0); i < to && i < len(marks); i++ {
			marks[i] |= m
		}
	}
	for _, line := range markdown.Tokenize(text).Lines {
		switch line.Block {
		case markdown.Heading:
			paint(line.Start, line.End, markHeading)
		case markdown.Quote:
			paint(line.Start, line.End, markQuote)
		case markdown.Fence:
			paint(line.Start, line.End, markCode)
		case markdown.Rule:
			paint(line.Start, line.End, markFaint)
		}
		for i, r := range line.Marks {
			if line.Block == markdown.List && line.Task != "" && i == 1 {
				continue
			}
			paint(r[0], r[1], markFaint)
		}
		for _, s := range line.Spans {
			switch s.Kind {
			case markdown.Bold:
				paint(s.Start, s.End, markBold)
			case markdown.Italic:
				paint(s.Start, s.End, markItalic)
			case markdown.Strike:
				paint(s.Start, s.End, markStrike)
			case markdown.Code:
				paint(s.Start, s.End, markCode)
			case markdown.Link, markdown.URL, markdown.Image:
				paint(s.Start, s.End, markLink)
			case markdown.Checkbox:
				if line.Task == markdown.TaskDone {
					paint(s.Start, s.End, markBoxDone)
				} else {
					paint(s.Start, s.End, markBoxOpen)
				}
			}
			if s.Kind == markdown.Checkbox {
				continue
			}
			for _, r := range s.Marks {
				paint(r[0], r[1], markFaint)
			}
		}
	}
	return marks
}

func (m descMark) style() lipgloss.Style {
	s := lipgloss.NewStyle()
	if m&markHeading != 0 {
		s = s.Bold(true).Foreground(lipgloss.Color("4"))
	}
	if m&markBold != 0 {
		s = s.Bold(true)
	}
	if m&markItalic != 0 {
		s = s.Italic(true)
	}
	if m&markStrike != 0 {
		s = s.Strikethrough(true)
	}
	if m&markCode != 0 {
		s = s.Foreground(lipgloss.Color("6"))
	}
	if m&markLink != 0 {
		s = s.Foreground(lipgloss.Color("4")).Underline(true)
	}
	if m&markBoxOpen != 0 {
		s = s.Foreground(lipgloss.Color("3"))
	}
	if m&markBoxDone != 0 {
		s = s.Foreground(lipgloss.Color("2")).Faint(true)
	}
	if m&(markFaint|markQuote) != 0 {
		s = s.Faint(true)
	}
	return s
}

var (
	descCursorStyle    = lipgloss.NewStyle().Reverse(true)
	descSelectionStyle = lipgloss.NewStyle().Reverse(true)
)

// descBody draws `height` rows of the layout from row `top`, text, selection and cursor in place, each `width` cells wide.
func descBody(l descLayout, marks []descMark, top, height, width int, cursor, selFrom, selTo int, focused bool) []string {
	out := make([]string, 0, height)
	for i := top; i < top+height; i++ {
		if i >= len(l.rows) {
			out = append(out, strings.Repeat(" ", width))
			continue
		}
		out = append(out, descRowView(l, marks, l.rows[i], width, cursor, selFrom, selTo, focused))
	}
	return out
}

func descRowView(l descLayout, marks []descMark, r descRow, width, cursor, selFrom, selTo int, focused bool) string {
	line := l.lines[r.line]
	var b strings.Builder
	cells := 0
	put := func(text string, abs int) bool {
		style := marks0(marks, abs).style()
		if selFrom <= abs && abs < selTo {
			style = descSelectionStyle
		}
		if focused && abs == cursor {
			style = descCursorStyle
		}
		w := uniseg.StringWidth(text)
		if cells+w > width {
			return false
		}
		cells += w
		b.WriteString(style.Render(text))
		return true
	}
	at := r.from
	for g := uniseg.NewGraphemes(string(line[min(r.from, len(line)):min(r.to, len(line))])); g.Next(); {
		if !put(g.Str(), l.offset(r.line, at)) {
			break
		}
		at += len(g.Runes())
	}
	for ; at < r.to && cells < width; at++ {
		if !put(" ", l.offset(r.line, at)) {
			break
		}
	}
	if cells < width {
		b.WriteString(strings.Repeat(" ", width-cells))
	}
	return b.String()
}

func marks0(marks []descMark, i int) descMark {
	if i < len(marks) {
		return marks[i]
	}
	return 0
}

// descTop is the first row shown: the textarea's own scroll, moved only as far as keeps the cursor in view.
func descTop(scroll, cursorRow, height, rows int) int {
	top := min(scroll, max(rows-height, 0))
	if cursorRow < top {
		top = cursorRow
	}
	if cursorRow >= top+height {
		top = cursorRow - height + 1
	}
	return max(top, 0)
}

// descFrame is a bordered box `inner` cells wide with the title in its top edge and the hints in its bottom edge.
func descFrame(title, hints string, body []string, inner int) string {
	edge := func(left, label, right string) string {
		label = ansi.Truncate(label, inner-1, "…")
		fill := inner + 2 - ansi.StringWidth(label) - 3
		return left + "─ " + label + " " + strings.Repeat("─", max(fill, 0)) + right
	}
	lines := []string{edge("╭", title, "╮")}
	for _, row := range body {
		lines = append(lines, "│ "+row+" │")
	}
	lines = append(lines, edge("╰", hints, "╯"))
	return strings.Join(lines, "\n")
}

func descPosition(line, col int) string { return fmt.Sprintf("%d:%d", line+1, col+1) }

func wordCount(text string) int { return len(strings.Fields(text)) }

// dimmed is the screen behind a dialog, its styles gone and its text faint.
func dimmed(content string) string {
	lines := strings.Split(ansi.Strip(content), "\n")
	for i, l := range lines {
		lines[i] = ui.MutedStyle.Render(l)
	}
	return strings.Join(lines, "\n")
}
