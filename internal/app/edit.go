package app

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/ilyasturki/ordo/internal/app/modes"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

// editOrFocusDescription is the shift+enter handler. From a task or a note with a
// description, it jumps the selection to the description row. From one
// without, it opens the editor to create the description. From
// the description row itself it just opens the editor.
func (m *model) editOrFocusDescription() tea.Cmd {
	pos, ok := m.selectedPosition()
	if !ok {
		return nil
	}
	switch pos.Kind {
	case selection.FocusDescription:
		return m.startDescriptionInlineEdit(pos.CategoryIndex, pos.TaskIndex)
	case selection.FocusTask, selection.FocusSeparator:
		task := m.project.Categories()[pos.CategoryIndex].Tasks[pos.TaskIndex]
		if task.IsSeparator() {
			return nil
		}
		if task.Description == "" {
			return m.startDescriptionInlineEdit(pos.CategoryIndex, pos.TaskIndex)
		}
		if !m.ui.Screen.ExpandDescriptions {
			m.ui.Screen.ExpandDescriptions = true
			m.rebuildPositions()
		}
		taskID := task.ID
		m.ui.Selection.SelectByPredicate(func(p selection.Position) bool {
			if p.Kind != selection.FocusDescription || p.CategoryIndex != pos.CategoryIndex {
				return false
			}
			cat := m.project.Categories()[p.CategoryIndex]
			return p.TaskIndex >= 0 && p.TaskIndex < len(cat.Tasks) && cat.Tasks[p.TaskIndex].ID == taskID
		})
		m.ensureVisible()
		return nil
	}
	return nil
}

func (m *model) startEditing() {
	position, ok := m.selectedPosition()
	if !ok {
		return
	}
	defer m.ensureVisible()
	switch position.Kind {
	case selection.FocusProject:
		m.ui.Modes.ToEdit()
		m.ui.Edit = newEditState(m.project.Name, false, "", selection.FocusProject)
	case selection.FocusTask:
		task := m.project.Categories()[position.CategoryIndex].Tasks[position.TaskIndex]
		m.ui.Modes.ToEdit()
		m.ui.Edit = newEditState(task.Title, false, "", selection.FocusTask)
	case selection.FocusCategory:
		category := m.project.Categories()[position.CategoryIndex]
		m.ui.Modes.ToEdit()
		m.ui.Edit = newEditState(category.Name, false, "", selection.FocusCategory)
	case selection.FocusSeparator:
		sep := m.project.Categories()[position.CategoryIndex].Tasks[position.TaskIndex]
		m.ui.Modes.ToEdit()
		m.ui.Edit = newEditState(sep.Title, false, "", selection.FocusSeparator)
	}
}

func (m *model) startAddingTask() {
	if len(m.project.Categories()) == 0 {
		m.startAddingCategory()
		return
	}
	position, ok := m.selectedPosition()
	if !ok {
		return
	}
	catIndex := position.CategoryIndex
	if catIndex < 0 || catIndex >= len(m.project.Categories()) {
		return
	}
	newTask, err := domain.NewTask("")
	if err != nil {
		return
	}

	cat := &m.project.Categories()[catIndex]
	taskIndex := 0
	switch position.Kind {
	case selection.FocusTask, selection.FocusDescription, selection.FocusSeparator:
		taskIndex = domain.BlockEnd(cat.Tasks, position.TaskIndex)
		newTask.ParentID = cat.Tasks[position.TaskIndex].ParentID
	case selection.FocusHidden:
		taskIndex = len(cat.Tasks)
	}
	m.recordHistory()
	m.project.InsertTask(catIndex, taskIndex, newTask)
	m.holdNewRow(m.project.Categories()[catIndex], taskIndex)
	m.revealChildrenOf(cat.ID)

	m.rebuildPositions()
	m.selectItem(selection.FocusTask, newTask.ID)
	m.ui.Modes.ToEdit()
	m.ui.Edit = newEditState("", true, newTask.ID, selection.FocusTask)
	m.ensureVisible()
}

// startAddingSeparator inserts a bare (unlabeled) separator directly below the
// selection and lands on it. Unlike a task it opens no editor — Enter later
// edits its label.
func (m *model) startAddingSeparator() {
	sep, ok := m.insertLineRow(domain.KindSeparator)
	if !ok {
		return
	}
	m.storeTaskUpdate()
	m.rebuildPositions()
	m.selectItem(selection.FocusSeparator, sep.ID)
	m.ensureVisible()
}

