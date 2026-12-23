package app

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
)

// shapeOf renders a category's tasks as IDs, a subtask as "id<parent".
func shapeOf(cat domain.Category) []string {
	out := make([]string, len(cat.Tasks))
	for i, t := range cat.Tasks {
		out[i] = t.ID
		if t.ParentID != "" && t.ParentID != cat.ID {
			out[i] += "<" + t.ParentID
		}
	}
	return out
}

func categoryOrder(p domain.Project) []string {
	out := make([]string, len(p.Categories()))
	for i, c := range p.Categories() {
		out[i] = c.ID
	}
	return out
}

func catByID(t *testing.T, m *model, id string) domain.Category {
	t.Helper()
	i, err := m.project.FindCategoryByID(id)
	require.NoError(t, err)
	return m.project.Categories()[i]
}

func typeTitle(m *model, title string) {
	m.ui.Edit.input.SetValue(title)
	m.finishEditing()
}

func TestAddAtTheCursorsDepth(t *testing.T) {
	t.Run("a on a subtask adds a sibling subtask", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "pick")
		m.startAddingTask()
		typeTitle(m, "Vibrate")
		ui := catByID(t, m, "ui")
		require.Len(t, ui.Tasks, 5)
		assert.Equal(t, "timer", ui.Tasks[2].ParentID)
		assert.Equal(t, "Vibrate", ui.Tasks[2].Title)
	})
	t.Run("a on a parent adds after its subtasks", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "timer")
		m.startAddingTask()
		typeTitle(m, "Next")
		ui := catByID(t, m, "ui")
		assert.Equal(t, "Next", ui.Tasks[3].Title)
		assert.Equal(t, ui.ID, ui.Tasks[3].ParentID)
	})
	t.Run("- below a subtask lands after the parent's block", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "pick")
		m.startAddingSeparator()
		ui := catByID(t, m, "ui")
		assert.True(t, ui.Tasks[3].IsSeparator())
		assert.Equal(t, ui.ID, ui.Tasks[3].ParentID)
		assert.Equal(t, "sets", ui.Tasks[4].ID)
	})
	t.Run("a on a deep row adds a sibling at its depth", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusTask, "leaf")
		m.startAddingTask()
		typeTitle(m, "Bud")
		cat := m.project.Categories()[0]
		assert.Equal(t, "Bud", cat.Tasks[4].Title)
		assert.Equal(t, "story", cat.Tasks[4].ParentID)
		assert.Equal(t, 3, domain.Depth(cat.Tasks, 4))
		assertNestingValid(t, m.project)
	})
	t.Run("a on a row that holds rows adds after its whole subtree", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusTask, "epic")
		m.startAddingTask()
		typeTitle(m, "Next")
		cat := m.project.Categories()[0]
		assert.Equal(t, "Next", cat.Tasks[5].Title)
		assert.Equal(t, "area", cat.Tasks[5].ParentID)
		assertNestingValid(t, m.project)
	})
	t.Run("- below a deep row lands after the top-level row that holds it", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusTask, "leaf")
		m.startAddingSeparator()
		cat := m.project.Categories()[0]
		assert.True(t, cat.Tasks[7].IsSeparator())
		assert.Equal(t, cat.ID, cat.Tasks[7].ParentID)
		assert.Equal(t, "solo", cat.Tasks[8].ID)
		assertNestingValid(t, m.project)
	})
}

