package app

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openDescription(t *testing.T, text string) *model {
	t.Helper()
	p := sampleProject()
	p.Categories()[0].Tasks[0].Description = text
	m := newTestModel(t, p)
	m.ui.Screen.Width, m.ui.Screen.Height = 80, 30
	m.startDescriptionInlineEdit(rowAt(m.project, 0, 0))
	require.True(t, m.ui.Modes.IsDescriptionEdit())
	return m
}

func descKeys(t *testing.T, m *model, keys ...string) {
	t.Helper()
	for _, k := range keys {
		m.handleDescriptionEditKey(descKey(k))
	}
}

func descKey(name string) tea.KeyPressMsg {
	parts := strings.Split(name, "+")
	last := parts[len(parts)-1]
	if name == "+" {
		last = "+"
	}
	var msg tea.KeyPressMsg
	for _, mod := range parts[:len(parts)-1] {
		switch mod {
		case "ctrl":
			msg.Mod |= tea.ModCtrl
		case "alt":
			msg.Mod |= tea.ModAlt
		case "shift":
			msg.Mod |= tea.ModShift
		}
	}
	named := map[string]rune{"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab, "backspace": tea.KeyBackspace, "home": tea.KeyHome}
	if code, ok := named[last]; ok {
		msg.Code = code
		return msg
	}
	msg.Code = []rune(last)[0]
	if msg.Mod&(tea.ModCtrl|tea.ModAlt) == 0 {
		msg.Text = last
	}
	return msg
}

func descValue(m *model) string { return m.ui.DescriptionEdit.textarea.Value() }

// descCaret is the text with | at the cursor, or [ ] around the selection.
func descCaret(m *model) string {
	text, start, end := descriptionRange(&m.ui.DescriptionEdit.textarea)
	rs := []rune(text)
	if start == end {
		return string(rs[:start]) + "|" + string(rs[start:])
	}
	return string(rs[:start]) + "[" + string(rs[start:end]) + "]" + string(rs[end:])
}

func selectIn(m *model, from, to int) {
	a := &m.ui.DescriptionEdit.textarea
	setDescriptionRange(a, a.Value(), from, to)
}

func TestDescLayoutMatchesTheTextarea(t *testing.T) {
	lines := []string{
		"", "short", "a fairly long line that has to wrap more than once at narrow widths",
		"unbrokenwordunbrokenwordunbrokenwordunbrokenword", "trailing spaces   ", "exact fit 12", "渡し船の時刻表 渡し船の時刻表",
		"- [ ] a task with **bold** and `code` in it", "inside and  double  spaces",
	}
	for _, width := range []int{5, 12, 20, 33} {
		for _, text := range lines {
			ta := textarea.New()
			ta.ShowLineNumbers = false
			ta.SetPromptFunc(0, func(textarea.PromptInfo) string { return "" })
			ta.SetWidth(width)
			ta.SetValue(text)
			layout := newDescLayout(text, ta.Width())
			for col := 0; col <= len([]rune(text)); col++ {
				ta.SetCursorColumn(col)
				row, _ := layout.locate(0, col)
				info := ta.LineInfo()
				require.Equal(t, info.RowOffset, row, "width %d, %q, column %d", width, text, col)
				require.Equal(t, info.Height, len(layout.rows), "width %d, %q", width, text)
				require.Equal(t, info.CharOffset, layout.cells(0, layout.rows[row].from, col), "width %d, %q, column %d", width, text, col)
			}
		}
	}
}

func TestDescWrapPlainTextTakesTheSameRowsAsTheGraphemePath(t *testing.T) {
	text := "a fairly long line with several words, some  double spaces and a-very-long-hyphenated-token-that-overflows trailing   "
	for width := 1; width < 40; width++ {
		for end := 0; end <= len(text); end++ {
			rs := []rune(text[:end])
			require.Equal(t, descWrapLensAs(rs, width, false), descWrapLensAs(rs, width, true), "width %d, %q", width, text[:end])
		}
	}
}

func TestDescLayoutOverTheOldCacheSizeStillMatchesTheTextarea(t *testing.T) {
	var lines []string
	for i := range 600 {
		lines = append(lines, strings.Repeat("word ", 3+i%11)+"end")
	}
	text := strings.Join(lines, "\n")
	ta := textarea.New()
	ta.ShowLineNumbers = false
	ta.SetPromptFunc(0, func(textarea.PromptInfo) string { return "" })
	ta.MaxContentHeight = 1 << 30
	ta.MaxHeight = descriptionWrapCache(600)
	ta.SetWidth(24)
	ta.SetHeight(10)
	ta.SetValue(text)
	layout := newDescLayout(text, ta.Width())
	for row := 0; row < 600; row += 37 {
		ta.SetCursorColumn(0)
		for ta.Line() > row {
			ta.CursorUp()
		}
		for ta.Line() < row {
			ta.CursorDown()
		}
		for ta.LineInfo().RowOffset > 0 {
			ta.CursorUp()
		}
		got, _ := layout.locate(ta.Line(), 0)
		wantFirst := 0
		for i, r := range layout.rows {
			if r.line == ta.Line() {
				wantFirst = i
				break
			}
		}
		require.Equal(t, wantFirst, got)
	}
}

func TestDescriptionEditGrowsTheWrapCacheWithThePaste(t *testing.T) {
	m := openDescription(t, "one")
	before := m.ui.DescriptionEdit.textarea.MaxHeight
	m.ui.DescriptionEdit.textarea.SetValue(strings.Repeat("line\n", 2000))
	descKeys(t, m, "x")
	assert.Greater(t, m.ui.DescriptionEdit.textarea.MaxHeight, before)
	assert.GreaterOrEqual(t, m.ui.DescriptionEdit.textarea.MaxHeight, 2*2001)
}

func TestDescriptionEdit_ListContinuesOnShiftEnter(t *testing.T) {
	m := openDescription(t, "- one")
	descKeys(t, m, "shift+enter")
	assert.Equal(t, "- one\n- |", descCaret(m))

	descKeys(t, m, "shift+enter")
	assert.Equal(t, "- one\n|", descCaret(m), "an empty item ends the list")
}

func TestDescriptionEdit_CheckboxContinuesAsAnOpenOne(t *testing.T) {
	m := openDescription(t, "- [x] done")
	descKeys(t, m, "alt+enter")
	assert.Equal(t, "- [x] done\n- [ ] |", descCaret(m))
}

func TestDescriptionEdit_ShiftEnterOutsideAListIsAPlainNewline(t *testing.T) {
	m := openDescription(t, "plain")
	descKeys(t, m, "shift+enter")
	assert.Equal(t, "plain\n|", descCaret(m))
}

func TestDescriptionEdit_EnterStillSaves(t *testing.T) {
	m := openDescription(t, "- one")
	descKeys(t, m, "enter")
	assert.False(t, m.ui.Modes.IsDescriptionEdit())
	assert.Equal(t, "- one", m.project.Categories()[0].Tasks[0].Description)
}

func TestDescriptionEdit_TabIndentsAListItemAndShiftTabOutdentsIt(t *testing.T) {
	m := openDescription(t, "- one\n- two")
	descKeys(t, m, "tab")
	assert.Equal(t, "- one\n  - two", descValue(m))
	descKeys(t, m, "shift+tab")
	assert.Equal(t, "- one\n- two", descValue(m))
}

func TestDescriptionEdit_TabIndentsEverySelectedItem(t *testing.T) {
	m := openDescription(t, "- a\n- b\n- c")
	selectIn(m, 0, 11)
	descKeys(t, m, "tab")
	assert.Equal(t, "  - a\n  - b\n  - c", descValue(m))
}

func TestDescriptionEdit_AltXTogglesTheCheckbox(t *testing.T) {
	m := openDescription(t, "- [ ] task")
	descKeys(t, m, "alt+x")
	assert.Equal(t, "- [x] task", descValue(m))
	descKeys(t, m, "alt+x")
	assert.Equal(t, "- [ ] task", descValue(m))

	m = openDescription(t, "- plain item")
	descKeys(t, m, "alt+x")
	assert.Equal(t, "- [ ] plain item", descValue(m), "an item gets a box")
}

func TestDescriptionEdit_FormatMenuWrapsTheSelection(t *testing.T) {
	cases := map[string]struct{ key, want string }{
		"bold":   {"b", "say **hello** now"},
		"italic": {"i", "say *hello* now"},
		"code":   {"c", "say `hello` now"},
		"link":   {"k", "say [hello]() now"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			m := openDescription(t, "say hello now")
			selectIn(m, 4, 9)
			descKeys(t, m, "ctrl+o")
			assert.True(t, m.ui.DescriptionEdit.menu)
			descKeys(t, m, tc.key)
			assert.False(t, m.ui.DescriptionEdit.menu)
			assert.Equal(t, tc.want, descValue(m))
		})
	}
}

