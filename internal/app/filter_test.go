package app

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/app/modes"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

// newTodoFilteredModel shows Alpha, Delta and Epsilon; Beta and Gamma hide in Cat A.
func newTodoFilteredModel(t *testing.T) *model {
	t.Helper()
	m := newTestModel(t, sampleProject())
	withStubStateManager(m)
	m.ui.Filter.statuses[domain.StatusTodo] = true
	m.rebuildPositions()
	return m
}

func onHiddenRow(t *testing.T) *model {
	t.Helper()
	m := newTodoFilteredModel(t)
	selectRow(t, m, selection.FocusHidden, "c1")
	return m
}

func dispatchKeys(m *model, keys ...string) tea.Cmd {
	var cmd tea.Cmd
	for _, k := range keys {
		cmd = m.dispatchNormalKey(k)
	}
	return cmd
}

func TestHiddenRowFollowsTheCategorysLastShownRow(t *testing.T) {
	m := newTodoFilteredModel(t)

	assert.Equal(t, []string{"project:", "separator:c1", "task:t1", "hidden:c1", "separator:c2", "task:t4", "task:t5"}, rowIDs(m))
	lineWith(t, screen(m), "(2 hidden by the filter)")
}

func TestHiddenRowOnlyWhileAFilterHidesTasks(t *testing.T) {
	m := newTestModel(t, sampleProject())
	assert.NotContains(t, rowIDs(m), "hidden:c1")

	m.ui.Filter.statuses[domain.StatusTodo] = true
	m.ui.Filter.statuses[domain.StatusInProgress] = true
	m.ui.Filter.statuses[domain.StatusCompleted] = true
	m.rebuildPositions()
	assert.NotContains(t, rowIDs(m), "hidden:c1", "a filter that hides nothing adds no row")
}

func TestHiddenRowReplacesTheFalseNoTasksPlaceholder(t *testing.T) {
	m := newTestModel(t, sampleProject())
	m.ui.Filter.categories["c1"] = true
	m.rebuildPositions()

	lines := screen(m)
	assert.NotContains(t, strings.Join(lines, "\n"), "(no tasks)")
	header := lineWith(t, lines, "Cat B")
	for i, l := range lines {
		if l == header {
			assert.Contains(t, lines[i+1], "(2 hidden by the filter)", "no blank between a header and its only row")
		}
	}
}

func TestHiddenRowCountsNoSeparatorAndNoContextParent(t *testing.T) {
	m := newTestModel(t, domain.Project{ID: "p1", Tasks: domain.Rows([]domain.Category{{ID: "c1", Name: "Cat", Tasks: []domain.Task{
		{ID: "parent", Title: "Parent", Status: domain.StatusCompleted},
		{ID: "child", Title: "Child", Status: domain.StatusTodo, ParentID: "parent"},
		{ID: "done", Title: "Done", Status: domain.StatusCompleted},
		{ID: "sep", Kind: domain.KindSeparator},
	}}})})
	m.ui.Filter.statuses[domain.StatusTodo] = true
	m.rebuildPositions()

	lineWith(t, screen(m), "(1 hidden by the filter)")
	assert.Contains(t, rowIDs(m), "separator:sep")
}

func TestEnterOnHiddenRowShowsItsCategorysTasks(t *testing.T) {
	for _, key := range []string{"enter", "space"} {
		t.Run(key, func(t *testing.T) {
			m := onHiddenRow(t)
			stub := m.deps.StateManager.(*stubStateManager)
			m.saveFilter()

			m, _ = pressKeys(m, key)

			assert.Equal(t, []string{"project:", "separator:c1", "task:t1", "task:t2", "task:t3", "hidden:c1", "separator:c2", "task:t4", "task:t5"}, rowIDs(m), "the row stays where it is")
			assert.Equal(t, "task:t2", cursorItem(t, m), "the cursor lands on the first task it shows")
			lines := screen(m)
			lineWith(t, lines, "(hide the 2 filtered out)")
			assert.Contains(t, lineWith(t, lines, "Beta"), "Beta (filtered out)")
			assert.Contains(t, lineWith(t, lines, "Gamma"), "Gamma (filtered out)")
			assert.NotContains(t, lineWith(t, lines, "Alpha"), "filtered out")
			assert.Equal(t, "Hidden again by esc, or on leaving the top-level note", m.ui.Screen.StatusMsg)
			assert.Equal(t, data.Filter{Statuses: []string{"todo"}}, stub.filters["p1"], "the saved filter stays")
			assert.True(t, m.ui.Filter.IsStatusEnabled(domain.StatusTodo))
			assert.Equal(t, domain.StatusInProgress, taskStatus(m, "t2"), "no task changed")
		})
	}
}

func peekingModel(t *testing.T) *model {
	t.Helper()
	m, _ := pressKeys(onHiddenRow(t), "enter")
	require.Equal(t, "task:t2", cursorItem(t, m))
	return m
}