// startAddingNote opens the editor on a new empty note; the note is dropped unless it gets text.
func (m *model) startAddingNote() {
	note, ok := m.insertLineRow(domain.KindNote)
	if !ok {
		return
	}
	m.rebuildPositions()
	m.selectItem(selection.FocusSeparator, note.ID)
	m.ui.Modes.ToEdit()
	m.ui.Edit = newEditState("", true, note.ID, selection.FocusSeparator)
	m.ensureVisible()
}

// insertLineRow puts an empty row of kind below the selection: a note beside it, a separator after its top-level block.
// startAddingHeading adds a note like - does, and once it is named, enter
// types the rows that go inside it.
func (m *model) startAddingHeading() {
	m.startAddingNote()
	if m.ui.Modes.IsEdit() && m.ui.Edit.isAdding {
		m.ui.Edit.fills = m.ui.Edit.newItemID
	}
}

func (m *model) rowAbove() string {
	pos, ok := m.selectedPosition()
	if !ok || pos.TaskIndex <= 0 {
		return ""
	}
	return m.project.Categories()[pos.CategoryIndex].Tasks[pos.TaskIndex-1].ID
}

func (m *model) startAddingInside(parentID string) {
	ci, pi, err := operations.LocateTask(&m.project, parentID)
	if err != nil {
		return
	}
	row, err := domain.NewTask("")
	if err != nil {
		return
	}
	row.ParentID = parentID
	cat := &m.project.Categories()[ci]
	at := domain.BlockEnd(cat.Tasks, pi)
	m.recordHistory()
	m.project.InsertTask(ci, at, row)
	m.holdNewRow(m.project.Categories()[ci], at)
	m.revealChildrenOf(cat.ID)
	m.rebuildPositions()
	m.selectItem(selection.FocusTask, row.ID)
	m.ui.Modes.ToEdit()
	m.ui.Edit = newEditState("", true, row.ID, selection.FocusTask)
	m.ui.Edit.fills = parentID
}

func (m *model) insertLineRow(kind string) (domain.Task, bool) {
	position, ok := m.selectedPosition()
	if !ok || hiddenRowKind(position.Kind) {
		return domain.Task{}, false
	}
	catIndex := position.CategoryIndex
	if catIndex < 0 || catIndex >= len(m.project.Categories()) {
		return domain.Task{}, false
	}
	row, err := domain.NewLine(kind, "")
	if err != nil {
		return domain.Task{}, false
	}
	cat := &m.project.Categories()[catIndex]
	taskIndex := 0
	switch position.Kind {
	case selection.FocusTask, selection.FocusSeparator, selection.FocusDescription:
		anchor := position.TaskIndex
		if kind == domain.KindSeparator {
			anchor = domain.RootIndex(cat.Tasks, anchor)
		}
		taskIndex, row.ParentID = domain.BlockEnd(cat.Tasks, anchor), cat.Tasks[anchor].ParentID
	}
	m.recordHistory()
	m.project.InsertTask(catIndex, taskIndex, row)
	m.holdNewRow(m.project.Categories()[catIndex], taskIndex)
	m.revealChildrenOf(cat.ID)
	return row, true
}

// holdNewRow keeps a new row the filter would hide in view until the cursor leaves it.
func (m *model) holdNewRow(cat domain.Category, ti int) {
	if m.ui.Filter.HasActiveFilter() && !filterRows(cat, &m.ui.Filter)[ti] {
		m.ui.Filter.hold(cat.Tasks[ti].ID)
	}
}

func (m *model) startAddingCategory() {
	position, ok := m.selectedPosition()
	if !ok {
		return
	}
	newCat, err := domain.NewCategory("")
	if err != nil {
		return
	}
	insertIndex := 0
	if ci := position.CategoryIndex; ci >= 0 && ci < len(m.project.Categories()) {
		insertIndex = ci + 1
	}
	m.recordHistory()
	m.project.InsertCategory(insertIndex, newCat)
	m.project.SettlePinned()
	m.rebuildPositions()
	m.selectItem(selection.FocusCategory, newCat.ID)
	m.ui.Modes.ToEdit()
	m.ui.Edit = newEditState("", true, newCat.ID, selection.FocusCategory)
	m.ensureVisible()
}

