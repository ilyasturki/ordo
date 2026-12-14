package app

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
)

func awayStores(t *testing.T) (*model, *data.Store, domain.Project, domain.Project) {
	t.Helper()
	store := data.NewStore(t.TempDir())
	require.NoError(t, store.Ensure())
	alpha, err := store.CreateProject("Alpha")
	require.NoError(t, err)
	alpha.Tasks = domain.Rows([]domain.Category{{ID: "c1", Name: "Inbox", Tasks: []domain.Task{
		{ID: "t1", Title: "Pack", Status: domain.StatusTodo, Description: "bags ![list](attachments/abc.png)", TagColor: domain.TagGreen},
		{ID: "t1a", Title: "Socks", Status: domain.StatusTodo, ParentID: "t1"},
		{ID: "t2", Title: "Stay", Status: domain.StatusTodo},
	}}})
	require.NoError(t, store.SaveProjectLocked(alpha))
	beta, err := store.CreateProject("Beta")
	require.NoError(t, err)
	beta.Tasks = domain.Rows([]domain.Category{{ID: "c9", Name: "Trip", Tasks: []domain.Task{
		{ID: "t2", Title: "Same ID elsewhere", Status: domain.StatusTodo},
	}}})
	require.NoError(t, store.SaveProjectLocked(beta))
	alpha, beta = onDisk(t, store, alpha.ID), onDisk(t, store, beta.ID)

	m := newTestModel(t, alpha)
	withStubStateManager(m)
	m.deps.Store = store
	m.rebuildPositions()
	return m, store, alpha, beta
}

func openOther(t *testing.T, m *model, id string) {
	t.Helper()
	m.openProjectPicker()
	m.ui.Picker.selected = indexOf(m.ui.Picker.projects, id)
	m.switchToPicked("")
	require.Equal(t, id, m.project.ID)
}

func TestCutInOneProjectPastesIntoAnother(t *testing.T) {
	m, store, alpha, beta := awayStores(t)
	require.True(t, m.selectRow("t1"))
	hit(m, "x")
	openOther(t, m, beta.ID)
	require.True(t, m.selectRow("t2"))
	hit(m, "p")

	assert.Equal(t, "Moved 2 rows from Alpha", m.ui.Screen.StatusMsg)
	assert.Equal(t, []string{"t2"}, taskIDs(onDisk(t, store, alpha.ID).Categories()[0]), "the rows left Alpha's file")
	got := m.project.Categories()[0].Tasks
	require.Len(t, got, 3)
	assert.Equal(t, domain.Task{ID: "t1", ParentID: "c9", Title: "Pack", Status: domain.StatusTodo, Description: "bags ![list](attachments/abc.png)", TagColor: domain.TagGreen}, unstamped(got[1]))
	assert.Equal(t, "t1", got[2].ParentID, "the subtask came along")
	assert.False(t, m.ui.Clipboard.IsCut, "the cut is used up")

	hit(m, "u")
	assert.Equal(t, "Undid change: back in Alpha", m.ui.Screen.StatusMsg)
	assert.Equal(t, []string{"t2"}, taskIDs(m.project.Categories()[0]))
	assert.Equal(t, []string{"t1", "t1a", "t2"}, taskIDs(onDisk(t, store, alpha.ID).Categories()[0]), "undo puts them back in Alpha")

	hit(m, "ctrl+r")
	assert.Equal(t, []string{"t2"}, taskIDs(onDisk(t, store, alpha.ID).Categories()[0]), "redo takes them again")
	assert.Equal(t, []string{"t2", "t1", "t1a"}, taskIDs(m.project.Categories()[0]))
}

func TestCutAcrossProjectsTakesTheWholeTree(t *testing.T) {
	m, store, alpha, beta := awayStores(t)
	alpha.InsertTasks(0, 2, []domain.Task{
		{ID: "n1", Kind: domain.KindNote, Title: "Sizes", ParentID: "t1a"},
		{ID: "t3", Title: "Wool", Status: domain.StatusTodo, ParentID: "n1"},
	})
	require.NoError(t, store.SaveProjectLocked(alpha))
	m.project = onDisk(t, store, alpha.ID)
	m.rebuildPositions()
	require.True(t, m.selectRow("t1"))
	hit(m, "x")
	openOther(t, m, beta.ID)
	require.True(t, m.selectRow("t2"))
	hit(m, "p")

	assert.Equal(t, []string{"t2"}, taskIDs(onDisk(t, store, alpha.ID).Categories()[0]))
	got := m.project.Categories()[0].Tasks
	parents := make([]string, len(got))
	for i, row := range got {
		parents[i] = row.ID + "<" + row.ParentID
	}
	assert.Equal(t, []string{"t2<c9", "t1<c9", "t1a<t1", "n1<t1a", "t3<n1"}, parents)

	hit(m, "u")
	assert.Equal(t, []string{"t1", "t1a", "n1", "t3", "t2"}, taskIDs(onDisk(t, store, alpha.ID).Categories()[0]), "undo puts the tree back in Alpha")
}