func TestPeekLastsUntilTheCursorLeavesTheCategory(t *testing.T) {
	t.Run("up", func(t *testing.T) {
		m, _ := pressKeys(peekingModel(t), "j", "k", "k", "k")
		assert.Equal(t, "separator:c1", cursorItem(t, m))
		assert.Contains(t, rowIDs(m), "task:t3", "moving inside the category, header included, keeps the tasks")

		m, _ = pressKeys(m, "k")
		assert.Equal(t, "project:", cursorItem(t, m))
		assert.NotContains(t, rowIDs(m), "task:t2")
		assert.NotContains(t, rowIDs(m), "task:t3")
		lineWith(t, screen(m), "(2 hidden by the filter)")
	})
	t.Run("down", func(t *testing.T) {
		m, _ := pressKeys(peekingModel(t), "j", "j")
		assert.Equal(t, "hidden:c1", cursorItem(t, m))
		assert.Contains(t, rowIDs(m), "task:t3", "the row is still in the category")

		m, _ = pressKeys(m, "j")
		assert.Equal(t, "separator:c2", cursorItem(t, m))
		assert.Equal(t, []string{"project:", "separator:c1", "task:t1", "hidden:c1", "separator:c2", "task:t4", "task:t5"}, rowIDs(m))
	})
}

func hiddenSectionsModel(t *testing.T) *model {
	t.Helper()
	m := newTestModel(t, domain.Project{ID: "p1", Tasks: domain.Rows([]domain.Category{{ID: "c1", Name: "Cat", Tasks: []domain.Task{
		{ID: "todo", Title: "Todo", Status: domain.StatusTodo},
		{ID: "old", Title: "Old", Status: domain.StatusCompleted},
		{ID: "sep", Title: "Done", Kind: domain.KindSeparator},
		{ID: "done", Title: "Shipped", Status: domain.StatusCompleted},
		{ID: "gone", Title: "Dropped", Status: domain.StatusCancelled},
	}}})})
	m.ui.Filter.statuses[domain.StatusTodo] = true
	m.rebuildPositions()
	return m
}

func TestSeparatorsStayRealUnderAFilter(t *testing.T) {
	m := hiddenSectionsModel(t)
	assert.Equal(t, []string{"project:", "separator:c1", "task:todo", "separator:sep", "hidden:c1"}, rowIDs(m))
	lines := screen(m)
	assert.Contains(t, ansi.Strip(lineWith(t, lines, "Done")), "┄┄┄ Done · 2 hidden ┄")
	lineWith(t, lines, "(3 hidden by the filter)")

	selectRow(t, m, selection.FocusHidden, "c1")
	m, _ = pressKeys(m, "enter")
	assert.Equal(t, []string{"project:", "separator:c1", "task:todo", "task:old", "separator:sep", "task:done", "task:gone", "hidden:c1"}, rowIDs(m), "the peek shows every row")
	assert.Contains(t, ansi.Strip(lineWith(t, screen(m), "Done")), "Done · 2 hidden", "the count stays during a peek")
}

func TestEveryKeyWorksOnASeparatorUnderAFilter(t *testing.T) {
	onSep := func(t *testing.T) *model {
		m := hiddenSectionsModel(t)
		withStubStateManager(m)
		selectRow(t, m, selection.FocusSeparator, "sep")
		return m
	}
	t.Run("two separators in a row", func(t *testing.T) {
		m := onSep(t)
		m, _ = pressKeys(m, "_")
		tasks := m.project.Categories()[0].Tasks
		require.Len(t, tasks, 6)
		next := tasks[3]
		require.True(t, next.IsSeparator())
		assert.Equal(t, []string{"project:", "separator:c1", "task:todo", "separator:sep", "separator:" + next.ID, "hidden:c1"}, rowIDs(m))
		assert.Equal(t, "separator:"+next.ID, cursorItem(t, m))

		m, _ = pressKeys(m, "_")
		require.Len(t, m.project.Categories()[0].Tasks, 7)
		third := m.project.Categories()[0].Tasks[4]
		assert.Equal(t, "separator:"+third.ID, cursorItem(t, m), "a second one lands under the first")

		m, _ = pressKeys(m, "d")
		assert.Len(t, m.project.Categories()[0].Tasks, 6)
		m, _ = pressKeys(m, "k", "d")
		assert.Equal(t, []string{"todo", "old", "sep", "done", "gone"}, taskIDs(m.project.Categories()[0]), "both new separators deleted")
	})
	t.Run("relabel", func(t *testing.T) {
		m := onSep(t)
		m, _ = pressKeys(m, "enter")
		assert.True(t, m.ui.Modes.IsEdit())
		m, _ = pressKeys(m, "!", "enter")
		assert.Equal(t, "Done!", m.project.Categories()[0].Tasks[2].Title)
	})
	t.Run("move", func(t *testing.T) {
		m := onSep(t)
		m, _ = pressKeys(m, "K")
		assert.Equal(t, "sep", m.project.Categories()[0].Tasks[0].ID, "up over the shown task")
		assert.Equal(t, "separator:sep", cursorItem(t, m))
		m, _ = pressKeys(m, "J")
		assert.Equal(t, "todo", m.project.Categories()[0].Tasks[0].ID)
		assert.Equal(t, "separator:sep", cursorItem(t, m))
	})
	t.Run("a note below", func(t *testing.T) {
		for _, key := range []string{"o", "-"} {
			m := onSep(t)
			m, _ = pressKeys(m, key, "h", "i", "enter")
			note := m.project.Categories()[0].Tasks[3]
			assert.True(t, note.IsNote(), key)
			assert.Equal(t, "hi", note.Title, key)
			assert.Equal(t, "separator:"+note.ID, cursorItem(t, m), "%s: the note stays in view while the cursor is on it", key)
		}
	})
	t.Run("a task below", func(t *testing.T) {
		m := onSep(t)
		m.ui.Filter.statuses = map[string]bool{domain.StatusCompleted: true}
		m.rebuildPositions()
		selectRow(t, m, selection.FocusSeparator, "sep")
		m, _ = pressKeys(m, "a", "n", "e", "w", "enter")
		task := m.project.Categories()[0].Tasks[3]
		assert.Equal(t, "new", task.Title)
		assert.Equal(t, "task:"+task.ID, cursorItem(t, m), "held in view though the filter hides a todo")
		assert.Contains(t, lineWith(t, screen(m), "new"), "(filtered out)")
		m, _ = pressKeys(m, "esc", "k")
		assert.NotContains(t, rowIDs(m), "task:"+task.ID, "gone once the cursor leaves it")
	})
}

