package app

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
	"github.com/ilyasturki/ordo/internal/ui"
)

const noMoveTarget = "No other place to move to"

// moveTarget is the top level (no ids), a top-level row, or a note under it that holds rows when noteID is set.
type moveTarget struct {
	categoryID string
	noteID     string
	label      string
	path       string
	// status and progress show on a jump's rows.
	status   string
	progress string
}

func (t moveTarget) key() string { return t.categoryID + "/" + t.noteID }

type MovePickerState struct {
	all       []moveTarget
	targets   []moveTarget
	selected  int
	offset    int
	taskIDs   []string
	title     string
	filtering bool
	filter    lineField
	query     string
	// last outlives the picker, so a run of moves from one category keeps its target.
	last string
	// dest is the other project the rows go to, when M opened the picker.
	dest struct{ id, name string }
	// jump is the gj dialog: the list of top-level rows to go to, filtering from the start.
	jump bool
}

func (m *model) openJumpPicker() {
	tasks := m.project.Tasks
	at := -1
	if pos, ok := m.selectedPosition(); ok && pos.Kind != selection.FocusProject && pos.Row >= 0 {
		at = domain.RootIndex(tasks, pos.Row)
	}
	var targets []moveTarget
	selected := 0
	for i := range tasks {
		if !headed(tasks, i) {
			continue
		}
		h := headerOf(blockAt(tasks, i), nil, false, true)
		if i <= at {
			selected = len(targets)
		}
		targets = append(targets, moveTarget{categoryID: tasks[i].ID, label: h.name, path: h.name, status: h.status, progress: h.progress})
	}
	if len(targets) == 0 {
		m.ui.Screen.StatusMsg = "No top-level note to go to"
		return
	}
	p := MovePickerState{all: targets, targets: targets, selected: selected, title: "Go to", jump: true, last: m.ui.MovePicker.last}
	p.startFiltering()
	m.ui.MovePicker = p
	m.ui.MovePicker.ensureVisible(m.movePickerRows())
	m.ui.Modes.ToMovePicker()
}

func (m *model) jumpTo(id string) {
	i := m.rowIndex(id)
	if i < 0 || !m.selectItem(rowFocus(m.project.Tasks[i]), id) {
		m.ui.Screen.StatusMsg = "That row is hidden by the filter"
		return
	}
	m.topOnSelected()
}

func (m *model) startMove() {
	pos, ok := m.selectedPosition()
	if !ok || !visualTaskLevel(pos.Kind) {
		m.ui.Screen.StatusMsg = "Put the cursor on a task to move it"
		return
	}
	m.openMovePicker([]string{pos.ID})
}

func (m *model) visualMove() {
	rows := m.visualTaskRows(m.visualSelectedPositions())
	ids := make([]string, len(rows))
	for i, t := range rows {
		ids[i] = t.ID
	}
	if len(ids) == 0 || len(m.moveTargets(ids)) == 0 {
		m.ui.Screen.StatusMsg = noMoveTarget
		return
	}
	m.exitVisualMode()
	m.openMovePicker(ids)
}

func (m *model) openMovePicker(ids []string) {
	if len(ids) == 0 {
		return
	}
	targets := m.moveTargets(ids)
	if len(targets) == 0 {
		m.ui.Screen.StatusMsg = noMoveTarget
		return
	}
	title := "Move to"
	if rows := m.movedRows(ids); len(rows) > 1 {
		title = "Move " + rowCount(len(rows)) + " to"
	}
	m.ui.MovePicker = MovePickerState{
		all:      targets,
		targets:  targets,
		selected: m.defaultMoveTarget(targets, ids),
		taskIDs:  ids,
		title:    title,
		last:     m.ui.MovePicker.last,
	}
	m.ui.MovePicker.ensureVisible(m.movePickerRows())
	m.ui.Modes.ToMovePicker()
}

