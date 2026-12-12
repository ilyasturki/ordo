package app

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/ilyasturki/ordo/internal/app/components"
	"github.com/ilyasturki/ordo/internal/app/modes"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/attachments"
	"github.com/ilyasturki/ordo/internal/clipboard"
	"github.com/ilyasturki/ordo/internal/config"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/export"
	"github.com/ilyasturki/ordo/internal/ui"
)

type clipboardResultMsg struct {
	err error
	// label, when set, names what was copied (e.g. "UUID: 550e..."); empty
	// falls back to a generic "Copied!".
	label string
	text  string
	// status, when set, replaces the "Copied …" report.
	status string
	ofCopy bool
	blurs  int
}

// clipboardWrite is what ordo last put on the system clipboard; fresh until the terminal loses focus.
type clipboardWrite struct {
	text  string
	fresh bool
}

// copyToClipboard sends text out as OSC 52 for the terminal to put on the
// clipboard, or through wl-copy (pbcopy on macOS) when copy_via asks for it.
//
// tmux passes an application's OSC 52 on only with `set-clipboard on`.
func (m *model) copyToClipboard(text, label string) tea.Cmd {
	return m.writeClipboard(clipboardResultMsg{text: text, label: label})
}

func (m *model) writeClipboard(result clipboardResultMsg) tea.Cmd {
	result.blurs = m.ui.Blurs
	result.ofCopy = !m.ui.Clipboard.empty() && result.text == m.ui.Clipboard.Text
	if result.ofCopy {
		m.ui.ClipboardWrites++
	}
	viaTerminal := tea.Sequence(tea.SetClipboard(result.text), func() tea.Msg { return result })
	if m.deps.CfgManager.Get().CopyVia != config.CopyViaWlCopy && !clipboard.Redirected() {
		return viaTerminal
	}
	return func() tea.Msg {
		err := clipboard.Write(result.text)
		if errors.Is(err, clipboard.ErrNoBackend) {
			return viaTerminal()
		}
		result.err = err
		return result
	}
}

// distrustClipboardWrites marks a moment another program may have replaced our last write.
func (m *model) distrustClipboardWrites() {
	m.ui.Blurs++
	m.ui.LastWrite.fresh = false
}

func (m *model) handleClipboardResult(msg clipboardResultMsg) {
	if msg.ofCopy {
		m.ui.ClipboardWrites = max(0, m.ui.ClipboardWrites-1)
	}
	// A clipboard that never got the copy can't vouch for it.
	if msg.err != nil && m.ui.Clipboard.Text == msg.text {
		m.ui.Clipboard.Written = false
	}
	if msg.err == nil {
		m.ui.LastWrite = clipboardWrite{text: msg.text, fresh: msg.blurs == m.ui.Blurs}
	}
	// A cut moved or cancelled before its write answered no longer waits on p.
	cutGone := msg.status != "" && !(m.ui.Clipboard.IsCut && m.ui.Clipboard.Text == msg.text)
	switch {
	case cutGone && msg.err == nil:
	case msg.err != nil && msg.status != "" && !cutGone:
		m.ui.Screen.StatusMsg = fmt.Sprintf("%s (copy failed: %v)", msg.status, msg.err)
	case msg.err != nil:
		m.ui.Screen.StatusMsg = fmt.Sprintf("Copy failed: %v", msg.err)
	case msg.status != "":
		m.ui.Screen.StatusMsg = msg.status
	case msg.label != "":
		m.ui.Screen.StatusMsg = "Copied " + msg.label
	default:
		m.ui.Screen.StatusMsg = "Copied!"
	}
}

// saveErrMsg reports a failed background save from the async saver. Successful
// writes send nothing; a failure surfaces here as a status message.
type saveErrMsg struct{ err error }

type model struct {
	project domain.Project
	ui      *UIState
	deps    *Dependencies
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.listenSaveErrors(), diskTick())
}

// listenSaveErrors subscribes to the async saver's error channel so a failed
// background write becomes a visible status message. It resolves one delivery
// then must be re-issued (see the saveErrMsg case) to keep listening.
func (m model) listenSaveErrors() tea.Cmd {
	if m.deps.Saver == nil {
		return nil
	}
	results := m.deps.Saver.Results()
	return func() tea.Msg {
		err, ok := <-results
		if !ok {
			return nil
		}
		return saveErrMsg{err: err}
	}
}

// Update runs the event and then records where the cursor ended up. Doing it
// here rather than in each of the many handlers that can move the cursor means
// no new movement can be added without being remembered.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	if updated, ok := next.(model); ok {
		updated.noticeOutsideChange()
		updated.noticeViewChange()
		updated.collapseLeftRow()
		updated.dropEmptyVisual()
		updated.releaseFilteredOut()
		updated.releasePeek()
		updated.settleBoardCursor()
		updated.trackCursor()
		if read := updated.refreshPathSuggest(); read != nil {
			cmd = tea.Batch(cmd, read)
		}
		return updated, cmd
	}
	if updated, ok := next.(*model); ok {
		updated.dropEmptyVisual()
		if read := updated.refreshPathSuggest(); read != nil {
			cmd = tea.Batch(cmd, read)
		}
	}
	return next, cmd
}