func TestEnterOnTheRowHidesThePeekAgain(t *testing.T) {
	for _, key := range []string{"enter", "space"} {
		t.Run(key, func(t *testing.T) {
			m, _ := pressKeys(peekingModel(t), "j", "j")
			stub := m.deps.StateManager.(*stubStateManager)
			m.saveFilter()
			require.Equal(t, "hidden:c1", cursorItem(t, m))

			m, _ = pressKeys(m, key)

			assert.Equal(t, []string{"project:", "separator:c1", "task:t1", "hidden:c1", "separator:c2", "task:t4", "task:t5"}, rowIDs(m))
			assert.Equal(t, "hidden:c1", cursorItem(t, m), "the cursor stays on the row")
			lineWith(t, screen(m), "(2 hidden by the filter)")
			assert.Equal(t, "Hidden by the filter again", m.ui.Screen.StatusMsg)
			assert.Equal(t, data.Filter{Statuses: []string{"todo"}}, stub.filters["p1"], "the saved filter stays")

			m, _ = pressKeys(m, key)
			assert.Contains(t, rowIDs(m), "task:t2", "and it toggles back")
		})
	}
}

func TestEscHidesThePeekAgain(t *testing.T) {
	t.Run("from a row it hides, the cursor goes to the hidden row", func(t *testing.T) {
		m := peekingModel(t)
		stub := m.deps.StateManager.(*stubStateManager)
		m.saveFilter()

		m, _ = pressKeys(m, "esc")

		assert.NotContains(t, rowIDs(m), "task:t2")
		assert.Equal(t, "hidden:c1", cursorItem(t, m))
		assert.Equal(t, "Hidden by the filter again", m.ui.Screen.StatusMsg)
		assert.Equal(t, data.Filter{Statuses: []string{"todo"}}, stub.filters["p1"], "the saved filter stays")
	})
	t.Run("from a row that stays, the cursor stays", func(t *testing.T) {
		m, _ := pressKeys(peekingModel(t), "k")
		require.Equal(t, "task:t1", cursorItem(t, m))

		m, _ = pressKeys(m, "esc")

		assert.NotContains(t, rowIDs(m), "task:t2")
		assert.Equal(t, "task:t1", cursorItem(t, m))
	})
	t.Run("from the category header, the cursor stays", func(t *testing.T) {
		m, _ := pressKeys(peekingModel(t), "k", "k")
		require.Equal(t, "separator:c1", cursorItem(t, m))

		m, _ = pressKeys(m, "esc")

		assert.NotContains(t, rowIDs(m), "task:t2")
		assert.Equal(t, "separator:c1", cursorItem(t, m))
	})
	t.Run("a row an edit took out of the filter stays held", func(t *testing.T) {
		m, _ := pressKeys(peekingModel(t), "space")
		require.True(t, m.ui.Filter.holds("t2"))

		m, _ = pressKeys(m, "esc")

		assert.Equal(t, "task:t2", cursorItem(t, m))
		assert.NotContains(t, rowIDs(m), "task:t3")
	})
	t.Run("without a peek it does nothing", func(t *testing.T) {
		m := onHiddenRow(t)
		m, _ = pressKeys(m, "esc")
		assert.Equal(t, "hidden:c1", cursorItem(t, m))
		assert.Empty(t, m.ui.Screen.StatusMsg)
	})
}

func TestEscGoesThroughSearchPeekAndCutOneAtATime(t *testing.T) {
	m := newTodoFilteredModel(t)
	selectRow(t, m, selection.FocusTask, "t1")
	m.cutSelectedTask()
	selectRow(t, m, selection.FocusHidden, "c1")
	m, _ = pressKeys(m, "enter")
	require.True(t, m.ui.Filter.peeks("c1"))
	m.ui.Search.query = "beta"

	m, _ = pressKeys(m, "esc")
	assert.Empty(t, m.ui.Search.query)
	assert.True(t, m.ui.Filter.peeks("c1"), "the search highlight goes first")
	assert.True(t, m.ui.Clipboard.IsCut)

	m, _ = pressKeys(m, "esc")
	assert.False(t, m.ui.Filter.peeks("c1"), "then the peek")
	assert.True(t, m.ui.Clipboard.IsCut, "the cut survives")

	m, _ = pressKeys(m, "esc")
	assert.False(t, m.ui.Clipboard.IsCut, "then the cut")
}

