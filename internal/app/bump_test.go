package app

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
)

func bumpProject() domain.Project {
	return domain.Project{
		ID:        "p1",
		Name:      "aplorio",
		UpdatedAt: "2026-01-01T00:00:00Z",
		Tasks: domain.Rows([]domain.Category{
			{ID: "v001", Name: "v0.0.1", Tasks: []domain.Task{{ID: "a", Title: "Old", Status: domain.StatusTodo}}},
			{ID: "v010", Name: "v0.1.0 - app polish", UpdatedAt: "2026-01-01T00:00:00Z"},
			{ID: "v011", Name: "v0.1.1"},
			{ID: "v012", Name: "v0.1.2"},
			{ID: "mkt", Name: "MARKETING + SEO", Tasks: []domain.Task{{ID: "nix", Title: "update nixpkgs to 26.05", Status: domain.StatusTodo}}},
			{ID: "v100", Name: "v1.0.0"},
			{ID: "fut", Name: "FUTURE"},
		}),
	}
}

func newBumpModel(t *testing.T) *model {
	t.Helper()
	m := newTestModel(t, bumpProject())
	m.rebuildPositions()
	return m
}

func pressSweep(m *model, keys ...string) *model {
	for _, k := range keys {
		next, _ := m.Update(sweepKey(k))
		updated := asModel(next)
		m = &updated
	}
	return m
}

func categoryName(m *model, id string) string {
	ci, err := m.project.FindCategoryByID(id)
	if err != nil {
		return ""
	}
	return m.project.Categories()[ci].Name
}

func TestBumpKeysOnACategoryHeader(t *testing.T) {
	for _, tc := range []struct {
		keys []string
		want string
	}{
		{[]string{"g", "+"}, "v0.1.1 - app polish"},
		{[]string{"g", "m"}, "v0.2.0 - app polish"},
		{[]string{"g", "M"}, "v1.0.0 - app polish"},
	} {
		m := newBumpModel(t)
		selectRow(t, m, selection.FocusSeparator, "v010")
		m = pressSweep(m, tc.keys...)
		assert.Equal(t, tc.want, categoryName(m, "v010"), tc.keys)
		assert.Equal(t, "Bumped to "+tc.want, m.ui.Screen.StatusMsg)
		assert.NotEqual(t, "2026-01-01T00:00:00Z", m.project.Categories()[1].UpdatedAt)
		assert.NotEqual(t, "2026-01-01T00:00:00Z", m.project.UpdatedAt)
	}
}

func TestBumpDownStopsAtZero(t *testing.T) {
	m := newBumpModel(t)
	selectRow(t, m, selection.FocusSeparator, "v010")
	m = pressSweep(m, "g", "-")
	assert.Equal(t, "v0.1.0 - app polish", categoryName(m, "v010"))
	assert.Equal(t, "v0.1.0 - app polish can't go below 0", m.ui.Screen.StatusMsg)
	assert.False(t, m.ui.History.CanUndo())
}

func TestBumpIsOneUndoStep(t *testing.T) {
	m := newBumpModel(t)
	selectRow(t, m, selection.FocusSeparator, "v012")
	m = pressSweep(m, "g", "+", "g", "+")
	assert.Equal(t, "v0.1.4", categoryName(m, "v012"))

	m.undo()
	assert.Equal(t, "v0.1.3", categoryName(m, "v012"))
	m.undo()
	assert.Equal(t, "v0.1.2", categoryName(m, "v012"))
	assert.False(t, m.ui.History.CanUndo())
}

func TestBumpFromATaskLeavesItsNoteAlone(t *testing.T) {
	m := newBumpModel(t)
	selectRow(t, m, selection.FocusTask, "a")
	m = pressSweep(m, "g", "-")
	assert.Equal(t, "v0.0.1", categoryName(m, "v001"))
	assert.Equal(t, "Put the cursor on a top-level note to bump its version", m.ui.Screen.StatusMsg)
	assert.Equal(t, "Old", m.project.Categories()[0].Tasks[0].Title)
	assert.False(t, m.ui.History.CanUndo())
}

func TestBumpWithoutAVersionLeavesTaskTitlesAlone(t *testing.T) {
	m := newBumpModel(t)
	selectRow(t, m, selection.FocusTask, "nix")
	m = pressSweep(m, "g", "+")
	assert.Equal(t, "Put the cursor on a top-level note to bump its version", m.ui.Screen.StatusMsg)
	assert.Equal(t, "update nixpkgs to 26.05", m.project.Categories()[4].Tasks[0].Title)
	assert.Equal(t, "MARKETING + SEO", categoryName(m, "mkt"))
	assert.False(t, m.ui.History.CanUndo())
}

func TestBumpRefusesASiblingsName(t *testing.T) {
	m := newBumpModel(t)
	selectRow(t, m, selection.FocusSeparator, "v011")
	m = pressSweep(m, "g", "+")
	assert.Equal(t, "v0.1.1", categoryName(m, "v011"))
	assert.Equal(t, "v0.1.2 already exists", m.ui.Screen.StatusMsg)
	assert.False(t, m.ui.History.CanUndo())
	assert.True(t, m.ui.Modes.IsNormal(), "no merge offer")
}

func TestBumpOnTheProjectRow(t *testing.T) {
	m := newBumpModel(t)
	m.ui.Selection.SetSelected(0)
	m = pressSweep(m, "g", "+")
	assert.Equal(t, "Put the cursor on a top-level note to bump its version", m.ui.Screen.StatusMsg)
	require.False(t, m.ui.History.CanUndo())
}