func (m model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.ui.Screen.Width = msg.Width
		m.ui.Screen.Height = msg.Height
		// The first size message is the earliest point a restored cursor can be
		// centered; every later one is a real resize, where the user has the view
		// in front of them and only wants the cursor kept on screen.
		if m.ui.Screen.PendingCenter {
			m.ui.Screen.PendingCenter = false
			m.centerOnSelected()
		} else {
			m.ensureVisible()
		}
		if note := m.boardFitStatus(false); note != "" {
			m.ui.Screen.StatusMsg = note
		}
		if m.ui.Modes.IsProjectPicker() {
			m.ui.Picker.ensureVisible(m.pickerVisibleCount())
		}
		if m.ui.Modes.IsMovePicker() {
			m.ui.MovePicker.ensureVisible(m.movePickerRows())
		}
		if m.ui.Modes.IsDescriptionEdit() {
			m.fitDescriptionEditor(&m.ui.DescriptionEdit.textarea.Model)
		}
	case clipboardResultMsg:
		m.handleClipboardResult(msg)
	case clipboardLinesMsg:
		return m, m.resolvePaste(msg)
	case imagesStoredMsg:
		return m, m.handleImagesStored(msg)
	case editorClipboardMsg:
		return m, m.handleEditorClipboard(msg)
	case tea.PasteMsg:
		return m, m.handlePaste(msg.Content)
	case openURLResultMsg:
		m.handleOpenURLResult(msg)
	case taskCommandResultMsg:
		m.handleTaskCommandResult(msg)
	case editorFinishedMsg:
		m.handleEditorFinished(msg)
		return m, nil
	case pathDirMsg:
		m.pathListed(msg)
		return m, nil
	case tea.FocusMsg:
		m.ui.Screen.WindowFocused = true
		m.ui.FocusReported = true
	case tea.BlurMsg:
		m.ui.Screen.WindowFocused = false
		m.ui.FocusReported = true
		m.distrustClipboardWrites()
	case tea.MouseWheelMsg:
		m.handleMouseWheel(msg)
		return m, nil
	case saveErrMsg:
		// The message may come from a copy a reload already dropped: what counts is the open one.
		m.checkSaves()
		if m.ui.Save.Err != nil {
			m.ui.Screen.StatusMsg = saveFailedMessage(m.ui.Save.Err)
		}
		return m, m.listenSaveErrors()
	case diskTickMsg:
		return m, diskTick()
	case tea.KeyPressMsg:
		m.ui.Screen.StatusMsg = ""
		span, shown := m.shownCursorSpan()
		unfolded := m.ui.Unfolded
		next, cmd := m.handleKeyMsg(msg)
		if nm, ok := next.(model); ok && unfolded != nil && nm.ui.Unfolded == unfolded {
			nm.ui.Unfolded = nil
			next = nm
		}
		if shown {
			next = followCursorSpan(next, span)
		}
		return next, cmd
	default:
		return m.forwardToInput(msg)
	}
	return m, nil
}

// wheelTick accumulates a raw wheel event and reports whether enough have piled
// up (wheelScrollDivisor) to move a line, resetting the counter when it fires.
// This smooths out trackpads and hi-res wheels that emit several events per
// physical notch. A change of direction restarts the count.
func (m *model) wheelTick(button tea.MouseButton) bool {
	var dir int
	switch button {
	case tea.MouseWheelUp:
		dir = -1
	case tea.MouseWheelDown:
		dir = 1
	default:
		return false
	}
	if (dir > 0) != (m.ui.Screen.WheelAccum > 0) {
		m.ui.Screen.WheelAccum = 0
	}
	m.ui.Screen.WheelAccum += dir
	if m.ui.Screen.WheelAccum <= -wheelScrollDivisor || m.ui.Screen.WheelAccum >= wheelScrollDivisor {
		m.ui.Screen.WheelAccum = 0
		return true
	}
	return false
}

func (m *model) handleMouseWheel(msg tea.MouseWheelMsg) {
	if !m.wheelTick(msg.Button) {
		return
	}
	switch m.ui.Modes.Current() {
	case modes.ModeNormal:
		switch msg.Button {
		case tea.MouseWheelUp:
			m.scrollUp(wheelScrollStep)
		case tea.MouseWheelDown:
			m.scrollDown(wheelScrollStep)
		}
	case modes.ModeDescriptionEdit:
		// The textarea's view follows its cursor, so scrolling a long
		// description means nudging the cursor a line at a time.
		for i := 0; i < wheelScrollStep; i++ {
			switch msg.Button {
			case tea.MouseWheelUp:
				m.ui.DescriptionEdit.textarea.CursorUp()
			case tea.MouseWheelDown:
				m.ui.DescriptionEdit.textarea.CursorDown()
			}
		}
	}
}

// normalizeKey rewrites Shift+Backspace to a plain Backspace so it deletes a
// character wherever the user types. Terminals speaking the enhanced keyboard
// protocol deliver Shift+Backspace as a distinct key, but bubbles' text inputs
// bind delete-backward to "backspace"/"ctrl+h" only, so the modified form is
// otherwise silently ignored. Normal mode binds nothing to backspace, so this
// is a no-op outside the text-entry modes.
func normalizeKey(msg tea.KeyPressMsg) tea.KeyPressMsg {
	if msg.Code == tea.KeyBackspace && msg.Mod&tea.ModShift != 0 {
		msg.Mod &^= tea.ModShift
	}
	return msg
}

// The title and description editors read ctrl+v in their own key handlers.
func (m model) lineInputFocused() bool {
	switch m.ui.Modes.Current() {
	case modes.ModeSearch, modes.ModeCommandPrompt:
		return true
	case modes.ModeHelp:
		return m.ui.Help.Filtering
	case modes.ModeProjectPicker:
		return m.ui.Picker.isAdding || m.ui.Picker.filtering || m.ui.Picker.grouping
	}
	return false
}