func TestHiddenRowCountsTheSameDuringAPeek(t *testing.T) {
	m := peekingModel(t)
	assert.Equal(t, 2, hiddenByFilter(blockAt(m.project.Tasks, m.project.Categories()[0].Index), &m.ui.Filter))
	assert.Equal(t, 0, hiddenByFilter(blockAt(m.project.Tasks, m.project.Categories()[1].Index), &m.ui.Filter), "another category has none")

	m, _ = pressKeys(m, "space")
	require.True(t, m.ui.Filter.holds("t2"))
	lineWith(t, screen(m), "(hide the 1 filtered out)")

	m, _ = pressKeys(m, "j")
	lineWith(t, screen(m), "(hide the 2 filtered out)")
}

func TestVisualRangeKeepsThePeekUntilVisualModeEnds(t *testing.T) {
	m, _ := pressKeys(peekingModel(t), "j", "v", "j", "j")
	require.True(t, m.ui.Modes.IsVisual())
	assert.Equal(t, "task:t4", cursorItem(t, m))
	assert.Contains(t, rowIDs(m), "task:t2", "a visual range may still reach back")

	m, _ = pressKeys(m, "esc")
	assert.NotContains(t, rowIDs(m), "task:t2")
	assert.NotContains(t, rowIDs(m), "task:t3")
}

func TestEditWhilePeekingFollowsTheHeldRowRules(t *testing.T) {
	m, _ := pressKeys(peekingModel(t), "j", "v", "j", "j", "space")
	require.NotEqual(t, domain.StatusTodo, taskStatus(m, "t4"))

	m, _ = pressKeys(m, "esc")
	assert.Equal(t, "task:t4", cursorItem(t, m))
	assert.NotContains(t, rowIDs(m), "task:t2", "the peek ended")
	assert.Contains(t, rowIDs(m), "task:t3", "the edited row is held while the cursor sits on a held row")

	m, _ = pressKeys(m, "k")
	assert.NotContains(t, rowIDs(m), "task:t3")
	assert.NotContains(t, rowIDs(m), "task:t4")
}

func TestEditInsideThePeekKeepsTheRowWithoutTheHeldNotice(t *testing.T) {
	m, _ := pressKeys(peekingModel(t), "space")
	require.Equal(t, domain.StatusCompleted, taskStatus(m, "t2"))
	assert.Equal(t, "task:t2", cursorItem(t, m))
	assert.NotEqual(t, "Hidden by the filter once you move off it", m.ui.Screen.StatusMsg)

	m, _ = pressKeys(m, "j", "k")
	assert.Contains(t, lineWith(t, screen(m), "Beta"), "Beta (filtered out)", "moving off it inside the category keeps it")
}

func TestPeekEndsOnFilterChangeUndoRedoAndReload(t *testing.T) {
	t.Run("filter change", func(t *testing.T) {
		m := peekingModel(t)
		m.ui.Filter.SetView(FilterViewPriority)
		m.ui.Filter.ToggleSelected(m.project.Tasks)
		assert.False(t, m.ui.Filter.peeks("c1"))
	})
	t.Run("clear all", func(t *testing.T) {
		m := peekingModel(t)
		m.ui.Filter.ClearAll()
		assert.False(t, m.ui.Filter.peeks("c1"))
	})
	t.Run("undo and redo", func(t *testing.T) {
		m, _ := pressKeys(peekingModel(t), "space", "u")
		assert.False(t, m.ui.Filter.peeks("c1"))
		assert.Equal(t, domain.StatusInProgress, taskStatus(m, "t2"))
		assert.NotContains(t, rowIDs(m), "task:t2")

		selectRow(t, m, selection.FocusHidden, "c1")
		m, _ = pressKeys(m, "enter")
		require.True(t, m.ui.Filter.peeks("c1"))
		m, _ = pressKeys(m, "ctrl+r")
		assert.False(t, m.ui.Filter.peeks("c1"))
		assert.NotContains(t, rowIDs(m), "task:t2")
	})
	t.Run("reload", func(t *testing.T) {
		m := newStoredModel(t, sampleProject())
		m.ui.Filter.statuses[domain.StatusTodo] = true
		m.rebuildPositions()
		cat := m.project.Categories()[0].ID
		selectRow(t, m, selection.FocusHidden, cat)
		m, _ = pressKeys(m, "enter")
		require.True(t, m.ui.Filter.peeks(cat))

		m.reloadProject()

		assert.False(t, m.ui.Filter.peeks(cat))
		assert.Contains(t, rowIDs(m), "hidden:"+cat)
	})
}

func TestHiddenRowRefusesRowActions(t *testing.T) {
	for _, keys := range [][]string{
		{"d"}, {"y"}, {"Y"}, {"p"}, {"x"}, {"e"}, {"ctrl+t"}, {"v"}, {"-"}, {"_"},
		{"J"}, {"K"}, {">"}, {"<"}, {"m"}, {"ctrl+a"}, {"ctrl+x"}, {"t"}, {"T"},
		{"shift+space"}, {"shift+enter"}, {"g", "t"}, {"g", "x"}, {"g", "y"},
	} {
		t.Run(strings.Join(keys, ""), func(t *testing.T) {
			m := onHiddenRow(t)
			before := cloneProject(m.project)

			cmd := dispatchKeys(m, keys...)

			assert.Nil(t, cmd)
			assert.Equal(t, before, m.project)
			assert.True(t, m.ui.Modes.IsNormal(), "no dialog opens")
			assert.False(t, m.ui.Visual.Active)
			assert.Equal(t, "hidden:c1", cursorItem(t, m))
			assert.True(t, m.ui.Filter.HasActiveFilter())
		})
	}
}

