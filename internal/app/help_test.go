package app

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/config"
	"github.com/ilyasturki/ordo/internal/ui"
)

func helpModel(t *testing.T, width, height int) *model {
	t.Helper()
	m := newTestModel(t, sampleProject())
	m.ui.Screen.Width, m.ui.Screen.Height = width, height
	m.ui.Modes.ToHelp()
	return m
}

func searchHelp(t *testing.T, m *model, query string) []helpEntry {
	t.Helper()
	m.startHelpSearch()
	m.ui.Help.Query.SetValue(query)
	m.resetHelpMatch()
	sheet := m.helpSheet()
	var out []helpEntry
	for _, i := range sheet.matches(m.helpQuery()) {
		out = append(out, sheet.entries[i])
	}
	return out
}

func currentHelpEntry(t *testing.T, m *model) helpEntry {
	t.Helper()
	sheet := m.helpSheet()
	_, current := m.helpShown(sheet)
	require.GreaterOrEqual(t, current, 0)
	return sheet.entries[current]
}

func TestHelpSheet_HoldsEveryBindingOnceAtAnySize(t *testing.T) {
	commands := []taskCommand{{TaskCommand: config.TaskCommand{Key: "gw", Label: "a command whose label is far longer than any column, andwithoneunbreakablewordthatgoesonandonandon"}}}
	for width := 40; width <= 200; width++ {
		for _, height := range []int{12, 24, 45, 70} {
			m := helpModel(t, width, height)
			m.deps.setTaskCommands(commands)
			sheet := m.helpSheet()

			seen := map[int]int{}
			drawn := map[int]int{}
			for _, page := range sheet.pages {
				require.LessOrEqual(t, len(page), sheet.cols)
				for _, col := range page {
					require.LessOrEqualf(t, len(col), sheet.height, "%dx%d", width, height)
					for _, l := range col {
						if l.entry < 0 {
							continue
						}
						if !l.more {
							drawn[l.entry]++
						}
						if l.keys != "" && l.desc != "" {
							require.Lessf(t, ansi.StringWidth(l.keys), l.keyCol, "%dx%d: %q runs into %q", width, height, l.keys, l.desc)
						}
						require.LessOrEqualf(t, min(l.keyCol, sheet.width)+ansi.StringWidth(l.desc), sheet.width, "%dx%d: %q", width, height, l.desc)
					}
				}
			}
			for i, e := range sheet.entries {
				require.Equalf(t, 1, drawn[i], "%dx%d: %q", width, height, e.desc)
				if e.command == nil && e.runnable {
					seen[e.bindingIndex]++
				}
			}
			for i, b := range normalBindings {
				if b.desc != "" && b.desc != "this help" {
					require.Equalf(t, 1, seen[i], "%dx%d: %q", width, height, b.desc)
				}
			}

			lines := strings.Split(m.helpView(), "\n")
			require.Lenf(t, lines, height, "%dx%d", width, height)
			for _, line := range lines {
				require.LessOrEqualf(t, ansi.StringWidth(line), width, "%dx%d: %q", width, height, ansi.Strip(line))
			}
		}
	}
}

func TestHelpSheet_IsOnePageWhenEverythingFits(t *testing.T) {
	m := helpModel(t, 160, 45)
	assert.Len(t, m.helpSheet().pages, 1)
	assert.NotContains(t, ansi.Strip(m.helpView()), "tab next page")

	m = helpModel(t, 80, 24)
	assert.Greater(t, len(m.helpSheet().pages), 1)
	view := ansi.Strip(m.helpView())
	assert.Contains(t, view, "Navigation   Organize")
	assert.Contains(t, view, "tab next page")
}

func TestHelpSheet_ShortWordingsNameRealRows(t *testing.T) {
	descs := map[string]bool{}
	for _, s := range builtinHelpSections {
		for _, e := range s.entries {
			descs[e.desc] = true
		}
	}
	for full := range helpShortDescs {
		assert.Truef(t, descs[full], "no row says %q", full)
	}
}

func TestHelpSheet_CountLeavesOutTheRowMarks(t *testing.T) {
	m := helpModel(t, 80, 24)
	assert.Equal(t, len(m.helpSheet().entries)-len(helpMarksSection.entries), m.helpShortcutCount())
	assert.Contains(t, ansi.Strip(m.helpView()), fmt.Sprintf("%d shortcuts", m.helpShortcutCount()))
}