func (m model) handleKeyMsg(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	msg = normalizeKey(msg)
	if msg.String() == "ctrl+c" && !m.ui.Modes.IsExternalEdit() {
		if m.ui.Modes.IsConfirmLeave() {
			return m, tea.Quit
		}
		if m.ui.Modes.IsConflict() {
			m.leaveConflict()
			return m, tea.Quit
		}
		if m.ui.Modes.IsDescriptionEdit() {
			m.finishDescriptionEdit()
		}
		// A refused edit is no reason to ask: quit merges it once the field is committed.
		if m.ui.Modes.IsEdit() && (!m.holdsUnsaved() || errors.Is(m.ui.Save.Err, data.ErrStaleProject)) && !m.commitEditToQuit() {
			return m, nil
		}
		return m, m.quit()
	}
	if msg.String() == "ctrl+v" && m.lineInputFocused() {
		return m, readClipboardForEditor(m.ui.Modes.Current())
	}
	switch m.ui.Modes.Current() {
	case modes.ModeHelp:
		return m.handleHelpKey(msg)
	case modes.ModeConfirmDelete:
		return m.handleConfirmDeleteKey(msg), nil
	case modes.ModeOptions:
		return m.handleOptionsKey(msg), nil
	case modes.ModeProjectPicker:
		return m.handleProjectPickerKey(msg)
	case modes.ModeFilter:
		return m.handleFilterKey(msg), nil
	case modes.ModeInfo:
		return m.handleInfoKey(msg), nil
	case modes.ModeChangelog:
		return m.handleChangelogKey(msg), nil
	case modes.ModeURLPicker:
		return m.handleURLPickerKey(msg)
	case modes.ModeYankPicker:
		return m.handleYankPickerKey(msg)
	case modes.ModeSearch:
		return m.handleSearchKey(msg)
	case modes.ModeVisual:
		return m.handleVisualKey(msg)
	case modes.ModeEdit:
		cmd := m.handleEditKey(msg)
		return m, cmd
	case modes.ModeDescriptionEdit:
		return m.handleDescriptionEditKey(msg)
	case modes.ModeTagEdit:
		return m.handleTagEditKey(msg)
	case modes.ModeCommandPrompt:
		return m.handleCommandPromptKey(msg)
	case modes.ModePasteChooser:
		return m.handlePasteChooserKey(msg)
	case modes.ModeMovePicker:
		return m.handleMovePickerKey(msg)
	case modes.ModeExternalEdit:
		return m, nil
	case modes.ModeConfirmLeave:
		return m.handleConfirmLeaveKey(msg)
	case modes.ModeConflict:
		return m.handleConflictKey(msg)
	default:
		return m.handleNormalKey(msg)
	}
}

func (m model) handleHelpKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.ui.Help.Filtering {
		return m.handleHelpFilterKey(msg)
	}
	switch msg.String() {
	case "q", "esc", "?":
		m.ui.Modes.ToNormal()
		return m, nil
	case "/":
		cmd := m.startHelpFilter()
		return m, cmd
	case "a":
		m.toggleHelpExpanded()
	case "j", "down":
		m.moveHelpFocus(1)
	case "k", "up":
		m.moveHelpFocus(-1)
	case "h", "left":
		m.moveHelpColumn(-1)
	case "l", "right":
		m.moveHelpColumn(1)
	case "ctrl+d":
		m.moveHelpFocus(m.helpBodyHeight() / 2)
	case "ctrl+u":
		m.moveHelpFocus(-m.helpBodyHeight() / 2)
	case "g":
		m.moveHelpFocus(-len(m.helpBody().targets))
	case "G":
		m.moveHelpFocus(len(m.helpBody().targets))
	case "enter":
		return m.runFocusedHelpBinding()
	}
	return m, nil
}

// handleHelpFilterKey handles keys while the `/` filter is active: Esc clears the
// filter (Esc again closes the dialog), Enter runs the focused match, arrows and
// ctrl+d/u navigate, and everything else edits the query.
func (m model) handleHelpFilterKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.ui.Help.Filtering = false
		m.ui.Help.Filter = lineField{}
		m.ui.Help.Focused = 0
		m.ui.Help.ScrollOffset = 0
		m.ensureHelpVisible()
		return m, nil
	case "enter":
		return m.runFocusedHelpBinding()
	case "down":
		m.moveHelpFocus(1)
		return m, nil
	case "up":
		m.moveHelpFocus(-1)
		return m, nil
	case "ctrl+d":
		m.moveHelpFocus(m.helpBodyHeight() / 2)
		return m, nil
	case "ctrl+u":
		m.moveHelpFocus(-m.helpBodyHeight() / 2)
		return m, nil
	}
	return m, m.updateHelpFilter(msg)
}

func (m *model) updateHelpFilter(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.ui.Help.Filter, cmd = m.ui.Help.Filter.Update(msg)
	sanitizeInput(&m.ui.Help.Filter)
	m.ui.Help.Focused = 0
	m.ui.Help.ScrollOffset = 0
	m.ensureHelpVisible()
	return cmd
}

// startHelpFilter enters the `/` filter sub-mode with a fresh, focused input.
func (m *model) startHelpFilter() tea.Cmd {
	ti := newTextInput()
	cmd := ti.Focus()
	m.ui.Help.Filter = ti
	m.ui.Help.Filtering = true
	m.ui.Help.Focused = 0
	m.ui.Help.ScrollOffset = 0
	m.ensureHelpVisible()
	return cmd
}

// runFocusedHelpBinding runs the shortcut under the cursor and closes the
// dialog. The cursor can land on reference-only rows, so they are checked here
// rather than being made unreachable.
func (m model) runFocusedHelpBinding() (tea.Model, tea.Cmd) {
	body := m.helpBody()
	idx := m.ui.Help.Focused
	if idx < 0 || idx >= len(body.targets) {
		return m, nil
	}
	entry := body.entryAt(body.targets[idx])
	if !entry.runnable {
		return m, nil
	}
	m.ui.Modes.ToNormal()
	if entry.command != nil {
		return m, m.startTaskCommand(*entry.command)
	}
	return m, normalBindings[entry.bindingIndex].action(&m)
}