func TestTerminalPasteRefusesTheHiddenRow(t *testing.T) {
	m := onHiddenRow(t)
	before := cloneProject(m.project)

	next, cmd := m.Update(tea.PasteMsg{Content: "one\ntwo"})
	m2 := next.(model)

	assert.Nil(t, cmd)
	assert.Equal(t, before, m2.project)
	assert.True(t, m2.ui.Modes.IsNormal(), "no paste chooser opens")
	assert.Equal(t, "Paste onto a task or a note", m2.ui.Screen.StatusMsg)
}

func TestEveryBindingSurvivesTheHiddenRow(t *testing.T) {
	for _, b := range normalBindings {
		name := fmt.Sprintf("%c%s", max(b.prefix, ' '), b.keys[0])
		t.Run(name, func(t *testing.T) {
			m := onHiddenRow(t)
			m.deps.Store = data.NewStore(t.TempDir())
			assert.NotPanics(t, func() { b.action(m) })
		})
	}
}

func TestAddOnHiddenRowAppendsToItsCategory(t *testing.T) {
	m := onHiddenRow(t)

	m.startAddingTask()

	require.True(t, m.ui.Modes.IsEdit())
	tasks := m.project.Categories()[0].Tasks
	assert.Equal(t, m.ui.Edit.newItemID, tasks[len(tasks)-1].ID)
	assert.Equal(t, []string{"project:", "separator:c1", "task:t1", "task:" + m.ui.Edit.newItemID, "hidden:c1"}, rowIDs(m)[:5])
}

func TestVisualModeStepsOverTheHiddenRow(t *testing.T) {
	m := newTodoFilteredModel(t)
	selectRow(t, m, selection.FocusTask, "t1")
	m.enterVisualMode()

	m.visualMoveCursor(1)
	assert.Equal(t, "separator:c2", cursorItem(t, m))
	m.visualMoveCursor(1)

	assert.Equal(t, "task:t4", cursorItem(t, m))
	for _, p := range m.visualSelectedPositions() {
		assert.NotEqual(t, selection.FocusHidden, p.Kind)
	}
}

func TestSearchSkipsTheHiddenRow(t *testing.T) {
	m := newTodoFilteredModel(t)
	for _, r := range m.searchRows() {
		if r.Kind == selection.FocusHidden {
			assert.False(t, m.rowMatches(r, "hidden"))
		}
	}
}

func TestCursorOnHiddenRowIsRemembered(t *testing.T) {
	m := onHiddenRow(t)
	cursor, ok := m.currentCursor()
	require.True(t, ok)
	assert.Equal(t, data.Cursor{Kind: "hidden", CategoryID: "c1"}, cursor)

	m.ui.Selection.SetSelected(0)
	require.True(t, m.restoreCursor(cursor))
	assert.Equal(t, "hidden:c1", cursorItem(t, m))

	m.ui.Filter.ClearAll()
	m.rebuildPositions()
	require.True(t, m.restoreCursor(cursor))
	assert.Equal(t, "separator:c1", cursorItem(t, m), "without the filter it lands on the category")
}

func TestShortcutBarShowsTheFilterIsOn(t *testing.T) {
	m := newTestModel(t, sampleProject())
	assert.Contains(t, ansi.Strip(m.renderShortcutBar()), "f filter ")

	m = newTodoFilteredModel(t)
	assert.Contains(t, ansi.Strip(m.renderShortcutBar()), "f filtered")
	assert.NotContains(t, ansi.Strip(m.renderShortcutBar()), "clear filter")

	selectRow(t, m, selection.FocusHidden, "c1")
	assert.True(t, strings.HasPrefix(ansi.Strip(m.renderShortcutBar()), "enter show 2"))

	m, _ = pressKeys(m, "enter")
	assert.True(t, strings.HasPrefix(ansi.Strip(m.renderShortcutBar()), "esc hide 2"), "from a row of the peek")

	m, _ = pressKeys(m, "j", "j")
	require.Equal(t, "hidden:c1", cursorItem(t, m))
	assert.True(t, strings.HasPrefix(ansi.Strip(m.renderShortcutBar()), "enter hide 2"), "from the row itself")

	m, _ = pressKeys(m, "enter")
	assert.True(t, strings.HasPrefix(ansi.Strip(m.renderShortcutBar()), "enter show 2"), "back to where it started")
}

func TestCutBarSaysEscHidesThePeekFirst(t *testing.T) {
	m := newTodoFilteredModel(t)
	selectRow(t, m, selection.FocusTask, "t1")
	m.cutSelectedTask()
	assert.Contains(t, ansi.Strip(m.renderShortcutBar()), "esc cancel cut")

	selectRow(t, m, selection.FocusHidden, "c1")
	m, _ = pressKeys(m, "enter")
	bar := ansi.Strip(m.renderShortcutBar())
	assert.Contains(t, bar, "esc hide 2")
	assert.NotContains(t, bar, "cancel cut")
	assert.Contains(t, ansi.Strip(ui.RenderHints(cutShortcuts)), "esc cancel cut", "the shared hints stay as they were")
}

