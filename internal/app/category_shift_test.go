package app

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/app/selection"
)

func focusedCategory(t *testing.T, m *model) string {
	t.Helper()
	pos, ok := m.selectedPosition()
	require.True(t, ok)
	require.Equal(t, selection.FocusCategory, pos.Kind)
	return m.project.Categories()[pos.CategoryIndex].ID
}

func TestJKOnACategoryAtTheEdgeRefuses(t *testing.T) {
	m := newNestedModel(t)
	require.True(t, m.selectItem(selection.FocusCategory, "v2"))
	m.moveSelectedRow(-1)
	assert.Equal(t, "Already at the top", m.ui.Screen.StatusMsg)
	assert.Equal(t, []string{"v2", "ui", "api", "v1"}, categoryOrder(m.project))
	assert.Equal(t, 0, m.ui.History.UndoDepth())
}

func TestJKSubtasksKeepTheirEdge(t *testing.T) {
	m := newNestedModel(t)
	require.True(t, m.selectTaskByID("sound"))
	m.moveSelectedRow(+1)
	assert.Equal(t, "Already at the bottom of its parent", m.ui.Screen.StatusMsg)
}
