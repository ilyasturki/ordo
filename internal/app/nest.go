package app

import (
	"github.com/ilyasturki/ordo/internal/app/modes"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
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
	case selection.FocusTask, selection.FocusDescription:
		m.nestTasks([]string{pos.ID}, in)
	case selection.FocusSeparator:
		row := m.project.Tasks[pos.Row]
		// A separator nests nowhere, but `<` still takes it out of its top-level note.
		if !row.Nests() && (in || row.ParentID != "" && !m.underTopRow(row)) {
			m.ui.Screen.StatusMsg = "A separator doesn't nest"
			return
		}
		m.nestTasks([]string{row.ID}, in)
	}
}

func (m model) underTopRow(row domain.Task) bool {
	i := m.rowIndex(row.ParentID)
	return i >= 0 && m.project.Tasks[i].ParentID == ""
}

func (m *model) visualNest(in bool) {
	if ids := m.visualTaskIDs(); len(ids) > 0 {
		m.nestTasks(ids, in)
	}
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
