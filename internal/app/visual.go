package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/attachments"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/export"
	"github.com/ilyasturki/ordo/internal/operations"
)

// visualTaskLevel reports whether kind is a row that belongs to the visual domain: a
// task, a separator, a note or an expanded description row. Any of them caught in the
// range (or chosen as an endpoint) highlights and travels with the block.
func visualTaskLevel(kind selection.FocusKind) bool {
	return kind == selection.FocusTask || kind == selection.FocusSeparator || kind == selection.FocusDescription
}

// visualRoundUpPositions maps each description row in a visual selection to
// its parent task and drops the duplicate that appears when a task and its
// description are both in range — structural operations (delete, cut, move,
// tags) act on whole tasks, so the pair counts once. A description whose
// parent sits above the range still pulls that task in ("round up").
// Separators pass through untouched.
func visualRoundUpPositions(tasks []domain.Task, positions []selection.Position) []selection.Position {
	out := make([]selection.Position, 0, len(positions))
	seen := make(map[int]struct{}, len(positions))
	for _, p := range positions {
		if p.Kind == selection.FocusDescription {
			p.Kind = rowFocus(tasks[p.Row])
		}
		if _, dup := seen[p.Row]; dup {
			continue
		}
		seen[p.Row] = struct{}{}
		out = append(out, p)
	}
	return out
}

// countRealTasks returns how many of the positions are real tasks, ignoring any
// separators swept into a task-level range — so status counts report the number
// of tasks the user acted on rather than the raw row span.
func countRealTasks(positions []selection.Position) int {
	n := 0
	for _, p := range positions {
		if p.Kind == selection.FocusTask {
			n++
		}
	}
	return n
}

// inVisualDomain reports whether row p belongs to the visual selection.
func (m model) inVisualDomain(p selection.Position) bool {
	return visualTaskLevel(p.Kind) && !m.offBoard(p)
}

func (m *model) enterVisualMode() {
	if !m.ui.Modes.IsNormal() {
		return
	}
	pos, ok := m.selectedPosition()
	if !ok || pos.Kind == selection.FocusProject {
		m.ui.Screen.StatusMsg = "Visual mode doesn't work on the project row"
		return
	}
	if hiddenRowKind(pos.Kind) {
		m.ui.Screen.StatusMsg = "Visual mode starts on a row"
		return
	}
	if !m.ui.Modes.ToVisual() {
		return
	}
	m.ui.Visual = VisualState{
		Active:              true,
		AnchorTaskID:        pos.ID,
		AnchorOnDescription: pos.Kind == selection.FocusDescription,
	}
}

func (m *model) exitVisualMode() {
	m.ui.Visual = VisualState{}
	m.ui.Modes.ToNormal()
}

// dropEmptyVisual ends visual mode once nothing on screen is selected, whatever hid its rows.
func (m *model) dropEmptyVisual() {
	if !m.ui.Modes.IsVisual() || len(m.visualSelectedPositions()) > 0 {
		return
	}
	m.exitVisualMode()
	if m.ui.Screen.StatusMsg == "" {
		m.ui.Screen.StatusMsg = "Visual mode off: its rows are hidden"
	}
}

// visualSwap exchanges the anchor and cursor positions, leaving the covered
// range unchanged. Useful for extending the selection from the other end.
func (m *model) visualSwap() {
	if !m.ui.Visual.Active {
		return
	}
	anchorIdx := m.resolveVisualAnchor()
	if anchorIdx < 0 {
		return
	}
	cursorIdx := m.ui.Selection.Selected()
	if anchorIdx == cursorIdx {
		return
	}
	positions := m.ui.Selection.Positions()
	if cursorIdx < 0 || cursorIdx >= len(positions) {
		return
	}
	curPos := positions[cursorIdx]
	if !visualTaskLevel(curPos.Kind) {
		return
	}
	m.ui.Visual.AnchorTaskID = curPos.ID
	m.ui.Visual.AnchorOnDescription = curPos.Kind == selection.FocusDescription
	m.ui.Selection.MoveTo(anchorIdx)
	m.ensureVisible()
}

