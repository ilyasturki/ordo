package app

import (
	"errors"
	"strings"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
)

func (m *model) storeTaskUpdate() {
	// Content changed: the memoized layout no longer matches the project.
	m.invalidateLayout()
	if m.deps.Saver != nil {
		// Snapshot + hand off to the background writer; the fsync happens off the
		// event loop so the keystroke returns immediately. Errors surface later
		// via the Results subscription (see listenSaveErrors).
		m.deps.Saver.Enqueue(m.project)
		m.checkSaves()
		return
	}
	// No async saver (tests, or a store wired without one): save synchronously
	// so persistence still happens.
	if m.deps.Store == nil {
		return
	}
	if err := m.deps.Store.SaveProjectLocked(m.project); err != nil {
		m.ui.Screen.StatusMsg = saveFailedMessage(err)
	}
	m.checkSaves()
}

func saveFailedMessage(err error) string {
	if errors.Is(err, data.ErrStaleProject) {
		return "Changed on disk: merging your edits"
	}
	return "Save failed: " + err.Error()
}

// invalidateLayout drops the memoized layout so the next render/scroll rebuilds
// it. Call after any change that alters what rows exist or how tall they are.
func (m *model) invalidateLayout() {
	m.ui.layout.layout = nil
}

func (m *model) reloadProject() {
	if m.deps.Store == nil {
		return
	}
	m.ui.Filter.releaseHeld()
	m.ui.Filter.endPeek()
	if status := m.takeOutside(); status != "" {
		m.ui.Screen.StatusMsg = strings.Replace(status, "Changed on disk: reloaded", "Reloaded from disk", 1)
	}
}

// showProject opens a copy from outside, with the cursor on its row while that row exists.
func (m *model) showProject(project domain.Project) {
	prev, hadSel := m.currentCursor()
	m.project = project
	m.checkSaves()
	// A view that landed before this copy lost category IDs in memory: the file still has them.
	m.readView()
	m.rebuildPositions()

	if hadSel && !m.restoreCursor(prev) {
		idx := findFirstTaskIndex(m.ui.Selection.Positions())
		m.ui.Selection.SetSelected(idx)
	}

	m.ensureVisible()
}

// restoreSelection moves the cursor onto the row of kind with ID id, reporting whether it landed.
func (m *model) restoreSelection(kind selection.FocusKind, id string) bool {
	if kind == selection.FocusProject {
		return m.selectItem(selection.FocusProject, "")
	}
	return id != "" && m.selectItem(kind, id)
}

// filterRows is what the filter shows of the rows under b's head, held rows included, before any peek or fold.
func filterRows(b block, filter *FilterState) []bool {
	shown := make([]bool, len(b.rows))
	section := ""
	for i, task := range b.rows {
		if task.IsSeparator() {
			section = task.ID
		}
		shown[i] = filter == nil || filter.holds(task.ID) || filter.rowVisible(b, task, section)
	}
	domain.ShowAncestors(b.rows, shown)
	return shown
}

func shownRows(b block, filter *FilterState, fold *FoldState) []bool {
	shown := filterRows(b, filter)
	if filter != nil && filter.peeks(b.head.ID) {
		for i := range shown {
			shown[i] = true
		}
	}
	if fold != nil {
		for i := 0; i < len(b.rows); i++ {
			if end := domain.BlockEnd(b.rows, i); end > i+1 && fold.IsFolded(b.rows[i].ID) {
				clear(shown[i+1 : end])
				i = end - 1
			}
		}
	}
	return shown
}

// hiddenByFilter counts the tasks under b's head the filter hides, the same during a peek.
func hiddenByFilter(b block, filter *FilterState) int {
	if filter == nil || !filter.HasActiveFilter() {
		return 0
	}
	return countHidden(b, filterRows(b, filter), 0, len(b.rows))
}

func countHidden(b block, shown []bool, from, to int) int {
	n := 0
	for i := from; i < to; i++ {
		if !shown[i] && b.rows[i].IsTask() {
			n++
		}
	}
	return n
}

// sectionHidden counts the tasks the filter hides in the section of the separator at sep.
func sectionHidden(b block, filter *FilterState, sep int) int {
	if filter == nil || !filter.HasActiveFilter() {
		return 0
	}
	end := sep + 1
	for end < len(b.rows) && !b.rows[end].IsSeparator() {
		end++
	}
	return countHidden(b, filterRows(b, filter), sep+1, end)
}

// headShown is whether a loose top-level row shows, which the filter judges like any task; a titled block's head always shows.
func headShown(b block, filter *FilterState) bool {
	return b.titled() || filter == nil || filter.holds(b.head.ID) || filter.headVisible(b)
}

// expandedTaskID's description row shows even while descriptions are hidden.
func rebuildPositions(tasks []domain.Task, filter *FilterState, fold *FoldState, expandDescriptions bool, expandedTaskID string) []selection.Position {
	positions := make([]selection.Position, 0, len(tasks)+1)
	positions = append(positions, selection.Position{Kind: selection.FocusProject, Row: -1})
	for _, b := range blocks(tasks) {
		if !headShown(b, filter) {
			continue
		}
		positions = append(positions, selection.Position{Kind: rowFocus(b.head), Row: b.at, ID: b.head.ID})
		if (expandDescriptions || b.head.ID == expandedTaskID) && b.head.Description != "" {
			positions = append(positions, selection.Position{Kind: selection.FocusDescription, Row: b.at, ID: b.head.ID})
		}
		if !b.titled() || fold != nil && fold.IsFolded(b.head.ID) {
			continue
		}
		shown := shownRows(b, filter, fold)
		for i, task := range b.rows {
			if !shown[i] {
				continue
			}
			row := b.at + 1 + i
			positions = append(positions, selection.Position{Kind: rowFocus(task), Row: row, ID: task.ID})
			if (expandDescriptions || task.ID == expandedTaskID) && task.Description != "" {
				positions = append(positions, selection.Position{Kind: selection.FocusDescription, Row: row, ID: task.ID})
			}
		}
		if hiddenByFilter(b, filter) > 0 {
			positions = append(positions, selection.Position{Kind: selection.FocusHidden, Row: b.at, ID: b.head.ID})
		}
	}
	return positions
}

// rowFocus is the kind of t's own row: a separator and a note draw as line rows.
func rowFocus(t domain.Task) selection.FocusKind {
	if t.IsTask() {
		return selection.FocusTask
	}
	return selection.FocusSeparator
}

// holdsDescription reports whether pos is a task's or a note's row, or its description row.
func (m *model) holdsDescription(pos selection.Position) bool {
	switch pos.Kind {
	case selection.FocusTask, selection.FocusDescription:
		return true
	case selection.FocusSeparator:
		return m.project.Tasks[pos.Row].IsNote()
	}
	return false
}

func (m *model) rebuildPositions() {
	m.ui.Filter.prune(m.project.Tasks)
	prev, had := m.selectedPosition()
	positions := rebuildPositions(m.project.Tasks, &m.ui.Filter, &m.ui.Fold, m.ui.Screen.ExpandDescriptions, m.ui.Screen.ExpandedTaskID)
	m.ui.Selection.SetPositions(positions)
	if had {
		m.selectItem(prev.Kind, prev.ID)
	}
	// Structure changed (filter, fold, add/delete, reload, undo/redo): the
	// memoized layout is stale.
	m.invalidateLayout()
}