func TestNestKeys(t *testing.T) {
	t.Run("> nests a task under the one above and < brings it back", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "sets")
		m.nestSelected(true)
		assert.Equal(t, []string{"timer", "pick<timer", "sound<timer", "sets<timer"}, shapeOf(catByID(t, m, "ui")))
		assert.Equal(t, "task:sets", cursorItem(t, m))

		m.nestSelected(false)
		assert.Equal(t, []string{"timer", "pick<timer", "sound<timer", "sets"}, shapeOf(catByID(t, m, "ui")))

		m.undo()
		assert.Equal(t, []string{"timer", "pick<timer", "sound<timer", "sets<timer"}, shapeOf(catByID(t, m, "ui")))
	})
	t.Run("nesting under a folded parent unfolds it", func(t *testing.T) {
		m := newNestedModel(t)
		m.ui.Fold.Toggle("timer")
		m.rebuildPositions()
		selectRow(t, m, selection.FocusTask, "sets")
		m.nestSelected(true)
		assert.False(t, m.ui.Fold.IsFolded("timer"))
		assert.Equal(t, "task:sets", cursorItem(t, m))
	})
	t.Run("each > goes one level deeper and each < one level out", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "sound")
		m.nestSelected(true)
		assert.Equal(t, []string{"timer", "pick<timer", "sound<pick", "sets"}, shapeOf(catByID(t, m, "ui")))

		selectRow(t, m, selection.FocusTask, "sets")
		for _, want := range []string{"sets<timer", "sets<pick", "sets<sound"} {
			m.nestSelected(true)
			assert.Equal(t, []string{"timer", "pick<timer", "sound<pick", want}, shapeOf(catByID(t, m, "ui")))
		}
		ui := catByID(t, m, "ui")
		assert.Equal(t, 3, domain.Depth(ui.Tasks, 3))
		assert.Equal(t, 3*levelWidth("icons"), taskIndent(m.project.Tasks, ui.Index+1+3, "icons"))
		assert.Equal(t, "task:sets", cursorItem(t, m))

		for _, want := range []string{"sets<pick", "sets<timer", "sets"} {
			m.nestSelected(false)
			assert.Equal(t, []string{"timer", "pick<timer", "sound<pick", want}, shapeOf(catByID(t, m, "ui")))
		}
		assertNestingValid(t, m.project)
	})
	t.Run("< takes a row out with its subtree, after its parent's", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusTask, "story")
		m.nestSelected(false)
		assert.Equal(t, []string{"area", "epic<area", "story<area", "leaf<story", "twig<story", "memo<area", "chore<area", "solo"},
			shapeOf(m.project.Categories()[0]))
	})
	t.Run("> puts a task under the note above", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusTask, "chore")
		m.nestSelected(true)
		assert.Equal(t, "memo", m.project.Categories()[0].Tasks[6].ParentID)
		assert.Equal(t, 2*levelWidth("icons"), taskIndent(m.project.Tasks, rowAt(m.project, 0, 6), "icons"))
	})
	t.Run("> and < move a note like a task", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusSeparator, "memo")
		m.nestSelected(true)
		assert.Equal(t, []string{"area", "epic<area", "story<epic", "leaf<story", "twig<story", "memo<epic", "chore<area", "solo"},
			shapeOf(m.project.Categories()[0]))
		assert.Equal(t, "separator:memo", cursorItem(t, m))

		m.nestSelected(false)
		assert.Equal(t, "area", m.project.Categories()[0].Tasks[5].ParentID)
	})
	t.Run("a separator still doesn't nest", func(t *testing.T) {
		m := newTestModel(t, separatorProject())
		require.True(t, m.selectSeparator(0, 1))
		before := shapeOf(m.project.Categories()[0])
		m.nestSelected(true)
		assert.Equal(t, "A separator doesn't nest", m.ui.Screen.StatusMsg)
		assert.Equal(t, before, shapeOf(m.project.Categories()[0]))
		assert.Equal(t, 0, m.ui.History.UndoDepth())
	})
	t.Run("refusals say why", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "pick")
		m.nestSelected(true)
		assert.Contains(t, m.ui.Screen.StatusMsg, "Nothing above", "a first child has no sibling above")

		selectRow(t, m, selection.FocusTask, "timer")
		m.nestSelected(true)
		assert.Contains(t, m.ui.Screen.StatusMsg, "Nothing above")

		selectRow(t, m, selection.FocusSeparator, "v2")
		m.nestSelected(false)
		assert.Contains(t, m.ui.Screen.StatusMsg, "top level")
		assert.Equal(t, 0, m.ui.History.UndoDepth(), "a refused nest leaves no undo step")
	})
	t.Run("> nests a top-level note under the one above, < takes it back", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusSeparator, "v1")
		m, _ = pressKeys(m, ">")
		assert.Equal(t, []string{"v2", "ui", "api"}, categoryOrder(m.project))
		assert.Equal(t, "api", m.project.Tasks[m.rowIndex("v1")].ParentID)
		assert.Equal(t, 1, m.ui.History.UndoDepth())

		m, _ = pressKeys(m, "<")
		assert.Equal(t, []string{"v2", "ui", "api", "v1"}, categoryOrder(m.project))
		assert.Equal(t, 2, m.ui.History.UndoDepth())
	})
	t.Run("visual > nests the selected top-level notes under the one above", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusSeparator, "ui")
		m.enterVisualMode()
		m.visualMoveCursor(1)
		m.visualNest(true)
		assert.Equal(t, []string{"v2", "api", "v1"}, categoryOrder(m.project))
		assert.Equal(t, "v2", m.project.Tasks[m.rowIndex("ui")].ParentID)
	})
	t.Run("visual > nests every selected task", func(t *testing.T) {
		p := sampleProject()
		m := newTestModel(t, p)
		selectRow(t, m, selection.FocusTask, "t2")
		m.enterVisualMode()
		m.visualMoveCursor(1)
		m.visualNest(true)
		assert.Equal(t, []string{"t1", "t2<t1", "t3<t1"}, shapeOf(m.project.Categories()[0]))
		m.visualNest(false)
		assert.Equal(t, []string{"t1", "t2", "t3"}, shapeOf(m.project.Categories()[0]))
	})
}