func (m *model) removeNewCategory() {
	if m.ui.Edit.newItemID == "" {
		return
	}
	catIndex := -1
	for i, cat := range m.project.Categories() {
		if cat.ID == m.ui.Edit.newItemID {
			catIndex = i
			break
		}
	}
	if catIndex < 0 {
		return
	}
	_ = m.project.RemoveCategory(catIndex)
	m.rebuildPositions()
	m.ensureVisible()
}

func (m *model) handleEditKey(msg tea.KeyPressMsg) tea.Cmd {
	defer m.ensureVisible()
	if m.ui.Edit.clash != "" {
		m.handleClashKey(msg.String())
		return nil
	}
	if m.ui.Edit.paths.key(msg.String(), &m.ui.Edit.input, &m.ui.Edit.input.edits) {
		m.ui.Edit.err = ""
		return nil
	}
	switch msg.String() {
	case "enter":
		fills, typed := m.ui.Edit.fills, strings.TrimSpace(m.ui.Edit.input.Value()) != ""
		above := m.rowAbove()
		m.finishEditing()
		switch {
		case fills == "" || m.ui.Modes.IsEdit():
		case typed:
			m.startAddingInside(fills)
		case above != "":
			m.selectRowOf(above)
		}
		return nil
	case "esc":
		m.leaveEditing()
		return nil
	case "shift+enter", "alt+enter":
		return m.splitTitleIntoDescription()
	case "up", "down":
		// Not forwarded: bubbles' textinput binds up/down to suggestion history.
		m.moveEditCursorRow(msg.String() == "down")
		return nil
	case "ctrl+v":
		return readClipboardForEditor(modes.ModeEdit)
	case "ctrl+g":
		return m.startFieldExternalEdit()
	}
	before := m.ui.Edit.input.Value()
	var cmd tea.Cmd
	m.ui.Edit.input, cmd = m.ui.Edit.input.Update(msg)
	sanitizeInput(&m.ui.Edit.input)
	if m.ui.Edit.input.Value() != before {
		m.ui.Edit.err = ""
	}
	return cmd
}

// moveEditCursorRow walks the caret one wrapped row, landing on the start or
// end of the buffer past either end.
func (m *model) moveEditCursorRow(down bool) {
	edit, ok := m.openEditRows()
	if !ok {
		return
	}
	target := edit.cursorRow - 1
	if down {
		target = edit.cursorRow + 1
	}
	if target < 0 {
		m.ui.Edit.input.SetCursor(0)
		return
	}
	value := m.ui.Edit.input.Value()
	if target >= len(edit.rows) {
		m.ui.Edit.input.SetCursor(utf8.RuneCountInString(value))
		return
	}
	row := edit.rows[target]
	runes := []rune(row.Text)
	offset := row.Start + len(string(runes[:min(edit.cursorCol, len(runes))]))
	m.ui.Edit.input.SetCursor(utf8.RuneCountInString(value[:min(offset, len(value))]))
}

func (m *model) finishEditing() {
	if !m.ui.Modes.IsEdit() {
		return
	}
	position, ok := m.selectedPosition()
	if !ok {
		m.cancelEditing()
		return
	}
	trimmed := strings.TrimSpace(m.ui.Edit.input.Value())
	// A separator label may legitimately be cleared back to bare, so it bypasses
	// the empty-title guard that cancels task/category edits; a note doesn't.
	if position.Kind == selection.FocusSeparator && (trimmed != "" || m.project.Categories()[position.CategoryIndex].Tasks[position.TaskIndex].IsSeparator()) {
		m.finishSeparatorEditing(position, trimmed)
		m.ui.Modes.ToNormal()
		m.ui.Edit.reset()
		return
	}
	if trimmed == "" {
		m.cancelEditing()
		return
	}
	switch position.Kind {
	case selection.FocusProject:
		if m.project.Name != trimmed {
			if err := m.renameProject(trimmed); errors.Is(err, data.ErrDuplicateProjectName) {
				m.ui.Edit.err = fmt.Sprintf("A project named %q already exists", trimmed)
				return
			} else if err != nil {
				m.ui.Screen.StatusMsg = fmt.Sprintf("Failed to save: %v", err)
			}
		}
	case selection.FocusTask:
		task := &m.project.Categories()[position.CategoryIndex].Tasks[position.TaskIndex]
		if task.Title != trimmed || m.ui.Edit.isAdding {
			if !m.ui.Edit.isAdding {
				m.recordHistory()
			}
			task.Title = trimmed
			task.UpdatedAt = domain.NowTimestamp()
			m.storeTaskUpdate()
		}
	case selection.FocusCategory:
		if !m.finishCategoryEditing(position, trimmed) {
			return
		}
	default:
		m.cancelEditing()
		return
	}
	m.ui.Modes.ToNormal()
	m.ui.Edit.reset()
}