// moveTargets lists the top level, then, in project order, each top-level row and each note
// holding rows under it, but the place the rows already sit at the end of and the moved rows.
func (m *model) moveTargets(ids []string) []moveTarget {
	rows := m.movedRows(ids)
	moving := make(map[string]bool, len(rows))
	for _, t := range rows {
		moving[t.ID] = true
	}
	parents := make(map[string]bool)
	for _, t := range rows {
		if !moving[t.ParentID] {
			parents[m.placeKey(t)] = true
		}
	}
	samePlace := func(t moveTarget) bool { return len(parents) == 1 && parents[t.key()] }
	return projectMoveTargets(m.project, moving, samePlace)
}

// placeKey is the key of the target a row sits directly under.
func (m *model) placeKey(t domain.Task) string {
	if t.ParentID == "" {
		return "/"
	}
	i := m.rowIndex(t.ParentID)
	if i < 0 {
		return "/"
	}
	root := m.project.Tasks[domain.RootIndex(m.project.Tasks, i)].ID
	if root == t.ParentID {
		return root + "/"
	}
	return root + "/" + t.ParentID
}

func projectMoveTargets(p domain.Project, moving map[string]bool, samePlace func(moveTarget) bool) []moveTarget {
	var out []moveTarget
	add := func(t moveTarget) {
		if samePlace == nil || !samePlace(t) {
			out = append(out, t)
		}
	}
	add(moveTarget{label: "Top level", path: "Top level"})
	depths := domain.Depths(p.Tasks)
	paths := make(map[string]string, len(p.Tasks))
	root := ""
	for i, row := range p.Tasks {
		path := row.Title
		if depths[i] > 0 {
			path = paths[row.ParentID] + " / " + row.Title
		} else {
			root = row.ID
		}
		paths[row.ID] = path
		if row.IsSeparator() || moving[row.ID] {
			continue
		}
		switch {
		case depths[i] == 0:
			add(moveTarget{categoryID: row.ID, label: row.Title, path: path})
		case row.IsNote() && domain.HasChildren(p.Tasks, i):
			add(moveTarget{categoryID: root, noteID: row.ID, label: strings.Repeat("  ", depths[i]) + row.Title, path: path})
		}
	}
	return out
}

// defaultMoveTarget is the last target picked, else the top-level row right after the rows' own, else the last.
func (m *model) defaultMoveTarget(targets []moveTarget, ids []string) int {
	for i, t := range targets {
		if t.key() == m.ui.MovePicker.last {
			return i
		}
	}
	from := m.rowIndex(ids[0])
	if from >= 0 {
		from = domain.RootIndex(m.project.Tasks, from)
	}
	for i, t := range targets {
		if t.categoryID != "" && t.noteID == "" && m.rowIndex(t.categoryID) > from {
			return i
		}
	}
	return len(targets) - 1
}

func (m *model) movedRows(ids []string) []domain.Task {
	picked := make(map[string]bool, len(ids))
	for _, id := range ids {
		picked[id] = true
	}
	return domain.PickBlocks(m.project.Tasks, picked)
}

func (m *model) anyRowShown(ids []string) bool {
	for _, p := range m.positions() {
		if taggable(p.Kind) && slices.Contains(ids, p.ID) {
			return true
		}
	}
	return false
}

func rowIDsOf(rows []domain.Task) []string {
	ids := make([]string, len(rows))
	for i, t := range rows {
		ids[i] = t.ID
	}
	return ids
}

func countTasks(rows []domain.Task) int {
	n := 0
	for _, t := range rows {
		if t.IsTask() {
			n++
		}
	}
	return n
}

func (m model) handleMovePickerKey(msg tea.KeyPressMsg) (model, tea.Cmd) {
	p := &m.ui.MovePicker
	if p.filtering {
		return m.handleMovePickerFilterKey(msg)
	}
	if msg.String() == "/" {
		p.startFiltering()
		p.ensureVisible(m.movePickerRows())
		return m, nil
	}
	c := m.moveChoice()
	act, _ := c.Handle(msg.String())
	p.selected = c.Selected
	switch act {
	case ui.ChoiceCancelled:
		m.ui.Modes.ToNormal()
	case ui.ChoicePicked:
		m.pickMoveTarget()
		return m, nil
	}
	p.ensureVisible(m.movePickerRows())
	return m, nil
}

