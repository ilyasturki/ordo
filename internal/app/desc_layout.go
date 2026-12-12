package app

import (
	"strings"
	"unicode"

	"github.com/rivo/uniseg"
)

// descRow is one display row: the runes [from, to) of logical line `line`, the soft-wrap's trailing spaces included.
type descRow struct{ line, from, to int }

// descLayout is where the textarea puts every rune of a value at one width.
type descLayout struct {
	lines  [][]rune
	starts []int
	rows   []descRow
}

func newDescLayout(value string, width int) descLayout {
	var l descLayout
	offset := 0
	for i, text := range strings.Split(value, "\n") {
		rs := []rune(text)
		l.lines = append(l.lines, rs)
		l.starts = append(l.starts, offset)
		offset += len(rs) + 1
		from := 0
		for _, row := range descWrap(rs, width) {
			l.rows = append(l.rows, descRow{line: i, from: from, to: from + len(row)})
			from += len(row)
		}
	}
	return l
}

// locate is the display row and cell the cursor at (line, col) is drawn on; a cursor ending a wrapped row sits at the start of the next.
func (l descLayout) locate(line, col int) (row, x int) {
	last := -1
	for i, r := range l.rows {
		if r.line != line {
			continue
		}
		last = i
		if col < r.to {
			return i, l.cells(line, r.from, col)
		}
	}
	if last < 0 {
		return 0, 0
	}
	return last, l.cells(line, l.rows[last].from, col)
}

func (l descLayout) cells(line, from, to int) int {
	rs := l.lines[line]
	to = min(to, len(rs))
	if from >= to {
		return 0
	}
	return uniseg.StringWidth(string(rs[from:to]))
}

func (l descLayout) offset(line, col int) int { return l.starts[line] + col }

func (l descLayout) lineCol(offset int) (line, col int) {
	for i := len(l.starts) - 1; i >= 0; i-- {
		if offset >= l.starts[i] {
			return i, min(offset-l.starts[i], len(l.lines[i]))
		}
	}
	return 0, 0
}

// descWrap is the textarea's soft wrap (bubbles v2.2.2), kept in step by TestDescLayoutMatchesTheTextarea.
func descWrap(runes []rune, width int) [][]rune {
	var (
		lines  = [][]rune{{}}
		word   = []rune{}
		row    int
		spaces int
	)
	for g := uniseg.NewGraphemes(string(runes)); g.Next(); {
		if r := g.Runes(); len(r) == 1 && unicode.IsSpace(r[0]) {
			spaces++
		} else {
			word = append(word, r...)
		}
		if spaces > 0 {
			if uniseg.StringWidth(string(lines[row]))+uniseg.StringWidth(string(word))+spaces > width {
				row++
				lines = append(lines, []rune{})
			}
			lines[row] = append(lines[row], word...)
			lines[row] = append(lines[row], spacesOf(spaces)...)
			spaces = 0
			word = nil
		} else if uniseg.StringWidth(string(word))+g.Width() > width {
			if len(lines[row]) > 0 {
				row++
				lines = append(lines, []rune{})
			}
			lines[row] = append(lines[row], word...)
			word = nil
		}
	}
	lineWidth := uniseg.StringWidth(string(lines[row])) + uniseg.StringWidth(string(word)) + spaces
	if lineWidth > width {
		lines = append(lines, []rune{})
		lines[row+1] = append(lines[row+1], word...)
		spaces++
		lines[row+1] = append(lines[row+1], spacesOf(spaces)...)
	} else {
		lines[row] = append(lines[row], word...)
		if lineWidth == width {
			row++
			lines = append(lines, []rune{})
		}
		spaces++
		lines[row] = append(lines[row], spacesOf(spaces)...)
	}
	return lines
}

func spacesOf(n int) []rune { return []rune(strings.Repeat(" ", n)) }