func (m *model) leaveEditing() {
	if m.ui.Edit.err != "" {
		m.cancelEditing()
		return
	}
	m.finishEditing()
	if m.ui.Modes.IsEdit() && m.ui.Edit.clash == "" {
		m.ui.Screen.StatusMsg = "Not saved: esc again drops it"
	}
}

func (m *model) splitTitleIntoDescription() tea.Cmd {
	pos, ok := m.selectedPosition()
	if !ok || pos.Kind != selection.FocusTask || m.ui.Edit.itemType != selection.FocusTask {
		m.ui.Screen.StatusMsg = "Only a task has a description"
		return nil
	}
	runes := []rune(m.ui.Edit.input.Value())
	at := min(m.ui.Edit.input.Position(), len(runes))
	title, rest := string(runes[:at]), strings.TrimSpace(string(runes[at:]))
	if strings.TrimSpace(title) == "" {
		m.ui.Screen.StatusMsg = "Put the cursor where the title ends"
		return nil
	}
	id := m.project.Categories()[pos.CategoryIndex].Tasks[pos.TaskIndex].ID
	if rest == "" {
		m.finishEditing()
		if m.ui.Modes.IsEdit() {
			return nil
		}
	} else {
		adding := m.ui.Edit.isAdding
		if !adding {
			m.recordHistory()
		}
		if _, err := operations.SplitTitle(&m.project, id, title, rest); err != nil {
			if !adding {
				m.discardLastHistory()
			}
			m.ui.Screen.StatusMsg = fmt.Sprintf("Not moved: %v", err)
			return nil
		}
		m.storeTaskUpdate()
		m.ui.Modes.ToNormal()
		m.ui.Edit.reset()
		m.rebuildPositions()
	}
	m.selectTaskByID(id)
	ci, ti, err := operations.LocateTask(&m.project, id)
	if err != nil {
		return nil
	}
	cmd := m.startDescriptionInlineEdit(ci, ti)
	if ta := &m.ui.DescriptionEdit.textarea; rest != "" && strings.HasPrefix(ta.Value(), rest) {
		after := strings.TrimPrefix(ta.Value(), rest)
		ta.SetValue(after)
		ta.MoveToBegin()
		ta.InsertString(rest)
	}
	return cmd
}

// An edit the editor already refused (a taken name, a merge offer) is left behind, so a second ctrl+c quits.
func (m *model) commitEditToQuit() bool {
	if m.ui.Edit.err != "" || m.ui.Edit.clash != "" {
		return true
	}
	m.finishEditing()
	if m.ui.Modes.IsEdit() {
		m.ui.Screen.StatusMsg = "Not saved: ctrl+c again quits without it"
		return false
	}
	return true
}

func (m *model) finishSeparatorEditing(position selection.Position, label string) {
	sep := &m.project.Categories()[position.CategoryIndex].Tasks[position.TaskIndex]
	if m.ui.Edit.isAdding {
		sep.Title = label
		m.storeTaskUpdate()
		return
	}
	if sep.Title == label {
		return
	}
	m.recordHistory()
	sep.Title = label
	sep.UpdatedAt = domain.NowTimestamp()
	m.storeTaskUpdate()
}