func TestDescriptionEdit_FormatMenuHeadingsAndBullets(t *testing.T) {
	m := openDescription(t, "Title")
	descKeys(t, m, "ctrl+o", "2")
	assert.Equal(t, "## Title", descValue(m))
	descKeys(t, m, "ctrl+o", "2")
	assert.Equal(t, "Title", descValue(m), "the same level again takes it off")
	descKeys(t, m, "ctrl+o", "1", "ctrl+o", "3")
	assert.Equal(t, "### Title", descValue(m), "another level replaces it")

	m = openDescription(t, "a\nb")
	selectIn(m, 0, 3)
	descKeys(t, m, "ctrl+o", "-")
	assert.Equal(t, "- a\n- b", descValue(m))
	descKeys(t, m, "ctrl+o", "-")
	assert.Equal(t, "a\nb", descValue(m))
}

func TestDescriptionEdit_EscCancelsTheFormatMenuWithoutSaving(t *testing.T) {
	m := openDescription(t, "text")
	descKeys(t, m, "ctrl+o", "esc")
	assert.True(t, m.ui.Modes.IsDescriptionEdit())
	assert.False(t, m.ui.DescriptionEdit.menu)
}

func TestDescriptionEdit_TypingAMarkerWrapsTheSelection(t *testing.T) {
	for typed, want := range map[string]string{"*": "a *word* b", "_": "a _word_ b", "`": "a `word` b", "[": "a [word] b", "(": "a (word) b"} {
		m := openDescription(t, "a word b")
		selectIn(m, 2, 6)
		descKeys(t, m, typed)
		assert.Equal(t, want, descValue(m), "typing %q", typed)
	}
}

