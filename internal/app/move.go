package app

import (
	"slices"

	"github.com/ilyasturki/ordo/internal/app/modes"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

func (m *model) moveSelectedRow(dir int) {
	if !m.ui.Modes.CanPerformAction(modes.ActionMoveItem) {
		return
	}
	pos, ok := m.selectedPosition()
	if !ok {
		return
	}
	var reason string
	switch pos.Kind {
	case selection.FocusCategory:
		reason = m.shiftCategories(pos.CategoryIndex, domain.BlockEnd(m.project.Categories, pos.CategoryIndex), dir)
	case selection.FocusTask, selection.FocusSeparator, selection.FocusDescription:
		m.shiftTasks([]string{m.project.Categories[pos.CategoryIndex].Tasks[pos.TaskIndex].ID}, dir)
	default:
		return
	}
	if reason != "" {
		m.ui.Screen.StatusMsg = reason
	}
}

// shiftCategories expects categories[lo:hi] to be whole sibling blocks.
func (m *model) shiftCategories(lo, hi, dir int) string {
	ids := make([]string, 0, hi-lo)
	for _, c := range m.project.Categories[lo:hi] {
		ids = append(ids, c.ID)
	}
	m.recordHistory()
	if err := operations.ShiftCategories(&m.project, ids, dir); err != nil {
		m.discardLastHistory()
		return err.Error()
	}
	if ci, err := m.project.FindCategoryByID(ids[0]); err == nil {
		m.revealChildrenOf(m.project.Categories[ci].ParentID)
	}
	m.rebuildPositions()
	m.ensureVisible()
	m.storeTaskUpdate()
	return ""
}

type autoUnfold struct {
	ids []string
	dir int
}

// unfoldingView lets a run move into a folded category, noting each fold it passes.
type unfoldingView struct {
	tuiView
	opened *[]string
}

func (v unfoldingView) Folded(id string) bool {
	if v.tuiView.Folded(id) {
		*v.opened = append(*v.opened, id)
	}
	return false
}

func (m *model) shiftTasks(ids []string, dir int) {
	back := m.ui.Unfolded
	m.ui.Unfolded = nil
	m.recordHistory()
	moved := m.movedRows(ids)
	var opened []string
	if !m.applied(operations.ShiftTasks(&m.project, ids, dir, unfoldingView{tuiView{m}, &opened})) {
		return
	}
	entry := &m.ui.History.undo[len(m.ui.History.undo)-1]
	switch {
	case len(opened) > 0:
		entry.opened = opened
		m.ui.Fold.Set(opened, false)
		m.ui.Unfolded = &autoUnfold{ids: opened, dir: dir}
		m.saveFoldState()
	case back != nil && dir == -back.dir && !m.anyRowIn(ids, back.ids):
		entry.closed = back.ids
		m.ui.Fold.Set(back.ids, true)
		m.saveFoldState()
	}
	m.holdFilteredOut(rowIDsOf(moved))
	m.rebuildPositions()
	m.ensureVisible()
	m.storeTaskUpdate()
}

func (m *model) anyRowIn(rowIDs, categoryIDs []string) bool {
	for i := range m.project.Categories {
		cat := &m.project.Categories[i]
		if !slices.Contains(categoryIDs, cat.ID) {
			continue
		}
		for _, id := range rowIDs {
			if _, err := cat.FindTaskByID(id); err == nil {
				return true
			}
		}
	}
	return false
}