// finishCategoryEditing applies the name and reports whether the editor can
// close. A name a sibling holds keeps the editor open with an error and opens
// the chooser of what to do about it.
func (m *model) finishCategoryEditing(position selection.Position, name string) bool {
	currentName := m.project.Categories()[position.CategoryIndex].Name
	if !m.ui.Edit.isAdding && currentName == name {
		return true
	}
	edited := m.project.Categories()[position.CategoryIndex]
	if i := domain.CategoryNameConflict(m.project.Categories(), name, position.CategoryIndex); i >= 0 {
		target := m.project.Categories()[i]
		m.ui.Edit.err = fmt.Sprintf("A category named %q already exists", target.Name)
		m.ui.Edit.clash, m.ui.Edit.clashPick = target.ID, 0
		return false
	}
	if !m.ui.Edit.isAdding {
		m.recordHistory()
	}
	if _, err := operations.RenameCategory(&m.project, edited.ID, name); err != nil {
		if m.ui.Edit.isAdding {
			m.removeNewCategory()
		}
		m.discardLastHistory()
		m.ui.Screen.StatusMsg = fmt.Sprintf("Rename failed: %v", err)
		return true
	}
	m.storeTaskUpdate()
	return true
}

// mergeEditedCategory accepts the merge offer: the edited category goes into
// the one whose name it took, as one undo step, and the editor closes. A new
// category was only ever a name, so it is dropped and the cursor moves to the
// existing one.
func (m *model) mergeEditedCategory() {
	srcIdx, dst, ok := m.mergeOffer()
	if !ok {
		m.cancelEditing()
		return
	}
	target := m.project.Categories()[dst]
	src := m.project.Categories()[srcIdx]
	if m.ui.Edit.isAdding {
		m.cancelEditing()
	} else {
		m.recordHistory()
		if err := m.project.MergeCategory(srcIdx, dst); err != nil {
			m.discardLastHistory()
			m.ui.Screen.StatusMsg = fmt.Sprintf("Merge failed: %v", err)
		} else {
			m.storeTaskUpdate()
			m.ui.Screen.StatusMsg = fmt.Sprintf("Merged %q into %q", src.Name, target.Name)
		}
		m.ui.Modes.ToNormal()
		m.ui.Edit.reset()
	}
	m.rebuildPositions()

	// Land on the separator that now heads the moved tasks, else the header.
	onTarget := func(p selection.Position) bool {
		return p.Kind != selection.FocusProject && m.project.Categories()[p.CategoryIndex].ID == target.ID
	}
	if len(src.Tasks) == 0 || !m.ui.Selection.SelectByPredicate(func(p selection.Position) bool {
		return onTarget(p) && p.Kind == selection.FocusSeparator && p.TaskIndex == len(target.Tasks)
	}) {
		m.ui.Selection.SelectByPredicate(func(p selection.Position) bool {
			return onTarget(p) && p.Kind == selection.FocusCategory
		})
	}
	m.ensureVisible()
}

// mergeOffer returns the edited category and the one the open merge offer
// would merge it into.
func (m model) mergeOffer() (src, dst int, ok bool) {
	pos, ok := m.selectedPosition()
	if !ok || pos.Kind != selection.FocusCategory {
		return 0, 0, false
	}
	dst, err := m.project.FindCategoryByID(m.ui.Edit.clash)
	if err != nil {
		return 0, 0, false
	}
	return pos.CategoryIndex, dst, true
}

// renameProject checks the name against every other project, then renames the
// in-memory project and saves it like any other edit, so unsaved edits survive.
func (m *model) renameProject(name string) error {
	if err := m.deps.Store.CheckProjectName(name, m.project.ID); err != nil {
		return err
	}
	m.recordHistory()
	m.project.Name = name
	m.project.UpdatedAt = domain.NowTimestamp()
	m.storeTaskUpdate()
	return nil
}

func (m *model) cancelEditing() {
	if m.ui.Edit.isAdding {
		switch m.ui.Edit.itemType {
		case selection.FocusTask, selection.FocusSeparator:
			m.removeNewTask()
		case selection.FocusCategory:
			m.removeNewCategory()
		}
		// startAddingTask/startAddingCategory pushed a history entry; the cancel
		// rolls back the addition, so drop that snapshot to avoid a no-op undo.
		m.discardLastHistory()
	}
	m.ui.Modes.ToNormal()
	m.ui.Edit.reset()
}

