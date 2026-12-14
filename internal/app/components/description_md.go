package components

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ilyasturki/ordo/internal/attachments"
	"github.com/ilyasturki/ordo/internal/markdown"
	"github.com/ilyasturki/ordo/internal/ui"
)

// mdFlag is what a rendered rune of a description looks like; flags combine.
type mdFlag uint16

const (
	mdBold mdFlag = 1 << iota
	mdItalic
	mdCode
	mdLink
	mdHeading
	mdQuote
	mdRule
	mdBoxOpen
	mdBoxDone
	mdStrike
)

const ruleGlyph = "───"

func (f mdFlag) style(base lipgloss.Style) lipgloss.Style {
	s := base
	switch {
	case f&mdBoxDone != 0:
		s = s.Foreground(lipgloss.Color("2")).Faint(true)
	case f&mdBoxOpen != 0:
		s = s.Foreground(lipgloss.Color("3"))
	}
	if f&(mdBold|mdHeading) != 0 {
		s = s.Bold(true)
	}
	if f&mdItalic != 0 {
		s = s.Italic(true)
	}
	if f&mdStrike != 0 {
		s = s.Strikethrough(true)
	}
	if f&mdCode != 0 {
		s = s.Foreground(lipgloss.Color("6"))
	}
	if f&mdLink != 0 {
		s = s.Foreground(lipgloss.Color("4")).Underline(true)
	}
	if f&(mdQuote|mdRule) != 0 {
		s = s.Faint(true)
	}
	return s
}

func spanFlag(k markdown.Kind) mdFlag {
	switch k {
	case markdown.Heading:
		return mdHeading
	case markdown.Quote:
		return mdQuote
	case markdown.Rule:
		return mdRule
	case markdown.Code:
		return mdCode
	case markdown.Bold:
		return mdBold
	case markdown.Italic:
		return mdItalic
	case markdown.Strike:
		return mdStrike
	case markdown.Link, markdown.URL, markdown.Image:
		return mdLink
	}
	return 0
}

// mdRenderedLine is one non-blank line of a description with its markers gone.
type mdRenderedLine struct {
	runes []rune
	flags []mdFlag
	// images are the attachment references on the line, as [start, end) rune
	// ranges of the label with the reference they name.
	images []mdImage
}

type mdImage struct {
	start, end int
	ref        attachments.Ref
}

// renderedLines is shared between frames: callers read it and never write.
func renderedLines(description string) []mdRenderedLine {
	return renderedLinesMemo.get(description, buildRenderedLines)
}

func buildRenderedLines(description string) []mdRenderedLine {
	r := markdown.Render(description)
	rs := []rune(r.Text)
	flags := make([]mdFlag, len(rs))
	for _, s := range r.Spans {
		f := spanFlag(s.Kind)
		if s.Kind == markdown.Checkbox {
			for i := s.Start; i < s.End && i < len(rs); i++ {
				if rs[i] == '☑' {
					flags[i] |= mdBoxDone
				} else {
					flags[i] |= mdBoxOpen
				}
			}
			continue
		}
		for i := s.Start; i < s.End && i < len(flags); i++ {
			flags[i] |= f
		}
	}
	var lines []mdRenderedLine
	start := 0
	for start <= len(rs) {
		end := start
		for end < len(rs) && rs[end] != '\n' {
			end++
		}
		line := mdRenderedLine{runes: rs[start:end], flags: flags[start:end]}
		for _, s := range r.Spans {
			if s.Kind != markdown.Image || s.Start < start || s.End > end {
				continue
			}
			ref := attachments.Ref{Name: strings.TrimSpace(string(rs[s.Start:s.End])), Target: s.Href}
			if ref.Internal() || filepath.IsAbs(ref.Target) {
				line.images = append(line.images, mdImage{start: s.Start - start, end: s.End - start, ref: ref})
			}
		}
		line.dropBulletBeforeBox()
		if strings.TrimSpace(string(line.runes)) != "" {
			if line.flags[0]&mdRule != 0 && len(line.images) == 0 {
				line.runes, line.flags = []rune(ruleGlyph), []mdFlag{mdRule, mdRule, mdRule}
			}
			lines = append(lines, line)
		}
		start = end + 1
	}
	return lines
}

// dropBulletBeforeBox lets a task item read as its checkbox alone.
func (l *mdRenderedLine) dropBulletBeforeBox() {
	i := 0
	for i < len(l.runes) && l.runes[i] == ' ' {
		i++
	}
	if i+2 < len(l.runes) && l.runes[i] == '•' && l.runes[i+1] == ' ' && l.flags[i+2]&(mdBoxOpen|mdBoxDone) != 0 {
		l.runes = append(l.runes[:i:i], l.runes[i+2:]...)
		l.flags = append(l.flags[:i:i], l.flags[i+2:]...)
		for k := range l.images {
			l.images[k].start -= 2
			l.images[k].end -= 2
		}
	}
}

// mdPiece is a text row's span or an image chip, before wrapping.
type mdPiece struct {
	runes []rune
	flags []mdFlag
	ref   *attachments.Ref
}