func TestBlockMoves(t *testing.T) {
	t.Run("J moves a parent with its subtasks", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "timer")
		m.moveSelectedRow(1)
		assert.Equal(t, []string{"sets", "timer", "pick<timer", "sound<timer"}, shapeOf(catByID(t, m, "ui")))
		assert.Equal(t, "task:timer", cursorItem(t, m))
	})
	t.Run("a subtask moves among its siblings only", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "pick")
		m.moveSelectedRow(1)
		assert.Equal(t, []string{"timer", "sound<timer", "pick<timer", "sets"}, shapeOf(catByID(t, m, "ui")))
		m.moveSelectedRow(1)
		assert.Equal(t, "Already at the bottom of its parent", m.ui.Screen.StatusMsg)
	})
	t.Run("K hops a parent's whole block", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "sets")
		m.moveSelectedRow(-1)
		assert.Equal(t, []string{"sets", "timer", "pick<timer", "sound<timer"}, shapeOf(catByID(t, m, "ui")))
	})
	t.Run("a block crosses into the next category with its subtasks", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "timer")
		m.moveSelectedRow(1)
		m.moveSelectedRow(1)
		assert.Equal(t, []string{"sets"}, shapeOf(catByID(t, m, "ui")))
		assert.Equal(t, []string{"timer", "pick<timer", "sound<timer", "auth"}, shapeOf(catByID(t, m, "api")))
	})
	t.Run("a deep row moves with its subtree, among its siblings only", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusTask, "epic")
		m.moveSelectedRow(1)
		assert.Equal(t, []string{"area", "memo<area", "epic<area", "story<epic", "leaf<story", "twig<story", "chore<area", "solo"},
			shapeOf(m.project.Categories()[0]))

		selectRow(t, m, selection.FocusTask, "twig")
		m.moveSelectedRow(1)
		assert.Equal(t, "Already at the bottom of its parent", m.ui.Screen.StatusMsg)
		assertNestingValid(t, m.project)
	})
	t.Run("J on a category moves it one place with its rows", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusSeparator, "ui")
		m.moveSelectedRow(1)
		assert.Equal(t, []string{"v2", "api", "ui", "v1"}, categoryOrder(m.project))
		assert.Equal(t, []string{"timer", "pick<timer", "sound<timer", "sets"}, shapeOf(catByID(t, m, "ui")))
	})
	t.Run("S reverses the categories and keeps the cursor's row", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "auth")
		m.reverseCategories()
		assert.Equal(t, []string{"v1", "api", "ui", "v2"}, categoryOrder(m.project))
		assert.Equal(t, "task:auth", cursorItem(t, m))
	})
}

