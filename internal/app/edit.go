package app

import (
	"errors"
	"fmt"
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
		return m.startDescriptionInlineEdit(pos.Row)
	case selection.FocusTask, selection.FocusSeparator:
		task := m.project.Tasks[pos.Row]
		if task.IsSeparator() {
			return nil
		}
		if task.Description == "" {
			return m.startDescriptionInlineEdit(pos.Row)
		}
		if !m.ui.Screen.ExpandDescriptions {
			m.ui.Screen.ExpandDescriptions = true
			m.rebuildPositions()
		}
		m.ui.Selection.SelectByPredicate(func(p selection.Position) bool {
			return p.Kind == selection.FocusDescription && p.ID == task.ID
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
	case selection.FocusTask, selection.FocusSeparator:
		row := m.project.Tasks[position.Row]
		m.ui.Modes.ToEdit()
		m.ui.Edit = newEditState(row.Title, false, "", position.Kind)
	}
}

// startAddingTask puts a task after the focused row at its level; on a note heading a card
// it opens the card with it, and on the project row it starts a top-level one.
func (m *model) startAddingTask() {
	position, ok := m.selectedPosition()
	if !ok {
		return
	}
	newTask, err := domain.NewTask("")
	if err != nil {
		return
	}
	tasks := m.project.Tasks
	at, parent := 0, ""
	switch position.Kind {
	case selection.FocusHidden:
		at, parent = domain.BlockEnd(tasks, position.Row), position.ID
	case selection.FocusProject:
	default:
		if row := tasks[position.Row]; row.IsNote() && row.ParentID == "" {
			at, parent = position.Row+1, row.ID
		} else {
			at, parent = domain.BlockEnd(tasks, position.Row), row.ParentID
		}
	}
	newTask.ParentID = parent
	m.recordHistory()
	m.project.InsertRows(at, newTask)
	if parent == "" {
		m.project.SettlePinned()
	}
	m.holdNewRow(newTask.ID)
	m.revealChildrenOf(parent)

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
	if !ok || pos.Row <= 0 || m.project.Tasks[pos.Row].ParentID == "" {
		return ""
	}
	return m.project.Tasks[pos.Row-1].ID
}

func (m *model) startAddingInside(parentID string) {
	pi := m.rowIndex(parentID)
	if pi < 0 {
		return
	}
	row, err := domain.NewTask("")
	if err != nil {
		return
	}
	row.ParentID = parentID
	m.recordHistory()
	m.project.InsertRows(domain.BlockEnd(m.project.Tasks, pi), row)
	m.holdNewRow(row.ID)
	m.revealChildrenOf(parentID)
	m.rebuildPositions()
	m.selectItem(selection.FocusTask, row.ID)
	m.ui.Modes.ToEdit()
	m.ui.Edit = newEditState("", true, row.ID, selection.FocusTask)
	m.ui.Edit.fills = parentID
}

// insertLineRow puts an empty row of kind below the selection: a note beside it, a separator after
// its top-level block, or above a top-level note when the cursor is on its title.
func (m *model) insertLineRow(kind string) (domain.Task, bool) {
	position, ok := m.selectedPosition()
	if !ok || hiddenRowKind(position.Kind) {
		return domain.Task{}, false
	}
	row, err := domain.NewLine(kind, "")
	if err != nil {
		return domain.Task{}, false
	}
	tasks := m.project.Tasks
	at := 0
	switch position.Kind {
	case selection.FocusTask, selection.FocusSeparator, selection.FocusDescription:
		root := domain.RootIndex(tasks, position.Row)
		if position.Row == root && headed(tasks, root) {
			if kind != domain.KindSeparator {
				at, row.ParentID = root+1, tasks[root].ID
				break
			}
			if head := tasks[root]; head.IsNote() {
				// Unpinned, it would settle below the pinned rows, away from a pinned note.
				at, row.Pinned = root, head.Pinned
				break
			}
		}
		anchor := position.Row
		if kind == domain.KindSeparator {
			for anchor != root && tasks[anchor].ParentID != tasks[root].ID {
				anchor = domain.ParentIndex(tasks, anchor)
			}
		}
		at, row.ParentID = domain.BlockEnd(tasks, anchor), tasks[anchor].ParentID
	}
	if m.boardOn() && kind == domain.KindSeparator && row.ParentID == "" {
		m.ui.Screen.StatusMsg = "A top-level separator shows in the list (B)"
		return domain.Task{}, false
	}
	m.recordHistory()
	m.project.InsertRows(at, row)
	if row.ParentID == "" {
		m.project.SettlePinned()
	}
	m.holdNewRow(row.ID)
	m.revealChildrenOf(row.ParentID)
	return row, true
}

// holdNewRow keeps a new row the filter would hide in view until the cursor leaves it.
func (m *model) holdNewRow(id string) {
	if !m.ui.Filter.HasActiveFilter() {
		return
	}
	row := m.rowIndex(id)
	b := blockOf(m.project.Tasks, row)
	if row == b.at && !b.titled() {
		if !headShown(b, &m.ui.Filter) {
			m.ui.Filter.hold(id)
		}
		return
	}
	if row != b.at && !filterRows(b, &m.ui.Filter)[b.index(row)] {
		m.ui.Filter.hold(id)
	}
}

// startAddingCategory puts a note beside the focused row's top-level block, the heading of a new card.
func (m *model) startAddingCategory() {
	position, ok := m.selectedPosition()
	if !ok {
		return
	}
	note, err := domain.NewLine(domain.KindNote, "")
	if err != nil {
		return
	}
	tasks := m.project.Tasks
	at := 0
	if position.Kind != selection.FocusProject {
		at = newHeadingPlace(tasks, position, m.boardOn())
	}
	m.recordHistory()
	m.project.InsertRows(at, note)
	m.project.SettlePinned()
	m.rebuildPositions()
	m.selectItem(selection.FocusSeparator, note.ID)
	m.ui.Modes.ToEdit()
	m.ui.Edit = newEditState("", true, note.ID, selection.FocusSeparator)
	m.ensureVisible()
}

// newHeadingPlace is above the card from its title, below it from a row inside; a run of loose
// rows is never split: above it from its first row, below it from the others. On the board the
// run's first row is its first task, the separators above being left out.
func newHeadingPlace(tasks []domain.Task, pos selection.Position, board bool) int {
	root := domain.RootIndex(tasks, pos.Row)
	onHead := pos.Row == root && pos.Kind != selection.FocusDescription && pos.Kind != selection.FocusHidden
	if headed(tasks, root) {
		if onHead {
			return root
		}
		return domain.BlockEnd(tasks, root)
	}
	start, end := root, domain.BlockEnd(tasks, root)
	for start > 0 && !headed(tasks, domain.RootIndex(tasks, start-1)) {
		start = domain.RootIndex(tasks, start-1)
	}
	for end < len(tasks) && !headed(tasks, end) {
		end = domain.BlockEnd(tasks, end)
	}
	first := start
	for board && first < root && topRule(tasks[first]) {
		first++
	}
	if onHead && root == first {
		return first
	}
	return end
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
	if position.Kind == selection.FocusSeparator && trimmed != "" && m.namesCard(position) {
		if !m.finishCategoryEditing(position, trimmed) {
			return
		}
		m.ui.Modes.ToNormal()
		m.ui.Edit.reset()
		return
	}
	if position.Kind == selection.FocusSeparator && (trimmed != "" || m.project.Tasks[position.Row].IsSeparator()) {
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
		task := &m.project.Tasks[position.Row]
		if task.Title != trimmed || m.ui.Edit.isAdding {
			if !m.ui.Edit.isAdding {
				m.recordHistory()
			}
			task.Title = trimmed
			task.UpdatedAt = domain.NowTimestamp()
			m.storeTaskUpdate()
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
	id := pos.ID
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
	row := m.rowIndex(id)
	if row < 0 {
		return nil
	}
	cmd := m.startDescriptionInlineEdit(row)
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
	sep := &m.project.Tasks[position.Row]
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

// namesCard is true on a top-level note, whose name no other top-level note may take.
func (m model) namesCard(position selection.Position) bool {
	row := m.project.Tasks[position.Row]
	return row.IsNote() && row.ParentID == ""
}

// finishCategoryEditing applies the name and reports whether the editor can
// close. A name a sibling holds keeps the editor open with an error and opens
// the chooser of what to do about it.
func (m *model) finishCategoryEditing(position selection.Position, name string) bool {
	edited := m.project.Tasks[position.Row]
	if !m.ui.Edit.isAdding && edited.Title == name {
		return true
	}
	if i := domain.NoteNameConflict(m.project.Tasks, name, edited.ID); i >= 0 {
		target := m.project.Tasks[i]
		m.ui.Edit.err = fmt.Sprintf("A top-level note named %q already exists", target.Title)
		m.ui.Edit.clash, m.ui.Edit.clashPick = target.ID, 0
		return false
	}
	if !m.ui.Edit.isAdding {
		m.recordHistory()
	}
	if _, err := operations.RenameCategory(&m.project, edited.ID, name); err != nil {
		if m.ui.Edit.isAdding {
			m.removeNewTask()
		}
		m.discardLastHistory()
		m.ui.Screen.StatusMsg = fmt.Sprintf("Rename failed: %v", err)
		return true
	}
	m.storeTaskUpdate()
	return true
}

// mergeEditedCategory accepts the merge offer: the edited note goes into
// the one whose name it took, as one undo step, and the editor closes. A new
// note was only ever a name, so it is dropped and the cursor moves to the
// existing one.
func (m *model) mergeEditedCategory() {
	src, dst, ok := m.mergeOffer()
	if !ok {
		m.cancelEditing()
		return
	}
	target := m.project.Tasks[dst]
	source := m.project.Tasks[src]
	moved := len(domain.Subtree(m.project.Tasks, src))
	if m.ui.Edit.isAdding {
		m.cancelEditing()
	} else {
		m.recordHistory()
		if err := m.project.MergeNotes(source.ID, target.ID); err != nil {
			m.discardLastHistory()
			m.ui.Screen.StatusMsg = fmt.Sprintf("Merge failed: %v", err)
		} else {
			m.storeTaskUpdate()
			m.ui.Screen.StatusMsg = fmt.Sprintf("Merged %q into %q", source.Title, target.Title)
		}
		m.ui.Modes.ToNormal()
		m.ui.Edit.reset()
	}
	m.rebuildPositions()

	// Land on the separator that now heads the moved rows, else the heading.
	if moved == 0 || !m.selectMergedSeparator(target.ID, source.Title) {
		m.selectItem(selection.FocusSeparator, target.ID)
	}
	m.ensureVisible()
}

// selectMergedSeparator lands on the last separator under the note targetID, which a merge put there.
func (m *model) selectMergedSeparator(targetID, title string) bool {
	tasks := m.project.Tasks
	at := m.rowIndex(targetID)
	if at < 0 {
		return false
	}
	for i := domain.BlockEnd(tasks, at) - 1; i > at; i-- {
		if tasks[i].IsSeparator() && tasks[i].ParentID == targetID && tasks[i].Title == strings.TrimSpace(title) {
			return m.ui.Selection.SelectByPredicate(func(p selection.Position) bool {
				return p.Kind == selection.FocusSeparator && p.ID == tasks[i].ID
			})
		}
	}
	return false
}

// mergeOffer returns the places of the edited note and of the note the open merge offer would merge it into.
func (m model) mergeOffer() (src, dst int, ok bool) {
	pos, ok := m.selectedPosition()
	if !ok || pos.Kind != selection.FocusSeparator || !m.namesCard(pos) {
		return 0, 0, false
	}
	dst = m.rowIndex(m.ui.Edit.clash)
	if dst < 0 {
		return 0, 0, false
	}
	return pos.Row, dst, true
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
	m.removeTaskByID(m.ui.Edit.newItemID)
	m.rebuildPositions()
	m.ensureVisible()
}

func (m *model) handlePaste(text string) tea.Cmd {
	flat := tea.PasteMsg{Content: flattenPaste(text)}
	var cmd tea.Cmd
	switch m.ui.Modes.Current() {
	case modes.ModeNormal:
		if m.onHiddenRow() {
			m.ui.Screen.StatusMsg = "Paste onto a task or a note"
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
		if !m.ui.Help.Searching {
			cmd = m.startHelpSearch()
		}
		cmd = tea.Batch(cmd, m.updateHelpSearch(flat))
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
