package app

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

const noOtherProject = "No other project to move to"

func (m *model) startMoveAway() {
	pos, ok := m.selectedPosition()
	if !ok || !visualTaskLevel(pos.Kind) {
		m.ui.Screen.StatusMsg = "Put the cursor on a task to move it"
		return
	}
	m.openMoveProjectPicker([]string{m.project.Categories()[pos.CategoryIndex].Tasks[pos.TaskIndex].ID})
}

func (m *model) visualMoveAway() {
	if m.ui.Visual.Kind == selection.FocusCategory {
		m.ui.Screen.StatusMsg = "Select tasks to move them"
		return
	}
	ids := rowIDsOf(m.visualTaskRows(m.visualSelectedPositions()))
	if len(ids) == 0 {
		m.ui.Screen.StatusMsg = "Select tasks to move them"
		return
	}
	m.exitVisualMode()
	m.openMoveProjectPicker(ids)
}

func (m *model) openMoveProjectPicker(ids []string) bool {
	projects, err := m.deps.Store.ProjectSummaries()
	if err != nil {
		m.ui.Screen.StatusMsg = fmt.Sprintf("Error loading projects: %v", err)
		if len(projects) == 0 {
			return false
		}
	}
	projects = slices.DeleteFunc(projects, func(p data.ProjectSummary) bool { return p.ID == m.project.ID })
	if len(projects) == 0 {
		m.ui.Screen.StatusMsg = noOtherProject
		return false
	}
	m.ui.Picker = ProjectPickerState{projects: orderSummaries(projects), moveIDs: ids}
	m.ui.Picker.ensureVisible(m.pickerVisibleCount())
	m.ui.Modes.ToProjectPicker()
	return true
}

// chooseMoveProject follows the project picker's pick with the category picker of that project.
func (m *model) chooseMoveProject() {
	p := &m.ui.Picker
	if p.selected < 0 || p.selected >= len(p.projects) {
		return
	}
	ids, chosen := p.moveIDs, p.projects[p.selected]
	p.reset()
	dest, err := m.deps.Store.LoadProjectByID(chosen.ID)
	if err != nil {
		m.ui.Screen.StatusMsg = fmt.Sprintf("Can't open %s: %v", chosen.Name, err)
		m.ui.Modes.ToNormal()
		return
	}
	targets := projectMoveTargets(dest, nil, nil)
	if len(targets) == 0 {
		m.ui.Screen.StatusMsg = dest.Name + " has no category to move to"
		m.ui.Modes.ToNormal()
		return
	}
	title := "Move to"
	if rows := m.movedRows(ids); len(rows) > 1 {
		title = "Move " + rowCount(len(rows)) + " to"
	}
	m.ui.MovePicker = MovePickerState{
		all:     targets,
		targets: targets,
		taskIDs: ids,
		title:   title + " " + truncateText(dest.Name, 40),
		last:    m.ui.MovePicker.last,
		dest:    struct{ id, name string }{dest.ID, dest.Name},
	}
	m.ui.MovePicker.ensureVisible(m.movePickerRows())
	m.ui.Modes.ToNormal()
	m.ui.Modes.ToMovePicker()
}