func (m model) handleConfirmDeleteKey(msg tea.KeyPressMsg) model {
	c, picks := m.confirmDeleteChoice()
	act, i := c.Handle(msg.String())
	m.ui.ConfirmDelete.Pick = c.Selected
	pick, done := confirmOutcome(act, i, picks)
	if !done {
		return m
	}
	switch pick {
	case confirmDelete:
		switch m.ui.ConfirmDelete.Kind {
		case ConfirmDeleteProject:
			m.confirmDeleteProject()
		case ConfirmDeleteVisualRange:
			m.confirmDeleteVisualRange()
		default:
			m.confirmDeleteAction()
		}
	case confirmKeepChildren:
		m.confirmDeleteKeepingChildren()
	default:
		project := m.ui.ConfirmDelete.Kind == ConfirmDeleteProject
		m.ui.ConfirmDelete.reset()
		if project {
			m.ui.Modes.ToProjectPicker()
		} else {
			m.ui.Modes.ToNormal()
		}
	}
	return m
}

func confirmOutcome(act ui.ChoiceAction, i int, picks []confirmPick) (confirmPick, bool) {
	switch act {
	case ui.ChoicePicked:
		return picks[i], true
	case ui.ChoiceCancelled:
		return confirmCancel, true
	}
	return 0, false
}

func (m model) handleOptionsKey(msg tea.KeyPressMsg) model {
	switch msg.String() {
	case "q", "esc", "enter":
		m.ui.Modes.ToNormal()
		// Re-clamp scroll now that the shortcut bar (which is hidden while
		// Options was open) may have toggled visible/hidden — its row count
		// changes available content height.
		m.ensureVisible()
	case "j", "down":
		if m.ui.Options.selectedOption < len(optionSpecs)-1 {
			m.ui.Options.selectedOption++
		}
	case "k", "up":
		if m.ui.Options.selectedOption > 0 {
			m.ui.Options.selectedOption--
		}
	case "space", "tab", "l", "right":
		m.cycleSelectedOption(1)
	case "h", "left":
		m.cycleSelectedOption(-1)
	case "d":
		m.resetSelectedOption()
	}
	return m
}

func (m model) handleFilterKey(msg tea.KeyPressMsg) model {
	switch msg.String() {
	case "q", "f":
		m.closeFilter()
	case "esc":
		switch {
		case m.ui.Filter.View() != FilterViewHub:
			m.ui.Filter.SetView(FilterViewHub)
		case m.ui.Filter.Scope() != "":
			m.ui.Filter.leaveScope()
		default:
			m.closeFilter()
		}
	case "j", "down":
		m.ui.Filter.MoveDown(m.project.Categories)
	case "k", "up":
		m.ui.Filter.MoveUp()
	case "enter", "space":
		if m.ui.Filter.View() == FilterViewHub {
			m.openFilterHubSelection()
		} else {
			m.ui.Filter.ToggleSelected(m.project.Categories)
			m.saveFilter()
			m.rebuildPositions()
			m.ensureVisible()
		}
	}
	return m
}

func (m *model) closeFilter() {
	if m.ui.Filter.Scope() != "" {
		m.ui.Filter.leaveScope()
	}
	m.ui.Filter.ResetToHub()
	m.ui.Modes.ToNormal()
	m.rebuildPositions()
	m.ensureVisible()
}

// openOwnFilter opens the filter of the cursor's category alone.
func (m *model) openOwnFilter() {
	cat, ok := m.filterOwnCategory()
	if !ok {
		m.ui.Screen.StatusMsg = "No category to filter"
		return
	}
	m.ui.Filter.enterScope(cat.ID)
	m.ui.Modes.ToFilter()
}

func (m *model) openFilterHubSelection() {
	switch m.ui.Filter.HubSelected() {
	case FilterHubStatus:
		m.ui.Filter.SetView(FilterViewStatus)
	case FilterHubPriority:
		m.ui.Filter.SetView(FilterViewPriority)
	case FilterHubCategory:
		m.ui.Filter.SetView(FilterViewCategory)
	case FilterHubSection:
		m.ui.Filter.SetView(FilterViewSection)
	case FilterHubTag:
		m.ui.Filter.SetView(FilterViewTag)
	case FilterHubOwn:
		if cat, ok := m.filterOwnCategory(); ok {
			m.ui.Filter.enterScope(cat.ID)
		}
	case FilterHubClearAll:
		if m.ui.Filter.HasValues() {
			m.ui.Filter.ClearAll()
			m.saveFilter()
			m.rebuildPositions()
			m.ensureVisible()
		}
	}
}

func (m model) handleInfoKey(msg tea.KeyPressMsg) model {
	if scrollDialogKey(msg.String(), &m.ui.Info.ScrollOffset, m.infoViewportHeight(), m.infoMaxScroll()) {
		m.ui.Modes.ToNormal()
	}
	return m
}

func (m model) handleChangelogKey(msg tea.KeyPressMsg) model {
	if scrollDialogKey(msg.String(), &m.ui.Changelog.ScrollOffset, m.changelogViewportHeight(), m.changelogMaxScroll()) {
		m.ui.Modes.ToNormal()
	}
	return m
}

// scrollDialogKey moves a read-only dialog's window and reports whether key closes it.
func scrollDialogKey(key string, offset *int, height, maxScroll int) bool {
	switch key {
	case "q", "esc":
		return true
	case "j", "down":
		*offset++
	case "k", "up":
		*offset--
	case "ctrl+d":
		*offset += height / 2
	case "ctrl+u":
		*offset -= height / 2
	case "g":
		*offset = 0
	case "G":
		*offset = maxScroll
	}
	*offset = min(max(*offset, 0), maxScroll)
	return false
}

// listChoice is a picker over labels, picked by digit: their first letters repeat.
func listChoice(title string, labels []string, selected int) ui.Choice {
	c := ui.Choice{Title: title, Selected: selected, Numbered: true}
	for _, l := range labels {
		c.Options = append(c.Options, ui.ChoiceOption{Label: l})
	}
	return c
}

func (m *model) handleListKey(key string, c ui.Choice, selected *int) bool {
	act, _ := c.Handle(key)
	*selected = c.Selected
	if act == ui.ChoicePicked || act == ui.ChoiceCancelled {
		m.ui.Modes.ToNormal()
	}
	return act == ui.ChoicePicked
}