func (m *model) visualMoveCursor(delta int) {
	if !m.ui.Visual.Active {
		return
	}
	positions := m.ui.Selection.Positions()
	if len(positions) == 0 {
		return
	}
	cur := m.ui.Selection.Selected()
	step := 1
	if delta < 0 {
		step = -1
	}
	lo, hi := 0, len(positions)-1
	if m.boardOn() {
		cols := m.boardColumns()
		col := cols[m.cursorColumn(cols)]
		lo, hi = col.first(), col.last()
	}
	for i := 0; i < abs(delta); i++ {
		next := nextVisualPosition(positions, cur, step, m.inVisualDomain)
		if next == cur || next < lo || next > hi {
			break
		}
		cur = next
	}
	m.ui.Selection.MoveTo(cur)
	m.ensureVisible()
}

func nextVisualPosition(positions []selection.Position, from, step int, inDomain func(selection.Position) bool) int {
	i := from + step
	for i >= 0 && i < len(positions) {
		if inDomain(positions[i]) {
			return i
		}
		i += step
	}
	return from
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func (m model) visualRange() (lo, hi int, active bool) {
	if !m.ui.Visual.Active {
		return 0, 0, false
	}
	a := m.resolveVisualAnchor()
	if a < 0 {
		return 0, 0, false
	}
	b := m.ui.Selection.Selected()
	if a > b {
		a, b = b, a
	}
	return a, b, true
}

// resolveVisualAnchor finds the current position index of the visual anchor by
// its stable ID. Returns -1 if the anchor item no longer exists in the position
// list (e.g., it was deleted or filtered out). IDs are unique project-wide, so the
// anchor keeps resolving even after its row moves.
func (m model) resolveVisualAnchor() int {
	for i, p := range m.ui.Selection.Positions() {
		// A task row and its description row share the task's ID, so the
		// description flag disambiguates which of the two the anchor sits on.
		if m.inVisualDomain(p) && (p.Kind == selection.FocusDescription) == m.ui.Visual.AnchorOnDescription && p.ID == m.ui.Visual.AnchorTaskID {
			return i
		}
	}
	return -1
}

func (m model) visualSelectedPositions() []selection.Position {
	lo, hi, active := m.visualRange()
	if !active {
		return nil
	}
	positions := m.ui.Selection.Positions()
	var result []selection.Position
	for i := lo; i <= hi && i < len(positions); i++ {
		if m.inVisualDomain(positions[i]) {
			result = append(result, positions[i])
		}
	}
	return result
}

func (m model) isInVisualRange(index int) bool {
	lo, hi, active := m.visualRange()
	if !active {
		return false
	}
	if index < lo || index > hi {
		return false
	}
	positions := m.ui.Selection.Positions()
	if index < 0 || index >= len(positions) {
		return false
	}
	return m.inVisualDomain(positions[index])
}

func (m *model) visualCopyBullets() tea.Cmd {
	selPositions := m.visualSelectedPositions()
	if len(selPositions) == 0 {
		m.exitVisualMode()
		return nil
	}
	text := m.visualMarkdownText(selPositions, false)
	m.stashVisualClipboard(selPositions, false, text)
	m.exitVisualMode()
	return m.copyToClipboard(text, "")
}

func (m *model) visualCopyChecklist() tea.Cmd {
	selPositions := m.visualSelectedPositions()
	if len(selPositions) == 0 {
		m.exitVisualMode()
		return nil
	}
	text := m.visualMarkdownText(selPositions, true)
	m.stashVisualClipboard(selPositions, false, text)
	m.exitVisualMode()
	return m.copyToClipboard(text, "")
}

// visualMarkdownText renders the selection as a markdown list — a bullet per
// task ("- [ ]"/"- [x]" instead when checkboxes is set), with a selected
// description row's body indented under its parent's item. A separator is the
// exporter's unindented line, so pasting the text anywhere rebuilds it.
func (m model) visualMarkdownText(selPositions []selection.Position, checkboxes bool) string {
	tasks := m.project.Tasks
	picked := make(map[string]bool)
	described := make(map[string]bool)
	left := make(map[string]bool)
	for _, pos := range selPositions {
		switch pos.Kind {
		case selection.FocusTask, selection.FocusSeparator:
			picked[pos.ID] = true
			if headed(tasks, pos.Row) {
				bare := !checkboxes && topNote(tasks[pos.Row])
				for _, t := range domain.Subtree(tasks, pos.Row) {
					if bare && t.ID != pos.ID {
						left[t.ID] = true
						continue
					}
					picked[t.ID] = true
				}
			}
		case selection.FocusDescription:
			described[pos.ID] = true
		}
	}
	for _, pos := range selPositions {
		delete(left, pos.ID)
	}
	parents := make(map[string]bool, len(tasks))
	for _, t := range tasks {
		parents[t.ID] = t.IsTask()
	}
	absolute := m.deps.Attachments.Absolute
	var lines []string
	for _, task := range m.visualTaskRows(selPositions) {
		if left[task.ID] {
			continue
		}
		if !task.IsTask() {
			line := export.LineMarkdown(task)
			if !checkboxes && topNote(task) {
				line = task.Title
			}
			lines = append(lines, line)
			if described[task.ID] {
				lines = append(lines, "  "+strings.ReplaceAll(absolute(task.Description), "\n", "\n  "))
			}
			continue
		}
		indent := ""
		if picked[task.ParentID] && parents[task.ParentID] {
			indent = "  "
		}
		body := indent + "  "
		listed := picked[task.ID] || indent != ""
		if listed {
			task.Title = absolute(task.Title)
			lines = append(lines, indent+markdownItem(task, checkboxes))
		}
		switch {
		case described[task.ID]:
			lines = append(lines, body+strings.ReplaceAll(absolute(task.Description), "\n", "\n"+body))
		case listed:
			for _, line := range m.imageLines(task.Description) {
				lines = append(lines, body+line)
			}
		}
	}
	return strings.Join(lines, "\n")
}

func (m model) imageLines(description string) []string {
	store := m.deps.Attachments
	if store == nil {
		return nil
	}
	var lines []string
	for _, ref := range attachments.Refs(description) {
		if path, ok := store.Path(ref.Target); ok {
			lines = append(lines, attachments.Line(ref.Name, path))
		}
	}
	return lines
}

func markdownItem(task domain.Task, checkboxes bool) string {
	if !checkboxes {
		return "- " + task.Title
	}
	mark := " "
	if task.Status == domain.StatusCompleted {
		mark = "x"
	}
	return fmt.Sprintf("- [%s] %s", mark, task.Title)
}

func (m model) visualTaskRows(selPositions []selection.Position) []domain.Task {
	tasks := m.project.Tasks
	seen := make(map[string]bool)
	var rows []domain.Task
	for _, pos := range visualRoundUpPositions(tasks, selPositions) {
		b := blockOf(tasks, pos.Row)
		shown := filterRows(b, &m.ui.Filter)
		peeking := m.ui.Filter.peeks(b.head.ID)
		for i := pos.Row; i < domain.BlockEnd(tasks, pos.Row); i++ {
			if t := tasks[i]; !seen[t.ID] && (i == pos.Row || peeking || shown[b.index(i)]) {
				seen[t.ID] = true
				rows = append(rows, t)
			}
		}
	}
	return rows
}

func (m *model) stashVisualClipboard(selPositions []selection.Position, isCut bool, text string) {
	if len(selPositions) == 0 {
		return
	}
	m.ui.TagCopiedLast = false
	// Task-level: stash the tasks and any interleaved separators so a paste
	// reproduces the block, dividers and all.
	tasks := m.visualTaskRows(selPositions)
	ids := make([]string, len(tasks))
	for i, t := range tasks {
		ids[i] = t.ID
	}
	m.ui.Clipboard = ClipboardState{Tasks: tasks, TaskIDs: ids, IsCut: isCut, Text: text, Written: true}
	m.ui.Clipboard.Source, m.ui.Clipboard.SourceName = m.cutSource(isCut)
}

func (m *model) cutSource(isCut bool) (string, string) {
	if !isCut {
		return "", ""
	}
	return m.project.ID, m.project.Name
}

// visualCycleStatus sets every task in the visual selection to a single shared
// next status, stepped from the first selected task so repeated presses walk
// the whole block through the cycle together (reverse walks it backwards).
// Separators carry no status and are skipped; description rows round up to
// their parent task. Stays in visual mode.
func (m *model) visualCycleStatus(reverse bool) {
	selPositions := visualTaskPositions(m.project.Tasks, m.visualSelectedPositions())
	if len(selPositions) == 0 {
		return
	}
	m.recordHistory()
	ids := positionIDs(selPositions)
	next, changed, err := operations.CycleStatus(&m.project, ids, reverse)
	if !m.applied(err) {
		return
	}
	m.storeTaskUpdate()
	m.holdFilteredOut(ids)
	m.ui.Screen.StatusMsg = fmt.Sprintf("Set %d %s to %s", changed, plural(changed, "task", "tasks"), formatStatusLabel(next))
}

func (m *model) visualPriority(up bool) {
	selPositions := visualTaskPositions(m.project.Tasks, m.visualSelectedPositions())
	if len(selPositions) == 0 {
		return
	}
	m.recordHistory()
	ids := positionIDs(selPositions)
	changed := 0
	for _, id := range ids {
		if operations.StepPriority(&m.project, id, up) == nil {
			changed++
		}
	}
	err := error(nil)
	if changed == 0 {
		err = operations.ErrNoChange
	}
	if m.applied(err) {
		m.storeTaskUpdate()
		m.holdFilteredOut(ids)
	}
}

func (m *model) visualDelete() {
	selPositions := m.visualSelectedPositions()
	if len(selPositions) == 0 {
		m.exitVisualMode()
		return
	}
	state := ConfirmDeleteState{Kind: ConfirmDeleteVisualRange, Cursor: m.visualDeleteCursor()}
	for _, t := range m.visualTaskRows(selPositions) {
		state.TaskIDs = append(state.TaskIDs, t.ID)
	}
	m.exitVisualMode()
	m.ui.ConfirmDelete = state
	m.ui.Modes.ToConfirmDelete()
}

// A range starting on a description row also deletes its parent, one row up.
func (m model) visualDeleteCursor() int {
	lo, _, _ := m.visualRange()
	positions := m.ui.Selection.Positions()
	if lo > 0 && lo < len(positions) && positions[lo].Kind == selection.FocusDescription {
		lo--
	}
	return lo
}

func (m *model) confirmDeleteVisualRange() {
	cursor := m.ui.ConfirmDelete.Cursor
	taskIDs := m.ui.ConfirmDelete.TaskIDs
	m.ui.ConfirmDelete.reset()
	m.ui.Modes.ToNormal()

	m.recordHistory()
	rows, _ := operations.DeleteTasks(&m.project, taskIDs, false)
	if len(rows) == 0 {
		m.discardLastHistory()
		return
	}
	m.rebuildAndClamp()
	m.ui.Selection.SetSelected(cursor)
	m.ensureVisible()
	m.storeTaskUpdate()
	m.ui.Screen.StatusMsg = "Deleted " + rowCount(len(rows))
}

// visualMoveDown/visualMoveUp shift the visual selection block one row through
// the shared engine in move.go, mirroring the single-row J/K behavior.
func (m *model) visualMoveDown() {
	m.visualShift(+1)
}

func (m *model) visualMoveUp() {
	m.visualShift(-1)
}

func (m *model) visualShift(dir int) {
	if ids := m.visualTaskIDs(); len(ids) > 0 {
		m.shiftTasks(ids, dir)
	}
}

// visualTaskIDs lists the selection's rows, a description standing for its task, for J/K and >/<.
func (m *model) visualTaskIDs() []string {
	var ids []string
	for _, p := range visualRoundUpPositions(m.project.Tasks, m.visualSelectedPositions()) {
		ids = append(ids, p.ID)
	}
	return ids
}

func (m *model) selectTaskLevelRow(id string) {
	if id == "" {
		return
	}
	m.ui.Selection.SelectByPredicate(func(p selection.Position) bool {
		if !visualTaskLevel(p.Kind) || p.Kind == selection.FocusDescription {
			return false
		}
		return p.ID == id
	})
}

func (m *model) visualCut() tea.Cmd {
	raw := m.visualSelectedPositions()
	selPositions := visualRoundUpPositions(m.project.Tasks, raw)
	if len(selPositions) == 0 {
		m.exitVisualMode()
		return nil
	}
	text := m.visualMarkdownText(raw, false)
	m.stashVisualClipboard(selPositions, true, text)
	n := len(m.ui.Clipboard.Tasks)
	status := "Cut: " + rowCount(n) + ", p moves " + plural(n, "it", "them") + " here, esc cancels"
	m.ui.Screen.StatusMsg = status
	m.exitVisualMode()
	return m.writeClipboard(clipboardResultMsg{text: text, status: status})
}

func plural(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

func halfPageStep(availHeight int) int {
	step := availHeight / 2
	if step < 1 {
		return 1
	}
	return step
}

func (m model) handleVisualKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "v", "q":
		m.exitVisualMode()
		return m, nil
	case "j", "down":
		m.visualMoveCursor(1)
		return m, nil
	case "k", "up":
		m.visualMoveCursor(-1)
		return m, nil
	case "J":
		m.visualMoveDown()
		return m, nil
	case "shift+right":
		m.visualCarry(1)
		return m, nil
	case "shift+left":
		m.visualCarry(-1)
		return m, nil
	case "L":
		m.visualNestOrCarry(true)
		return m, nil
	case "H":
		m.visualNestOrCarry(false)
		return m, nil
	case ">":
		m.visualNest(true)
		return m, nil
	case "<":
		m.visualNest(false)
		return m, nil
	case "K":
		m.visualMoveUp()
		return m, nil
	case "ctrl+d":
		m.visualMoveCursor(halfPageStep(m.availableHeight()))
		return m, nil
	case "ctrl+u":
		m.visualMoveCursor(-halfPageStep(m.availableHeight()))
		return m, nil
	case "ctrl+f":
		m.visualMoveCursor(m.availableHeight())
		return m, nil
	case "ctrl+b":
		m.visualMoveCursor(-m.availableHeight())
		return m, nil
	case "G":
		m.visualMoveCursor(len(m.ui.Selection.Positions()))
		return m, nil
	case "g":
		m.visualMoveCursor(-len(m.ui.Selection.Positions()))
		return m, nil
	case "o", "O":
		m.visualSwap()
		return m, nil
	case "y":
		return m, m.visualCopyBullets()
	case "Y":
		return m, m.visualCopyChecklist()
	case "x":
		return m, m.visualCut()
	case "d":
		m.visualDelete()
		return m, nil
	case "space":
		m.visualCycleStatus(false)
		return m, nil
	case "shift+space":
		m.visualCycleStatus(true)
		return m, nil
	case "t":
		m.visualCycleTag()
		return m, nil
	case "T":
		m.visualStartTagEdit()
		return m, nil
	case "c":
		m.visualConvert()
		return m, nil
	case "p":
		m.visualPasteTag()
		return m, nil
	case "m":
		m.visualMove()
		return m, nil
	case "M":
		m.visualMoveAway()
		return m, nil
	case "l", "ctrl+a":
		m.visualPriority(true)
		return m, nil
	case "h", "ctrl+x":
		m.visualPriority(false)
		return m, nil
	}
	return m, nil
}
