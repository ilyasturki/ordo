package app

import (
	"cmp"
	"slices"

	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/merge"
)

const historyLimit = 100

type historyEntry struct {
	project   domain.Project
	clipboard ClipboardState
	cursor    data.Cursor
	rebased   int // outside changes carried onto project, counted from the session's first
	// What the step from this entry to the state after it took out of another project's file.
	away *awayMove
	// opened and closed are the folds the step opened or closed, which undo turns back.
	opened, closed []string
}

type outsideChange struct{ mine, merged domain.Project }

type HistoryState struct {
	undo []historyEntry
	redo []historyEntry
	// pendingRedo stashes the redo stack as it stood just before the last
	// recordHistory(). If discardLastHistory() runs (the recorded mutation was
	// cancelled or a no-op), the redo stack is restored from here so the
	// cancelled action does not silently destroy redoable history.
	pendingRedo []historyEntry
	// changes waits to be carried onto each entry as it is popped; changes[0] is outside change number dropped.
	changes []outsideChange
	dropped int
}

func NewHistoryState() HistoryState {
	return HistoryState{}
}

func (h *HistoryState) CanUndo() bool { return len(h.undo) > 0 }
func (h *HistoryState) CanRedo() bool { return len(h.redo) > 0 }

func (h *HistoryState) UndoDepth() int { return len(h.undo) }
func (h *HistoryState) RedoDepth() int { return len(h.redo) }

func (h *HistoryState) markAway(a *awayMove) {
	if n := len(h.undo); n > 0 {
		h.undo[n-1].away = a
	}
}

func (h *HistoryState) Reset() {
	h.undo = nil
	h.redo = nil
	h.pendingRedo = nil
	h.changes = nil
	h.dropped = 0
}

func (h *HistoryState) seen() int { return h.dropped + len(h.changes) }

// rebase carries each step's difference from mine onto merged once undo or redo pops it, so undo never takes back what came from the file.
func (h *HistoryState) rebase(mine, merged domain.Project) {
	h.changes = append(h.changes, outsideChange{cloneProject(mine), cloneProject(merged)})
	h.trim()
}

func (h *HistoryState) carry(e *historyEntry) {
	for _, c := range h.changes[e.rebased-h.dropped:] {
		e.project = merge.Three(c.mine, e.project, c.merged).Project
	}
	e.rebased = h.seen()
}

func (h *HistoryState) each(fn func(e *historyEntry)) {
	for _, stack := range [][]historyEntry{h.undo, h.redo, h.pendingRedo} {
		for i := range stack {
			fn(&stack[i])
		}
	}
}

// trim forgets changes every entry went through; past historyLimit it carries the laggards through the oldest.
func (h *HistoryState) trim() {
	for {
		low := h.seen()
		h.each(func(e *historyEntry) { low = min(low, e.rebased) })
		if low > h.dropped {
			h.changes = slices.Clone(h.changes[low-h.dropped:])
			h.dropped = low
		}
		if len(h.changes) <= historyLimit {
			return
		}
		oldest := h.changes[0]
		h.each(func(e *historyEntry) {
			if e.rebased == h.dropped {
				e.project = merge.Three(oldest.mine, e.project, oldest.merged).Project
				e.rebased++
			}
		})
	}
}

func cloneProject(p domain.Project) domain.Project {
	out := p
	out.Categories = make([]domain.Category, len(p.Categories))
	for i, c := range p.Categories {
		nc := c
		nc.Tasks = make([]domain.Task, len(c.Tasks))
		copy(nc.Tasks, c.Tasks)
		out.Categories[i] = nc
	}
	return out
}

func cloneClipboard(c ClipboardState) ClipboardState {
	out := c
	if len(c.Tasks) > 0 {
		out.Tasks = make([]domain.Task, len(c.Tasks))
		copy(out.Tasks, c.Tasks)
	}
	if len(c.TaskIDs) > 0 {
		out.TaskIDs = make([]string, len(c.TaskIDs))
		copy(out.TaskIDs, c.TaskIDs)
	}
	if len(c.Categories) > 0 {
		out.Categories = make([]domain.Category, len(c.Categories))
		for i, cat := range c.Categories {
			nc := cat
			if len(cat.Tasks) > 0 {
				nc.Tasks = make([]domain.Task, len(cat.Tasks))
				copy(nc.Tasks, cat.Tasks)
			}
			out.Categories[i] = nc
		}
	}
	if len(c.CategoryIDs) > 0 {
		out.CategoryIDs = make([]string, len(c.CategoryIDs))
		copy(out.CategoryIDs, c.CategoryIDs)
	}
	return out
}

