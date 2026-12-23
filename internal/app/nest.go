package app

import (
	"github.com/ilyasturki/ordo/internal/app/modes"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

func (m *model) nestSelected(in bool) {
	if !m.ui.Modes.CanPerformAction(modes.ActionMoveItem) {
		return
	}
	pos, ok := m.selectedPosition()
	if !ok {
		return
	}
	switch pos.Kind {
	case selection.FocusTask, selection.FocusDescription:
		m.nestTasks([]string{pos.ID}, in)
	case selection.FocusSeparator:
		row := m.project.Tasks[pos.Row]
		// A separator nests nowhere, but `<` still takes it out of its top-level note.
		if !row.Nests() && (in || row.ParentID != "" && !m.underTopRow(row)) {
			m.ui.Screen.StatusMsg = "A separator doesn't nest"
			return
		}
		m.nestTasks([]string{row.ID}, in)
	}
}

func (m model) underTopRow(row domain.Task) bool {
	i := m.rowIndex(row.ParentID)
	return i >= 0 && m.project.Tasks[i].ParentID == ""
}

func (m *model) visualNest(in bool) {
	if ids := m.visualTaskIDs(); len(ids) > 0 {
		m.nestTasks(ids, in)
	}
}

func (m *model) nestOrCarrySelected(forward bool) {
	if m.boardOn() {
		m.carrySelected(dirOf(forward))
		return
	}
	m.nestSelected(forward)
}

func (m *model) visualNestOrCarry(forward bool) {
	if m.boardOn() {
		m.visualCarry(dirOf(forward))
		return
	}
	m.visualNest(forward)
}

func dirOf(forward bool) int {
	if forward {
		return 1
	}
	return -1
}

func (m *model) nestTasks(ids []string, in bool) {
	m.recordHistory()
	home := ""
	if at := m.rowIndex(ids[0]); at >= 0 {
		home = m.project.Tasks[domain.RootIndex(m.project.Tasks, at)].ID
	}
	var parentID string
	var err error
	if above := m.boardRowOverSeparator(ids); in && above != "" {
		parentID = above
		_, err = operations.MoveRows(&m.project, ids, "", len(m.project.Tasks), above)
	} else {
		parentID, err = operations.NestTasks(&m.project, ids, in, tuiView{m})
	}
	if !m.applied(err) {
		return
	}
	if in {
		m.revealChildrenOf(parentID)
	} else if parentID == "" {
		m.sayIfFarFromHome(ids[0], home)
	}
	m.rebuildPositions()
	m.ensureVisible()
	m.storeTaskUpdate()
}

// sayIfFarFromHome names the row an un-nested one landed under when pins kept it away from home,
// the top-level row it came out of.
func (m *model) sayIfFarFromHome(id, home string) {
	tasks := m.project.Tasks
	at := m.rowIndex(id)
	if at <= 0 || id == home {
		return
	}
	above := tasks[domain.RootIndex(tasks, at-1)]
	if above.ID == home {
		return
	}
	where := "the pinned ones"
	if above.Title != "" {
		where = "“" + above.Title + "”"
	}
	m.ui.Screen.StatusMsg = "Now below " + where + ": pinned ones stay first"
}

func (m *model) revealChildrenOf(parentID string) {
	if m.ui.Fold.IsFolded(parentID) {
		m.ui.Fold.Toggle(parentID)
		m.saveFoldState()
	}
}

// boardRowOverSeparator is the lone row the board draws right above the top-level run ids when
// only separators part them, "" otherwise.
func (m model) boardRowOverSeparator(ids []string) string {
	tasks := m.project.Tasks
	at := m.rowIndex(ids[0])
	if !m.boardOn() || at <= 0 || tasks[at].ParentID != "" || !topRule(tasks[at-1]) {
		return ""
	}
	for at--; at >= 0 && topRule(tasks[at]); at-- {
	}
	if at < 0 || tasks[at].ParentID != "" || headed(tasks, at) {
		return ""
	}
	return tasks[at].ID
}
