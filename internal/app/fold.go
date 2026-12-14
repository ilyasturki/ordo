package app

import (
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
)

func (m *model) toggleFold() {
	pos, ok := m.selectedPosition()
	if !ok {
		return
	}

	var id string
	switch pos.Kind {
	case selection.FocusHidden:
		id = pos.ID
	case selection.FocusTask, selection.FocusDescription, selection.FocusSeparator:
		tasks := m.project.Tasks
		switch {
		case tasks[pos.Row].IsSeparator():
			return
		case headed(tasks, pos.Row) || domain.HasChildren(tasks, pos.Row):
			id = tasks[pos.Row].ID
		case tasks[pos.Row].ParentID != "":
			id = tasks[pos.Row].ParentID
		default:
			return
		}
	default:
		return
	}

	m.ui.Fold.Toggle(id)
	m.saveFoldState()
	m.rebuildPositions()
	m.ensureVisible()
}

func (m *model) foldAll() {
	var headIDs []string
	for _, b := range blocks(m.project.Tasks) {
		if b.titled() {
			headIDs = append(headIDs, b.head.ID)
		}
	}
	m.ui.Fold.FoldAll(headIDs)
	m.saveFoldState()
	m.rebuildPositions()
	m.ensureVisible()
}

func (m *model) unfoldAll() {
	m.ui.Fold.UnfoldAll()
	m.saveFoldState()
	m.rebuildPositions()
	m.ensureVisible()
}

func (m *model) toggleExpandDescriptions() {
	m.ui.Screen.ExpandDescriptions = !m.ui.Screen.ExpandDescriptions
	m.rebuildPositions()
	m.ensureVisible()
}

func (m *model) saveFoldState() {
	_ = m.deps.StateManager.SetFoldedCategories(m.project.ID, m.ui.Fold.FoldedIDs())
}

func loadFoldState(sm data.StateRepository, project domain.Project) FoldState {
	return NewFoldStateFrom(sm.GetFoldedCategories(project.ID))
}