func (m *model) snapshotEntry() historyEntry {
	cursor, _ := m.currentCursor()
	return historyEntry{
		project:   cloneProject(m.project),
		clipboard: cloneClipboard(m.ui.Clipboard),
		cursor:    cursor,
		rebased:   m.ui.History.seen(),
	}
}

// recordHistory captures the current state on the undo stack and clears redo.
// Call BEFORE any project mutation. The cleared redo stack is stashed in
// pendingRedo so that discardLastHistory() can restore it if the mutation
// turns out to be cancelled.
func (m *model) recordHistory() {
	entry := m.snapshotEntry()
	if len(m.ui.History.undo) >= historyLimit {
		drop := len(m.ui.History.undo) - historyLimit + 1
		// Copy into a fresh slice so the dropped entries (each holding a
		// cloned project) are not pinned in the original backing array.
		trimmed := make([]historyEntry, historyLimit-1, historyLimit)
		copy(trimmed, m.ui.History.undo[drop:])
		m.ui.History.undo = trimmed
	}
	m.ui.History.undo = append(m.ui.History.undo, entry)
	m.ui.History.pendingRedo = m.ui.History.redo
	m.ui.History.redo = nil
}

// discardLastHistory removes the most-recently recorded undo entry AND
// restores the redo stack that recordHistory wiped. Used when a recorded
// mutation was cancelled or turned out to be a no-op — without the redo
// restore the cancel would silently destroy redoable history.
func (m *model) discardLastHistory() {
	if n := len(m.ui.History.undo); n > 0 {
		m.ui.History.undo = m.ui.History.undo[:n-1]
	}
	m.ui.History.redo = m.ui.History.pendingRedo
	m.ui.History.pendingRedo = nil
}

func (m *model) undo() {
	if !m.ui.History.CanUndo() {
		m.ui.Screen.StatusMsg = "Nothing to undo"
		return
	}
	n := len(m.ui.History.undo) - 1
	entry := m.ui.History.undo[n]
	if entry.away != nil && !m.runAway(entry.away, entry.away.restore) {
		return
	}
	current := m.snapshotEntry()
	current.away = entry.away
	m.ui.History.undo = m.ui.History.undo[:n]
	current.opened, current.closed = entry.opened, entry.closed
	m.ui.History.redo = append(m.ui.History.redo, current)
	m.ui.History.pendingRedo = nil
	m.ui.History.carry(&entry)
	m.ui.History.trim()
	m.turnFolds(entry.closed, entry.opened)
	m.applyHistoryEntry(entry)
	// storeTaskUpdate may have set "Save failed: …"; keep that user-visible
	// instead of overwriting it with the optimistic "Undid change" message.
	if m.ui.Screen.StatusMsg == "" {
		m.ui.Screen.StatusMsg = "Undid change"
		if entry.away != nil {
			m.ui.Screen.StatusMsg = cmp.Or(entry.away.undid, "Undid change: back in "+entry.away.name)
		}
	}
}

func (m *model) redo() {
	if !m.ui.History.CanRedo() {
		m.ui.Screen.StatusMsg = "Nothing to redo"
		return
	}
	n := len(m.ui.History.redo) - 1
	entry := m.ui.History.redo[n]
	if entry.away != nil && !m.runAway(entry.away, entry.away.take) {
		return
	}
	current := m.snapshotEntry()
	current.away = entry.away
	m.ui.History.redo = m.ui.History.redo[:n]
	current.opened, current.closed = entry.opened, entry.closed
	m.ui.History.undo = append(m.ui.History.undo, current)
	m.ui.History.pendingRedo = nil
	m.ui.History.carry(&entry)
	m.ui.History.trim()
	m.turnFolds(entry.opened, entry.closed)
	m.applyHistoryEntry(entry)
	if m.ui.Screen.StatusMsg == "" {
		m.ui.Screen.StatusMsg = "Redid change"
	}
}

func (m *model) applyHistoryEntry(e historyEntry) {
	m.project = cloneProject(e.project)
	m.ui.Clipboard = cloneClipboard(e.clipboard)
	m.ui.Filter.releaseHeld()
	m.ui.Filter.endPeek()
	m.rebuildPositions()
	if !e.cursor.IsZero() && !m.restoreCursor(e.cursor) {
		m.ui.Selection.SetSelected(findFirstTaskIndex(m.ui.Selection.Positions()))
	}
	m.ensureVisible()
	m.storeTaskUpdate()
}

func (m *model) turnFolds(open, close []string) {
	m.ui.Unfolded = nil
	if len(open) == 0 && len(close) == 0 {
		return
	}
	m.ui.Fold.Set(open, false)
	m.ui.Fold.Set(close, true)
	m.saveFoldState()
}
