package operations

import (
	"errors"
	"slices"
	"strconv"

	"github.com/ilyasturki/ordo/internal/domain"
)

// Undo lists the replayable ops that put back what op changed, given the project before and after
// op applied; nil when it has none. op is replayable, as Perform returns it. A project op's undo
// goes to the project op went to: the queue entry names it, not the op. For project.create, before
// is the zero Project.
func Undo(before, after domain.Project, op Op) []Op {
	switch op.Action {
	case "task.add", "task.insert", "separator.add", "note.add":
		if op.New != "" {
			return []Op{{Action: "task.delete", IDs: []string{op.New}}}
		}
	case "task.title", "task.description", "task.attach", "task.text":
		return undoText(before, after, op)
	case "status.set", "priority.set", "tag.set":
		return undoValues(before, after, op)
	case "task.kind":
		return undoKind(before, after, op)
	case "task.delete":
		return undoDelete(before, after)
	case "task.place", "task.move":
		return landing(after, undoMove(before, op.IDs))
	case "category.add":
		if op.New != "" {
			return []Op{{Action: "category.delete", Cat: op.New}}
		}
	case "category.rename":
		if ci, err := before.FindCategoryByID(op.Cat); err == nil {
			return []Op{{Action: "category.rename", Cat: op.Cat, Title: before.Categories[ci].Name}}
		}
	case "category.renames":
		back := Op{Action: "category.renames"}
		for _, id := range op.IDs {
			if ci, err := before.FindCategoryByID(id); err == nil {
				back.IDs = append(back.IDs, id)
				back.Lines = append(back.Lines, before.Categories[ci].Name)
			}
		}
		return []Op{back}
	case "category.place":
		if ci, err := before.FindCategoryByID(op.Cat); err == nil {
			return []Op{{Action: "category.place", Cat: op.Cat, Before: nextCategory(before.Categories, ci)}}
		}
	case "category.reverse":
		return []Op{{Action: "category.reverse", IDs: categoryIDs(before.Categories)}}
	case "category.pin":
		if ci, err := before.FindCategoryByID(op.Cat); err == nil {
			return landing(after, []Op{
				{Action: "category.pin", Cat: op.Cat, Value: strconv.FormatBool(before.Categories[ci].Pinned)},
				{Action: "category.place", Cat: op.Cat, Before: nextCategory(before.Categories, ci)},
			})
		}
	case "category.delete":
		if ci, err := before.FindCategoryByID(op.Cat); err == nil {
			return []Op{{Action: "category.restore", Cats: []domain.Category{before.Categories[ci]}, Before: nextCategory(before.Categories, ci)}}
		}
	case "project.create":
		return []Op{{Action: "project.delete"}}
	case "project.rename":
		return []Op{{Action: "project.rename", Title: before.Name}}
	case "project.group":
		return []Op{{Action: "project.group", Value: before.Group}}
	case "project.pin":
		return []Op{{Action: "project.pin", Value: strconv.FormatBool(before.Pinned)}}
	}
	return nil
}

// nextCategory is the category right after cats[ci], empty when it comes last.
func nextCategory(cats []domain.Category, ci int) string {
	if ci+1 < len(cats) {
		return cats[ci+1].ID
	}
	return ""
}

func rowOf(p *domain.Project, id string) (domain.Task, bool) {
	ci, ti, err := LocateTask(p, id)
	if err != nil {
		return domain.Task{}, false
	}
	return p.Categories[ci].Tasks[ti], true
}

func undoText(before, after domain.Project, op Op) []Op {
	if len(op.IDs) == 0 {
		return nil
	}
	id := op.IDs[0]
	old, wasThere := rowOf(&before, id)
	now, isThere := rowOf(&after, id)
	if !wasThere || !isThere {
		return nil
	}
	if op.Action == "task.text" {
		return []Op{{Action: "task.text", IDs: []string{id}, Title: old.Title, Text: old.Description, Base: now.Description}}
	}
	if op.Action == "task.title" {
		return []Op{{Action: "task.title", IDs: []string{id}, Title: old.Title, Base: now.Title}}
	}
	return []Op{{Action: "task.description", IDs: []string{id}, Text: old.Description, Base: now.Description}}
}

// undoValues sets each row back to its old value, one op per value in the order rows show them.
func undoValues(before, after domain.Project, op Op) []Op {
	var ops []Op
	at := make(map[string]int)
	done := make(map[string]bool)
	for _, id := range op.IDs {
		old, ok := rowOf(&before, id)
		now, _ := rowOf(&after, id)
		value := valueOf(op.Action, old)
		if !ok || done[id] || (!old.IsTask() && op.Action != "tag.set") || value == valueOf(op.Action, now) {
			continue
		}
		done[id] = true
		i, seen := at[value]
		if !seen {
			i, at[value] = len(ops), len(ops)
			ops = append(ops, Op{Action: op.Action, Value: value})
		}
		ops[i].IDs = append(ops[i].IDs, id)
	}
	return ops
}

