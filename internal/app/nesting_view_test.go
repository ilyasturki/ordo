package app

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/app/components"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

func nestedProject() domain.Project {
	todo, done, doing := domain.StatusTodo, domain.StatusCompleted, domain.StatusInProgress
	return domain.Project{
		ID:   "p1",
		Name: "P",
		Tasks: domain.Rows([]domain.Category{
			{ID: "v2", Name: "v0.2.0", Tasks: []domain.Task{
				{ID: "loose", Title: "Loose", Status: todo},
			}},
			{ID: "ui", Name: "ui", Tasks: []domain.Task{
				{ID: "timer", Title: "Rest timer", Status: todo},
				{ID: "pick", ParentID: "timer", Title: "Pick a default", Status: done},
				{ID: "sound", ParentID: "timer", Title: "Add a sound", Status: todo},
				{ID: "sets", Title: "Fix sets", Status: done},
			}},
			{ID: "api", Name: "api", Tasks: []domain.Task{
				{ID: "auth", Title: "Auth", Status: doing},
			}},
			{ID: "v1", Name: "v0.1.0", Tasks: []domain.Task{
				{ID: "old", Title: "Old", Status: done},
			}},
		}),
	}
}

func deepProject() domain.Project {
	todo, done := domain.StatusTodo, domain.StatusCompleted
	return domain.Project{
		ID:   "p1",
		Name: "P",
		Tasks: domain.Rows([]domain.Category{
			{ID: "c", Name: "Cat", Tasks: []domain.Task{
				{ID: "area", Kind: domain.KindNote, Title: "Area"},
				{ID: "epic", ParentID: "area", Title: "Epic", Status: todo},
				{ID: "story", ParentID: "epic", Title: "Story", Status: todo},
				{ID: "leaf", ParentID: "story", Title: "Leaf", Status: done},
				{ID: "twig", ParentID: "story", Title: "Twig", Status: todo},
				{ID: "memo", ParentID: "area", Kind: domain.KindNote, Title: "Memo"},
				{ID: "chore", ParentID: "area", Title: "Chore", Status: todo},
				{ID: "solo", Title: "Solo", Status: todo},
			}},
		}),
	}
}

func newDeepModel(t *testing.T) *model {
	t.Helper()
	m := newTestModel(t, deepProject())
	withStubStateManager(m)
	return m
}

// rowIDs lists the shown rows as "kind:id", the project row as "project:".
func rowIDs(m *model) []string {
	kinds := map[selection.FocusKind]string{
		selection.FocusProject:     "project",
		selection.FocusTask:        "task",
		selection.FocusSeparator:   "separator",
		selection.FocusDescription: "description",
		selection.FocusHidden:      "hidden",
	}
	var out []string
	for _, p := range m.positions() {
		out = append(out, kinds[p.Kind]+":"+p.ID)
	}
	return out
}

func newNestedModel(t *testing.T) *model {
	t.Helper()
	m := newTestModel(t, nestedProject())
	withStubStateManager(m)
	return m
}

func TestNestedRowsShowInOrder(t *testing.T) {
	m := newNestedModel(t)
	assert.Equal(t, []string{
		"project:", "separator:v2", "task:loose",
		"separator:ui", "task:timer", "task:pick", "task:sound", "task:sets",
		"separator:api", "task:auth",
		"separator:v1", "task:old",
	}, rowIDs(m))
}