// pieces splits a line around its images, the text beside a chip trimmed.
func (l mdRenderedLine) pieces() []mdPiece {
	if len(l.images) == 0 {
		return []mdPiece{{runes: l.runes, flags: l.flags}}
	}
	var out []mdPiece
	at := 0
	text := func(from, to int, first, last bool) {
		for from < to && !first && unicode.IsSpace(l.runes[from]) {
			from++
		}
		for to > from && !last && unicode.IsSpace(l.runes[to-1]) {
			to--
		}
		if from < to && strings.TrimSpace(string(l.runes[from:to])) != "" {
			out = append(out, mdPiece{runes: l.runes[from:to], flags: l.flags[from:to]})
		}
	}
	for i, img := range l.images {
		text(at, img.start, i == 0, false)
		ref := img.ref
		out = append(out, mdPiece{ref: &ref})
		at = img.end
	}
	text(at, len(l.runes), false, true)
	return out
}

// alignFlags gives each rune of the wrapped lines the flag of the source rune it came from;
// wrapping only drops the spaces it breaks at.
func alignFlags(src []rune, flags []mdFlag, wrapped []string) [][]mdFlag {
	out := make([][]mdFlag, len(wrapped))
	at := 0
	for i, w := range wrapped {
		rs := []rune(w)
		out[i] = make([]mdFlag, len(rs))
		for j, c := range rs {
			for at < len(src) && src[at] != c {
				at++
			}
			if at < len(src) {
				out[i][j] = flags[at]
				at++
			}
		}
	}
	return out
}

func wrapPiece(p mdPiece, available int) []descriptionLine {
	text := string(p.runes)
	if text == "" || available <= 0 {
		return []descriptionLine{{text: text, flags: p.flags}}
	}
	wrapped := strings.Split(ansi.Wrap(text, available, ""), "\n")
	aligned := alignFlags(p.runes, p.flags, wrapped)
	lines := make([]descriptionLine, len(wrapped))
	for i, w := range wrapped {
		lines[i] = descriptionLine{text: w, flags: aligned[i]}
	}
	return lines
}

// cutRunes keeps the leading runes of text that fit in width cells.
func cutRunes(text string, flags []mdFlag, width int) (string, []mdFlag) {
	rs := []rune(text)
	used := 0
	for i, r := range rs {
		w := ansi.StringWidth(string(r))
		if used+w > width {
			return string(rs[:i]), flags[:i]
		}
		used += w
	}
	return text, flags
}

// withEllipsis puts … ahead of a row that continues text above the window.
func withEllipsis(l descriptionLine, available int) descriptionLine {
	text, flags := l.text, l.flags
	if available > 0 {
		text, flags = cutRunes(text, flags, available-1)
	}
	return descriptionLine{
		text:  ui.Ellipsis + text,
		flags: append([]mdFlag{0}, flags...),
		ref:   l.ref,
	}
}

// renderMd paints text with each rune's flags over base, a search match over both.
func (r *TaskLineRenderer) renderMd(text string, flags []mdFlag, base lipgloss.Style) string {
	if text == "" {
		return ""
	}
	rs := []rune(text)
	matched := make([]bool, len(rs))
	if r.searchQuery != "" {
		for _, m := range ui.MatchIndices(text, r.searchQuery) {
			from := len([]rune(text[:m[0]]))
			to := from + len([]rune(text[m[0]:m[1]]))
			for i := from; i < to; i++ {
				matched[i] = true
			}
		}
	}
	flagAt := func(i int) mdFlag {
		if i < len(flags) {
			return flags[i]
		}
		return 0
	}
	var b strings.Builder
	for i := 0; i < len(rs); {
		j := i + 1
		for j < len(rs) && matched[j] == matched[i] && flagAt(j) == flagAt(i) {
			j++
		}
		style := flagAt(i).style(base)
		if matched[i] {
			style = r.searchMatch
		}
		b.WriteString(style.Render(string(rs[i:j])))
		i = j
	}
	return b.String()
}

// plainMd is renderMd for a selected row, whose band hides the markdown styles.
func (r *TaskLineRenderer) plainMd(text string, base lipgloss.Style) string {
	return r.highlightLine(text, base)
}

// descriptionChipText is the right-hand chip of a task row: checkboxes done of all, then the images when the row is collapsed.
func (r *TaskLineRenderer) descriptionChipText(title, description string) string {
	if description == "" {
		return ""
	}
	var parts []string
	if done, total := descriptionCounts(description); total > 0 {
		glyph := "☐"
		if done > 0 {
			glyph = "☑"
		}
		parts = append(parts, fmt.Sprintf("%s %d/%d", glyph, done, total))
	}
	if !r.descriptionExpanded {
		if n := len(attachments.Refs(title + "\n" + description)); n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", attachments.Glyph, n))
		}
	}
	return strings.Join(parts, " · ")
}

// chipHoldsImages tells whether the collapsed chip counts the images, so the badge after the title leaves them out.
func (r *TaskLineRenderer) chipHoldsImages(description string) bool {
	return !r.descriptionExpanded && description != ""
}
