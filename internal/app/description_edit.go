package app

import (
	"fmt"
	"math"
	"strings"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ilyasturki/ordo/internal/app/modes"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

// startDescriptionInlineEdit opens the in-app textarea editor for the task's
// description at (catIdx, taskIdx). Use this instead of an external editor.
func (m *model) startDescriptionInlineEdit(catIdx, taskIdx int) tea.Cmd {
	if catIdx < 0 || catIdx >= len(m.project.Categories()) {
		return nil
	}
	cat := &m.project.Categories()[catIdx]
	if taskIdx < 0 || taskIdx >= len(cat.Tasks) {
		return nil
	}
	task := cat.Tasks[taskIdx]

	ta := textarea.New()
	// Add ctrl-based bindings alongside the widget's alt-based defaults so the
	// description editor feels like a conventional text editor: ctrl+arrow jumps
	// by word, ctrl+backspace/ctrl+delete removes a word. The existing alt/emacs
	// bindings (alt+arrows, ctrl+w, ctrl+a/e, ctrl+k/u, ...) keep working.
	km := ta.KeyMap
	km.WordForward.SetKeys("alt+right", "alt+f", "ctrl+right")
	km.WordBackward.SetKeys("alt+left", "alt+b", "ctrl+left")
	km.DeleteWordForward.SetKeys("alt+delete", "alt+d", "ctrl+delete")
	km.DeleteWordBackward.SetKeys("alt+backspace", "ctrl+w", "ctrl+backspace")
	// Both run atotto, whose clipboard tools can't be killed.
	km.Paste.SetEnabled(false)
	km.CopySelection.SetEnabled(false)
	ta.KeyMap = km
	// descView draws the text and the cursor itself, so the widget's never show or blink.
	styles := ta.Styles()
	styles.Cursor.Blink = false
	ta.SetStyles(styles)
	ta.ShowLineNumbers = false
	ta.SetPromptFunc(0, func(textarea.PromptInfo) string { return "" })
	ta.CharLimit = 0
	ta.MaxContentHeight = math.MaxInt32
	ta.MaxHeight = descriptionWrapCache(strings.Count(task.Description, "\n") + 1)
	m.fitDescriptionEditor(&ta)
	ta.SetValue(task.Description)
	cmd := ta.Focus()
	ta.CursorEnd()
	ta, _ = ta.Update(nil)

	m.ui.DescriptionEdit = DescriptionEditState{
		textarea:      areaField{Model: ta},
		categoryIndex: catIdx,
		taskIndex:     taskIdx,
		original:      task.Description,
		creating:      task.Description == "",
	}
	if !m.ui.Modes.ToDescriptionEdit() {
		return nil
	}
	return cmd
}

// descriptionWrapCache is the MaxHeight to give a text of `lines` lines: the textarea sizes its wrap cache by it, and a cache smaller than the text re-wraps every line on every key.
func descriptionWrapCache(lines int) int { return max(400, 4*lines) }

// The modal's own rows: top and bottom borders.
const descriptionModalOwnRows = 2

const (
	descriptionModalMinRows = 6
	descriptionModalMaxRows = 16
	descriptionPageMaxWidth = 110
)

// descriptionTextSize is the text area's size: fixed for a screen, so focus and typing never move it.
func (m model) descriptionTextSize() (width, height int) {
	if m.ui.Screen.DescriptionFullPage {
		return max(min(m.ui.Screen.Width-4, descriptionPageMaxWidth), 10), max(m.ui.Screen.Height-4, 1)
	}
	rows := m.ui.Screen.Height - descriptionModalOwnRows - 2*descriptionDialogMargin - 2
	return m.dialogWidth(), min(max(rows, descriptionModalMinRows), descriptionModalMaxRows)
}

// A row of the list stays visible above and below the modal.
const descriptionDialogMargin = 1

func (m *model) fitDescriptionEditor(ta *textarea.Model) {
	width, height := m.descriptionTextSize()
	ta.SetWidth(width)
	ta.SetHeight(height)
}

// The modal's centred top.
func (m model) descriptionDialogTop() int {
	_, h := m.descriptionTextSize()
	return max(0, (m.ui.Screen.Height-h-descriptionModalOwnRows)/2)
}

func (m *model) handleDescriptionEditKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.ui.DescriptionEdit.paths.key(msg.String(), &m.ui.DescriptionEdit.textarea, &m.ui.DescriptionEdit.textarea.edits) {
		return m, nil
	}
	if m.ui.DescriptionEdit.menu {
		m.ui.DescriptionEdit.menu = false
		m.descriptionFormatKey(msg.String())
		return m, nil
	}
	if m.descriptionMarkdownKey(msg) {
		return m, nil
	}
	switch msg.String() {
	case "enter", "esc", "ctrl+s", "ctrl+enter":
		m.finishDescriptionEdit()
		return m, nil
	case "ctrl+v":
		return m, readClipboardForEditor(modes.ModeDescriptionEdit)
	case "ctrl+g":
		return m, m.startFieldExternalEdit()
	case "ctrl+shift+c":
		if ta := m.ui.DescriptionEdit.textarea; ta.HasSelection() {
			return m, m.copyToClipboard(ta.SelectedText(), "")
		}
		return m, nil
	case "shift+enter", "alt+enter":
		// Shift+Enter inserts a newline. Terminals disagree on its wire
		// encoding: kitty/ghostty send ESC+CR ("alt+enter"), Kitty-protocol
		// terminals a genuine "shift+enter". Accept both and forward a plain
		// Enter, which the textarea maps to its InsertNewline binding.
		msg = tea.KeyPressMsg{Code: tea.KeyEnter}
	}
	var cmd tea.Cmd
	ta := &m.ui.DescriptionEdit.textarea
	if want := descriptionWrapCache(ta.LineCount()); ta.MaxHeight < want {
		ta.MaxHeight = want
	}
	*ta, cmd = ta.Update(msg)
	return m, cmd
}

