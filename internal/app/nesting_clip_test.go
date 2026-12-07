package app

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
)

func assertNestingValid(t *testing.T, p domain.Project) {
	t.Helper()
	want := domain.Project{Categories: make([]domain.Category, len(p.Categories))}
	for i, c := range p.Categories {
		c.Tasks = append([]domain.Task(nil), c.Tasks...)
		want.Categories[i] = c
	}
	domain.NormalizeNesting(&want)
	assert.Equal(t, categoryOrder(want), categoryOrder(p), "categories break the nesting rules")
	for i := range p.Categories {
		assert.Equal(t, shapeOf(want.Categories[i]), shapeOf(p.Categories[i]), "tasks of %s break the nesting rules", p.Categories[i].ID)
	}
}

func TestCutPasteMovesAParentWithItsSubtasks(t *testing.T) {
	m := newNestedModel(t)
	selectRow(t, m, selection.FocusTask, "timer")
	m.cutSelectedTask()
	assert.Contains(t, m.ui.Screen.StatusMsg, "the 2 rows under it")
	selectRow(t, m, selection.FocusTask, "auth")
	m.pasteInternal()

	assert.Equal(t, []string{"sets"}, shapeOf(catByID(t, m, "ui")))
	assert.Equal(t, []string{"auth", "timer", "pick<timer", "sound<timer"}, shapeOf(catByID(t, m, "api")))
	assert.Equal(t, "task:timer", cursorItem(t, m))
	assertNestingValid(t, m.project)
}

func TestCutPasteTakesSubtasksAddedSinceTheCut(t *testing.T) {
	m := newNestedModel(t)
	selectRow(t, m, selection.FocusTask, "timer")
	m.cutSelectedTask()
	ui, _ := m.project.FindCategoryByID("ui")
	m.project.Categories[ui].Tasks = append(m.project.Categories[ui].Tasks[:3:3],
		domain.Task{ID: "late", ParentID: "timer", Title: "Late", Status: domain.StatusTodo},
		m.project.Categories[ui].Tasks[3])
	m.rebuildPositions()
	selectRow(t, m, selection.FocusTask, "auth")
	m.pasteInternal()
	assert.Equal(t, []string{"auth", "timer", "pick<timer", "sound<timer", "late<timer"}, shapeOf(catByID(t, m, "api")))
	assertNestingValid(t, m.project)
}

func TestPasteLandsAtTheCursorsDepth(t *testing.T) {
	t.Run("a leaf pasted among subtasks becomes one", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "sets")
		m.cutSelectedTask()
		selectRow(t, m, selection.FocusTask, "pick")
		m.pasteInternal()
		assert.Equal(t, []string{"timer", "pick<timer", "sets<timer", "sound<timer"}, shapeOf(catByID(t, m, "ui")))
	})
	t.Run("a subtask pasted at the top level becomes top-level", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "pick")
		m.cutSelectedTask()
		selectRow(t, m, selection.FocusTask, "sets")
		m.pasteInternal()
		assert.Equal(t, []string{"timer", "sound<timer", "sets", "pick"}, shapeOf(catByID(t, m, "ui")))
	})
	t.Run("a parent pasted among subtasks joins them with its own a level deeper", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "timer")
		m.copySelected()
		selectRow(t, m, selection.FocusTask, "pick")
		m.pasteInternal()
		ui := catByID(t, m, "ui")
		require.Len(t, ui.Tasks, 7)
		assert.Equal(t, []string{"timer", "pick<timer"}, shapeOf(ui)[:2])
		copied := ui.Tasks[2:5]
		assert.Equal(t, "Rest timer", copied[0].Title)
		assert.NotEqual(t, "timer", copied[0].ID, "a copy gets fresh IDs")
		assert.Equal(t, "timer", copied[0].ParentID)
		assert.Equal(t, copied[0].ID, copied[1].ParentID, "the copied subtasks follow the copied parent")
		assert.Equal(t, copied[0].ID, copied[2].ParentID)
		assert.Equal(t, 2, domain.Depth(ui.Tasks, 3))
		assert.Equal(t, []string{"sound<timer", "sets"}, shapeOf(ui)[5:])
		assertNestingValid(t, m.project)
	})
	t.Run("pasting a cut onto itself keeps it in place", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "timer")
		m.cutSelectedTask()
		selectRow(t, m, selection.FocusTask, "sound")
		m.pasteInternal()
		assert.Equal(t, []string{"timer", "pick<timer", "sound<timer", "sets"}, shapeOf(catByID(t, m, "ui")))
	})
}

