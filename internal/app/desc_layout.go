package app

import (
	"strings"
	"sync"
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
		for _, n := range descWrapLensCached(text, rs, width) {
			l.rows = append(l.rows, descRow{line: i, from: from, to: from + n})
			from += n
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

// descWrapLens is the textarea's soft wrap (bubbles v2.2.2) as the rune length of each row, kept in step by TestDescLayoutMatchesTheTextarea.
func descWrapLens(runes []rune, width int) []int {
	return descWrapLensAs(runes, width, descPlain(runes))
}

func descWrapLensAs(runes []rune, width int, plain bool) []int {
	var (
		lens    []int
		rowLen  int
		rowW    int
		wordLen int
		wordW   int
		spaces  int
	)
	flush := func() {
		lens = append(lens, rowLen)
		rowLen, rowW = 0, 0
	}
	step := func(r []rune, w int) {
		if len(r) == 1 && unicode.IsSpace(r[0]) {
			spaces++
		} else {
			wordLen += len(r)
			wordW += w
		}
		if spaces > 0 {
			if rowW+wordW+spaces > width {
				flush()
			}
			rowLen += wordLen + spaces
			rowW += wordW + spaces
			spaces, wordLen, wordW = 0, 0, 0
		} else if wordW+w > width {
			if rowLen > 0 {
				flush()
			}
			rowLen += wordLen
			rowW += wordW
			wordLen, wordW = 0, 0
		}
	}
	if plain {
		for i := range runes {
			step(runes[i:i+1], 1)
		}
	} else {
		for g := uniseg.NewGraphemes(string(runes)); g.Next(); {
			step(g.Runes(), g.Width())
		}
	}
	if rowW+wordW+spaces > width {
		flush()
		rowLen = wordLen + spaces + 1
	} else {
		rowLen += wordLen
		rowW += wordW
		if rowW == width {
			flush()
		}
		rowLen += spaces + 1
	}
	return append(lens, rowLen)
}

// descPlain is true for text of printable ASCII, one cell and one grapheme a rune.
func descPlain(runes []rune) bool {
	for _, r := range runes {
		if r < 0x20 || r > 0x7e {
			return false
		}
	}
	return true
}

type descWrapKey struct {
	text  string
	width int
}

// descWraps remembers the wrap of each line of text, so a frame wraps only the lines that changed.
var descWraps = struct {
	sync.Mutex
	lens  map[descWrapKey][]int
	bytes int
}{lens: map[descWrapKey][]int{}}

const descWrapsMaxBytes = 32 << 20

func descWrapLensCached(text string, runes []rune, width int) []int {
	key := descWrapKey{text, width}
	descWraps.Lock()
	lens, ok := descWraps.lens[key]
	descWraps.Unlock()
	if ok {
		return lens
	}
	lens = descWrapLens(runes, width)
	descWraps.Lock()
	if descWraps.bytes > descWrapsMaxBytes {
		clear(descWraps.lens)
		descWraps.bytes = 0
	}
	descWraps.lens[key] = lens
	descWraps.bytes += len(text) + 8*len(lens) + 48
	descWraps.Unlock()
	return lens
}
