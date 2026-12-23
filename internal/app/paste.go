package app

import (
	"errors"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/clipboard"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

func (m *model) pasteFromClipboard() tea.Cmd {
	if !m.ui.Clipboard.empty() && m.clipboardVouchedFor() {
		m.pasteInternal()
		return nil
	}
	// Only another app can have replaced our last write, and reaching one costs the terminal its focus.
	if w := m.ui.LastWrite; w.fresh && m.ui.FocusReported {
		return m.resolvePaste(clipboardLinesMsg{text: w.text})
	}
	return readClipboardLines()
}

func (m *model) resolvePaste(msg clipboardLinesMsg) tea.Cmd {
	if !m.ui.Modes.IsNormal() {
		return nil
	}
	// Bytes other than text are another app's copy, never ordo's own.
	notText := msg.image != nil || errors.Is(msg.err, clipboard.ErrNotText) || errors.Is(msg.err, clipboard.ErrTooLarge)
	retiresCopy := false
	if !m.ui.Clipboard.empty() {
		// An unreadable clipboard can't contradict the copy.
		if m.clipboardVouchedFor() || !notText && (msg.err != nil || strings.TrimSpace(msg.text) == "" ||
			sameClipboardText(msg.text, m.ui.Clipboard.Text)) {
			m.pasteInternal()
			return nil
		}
		retiresCopy = true
	}
	switch {
	case msg.image != nil:
		return m.attachImages([]pendingImage{clipboardImage(msg.image)}, retiresCopy)
	case msg.err != nil:
		m.ui.Screen.StatusMsg = clipboardReadFailure(msg.err)
		return nil
	case allImageFiles(msg.paths):
		return m.attachImages(imageFiles(msg.paths), retiresCopy)
	}
	return m.pasteTextOrImages(msg.text, retiresCopy)
}

func (m *model) clipboardVouchedFor() bool {
	return !m.ui.Clipboard.Written || m.ui.ClipboardWrites > 0
}

func sameClipboardText(a, b string) bool {
	normalize := func(s string) string {
		return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
	}
	return normalize(a) == normalize(b)
}

func (m *model) pasteInternal() {
	if len(m.ui.Clipboard.Tasks) > 0 {
		m.pasteTasks()
	}
}

// pasteSpot is where rows paste: index counts the rows of scope, the top-level row whose card
// takes them or "" for the top level, and parentID is the row among scope's they nest under.
type pasteSpot struct {
	scope    string
	lo       int
	index    int
	parentID string
}

func (m *model) pasteDestination() (pasteSpot, bool) {
	pos, found := m.selectedPosition()
	if !found {
		return pasteSpot{}, false
	}
	tasks := m.project.Tasks
	at, parentID := 0, ""
	switch pos.Kind {
	case selection.FocusProject:
	case selection.FocusHidden:
		if m.clipHoldsTopLevelNote() {
			at = domain.BlockEnd(tasks, pos.Row)
			break
		}
		at, parentID = domain.BlockEnd(tasks, pos.Row), pos.ID
	case selection.FocusTask, selection.FocusDescription, selection.FocusSeparator:
		if m.clipHoldsTopLevelNote() {
			at = domain.BlockEnd(tasks, domain.RootIndex(tasks, pos.Row))
		} else if row := tasks[pos.Row]; row.IsNote() && row.ParentID == "" {
			at, parentID = pos.Row+1, row.ID
		} else {
			at, parentID = domain.BlockEnd(tasks, pos.Row), row.ParentID
		}
	}
	return m.spotAt(at, parentID), true
}

// clipHoldsTopLevelNote is true when the clipboard leads with a top-level note, which lands among the top-level rows, after the card under the cursor.
func (m *model) clipHoldsTopLevelNote() bool {
	rows := m.ui.Clipboard.Tasks
	return len(rows) > 0 && rows[0].IsNote() && rows[0].ParentID == ""
}

// spotAt reads the place at index at of the rows, under parentID, as a spot in a card or the top level.
func (m *model) spotAt(at int, parentID string) pasteSpot {
	if parentID == "" {
		return pasteSpot{index: at}
	}
	pi := m.rowIndex(parentID)
	if pi < 0 {
		return pasteSpot{index: at}
	}
	root := domain.RootIndex(m.project.Tasks, pi)
	scope := m.project.Tasks[root].ID
	if parentID == scope {
		parentID = ""
	}
	return pasteSpot{scope: scope, lo: root + 1, index: at - root - 1, parentID: parentID}
}

// insertAt puts rows into the spot, nested as the spot says, and returns the index in the project's rows.
func (m *model) insertAt(spot pasteSpot, rows []domain.Task) int {
	hi := len(m.project.Tasks)
	if spot.scope != "" {
		hi = domain.BlockEnd(m.project.Tasks, spot.lo-1)
	}
	index := operations.SettleTasks(spot.scope, m.project.Tasks[spot.lo:hi], rows, spot.index, spot.parentID)
	m.uniqueNoteNames(rows)
	m.project.InsertRows(spot.lo+index, rows...)
	if spot.scope == "" {
		m.project.SettlePinned()
	} else {
		m.project.Tasks[spot.lo-1].UpdatedAt = domain.NowTimestamp()
	}
	return spot.lo + index
}

// uniqueNoteNames renames the top-level notes among rows that take a name another top-level note holds.
func (m *model) uniqueNoteNames(rows []domain.Task) {
	moving := idSet(rowIDsOf(rows))
	var taken []domain.Category
	for _, t := range m.project.Tasks {
		if t.IsNote() && t.ParentID == "" && !moving[t.ID] {
			taken = append(taken, domain.Category{Name: t.Title})
		}
	}
	for i := range rows {
		if rows[i].IsNote() && rows[i].ParentID == "" {
			rows[i].Title = domain.UniqueCategoryName(taken, rows[i].Title)
			taken = append(taken, domain.Category{Name: rows[i].Title})
		}
	}
}

func (m *model) pasteTasks() {
	spot, ok := m.pasteDestination()
	if !ok {
		m.ui.Screen.StatusMsg = "No place to paste into"
		return
	}
	if m.cutElsewhere() {
		m.pasteTasksAway(spot)
		return
	}
	clip := m.ui.Clipboard
	var rows []domain.Task
	if clip.IsCut {
		m.recordHistory()
		var err error
		rows, err = m.moveRows(clip.TaskIDs, spot.scope, spot.index, spot.parentID)
		if errors.Is(err, operations.ErrNoChange) {
			m.ui.Clipboard = ClipboardState{}
			err = errors.New("Nothing to move: the cut rows are gone")
		}
		if !m.applied(err) {
			return
		}
	} else {
		// Every ID is minted before the first insert, so a failure pastes nothing.
		rows = make([]domain.Task, len(clip.Tasks))
		fresh := make(map[string]string, len(clip.Tasks))
		for i, src := range clip.Tasks {
			id, err := domain.NewID()
			if err != nil {
				m.ui.Screen.StatusMsg = "Failed to create task ID"
				return
			}
			fresh[src.ID] = id
			rows[i] = src
			rows[i].ID = id
			rows[i].UpdatedAt = domain.NowTimestamp()
		}
		for i := range rows {
			if id, ok := fresh[rows[i].ParentID]; ok {
				rows[i].ParentID = id
			}
		}
		m.recordHistory()
		m.insertAt(spot, rows)
	}

	if clip.IsCut {
		// The move used the cut up; what x copied stays, as a copy of the moved rows.
		ids := make([]string, len(rows))
		for i, t := range rows {
			ids[i] = t.ID
		}
		m.ui.Clipboard = ClipboardState{Tasks: rows, TaskIDs: ids, Text: clip.Text, Written: clip.Written, Moved: true}
	}
	m.rebuildPositions()
	m.selectTaskLevelRow(rows[0].ID)
	m.ensureVisible()
	m.storeTaskUpdate()
	m.ui.Screen.StatusMsg = pastedRowsStatus(rows, clip.IsCut)
}

func (m *model) moveRows(ids []string, scope string, index int, parentID string) ([]domain.Task, error) {
	rows, err := operations.MoveRows(&m.project, ids, scope, index, parentID)
	if err != nil {
		return nil, err
	}
	if scope == "" {
		m.project.SettlePinned()
	}
	return rows, nil
}

func pastedRowsStatus(rows []domain.Task, moved bool) string {
	if len(rows) == 1 {
		if moved {
			return "Moved!"
		}
		return "Pasted!"
	}
	verb := "Pasted "
	if moved {
		verb = "Moved "
	}
	return verb + rowCount(len(rows))
}

func rowCount(n int) string {
	return fmt.Sprintf("%d %s", n, plural(n, "row", "rows"))
}