func TestPastedBulletsBecomeSubtasks(t *testing.T) {
	t.Run("indented bullets under a pasted task", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "sets")
		m.insertPastedRows(parsePastedRows("- Charts\n  - axis labels\n  - colours\n- Export"), false)
		ui := catByID(t, m, "ui")
		require.Len(t, ui.Tasks, 8)
		charts := ui.Tasks[4]
		assert.Equal(t, "Charts", charts.Title)
		assert.Empty(t, charts.ParentID)
		assert.Equal(t, charts.ID, ui.Tasks[5].ParentID)
		assert.Equal(t, charts.ID, ui.Tasks[6].ParentID)
		assert.Empty(t, ui.Tasks[7].ParentID)
		assertNestingValid(t, m.project)
	})
	t.Run("plain lines pasted among subtasks join them", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "pick")
		m.insertPastedRows(parsePastedRows("- one\n- two"), false)
		assert.Equal(t, "timer", catByID(t, m, "ui").Tasks[2].ParentID)
		assert.Equal(t, "timer", catByID(t, m, "ui").Tasks[3].ParentID)
		assertNestingValid(t, m.project)
	})
	t.Run("a pasted parent among subtasks joins them with its own a level deeper", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "pick")
		m.insertPastedRows(parsePastedRows("- one\n  - one a"), false)
		ui := catByID(t, m, "ui")
		require.Len(t, ui.Tasks, 6)
		assert.Equal(t, "one", ui.Tasks[2].Title)
		assert.Equal(t, "timer", ui.Tasks[2].ParentID)
		assert.Equal(t, ui.Tasks[2].ID, ui.Tasks[3].ParentID)
		assert.Equal(t, 2, domain.Depth(ui.Tasks, 3))
		assert.Equal(t, []string{"sound<timer", "sets"}, shapeOf(ui)[4:])
		assertNestingValid(t, m.project)
	})
	t.Run("in the title editor, indented lines nest under the edited task", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "sets")
		m.startEditing()
		require.True(t, m.pasteLinesInEdit("- Fix sets\n  - reps\n  - weight\n- New"))
		ui := catByID(t, m, "ui")
		assert.Equal(t, []string{"timer", "pick<timer", "sound<timer", "sets"}, shapeOf(ui)[:4])
		assert.Equal(t, "sets", ui.Tasks[4].ParentID)
		assert.Equal(t, "sets", ui.Tasks[5].ParentID)
		assert.Equal(t, "New", ui.Tasks[6].Title)
		assert.Empty(t, ui.Tasks[6].ParentID)
		assertNestingValid(t, m.project)
	})
	t.Run("in the title editor of a nested row, indented lines nest under it and the rest sit beside it", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "pick")
		m.startEditing()
		require.True(t, m.pasteLinesInEdit("- Pick\n  - a\n  - b\n- New"))
		ui := catByID(t, m, "ui")
		require.Len(t, ui.Tasks, 7)
		assert.Equal(t, []string{"timer", "pick<timer"}, shapeOf(ui)[:2])
		assert.Equal(t, "a", ui.Tasks[2].Title)
		assert.Equal(t, "pick", ui.Tasks[2].ParentID)
		assert.Equal(t, "pick", ui.Tasks[3].ParentID)
		assert.Equal(t, 2, domain.Depth(ui.Tasks, 3))
		assert.Equal(t, "New", ui.Tasks[4].Title)
		assert.Equal(t, "timer", ui.Tasks[4].ParentID)
		assert.Equal(t, []string{"sound<timer", "sets"}, shapeOf(ui)[5:])
		assertNestingValid(t, m.project)
	})
	t.Run("a new row pasted as a note takes the indented lines under it", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "sets")
		m.startAddingTask()
		require.True(t, m.pasteLinesInEdit("> Remember\n  - reps\n- New"))
		ui := catByID(t, m, "ui")
		require.Len(t, ui.Tasks, 7)
		require.True(t, ui.Tasks[4].IsNote(), "%v", shapeOf(ui))
		assert.Equal(t, "reps", ui.Tasks[5].Title)
		assert.Equal(t, ui.Tasks[4].ID, ui.Tasks[5].ParentID)
		assert.Equal(t, "New", ui.Tasks[6].Title)
		assert.Empty(t, ui.Tasks[6].ParentID)
		assertNestingValid(t, m.project)
	})
}