func TestFilterKeyOpensTheDialogFromTheHiddenRow(t *testing.T) {
	m := onHiddenRow(t)

	dispatchKeys(m, "f")

	assert.Equal(t, modes.ModeFilter, m.ui.Modes.Current())
}

func taskStatus(m *model, id string) string {
	return m.taskByID(id).Status
}

func TestStatusCycleKeepsTheRowUntilTheCursorLeaves(t *testing.T) {
	m := newTodoFilteredModel(t)
	selectRow(t, m, selection.FocusTask, "t1")

	m, _ = pressKeys(m, "space")
	assert.Equal(t, domain.StatusInProgress, taskStatus(m, "t1"))
	assert.Equal(t, "task:t1", cursorItem(t, m))
	assert.Contains(t, lineWith(t, screen(m), "Alpha"), "Alpha (filtered out)")
	assert.Equal(t, "Hidden by the filter once you move off it", m.ui.Screen.StatusMsg)

	m, _ = pressKeys(m, "space", "space")
	assert.Equal(t, domain.StatusCancelled, taskStatus(m, "t1"), "space walks the whole cycle")
	assert.Equal(t, "task:t1", cursorItem(t, m))

	m, _ = pressKeys(m, "space")
	assert.Equal(t, domain.StatusTodo, taskStatus(m, "t1"))
	assert.NotContains(t, lineWith(t, screen(m), "Alpha"), "filtered out", "back in the filter, no mark")

	m, _ = pressKeys(m, "space", "j")
	assert.NotContains(t, rowIDs(m), "task:t1")
	assert.Equal(t, "hidden:c1", cursorItem(t, m))
	lineWith(t, screen(m), "(3 hidden by the filter)")
}

func TestEveryFilterEditKeepsTheRow(t *testing.T) {
	green := func(m *model) {
		m.ui.TagClip = TagClipboard{Set: true, Color: domain.TagGreen}
		m.ui.TagCopiedLast = true
	}
	pickGreen := func(m *model) {
		m.startTagEdit()
		m.ui.TagEdit.colorIdx = tagColorIndex(domain.TagGreen)
		m.finishTagEdit()
	}
	untagged := func(f *FilterState) { f.tags[""] = true }
	cases := map[string]struct {
		filter func(f *FilterState)
		setup  func(m *model)
		keys   []string
		act    func(m *model)
	}{
		"priority up":    {filter: func(f *FilterState) { f.priorities[""] = true }, keys: []string{"ctrl+a", "ctrl+a"}},
		"priority down":  {filter: func(f *FilterState) { f.priorities[""] = true }, keys: []string{"ctrl+x"}},
		"reverse status": {filter: func(f *FilterState) { f.statuses[domain.StatusInProgress] = true }, keys: []string{"shift+space"}},
		"tag cycle":      {filter: untagged, keys: []string{"t", "t"}},
		"tag picker":     {filter: untagged, act: pickGreen},
		"tag paste":      {filter: untagged, setup: green, keys: []string{"p"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			m := newTestModel(t, sampleProject())
			withStubStateManager(m)
			tc.filter(&m.ui.Filter)
			m.rebuildPositions()
			if tc.setup != nil {
				tc.setup(m)
			}
			selectRow(t, m, selection.FocusTask, "t2")
			before := cloneProject(m.project)

			if tc.act != nil {
				tc.act(m)
			}
			m, _ = pressKeys(m, tc.keys...)

			require.NotEqual(t, before, m.project, "the edit landed")
			assert.Equal(t, "task:t2", cursorItem(t, m))
			assert.Contains(t, lineWith(t, screen(m), "Beta"), "(filtered out)")

			m, _ = pressKeys(m, "k")
			assert.NotEqual(t, "task:t2", cursorItem(t, m))
			assert.NotContains(t, rowIDs(m), "task:t2")
		})
	}
}

func TestVisualEditsKeepTheRangeUntilVisualModeEnds(t *testing.T) {
	m := newTodoFilteredModel(t)
	selectRow(t, m, selection.FocusTask, "t4")

	m, _ = pressKeys(m, "v", "j", "space")
	assert.True(t, m.ui.Modes.IsVisual())
	assert.Equal(t, domain.StatusInProgress, taskStatus(m, "t5"))
	m, _ = pressKeys(m, "k", "j")
	assert.Len(t, m.visualSelectedPositions(), 2, "moving inside the range drops nothing")

	m, _ = pressKeys(m, "esc")
	assert.Contains(t, rowIDs(m), "task:t4", "the cursor still sits on a held row")
	assert.Contains(t, rowIDs(m), "task:t5")

	m, _ = pressKeys(m, "g", "g")
	assert.NotContains(t, rowIDs(m), "task:t4")
	assert.NotContains(t, rowIDs(m), "task:t5")
	lineWith(t, screen(m), "(2 hidden by the filter)")
}

