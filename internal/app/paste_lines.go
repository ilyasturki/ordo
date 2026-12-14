package app

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/ilyasturki/ordo/internal/app/modes"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/attachments"
	"github.com/ilyasturki/ordo/internal/clipboard"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

// kind is a domain row kind, empty for a task; an untitled separator is a bare rule; depth counts the rows above it sits under.
type pastedRow struct {
	title       string
	status      string
	kind        string
	depth       int
	description string
}

func (r pastedRow) line() bool { return r.kind != "" }

var (
	bulletPattern = regexp.MustCompile(`^\s*(?:[-*+•]|\d+[.)])\s+`)
	// The markers are the ones the app's own markdown copy writes.
	checkboxPattern = regexp.MustCompile(`^\s*\[([ xX~-])\]\s*`)
	headingPattern  = regexp.MustCompile(`^\s*#{1,6}\s+`)
	rulePattern     = regexp.MustCompile(`^\s*(?:-{3,}|\*{3,}|_{3,})\s*$`)
	notePattern     = regexp.MustCompile(`^\s*>\s?`)
)

func splitPasteLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.Split(strings.ReplaceAll(text, "\r", "\n"), "\n")
}

func isListItem(line string) bool {
	return bulletPattern.MatchString(line) || checkboxPattern.MatchString(line)
}

func indentOf(line string) int {
	return len(line) - len(strings.TrimLeft(line, " \t"))
}

// An indented list item stays a row of its own, and so does a quote less than four columns in: a note under the row.
func continuesDescription(line string, parentIndent int) bool {
	indent := indentOf(line)
	if notePattern.MatchString(line) && indent < parentIndent+4 {
		return false
	}
	return indent > parentIndent && !isListItem(line)
}

func parsePastedRows(text string) []pastedRow {
	lines := splitPasteLines(text)
	// Bare lines standing beside list items are the separators that group them;
	// headings and rules say nothing about the shape of the rest.
	hasMarked := false
	for _, line := range lines {
		if rulePattern.MatchString(line) || headingPattern.MatchString(line) {
			continue
		}
		if body, _, marked := parseItem(line); marked && body != "" {
			hasMarked = true
			break
		}
	}

	var rows []pastedRow
	var desc []string
	parentIndent := -1
	// Indents of the rows the next one can sit under, emptied by a separator.
	var open []int
	depthAt := func(indent int) int {
		for len(open) > 0 && open[len(open)-1] >= indent {
			open = open[:len(open)-1]
		}
		open = append(open, indent)
		return len(open) - 1
	}
	flush := func() {
		if len(desc) > 0 {
			rows[len(rows)-1].description = dedentLines(desc)
		}
		desc = nil
	}
	for _, raw := range lines {
		if strings.TrimSpace(raw) == "" {
			if desc != nil {
				desc = append(desc, "")
			}
			continue
		}
		if parentIndent >= 0 && continuesDescription(raw, parentIndent) {
			desc = append(desc, raw)
			continue
		}
		flush()
		parentIndent = -1

		if rulePattern.MatchString(raw) {
			rows = append(rows, pastedRow{kind: domain.KindSeparator})
			open = nil
			continue
		}
		if m := headingPattern.FindString(raw); m != "" {
			label := strings.Clone(strings.TrimSpace(raw[len(m):]))
			rows = append(rows, pastedRow{title: label, kind: domain.KindSeparator})
			open = nil
			continue
		}
		if m := notePattern.FindString(raw); m != "" {
			if text := strings.TrimSpace(raw[len(m):]); text != "" {
				rows = append(rows, pastedRow{title: strings.Clone(text), kind: domain.KindNote, depth: depthAt(indentOf(raw))})
			}
			continue
		}

		body, status, marked := parseItem(raw)
		if body == "" {
			continue
		}
		body = strings.Clone(body)
		if !marked && hasMarked {
			rows = append(rows, pastedRow{title: body, kind: domain.KindSeparator})
			open = nil
			continue
		}
		indent := indentOf(raw)
		rows = append(rows, pastedRow{title: body, status: status, depth: depthAt(indent)})
		parentIndent = indent
	}
	flush()
	return rows
}

func parseItem(raw string) (body, status string, marked bool) {
	body = raw
	if m := bulletPattern.FindString(body); m != "" {
		body = body[len(m):]
		marked = true
	}
	status = domain.StatusTodo
	if m := checkboxPattern.FindStringSubmatch(body); m != nil {
		body = body[len(m[0]):]
		marked = true
		switch m[1] {
		case "x", "X":
			status = domain.StatusCompleted
		case "~":
			status = domain.StatusInProgress
		case "-":
			status = domain.StatusCancelled
		}
	}
	return strings.TrimSpace(body), status, marked
}

func dedentLines(lines []string) string {
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	common := -1
	for _, l := range lines {
		if l != "" && (common < 0 || indentOf(l) < common) {
			common = indentOf(l)
		}
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		if l != "" {
			out[i] = strings.TrimRight(l[common:], " \t")
		}
	}
	return strings.Clone(strings.Join(out, "\n"))
}