// moveChoice numbers the targets while no filter is typed: digits go to the filter.
func (m model) moveChoice() ui.Choice {
	p := m.ui.MovePicker
	c := ui.Choice{Title: p.title, Selected: p.selected, Numbered: !p.filtering}
	for _, t := range p.targets {
		opt := ui.ChoiceOption{Label: t.label}
		if p.query != "" {
			opt.Label, opt.Match = t.path, p.query
		}
		if p.jump {
			opt.Detail, opt.Lead, opt.LeadWidth = t.progress, m.statusLead(t.status), 4
		}
		c.Options = append(c.Options, opt)
	}
	return c
}

func (m model) statusLead(status string) func(bool) string {
	return func(selected bool) string {
		mark := "    "
		if status != "" {
			mark = "[" + statusIcon(status) + "] "
		}
		if selected {
			return ui.GetSelectedStatusStyle(status, m.ui.Screen.WindowFocused).Render(mark)
		}
		return ui.StatusStyle(status).Render(mark)
	}
}

func (m model) handleMovePickerFilterKey(msg tea.KeyPressMsg) (model, tea.Cmd) {
	p := &m.ui.MovePicker
	switch msg.String() {
	case "esc":
		if p.jump {
			m.ui.Modes.ToNormal()
			return m, nil
		}
		p.cancelFiltering()
	case "enter":
		m.pickMoveTarget()
		return m, nil
	case "down", "ctrl+n":
		p.selected = max(0, min(p.selected+1, len(p.targets)-1))
	case "up", "ctrl+p":
		p.selected = max(p.selected-1, 0)
	default:
		var cmd tea.Cmd
		p.filter, cmd = p.filter.Update(msg)
		sanitizeInput(&p.filter)
		p.query = p.filter.Value()
		p.applyFilter()
		p.ensureVisible(m.movePickerRows())
		return m, cmd
	}
	p.ensureVisible(m.movePickerRows())
	return m, nil
}

func (m *model) pickMoveTarget() {
	p := m.ui.MovePicker
	if p.selected < 0 || p.selected >= len(p.targets) {
		return
	}
	m.ui.Modes.ToNormal()
	if p.jump {
		m.jumpTo(p.targets[p.selected].categoryID)
		return
	}
	if p.dest.id != "" {
		m.moveAway(p.targets[p.selected])
		return
	}
	m.moveTo(p.targets[p.selected])
}

func (p *MovePickerState) startFiltering() {
	p.filtering = true
	p.query = ""
	p.filter = newTextInput()
	p.filter.Focus()
}

// cancelFiltering restores the whole list and keeps the highlighted target.
func (p *MovePickerState) cancelFiltering() {
	keep := ""
	if p.selected >= 0 && p.selected < len(p.targets) {
		keep = p.targets[p.selected].key()
	}
	p.filtering = false
	p.filter = lineField{}
	p.query = ""
	p.targets = p.all
	for i, t := range p.targets {
		if t.key() == keep {
			p.selected = i
		}
	}
}

func (p *MovePickerState) applyFilter() {
	p.targets = p.all
	if p.query != "" {
		p.targets = nil
		for _, t := range p.all {
			if ui.Contains(t.path, p.query) {
				p.targets = append(p.targets, t)
			}
		}
	}
	p.selected, p.offset = max(0, slices.IndexFunc(p.targets, func(t moveTarget) bool {
		return strings.EqualFold(strings.TrimSpace(t.label), p.query)
	})), 0
}

