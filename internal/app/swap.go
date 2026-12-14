package app

import (
	"github.com/ilyasturki/ordo/internal/app/modes"
	"github.com/ilyasturki/ordo/internal/operations"
)

func (m *model) swapTitleAndDescription() {
	if !m.ui.Modes.CanPerformAction(modes.ActionEditItem) {
		return
	}
	pos, ok := m.selectedPosition()
	if !ok || !visualTaskLevel(pos.Kind) {
		m.ui.Screen.StatusMsg = "gs swaps a task's title and its description"
		return
	}
	id := m.project.Categories()[pos.CategoryIndex].Tasks[pos.TaskIndex].ID
	m.recordHistory()
	out, err := operations.Apply(&m.project, operations.Op{Action: "task.swap", IDs: []string{id}})
	if !m.applied(err) {
		return
	}
	m.storeTaskUpdate()
	m.ui.Screen.StatusMsg = out.Msg
	m.holdFilteredOut([]string{id})
	m.rebuildPositions()
	m.ensureVisible()
}
