package app

import (
	"errors"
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
	switch pos.Kind {
	case selection.FocusTask, selection.FocusSeparator, selection.FocusDescription:
		m.shiftTasks([]string{pos.ID}, dir)
	}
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

// columnView keeps a row on the board inside its column: a neighbouring category reads as closed to it.
type columnView struct {
	operations.View
	left *bool
}

func (v columnView) Folded(string) bool {
	*v.left = true
	return true
}

func (m *model) shiftTasks(ids []string, dir int) {
	back := m.ui.Unfolded
	m.ui.Unfolded = nil
	m.recordHistory()
	moved := m.movedRows(ids)
	var opened []string
	var view operations.View = unfoldingView{tuiView{m}, &opened}
	left := false
	if m.boardOn() {
		view = columnView{view, &left}
	}
	var err error
	if m.boardOn() && slices.ContainsFunc(moved, func(t domain.Task) bool { return t.ParentID == "" }) {
		err = operations.ShiftOverSeparators(&m.project, ids, dir)
	} else {
		err = operations.ShiftTasks(&m.project, ids, dir, view)
	}
	if err != nil && m.boardOn() && (left || err.Error() == operations.EdgeRefusal(dir, false).Error() ||
		err.Error() == operations.NoNoteRefusal(dir).Error()) {
		err = errors.New(map[bool]string{true: "Already at the bottom of the column", false: "Already at the top of the column"}[dir > 0])
	}
	if !m.applied(err) {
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
	tasks := m.project.Tasks
	for _, cid := range categoryIDs {
		ci := m.rowIndex(cid)
		if ci < 0 {
			continue
		}
		for _, t := range domain.Subtree(tasks, ci) {
			if slices.Contains(rowIDs, t.ID) {
				return true
			}
		}
	}
	return false
}
