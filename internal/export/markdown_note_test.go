package export

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
)

func TestExportNotes(t *testing.T) {
	project := domain.Project{Name: "N", Tasks: rows([]domain.Category{{ID: "w", Name: "Work", Tasks: []domain.Task{
		{ID: "t1", Title: "before", Status: domain.StatusTodo, Description: "> quoted in the details"},
		{ID: "t2", Kind: domain.KindNote, Title: "ask Sam first"},
	}}})}

	var buf bytes.Buffer
	require.NoError(t, ExportMarkdown(project, &buf, Options{}))
	assert.Contains(t, buf.String(), "\n> ask Sam first\n")
	assert.Contains(t, buf.String(), "\n    > quoted in the details\n")
	assert.Equal(t, "> ask Sam first", LineMarkdown(project.Categories()[0].Tasks[1]))
}

func TestImportNotes(t *testing.T) {
	md := strings.Join([]string{
		"# N",
		"## Work",
		"- [ ] before",
		"    > quoted in the details",
		">ask Sam first",
		"  - [ ] under the note",
		">",
		"> second",
	}, "\n")

	project, err := ImportMarkdown(strings.NewReader(md), "")
	require.NoError(t, err)
	tasks := project.Categories()[0].Tasks
	require.Len(t, tasks, 4)
	assert.Equal(t, "> quoted in the details", tasks[0].Description)
	assert.True(t, tasks[1].IsNote())
	assert.Equal(t, "ask Sam first", tasks[1].Title)
	assert.Empty(t, tasks[1].Status)
	assert.Equal(t, tasks[1].ID, tasks[2].ParentID, "a note holds the rows indented under it")
	assert.True(t, tasks[3].IsNote(), "an empty quote line is dropped")
	assert.Equal(t, "second", tasks[3].Title)
}

func TestNoteRoundTrip(t *testing.T) {
	project := domain.Project{Name: "RT", Tasks: rows([]domain.Category{{Name: "C", Tasks: []domain.Task{
		{Title: "a", Status: domain.StatusTodo},
		{Kind: domain.KindNote, Title: "a note > with a quote", Description: "said Sam\n\n> on the ferry\n- [ ] not a task"},
		{Kind: domain.KindSeparator, Title: "later"},
		{Kind: domain.KindNote, Title: "### not a separator"},
	}}})}

	var buf bytes.Buffer
	require.NoError(t, ExportMarkdown(project, &buf, Options{}))
	back, err := ImportMarkdown(&buf, "")
	require.NoError(t, err)

	got := back.Categories()[0].Tasks
	require.Len(t, got, 4)
	for i, want := range project.Categories()[0].Tasks {
		assert.Equal(t, want.Kind, got[i].Kind)
		assert.Equal(t, want.Title, got[i].Title)
		assert.Equal(t, want.Description, got[i].Description)
	}
}

func TestALooseTopLevelTaskExportsAfterARule(t *testing.T) {
	project := domain.Project{Name: "N", Tasks: []domain.Task{
		{ID: "n", Title: "Notes", Kind: domain.KindNote},
		{ID: "a", Title: "Loose", Status: domain.StatusTodo},
		{ID: "b", ParentID: "a", Title: "Sub", Status: domain.StatusTodo},
	}}

	var buf bytes.Buffer
	require.NoError(t, ExportMarkdown(project, &buf, Options{}))
	assert.Equal(t, "# N\n\n## Notes\n\n\n***\n\n- [ ] Loose\n  - [ ] Sub\n", buf.String())
	assert.Equal(t, "- [ ] Loose\n  - [ ] Sub\n", CategoryMarkdown(project, 1, Options{}))
}

func TestRoundTripKeepsTopLevelRows(t *testing.T) {
	note := func(id, title string, pinned bool) domain.Task {
		return domain.Task{ID: id, Title: title, Kind: domain.KindNote, Pinned: pinned}
	}
	task := func(id, parent, title string) domain.Task {
		return domain.Task{ID: id, ParentID: parent, Title: title, Status: domain.StatusTodo, Priority: domain.PriorityMedium}
	}
	rule := func(id, label string) domain.Task {
		return domain.Task{ID: id, Title: label, Kind: domain.KindSeparator}
	}
	pinned := task("p", "", "Pinned task")
	pinned.Pinned = true
	described := task("a", "", "Before")
	described.Description = "two lines\n\n---\n***\n## no heading\n<!-- pinned -->"
	bar := rule("s0", "")
	bar.Pinned = true
	project := domain.Project{Name: "N", Tasks: []domain.Task{
		pinned, note("pn", "Pinned category", true), task("p1", "pn", "Inside pinned"), bar,
		described, task("a1", "a", "Sub"), rule("s1", ""), rule("s2", "Label"),
		note("c1", "One", false), task("t1", "c1", "In one"), rule("s3", ""),
		task("b", "", "Between"), rule("s4", ""),
		note("c2", "Untitled", false), task("t2", "c2", "In two"),
		rule("s5", "Last label"), task("z", "", "After"), rule("s6", ""),
	}}

	shape := func(p domain.Project) []string {
		out := make([]string, len(p.Tasks))
		for i, depth := range domain.Depths(p.Tasks) {
			r := p.Tasks[i]
			out[i] = fmt.Sprintf("%d %q %q %q %q %v", depth, r.Kind, r.Title, r.Status, r.Description, r.Pinned)
		}
		return out
	}
	var buf bytes.Buffer
	require.NoError(t, ExportMarkdown(project, &buf, Options{}))
	back, err := ImportMarkdown(strings.NewReader(buf.String()), "")
	require.NoError(t, err)
	assert.Equal(t, shape(project), shape(back), buf.String())
}

func TestImportSkipsFrontMatter(t *testing.T) {
	for _, header := range []string{"tags: [x]", "title: N\n# comment\n\naliases:\n  - a\n- b"} {
		back, err := ImportMarkdown(strings.NewReader("---\n"+header+"\n---\n# N\n\n- [ ] Only\n"), "")
		require.NoError(t, err)
		require.Len(t, back.Tasks, 1, header)
		assert.Equal(t, "Only", back.Tasks[0].Title)
	}
}

func TestImportKeepsRowsBetweenTwoRules(t *testing.T) {
	for _, between := range []string{"- [ ] Kept", "## Kept", "### Kept", "- [ ] Kept: now", "note: x\n- [ ] Kept"} {
		back, err := ImportMarkdown(strings.NewReader("---\n"+between+"\n---\n- [ ] After\n"), "N")
		require.NoError(t, err)
		var titles []string
		for _, row := range back.Tasks {
			titles = append(titles, row.Title)
		}
		assert.Subset(t, titles, []string{"After"}, between)
		assert.True(t, slices.ContainsFunc(titles, func(s string) bool { return strings.HasPrefix(s, "Kept") }), "%q: %q", between, titles)
	}
}