func TestDescriptionEdit_OpeningBracketsPairAndStepOver(t *testing.T) {
	m := openDescription(t, "")
	descKeys(t, m, "(")
	assert.Equal(t, "(|)", descCaret(m))
	descKeys(t, m, "x", ")")
	assert.Equal(t, "(x)|", descCaret(m), "the closer is stepped over, not doubled")

	m = openDescription(t, "")
	descKeys(t, m, "`")
	assert.Equal(t, "`|`", descCaret(m))
	descKeys(t, m, "backspace")
	assert.Equal(t, "|", descCaret(m), "backspace takes the empty pair")
}

func TestDescriptionEdit_AMarkerKeyInPlainTextTypesNormally(t *testing.T) {
	m := openDescription(t, "2 ")
	descKeys(t, m, "*")
	assert.Contains(t, descValue(m), "*")
}

func TestDescriptionEdit_PastingAURLOverASelectionMakesALink(t *testing.T) {
	m := openDescription(t, "see the docs here")
	selectIn(m, 8, 12)
	m.handlePaste("https://example.com/docs")
	assert.Equal(t, "see the [docs](https://example.com/docs) here", descValue(m))

	m = openDescription(t, "see here")
	m.handlePaste("https://example.com")
	assert.Equal(t, "see herehttps://example.com", descValue(m), "with no selection it pastes as text")

	m = openDescription(t, "see the docs here")
	selectIn(m, 8, 12)
	m.handlePaste("two words")
	assert.Equal(t, "see the two words here", descValue(m), "other text replaces the selection")
}

func TestDescriptionEdit_MarkdownEditsUndoInOneStep(t *testing.T) {
	m := openDescription(t, "- [ ] task")
	descKeys(t, m, "alt+x")
	require.Equal(t, "- [x] task", descValue(m))
	descKeys(t, m, "ctrl+_")
	assert.Equal(t, "- [ ] task", descValue(m))
}