func (m model) handleURLPickerKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	p := &m.ui.URLPicker
	if !m.handleListKey(msg.String(), listChoice("Open", p.Labels(), p.Selected), &p.Selected) {
		return m, nil
	}
	link, ok := p.SelectedLink()
	if !ok {
		return m, nil
	}
	return m, m.openLink(link)
}

func (m model) handleYankPickerKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	p := &m.ui.YankPicker
	key := msg.String()
	if key == "y" {
		key = "enter"
	}
	if !m.handleListKey(key, listChoice("Yank", p.Labels(), p.Selected), &p.Selected) {
		return m, nil
	}
	it, ok := p.SelectedItem()
	if !ok {
		return m, nil
	}
	return m, m.copyYankItem(it)
}

func (m model) handleNormalKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	cmd := m.dispatchNormalKey(msg.String())
	return m, cmd
}

// copyTextForPosition returns the plain text that `y` copies for the item at
// pos: the name for a project/category, the exporter's line for a separator or a note,
// which paste reads back as one, the title plus description (blank-line
// separated) for a task or a note, and the body alone for a description row. Empty when
// there is nothing to copy.
func (m *model) copyTextForPosition(pos selection.Position) string {
	switch pos.Kind {
	case selection.FocusProject:
		return m.project.Name
	case selection.FocusCategory:
		return m.project.Categories[pos.CategoryIndex].Name
	case selection.FocusSeparator:
		line := m.project.Categories[pos.CategoryIndex].Tasks[pos.TaskIndex]
		text := export.LineMarkdown(line)
		if line.Description != "" {
			text += "\n\n" + line.Description
		}
		return m.deps.Attachments.Absolute(text)
	case selection.FocusTask:
		task := m.project.Categories[pos.CategoryIndex].Tasks[pos.TaskIndex]
		text := task.Title
		if task.Description != "" {
			text += "\n\n" + task.Description
		}
		return m.deps.Attachments.Absolute(text)
	case selection.FocusDescription:
		return m.deps.Attachments.Absolute(m.project.Categories[pos.CategoryIndex].Tasks[pos.TaskIndex].Description)
	}
	return ""
}

func (m *model) copySelected() tea.Cmd {
	pos, ok := m.selectedPosition()
	if !ok || hiddenRowKind(pos.Kind) {
		return nil
	}
	// A task or separator copy also stashes the row for paste; other kinds
	// (category, description) only put text on the system clipboard.
	text := m.copyTextForPosition(pos)
	if pos.Kind == selection.FocusTask || pos.Kind == selection.FocusSeparator {
		tasks, ids := m.taskBlock(pos)
		m.ui.Clipboard = ClipboardState{Tasks: tasks, TaskIDs: ids, Text: text, Written: true}
		m.ui.TagCopiedLast = false
	}
	return m.copyToClipboard(text, "")
}

func (m *model) copyCategoryContent() tea.Cmd {
	pos, ok := m.selectedPosition()
	if !ok || pos.Kind == selection.FocusProject || hiddenRowKind(pos.Kind) {
		return nil
	}
	return m.copyToClipboard(export.CategoryMarkdown(m.project, pos.CategoryIndex, export.Options{Rewrite: m.deps.Attachments.Absolute}), "")
}

func (m model) View() tea.View {
	v := tea.NewView(m.renderView())
	v.AltScreen = true
	// Mouse tracking is on so the wheel scrolls the viewport (see
	// handleMouseWheel). This means the terminal forwards drags to the app, so
	// selecting on-screen text is done with Shift+drag (the usual override).
	v.MouseMode = tea.MouseModeCellMotion
	v.ReportFocus = true
	return v
}

