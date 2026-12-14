package app

import (
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

// awayMove is what a paste took out of the project its cut came from: undo runs restore on
// that project's file, redo runs take again.
type awayMove struct {
	project, name string
	take, restore []operations.Op
	// undid is the status line once undo has run restore.
	undid string
}

var (
	errCutGone    = errors.New("the cut rows are gone")
	errCutChanged = errors.New("the cut rows changed")
)

func (m *model) cutElsewhere() bool {
	c := m.ui.Clipboard
	return c.IsCut && c.Source != "" && c.Source != m.project.ID
}

func (m *model) takeAway(prepare func(p *domain.Project) ([]operations.Op, error)) (*awayMove, bool) {
	if m.deps.Saver != nil {
		m.deps.Saver.Drain()
	}
	clip := m.ui.Clipboard
	away := &awayMove{project: clip.Source, name: clip.SourceName}
	_, err := m.deps.Store.WithProjectLocked(clip.Source, func(p *domain.Project) error {
		away.name, away.take, away.restore = p.Name, nil, nil
		take, err := prepare(p)
		if err != nil {
			return err
		}
		for _, op := range take {
			before := operations.Clone(*p)
			if _, err := operations.Apply(p, op); err != nil {
				return err
			}
			away.restore = append(operations.Undo(before, *p, op), away.restore...)
		}
		away.take = take
		return nil
	})
	switch {
	case err == nil:
		return away, true
	case errors.Is(err, errCutGone), errors.Is(err, data.ErrProjectNotFound):
		m.ui.Clipboard = ClipboardState{}
		m.ui.Screen.StatusMsg = fmt.Sprintf("Nothing to move: the cut rows are gone from %s", away.name)
	case errors.Is(err, errCutChanged):
		m.ui.Clipboard = ClipboardState{}
		m.ui.Screen.StatusMsg = fmt.Sprintf("The cut rows changed in %s since the cut: cut them again", away.name)
	default:
		m.ui.Screen.StatusMsg = fmt.Sprintf("Can't move them out of %s: %v", away.name, err)
	}
	return nil, false
}

// runAway replays ops on the file of the project a paste took rows from; rows already where
// the ops put them count as done.
func (m *model) runAway(a *awayMove, ops []operations.Op) bool {
	_, err := m.deps.Store.WithProjectLocked(a.project, func(p *domain.Project) error {
		changed := false
		for _, op := range ops {
			_, err := operations.Apply(p, op)
			switch {
			case err == nil:
				changed = true
			case errors.Is(err, operations.ErrNoChange), errors.Is(err, domain.ErrTaskNotFound):
			default:
				return err
			}
		}
		if !changed {
			return operations.ErrNoChange
		}
		return nil
	})
	if err == nil || errors.Is(err, operations.ErrNoChange) {
		return true
	}
	msg, ok := operations.Explain(err)
	if !ok {
		msg = err.Error()
	}
	m.ui.Screen.StatusMsg = fmt.Sprintf("Can't change %s: %s", a.name, msg)
	return false
}

func (m *model) pasteTasksAway(catIndex, index int, parentID string) {
	clip := m.ui.Clipboard
	var rows []domain.Task
	away, ok := m.takeAway(func(p *domain.Project) ([]operations.Op, error) {
		picked := idSet(clip.TaskIDs)
		var now []domain.Task
		for _, c := range p.Categories() {
			now = append(now, domain.PickBlocks(c.Tasks, picked)...)
		}
		if len(now) == 0 {
			return nil, errCutGone
		}
		if !sameRows(now, clip.Tasks) {
			return nil, errCutChanged
		}
		var err error
		if rows, err = m.freeTaskIDs(now); err != nil {
			return nil, err
		}
		return []operations.Op{{Action: "task.delete", IDs: clip.TaskIDs}}, nil
	})
	if !ok {
		return
	}
	m.recordHistory()
	m.ui.History.markAway(away)
	cat := m.project.Categories()[catIndex]
	index = operations.SettleTasks(cat.ID, cat.Tasks, rows, index, parentID)
	m.project.InsertTasks(catIndex, index, rows)
	m.project.Tasks[cat.Index].UpdatedAt = domain.NowTimestamp()

	m.ui.Clipboard = ClipboardState{Tasks: rows, TaskIDs: rowIDsOf(rows), Text: clip.Text, Written: clip.Written, Moved: true}
	m.rebuildPositions()
	m.selectTaskLevelRow(rows[0].ID)
	m.ensureVisible()
	m.storeTaskUpdate()
	m.ui.Screen.StatusMsg = movedFrom(pastedRowsStatus(rows, true), away.name)
}

func (m *model) pasteCategoriesAway(index int) {
	clip := m.ui.Clipboard
	var cats []domain.Category
	away, ok := m.takeAway(func(p *domain.Project) ([]operations.Op, error) {
		picked := idSet(clip.CategoryIDs)
		var now []domain.Category
		for _, c := range p.Categories() {
			if picked[c.ID] {
				now = append(now, domain.CategoryCopy(c))
			}
		}
		if len(now) == 0 {
			return nil, errCutGone
		}
		if !sameCategories(now, clip.Categories) {
			return nil, errCutChanged
		}
		take := make([]operations.Op, len(now))
		for i, c := range now {
			take[i] = operations.Op{Action: "category.delete", Cat: c.ID}
		}
		var err error
		if cats, err = m.freeCategoryIDs(now); err != nil {
			return nil, err
		}
		return take, nil
	})
	if !ok {
		return
	}
	m.recordHistory()
	m.ui.History.markAway(away)
	uniqueCategoryNames(m.project.Categories(), cats)
	for i, c := range cats {
		m.project.InsertCategory(index+i, c)
	}
	m.project.SettlePinned()
	m.project.UpdatedAt = domain.NowTimestamp()

	ids := make([]string, len(cats))
	for i, c := range cats {
		ids[i] = c.ID
	}
	m.ui.Clipboard = cloneClipboard(ClipboardState{Categories: cats, CategoryIDs: ids, Text: clip.Text, Written: clip.Written, Moved: true})
	m.rebuildPositions()
	m.selectItem(selection.FocusCategory, cats[0].ID)
	m.ensureVisible()
	m.storeTaskUpdate()
	m.ui.Screen.StatusMsg = movedFrom(fmt.Sprintf("Moved %d categor%s", len(cats), plural(len(cats), "y", "ies")), away.name)
}

func movedFrom(status, project string) string {
	if status == "Moved!" {
		status = "Moved"
	}
	return status + " from " + project
}

func (m *model) freeTaskIDs(rows []domain.Task) ([]domain.Task, error) {
	return freeTaskIDsIn(&m.project, rows)
}

func freeTaskIDsIn(p *domain.Project, rows []domain.Task) ([]domain.Task, error) {
	rows = slices.Clone(rows)
	fresh := make(map[string]string)
	for i := range rows {
		if _, _, err := operations.LocateTask(p, rows[i].ID); err != nil {
			continue
		}
		id, err := domain.NewID()
		if err != nil {
			return nil, err
		}
		fresh[rows[i].ID], rows[i].ID = id, id
	}
	for i := range rows {
		if id, ok := fresh[rows[i].ParentID]; ok {
			rows[i].ParentID = id
		}
	}
	return rows, nil
}

func (m *model) freeCategoryIDs(cats []domain.Category) ([]domain.Category, error) {
	cats = slices.Clone(cats)
	for i := range cats {
		tasks, err := m.freeTaskIDs(cats[i].Tasks)
		if err != nil {
			return nil, err
		}
		cats[i].Tasks = tasks
		if _, err := m.project.FindCategoryByID(cats[i].ID); err != nil {
			continue
		}
		id, err := domain.NewID()
		if err != nil {
			return nil, err
		}
		cats[i].ID = id
	}
	return cats, nil
}

func idSet(ids []string) map[string]bool {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set
}

func unstampedRows(rows []domain.Task) map[string]domain.Task {
	out := make(map[string]domain.Task, len(rows))
	for _, t := range rows {
		t.UpdatedAt = ""
		out[t.ID] = t
	}
	return out
}

func sameRows(a, b []domain.Task) bool {
	return reflect.DeepEqual(unstampedRows(a), unstampedRows(b))
}

func sameCategories(a, b []domain.Category) bool {
	key := func(cats []domain.Category) map[string]any {
		out := make(map[string]any, len(cats))
		for _, c := range cats {
			c.UpdatedAt = ""
			out[c.ID] = []any{c.Name, c.Pinned, unstampedRows(c.Tasks)}
		}
		return out
	}
	return reflect.DeepEqual(key(a), key(b))
}
