package app

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
)

func pickerEntry(m *model, id string) data.ProjectSummary {
	i := indexOf(m.ui.Picker.projects, id)
	if i < 0 {
		return data.ProjectSummary{}
	}
	return m.ui.Picker.projects[i]
}

func TestPickerShowsAProjectChangedOnDiskSinceItLastOpened(t *testing.T) {
	m, store, alpha, beta := awayStores(t)
	hit(m, "ctrl+p")
	require.True(t, m.ui.Modes.IsProjectPicker())
	assert.Equal(t, "Beta", pickerEntry(m, beta.ID).Name)
	assert.Equal(t, 1, pickerEntry(m, beta.ID).Open)
	hit(m, "esc")

	// Another process (Syncthing, the CLI) rewrites the file through its own store.
	_, err := data.NewStore(store.Dir).WithProjectLocked(beta.ID, func(p *domain.Project) error {
		p.Name = "Beta renamed"
		p.Categories()[0].Tasks = append(p.Categories()[0].Tasks,
			domain.Task{ID: "t9", Title: "More", Status: domain.StatusInProgress})
		return nil
	})
	require.NoError(t, err)

	hit(m, "ctrl+p")
	require.True(t, m.ui.Modes.IsProjectPicker())
	got := pickerEntry(m, beta.ID)
	assert.Equal(t, "Beta renamed", got.Name)
	assert.Equal(t, 2, got.Open)
	assert.Equal(t, 1, got.InProgress)
	assert.Equal(t, 3, pickerEntry(m, alpha.ID).Open, "an untouched project keeps its summary")
}

func TestMovePickerShowsAProjectChangedOnDisk(t *testing.T) {
	m, store, _, beta := awayStores(t)
	require.True(t, m.selectRow("t2"))
	hit(m, "M")
	require.True(t, m.ui.Modes.IsProjectPicker())
	assert.Equal(t, "Beta", pickerEntry(m, beta.ID).Name)
	hit(m, "esc")

	_, err := data.NewStore(store.Dir).WithProjectLocked(beta.ID, func(p *domain.Project) error {
		p.Name = "Beta renamed"
		return nil
	})
	require.NoError(t, err)

	require.True(t, m.selectRow("t2"))
	hit(m, "M")
	require.True(t, m.ui.Modes.IsProjectPicker())
	assert.Equal(t, "Beta renamed", pickerEntry(m, beta.ID).Name)
}

func TestPickerOpensWithTheRestWhenOneFileIsBad(t *testing.T) {
	m, store, _, beta := awayStores(t)
	require.NoError(t, os.WriteFile(store.Dir+"/zzzz9999.json", []byte("{nope"), 0o644))
	hit(m, "ctrl+p")
	require.True(t, m.ui.Modes.IsProjectPicker())
	assert.Equal(t, "Beta", pickerEntry(m, beta.ID).Name)
	assert.Contains(t, m.ui.Screen.StatusMsg, "zzzz9999.json")
}