func TestFoldingNestedItems(t *testing.T) {
	t.Run("a folded category hides its rows at every depth", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "sound")
		m.ui.Fold.Toggle("ui")
		m.rebuildPositions()
		assert.Equal(t, []string{
			"project:", "separator:v2", "task:loose", "separator:ui",
			"separator:api", "task:auth", "separator:v1", "task:old",
		}, rowIDs(m))
		assert.Equal(t, "separator:ui", cursorItem(t, m), "the cursor climbs to the nearest shown ancestor")
	})
	t.Run("tab on a subtask folds its parent", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "sound")
		m.toggleFold()
		assert.True(t, m.ui.Fold.IsFolded("timer"))
		assert.Equal(t, "task:timer", cursorItem(t, m))
		assert.NotContains(t, rowIDs(m), "task:pick")
		assert.Contains(t, rowIDs(m), "task:sets")

		m.toggleFold()
		assert.False(t, m.ui.Fold.IsFolded("timer"))
		assert.Contains(t, rowIDs(m), "task:pick")
	})
	t.Run("tab on a top-level leaf folds its category", func(t *testing.T) {
		m := newNestedModel(t)
		selectRow(t, m, selection.FocusTask, "sets")
		m.toggleFold()
		assert.True(t, m.ui.Fold.IsFolded("ui"))
		assert.Equal(t, "separator:ui", cursorItem(t, m))
		assert.Contains(t, rowIDs(m), "separator:api")
	})
	t.Run("fold state is saved by ID", func(t *testing.T) {
		m := newTestModel(t, nestedProject())
		stub := withStubStateManager(m)
		selectRow(t, m, selection.FocusTask, "timer")
		m.toggleFold()
		assert.Equal(t, []string{"timer"}, stub.folded["p1"])
	})
	t.Run("zc folds every category and zo unfolds tasks too", func(t *testing.T) {
		m := newNestedModel(t)
		m.ui.Fold.Toggle("timer")
		m.foldAll()
		assert.True(t, m.ui.Fold.IsFolded("ui"))
		assert.True(t, m.ui.Fold.IsFolded("v2"))
		m.unfoldAll()
		assert.False(t, m.ui.Fold.HasFolded())
	})
	t.Run("tab on a row that holds rows hides its own subtree only", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusTask, "epic")
		m.toggleFold()
		assert.True(t, m.ui.Fold.IsFolded("epic"))
		assert.Equal(t, []string{
			"project:", "separator:c", "separator:area", "task:epic",
			"separator:memo", "task:chore", "task:solo",
		}, rowIDs(m))

		m.toggleFold()
		assert.Contains(t, rowIDs(m), "task:leaf")
	})
	t.Run("tab on a deep leaf folds the row that holds it", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusTask, "twig")
		m.toggleFold()
		assert.True(t, m.ui.Fold.IsFolded("story"))
		assert.Equal(t, "task:story", cursorItem(t, m))
		assert.NotContains(t, rowIDs(m), "task:leaf")
		assert.Contains(t, rowIDs(m), "task:epic")
		assert.Contains(t, rowIDs(m), "task:chore")
	})
	t.Run("a fold inside a folded row stays hidden with it", func(t *testing.T) {
		m := newDeepModel(t)
		m.ui.Fold.Toggle("story")
		m.ui.Fold.Toggle("area")
		m.rebuildPositions()
		assert.Equal(t, []string{"project:", "separator:c", "separator:area", "task:solo"}, rowIDs(m))
	})
	t.Run("the cursor climbs to the nearest shown row above it", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusTask, "leaf")
		m.ui.Fold.Toggle("epic")
		m.rebuildPositions()
		assert.Equal(t, "task:epic", cursorItem(t, m), "two levels up, not the category")
	})
	t.Run("tab on a note that holds rows folds and unfolds it", func(t *testing.T) {
		m := newDeepModel(t)
		selectRow(t, m, selection.FocusTask, "chore")
		m.toggleFold()
		assert.True(t, m.ui.Fold.IsFolded("area"))
		assert.Equal(t, "separator:area", cursorItem(t, m))
		assert.Equal(t, []string{"project:", "separator:c", "separator:area", "task:solo"}, rowIDs(m))

		m.toggleFold()
		assert.False(t, m.ui.Fold.IsFolded("area"), "the note it left the cursor on opens it again")
		assert.Contains(t, rowIDs(m), "task:chore")
	})
	t.Run("tab on a separator folds nothing", func(t *testing.T) {
		m := newTestModel(t, separatorProject())
		withStubStateManager(m)
		require.True(t, m.selectSeparator(0, 1))
		m.toggleFold()
		assert.False(t, m.ui.Fold.HasFolded())
	})
}

func TestFilterShowsAParentForContext(t *testing.T) {
	m := newNestedModel(t)
	m.ui.Filter.statuses[domain.StatusCompleted] = true
	m.rebuildPositions()
	rows := rowIDs(m)
	assert.Contains(t, rows, "task:timer", "the open parent of a matching subtask stays")
	assert.Contains(t, rows, "task:pick")
	assert.NotContains(t, rows, "task:sound")
	assert.NotContains(t, rows, "task:loose")
}

func TestStatusFilterKeepsNotesAndJudgesTheirRows(t *testing.T) {
	t.Run("a matching deep task shows with every row above it", func(t *testing.T) {
		m := newDeepModel(t)
		m.ui.Filter.statuses[domain.StatusCompleted] = true
		m.rebuildPositions()
		assert.Equal(t, []string{
			"project:", "separator:c", "separator:area", "task:epic", "task:story", "task:leaf",
			"separator:memo", "hidden:c",
		}, rowIDs(m), "the notes stay, the open tasks beside them go")
		lines := screen(m)
		assert.Contains(t, strings.Join(lines, "\n"), "(3 hidden by the filter)", "twig, chore and solo")
		assert.Equal(t, column(lineWith(t, lines, "Epic"), "[")+2*levelWidth("icons"), column(lineWith(t, lines, "Leaf"), "["), "the kept rows keep their depth")
	})
	t.Run("a status no task has leaves the notes alone", func(t *testing.T) {
		m := newDeepModel(t)
		m.ui.Filter.statuses[domain.StatusInProgress] = true
		m.rebuildPositions()
		assert.Equal(t, []string{"project:", "separator:c", "separator:area", "separator:memo", "hidden:c"}, rowIDs(m))
	})
}

