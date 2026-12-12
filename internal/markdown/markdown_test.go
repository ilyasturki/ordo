package markdown

import (
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOffsetsCountRunesAndUnitsCountUTF16(t *testing.T) {
	text := "😀 **é**"
	doc := Tokenize(text)
	bold := doc.Lines[0].Spans[0]
	assert.Equal(t, Bold, bold.Kind)
	assert.Equal(t, 2, bold.Start)
	assert.Equal(t, 7, bold.End)

	doc.InUTF16(NewUnits(text))
	bold = doc.Lines[0].Spans[0]
	assert.Equal(t, 3, bold.Start)
	assert.Equal(t, 8, bold.End)
	assert.Equal(t, 8, doc.Lines[0].End)
}

func TestUnitsRoundTripAndLandInsideAPairOnItsRune(t *testing.T) {
	u := NewUnits("a😀b")
	assert.Equal(t, []int{0, 1, 3, 4}, []int{u.ToUTF16(0), u.ToUTF16(1), u.ToUTF16(2), u.ToUTF16(3)})
	for r := 0; r <= 3; r++ {
		assert.Equal(t, r, u.ToRune(u.ToUTF16(r)))
	}
	assert.Equal(t, 1, u.ToRune(2))
	assert.Equal(t, 3, u.ToRune(99))
}

func TestCountsSkipCodeFences(t *testing.T) {
	done, total := Counts("- [x] a\n- [ ] b\n```\n- [ ] c\n```\n1. [X] d")
	assert.Equal(t, 2, done)
	assert.Equal(t, 3, total)
	done, total = Counts("no boxes")
	assert.Zero(t, done+total)
}

func TestSpansStayInsideTheirLineAndSorted(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	alphabet := []rune("ab *_`[]()!#>-1.x\n\t:/h😀é")
	for range 3000 {
		var b strings.Builder
		for range rng.Intn(60) {
			b.WriteRune(alphabet[rng.Intn(len(alphabet))])
		}
		text := b.String()
		n := utf8.RuneCountInString(text)
		doc := Tokenize(text)
		require.Equal(t, strings.Count(text, "\n")+1, len(doc.Lines), "%q", text)
		for _, l := range doc.Lines {
			prev := l.Start
			for _, s := range l.Spans {
				require.True(t, s.Start >= prev || s.Kind == Checkbox, "%q: unsorted %v", text, s)
				require.True(t, s.Start < s.End && s.End <= l.End && s.End <= n, "%q: %v outside its line", text, s)
				for _, m := range s.Marks {
					require.True(t, m[0] >= s.Start && m[1] <= s.End && m[0] < m[1], "%q: mark %v of %v", text, m, s)
				}
				prev = s.Start
			}
		}
		r := Render(text)
		rn := utf8.RuneCountInString(r.Text)
		for _, s := range r.Spans {
			require.True(t, s.Start < s.End && s.End <= rn, "%q: render span %v of %q", text, s, r.Text)
		}
	}
}

func TestEditsNeverPanicOnAnySelection(t *testing.T) {
	texts := []string{"", "- a", "- [ ] 😀 b\n  - c\n```\nx", "1. a\n2. ", "> q", "**b** `c` [d](e)"}
	ops := []string{OpEnter, OpIndent, OpOutdent, OpCheckbox, OpBold, OpItalic, OpCode, OpLink, OpType, OpBackspace}
	for _, text := range texts {
		n := utf8.RuneCountInString(text) + 3
		for _, op := range ops {
			for s := -1; s <= n; s++ {
				for e := -1; e <= n; e++ {
					for _, arg := range []string{"(", "`", ")"} {
						Apply(op, text, s, e, arg, true)
					}
				}
			}
		}
	}
}

func TestAnEditThatSucceededKeepsTheSelectionInsideItsText(t *testing.T) {
	for _, op := range []string{OpEnter, OpIndent, OpOutdent, OpCheckbox, OpBold, OpLink} {
		for _, text := range []string{"- a\n- b", "plain", "😀"} {
			for s := range len([]rune(text)) + 1 {
				e := Apply(op, text, s, s, "", false)
				assert.LessOrEqual(t, e.End, utf8.RuneCountInString(e.Text), "%s %q at %d", op, text, s)
			}
		}
	}
}

func BenchmarkTokenize5KB(b *testing.B) {
	line := "- [x] a **bold** line with `code`, [a link](https://example.com) and https://x.y/z é😀\n"
	text := strings.Repeat(line, 5000/len(line)+1)
	b.SetBytes(int64(len(text)))
	for b.Loop() {
		doc := Tokenize(text)
		doc.InUTF16(NewUnits(text))
	}
}

func BenchmarkRender5KB(b *testing.B) {
	text := strings.Repeat("## Head\n- [ ] a **bold** line with `code` and [a link](https://example.com)\n", 5000/70+1)
	for b.Loop() {
		Render(text)
	}
}

func BenchmarkEnter5KB(b *testing.B) {
	text := strings.Repeat("- [ ] a **bold** line with `code` and [a link](https://example.com)\n", 5000/68+1) + "- last"
	n := utf8.RuneCountInString(text)
	for b.Loop() {
		Apply(OpEnter, text, n, n, "", true)
	}
}

func TestToggleCheckboxLeavesHeadingLinesAlone(t *testing.T) {
	cases := []struct{ name, text, want string }{
		{"heading only", "# Title", "# Title"},
		{"heading among lines", "# Title\nplain\n- item", "# Title\n- [ ] plain\n- [ ] item"},
		{"deeper heading", "### Title", "### Title"},
		{"hash without space is text", "#tag", "- [ ] #tag"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := Apply(OpCheckbox, c.text, 0, len([]rune(c.text)), "", false)
			assert.Equal(t, c.want, e.Text)
		})
	}
}
