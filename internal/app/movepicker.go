package app

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

const noMoveTarget = "No other category to move to"

// moveTarget is a category, or a note of it that holds rows when noteID is set.
type moveTarget struct {
	categoryID string
	noteID     string
	label      string
	path       string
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
}

func (m *model) startMove() {
	pos, ok := m.selectedPosition()
	if !ok || !visualTaskLevel(pos.Kind) {
		m.ui.Screen.StatusMsg = "Put the cursor on a task to move it"
		return
	}
	m.openMovePicker([]string{m.project.Categories()[pos.CategoryIndex].Tasks[pos.TaskIndex].ID})
}

func (m *model) visualMove() {
	if m.ui.Visual.Kind == selection.FocusCategory {
		m.ui.Screen.StatusMsg = "Select tasks to move them"
		return
	}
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

// moveTargets lists, in project order, each category and each note holding rows
// under it, but the one the rows already sit at the top of and the moved rows.
func (m *model) moveTargets(ids []string) []moveTarget {
	rows := m.movedRows(ids)
	moving := make(map[string]bool, len(rows))
	for _, t := range rows {
		moving[t.ID] = true
	}
	parents := make(map[string]bool)
	for _, t := range rows {
		if !moving[t.ParentID] {
			cat, parent := m.categoryOf(t.ID), t.ParentID
			if parent == cat {
				parent = ""
			}
			parents[cat+"/"+parent] = true
		}
	}
	samePlace := func(t moveTarget) bool { return len(parents) == 1 && parents[t.key()] }
	return projectMoveTargets(m.project, moving, samePlace)
}

func projectMoveTargets(p domain.Project, moving map[string]bool, samePlace func(moveTarget) bool) []moveTarget {
	var out []moveTarget
	for _, c := range p.Categories() {
		if t := (moveTarget{categoryID: c.ID, label: c.Name, path: c.Name}); samePlace == nil || !samePlace(t) {
			out = append(out, t)
		}
		depths := domain.Depths(c.Tasks)
		for i, row := range c.Tasks {
			if !row.IsNote() || moving[row.ID] || !domain.HasChildren(c.Tasks, i) {
				continue
			}
			t := moveTarget{
				categoryID: c.ID,
				noteID:     row.ID,
				label:      strings.Repeat("  ", depths[i]+1) + row.Title,
				path:       c.Name + " / " + row.Title,
			}
			if samePlace == nil || !samePlace(t) {
				out = append(out, t)
			}
		}
	}
	return out
}

func (m *model) categoryOf(id string) string {
	ci, _ := m.findTaskByID(id)
	if ci < 0 {
		return ""
	}
	return m.project.Categories()[ci].ID
}

// defaultMoveTarget is the last target picked, else the category right after the rows' own, else the one before it.
func (m *model) defaultMoveTarget(targets []moveTarget, ids []string) int {
	for i, t := range targets {
		if t.key() == m.ui.MovePicker.last {
			return i
		}
	}
	from, _ := m.findTaskByID(ids[0])
	for i, t := range targets {
		if ci, err := m.project.FindCategoryByID(t.categoryID); err == nil && ci > from && t.noteID == "" {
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
	var rows []domain.Task
	for _, cat := range m.project.Categories() {
		rows = append(rows, domain.PickBlocks(cat.Tasks, picked)...)
	}
	return rows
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
		c.Options = append(c.Options, opt)
	}
	return c
}

func (m model) handleMovePickerFilterKey(msg tea.KeyPressMsg) (model, tea.Cmd) {
	p := &m.ui.MovePicker
	switch msg.String() {
	case "esc":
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
	p.selected, p.offset = 0, 0
}

// moveTo puts the rows last in the target, and leaves the cursor where they
// were, so a run of moves can triage a list.
func (m *model) moveTo(target moveTarget) {
	categoryID := target.categoryID
	dst, err := m.project.FindCategoryByID(categoryID)
	if err != nil {
		m.ui.Screen.StatusMsg = "That category is gone"
		return
	}
	tasks := m.project.Categories()[dst].Tasks
	index, name := len(tasks), m.project.Categories()[dst].Name
	if target.noteID != "" {
		ni := slices.IndexFunc(tasks, func(t domain.Task) bool { return t.ID == target.noteID })
		if ni < 0 {
			m.ui.Screen.StatusMsg = "That note is gone"
			return
		}
		index, name = domain.BlockEnd(tasks, ni), tasks[ni].Title
	}
	ids := m.ui.MovePicker.taskIDs
	moving := make(map[string]bool)
	for _, t := range m.movedRows(ids) {
		moving[t.ID] = true
	}
	stay := m.stayAnchor(moving)
	m.recordHistory()
	rows := m.moveRows(ids, dst, index, target.noteID)
	if len(rows) == 0 {
		m.discardLastHistory()
		m.ui.Screen.StatusMsg = "Nothing to move: the rows are gone"
		return
	}
	m.ui.MovePicker.last = target.key()
	m.rebuildPositions()
	m.selectItem(stay.Kind, stay.ID)
	m.ensureVisible()
	m.storeTaskUpdate()
	status := strings.TrimSuffix(pastedRowsStatus(rows, true), "!") + " to " + name
	if m.ui.Fold.IsFolded(categoryID) || (target.noteID != "" && m.ui.Fold.IsFolded(target.noteID)) {
		status += " (folded)"
	} else if m.ui.Filter.HasActiveFilter() && !m.anyRowShown(rowIDsOf(rows)) {
		status += " (hidden by the filter)"
	}
	m.ui.Screen.StatusMsg = status
}

// stayAnchor is the next row of the cursor's category the move leaves behind, else the row above.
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
		if !visualTaskLevel(p.Kind) || p.CategoryIndex != positions[cur].CategoryIndex {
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