func TestTagFilterHidesANoteWithoutTheTag(t *testing.T) {
	p := deepProject()
	p.Categories()[0].Tasks[6].TagColor = domain.TagGreen
	m := newTestModel(t, p)
	withStubStateManager(m)
	m.ui.Filter.tags[domain.TagGreen] = true
	m.rebuildPositions()
	assert.Equal(t, []string{"project:", "separator:c", "separator:area", "task:chore", "hidden:c"}, rowIDs(m),
		"memo has no tag; area has none either, and stays as the row chore sits under")

	m.project.Categories()[0].Tasks[5].TagColor = domain.TagGreen
	m.rebuildPositions()
	assert.Contains(t, rowIDs(m), "separator:memo", "a note with the tag shows")
}

func TestSearchRevealsAFoldedSubtask(t *testing.T) {
	m := newNestedModel(t)
	m.ui.Fold.Toggle("timer")
	m.ui.Fold.Toggle("ui")
	m.rebuildPositions()
	selectRow(t, m, selection.FocusProject, "")

	m.ui.Search.query = "sound"
	m.searchNext()
	assert.Equal(t, "task:sound", cursorItem(t, m))
	assert.False(t, m.ui.Fold.IsFolded("timer"))
	assert.False(t, m.ui.Fold.IsFolded("ui"))
}

func TestSearchUnfoldsEveryAncestorOfADeepRow(t *testing.T) {
	m := newDeepModel(t)
	m.ui.Fold.Toggle("story")
	m.ui.Fold.Toggle("area")
	m.rebuildPositions()
	selectRow(t, m, selection.FocusProject, "")

	m.ui.Search.query = "twig"
	m.searchNext()
	assert.Equal(t, "task:twig", cursorItem(t, m))
	assert.False(t, m.ui.Fold.HasFolded())
}

func screen(m *model) []string {
	return strings.Split(ansi.Strip(m.renderView()), "\n")
}

func lineWith(t *testing.T, lines []string, text string) string {
	t.Helper()
	for _, l := range lines {
		if strings.Contains(l, text) {
			return l
		}
	}
	require.Failf(t, "no line", "no line holds %q in:\n%s", text, strings.Join(lines, "\n"))
	return ""
}

func column(line, text string) int {
	return ansi.StringWidth(line[:strings.Index(line, text)])
}

func TestNestedRowsIndent(t *testing.T) {
	m := newNestedModel(t)
	selectRow(t, m, selection.FocusProject, "")
	lines := screen(m)

	assert.Equal(t, column(lineWith(t, lines, "v0.2.0"), "▼"), column(lineWith(t, lines, "━ ui"), "▼"), "every category header sits at the margin")

	loose := column(lineWith(t, lines, "Loose"), "[")
	timer := column(lineWith(t, lines, "Rest timer"), "[")
	pick := column(lineWith(t, lines, "Pick a default"), "[")
	assert.Equal(t, loose, timer)
	assert.Equal(t, timer+levelWidth("icons"), pick, "a subtask sits a level in")
}

func TestEachLevelIndentsOneStepMore(t *testing.T) {
	m := newDeepModel(t)
	selectRow(t, m, selection.FocusProject, "")
	lines := screen(m)

	solo := column(lineWith(t, lines, "Solo"), "[")
	for depth, title := range []string{"Solo", "Epic", "Story", "Leaf"} {
		assert.Equal(t, solo+depth*levelWidth("icons"), column(lineWith(t, lines, title), "["), title)
	}
	assert.Equal(t, column(lineWith(t, lines, "Twig"), "["), column(lineWith(t, lines, "Leaf"), "["), "siblings share a column")
	assert.Equal(t, column(lineWith(t, lines, "Area"), "Area")+levelWidth("icons"), column(lineWith(t, lines, "Memo"), "Memo"), "a note under a note sits a level in")
	assert.Equal(t, 3*levelWidth("icons"), taskIndent(m.project.Tasks, rowAt(m.project, 0, 3), "icons"))
}

func TestAParentShowsItsGlyphAndCountOpenOrFolded(t *testing.T) {
	m := newNestedModel(t)
	m.deps.CfgManager.(*stubConfigReader).cfg.ShowCategoryCounts = true
	selectRow(t, m, selection.FocusProject, "")
	lines := screen(m)
	assert.Contains(t, lineWith(t, lines, "Rest timer"), "[ ] Rest timer  ▾ 1/2", "an open parent shows its glyph and count after its title")
	assert.Contains(t, lineWith(t, lines, "━ ui"), "2/4", "a category counts its tasks at every depth")
	assert.NotContains(t, lineWith(t, lines, "Fix sets"), "/")

	m.ui.Fold.Toggle("timer")
	m.rebuildPositions()
	assert.Contains(t, lineWith(t, screen(m), "Rest timer"), "[ ] Rest timer  ▸ 1/2")
}