func TestDeleteHandlesChildren(t *testing.T) {
	press := func(m *model, key string) *model {
		next, _ := m.handleKeyMsg(tea.KeyPressMsg{Text: key, Code: rune(key[0])})
		mm := next.(model)
		return &mm
	}
	t.Run("deleting a parent asks, then takes its subtasks", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "timer")
		m.deleteSelected()
		require.True(t, m.ui.Modes.IsConfirmDelete())
		assert.Contains(t, m.confirmDeleteView(), `Delete task "Rest timer" and the 2 rows under it?`)
		assert.Contains(t, ansi.Strip(m.confirmDeleteView()), "Keep its rows")
		m = press(m, "y")
		assert.Equal(t, []string{"sets"}, shapeOf(catByID(t, m, "ui")))
		assert.Len(t, m.ui.Clipboard.Tasks, 3, "p puts the whole block back")
	})
	t.Run("s keeps the subtasks, top-level", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "timer")
		m.deleteSelected()
		m = press(m, "s")
		assert.Equal(t, []string{"pick", "sound", "sets"}, shapeOf(catByID(t, m, "ui")))
	})
	t.Run("deleting a deep parent takes its whole subtree", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusTask, "epic")
		m.deleteSelected()
		assert.Contains(t, m.confirmDeleteView(), `Delete task "Epic" and the 3 rows under it?`)
		m = press(m, "y")
		assert.Equal(t, []string{"area", "memo<area", "chore<area", "solo"}, shapeOf(m.project.Categories()[0]))
		assert.Len(t, m.ui.Clipboard.Tasks, 4)
		m.undo()
		assert.Equal(t, shapeOf(deepProject().Categories()[0]), shapeOf(m.project.Categories()[0]))
	})
	t.Run("s hands a deep parent's rows to its own parent", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusTask, "epic")
		m.deleteSelected()
		m = press(m, "s")
		assert.Equal(t, []string{"area", "story<area", "leaf<story", "twig<story", "memo<area", "chore<area", "solo"},
			shapeOf(m.project.Categories()[0]))
		assertNestingValid(t, m.project)
	})
	t.Run("a note that holds rows asks too", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusSeparator, "area")
		m.deleteSelected()
		require.True(t, m.ui.Modes.IsConfirmDelete(), "d on a migrated sub-category must not drop its tasks unasked")
		assert.Contains(t, m.confirmDeleteView(), `Delete note "Area" and the 6 rows under it?`)
		m = press(m, "s")
		assert.Equal(t, []string{"epic", "story<epic", "leaf<story", "twig<story", "memo", "chore", "solo"},
			shapeOf(m.project.Categories()[0]))
	})
	t.Run("an empty note still goes at once", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusSeparator, "memo")
		m.deleteSelected()
		assert.False(t, m.ui.Modes.IsConfirmDelete())
		assert.NotContains(t, shapeOf(m.project.Categories()[0]), "memo<area")
	})
	t.Run("a top-level note offers to keep its rows", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusSeparator, "ui")
		m.deleteSelected()
		assert.Contains(t, m.confirmDeleteView(), `Delete note "ui" and the 4 rows under it?`)
		assert.Contains(t, m.confirmDeleteView(), "Keep")
		m = press(m, "s")
		assert.Equal(t, []string{"v2", "timer", "sets", "api", "v1"}, categoryOrder(m.project))
		m.undo()
		assert.Equal(t, []string{"v2", "ui", "api", "v1"}, categoryOrder(m.project))

		selectRow(t, m, selection.FocusSeparator, "ui")
		m.deleteSelected()
		m = press(m, "y")
		assert.Equal(t, []string{"v2", "api", "v1"}, categoryOrder(m.project))
		m.undo()
		assert.Equal(t, []string{"v2", "ui", "api", "v1"}, categoryOrder(m.project))
		assert.Equal(t, []string{"timer", "pick<timer", "sound<timer", "sets"}, shapeOf(catByID(t, m, "ui")))
	})
	t.Run("k does nothing for a leaf", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "sets")
		m.deleteSelected()
		m = press(m, "k")
		assert.True(t, m.ui.Modes.IsConfirmDelete())
	})
}

