package app

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func pickOtherProject(t *testing.T, m *model, id string) {
	t.Helper()
	require.True(t, m.ui.Modes.IsProjectPicker())
	i := indexOf(m.ui.Picker.projects, id)
	require.GreaterOrEqual(t, i, 0)
	m.ui.Picker.selected = i
	hit(m, "enter")
	require.True(t, m.ui.Modes.IsMovePicker(), m.ui.Screen.StatusMsg)
}

func TestMoveOneRowToAnotherProject(t *testing.T) {
	m, store, alpha, beta := awayStores(t)
	require.True(t, m.selectRow("t2"))
	hit(m, "M")
	require.True(t, m.ui.Modes.IsProjectPicker())
	assert.Len(t, m.ui.Picker.projects, 1, "the current project is left out")
	pickOtherProject(t, m, beta.ID)
	hit(m, "enter")

	assert.Equal(t, "Moved 1 row to Beta › Trip", m.ui.Screen.StatusMsg)
	assert.Equal(t, []string{"t1", "t1a"}, taskIDs(m.project.Categories()[0]))
	assert.Equal(t, []string{"t1", "t1a"}, taskIDs(onDisk(t, store, alpha.ID).Categories()[0]))
	dest := onDisk(t, store, beta.ID).Categories()[0].Tasks
	require.Len(t, dest, 2)
	assert.Equal(t, "Stay", dest[1].Title)
	assert.NotEqual(t, "t2", dest[1].ID, "an ID the project already holds is minted again")

	hit(m, "u")
	assert.Equal(t, []string{"t1", "t1a", "t2"}, taskIDs(m.project.Categories()[0]))
	assert.Equal(t, []string{"t2"}, taskIDs(onDisk(t, store, beta.ID).Categories()[0]), "undo takes them out of Beta")
	assert.Equal(t, []string{"t1", "t1a", "t2"}, taskIDs(onDisk(t, store, alpha.ID).Categories()[0]))

	hit(m, "ctrl+r")
	assert.Equal(t, []string{"t1", "t1a"}, taskIDs(m.project.Categories()[0]))
	assert.Len(t, onDisk(t, store, beta.ID).Categories()[0].Tasks, 2, "redo puts them back in Beta")
}

func TestMoveVisualRangeWithNestedRowsToAnotherProject(t *testing.T) {
	m, store, alpha, beta := awayStores(t)
	require.True(t, m.selectRow("t1"))
	hit(m, "v")
	hit(m, "j")
	hit(m, "j")
	hit(m, "M")
	require.True(t, m.ui.Modes.IsProjectPicker())
	pickOtherProject(t, m, beta.ID)
	hit(m, "enter")

	assert.Equal(t, "Moved 3 rows to Beta › Trip", m.ui.Screen.StatusMsg)
	assert.Empty(t, m.project.Categories()[0].Tasks)
	assert.Empty(t, onDisk(t, store, alpha.ID).Categories()[0].Tasks)
	dest := onDisk(t, store, beta.ID).Categories()[0].Tasks
	require.Len(t, dest, 4)
	assert.Equal(t, []string{"Same ID elsewhere", "Pack", "Socks", "Stay"}, []string{dest[0].Title, dest[1].Title, dest[2].Title, dest[3].Title})
	assert.Equal(t, dest[1].ID, dest[2].ParentID, "the subtask stays under its parent")

	hit(m, "u")
	assert.Equal(t, []string{"t1", "t1a", "t2"}, taskIDs(onDisk(t, store, alpha.ID).Categories()[0]))
	assert.Equal(t, []string{"t2"}, taskIDs(onDisk(t, store, beta.ID).Categories()[0]))
}

func TestMoveAwayWithOnlyOneProject(t *testing.T) {
	m, _, _, beta := awayStores(t)
	require.NoError(t, m.deps.Store.DeleteProject(beta.ID))
	require.True(t, m.selectRow("t2"))
	hit(m, "M")
	assert.Equal(t, noOtherProject, m.ui.Screen.StatusMsg)
	assert.True(t, m.ui.Modes.IsNormal())
}

func TestMoveAwayPickerKeepsOnlyChoosing(t *testing.T) {
	m, _, _, _ := awayStores(t)
	require.True(t, m.selectRow("t2"))
	hit(m, "M")
	for _, key := range []string{"a", "d", "m", "l", "p", "k"} {
		hit(m, key)
	}
	assert.True(t, m.ui.Modes.IsProjectPicker())
	assert.False(t, m.ui.Picker.isAdding)
	assert.False(t, m.ui.Picker.onNew, "the New Project row isn't offered")
	hit(m, "esc")
	assert.True(t, m.ui.Modes.IsNormal())
	assert.False(t, m.ui.Picker.moving())
}

func TestPinInThePickerPutsTheProjectFirstAndUndoes(t *testing.T) {
	m, store, _, beta := awayStores(t)
	m.openProjectPicker()
	m.ui.Picker.selected = indexOf(m.ui.Picker.projects, beta.ID)
	hit(m, "p")

	assert.Equal(t, "Pinned “Beta”", m.ui.Screen.StatusMsg)
	assert.True(t, onDisk(t, store, beta.ID).Pinned)
	assert.Equal(t, beta.ID, m.ui.Picker.projects[0].ID, "pinned leads")
	assert.Equal(t, 0, m.ui.Picker.selected, "the cursor follows it")
	assert.Contains(t, pickerText(m), "pinned")

	hit(m, "p")
	assert.False(t, onDisk(t, store, beta.ID).Pinned)

	hit(m, "p")
	hit(m, "esc")
	hit(m, "u")
	assert.False(t, onDisk(t, store, beta.ID).Pinned, "undo unpins it")
}

func TestPinTheOpenProjectGoesThroughItsOwnHistory(t *testing.T) {
	m, _, alpha, _ := awayStores(t)
	m.openProjectPicker()
	m.ui.Picker.selected = indexOf(m.ui.Picker.projects, alpha.ID)
	hit(m, "p")
	assert.True(t, m.project.Pinned)
	hit(m, "esc")
	hit(m, "u")
	assert.False(t, m.project.Pinned)
}
