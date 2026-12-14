package export

import (
	"bytes"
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

func TestALooseTopLevelTaskExportsUnderUntitled(t *testing.T) {
	project := domain.Project{Name: "N", Tasks: []domain.Task{
		{ID: "n", Title: "Notes", Kind: domain.KindNote},
		{ID: "a", Title: "Loose", Status: domain.StatusTodo},
		{ID: "b", ParentID: "a", Title: "Sub", Status: domain.StatusTodo},
	}}

	var buf bytes.Buffer
	require.NoError(t, ExportMarkdown(project, &buf, Options{}))
	assert.Equal(t, "# N\n\n## Notes\n\n\n## Untitled\n\n- [ ] Loose\n  - [ ] Sub\n", buf.String())
	assert.Equal(t, "## Untitled\n\n- [ ] Loose\n  - [ ] Sub\n", CategoryMarkdown(project, 1, Options{}))
}
