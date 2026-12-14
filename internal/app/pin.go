package app

import (
	"strconv"

	"github.com/ilyasturki/ordo/internal/app/modes"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/operations"
)

func (m *model) togglePin() {
	if !m.ui.Modes.CanPerformAction(modes.ActionMoveItem) {
		return
	}
	pos, ok := m.selectedPosition()
	if !ok {
		return
	}
	if pos.Kind == selection.FocusProject || pos.Row < 0 || m.project.Tasks[pos.Row].ParentID != "" {
		m.ui.Screen.StatusMsg = "Put the cursor on a top-level row to pin it"
		return
	}
	row := m.project.Tasks[pos.Row]
	m.recordHistory()
	out, err := operations.Apply(&m.project, operations.Op{Action: "row.pin", IDs: []string{row.ID}, Value: strconv.FormatBool(!row.Pinned)})
	if !m.applied(err) {
		return
	}
	m.rebuildPositions()
	m.selectItem(rowFocus(m.project.Tasks[m.rowIndex(row.ID)]), row.ID)
	m.ensureVisible()
	m.storeTaskUpdate()
	m.ui.Screen.StatusMsg = out.Msg
}
