package app

import (
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

// startNextVersion adds the next version of the cursor's top-level note and opens its name in the editor.
func (m *model) startNextVersion() {
	pos, ok := m.selectedPosition()
	if !ok || pos.Kind == selection.FocusProject {
		m.ui.Screen.StatusMsg = "Put the cursor on a top-level note to add its next version"
		return
	}
	head := m.project.Tasks[domain.RootIndex(m.project.Tasks, pos.Row)]
	m.recordHistory()
	out, err := operations.Apply(&m.project, operations.Op{Action: "version.next", Cat: head.ID})
	if !m.applied(err) {
		return
	}
	row := m.rowIndex(out.Row)
	if row < 0 {
		return
	}
	created := m.project.Tasks[row]
	m.rebuildPositions()
	m.selectItem(selection.FocusSeparator, created.ID)
	m.ui.Modes.ToEdit()
	m.ui.Edit = newEditState(created.Title, true, created.ID, selection.FocusSeparator)
	m.ensureVisible()
}

// onVersion tells whether the cursor's top-level note holds a version gn can go from.
func (m model) onVersion() bool {
	pos, ok := m.selectedPosition()
	if !ok || pos.Kind == selection.FocusProject {
		return false
	}
	head := m.project.Tasks[domain.RootIndex(m.project.Tasks, pos.Row)]
	return head.IsNote() && domain.HasVersion(head.Title)
}