func TestVisualCutTakesFoldedSubtasks(t *testing.T) {
	m := newNestedModel(t)
	m.ui.Fold.Toggle("timer")
	m.rebuildPositions()
	selectRow(t, m, selection.FocusTask, "timer")
	m.enterVisualMode()
	m.visualMoveCursor(1)
	m.visualCut()
	assert.Equal(t, []string{"timer", "pick", "sound", "sets"}, m.ui.Clipboard.TaskIDs)

	selectRow(t, m, selection.FocusTask, "loose")
	m.pasteInternal()
	assert.Equal(t, []string{"loose", "timer", "pick<timer", "sound<timer", "sets"}, shapeOf(catByID(t, m, "v2")))
	assert.Empty(t, catByID(t, m, "ui").Tasks)
	assertNestingValid(t, m.project)
}

func TestVisualCopyTextIndentsSubtasks(t *testing.T) {
	m := newNestedModel(t)
	selectRow(t, m, selection.FocusTask, "timer")
	m.enterVisualMode()
	assert.Equal(t, "- Rest timer\n  - Pick a default\n  - Add a sound", m.visualMarkdownText(m.visualSelectedPositions(), false))
	assert.Equal(t, "- [ ] Rest timer\n  - [x] Pick a default\n  - [ ] Add a sound", m.visualMarkdownText(m.visualSelectedPositions(), true))
}

func TestVisualDeleteTakesSubtasks(t *testing.T) {
	m := newNestedModel(t)
	selectRow(t, m, selection.FocusTask, "timer")
	m.enterVisualMode()
	m.visualDelete()
	assert.Contains(t, m.confirmDeleteView(), "1 task(s) and the 2 under them")
	m.confirmDeleteVisualRange()
	assert.Equal(t, []string{"sets"}, shapeOf(catByID(t, m, "ui")))
}

func TestCategoryClipboardCarriesNestedRows(t *testing.T) {
	t.Run("a copied category pastes its rows relinked under fresh IDs", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusCategory, "ui")
		m.enterVisualMode()
		m.visualCopyBullets()
		assert.Equal(t, []string{"ui"}, m.ui.Clipboard.CategoryIDs)

		selectRow(t, m, selection.FocusCategory, "v1")
		m.pasteInternal()
		require.Len(t, m.project.Categories, 5)
		copied := m.project.Categories[3]
		assert.Equal(t, "ui (2)", copied.Name, "a name is unique in the project")
		require.Len(t, copied.Tasks, 4)
		assert.NotEqual(t, "timer", copied.Tasks[0].ID)
		assert.Equal(t, copied.Tasks[0].ID, copied.Tasks[1].ParentID, "subtasks follow their copied parent")
		assert.Equal(t, copied.Tasks[0].ID, copied.Tasks[2].ParentID)
		assert.Empty(t, copied.Tasks[3].ParentID)
		assertNestingValid(t, m.project)
	})
	t.Run("a cut category lands at the cursor with its rows", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusCategory, "ui")
		m.enterVisualMode()
		m.visualCut()
		selectRow(t, m, selection.FocusCategory, "v1")
		m.pasteInternal()
		assert.Equal(t, []string{"v2", "api", "ui", "v1"}, categoryOrder(m.project))
		assert.Equal(t, []string{"timer", "pick<timer", "sound<timer", "sets"}, shapeOf(catByID(t, m, "ui")))
	})
}