func (m model) renderView() string {
	if m.ui.Screen.Height == 0 {
		return ""
	}

	if m.ui.Picker.fullscreen && (m.ui.Modes.IsProjectPicker() || m.isConfirmingProjectDelete()) {
		if m.isConfirmingProjectDelete() {
			return components.NewModal(m.ui.Screen.Width, m.ui.Screen.Height).
				Render(m.projectPickerView(), m.confirmDeleteView())
		}
		if m.ui.Picker.choosingGroup {
			return components.NewModal(m.ui.Screen.Width, m.ui.Screen.Height).
				Render(m.projectPickerView(), m.groupChoiceView())
		}
		return m.projectPickerView()
	}

	var lines []string
	editLine, editSkip := -1, 0
	rangeFirst, rangeLast := -1, -1
	if m.boardOn() {
		lines = []string{m.renderBoard()}
	} else {
		lines, editLine, editSkip, rangeFirst, rangeLast = m.renderListLines()
	}

	content := m.withEmptyHint(strings.Join(lines, "\n"))
	if bar := m.renderBottomBar(); bar != "" {
		// Push the bar to the bottom row even when content is shorter than the
		// screen. The viewport already reserved this row via FooterHeight, so
		// the gap calculation below accounts for the bar itself.
		rendered := strings.Count(content, "\n") + 1
		if content == "" {
			rendered = 0
		}
		gap := m.ui.Screen.Height - rendered - 1
		if gap > 0 {
			content += strings.Repeat("\n", gap)
		}
		if content != "" {
			content += "\n"
		}
		content += bar
	}
	if editLine >= 0 {
		content = m.withTitlePathList(content, editLine, editSkip)
	}
	modal := components.NewModal(m.ui.Screen.Width, m.ui.Screen.Height)
	if m.ui.Modes.IsEdit() && m.ui.Edit.clash != "" {
		return modal.Render(content, m.clashChooserView())
	}
	switch m.ui.Modes.Current() {
	case modes.ModeHelp:
		return modal.Render(content, m.helpView())
	case modes.ModeConfirmDelete:
		if m.isConfirmingProjectDelete() {
			return modal.Render(modal.Render(content, m.projectPickerView()), m.confirmDeleteView())
		}
		if m.ui.ConfirmDelete.Kind == ConfirmDeleteVisualRange && rangeFirst >= 0 {
			dialog := m.confirmDeleteView()
			return modal.RenderAt(content, dialog, clearOfRange(rangeFirst, rangeLast, strings.Count(dialog, "\n")+1, m.ui.Screen.Height))
		}
		return modal.Render(content, m.confirmDeleteView())
	case modes.ModeOptions:
		return modal.Render(content, m.optionsView())
	case modes.ModeProjectPicker:
		if m.ui.Picker.choosingGroup {
			return modal.Render(modal.Render(content, m.projectPickerView()), m.groupChoiceView())
		}
		return modal.Render(content, m.projectPickerView())
	case modes.ModeFilter:
		return modal.Render(content, m.filterView())
	case modes.ModeInfo:
		return modal.Render(content, m.infoView())
	case modes.ModeChangelog:
		return modal.Render(content, m.changelogView())
	case modes.ModeURLPicker:
		return modal.Render(content, m.urlPickerView())
	case modes.ModeYankPicker:
		return modal.Render(content, m.yankPickerView())
	case modes.ModeDescriptionEdit:
		if m.ui.Screen.DescriptionFullPage {
			return m.descriptionEditView()
		}
		dialog := lipgloss.PlaceHorizontal(m.ui.Screen.Width, lipgloss.Center, m.descriptionEditView())
		return modal.RenderAt(dimmed(content), dialog, m.descriptionDialogTop())
	case modes.ModeTagEdit:
		return modal.Render(content, m.tagEditView())
	case modes.ModePasteChooser:
		return modal.Render(content, m.pasteChooserView())
	case modes.ModeMovePicker:
		return modal.Render(content, m.movePickerView())
	case modes.ModeConfirmLeave:
		if m.ui.ConfirmLeave.Kind != leaveQuit {
			return modal.Render(modal.Render(content, m.projectPickerView()), m.confirmLeaveView())
		}
		return modal.Render(content, m.confirmLeaveView())
	case modes.ModeConflict:
		return modal.Render(content, m.conflictView())
	}
	return content
}

// clearOfRange is the top row of a dialog of the given height that covers none
// of the rows first to last: below them when it fits, else above, else centred.
func clearOfRange(first, last, height, screen int) int {
	switch {
	case last+1+height <= screen:
		return last + 1
	case first-height >= 0:
		return first - height
	}
	return max(0, (screen-height)/2)
}

// inDeleteRange marks the rows a visual delete is asking about, which stay drawn as selected.
func (m model) inDeleteRange(item LayoutItem) bool {
	c := m.ui.ConfirmDelete
	if !m.ui.Modes.IsConfirmDelete() || c.Kind != ConfirmDeleteVisualRange {
		return false
	}
	switch item.Kind {
	case LayoutCategory:
		return slices.Contains(c.CategoryIDs, m.project.Categories[item.CategoryIndex].ID)
	case LayoutTask, LayoutSeparator, LayoutDescription:
		return slices.Contains(c.TaskIDs, m.project.Categories[item.CategoryIndex].Tasks[item.TaskIndex].ID)
	}
	return false
}

func (m model) renderListLines() (lines []string, editLine, editSkip, rangeFirst, rangeLast int) {
	layout := m.buildLayout()
	viewport := NewViewport(layout, m.ui.Screen.Height, m.layoutConfig())
	viewport.ComputeVisibility(m.ui.Screen.TopRow)

	if viewport.HasMoreAbove {
		lines = append(lines, withStatus(withUnsavedMark(ui.MutedStyle.Render(scrollMoreAbove), m.ui.Save.mark()), m.statusText(), m.ui.Screen.Width))
	}

	// Only the first item drawn can be entered partway through; if none fit at
	// all, the partial below is that item and inherits the offset.
	top := viewport.RowOffset
	editLine, editSkip, rangeFirst, rangeLast = -1, 0, -1, -1
	for i := viewport.VisibleStart; i < viewport.VisibleEnd; i++ {
		if layout.Items[i].PositionIndex == m.selected() && m.ui.Edit.paths.open() {
			editLine, editSkip = lineCount(lines), top
		}
		first := lineCount(lines)
		lines = append(lines, m.renderLayoutItemWindow(layout.Items[i], top, 0))
		if m.inDeleteRange(layout.Items[i]) {
			if rangeFirst < 0 {
				rangeFirst = first
			}
			rangeLast = lineCount(lines) - 1
		}
		top = 0
	}

	if viewport.HasMoreBelow && viewport.VisibleEnd < len(layout.Items) {
		if remaining := viewport.RemainingContentHeight(); remaining > 0 {
			if layout.Items[viewport.VisibleEnd].PositionIndex == m.selected() && m.ui.Edit.paths.open() {
				editLine, editSkip = lineCount(lines), top
			}
			if partial := m.renderLayoutItemWindow(layout.Items[viewport.VisibleEnd], top, remaining); partial != "" {
				lines = append(lines, partial)
			}
		}
	}

	if viewport.HasMoreBelow {
		lines = append(lines, ui.MutedStyle.Render(scrollMoreBelow))
	}
	return lines, editLine, editSkip, rangeFirst, rangeLast
}

func (m model) isConfirmingProjectDelete() bool {
	return m.ui.Modes.IsConfirmDelete() && m.ui.ConfirmDelete.Kind == ConfirmDeleteProject
}