func (m *model) cancelDescriptionEdit() {
	wasCreating := m.ui.DescriptionEdit.creating
	taskID := m.descriptionEditTaskID()
	m.ui.DescriptionEdit = DescriptionEditState{}
	m.ui.Modes.ToNormal()
	m.ui.Screen.StatusMsg = ""
	// If we opened the editor for a task that had no description, the
	// FocusDescription row may not exist; restore selection to the parent task.
	if wasCreating && taskID != "" {
		m.selectRowOf(taskID)
	}
}

func (m *model) finishDescriptionEdit() {
	state := m.ui.DescriptionEdit
	if state.categoryIndex < 0 || state.categoryIndex >= len(m.project.Categories()) {
		m.cancelDescriptionEdit()
		return
	}
	cat := &m.project.Categories()[state.categoryIndex]
	if state.taskIndex < 0 || state.taskIndex >= len(cat.Tasks) {
		m.cancelDescriptionEdit()
		return
	}
	task := &cat.Tasks[state.taskIndex]
	taskID := task.ID

	newDesc := strings.Trim(strings.ReplaceAll(state.textarea.Value(), "\r\n", "\n"), "\n")
	if strings.TrimSpace(newDesc) == "" {
		newDesc = ""
	}

	if newDesc != state.original {
		m.recordHistory()
		task.Description = newDesc
		task.UpdatedAt = domain.NowTimestamp()
		m.storeTaskUpdate()
		switch {
		case state.original != "" && newDesc == "":
			m.ui.Screen.StatusMsg = "Description cleared"
		case state.original == "" && newDesc != "":
			m.ui.Screen.StatusMsg = "Description added"
		default:
			m.ui.Screen.StatusMsg = "Description updated"
		}
	} else {
		m.ui.Screen.StatusMsg = ""
	}

	m.ui.DescriptionEdit = DescriptionEditState{}
	m.ui.Modes.ToNormal()
	m.rebuildPositions()

	// Restore selection: prefer the description row if it still exists, else the task row.
	if newDesc != "" && m.ui.Screen.ExpandDescriptions {
		m.ui.Selection.SelectByPredicate(func(p selection.Position) bool {
			if p.Kind != selection.FocusDescription || p.CategoryIndex < 0 || p.CategoryIndex >= len(m.project.Categories()) {
				return false
			}
			c := m.project.Categories()[p.CategoryIndex]
			return p.TaskIndex >= 0 && p.TaskIndex < len(c.Tasks) && c.Tasks[p.TaskIndex].ID == taskID
		})
	} else {
		m.selectRowOf(taskID)
	}
	m.ensureVisible()
}

// selectRowOf puts the cursor on the row of the task or note id, not on its description.
func (m *model) selectRowOf(id string) {
	m.ui.Selection.SelectByPredicate(func(p selection.Position) bool {
		return (p.Kind == selection.FocusTask || p.Kind == selection.FocusSeparator) && p.ID == id
	})
}