func TestAddNeverEditsAnotherRow(t *testing.T) {
	t.Run("a new task the filter would hide stays in view while it is edited", func(t *testing.T) {
		for _, anchor := range []string{"sets", "pick"} {
			m := newNestedModel(t)
			m.ui.Filter.statuses[domain.StatusCompleted] = true
			m.rebuildPositions()
			selectRow(t, m, selection.FocusTask, anchor)
			withStubStateManager(m)
			m.startAddingTask()
			require.True(t, m.ui.Modes.IsEdit(), anchor)
			id := m.ui.Edit.newItemID
			assert.Equal(t, "task:"+id, cursorItem(t, m), anchor)
			m, _ = pressKeys(m, "n", "e", "w", "enter")
			assert.Equal(t, "ui", catByID(t, m, "ui").Name, anchor)
			assert.Equal(t, "new", m.taskByID(id).Title, anchor)
		}
	})
	t.Run("a folded category unfolds for the new task", func(t *testing.T) {
		m := newNestedModel(t)
		m.ui.Fold.Toggle("api")
		m.rebuildPositions()
		selectRow(t, m, selection.FocusSeparator, "api")
		m.startAddingTask()
		assert.False(t, m.ui.Fold.IsFolded("api"))
		typeTitle(m, "Login")
		api := catByID(t, m, "api")
		assert.Equal(t, "api", api.Name)
		assert.Equal(t, "Login", api.Tasks[0].Title)
	})
	t.Run("a new separator lands above a top-level note, which stays folded", func(t *testing.T) {
		m := newNestedModel(t)
		m.ui.Fold.Toggle("api")
		m.rebuildPositions()
		selectRow(t, m, selection.FocusSeparator, "api")
		m.startAddingSeparator()
		assert.True(t, m.ui.Fold.IsFolded("api"))
		at := m.rowIndex("api")
		sep := m.project.Tasks[at-1]
		assert.Equal(t, "", sep.ParentID)
		assert.Equal(t, "separator:"+sep.ID, cursorItem(t, m))
	})
}

func TestAddedSubtaskTurnedSeparatorLeavesTheBlock(t *testing.T) {
	m := newNestedModel(t)
	selectRow(t, m, selection.FocusTask, "pick")
	m.startAddingTask()
	require.True(t, m.pasteLinesInEdit("# Heading\n- a"))
	ui := catByID(t, m, "ui")
	assert.Equal(t, []string{"timer", "pick<timer", "sound<timer"}, shapeOf(ui)[:3])
	assert.True(t, ui.Tasks[3].IsSeparator())
	assert.Equal(t, "a", ui.Tasks[4].Title)
	assertNestingValid(t, m.project)
}

func TestAddedRowTwoLevelsDownTurnedSeparatorReachesTheTopLevel(t *testing.T) {
	m := newNestedModel(t)
	catByID(t, m, "ui").Tasks[2].ParentID = "pick"
	m.rebuildPositions()
	selectRow(t, m, selection.FocusTask, "sound")
	m.startAddingTask()
	require.True(t, m.pasteLinesInEdit("# Heading\n- a"))
	ui := catByID(t, m, "ui")
	assert.Equal(t, []string{"timer", "pick<timer", "sound<pick"}, shapeOf(ui)[:3])
	assert.True(t, ui.Tasks[3].IsSeparator())
	assert.Equal(t, ui.ID, ui.Tasks[3].ParentID)
	assert.Equal(t, "a", ui.Tasks[4].Title)
	assertNestingValid(t, m.project)
}

func TestAddedSubtaskTurnedNoteStaysUnderItsParent(t *testing.T) {
	m := newNestedModel(t)
	selectRow(t, m, selection.FocusTask, "pick")
	m.startAddingTask()
	require.True(t, m.pasteLinesInEdit("> Remember\n- a"))
	ui := catByID(t, m, "ui")
	require.True(t, ui.Tasks[2].IsNote(), "%v", shapeOf(ui))
	assert.Equal(t, "timer", ui.Tasks[2].ParentID)
	assertNestingValid(t, m.project)
}