func newTaskForRow(row pastedRow) (domain.Task, error) {
	if row.line() {
		return domain.NewLine(row.kind, row.title)
	}
	task, err := domain.NewTask(row.title)
	if err != nil {
		return domain.Task{}, err
	}
	_ = task.SetStatus(row.status)
	task.Description = row.description
	return task, nil
}

// tasks[i] is built from rows[i]; parentID holds the leading rows that sit under something.
func linkRows(tasks []domain.Task, rows []pastedRow, parentID string) {
	var open []string
	if parentID != "" {
		open = []string{parentID}
	}
	for i := range tasks {
		if !tasks[i].Nests() {
			open = nil
			continue
		}
		depth := rows[i].depth
		if depth == 0 {
			open = nil
		}
		depth = min(depth, len(open))
		if depth > 0 {
			tasks[i].ParentID = open[depth-1]
		}
		open = append(open[:depth], tasks[i].ID)
	}
}

func describeRows(rows []pastedRow, withDescriptions bool) string {
	tasks, subtasks, seps, notes, descs := 0, 0, 0, 0, 0
	for _, r := range rows {
		switch {
		case r.kind == domain.KindSeparator:
			seps++
		case r.kind == domain.KindNote:
			notes++
		case r.depth > 0:
			subtasks++
		default:
			tasks++
		}
		if !r.line() && r.description != "" {
			descs++
		}
	}
	var parts []string
	if tasks > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", tasks, plural(tasks, "task", "tasks")))
	}
	if subtasks > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", subtasks, plural(subtasks, "subtask", "subtasks")))
	}
	if seps > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", seps, plural(seps, "separator", "separators")))
	}
	if notes > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", notes, plural(notes, "note", "notes")))
	}
	if withDescriptions && descs > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", descs, plural(descs, "description", "descriptions")))
	}
	return strings.Join(parts, ", ")
}

func pastedRowsSummary(rows []pastedRow) string {
	if len(rows) == 0 {
		return "Pasted"
	}
	return "Added " + describeRows(rows, false)
}

// pasteLinesInEdit turns a multi-line paste made in the inline task editor into
// a batch insert. Reports false so the paste falls back to the plain
// single-line input path.
func (m *model) pasteLinesInEdit(text string) bool {
	if !m.ui.Modes.IsEdit() || m.ui.Edit.itemType != selection.FocusTask {
		return false
	}
	rows := parsePastedRows(text)
	if !pasteNeedsChooser(rows) {
		return false
	}
	pos, ok := m.selectedPosition()
	if !ok || pos.Kind != selection.FocusTask {
		return false
	}

	adding := m.ui.Edit.isAdding
	typed := strings.TrimSpace(m.ui.Edit.input.Value())
	fold := adding || !rows[0].line()
	rest := rows
	if fold {
		if typed != "" {
			rows[0].title = strings.TrimSpace(typed + " " + rows[0].title)
		}
		rest = rows[1:]
	}

	// Mint up front: a mid-loop ID failure must not leave a half-inserted batch.
	newRows := make([]domain.Task, 0, len(rest))
	for _, row := range rest {
		task, err := newTaskForRow(row)
		if err != nil {
			m.ui.Screen.StatusMsg = "Failed to create task ID"
			return true
		}
		newRows = append(newRows, task)
	}

	// Adding already recorded its snapshot; editing records its own here.
	if !adding {
		m.recordHistory()
	}

	ci := pos.CategoryIndex
	cat := m.project.Categories()[ci]
	idx := pos.TaskIndex
	if adding && rows[0].kind == domain.KindSeparator {
		for cat.Tasks[idx].ParentID != cat.ID {
			out, err := cat.OutdentTasks(idx, idx+1)
			if err != nil {
				break
			}
			idx = out
		}
	}
	edited := &cat.Tasks[idx]
	switch {
	case adding:
		edited.Title = rows[0].title
		if rows[0].line() {
			edited.Kind = rows[0].kind
			edited.Status = ""
		} else {
			_ = edited.SetStatus(rows[0].status)
		}
	case fold:
		edited.Title = rows[0].title
	case typed != "":
		edited.Title = typed
	}
	if fold {
		edited.Description = operations.JoinDescription(edited.Description, rows[0].description)
	}
	edited.UpdatedAt = domain.NowTimestamp()
	editedID, parentID := edited.ID, edited.ParentID
	if parentID == cat.ID {
		parentID = ""
	}
	settles := parentID != "" || !edited.IsTask()
	last := editedID
	at := domain.BlockEnd(cat.Tasks, idx)
	if fold && edited.Nests() {
		linkRows(newRows, rest, editedID)
	} else {
		linkRows(newRows, rest, "")
	}
	own := 0
	for own < len(newRows) && newRows[own].ParentID != "" {
		own++
	}
	m.project.InsertTasks(ci, at, newRows[:own])
	at += own
	beside := newRows[own:]
	if settles {
		at = operations.SettleTasks(cat.ID, m.project.Categories()[ci].Tasks, beside, at, parentID)
	}
	m.project.InsertTasks(ci, at, beside)
	m.project.Tasks[cat.Index].UpdatedAt = domain.NowTimestamp()
	if own > 0 {
		m.revealChildrenOf(editedID)
	}

	if len(newRows) > 0 {
		last = newRows[len(newRows)-1].ID
	}
	m.ui.Modes.ToNormal()
	m.ui.Edit.reset()
	m.rebuildPositions()
	m.selectTaskLevelRow(last)
	m.ensureVisible()
	m.storeTaskUpdate()
	added := rest
	if adding {
		added = rows
	}
	m.ui.Screen.StatusMsg = pastedRowsSummary(added)
	return true
}