func TestCutPasteMovesADeepSubtreeWhole(t *testing.T) {
	m := newDeepModel(t)
	selectRow(t, m, selection.FocusTask, "epic")
	m.cutSelectedTask()
	assert.True(t, m.taskRowCut(m.project.Categories[0].Tasks[3]), "a row two levels under the cut one is cut too")
	selectRow(t, m, selection.FocusTask, "solo")
	m.pasteInternal()

	assert.Equal(t, []string{"area", "memo<area", "chore<area", "solo", "epic", "story<epic", "leaf<story", "twig<story"},
		shapeOf(m.project.Categories[0]))
	assert.Equal(t, "task:epic", cursorItem(t, m))
	assertNestingValid(t, m.project)
}

func TestCopyPasteRelinksADeepSubtree(t *testing.T) {
	m := newDeepModel(t)
	selectRow(t, m, selection.FocusTask, "epic")
	m.copySelected()
	selectRow(t, m, selection.FocusTask, "solo")
	m.pasteInternal()

	rows := m.project.Categories[0].Tasks
	require.Len(t, rows, 12)
	copied := rows[8:]
	assert.Equal(t, []string{"Epic", "Story", "Leaf", "Twig"}, []string{copied[0].Title, copied[1].Title, copied[2].Title, copied[3].Title})
	assert.NotEqual(t, "epic", copied[0].ID, "a copy gets fresh IDs")
	assert.Empty(t, copied[0].ParentID, "it lands at the cursor's depth")
	assert.Equal(t, copied[0].ID, copied[1].ParentID)
	assert.Equal(t, copied[1].ID, copied[2].ParentID, "every level follows its copied parent")
	assert.Equal(t, copied[1].ID, copied[3].ParentID)
	assertNestingValid(t, m.project)
}

func TestCutRowsNestedSinceTheCutPasteParentFirst(t *testing.T) {
	m := newTestModel(t, sampleProject())
	withStubStateManager(m)
	selectRow(t, m, selection.FocusTask, "t1")
	m.enterVisualMode()
	m.visualMoveCursor(1)
	m.visualCut()
	selectRow(t, m, selection.FocusTask, "t2")
	m.moveSelectedRow(-1)
	selectRow(t, m, selection.FocusTask, "t1")
	m.nestSelected(true)
	selectRow(t, m, selection.FocusTask, "t4")
	m.pasteInternal()
	assert.Equal(t, []string{"t4", "t2", "t1<t2", "t5"}, shapeOf(m.project.Categories[1]))
	assertNestingValid(t, m.project)
}

func TestCutPasteStampsWhatItChanges(t *testing.T) {
	m := newNestedModel(t)
	selectRow(t, m, selection.FocusTask, "pick")
	m.cutSelectedTask()
	selectRow(t, m, selection.FocusTask, "auth")
	m.pasteInternal()
	api := catByID(t, m, "api")
	assert.Equal(t, []string{"auth", "pick"}, shapeOf(api))
	assert.NotEmpty(t, api.UpdatedAt, "the category it lands in")
	assert.NotEmpty(t, api.Tasks[1].UpdatedAt, "the subtask that lost its parent")
}

func TestCutMarksTakeSubtasksNestedSinceTheCut(t *testing.T) {
	m := newNestedModel(t)
	selectRow(t, m, selection.FocusTask, "timer")
	m.cutSelectedTask()
	selectRow(t, m, selection.FocusTask, "sets")
	m.nestSelected(true)
	sets := catByID(t, m, "ui").Tasks[3]
	require.Equal(t, "timer", sets.ParentID)
	assert.True(t, m.taskRowCut(sets), "the paste will move it with timer")
}

func TestVisualCutCountsTheRowsItCarries(t *testing.T) {
	m := newNestedModel(t)
	selectRow(t, m, selection.FocusTask, "timer")
	m.enterVisualMode()
	m.visualCut()
	assert.Contains(t, m.ui.Screen.StatusMsg, "Cut: 3 task(s)")

	m = newDeepModel(t)
	selectRow(t, m, selection.FocusTask, "epic")
	m.enterVisualMode()
	m.visualCut()
	assert.Contains(t, m.ui.Screen.StatusMsg, "Cut: 4 task(s)", "the rows two levels down count")
}