func TestDescriptionEdit_CtrlLSwitchesBetweenDialogAndPageAndKeepsTheChoice(t *testing.T) {
	m := openDescription(t, "alpha")
	dialog := strings.Split(ansi.Strip(m.View().Content), "\n")
	require.Contains(t, strings.Join(dialog, "\n"), "╭")

	descKeys(t, m, "ctrl+l")
	assert.True(t, m.ui.Screen.DescriptionFullPage)
	page := strings.Split(ansi.Strip(m.View().Content), "\n")
	assert.Len(t, page, 30, "the page fills the screen")
	assert.NotContains(t, strings.Join(page, "\n"), "╭")
	width, height := m.descriptionTextSize()
	assert.Equal(t, width, m.ui.DescriptionEdit.textarea.Width())
	assert.Equal(t, height, m.ui.DescriptionEdit.textarea.Height())

	descKeys(t, m, "esc")
	m.startDescriptionInlineEdit(rowAt(m.project, 0, 0))
	assert.True(t, m.ui.Screen.DescriptionFullPage, "the next edit opens as the page")
	descKeys(t, m, "ctrl+l")
	assert.False(t, m.ui.Screen.DescriptionFullPage)
	assert.Contains(t, ansi.Strip(m.View().Content), "╭")
}

func TestDescriptionEdit_TheListBehindTheDialogIsDimmed(t *testing.T) {
	m := openDescription(t, "alpha")
	view := m.View().Content
	rows := strings.Split(view, "\n")
	for _, r := range rows[:3] {
		assert.NotContains(t, r, "\x1b[7m", "no reverse band from the selected row behind the dialog: %q", r)
	}
	assert.Contains(t, rows[0], "\x1b[2m", "the rows behind are faint")
}

func TestDescriptionEdit_TheTextIsHighlightedByItsMarkdown(t *testing.T) {
	m := openDescription(t, "# Head\n**b** `c` [l](u)\n- [ ] open\n- [x] done")
	descKeys(t, m, "ctrl+home")
	view := m.descriptionEditView()
	for name, want := range map[string]string{"heading": "\x1b[1;34m", "bold": "\x1b[1m", "code": "\x1b[36m", "link": "\x1b[4;34", "open box": "\x1b[33m", "done box": "\x1b[2;32m", "marker": "\x1b[2m"} {
		assert.Contains(t, view, want, name)
	}
	plain := ansi.Strip(view)
	for _, line := range strings.Split(descValue(m), "\n") {
		assert.Contains(t, plain, line, "the text is shown whole, markers and all")
	}
}

func TestDescriptionEdit_AWrappedRowKeepsItsStyle(t *testing.T) {
	m := openDescription(t, "**"+strings.Repeat("word ", 30)+"**")
	view := m.descriptionEditView()
	assert.Greater(t, strings.Count(ansi.Strip(view), "word"), 29)
}

func TestDescriptionEdit_ThePathListOpensUnderTheCaretInThePage(t *testing.T) {
	dir := pathTree(t)
	m := openDescription(t, "")
	descKeys(t, m, "ctrl+l")
	t.Chdir(dir)
	m = sendField(t, m, "see ./b")
	rows := strings.Split(ansi.Strip(m.renderView()), "\n")
	caret := rowContaining(rows, "see ./b")
	require.GreaterOrEqual(t, caret, 0)
	assert.Contains(t, rows[caret+1], "╭")
	assert.Contains(t, rows[caret+2], "beta")
}

func TestDescriptionEdit_AnEditKeepsTheCaretWhereTheTextPutsIt(t *testing.T) {
	m := openDescription(t, "first line\n- item")
	descKeys(t, m, "shift+enter")
	assert.Equal(t, "first line\n- item\n- |", descCaret(m))
	descKeys(t, m, "x")
	assert.Equal(t, "first line\n- item\n- x|", descCaret(m))
	_ = tea.KeyPressMsg{}
}

func TestDescMarksStrikeTheTextAndDimTheMarkers(t *testing.T) {
	marks := descMarks("a ~~gone~~ b")
	assert.Zero(t, marks[0]&markStrike)
	assert.Equal(t, markStrike|markFaint, marks[2]&(markStrike|markFaint), "the opening ~~ is struck and dimmed")
	assert.Equal(t, markStrike, marks[4]&(markStrike|markFaint), "the word is struck only")
	assert.Contains(t, marks[4].style().Render("g"), "\x1b[9m")
	assert.Zero(t, marks[len(marks)-1]&markStrike)
}