// moveTo puts the rows last in the target, and leaves the cursor where they
// were, so a run of moves can triage a list.
func (m *model) moveTo(target moveTarget) {
	tasks := m.project.Tasks
	lo, hi, name := 0, len(tasks), "the top level"
	if target.categoryID != "" {
		ri := m.rowIndex(target.categoryID)
		if ri < 0 || tasks[ri].ParentID != "" {
			m.ui.Screen.StatusMsg = "That row is gone"
			return
		}
		lo, hi, name = ri+1, domain.BlockEnd(tasks, ri), tasks[ri].Title
	}
	index := hi - lo
	if target.noteID != "" {
		ni := m.rowIndex(target.noteID)
		if ni < 0 {
			m.ui.Screen.StatusMsg = "That note is gone"
			return
		}
		index, name = domain.BlockEnd(tasks, ni)-lo, tasks[ni].Title
	}
	ids := m.ui.MovePicker.taskIDs
	moving := make(map[string]bool)
	for _, t := range m.movedRows(ids) {
		moving[t.ID] = true
	}
	stay := m.stayAnchor(moving)
	m.recordHistory()
	rows, err := m.moveRows(ids, target.categoryID, index, target.noteID)
	if errors.Is(err, operations.ErrNoChange) {
		err = errors.New("Nothing to move: the rows are gone")
	}
	if !m.applied(err) {
		return
	}
	m.ui.MovePicker.last = target.key()
	m.rebuildPositions()
	m.selectItem(stay.Kind, stay.ID)
	m.ensureVisible()
	m.storeTaskUpdate()
	status := strings.TrimSuffix(pastedRowsStatus(rows, true), "!") + " to " + name
	if (target.categoryID != "" && m.ui.Fold.IsFolded(target.categoryID)) || (target.noteID != "" && m.ui.Fold.IsFolded(target.noteID)) {
		status += " (folded)"
	} else if m.ui.Filter.HasActiveFilter() && !m.anyRowShown(rowIDsOf(rows)) {
		status += " (hidden by the filter)"
	}
	m.ui.Screen.StatusMsg = status
}

// stayAnchor is the next row of the cursor's card, or of its run of loose rows, the move leaves behind, else the row above.
func (m *model) stayAnchor(moving map[string]bool) selection.Position {
	positions := m.ui.Selection.Positions()
	cur := m.selected()
	if cur < 0 || cur >= len(positions) {
		return selection.Position{Kind: selection.FocusProject}
	}
	gone := func(p selection.Position) bool {
		return p.Kind == selection.FocusDescription || (visualTaskLevel(p.Kind) && moving[p.ID])
	}
	for i := cur + 1; i < len(positions); i++ {
		p := positions[i]
		if !visualTaskLevel(p.Kind) || !m.sameCard(p, positions[cur]) {
			break
		}
		if !gone(p) {
			return p
		}
	}
	for i := cur - 1; i >= 0; i-- {
		if !gone(positions[i]) {
			return positions[i]
		}
	}
	return selection.Position{Kind: selection.FocusProject}
}

// movePickerRows leaves room for the dialog's border, padding, title, filter prompt and the ↑↓ more rows.
func (m model) movePickerRows() int {
	rows := m.ui.Screen.Height - 10
	if m.ui.MovePicker.filtering {
		rows--
	}
	return max(3, rows)
}

func (p *MovePickerState) ensureVisible(rows int) {
	if p.selected < p.offset {
		p.offset = p.selected
	}
	if p.selected >= p.offset+rows {
		p.offset = p.selected - rows + 1
	}
	p.offset = max(0, min(p.offset, len(p.targets)-rows))
}

func (m model) movePickerView() string {
	p := m.ui.MovePicker
	width := m.dialogWidth()
	c := m.moveChoice()
	lines := c.Head(width)
	if p.filtering {
		lines = append(lines, m.filterPromptRow(p.filter, p.query, len(p.targets), width))
	}
	end := min(len(p.targets), p.offset+m.movePickerRows())
	if p.offset > 0 {
		lines = append(lines, ui.MutedStyle.Render(fmt.Sprintf("  ↑ %d more", p.offset)))
	}
	for i := p.offset; i < end; i++ {
		lines = append(lines, c.Row(i, width, m.ui.Screen.WindowFocused))
	}
	if end < len(p.targets) {
		lines = append(lines, ui.MutedStyle.Render(fmt.Sprintf("  ↓ %d more", len(p.targets)-end)))
	}
	return m.dialogStyle().Render(strings.Join(lines, "\n"))
}

// sameCard is true when a and b sit in one card, or both among loose rows.
func (m model) sameCard(a, b selection.Position) bool {
	if a.Row < 0 || b.Row < 0 {
		return false
	}
	ra, rb := domain.RootIndex(m.project.Tasks, a.Row), domain.RootIndex(m.project.Tasks, b.Row)
	return ra == rb || (!headed(m.project.Tasks, ra) && !headed(m.project.Tasks, rb))
}
