package app

import (
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
)

func loadFilterState(sm data.StateRepository, project domain.Project) FilterState {
	f := filterStateFrom(sm.GetFilter(project.ID))
	f.prune(project.Tasks)
	return f
}

func (m *model) saveFilter() {
	if m.deps.StateManager == nil || m.project.ID == "" {
		return
	}
	_ = m.deps.StateManager.SetFilter(m.project.ID, m.ui.Filter.saved())
}

func (m *model) toggleFilterOff() {
	if !m.ui.Filter.toggleOff() {
		m.ui.Screen.StatusMsg = "No filter to turn off: f sets one"
		return
	}
	m.saveFilter()
	m.rebuildPositions()
	m.ensureVisible()
	m.ui.Screen.StatusMsg = "Filter on"
	if m.ui.Filter.IsOff() {
		m.ui.Screen.StatusMsg = "Filter off, F turns it back on"
	}
}

func (m *model) onHiddenRow() bool {
	pos, ok := m.selectedPosition()
	return ok && hiddenRowKind(pos.Kind)
}

// hiddenRowKind is the line counting rows the filter hides, which no edit reaches.
func hiddenRowKind(kind selection.FocusKind) bool {
	return kind == selection.FocusHidden
}

// toggleHiddenTasks peeks at what the hidden row hides or ends the peek, reporting whether the cursor was on one.
func (m *model) toggleHiddenTasks() bool {
	pos, ok := m.selectedPosition()
	if !ok || !hiddenRowKind(pos.Kind) {
		return false
	}
	if m.ui.Filter.peeksRows(pos.ID) {
		m.hidePeek()
		return true
	}
	m.startPeek(pos, func() { m.ui.Filter.startPeek(pos.ID) })
	return true
}

// startPeek lands on the first row the peek brings up.
func (m *model) startPeek(pos selection.Position, start func()) {
	shown := make(map[string]bool)
	for _, p := range m.positions() {
		if p.Kind == selection.FocusTask || p.Kind == selection.FocusSeparator {
			shown[p.ID] = true
		}
	}
	start()
	m.rebuildPositions()
	end := domain.BlockEnd(m.project.Tasks, pos.Row)
	m.ui.Selection.SelectByPredicate(func(p selection.Position) bool {
		return (p.Kind == selection.FocusTask || p.Kind == selection.FocusSeparator) && p.Row > pos.Row && p.Row < end && !shown[p.ID]
	})
	m.ensureVisible()
	m.ui.Screen.StatusMsg = "Hidden again by esc, or on leaving the top-level note"
}

// hidePeek leaves the cursor where it is, or on the line the peek came from when its own row goes with it.
func (m *model) hidePeek() {
	from := itemRef{selection.FocusHidden, m.ui.Filter.peek}
	was, _ := m.selectedPosition()
	m.ui.Filter.endPeek()
	m.rebuildPositions()
	if now, ok := m.selectedPosition(); !ok || now.Kind != was.Kind || now.ID != was.ID {
		m.selectItem(from.kind, from.id)
	}
	m.ensureVisible()
	m.ui.Screen.StatusMsg = "Hidden by the filter again"
}

// releasePeek waits for normal mode, like releaseFilteredOut.
func (m *model) releasePeek() {
	if !m.ui.Modes.IsNormal() || m.ui.Filter.peek == "" || m.ui.Filter.peeks(m.cursorBlockID()) {
		return
	}
	m.ui.Filter.endPeek()
	m.rebuildPositions()
	m.ensureVisible()
}

// cursorBlockID is the ID of the top-level row the cursor is in, or on.
func (m *model) cursorBlockID() string {
	pos, ok := m.selectedPosition()
	if !ok || pos.Kind == selection.FocusProject || pos.Row < 0 || pos.Row >= len(m.project.Tasks) {
		return ""
	}
	return m.project.Tasks[domain.RootIndex(m.project.Tasks, pos.Row)].ID
}

// holdFilteredOut keeps each edited row the filter stops matching where it is, until the cursor leaves it.
func (m *model) holdFilteredOut(ids []string) {
	if !m.ui.Filter.HasActiveFilter() {
		return
	}
	shown := make(map[string]bool)
	for _, p := range m.positions() {
		if taggable(p.Kind) {
			shown[p.ID] = true
		}
	}
	held := false
	for _, id := range ids {
		row := m.rowIndex(id)
		if row < 0 || !shown[id] {
			continue
		}
		b := blockOf(m.project.Tasks, row)
		m.ui.Filter.unhold(id)
		if m.filterShows(b, b.index(row)) {
			continue
		}
		m.ui.Filter.hold(id)
		held = held || !m.ui.Filter.peeks(b.head.ID)
	}
	m.rebuildPositions()
	m.ensureVisible()
	if held && m.ui.Screen.StatusMsg == "" {
		m.ui.Screen.StatusMsg = "Hidden by the filter once you move off it"
	}
}

// filterShows is the row's verdict with no peek, ti its place in b's rows or -1 for b's head: a
// note's counts the rows under it.
func (m *model) filterShows(b block, ti int) bool {
	if ti < 0 {
		return headShown(b, &m.ui.Filter)
	}
	if b.rows[ti].IsTask() {
		return m.ui.Filter.TaskVisible(b, ti)
	}
	unpeeked := m.ui.Filter
	unpeeked.endPeek()
	return shownRows(b, &unpeeked, nil)[ti]
}

// releaseFilteredOut waits for normal mode: a visual range may still cover the held rows.
func (m *model) releaseFilteredOut() {
	if !m.ui.Modes.IsNormal() || !m.ui.Filter.holding() {
		return
	}
	if pos, ok := m.selectedPosition(); ok && m.ui.Filter.holds(pos.ID) {
		return
	}
	m.ui.Filter.releaseHeld()
	m.rebuildPositions()
	m.ensureVisible()
}