func (m model) forwardToInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.ui.Modes.IsDescriptionEdit() {
		var cmd tea.Cmd
		m.ui.DescriptionEdit.textarea, cmd = m.ui.DescriptionEdit.textarea.Update(msg)
		return m, cmd
	}
	if m.ui.Modes.IsEdit() {
		if m.ui.Edit.clash != "" {
			return m, nil
		}
		before := m.ui.Edit.input.Value()
		var cmd tea.Cmd
		m.ui.Edit.input, cmd = m.ui.Edit.input.Update(msg)
		sanitizeInput(&m.ui.Edit.input)
		if m.ui.Edit.input.Value() != before {
			m.ui.Edit.err = ""
		}
		m.ensureVisible()
		return m, cmd
	}
	if m.ui.Modes.IsSearch() {
		var cmd tea.Cmd
		m.ui.Search.input, cmd = m.ui.Search.input.Update(msg)
		sanitizeInput(&m.ui.Search.input)
		return m, cmd
	}
	if m.ui.Modes.IsCommandPrompt() {
		var cmd tea.Cmd
		m.ui.TaskCommand.input, cmd = m.ui.TaskCommand.input.Update(msg)
		sanitizeInput(&m.ui.TaskCommand.input)
		return m, cmd
	}
	if m.ui.Picker.isAdding || m.ui.Picker.grouping {
		var cmd tea.Cmd
		m.ui.Picker.input, cmd = m.ui.Picker.input.Update(msg)
		sanitizeInput(&m.ui.Picker.input)
		return m, cmd
	}
	return m, nil
}

func (m *model) removeNewTask() {
	if m.ui.Edit.newItemID == "" {
		return
	}
	for cIndex, cat := range m.project.Categories() {
		if tIndex := slices.IndexFunc(cat.Tasks, func(t domain.Task) bool { return t.ID == m.ui.Edit.newItemID }); tIndex >= 0 {
			_ = m.project.RemoveTask(cIndex, tIndex)
			break
		}
	}
	m.rebuildPositions()
	m.ensureVisible()
}

func (m *model) handlePaste(text string) tea.Cmd {
	flat := tea.PasteMsg{Content: flattenPaste(text)}
	var cmd tea.Cmd
	switch m.ui.Modes.Current() {
	case modes.ModeNormal:
		if m.onHiddenRow() {
			m.ui.Screen.StatusMsg = "Paste onto a task or a category"
			return nil
		}
		cmd = m.pasteTextOrImages(text, false)
	case modes.ModeEdit:
		m.pasteIntoEditor(text)
	case modes.ModeDescriptionEdit:
		if paths, ok := droppedImages(text); ok {
			return m.attachImagesInEditor(imageFiles(paths))
		}
		if m.linkSelectionTo(text) {
			return nil
		}
		m.ui.DescriptionEdit.textarea, cmd = m.ui.DescriptionEdit.textarea.Update(tea.PasteMsg{Content: text})
	case modes.ModeSearch:
		m.ui.Search.input, cmd = m.ui.Search.input.Update(flat)
		sanitizeInput(&m.ui.Search.input)
		m.previewSearch()
	case modes.ModeCommandPrompt:
		m.ui.TaskCommand.input, cmd = m.ui.TaskCommand.input.Update(flat)
		sanitizeInput(&m.ui.TaskCommand.input)
	case modes.ModeHelp:
		if !m.ui.Help.Filtering {
			cmd = m.startHelpFilter()
		}
		cmd = tea.Batch(cmd, m.updateHelpFilter(flat))
	case modes.ModeProjectPicker:
		switch {
		case m.ui.Picker.isAdding || m.ui.Picker.grouping:
			m.ui.Picker.input, cmd = m.ui.Picker.input.Update(flat)
			sanitizeInput(&m.ui.Picker.input)
		case m.ui.Picker.filtering:
			cmd = m.updatePickerFilter(flat)
		default:
			m.ui.Screen.StatusMsg = "Press / to filter, then paste"
		}
	case modes.ModeVisual:
		m.ui.Screen.StatusMsg = "Leave visual mode to paste"
	default:
		m.ui.Screen.StatusMsg = "Nothing here takes a paste"
	}
	return cmd
}

func (m *model) pasteIntoEditor(text string) {
	if m.ui.Edit.clash != "" {
		return
	}
	if m.ui.Edit.itemType == selection.FocusTask {
		if rows := parsePastedRows(text); pasteNeedsChooser(rows) {
			m.openPasteChooser(text, rows, false)
			return
		}
	}
	m.insertAtEditCaret(flattenPaste(text))
	m.ui.Edit.err = ""
	m.ensureVisible()
}