func TestCutAcrossProjectsMintsAnIDTheTargetHolds(t *testing.T) {
	m, store, alpha, beta := awayStores(t)
	require.True(t, m.selectRow("t2"))
	hit(m, "x")
	openOther(t, m, beta.ID)
	assert.False(t, m.isTaskCut("t2"), "Beta's own t2 shows no cut mark")
	hit(m, "p")

	got := m.project.Categories()[0].Tasks
	require.Len(t, got, 2)
	assert.Equal(t, "Stay", got[1].Title)
	assert.NotEqual(t, "t2", got[1].ID, "Beta already holds t2")
	assert.Equal(t, []string{"t1", "t1a"}, taskIDs(onDisk(t, store, alpha.ID).Categories()[0]))
}

func TestCutAcrossProjectsRefusesRowsChangedSince(t *testing.T) {
	m, store, alpha, beta := awayStores(t)
	require.True(t, m.selectRow("t1"))
	hit(m, "x")
	_, err := store.WithProjectLocked(alpha.ID, func(p *domain.Project) error {
		p.Categories()[0].Tasks[0].Title = "Pack light"
		return nil
	})
	require.NoError(t, err)
	openOther(t, m, beta.ID)
	depth := m.ui.History.UndoDepth()
	hit(m, "p")

	assert.Equal(t, "The cut rows changed in Alpha since the cut: cut them again", m.ui.Screen.StatusMsg)
	assert.Len(t, m.project.Categories()[0].Tasks, 1)
	assert.Equal(t, depth, m.ui.History.UndoDepth())
	assert.Len(t, onDisk(t, store, alpha.ID).Categories()[0].Tasks, 3)
}

func TestCutAcrossProjectsSaysWhenTheRowsAreGone(t *testing.T) {
	m, store, alpha, beta := awayStores(t)
	require.True(t, m.selectRow("t2"))
	hit(m, "x")
	_, err := store.WithProjectLocked(alpha.ID, func(p *domain.Project) error {
		for len(p.Categories()[0].Tasks) > 2 {
			require.NoError(t, p.RemoveTask(0, 2))
		}
		return nil
	})
	require.NoError(t, err)
	openOther(t, m, beta.ID)
	hit(m, "p")

	assert.Equal(t, "Nothing to move: the cut rows are gone from Alpha", m.ui.Screen.StatusMsg)
	assert.Len(t, m.project.Categories()[0].Tasks, 1)
}

func TestCutCategoryAcrossProjects(t *testing.T) {
	m, store, alpha, beta := awayStores(t)
	require.True(t, m.selectRow("c1"))
	hit(m, "v", "x")
	openOther(t, m, beta.ID)
	hit(m, "p")

	assert.Equal(t, "Moved 1 category from Alpha", m.ui.Screen.StatusMsg)
	assert.Empty(t, onDisk(t, store, alpha.ID).Categories())
	require.Len(t, m.project.Categories(), 2)
	moved := m.project.Categories()[slices.IndexFunc(m.project.Categories(), func(c domain.Category) bool { return c.Name == "Inbox" })]
	assert.Equal(t, "Stay", moved.Tasks[2].Title)
	assert.NotEqual(t, "t2", moved.Tasks[2].ID)
	assert.Equal(t, moved.Tasks[0].ID, moved.Tasks[1].ParentID)

	hit(m, "u")
	assert.Len(t, m.project.Categories(), 1)
	assert.Equal(t, []string{"t1", "t1a", "t2"}, taskIDs(onDisk(t, store, alpha.ID).Categories()[0]))
}

func unstamped(t domain.Task) domain.Task {
	t.CreatedAt, t.UpdatedAt = "", ""
	return t
}
