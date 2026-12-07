package app

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
)

func foldedRunsProject() domain.Project {
	done := func(id string) []domain.Task {
		return []domain.Task{{ID: id, Title: "task " + id, Status: domain.StatusCompleted}}
	}
	return domain.Project{
		ID:   "p1",
		Name: "P",
		Categories: []domain.Category{
			{ID: "a", Name: "v0.0.1", Tasks: done("a1")},
			{ID: "b", Name: "v0.0.2", Tasks: done("b1")},
			{ID: "c", Name: "v0.0.3", Tasks: done("c1")},
			{ID: "now", Name: "now", Tasks: []domain.Task{{ID: "n1", Title: "open work", Status: domain.StatusTodo}}},
			{ID: "area", Name: "area"},
			{ID: "ui", Name: "ui", ParentID: "area", Tasks: done("u1")},
			{ID: "ux", Name: "ux", ParentID: "area", Tasks: done("x1")},
			{ID: "lone", Name: "lone", Tasks: done("l1")},
			{ID: "tail", Name: "tail", Tasks: []domain.Task{{ID: "t1", Title: "last task", Status: domain.StatusTodo}}},
		},
	}
}

func newFoldedRunsModel(t *testing.T) *model {
	t.Helper()
	m := newTestModel(t, foldedRunsProject())
	withStubStateManager(m)
	for _, id := range []string{"a", "b", "c", "ui", "ux", "lone"} {
		m.ui.Fold.Toggle(id)
	}
	m.rebuildPositions()
	return m
}

func lineOf(t *testing.T, lines []string, name string) int {
	t.Helper()
	i := slices.IndexFunc(lines, func(l string) bool {
		return strings.Contains(l, "▶ "+name+" ") || strings.Contains(l, "▼ "+name+" ")
	})
	require.GreaterOrEqual(t, i, 0, "no header for %q in\n%s", name, strings.Join(lines, "\n"))
	return i
}

// gapsAround reports the blank lines just above and just below the header named name.
func gapsAround(t *testing.T, lines []string, name string) (above, below bool) {
	t.Helper()
	i := lineOf(t, lines, name)
	return strings.TrimSpace(lines[i-1]) == "", i+1 < len(lines) && strings.TrimSpace(lines[i+1]) == ""
}

func TestEveryCategoryHeaderHasOneBlankLineBeforeAndNoneAfter(t *testing.T) {
	lines := screen(newFoldedRunsModel(t))
	for _, name := range []string{"v0.0.1", "v0.0.2", "v0.0.3", "now", "area", "ui", "ux", "lone", "tail"} {
		above, _ := gapsAround(t, lines, name)
		assert.True(t, above, "a blank line before %q", name)
	}
	for _, name := range []string{"now", "tail"} {
		_, below := gapsAround(t, lines, name)
		assert.False(t, below, "no blank line after the open %q", name)
	}
	a := lineOf(t, lines, "v0.0.1")
	assert.Equal(t, a+2, lineOf(t, lines, "v0.0.2"), "folded categories keep their gap")
	assert.Equal(t, a+4, lineOf(t, lines, "v0.0.3"))
	now := lineOf(t, lines, "now")
	assert.Contains(t, lines[now+1], "open work", "an open category's rows start right under its header")
	assert.NotContains(t, strings.Join(lines, "\n"), "(folded)")
}

func TestTheFirstCategoryGetsNoExtraGapAtTheTop(t *testing.T) {
	lines := screen(newFoldedRunsModel(t))
	a := lineOf(t, lines, "v0.0.1")
	assert.Contains(t, lines[a-2], "P", "only the project line's own gap sits above the first category")
}

func TestFoldedSubCategoriesKeepTheirIndent(t *testing.T) {
	lines := screen(newFoldedRunsModel(t))
	ui := lineOf(t, lines, "ui")
	assert.Equal(t, ui+2, lineOf(t, lines, "ux"))
	assert.True(t, strings.HasPrefix(lines[ui], "    ▶ ui"), "sub-category keeps its indent: %q", lines[ui])
}

func TestUnfoldingKeepsTheSpacing(t *testing.T) {
	m := newFoldedRunsModel(t)
	m.ui.Selection.MoveTo(slices.IndexFunc(m.positions(), func(p selection.Position) bool { return p.ID == "b" }))
	m.toggleFold()
	lines := screen(m)
	a, b, c := lineOf(t, lines, "v0.0.1"), lineOf(t, lines, "v0.0.2"), lineOf(t, lines, "v0.0.3")
	assert.Equal(t, a+2, b)
	assert.Contains(t, lines[b+1], "task b1")
	assert.Equal(t, b+3, c)
}

func TestVisualOverFoldedCategoriesPadsEachHeader(t *testing.T) {
	m := newFoldedRunsModel(t)
	m.ui.Selection.MoveTo(slices.IndexFunc(m.positions(), func(p selection.Position) bool { return p.ID == "a" }))
	m.enterVisualMode()
	m.visualMoveCursor(2)
	lines := screen(m)
	for _, name := range []string{"v0.0.1", "v0.0.2", "v0.0.3"} {
		i := lineOf(t, lines, name)
		assert.Equal(t, m.ui.Screen.Width, ansi.StringWidth(lines[i]), "row %q is padded to the full width: %q", name, lines[i])
	}
}
