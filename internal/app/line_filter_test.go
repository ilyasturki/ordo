package app

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
)

// sectionsProject is Cat A [t1, s1, n1, t2 done, s2, t3, n2, s4] and Cat B [s3, t4].
func sectionsProject() domain.Project {
	return domain.Project{
		ID: "p1", Name: "P",
		Tasks: domain.Rows([]domain.Category{
			{ID: "c1", Name: "Cat A", Tasks: []domain.Task{
				{ID: "t1", Title: "one", Status: domain.StatusTodo},
				{ID: "s1", Kind: domain.KindSeparator, Title: "done ones"},
				{ID: "n1", Kind: domain.KindNote, Title: "about them"},
				{ID: "t2", Title: "two", Status: domain.StatusCompleted, TagColor: domain.TagBlue},
				{ID: "s2", Kind: domain.KindSeparator, Title: "open ones"},
				{ID: "t3", Title: "three", Status: domain.StatusTodo},
				{ID: "n2", Kind: domain.KindNote, Title: "under three"},
				{ID: "s4", Kind: domain.KindSeparator, Title: "later"},
			}},
			{ID: "c2", Name: "Cat B", Tasks: []domain.Task{
				{ID: "s3", Kind: domain.KindSeparator},
				{ID: "t4", Title: "four", Status: domain.StatusTodo},
			}},
		}),
	}
}

func shownIDs(p domain.Project, f FilterState) []string {
	var out []string
	for _, cat := range p.Categories() {
		for i, shown := range shownRows(blockAt(p.Tasks, cat.Index), &f, nil) {
			if shown {
				out = append(out, cat.Tasks[i].ID)
			}
		}
	}
	return out
}

func TestNotesStayAndSeparatorsAlwaysShowUnderTheFilter(t *testing.T) {
	cases := []struct {
		name  string
		set   func(p *domain.Project, f *FilterState)
		shown []string
	}{
		{"a status keeps the notes", func(_ *domain.Project, f *FilterState) { f.statuses[domain.StatusTodo] = true },
			[]string{"t1", "s1", "n1", "s2", "t3", "n2", "s4", "s3", "t4"}},
		{"another status", func(_ *domain.Project, f *FilterState) { f.statuses[domain.StatusCompleted] = true },
			[]string{"s1", "n1", "t2", "s2", "n2", "s4", "s3"}},
		{"a priority no task has leaves the notes", func(_ *domain.Project, f *FilterState) { f.priorities[domain.PriorityHigh] = true },
			[]string{"s1", "n1", "s2", "n2", "s4", "s3"}},
		{"a tag hides a note without it", func(_ *domain.Project, f *FilterState) { f.tags[domain.TagBlue] = true },
			[]string{"s1", "t2", "s2", "s4", "s3"}},
		{"a line's own tag", func(p *domain.Project, f *FilterState) {
			f.tags[domain.TagGreen] = true
			p.Categories()[0].Tasks[7].TagColor = domain.TagGreen
			p.Categories()[0].Tasks[6].TagColor = domain.TagGreen
		}, []string{"s1", "s2", "n2", "s4", "s3"}},
		{"its own tag under a status too", func(p *domain.Project, f *FilterState) {
			f.statuses[domain.StatusTodo] = true
			f.tags[domain.TagGreen] = true
			p.Categories()[0].Tasks[7].TagColor = domain.TagGreen
		}, []string{"s1", "s2", "s4", "s3"}},
		{"untagged takes the untagged notes", func(_ *domain.Project, f *FilterState) { f.tags[""] = true },
			[]string{"t1", "s1", "n1", "s2", "t3", "n2", "s4", "s3", "t4"}},
		{"a category alone keeps all its lines", func(_ *domain.Project, f *FilterState) { f.categories["c1"] = true },
			[]string{"t1", "s1", "n1", "t2", "s2", "t3", "n2", "s4"}},
		{"a tagged line outside the kept category", func(p *domain.Project, f *FilterState) {
			f.categories["c1"] = true
			f.tags[domain.TagGreen] = true
			p.Categories()[1].Tasks[0].TagColor = domain.TagGreen
		}, []string{"s1", "s2", "s4"}},
		{"only a section", func(_ *domain.Project, f *FilterState) { f.sections["s2"] = true },
			[]string{"s1", "s2", "t3", "n2", "s4", "s3"}},
		{"a section and a status", func(_ *domain.Project, f *FilterState) {
			f.sections["s1"] = true
			f.statuses[domain.StatusTodo] = true
		}, []string{"s1", "n1", "s2", "s4", "s3"}},
		{"a category's own filter leaves the others whole", func(_ *domain.Project, f *FilterState) {
			f.own = map[string]filterLists{"c2": {statuses: map[string]bool{domain.StatusCompleted: true}}}
		}, []string{"t1", "s1", "n1", "t2", "s2", "t3", "n2", "s4", "s3"}},
		{"a category's own filter ANDs with the global one", func(_ *domain.Project, f *FilterState) {
			f.statuses[domain.StatusTodo] = true
			f.own = map[string]filterLists{"c1": {tags: map[string]bool{domain.TagBlue: true}}}
		}, []string{"s1", "s2", "s4", "s3", "t4"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := sectionsProject()
			f := NewFilterState()
			c.set(&p, &f)
			assert.Equal(t, c.shown, shownIDs(p, f))
		})
	}
}