func (m model) renderLayoutItem(item LayoutItem) string {
	isCursor := item.PositionIndex >= 0 && item.PositionIndex == m.selected()
	inDelete := m.inDeleteRange(item)
	inVisualRange := inDelete || item.PositionIndex >= 0 && m.isInVisualRange(item.PositionIndex)
	// A row participates in the selection-style band if it is the cursor OR
	// inside the visual range. The cursor is rendered distinctly within the
	// range so the user can see which end will extend on j/k.
	isSelected := isCursor || inVisualRange
	visualMode := m.ui.Modes.IsVisual() || inDelete
	focused := m.ui.Screen.WindowFocused

	switch item.Kind {
	case LayoutProject:
		if m.editorOpen() && isCursor {
			return m.renderEditProjectLine()
		}
		return renderProjectLine(m.project.Name, isSelected, focused, m.ui.Filter.HasActiveFilter(), visualMode, m.ui.Save.mark(), m.statusText(), m.ui.Screen.Width)

	case LayoutCategory:
		indent := m.rowIndent(item.CategoryIndex, -1)
		if m.editorOpen() && isCursor {
			return m.renderEditCategoryLine(indent)
		}
		cut := m.categoryRowCut(m.project.Categories[item.CategoryIndex])
		header := headerOf(&m.project, item.CategoryIndex, &m.ui.Fold, cut, m.deps.CfgManager.Get().ShowCategoryCounts)
		header.filtered = m.ui.Filter.HasOwn(m.project.Categories[item.CategoryIndex].ID)
		return renderCategoryLine(header, isSelected, m.contentWidth(), m.rowLimits().lineCap, focused, inVisualRange, isCursor, m.searchQuery(), m.searchMatchStyle(isCursor))

	case LayoutTask:
		task := m.project.Categories[item.CategoryIndex].Tasks[item.TaskIndex]
		if m.editorOpen() && isCursor {
			return m.renderEditTaskLine(task, m.rowIndent(item.CategoryIndex, item.TaskIndex), item.Guide.lead)
		}
		cut := m.taskRowCut(task)
		return m.renderTaskLine(item.CategoryIndex, item.TaskIndex, item.Guide, isSelected, m.contentWidth(), focused, inVisualRange, isCursor, cut)

	case LayoutSeparator:
		indent := m.rowIndent(item.CategoryIndex, item.TaskIndex)
		sep := m.project.Categories[item.CategoryIndex].Tasks[item.TaskIndex]
		if sep.IsNote() {
			if m.editorOpen() && isCursor {
				return m.renderEditNoteLine(sep, indent, item.Guide.lead)
			}
			return m.renderNoteLine(item.CategoryIndex, item.TaskIndex, item.Guide, isSelected, focused, visualMode, isCursor, m.taskRowCut(sep))
		}
		if m.editorOpen() && isCursor {
			return m.renderEditSeparatorLine(sep, indent)
		}
		return m.renderSeparatorLine(sep, sectionHidden(m.project.Categories[item.CategoryIndex], &m.ui.Filter, item.TaskIndex), indent, isSelected, focused, visualMode, isCursor, m.taskRowCut(sep), m.contentWidth(), m.searchQuery(), m.searchMatchStyle(isCursor))

	case LayoutDescription:
		task := m.project.Categories[item.CategoryIndex].Tasks[item.TaskIndex]
		cut := m.taskRowCut(task)
		rows := m.rowLimits().descriptionRows(task.ID)
		return m.renderTaskDescription(item.CategoryIndex, item.TaskIndex, item.Guide, rows, isSelected, m.contentWidth(), focused, visualMode, isCursor, cut)

	case LayoutEmptyCategory:
		return ui.MutedStyle.Render(placeholderIndent(m.rowIndent(item.CategoryIndex, -1)) + "(no tasks)")

	case LayoutHidden:
		cat := m.project.Categories[item.CategoryIndex]
		hidden := hiddenByFilter(cat, &m.ui.Filter)
		return renderHiddenLine(hidden, m.ui.Filter.peeksRows(cat.ID), rowLead, isSelected, focused, m.contentWidth())

	case LayoutSpacing:
		return strings.Repeat("\n", item.Height-1)
	}

	return ""
}

func placeholderIndent(indent int) string {
	return strings.Repeat(" ", prefixWidth+categoryFoldWidth+indent)
}

// renderLayoutItemWindow draws the item's rows from top on; maxRows <= 0 means
// every row it has.
func (m model) renderLayoutItemWindow(item LayoutItem, top, maxRows int) string {
	rendered := strings.Split(m.renderLayoutItem(item), "\n")
	if top >= len(rendered) {
		return ""
	}
	rendered = rendered[top:]
	if maxRows > 0 {
		rendered = rendered[:min(maxRows, len(rendered))]
	}
	return strings.Join(rendered, "\n")
}

// linkDirIfUnset establishes the directory→project link only when the directory
// has none yet, so a session-only project switch (--project, picker select)
// never overrides an existing link. Deliberate relinking (`l` in the picker,
// `project link`/`add`) calls SetProjectForDir directly.
func linkDirIfUnset(sm data.StateRepository, projectID string) {
	if sm.GetProjectForDir() == "" {
		_ = sm.SetProjectForDir(projectID)
	}
}

func Run(dataDir, projectSelector, taskSelector string, cfgManager config.Reader, workingDir string, forcePicker bool, pickerQuery string) (err error) {
	// SIGHUP ends a terminal's session without a word to the program: Bubble Tea
	// leaves it to the runtime, which kills the process before the queued writes
	// land. Holding all three signals until closeSession returns also keeps a
	// second one from doing the same mid-drain.
	sig := make(chan os.Signal, 4)
	signal.Notify(sig, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sig)
	var running atomic.Pointer[tea.Program]
	var early atomic.Bool
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			select {
			case s := <-sig:
				switch p := running.Load(); {
				case p == nil:
					early.Store(true)
				case s == syscall.SIGHUP:
					p.Send(tea.Quit())
				}
			case <-done:
				return
			}
		}
	}()

	m, closeSession, err := newSession(dataDir, projectSelector, taskSelector, cfgManager, workingDir, forcePicker, pickerQuery)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, closeSession()) }()
	if early.Load() {
		return nil
	}
	program := tea.NewProgram(m, runOptions...)
	running.Store(program)
	_, err = program.Run()
	return err
}