func TestVisualTagPasteKeepsTheRows(t *testing.T) {
	m := newTestModel(t, sampleProject())
	withStubStateManager(m)
	m.ui.Filter.tags[""] = true
	m.rebuildPositions()
	m.ui.TagClip = TagClipboard{Set: true, Color: domain.TagGreen}
	selectRow(t, m, selection.FocusTask, "t4")

	m, _ = pressKeys(m, "v", "j", "p")

	assert.True(t, m.ui.Modes.IsNormal())
	assert.Equal(t, "task:t5", cursorItem(t, m))
	assert.Contains(t, rowIDs(m), "task:t4")
	assert.Contains(t, rowIDs(m), "task:t5")
}

func TestHeldRowMovesWithJAndKInsteadOfItsCategory(t *testing.T) {
	m := newTodoFilteredModel(t)
	selectRow(t, m, selection.FocusTask, "t4")

	m, _ = pressKeys(m, "space", "J")
	assert.Equal(t, []string{"t5", "t4"}, taskIDs(m.project.Categories()[1]))
	assert.Equal(t, "task:t4", cursorItem(t, m))

	m, _ = pressKeys(m, "K")
	assert.Equal(t, []string{"t4", "t5"}, taskIDs(m.project.Categories()[1]))
	assert.Equal(t, []string{"c1", "c2"}, []string{m.project.Categories()[0].ID, m.project.Categories()[1].ID})
	assert.Equal(t, "task:t4", cursorItem(t, m))
}

func TestHeldRowsGoOnFilterChangeUndoAndRedo(t *testing.T) {
	held := func(t *testing.T) *model {
		m := newTodoFilteredModel(t)
		selectRow(t, m, selection.FocusTask, "t1")
		m, _ = pressKeys(m, "space")
		require.True(t, m.ui.Filter.holding())
		return m
	}

	t.Run("filter change", func(t *testing.T) {
		m := held(t)
		m.ui.Filter.SetView(FilterViewPriority)
		m.ui.Filter.ToggleSelected(m.project.Tasks)
		assert.False(t, m.ui.Filter.holding())
	})
	t.Run("undo and redo", func(t *testing.T) {
		m := held(t)
		m, _ = pressKeys(m, "u")
		assert.False(t, m.ui.Filter.holding())
		assert.Equal(t, domain.StatusTodo, taskStatus(m, "t1"))
		m, _ = pressKeys(m, "ctrl+r")
		assert.False(t, m.ui.Filter.holding())
		assert.NotContains(t, rowIDs(m), "task:t1")
	})
	t.Run("reload", func(t *testing.T) {
		m := newStoredModel(t, sampleProject())
		m.ui.Filter.statuses[domain.StatusTodo] = true
		m.rebuildPositions()
		first := m.project.Categories()[0].Tasks[0].ID
		selectRow(t, m, selection.FocusTask, first)
		m, _ = pressKeys(m, "space")
		require.True(t, m.ui.Filter.holding())

		m.reloadProject()

		assert.False(t, m.ui.Filter.holding())
		assert.NotContains(t, rowIDs(m), "task:"+first)
	})
}

func TestSavedFilterNamesTheEmptyBucketsNone(t *testing.T) {
	f := NewFilterState()
	f.statuses[domain.StatusTodo] = true
	f.priorities[""] = true
	f.priorities[domain.PriorityHigh] = true
	f.tags[""] = true
	f.categories["c1"] = true

	saved := f.saved()

	assert.Equal(t, data.Filter{Statuses: []string{"todo"}, Priorities: []string{"high", "none"}, Categories: []string{"c1"}, Tags: []string{"none"}}, saved)
	back := filterStateFrom(saved)
	assert.Equal(t, f.saved(), back.saved())
	assert.True(t, back.IsPriorityEnabled(""))
	assert.True(t, back.IsTagEnabled(""))
}

func TestRestoredFilterDropsValuesNoRowOffers(t *testing.T) {
	f := filterStateFrom(data.Filter{Statuses: []string{"todo", "someday"}, Tags: []string{"purple"}})

	assert.Equal(t, 1, f.StatusCount())
	assert.Zero(t, f.TagCount(), "a value no row could untick is dropped")
}

func TestRestoredFilterReadsADiamondAsItsDot(t *testing.T) {
	f := filterStateFrom(data.Filter{Tags: []string{"cyan-diamond", "cyan"}})

	assert.Equal(t, 1, f.TagCount())
	assert.True(t, f.IsTagEnabled(domain.TagCyan))
}

func TestPriorityFilterOffersMediumInItsPlace(t *testing.T) {
	m := newTestModel(t, sampleProject())
	view := m.filterPriorityView()
	var at []int
	for _, label := range []string{"Critical", "High", "Medium", "Low", "Trivial"} {
		at = append(at, strings.Index(view, label))
	}
	assert.True(t, slices.IsSorted(at) && at[0] >= 0, "labels in order: %v", at)
	assert.NotContains(t, view, "None")
	assert.Equal(t, "Medium", formatPriorityLabel(domain.PriorityMedium))
}

func TestRestoredFilterFoldsMediumIntoTheMissingPriority(t *testing.T) {
	f := filterStateFrom(data.Filter{Priorities: []string{domain.LegacyPriorityMedium, data.FilterNone, domain.PriorityLow}})

	assert.Equal(t, 2, f.PriorityCount())
	assert.True(t, f.IsPriorityEnabled(domain.PriorityMedium))
	assert.Equal(t, []string{domain.PriorityLow, data.FilterNone}, f.saved().Priorities)
}