func TestEditorPasteShowsSubtasksOfAFoldedParent(t *testing.T) {
	m := newNestedModel(t)
	m.ui.Fold.Toggle("timer")
	m.rebuildPositions()
	selectRow(t, m, selection.FocusTask, "timer")
	m.startEditing()
	require.True(t, m.pasteLinesInEdit("- Rest timer\n  - vibrate"))
	assert.False(t, m.ui.Fold.IsFolded("timer"))
	ui := catByID(t, m, "ui")
	assert.Equal(t, "task:"+ui.Tasks[3].ID, cursorItem(t, m))
	assert.NotEmpty(t, ui.UpdatedAt)
}

func TestNestRefusesARowTheFilterHides(t *testing.T) {
	m := newTestModel(t, sampleProject())
	withStubStateManager(m)
	require.NoError(t, m.project.Categories()[0].Tasks[2].SetStatus(domain.StatusTodo))
	m.ui.Filter.statuses[domain.StatusTodo] = true
	m.rebuildPositions()
	selectRow(t, m, selection.FocusTask, "t3")
	m.nestSelected(true)
	assert.Equal(t, "Can't nest: the filter hides the row above", m.ui.Screen.StatusMsg)
	assert.Equal(t, []string{"t1", "t2", "t3"}, shapeOf(m.project.Categories()[0]))
	assert.Equal(t, 0, m.ui.History.UndoDepth())
}

func TestReverseOfOneCategoryIsANoop(t *testing.T) {
	p := nestedProject()
	p.Tasks = domain.Rows(p.Categories()[1:2])
	m := newTestModel(t, p)
	withStubStateManager(m)
	m.reverseCategories()
	assert.Equal(t, 0, m.ui.History.UndoDepth())
	assert.Equal(t, []string{"timer", "pick<timer", "sound<timer", "sets"}, shapeOf(m.project.Categories()[0]))
}

func TestAOnAVersionAddsAnEmptyCategoryBesideIt(t *testing.T) {
	oldestFirst := domain.Project{ID: "p1", Tasks: domain.Rows([]domain.Category{
		{ID: "v1", Name: "v0.0.1", Tasks: []domain.Task{{ID: "t1", Title: "Old", Status: domain.StatusTodo}}},
		{ID: "v2", Name: "v0.1.0 - app polish", Tasks: []domain.Task{{ID: "t2", Title: "Polish", Status: domain.StatusTodo}}},
		{ID: "mk", Name: "MARKETING"},
		{ID: "v3", Name: "v1.0.0"},
	})}
	newestFirst := domain.Project{ID: "p1", Tasks: domain.Rows([]domain.Category{
		{ID: "nx", Name: "next"},
		{ID: "v3", Name: "v0.10.0"},
		{ID: "v2", Name: "v0.9.1", Tasks: []domain.Task{{ID: "t2", Title: "Menu", Status: domain.StatusTodo}}},
		{ID: "v1", Name: "v0.9.0", Tasks: []domain.Task{{ID: "t1", Title: "Old", Status: domain.StatusTodo}}},
	})}
	for _, tc := range []struct {
		name    string
		project domain.Project
		kind    selection.FocusKind
		id      string
		want    []string
	}{
		{"oldest-first, on a version", oldestFirst, selection.FocusSeparator, "v1", []string{"new", "v1", "v2", "mk", "v3"}},
		{"oldest-first, on a task", oldestFirst, selection.FocusTask, "t2", []string{"v1", "v2", "new", "mk", "v3"}},
		{"newest-first, on a version", newestFirst, selection.FocusSeparator, "v2", []string{"nx", "v3", "new", "v2", "v1"}},
		{"newest-first, on a task", newestFirst, selection.FocusTask, "t1", []string{"nx", "v3", "v2", "v1", "new"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestModel(t, tc.project)
			m.rebuildPositions()
			selectRow(t, m, tc.kind, tc.id)
			m.startAddingCategory()
			require.True(t, m.ui.Modes.IsEdit())
			assert.Empty(t, m.ui.Edit.input.Value())
			order := categoryOrder(m.project)
			for i, id := range order {
				if id == m.ui.Edit.newItemID {
					order[i] = "new"
				}
			}
			assert.Equal(t, tc.want, order)
		})
	}
}