func TestCategoryJumpsStopAtEveryHeader(t *testing.T) {
	m := newNestedModel(t)
	selectRow(t, m, selection.FocusTask, "loose")
	var visited []string
	for range 4 {
		m.jumpToNextCategory()
		visited = append(visited, cursorItem(t, m))
	}
	assert.Equal(t, []string{"separator:ui", "separator:api", "separator:v1", "separator:v1"}, visited)
	m.jumpToPrevCategory()
	m.jumpToPrevCategory()
	assert.Equal(t, "separator:ui", cursorItem(t, m))
	m.jumpToLast()
	assert.Equal(t, "task:old", cursorItem(t, m))
}

func TestSubtaskDescriptionKeepsTheCapAndExpands(t *testing.T) {
	p := nestedProject()
	body := strings.Repeat("line\n", 30) + "last"
	p.Categories()[1].Tasks[2].Description = body
	m := newTestModel(t, p)
	m.ui.Screen.Height = 40
	m.ui.Screen.ExpandDescriptions = true
	m.rebuildPositions()

	selectRow(t, m, selection.FocusDescription, "sound")
	desc := lineWith(t, screen(m), "line")
	assert.Equal(t, column(lineWith(t, screen(m), "Add a sound"), "Add"), column(desc, "line")-2, "the bar sits flush with the subtask's title")
	start, end, ok := m.buildLayout().rowRange(m.selected())
	require.True(t, ok)
	assert.Equal(t, components.DescriptionPreviewLines+1, end-start, "a focused description keeps the preview cap, plus its tail row")

	selectRow(t, m, selection.FocusTask, "sound")
	m.toggleExpandRow()
	selectRow(t, m, selection.FocusDescription, "sound")
	start, end, _ = m.buildLayout().rowRange(m.selected())
	assert.Equal(t, 31, end-start, "ze shows the subtask's description whole")
}

func TestExpandDescriptionsKeepsTheCursorOnASubtask(t *testing.T) {
	p := nestedProject()
	p.Categories()[1].Tasks[0].Description = "why"
	m := newTestModel(t, p)
	selectRow(t, m, selection.FocusTask, "sound")
	m.toggleExpandDescriptions()
	assert.Equal(t, "task:sound", cursorItem(t, m))
}

// unruled drops the blanks and header rules that run to the right edge.
func unruled(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = strings.TrimRight(l, " ━")
	}
	return out
}

func TestGuidesJoinEachRowToItsParent(t *testing.T) {
	m := newDeepModel(t)
	selectRow(t, m, selection.FocusProject, "")
	assert.Equal(t, []string{
		"▼━━ Cat [/]",
		" -  Area  ▾ 1/5",
		" ├─ [ ] Epic  ▾ 1/3",
		" │   └─ [ ] Story  ▾ 1/2",
		" │       ├─ [x] Leaf",
		" │       └─ [ ] Twig",
		" ├─  -  Memo",
		" └─ [ ] Chore",
		"[ ] Solo",
	}, unruled(screen(m)[2:11]))

	area, memo := m.renderNoteLine(rowAt(m.project, 0, 0), rowGuide{}, false, true, false, false, false), m.renderNoteLine(rowAt(m.project, 0, 5), rowGuide{}, false, true, false, false, false)
	assert.Contains(t, area, ui.CategoryStyle.Render("Area"), "a note that holds rows reads bold")
	assert.NotContains(t, memo, ui.CategoryStyle.Render("Memo"))

	t.Run("a filter joins the rows that show", func(t *testing.T) {
		m.ui.Filter.statuses[domain.StatusCompleted] = true
		m.rebuildPositions()
		assert.Equal(t, []string{
			"▼━━ Cat [/]",
			" -  Area  ▾ 1/5",
			" ├─ [ ] Epic  ▾ 1/3",
			" │   └─ [ ] Story  ▾ 1/2",
			" │       └─ [x] Leaf",
			" └─  -  Memo",
			"    (3 hidden by the filter)",
		}, unruled(screen(m)[2:9]))
	})
	t.Run("a description carries its row's guides", func(t *testing.T) {
		m := newDeepModel(t)
		m.project.Categories()[0].Tasks[2].Description = "why"
		m.ui.Screen.ExpandDescriptions = true
		m.rebuildPositions()
		assert.Equal(t, " │       │  ▎ why", strings.TrimRight(lineWith(t, screen(m), "why"), " "))
	})
}
