package app

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
)

func TestALooseTopLevelTaskAndSeparatorStayOnTheBoard(t *testing.T) {
	p := domain.Project{ID: "p1", Tasks: []domain.Task{
		{ID: "loose", Title: "Stray task", Status: domain.StatusTodo},
		{ID: "kid", ParentID: "loose", Title: "Stray child", Status: domain.StatusTodo},
		{ID: "sep", Kind: domain.KindSeparator, Title: "Stray divider"},
		{ID: "n", Kind: domain.KindNote, Title: "Inbox"},
		{ID: "t", ParentID: "n", Title: "Filed task", Status: domain.StatusTodo},
	}}
	store := data.NewStore(t.TempDir())
	require.NoError(t, store.Ensure())
	saved, err := store.ImportProject(p)
	require.NoError(t, err)
	m := newTestModel(t, onDisk(t, store, saved.ID))
	m.rebuildPositions()

	for range 20 {
		view := ansi.Strip(m.View().Content)
		for _, title := range []string{"Stray task", "Stray child", "Stray divider", "Inbox", "Filed task"} {
			require.Contains(t, view, title)
		}
		hit(m, "j")
	}
	assert.Len(t, m.project.Tasks, 5, "navigating loses no row")
}