func TestLinesShowWithNoFilterOrDuringAPeek(t *testing.T) {
	p := sectionsProject()
	f := NewFilterState()
	f.statuses[domain.StatusTodo] = true
	f.startPeek("c1")
	assert.Equal(t, []string{"t1", "s1", "n1", "t2", "s2", "t3", "n2", "s4", "s3", "t4"}, shownIDs(p, f), "the peek shows the whole category")
	f.endPeek()
	f.off = true
	assert.Len(t, shownIDs(p, f), 10)
}

func TestASeparatorCountsWhatItsSectionHides(t *testing.T) {
	m := newTestModel(t, sectionsProject())
	m.ui.Filter.statuses[domain.StatusTodo] = true
	m.rebuildPositions()
	assert.Equal(t, []string{"project:", "separator:c1", "task:t1", "separator:s1", "separator:n1", "separator:s2", "task:t3", "separator:n2", "separator:s4", "hidden:c1", "separator:c2", "separator:s3", "task:t4"}, rowIDs(m))
	cat := blockAt(m.project.Tasks, m.project.Categories()[0].Index)
	assert.Equal(t, 1, sectionHidden(cat, &m.ui.Filter, 1), "the task its note stays beside")
	assert.Equal(t, 0, sectionHidden(cat, &m.ui.Filter, 7), "an empty section")
	assert.Equal(t, 1, hiddenByFilter(cat, &m.ui.Filter))
	lines := screen(m)
	assert.Contains(t, ansi.Strip(lineWith(t, lines, "done ones")), "┄┄┄ done ones · 1 hidden ┄")
	assert.NotContains(t, lineWith(t, lines, "later"), "hidden")
}

func TestASectionFilterHidesRowsAboveTheFirstSeparator(t *testing.T) {
	m := newTestModel(t, sectionsProject())
	m.ui.Filter.sections["s1"] = true
	m.rebuildPositions()
	assert.Equal(t, []string{"project:", "separator:c1", "separator:s1", "separator:n1", "task:t2", "separator:s2", "separator:s4", "hidden:c1", "separator:c2", "separator:s3", "hidden:c2"}, rowIDs(m))
	assert.Contains(t, ansi.Strip(lineWith(t, screen(m), "open ones")), "open ones · 1 hidden")
}

func TestAddLineUnderAFilter(t *testing.T) {
	m := newTestModel(t, sectionsProject())
	m.ui.Filter.statuses[domain.StatusTodo] = true
	m.rebuildPositions()

	depth := m.ui.History.UndoDepth()
	require.True(t, m.selectRow("t1"))
	m, _ = pressKeys(m, "_")
	require.Len(t, m.project.Categories()[0].Tasks, 9, "no shown task follows it, it shows all the same")
	assert.True(t, m.project.Categories()[0].Tasks[1].IsSeparator())
	assert.Equal(t, depth+1, m.ui.History.UndoDepth())
	assert.Equal(t, "separator:"+m.project.Categories()[0].Tasks[1].ID, cursorItem(t, m))
	assert.Empty(t, m.ui.Screen.StatusMsg)

	require.True(t, m.selectRow("t3"))
	m, _ = pressKeys(m, "-", "o", "k", "enter")
	assert.Equal(t, "ok", m.project.Categories()[0].Tasks[7].Title, "a note in a shown section")
	assert.True(t, m.project.Categories()[0].Tasks[7].IsNote())

	require.True(t, m.selectRow("t4"))
	m, _ = pressKeys(m, "-")
	assert.True(t, m.ui.Modes.IsEdit())
}

func TestUntaggingAMatchedLineHoldsItUntilTheCursorLeaves(t *testing.T) {
	p := sectionsProject()
	p.Categories()[0].Tasks[6].TagColor = domain.TagGreen
	m := newTestModel(t, p)
	m.ui.Filter.tags[domain.TagGreen] = true
	m.rebuildPositions()
	require.True(t, m.selectRow("n2"))

	m, _ = pressKeys(m, "t")
	require.NotEqual(t, domain.TagGreen, m.taskByID("n2").TagColor)
	assert.Contains(t, rowIDs(m), "separator:n2", "held where the edit left it")
	assert.Equal(t, "Hidden by the filter once you move off it", m.ui.Screen.StatusMsg)

	m, _ = pressKeys(m, "k")
	assert.NotContains(t, rowIDs(m), "separator:n2")
}

func TestAHeldTaskStaysWhileTheCursorIsOnItsDescription(t *testing.T) {
	p := sectionsProject()
	p.Categories()[0].Tasks[5].Description = "details"
	m := newTestModel(t, p)
	m.ui.Screen.ExpandDescriptions = true
	m.ui.Filter.statuses[domain.StatusTodo] = true
	m.rebuildPositions()
	require.True(t, m.selectRow("t3"))

	m, _ = pressKeys(m, "space")
	require.NotEqual(t, domain.StatusTodo, m.taskByID("t3").Status)
	m, _ = pressKeys(m, "j")
	require.Equal(t, "description:t3", cursorItem(t, m))
	assert.Contains(t, rowIDs(m), "task:t3", "its own description keeps it held")
}
