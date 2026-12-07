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

// restoreSelection moves the cursor onto the row identified by (kind, catID,
// taskID), reporting whether it landed. A row addressed by task ID that no
// longer exists degrades to its category header rather than failing outright, so
// deleting a task leaves the cursor nearby instead of at the top of the list.
func (m *model) restoreSelection(kind selection.FocusKind, catID, taskID string) bool {
	switch kind {
	case selection.FocusProject:
		return m.selectItem(selection.FocusProject, "")
	case selection.FocusCategory, selection.FocusHidden:
		return catID != "" && m.selectItem(kind, catID)
	}
	return (taskID != "" && m.selectItem(kind, taskID)) ||
		(catID != "" && m.selectItem(selection.FocusCategory, catID))
}

// showSections shows a note whose section, from a separator to the next or the
// category's end, has a task the filter shows.
func showSections(cat domain.Category, shown []bool) {
	for start := 0; start < len(cat.Tasks); {
		end := start + 1
		for end < len(cat.Tasks) && !cat.Tasks[end].IsSeparator() {
			end++
		}
		visible := false
		for i := start; i < end; i++ {
			visible = visible || (cat.Tasks[i].IsTask() && shown[i])
		}
		for i := start; i < end; i++ {
			shown[i] = shown[i] || (visible && !cat.Tasks[i].IsTask())
		}
		start = end
	}
}

// filterRows is what the filter shows of the category, held rows included, before any peek or fold.
func filterRows(cat domain.Category, filter *FilterState) []bool {
	shown := make([]bool, len(cat.Tasks))
	section := ""
	for i, task := range cat.Tasks {
		if task.IsSeparator() {
			section = task.ID
		}
		shown[i] = filter == nil || filter.holds(task.ID) || filter.rowVisible(cat, task, section)
	}
	showSections(cat, shown)
	for i := 0; i < len(cat.Tasks); {
		end := domain.BlockEnd(cat.Tasks, i)
		for j := i + 1; j < end; j++ {
			shown[i] = shown[i] || shown[j]
		}
		i = end
	}
	return shown
}

func shownRows(cat domain.Category, filter *FilterState, fold *FoldState) []bool {
	shown := filterRows(cat, filter)
	if filter != nil && filter.peeks(cat.ID) {
		for i := range shown {
			shown[i] = true
		}
	}
	if fold != nil {
		for i := 0; i < len(cat.Tasks); {
			end := domain.BlockEnd(cat.Tasks, i)
			if fold.IsFolded(cat.Tasks[i].ID) {
				clear(shown[i+1 : end])
			}
			i = end
		}
	}
	return shown
}

// hiddenByFilter counts the tasks of the category the filter hides, the same during a peek.
func hiddenByFilter(cat domain.Category, filter *FilterState) int {
	if filter == nil || !filter.HasActiveFilter() {
		return 0
	}
	return countHidden(cat, filterRows(cat, filter), 0, len(cat.Tasks))
}

func countHidden(cat domain.Category, shown []bool, from, to int) int {
	n := 0
	for i := from; i < to; i++ {
		if !shown[i] && cat.Tasks[i].IsTask() {
			n++
		}
	}
	return n
}

// sectionHidden counts the tasks the filter hides in the section of the separator at sep.
func sectionHidden(cat domain.Category, filter *FilterState, sep int) int {
	if filter == nil || !filter.HasActiveFilter() {
		return 0
	}
	end := sep + 1
	for end < len(cat.Tasks) && !cat.Tasks[end].IsSeparator() {
		end++
	}
	return countHidden(cat, filterRows(cat, filter), sep+1, end)
}

// expandedTaskID's description row shows even while descriptions are hidden.
func rebuildPositions(categories []domain.Category, filter *FilterState, fold *FoldState, expandDescriptions bool, expandedTaskID string) []selection.Position {
	positions := make([]selection.Position, 0)
	positions = append(positions, selection.Position{
		Kind:          selection.FocusProject,
		CategoryIndex: -1,
		TaskIndex:     -1,
	})
	foldedParent := ""
	for cIndex, category := range categories {
		if category.ParentID == "" {
			foldedParent = ""
		} else if category.ParentID == foldedParent {
			continue
		}
		positions = append(positions, selection.Position{
			Kind:          selection.FocusCategory,
			CategoryIndex: cIndex,
			TaskIndex:     -1,
			ID:            category.ID,
		})
		if fold != nil && fold.IsFolded(category.ID) {
			if category.ParentID == "" {
				foldedParent = category.ID
			}
			continue
		}
		shown := shownRows(category, filter, fold)
		hidden := hiddenByFilter(category, filter)
		for tIndex, task := range category.Tasks {
			if !shown[tIndex] {
				continue
			}
			positions = append(positions, selection.Position{
				Kind:          rowFocus(task),
				CategoryIndex: cIndex,
				TaskIndex:     tIndex,
				ID:            task.ID,
			})
			if (expandDescriptions || task.ID == expandedTaskID) && task.Description != "" {
				positions = append(positions, selection.Position{
					Kind:          selection.FocusDescription,
					CategoryIndex: cIndex,
					TaskIndex:     tIndex,
					ID:            task.ID,
				})
			}
		}
		if hidden > 0 {
			positions = append(positions, selection.Position{
				Kind:          selection.FocusHidden,
				CategoryIndex: cIndex,
				TaskIndex:     -1,
				ID:            category.ID,
			})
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
		return m.project.Categories[pos.CategoryIndex].Tasks[pos.TaskIndex].IsNote()
	}
	return false
}

func (m *model) rebuildPositions() {
	m.ui.Filter.pruneCategories(m.project.Categories)
	prev, had := m.selectedPosition()
	positions := rebuildPositions(m.project.Categories, &m.ui.Filter, &m.ui.Fold, m.ui.Screen.ExpandDescriptions, m.ui.Screen.ExpandedTaskID)
	m.ui.Selection.SetPositions(positions)
	if had {
		m.selectItem(prev.Kind, prev.ID)
	}
	// Structure changed (filter, fold, add/delete, reload, undo/redo): the
	// memoized layout is stale.
	m.invalidateLayout()
}