func TestFilterSavesOnEveryChange(t *testing.T) {
	m := newTestModel(t, sampleProject())
	stub := withStubStateManager(m)
	m.ui.Modes.ToFilter()

	m.handleFilterKey(keyPress("enter")) // Status
	m.handleFilterKey(keyPress("space")) // Todo
	assert.Equal(t, data.Filter{Statuses: []string{"todo"}}, stub.filters["p1"])

	m.ui.Filter.SetView(FilterViewHub)
	m.ui.Filter.hubSelected = FilterHubClearAll
	m.handleFilterKey(keyPress("enter"))
	assert.NotContains(t, stub.filters, "p1", "clear all leaves nothing behind")

	m = newTodoFilteredModel(t)
	stub = m.deps.StateManager.(*stubStateManager)
	m.saveFilter()
	require.Contains(t, stub.filters, "p1")
	selectRow(t, m, selection.FocusHidden, "c1")
	dispatchKeys(m, "enter")
	assert.Equal(t, data.Filter{Statuses: []string{"todo"}}, stub.filters["p1"], "enter on a hidden row leaves the saved filter alone")
}

func TestFilterAndItsCursorSurviveARestart(t *testing.T) {
	dir := t.TempDir()
	projects := filepath.Join(dir, "projects")
	require.NoError(t, os.MkdirAll(projects, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(projects, sampleProject().ID+".json"), []byte("{}"), 0o644))
	before := data.NewStateManager(dir, "")
	require.NoError(t, before.Load())
	m := newTestModel(t, sampleProject())
	m.deps.StateManager = before
	m.ui.Modes.ToFilter()
	m.handleFilterKey(keyPress("enter"))
	m.handleFilterKey(keyPress("space"))
	m.handleFilterKey(keyPress("q"))
	selectRow(t, m, selection.FocusHidden, "c1")
	m.saveCursorState()

	after := data.NewStateManager(dir, "")
	require.NoError(t, after.Load())
	restarted := newTestModel(t, sampleProject())
	restarted.deps.StateManager = after
	restarted.ui.Filter = loadFilterState(after, restarted.project)
	restarted.rebuildPositions()
	restarted.applyStoredCursor()

	assert.True(t, restarted.ui.Filter.IsStatusEnabled(domain.StatusTodo))
	assert.Equal(t, "hidden:c1", cursorItem(t, restarted), "the cursor lands on a row only the filter makes")
}

func TestEachProjectOpensWithItsOwnFilter(t *testing.T) {
	store := data.NewStore(t.TempDir())
	require.NoError(t, store.Ensure())
	alpha, err := store.ImportProject(domain.Project{Name: "Alpha", Tasks: domain.Rows([]domain.Category{{ID: "ca", Name: "Cat"}})})
	require.NoError(t, err)
	beta, err := store.ImportProject(domain.Project{Name: "Beta", Tasks: domain.Rows([]domain.Category{{ID: "cb", Name: "Cat"}})})
	require.NoError(t, err)

	m := newTestModel(t, alpha)
	stub := withStubStateManager(m)
	m.deps.Store = store
	stub.filters[beta.ID] = data.Filter{Statuses: []string{"todo"}}
	open := func(target int) {
		m.ui.Picker = ProjectPickerState{projects: summaries(alpha, beta), selected: target}
		m.selectProject()
	}

	open(1)
	assert.True(t, m.ui.Filter.IsStatusEnabled(domain.StatusTodo))
	open(0)
	assert.False(t, m.ui.Filter.HasActiveFilter())

	open(1)
	m.ui.Picker.startAdding()
	m.ui.Picker.input.SetValue("Gamma")
	m.createProjectFromPicker()
	assert.False(t, m.ui.Filter.HasActiveFilter(), "a new project starts clean")

	m.ui.Picker = ProjectPickerState{projects: summaries(alpha, beta), selected: 1}
	m.ui.ConfirmDelete = ConfirmDeleteState{Kind: ConfirmDeleteProject, ProjectID: beta.ID}
	m.confirmDeleteProject()
}

func TestDeletedCategoryLeavesTheFilter(t *testing.T) {
	t.Run("on load", func(t *testing.T) {
		m := newTestModel(t, sampleProject())
		stub := withStubStateManager(m)
		stub.filters["p1"] = data.Filter{Categories: []string{"gone", "c2"}}

		f := loadFilterState(stub, m.project)

		assert.Equal(t, 1, f.CategoryCount())
		assert.Equal(t, []string{"gone", "c2"}, stub.filters["p1"].Categories, "a load never writes: a view can arrive before its category")
	})
	t.Run("on delete", func(t *testing.T) {
		m := newTestModel(t, sampleProject())
		stub := withStubStateManager(m)
		m.ui.Filter.categories["c1"] = true
		m.saveFilter()
		m.rebuildPositions()
		selectRow(t, m, selection.FocusSeparator, "c1")

		m.confirmDeleteAction()

		assert.False(t, m.ui.Filter.HasActiveFilter())
		assert.Equal(t, []string{"c1"}, stub.filters["p1"].Categories, "prunes in memory only")
		assert.Contains(t, rowIDs(m), "task:t4", "the rest of the project shows again")
	})
}
