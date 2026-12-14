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
	case selection.FocusCategory, selection.FocusHidden:
		id = pos.ID
	case selection.FocusTask, selection.FocusDescription, selection.FocusSeparator:
		cat := m.project.Categories()[pos.CategoryIndex]
		if cat.Tasks[pos.TaskIndex].IsSeparator() {
			return
		}
		id = cat.ID
		// A row folds itself when it holds rows, else the nearest row that holds it.
		if domain.HasChildren(cat.Tasks, pos.TaskIndex) {
			id = cat.Tasks[pos.TaskIndex].ID
		} else if parent := domain.ParentIndex(cat.Tasks, pos.TaskIndex); parent >= 0 {
			id = cat.Tasks[parent].ID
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
	categoryIDs := make([]string, len(m.project.Categories()))
	for i, cat := range m.project.Categories() {
		categoryIDs[i] = cat.ID
	}
	m.ui.Fold.FoldAll(categoryIDs)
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