// moveAway puts the rows last in a category or note of the other project, then takes them out of
// this one. The other file goes first, so a failure there leaves this project as it was.
func (m *model) moveAway(target moveTarget) {
	dest := m.ui.MovePicker.dest
	ids := m.ui.MovePicker.taskIDs
	moved := m.movedRows(ids)
	if len(moved) == 0 {
		m.ui.Screen.StatusMsg = "Nothing to move: the rows are gone"
		return
	}
	moving := make(map[string]bool, len(moved))
	for _, t := range moved {
		moving[t.ID] = true
	}
	stay := m.stayAnchor(moving)
	if m.deps.Saver != nil {
		m.deps.Saver.Drain()
	}
	away := &awayMove{project: dest.id, name: dest.name}
	var landed []domain.Task
	var catName string
	_, err := m.deps.Store.WithProjectLocked(dest.id, func(p *domain.Project) error {
		away.take, away.restore, landed = nil, nil, nil
		ci, err := p.FindCategoryByID(target.categoryID)
		if err != nil {
			return err
		}
		catName = p.Categories()[ci].Name
		rows, err := freeTaskIDsIn(p, moved)
		if err != nil {
			return err
		}
		for _, block := range rowBlocks(rows) {
			block[0].ParentID = target.noteID
			op := operations.Op{Action: "task.restore", Cat: target.categoryID, Parent: target.noteID, Rows: block}
			if _, err := operations.Apply(p, op); err != nil {
				return err
			}
			away.take = append(away.take, op)
			away.restore = append(away.restore, operations.Op{Action: "task.delete", IDs: []string{block[0].ID}})
		}
		landed = rows
		return nil
	})
	if err != nil {
		msg, ok := operations.Explain(err)
		switch {
		case errors.Is(err, domain.ErrCategoryNotFound):
			msg, ok = "That category is gone", true
		case !ok:
			msg = err.Error()
		}
		m.ui.Screen.StatusMsg = fmt.Sprintf("Can't move them to %s: %s", dest.name, msg)
		return
	}
	away.undid = "Undid change: back from " + dest.name

	m.recordHistory()
	m.ui.History.markAway(away)
	if _, err := operations.Apply(&m.project, operations.Op{Action: "task.delete", IDs: rowIDsOf(rootRows(moved))}); err != nil {
		m.discardLastHistory()
		m.ui.Screen.StatusMsg = fmt.Sprintf("Moved to %s, but couldn't take them out of here: %v", dest.name, err)
		return
	}
	m.ui.MovePicker.last = ""
	m.rebuildPositions()
	m.selectItem(stay.Kind, stay.ID)
	m.ensureVisible()
	m.storeTaskUpdate()
	place := catName
	if target.noteID != "" {
		place = strings.ReplaceAll(target.path, " / ", " › ")
	}
	m.ui.Screen.StatusMsg = fmt.Sprintf("Moved %s to %s › %s", rowCount(len(landed)), dest.name, place)
}

// rowBlocks splits rows, each followed by the rows nested under it, into one slice per top row.
func rowBlocks(rows []domain.Task) [][]domain.Task {
	inside := make(map[string]bool, len(rows))
	var blocks [][]domain.Task
	for _, t := range rows {
		if !inside[t.ParentID] {
			blocks = append(blocks, nil)
		}
		inside[t.ID] = true
		blocks[len(blocks)-1] = append(blocks[len(blocks)-1], t)
	}
	return blocks
}

func rootRows(rows []domain.Task) []domain.Task {
	var out []domain.Task
	for _, b := range rowBlocks(rows) {
		out = append(out, b[0])
	}
	return out
}

// togglePickedPin pins the project under the cursor, or unpins it, and puts the change on the
// undo stack: on this project's own state, or as a step on the other project's file.
func (m *model) togglePickedPin() {
	p := &m.ui.Picker
	if p.onNew || p.selected < 0 || p.selected >= len(p.projects) {
		return
	}
	chosen := p.projects[p.selected]
	op := operations.Op{Action: "project.pin", Value: strconv.FormatBool(!chosen.Pinned)}
	var out operations.Outcome
	if chosen.ID == m.project.ID {
		m.recordHistory()
		var err error
		if out, err = operations.Apply(&m.project, op); err != nil {
			m.discardLastHistory()
			m.ui.Screen.StatusMsg = fmt.Sprintf("Error: %v", err)
			return
		}
		m.storeTaskUpdate()
	} else {
		if m.deps.Saver != nil {
			m.deps.Saver.Drain()
		}
		away := &awayMove{project: chosen.ID, name: chosen.Name, take: []operations.Op{op}}
		_, err := m.deps.Store.WithProjectLocked(chosen.ID, func(p *domain.Project) error {
			before := operations.Clone(*p)
			var applyErr error
			if out, applyErr = operations.Apply(p, op); applyErr != nil {
				return applyErr
			}
			away.restore = operations.Undo(before, *p, op)
			return nil
		})
		if err != nil {
			msg, ok := operations.Explain(err)
			if !ok {
				msg = err.Error()
			}
			m.ui.Screen.StatusMsg = "Can't pin " + chosen.Name + ": " + msg
			return
		}
		m.recordHistory()
		m.ui.History.markAway(away)
	}
	m.ui.Screen.StatusMsg = out.Msg
	m.reloadPickerProjects(chosen.ID)
}