// runOptions lets a test give the program the size and streams a terminal would.
var runOptions []tea.ProgramOption

// newSession builds the model Run hands to Bubble Tea, which the script tests drive too.
func newSession(dataDir, projectSelector, taskSelector string, cfgManager config.Reader, workingDir string, forcePicker bool, pickerQuery string) (_ model, closeSession func() error, err error) {
	taskCommands, err := bindTaskCommands(cfgManager.Get().TaskCommands)
	if err != nil {
		return model{}, nil, fmt.Errorf("config: %w", err)
	}

	store := data.NewStore(dataDir)
	if err := store.Ensure(); err != nil {
		return model{}, nil, err
	}

	// Persist off the event loop so no keystroke blocks on fsync. Run closes it
	// once program.Run returns, so the final edit is flushed whatever the quit
	// path, and no Enqueue can race the Close. Edits that never reached disk
	// come back as the error ordo exits with.
	saver := data.NewSaver(store)
	var cursorSaver *data.CursorSaver
	var stateManager *data.StateManager
	var closeOnce sync.Once
	var closeErr error
	land := func() error {
		closeOnce.Do(func() {
			if cursorSaver != nil {
				cursorSaver.Close()
			}
			if stateManager != nil {
				stateManager.Close()
			}
			closeErr = saver.Close()
		})
		return closeErr
	}
	closeSession = land
	defer func() {
		if err != nil {
			err = errors.Join(err, land())
		}
	}()

	stateManager = data.NewStateManager(filepath.Dir(dataDir), workingDir)
	if err := stateManager.Load(); err != nil {
		return model{}, nil, err
	}
	// Folds, filters, open times and cursors land on a goroutine of their own, so a
	// slow disk never stalls a key; closeSession lands what is queued.
	stateManager.StartWriter()

	// Records the focused row as it moves, so the cursor is already on disk when
	// the process dies without running any exit code. Close flushes the last
	// interval, which covers every ordinary quit path.
	cursorSaver = data.NewCursorSaver(stateManager)

	projects, err := store.ListProjects()
	if err != nil {
		return model{}, nil, err
	}

	var project domain.Project
	startMode := modes.ModeNormal

	if len(projects) == 0 {
		project, err = store.InitDefault()
		if err != nil {
			return model{}, nil, err
		}
		_ = stateManager.SetProjectForDir(project.ID)
		projects = []domain.Project{project}
	} else if projectSelector != "" {
		project, err = store.LoadProject(projectSelector)
		if err != nil {
			if errors.Is(err, data.ErrProjectNotFound) {
				return model{}, nil, fmt.Errorf("project %q not found", projectSelector)
			}
			return model{}, nil, err
		}
		// --project opens a project for this session only: link the directory
		// when it has no link yet, but never override an existing one.
		linkDirIfUnset(stateManager, project.ID)
	} else if linkedID := stateManager.GetProjectForDir(); linkedID != "" {
		project, err = store.LoadProject(linkedID)
		if err != nil {
			if errors.Is(err, data.ErrProjectNotFound) {
				startMode = modes.ModeProjectPicker
			} else {
				return model{}, nil, err
			}
		} else {
			_ = stateManager.SetProjectForDir(project.ID)
		}
	} else {
		startMode = modes.ModeProjectPicker
	}

	if forcePicker {
		startMode = modes.ModeProjectPicker
	}

	foldState := loadFoldState(stateManager, project)
	filterState := loadFilterState(stateManager, project)
	expandDescriptions := cfgManager.Get().ExpandDescriptionsByDefault
	positions := rebuildPositions(project.Categories, &filterState, &foldState, expandDescriptions, "")
	initialSelection := findFirstTaskIndex(positions)
	selMgr := selection.NewManager(positions, initialSelection)
	modeMachine := modes.NewMachine(startMode)

	deps := NewDependencies(store, cfgManager, stateManager)
	deps.Attachments = attachments.NewStore(dataDir)
	deps.Saver = saver
	deps.CursorSaver = cursorSaver
	deps.setTaskCommands(taskCommands)
	m := model{
		project: project,
		ui:      NewUIState(selMgr, modeMachine),
		deps:    deps,
	}
	m.ui.Fold = foldState
	m.loadBoard()
	m.ui.Filter = filterState
	m.ui.Screen.ExpandDescriptions = expandDescriptions
	// Reopen on the row this project was last left on. Runs after the fold state
	// is in place so a cursor inside a folded category resolves to that
	// category's header rather than to a row that isn't rendered. The viewport
	// can only be centered on it once the terminal size arrives.
	m.applyStoredCursor()
	m.ui.Screen.PendingCenter = true
	if taskSelector != "" {
		if startMode == modes.ModeProjectPicker {
			return model{}, nil, errors.New("--task needs a project: pass --project")
		}
		if err := m.focusTask(taskSelector); err != nil {
			return model{}, nil, err
		}
	}

	if startMode == modes.ModeProjectPicker {
		ordered := orderProjects(projects)
		selected := 0
		for i, p := range ordered {
			if p.ID == project.ID {
				selected = i
				break
			}
		}
		m.ui.Picker = ProjectPickerState{
			projects:   ordered,
			selected:   selected,
			fullscreen: true,
		}
		m.ui.Picker.ensureVisible(m.pickerVisibleCount())
		if pickerQuery != "" && len(ordered) > 0 {
			m.ui.Picker.prefillFilter(pickerQuery, m.pickerVisibleCount())
		}
	}

	return m, closeSession, nil
}

func findFirstTaskIndex(positions []selection.Position) int {
	for i, pos := range positions {
		if pos.Kind == selection.FocusTask {
			return i
		}
	}
	if len(positions) > 0 {
		return 0
	}
	return -1
}