func (m model) descriptionEditView() string {
	state := m.ui.DescriptionEdit
	ta := state.textarea.Model
	width, height := m.descriptionTextSize()
	value := ta.Value()
	layout := newDescLayout(value, ta.Width())
	cursorRow, cursorX := layout.locate(ta.Line(), ta.Column())
	top := descTop(ta.ScrollYOffset(), cursorRow, height, len(layout.rows))
	selFrom, selTo := -1, -1
	if from, to, ok := ta.Selection(); ok {
		selFrom, selTo = layout.offset(from.Row, from.Col), layout.offset(to.Row, to.Col)
	}
	body := descBody(layout, descMarks(value), top, height, ta.Width(), layout.offset(ta.Line(), ta.Column()), selFrom, selTo, true)

	title := "Edit Description"
	if state.creating {
		title = "Add Description"
	}
	title = ui.DialogTitleStyle.Render(title)
	full := m.ui.Screen.DescriptionFullPage
	pathRow, pathX := cursorRow-top, cursorX-ansi.StringWidth(state.paths.typed)

	var content string
	if full {
		content = m.descriptionPage(title, body, descPosition(ta.Line(), ta.Column()), wordCount(value))
		pathRow, pathX = pathRow+2, pathX+2
	} else {
		taskTitle := ansi.Truncate(m.descriptionEditTaskTitle(), max(width-ansi.StringWidth("Add Description · "), 1), "…")
		label := title + ui.MutedStyle.Render(" · "+taskTitle)
		content = descFrame(label, m.descriptionHints(width), body, width)
		pathRow, pathX = pathRow+1, pathX+2
	}
	if state.paths.open() {
		content = placePathList(content, &state.paths, pathRow, pathRow, max(pathX, 0), strings.Count(content, "\n")+1, lipgloss.Width(content))
	}
	return content
}

// descriptionPage is the editor over the whole screen: a header, the text between two rules, a footer.
func (m model) descriptionPage(title string, body []string, position string, words int) string {
	screen := m.ui.Screen.Width
	rule := ui.MutedStyle.Render(strings.Repeat("─", screen))
	taskTitle := ansi.Truncate(m.descriptionEditTaskTitle(), max(screen-24, 1), "…")
	lines := []string{"  " + title + ui.MutedStyle.Render(" · "+taskTitle), rule}
	for _, row := range body {
		lines = append(lines, "  "+row)
	}
	status := ui.MutedStyle.Render(fmt.Sprintf("%s · %d words", position, words))
	lines = append(lines, rule, "  "+ui.SplitRow(m.descriptionHints(screen-4-ansi.StringWidth(status)-2), status, screen-4))
	return strings.Join(lines, "\n")
}

func (m model) descriptionHints(width int) string {
	if m.ui.DescriptionEdit.menu {
		return ui.RenderHintsToWidth([]ui.Hint{
			{Key: "b", Label: "bold"}, {Key: "i", Label: "italic"}, {Key: "c", Label: "code"}, {Key: "k", Label: "link"},
			{Key: "1-3", Label: "heading"}, {Key: "-", Label: "list"}, {Key: "esc", Label: "cancel"},
		}, width)
	}
	if m.ui.Screen.DescriptionFullPage {
		return ui.RenderHintsToWidth([]ui.Hint{
			{Key: "enter/esc", Label: "save"},
			{Key: "shift+enter", Label: "newline"},
			{Key: "ctrl+o", Label: "format"},
			{Key: "tab", Label: "indent"},
			{Key: "alt+x", Label: "check"},
			{Key: "ctrl+g", Label: "nvim"},
			{Key: "ctrl+l", Label: "dialog"},
		}, width)
	}
	return ui.RenderHintsToWidth([]ui.Hint{
		{Key: "enter", Label: "save"},
		{Key: "shift+enter", Label: "newline"},
		{Key: "ctrl+o", Label: "format"},
		{Key: "ctrl+l", Label: "page"},
	}, width-1)
}

func (m model) descriptionEditTask() (domain.Task, bool) {
	s := m.ui.DescriptionEdit
	if s.categoryIndex < 0 || s.categoryIndex >= len(m.project.Categories()) {
		return domain.Task{}, false
	}
	cat := m.project.Categories()[s.categoryIndex]
	if s.taskIndex < 0 || s.taskIndex >= len(cat.Tasks) {
		return domain.Task{}, false
	}
	return cat.Tasks[s.taskIndex], true
}

func (m model) descriptionEditTaskTitle() string {
	task, _ := m.descriptionEditTask()
	return task.Title
}

func (m *model) descriptionEditTaskID() string {
	task, _ := m.descriptionEditTask()
	return task.ID
}
