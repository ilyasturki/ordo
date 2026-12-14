package app

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/ilyasturki/ordo/internal/app/modes"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

func (m *model) deleteSelected() {
	if !m.ui.Modes.CanPerformAction(modes.ActionDeleteItem) {
		return
	}
	pos, ok := m.selectedPosition()
	if !ok || pos.Kind == selection.FocusProject || hiddenRowKind(pos.Kind) {
		return
	}
	if pos.Kind == selection.FocusDescription {
		m.clearDescription(pos)
		return
	}
	// A separator or a note holding no rows deletes without a confirm dialog: undo covers it.
	if pos.Kind == selection.FocusSeparator && m.deletedChildren(pos) == 0 {
		m.deleteTask(pos, false)
		return
	}
	m.ui.ConfirmDelete = ConfirmDeleteState{Kind: ConfirmDeleteSelection}
	m.ui.Modes.ToConfirmDelete()
}

func (m *model) clearDescription(pos selection.Position) {
	if pos.CategoryIndex < 0 || pos.CategoryIndex >= len(m.project.Categories()) {
		return
	}
	cat := &m.project.Categories()[pos.CategoryIndex]
	if pos.TaskIndex < 0 || pos.TaskIndex >= len(cat.Tasks) {
		return
	}
	task := &cat.Tasks[pos.TaskIndex]
	if task.Description == "" {
		return
	}
	m.recordHistory()
	task.Description = ""
	task.UpdatedAt = domain.NowTimestamp()
	m.storeTaskUpdate()
	m.rebuildPositions()
	m.ensureVisible()
	m.ui.Screen.StatusMsg = "Description cleared"
}

func (m *model) confirmDeleteAction() {
	m.confirmDelete(false)
}

func (m *model) confirmDeleteKeepingChildren() {
	m.confirmDelete(true)
}

func (m *model) confirmDelete(keepChildren bool) {
	m.ui.ConfirmDelete.reset()
	m.ui.Modes.ToNormal()
	position, ok := m.selectedPosition()
	if !ok {
		return
	}
	switch position.Kind {
	case selection.FocusTask, selection.FocusSeparator:
		m.deleteTask(position, keepChildren)
	case selection.FocusCategory:
		m.deleteCategory(position)
	}
}

func (m model) deletedChildren(pos selection.Position) int {
	if pos.Kind != selection.FocusTask && pos.Kind != selection.FocusSeparator {
		return 0
	}
	return domain.DescendantCount(m.project.Categories()[pos.CategoryIndex].Tasks, pos.TaskIndex)
}

func (m *model) deleteTask(position selection.Position, keepChildren bool) {
	id := m.project.Categories()[position.CategoryIndex].Tasks[position.TaskIndex].ID
	// Snapshot BEFORE stashing the task in the clipboard, so that undo
	// restores both the project (task back) AND the clipboard (back to its
	// pre-delete contents). Otherwise `d`→`u`→`p` would paste a duplicate of
	// the just-restored task.
	m.recordHistory()
	removed, err := operations.DeleteTasks(&m.project, []string{id}, keepChildren)
	if !m.applied(err) {
		return
	}
	ids := make([]string, len(removed))
	for i, t := range removed {
		ids[i] = t.ID
	}
	m.ui.Clipboard = ClipboardState{Tasks: removed, TaskIDs: ids}
	m.ui.TagCopiedLast = false
	m.rebuildAndClamp()
	m.storeTaskUpdate()
}

func (m *model) deleteCategory(position selection.Position) {
	m.recordHistory()
	m.project.RemoveCategory(position.CategoryIndex)
	m.rebuildAndClamp()
	m.storeTaskUpdate()
}

func (m *model) rebuildAndClamp() {
	m.rebuildPositions()
	m.ensureVisible()
}

func (m *model) toggleSelectedTask() {
	if m.toggleHiddenTasks() {
		return
	}
	m.cycleSelectedTask(false)
}

func (m *model) toggleSelectedTaskReverse() {
	m.cycleSelectedTask(true)
}

func (m *model) cycleSelectedTask(reverse bool) {
	if !m.ui.Modes.CanPerformAction(modes.ActionToggleTask) {
		return
	}
	position, ok := m.selectedPosition()
	if !ok || position.Kind != selection.FocusTask {
		return
	}
	id := m.project.Categories()[position.CategoryIndex].Tasks[position.TaskIndex].ID
	m.recordHistory()
	if _, _, err := operations.CycleStatus(&m.project, []string{id}, reverse); m.applied(err) {
		m.storeTaskUpdate()
		m.holdFilteredOut([]string{id})
	}
}

func (m *model) increasePriority() {
	if !m.ui.Modes.CanPerformAction(modes.ActionChangePriority) {
		return
	}
	position, ok := m.selectedPosition()
	if !ok || position.Kind != selection.FocusTask {
		return
	}
	id := m.project.Categories()[position.CategoryIndex].Tasks[position.TaskIndex].ID
	m.recordHistory()
	if m.applied(operations.StepPriority(&m.project, id, true)) {
		m.storeTaskUpdate()
		m.holdFilteredOut([]string{id})
	}
}