// undoKind turns each row back, then gives the former tasks back their status and priority.
func undoKind(before, after domain.Project, op Op) []Op {
	var ops []Op
	at := make(map[string]int)
	for _, id := range op.IDs {
		old, ok := rowOf(&before, id)
		now, _ := rowOf(&after, id)
		if !ok || old.Kind == now.Kind {
			continue
		}
		i, seen := at[old.Kind]
		if !seen {
			i, at[old.Kind] = len(ops), len(ops)
			ops = append(ops, Op{Action: "task.kind", Value: old.Kind})
		}
		ops[i].IDs = append(ops[i].IDs, id)
	}
	if len(ops) == 0 {
		return nil
	}
	turned := Clone(after)
	for _, back := range ops {
		_, _ = Apply(&turned, back)
	}
	for _, action := range []string{"status.set", "priority.set"} {
		ops = append(ops, undoValues(before, turned, Op{Action: action, IDs: op.IDs})...)
	}
	return ops
}

func valueOf(action string, t domain.Task) string {
	switch action {
	case "status.set":
		return t.Status
	case "priority.set":
		return t.Priority
	}
	return t.TagColor
}

// undoDelete restores each deleted block above the row that now follows its place. A row deleted
// with keep comes back alone, then takes back the rows it freed and any deleted with it, in order.
func undoDelete(before, after domain.Project) []Op {
	parentIn := make(map[string]string)
	for _, c := range after.Categories {
		for _, t := range c.Tasks {
			parentIn[t.ID] = t.ParentID
		}
	}
	left := func(t domain.Task) bool {
		_, ok := parentIn[t.ID]
		return ok
	}
	var ops []Op
	for _, c := range before.Categories {
		tasks := c.Tasks
		deleted := make(map[string]bool)
		for _, t := range tasks {
			if !left(t) {
				deleted[t.ID] = true
			}
		}
		// Above the next row the parent still holds; a parent that comes back takes its rows last, in order.
		anchor := func(i, from int) string {
			parent := tasks[i].ParentID
			if deleted[parent] {
				return ""
			}
			end := len(tasks)
			if pi := domain.ParentIndex(tasks, i); pi >= 0 {
				end = domain.BlockEnd(tasks, pi)
			}
			for _, t := range tasks[from:end] {
				if p, ok := parentIn[t.ID]; ok && p == parent {
					return t.ID
				}
			}
			return ""
		}
		for i := 0; i < len(tasks); i++ {
			t := tasks[i]
			if left(t) {
				if deleted[t.ParentID] {
					place := Op{Action: "task.place", IDs: []string{t.ID}, Cat: c.ID, Parent: t.ParentID}
					if next, _, ok := domain.SiblingBlock(tasks, i, 1); ok {
						place.Before = tasks[next].ID
					}
					ops = append(ops, place)
				}
				continue
			}
			end := domain.BlockEnd(tasks, i)
			if slices.ContainsFunc(tasks[i+1:end], left) {
				ops = append(ops, Op{Action: "task.restore", Cat: c.ID, Parent: t.ParentID, Before: anchor(i, i+1), Rows: []domain.Task{t}})
				continue
			}
			ops = append(ops, Op{Action: "task.restore", Cat: c.ID, Parent: t.ParentID, Before: anchor(i, end), Rows: slices.Clone(tasks[i:end])})
			i = end - 1
		}
	}
	return ops
}

// undoMove places each moved block back above the old sibling that follows it and stayed put,
// in their old order so blocks sharing that sibling land back in order.
func undoMove(before domain.Project, ids []string) []Op {
	picked := make(map[string]bool, len(ids))
	for _, id := range ids {
		picked[id] = true
	}
	moved := make(map[string]bool)
	for _, c := range before.Categories {
		for _, t := range domain.PickBlocks(c.Tasks, picked) {
			moved[t.ID] = true
		}
	}
	var ops []Op
	for _, c := range before.Categories {
		for i := 0; i < len(c.Tasks); {
			t, end := c.Tasks[i], i+1
			if picked[t.ID] {
				end = domain.BlockEnd(c.Tasks, i)
				place := Op{Action: "task.place", IDs: []string{t.ID}, Cat: c.ID, Parent: t.ParentID}
				for next, _, ok := domain.SiblingBlock(c.Tasks, i, 1); ok; next, _, ok = domain.SiblingBlock(c.Tasks, next, 1) {
					if !moved[c.Tasks[next].ID] {
						place.Before = c.Tasks[next].ID
						break
					}
				}
				ops = append(ops, place)
			}
			i = end
		}
	}
	return ops
}

// landing keeps the ops that change something, applied in turn on a copy of after.
func landing(after domain.Project, ops []Op) []Op {
	p := Clone(after)
	var out []Op
	for _, op := range ops {
		if _, err := Apply(&p, op); !errors.Is(err, ErrNoChange) {
			out = append(out, op)
		}
	}
	return out
}
