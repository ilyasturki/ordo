package app

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
)

// scopedProject is Inbox [a todo, b done, sep "Later", c todo, d done] and Work [w1 todo, w2 done, unnamed sep].
func scopedProject() domain.Project {
	return domain.Project{ID: "p1", Name: "P", Tasks: domain.Rows([]domain.Category{
		{ID: "c1", Name: "Inbox", Tasks: []domain.Task{
			{ID: "a", Title: "Alpha", Status: domain.StatusTodo},
			{ID: "b", Title: "Bravo", Status: domain.StatusCompleted},
			{ID: "sep", Title: "Later", Kind: domain.KindSeparator},
			{ID: "c", Title: "Charlie", Status: domain.StatusTodo},
			{ID: "d", Title: "Delta", Status: domain.StatusCompleted},
		}},
		{ID: "c2", Name: "Work", Tasks: []domain.Task{
			{ID: "w1", Title: "Wire", Status: domain.StatusTodo},
			{ID: "w2", Title: "Weld", Status: domain.StatusCompleted},
			{ID: "bare", Kind: domain.KindSeparator},
		}},
	})}
}

func dialogText(m *model) string { return ansi.Strip(m.filterView()) }

func TestFilterBySectionFromTheDialog(t *testing.T) {
	m := newTestModel(t, scopedProject())
	stub := withStubStateManager(m)
	m, _ = pressKeys(m, "f")
	require.True(t, m.ui.Modes.IsFilter())
	assert.Contains(t, dialogText(m), "Section")

	m, _ = pressKeys(m, "j", "j", "j", "enter")
	require.Equal(t, FilterViewSection, m.ui.Filter.View())
	text := dialogText(m)
	assert.Contains(t, text, "Later · Inbox")
	assert.Contains(t, text, "unnamed · Work", "an empty separator reads as unnamed")

	m, _ = pressKeys(m, "space")
	assert.Equal(t, data.Filter{Sections: []string{"sep"}}, stub.filters["p1"])
	m, _ = pressKeys(m, "q")
	assert.Equal(t, []string{"project:", "category:c1", "separator:sep", "task:c", "task:d", "hidden:c1", "category:c2", "separator:bare", "hidden:c2"}, rowIDs(m))
}

func TestACategorysOwnFilterLeavesTheOthersWhole(t *testing.T) {
	m := newTestModel(t, scopedProject())
	stub := withStubStateManager(m)
	selectRow(t, m, selection.FocusTask, "b")

	m, _ = pressKeys(m, "g", "f")
	require.True(t, m.ui.Modes.IsFilter())
	assert.Equal(t, "c1", m.ui.Filter.Scope())
	assert.Contains(t, dialogText(m), "Filter · only in Inbox")
	assert.NotContains(t, dialogText(m), "Category", "the category's own filter has no category or section row")

	m, _ = pressKeys(m, "enter", "space")
	assert.Equal(t, data.Filter{PerCategory: map[string]data.CategoryFilter{"c1": {Statuses: []string{"todo"}}}}, stub.filters["p1"])

	m, _ = pressKeys(m, "esc", "esc")
	assert.Empty(t, m.ui.Filter.Scope(), "esc goes back to the whole project's filter")
	assert.Contains(t, dialogText(m), "Only in Inbox [1 active]")
	m, _ = pressKeys(m, "esc")
	assert.True(t, m.ui.Modes.IsNormal())

	assert.Equal(t, []string{"project:", "category:c1", "task:a", "separator:sep", "task:c", "hidden:c1", "category:c2", "task:w1", "task:w2", "separator:bare"}, rowIDs(m))
	lines := screen(m)
	assert.Contains(t, lineWith(t, lines, "Inbox"), "[filtered]")
	assert.NotContains(t, lineWith(t, lines, "Work"), "[filtered]")
	assert.Contains(t, lineWith(t, lines, "Later"), "Later · 1 hidden")
}

func TestACategorysOwnFilterAndsWithTheProjects(t *testing.T) {
	m := newTestModel(t, scopedProject())
	m.ui.Filter.statuses[domain.StatusTodo] = true
	m.ui.Filter.own = map[string]filterLists{"c2": {statuses: map[string]bool{domain.StatusCompleted: true}}}
	m.rebuildPositions()
	assert.Equal(t, []string{"project:", "category:c1", "task:a", "separator:sep", "task:c", "hidden:c1", "category:c2", "separator:bare", "hidden:c2"}, rowIDs(m))
}

func TestClearingACategorysOwnFilterKeepsTheProjects(t *testing.T) {
	m := newTestModel(t, scopedProject())
	stub := withStubStateManager(m)
	m.ui.Filter.statuses[domain.StatusTodo] = true
	m.ui.Filter.own = map[string]filterLists{"c1": {tags: map[string]bool{domain.TagBlue: true}}}
	m.rebuildPositions()
	selectRow(t, m, selection.FocusCategory, "c1")

	m, _ = pressKeys(m, "g", "f", "j", "j", "j", "enter")
	assert.Equal(t, data.Filter{Statuses: []string{"todo"}}, stub.filters["p1"])
	assert.False(t, m.ui.Filter.HasOwn("c1"))
	assert.NotContains(t, lineWith(t, screen(m), "Inbox"), "[filtered]")
}

func TestACategorysOwnFilterSurvivesARestart(t *testing.T) {
	m := newTestModel(t, scopedProject())
	m.ui.Filter.own = map[string]filterLists{"c1": {priorities: map[string]bool{domain.PriorityHigh: true}}}
	m.ui.Filter.sections = map[string]bool{"sep": true}
	saved := m.ui.Filter.saved()

	restored := filterStateFrom(saved)
	restored.pruneCategories(scopedProject().Categories())
	assert.True(t, restored.HasOwn("c1"))
	assert.Equal(t, 1, restored.OwnCount("c1"))
	assert.True(t, restored.IsSectionEnabled("sep"))

	p := scopedProject()
	p.Tasks = domain.Rows(p.Categories()[1:])
	pruned := filterStateFrom(saved)
	pruned.pruneCategories(p.Categories())
	assert.False(t, pruned.HasOwn("c1"), "a deleted category's own filter goes")
}