type clipboardLinesMsg struct {
	text  string
	image []byte
	paths []string
	err   error
}

func readClipboardLines() tea.Cmd {
	return func() tea.Msg {
		c, err := clipboard.Read()
		return clipboardLinesMsg{text: c.Text, image: c.Image, paths: c.Paths, err: err}
	}
}

// editorClipboardMsg answers a ctrl+v made in the editor of mode.
type editorClipboardMsg struct {
	mode  modes.Mode
	text  string
	image []byte
	paths []string
	err   error
}

func readClipboardForEditor(mode modes.Mode) tea.Cmd {
	return func() tea.Msg {
		c, err := clipboard.Read()
		return editorClipboardMsg{mode: mode, text: c.Text, image: c.Image, paths: c.Paths, err: err}
	}
}

const clipboardHoldsImage = "The clipboard holds an image"

// clipboardReadFailure tells a clipboard nothing can read from one that holds
// nothing: the tools exit non-zero on an empty clipboard too.
func clipboardReadFailure(err error) string {
	switch {
	case errors.Is(err, clipboard.ErrNoBackend) || errors.Is(err, clipboard.ErrTimeout):
		return "Can't read the clipboard: paste with the terminal instead"
	case errors.Is(err, clipboard.ErrNotText):
		return "The clipboard holds no text"
	case errors.Is(err, clipboard.ErrTooLarge):
		return fmt.Sprintf("The clipboard's image is over %d MB: not attached", attachments.MaxSize>>20)
	}
	return "Nothing to paste"
}

// Only the description editor takes an image; the others say what's there.
func (m *model) handleEditorClipboard(msg editorClipboardMsg) tea.Cmd {
	if m.ui.Modes.Current() != msg.mode {
		return nil
	}
	inDescription := msg.mode == modes.ModeDescriptionEdit
	switch {
	case msg.image != nil && inDescription:
		return m.attachImagesInEditor([]pendingImage{clipboardImage(msg.image)})
	case msg.image != nil:
		m.ui.Screen.StatusMsg = clipboardHoldsImage
		return nil
	case msg.err != nil:
		m.ui.Screen.StatusMsg = clipboardReadFailure(msg.err)
		return nil
	case inDescription && allImageFiles(msg.paths):
		return m.attachImagesInEditor(imageFiles(msg.paths))
	}
	return m.handlePaste(msg.text)
}

// retiresCopy: the clipboard held newer text than the app's copy, which the
// paste drops in its own undo step.
func (m *model) pasteText(text string, retiresCopy bool) {
	rows := parsePastedRows(text)
	if len(rows) == 0 {
		m.ui.Screen.StatusMsg = "Nothing to paste"
		return
	}
	if pasteNeedsChooser(rows) {
		m.openPasteChooser(text, rows, retiresCopy)
		return
	}
	m.insertPastedRows(rows, retiresCopy)
}

func (m *model) insertPastedRows(rows []pastedRow, retiresCopy bool) {
	catIndex, taskIndex, parentID, ok := m.pasteDestination()
	if !ok {
		m.ui.Screen.StatusMsg = "No category to paste into"
		return
	}

	newRows := make([]domain.Task, 0, len(rows))
	for _, row := range rows {
		task, err := newTaskForRow(row)
		if err != nil {
			m.ui.Screen.StatusMsg = "Failed to create task ID"
			return
		}
		newRows = append(newRows, task)
	}

	m.recordHistory()
	if retiresCopy {
		m.ui.Clipboard = ClipboardState{}
	}
	linkRows(newRows, rows, "")
	cat := m.project.Categories()[catIndex]
	taskIndex = operations.SettleTasks(cat.ID, cat.Tasks, newRows, taskIndex, parentID)
	m.project.InsertTasks(catIndex, taskIndex, newRows)
	m.project.Tasks[cat.Index].UpdatedAt = domain.NowTimestamp()

	m.rebuildPositions()
	m.selectTaskLevelRow(newRows[len(newRows)-1].ID)
	m.ensureVisible()
	m.storeTaskUpdate()
	m.ui.Screen.StatusMsg = pastedRowsSummary(rows)
}
