package app

import (
	"github.com/ilyasturki/ordo/internal/app/modes"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/operations"
)

func (m *model) nestSelected(in bool) {
	if !m.ui.Modes.CanPerformAction(modes.ActionMoveItem) {
		return
	}
	pos, ok := m.selectedPosition()
	if !ok {
		return
	}
	switch pos.Kind {
	case selection.FocusCategory:
		m.ui.Screen.StatusMsg = operations.ErrSubCategories.Error()
	case selection.FocusTask, selection.FocusDescription:
		m.nestTasks([]string{m.project.Categories()[pos.CategoryIndex].Tasks[pos.TaskIndex].ID}, in)
	case selection.FocusSeparator:
		row := m.project.Categories()[pos.CategoryIndex].Tasks[pos.TaskIndex]
		if !row.Nests() {
			m.ui.Screen.StatusMsg = "A separator doesn't nest"
			return
		}
		m.nestTasks([]string{row.ID}, in)
	}
}

func (m *model) visualNest(in bool) {
	if m.ui.Visual.Kind != selection.FocusCategory {
		if ids := m.visualTaskIDs(); len(ids) > 0 {
			m.nestTasks(ids, in)
		}
		return
	}
	m.ui.Screen.StatusMsg = operations.ErrSubCategories.Error()
}

func (m *model) nestOrCarrySelected(forward bool) {
	if m.boardOn() {
		m.carrySelected(dirOf(forward))
		return
	}
	m.nestSelected(forward)
}

func (m *model) visualNestOrCarry(forward bool) {
	if m.boardOn() {
		m.visualCarry(dirOf(forward))
		return
	}
	m.visualNest(forward)
}

func dirOf(forward bool) int {
	if forward {
		return 1
	}
	return -1
}

func (m *model) nestTasks(ids []string, in bool) {
	m.recordHistory()
	parentID, err := operations.NestTasks(&m.project, ids, in, tuiView{m})
	if !m.applied(err) {
		return
	}
	if in {
		m.revealChildrenOf(parentID)
	}
	m.rebuildPositions()
	m.ensureVisible()
	m.storeTaskUpdate()
}

func (m *model) revealChildrenOf(parentID string) {
	if m.ui.Fold.IsFolded(parentID) {
		m.ui.Fold.Toggle(parentID)
		m.saveFoldState()
	}
}