func (m *model) decreasePriority() {
	if !m.ui.Modes.CanPerformAction(modes.ActionChangePriority) {
		return
	}
	position, ok := m.selectedPosition()
	if !ok || position.Kind != selection.FocusTask {
		return
	}
	id := m.project.Categories()[position.CategoryIndex].Tasks[position.TaskIndex].ID
	m.recordHistory()
	if m.applied(operations.StepPriority(&m.project, id, false)) {
		m.storeTaskUpdate()
		m.holdFilteredOut([]string{id})
	}
}

func reverseErr(p *domain.Project) error {
	_, err := operations.Apply(p, operations.ReverseOp(p))
	return err
}

func (m *model) reverseCategories() {
	if !m.ui.Modes.CanPerformAction(modes.ActionMoveItem) {
		return
	}
	if len(m.project.Categories()) < 2 {
		return
	}
	m.recordHistory()
	if !m.applied(reverseErr(&m.project)) {
		return
	}
	m.rebuildPositions()
	m.ensureVisible()
	m.storeTaskUpdate()
}

func (m *model) cutSelectedTask() tea.Cmd {
	if !m.ui.Modes.CanPerformAction(modes.ActionDeleteItem) {
		return nil
	}
	position, ok := m.selectedPosition()
	if !ok || position.Kind != selection.FocusTask && position.Kind != selection.FocusSeparator {
		m.ui.Screen.StatusMsg = "Can only cut tasks, separators and notes"
		return nil
	}

	task := m.project.Categories()[position.CategoryIndex].Tasks[position.TaskIndex]
	text := m.copyTextForPosition(position)
	tasks, ids := m.taskBlock(position)
	m.ui.Clipboard = ClipboardState{Tasks: tasks, TaskIDs: ids, IsCut: true, Text: text, Written: true, Source: m.project.ID, SourceName: m.project.Name}
	m.ui.TagCopiedLast = false

	what := truncateText(task.Title, 30)
	switch {
	case task.IsNote():
		what = fmt.Sprintf("note %q", what)
	case task.IsSeparator():
		what = "separator"
		if label := strings.TrimSpace(task.Title); label != "" {
			what = fmt.Sprintf("separator %q", truncateText(label, 30))
		}
	}
	status := "Cut: " + what + ", p moves it here, esc cancels"
	if n := len(tasks) - 1; n > 0 {
		status = fmt.Sprintf("Cut: %s and the %d row%s under it, p moves them here, esc cancels", what, n, plural(n, "", "s"))
	}
	m.ui.Screen.StatusMsg = status
	return m.writeClipboard(clipboardResultMsg{text: text, status: status})
}

func (m *model) taskBlock(pos selection.Position) ([]domain.Task, []string) {
	cat := m.project.Categories()[pos.CategoryIndex]
	tasks := slices.Clone(cat.Tasks[pos.TaskIndex:domain.BlockEnd(cat.Tasks, pos.TaskIndex)])
	ids := make([]string, len(tasks))
	for i, t := range tasks {
		ids[i] = t.ID
	}
	return tasks, ids
}

func (m *model) removeTaskByID(id string) {
	for catIdx, cat := range m.project.Categories() {
		if taskIdx := slices.IndexFunc(cat.Tasks, func(t domain.Task) bool { return t.ID == id }); taskIdx >= 0 {
			_ = m.project.RemoveTask(catIdx, taskIdx)
			return
		}
	}
}

func (m *model) findTaskByID(id string) (int, int) {
	for catIdx := range m.project.Categories() {
		for taskIdx, task := range m.project.Categories()[catIdx].Tasks {
			if task.ID == id {
				return catIdx, taskIdx
			}
		}
	}
	return -1, -1
}

// selectTaskByID moves the cursor onto the visible task row with the given ID.
// Reports whether a match was found. Call after rebuildPositions to keep the
// cursor on a task whose position may have shifted.
func (m *model) selectTaskByID(id string) bool {
	return m.ui.Selection.SelectByPredicate(func(p selection.Position) bool {
		if p.Kind != selection.FocusTask {
			return false
		}
		return m.project.Categories()[p.CategoryIndex].Tasks[p.TaskIndex].ID == id
	})
}

func (m *model) focusTask(selector string) error {
	catIdx, taskIdx, err := m.project.FindTask(selector)
	if err != nil {
		return fmt.Errorf("task %q not found in project %q", selector, m.project.Name)
	}
	m.landOnRow(selection.Position{Kind: selection.FocusTask, CategoryIndex: catIdx, TaskIndex: taskIdx,
		ID: m.project.Categories()[catIdx].Tasks[taskIdx].ID})
	return nil
}