func TestHelpSearch_FindsTheFullAndTheShortWording(t *testing.T) {
	for query, keys := range map[string]string{
		"previous top-level": "} / {",
		"prev top-level":     "} / {",
		"shift+enter":        "shift+enter",
		"⇧enter":             "shift+enter",
		"ctrl+d/u":           "ctrl+d / ctrl+u",
		"subtasks":           "▾ 1/3  ▸ 1/3",
		"tasks under":        "▾ 1/3  ▸ 1/3",
	} {
		var found []string
		for _, e := range searchHelp(t, helpModel(t, 80, 24), query) {
			found = append(found, e.keys)
		}
		assert.Containsf(t, found, keys, "%q", query)
	}
}

func TestHelpSearch_HighlightsTheMatchAndDimsTheRest(t *testing.T) {
	m := helpModel(t, 80, 24)
	searchHelp(t, m, "undo")
	require.Equal(t, "u", currentHelpEntry(t, m).keys)
	m.stepHelpMatch(1)
	view := m.helpView()
	assert.Contains(t, view, ui.SearchMatchStyle.Render("undo"))
	assert.Contains(t, view, ui.SearchCurrentMatchStyle.Render("undo"))
	assert.Contains(t, view, ui.MutedStyle.Render("save"))
}

func TestHelpSearch_ArrowsCrossPagesAndWrap(t *testing.T) {
	m := helpModel(t, 80, 24)
	found := searchHelp(t, m, "copy")
	require.Greater(t, len(found), 2)

	pages := map[int]bool{}
	for _, want := range append(found[1:], found[0]) {
		pressKeys(m, "down")
		assert.Equal(t, want.desc, currentHelpEntry(t, m).desc)
		page, _ := m.helpShown(m.helpSheet())
		pages[page] = true
	}
	assert.Greater(t, len(pages), 1)
	pressKeys(m, "up")
	assert.Equal(t, found[len(found)-1].desc, currentHelpEntry(t, m).desc)
}

func TestHelpSheet_TabTurnsPages(t *testing.T) {
	m := helpModel(t, 80, 24)
	last := len(m.helpSheet().pages) - 1
	shown := func(mm *model) int {
		page, _ := mm.helpShown(mm.helpSheet())
		return page
	}

	am, _ := pressKeys(m, "tab")
	assert.Equal(t, 1, shown(am))
	am, _ = pressKeys(am, "shift+tab", "shift+tab")
	assert.Equal(t, last, shown(am))
}

func TestHelpSearch_TypingStartsIt(t *testing.T) {
	for _, key := range []string{"q", "j", "a"} {
		am, _ := pressKeys(helpModel(t, 80, 24), key)
		assert.True(t, am.ui.Modes.IsHelp())
		assert.Equal(t, key, am.helpQuery())
	}
	am, _ := pressKeys(helpModel(t, 80, 24), "/", "?")
	assert.Equal(t, "?", am.helpQuery())
	am, _ = pressKeys(helpModel(t, 80, 24), "?")
	assert.False(t, am.ui.Modes.IsHelp())
}

func TestHelpSearch_EnterRunsTheCurrentMatch(t *testing.T) {
	m := helpModel(t, 80, 24)
	searchHelp(t, m, "options")
	am, _ := pressKeys(m, "enter")
	assert.True(t, am.ui.Modes.IsOptions())
}

func TestHelpSearch_EnterOnAReferenceRowDoesNothing(t *testing.T) {
	m := helpModel(t, 80, 24)
	searchHelp(t, m, "swap which end")
	am, cmd := pressKeys(m, "enter")
	assert.Nil(t, cmd)
	assert.True(t, am.ui.Modes.IsHelp())
}

func TestHelpSearch_EscClearsThenCloses(t *testing.T) {
	m := helpModel(t, 80, 24)
	searchHelp(t, m, "options")
	page, _ := m.helpShown(m.helpSheet())

	after, _ := m.handleHelpKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	am := after.(model)
	assert.True(t, am.ui.Modes.IsHelp())
	assert.False(t, am.ui.Help.Searching)
	assert.Equal(t, page, am.ui.Help.Page)

	after, _ = am.handleHelpKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	assert.False(t, after.(model).ui.Modes.IsHelp())
}

func TestHelpSearch_NoMatch(t *testing.T) {
	m := helpModel(t, 80, 24)
	assert.Empty(t, searchHelp(t, m, "zzzznomatch"))
	assert.Contains(t, ansi.Strip(m.helpView()), "0 found")
}

func TestHelpSearch_FindsTheRowMarks(t *testing.T) {
	for query, keys := range map[string]string{"description": "¶", "image": "▣ / ▣2", "cut": "✂", "tag dot": "●", "▣": "▣ / ▣2"} {
		var found bool
		for _, e := range searchHelp(t, helpModel(t, 80, 24), query) {
			if e.keys == keys {
				found = true
				assert.False(t, e.runnable, "a mark is a legend, not a shortcut")
			}
		}
		assert.True(t, found, "%q should find %q", query, keys)
	}
}
