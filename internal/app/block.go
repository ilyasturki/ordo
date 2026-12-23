package app

import (
	"github.com/ilyasturki/ordo/internal/domain"
)

// block is a top-level row with the rows under it, at every depth. A top-level note, or a
// task with rows under it, draws as a card titled by it; any other top-level row is loose and
// shares a headerless card with the loose rows beside it.
type block struct {
	head domain.Task
	at   int
	// rows share the project's backing array: rows[i] is the project's row at+1+i.
	rows []domain.Task
}

func blockAt(tasks []domain.Task, i int) block {
	return block{head: tasks[i], at: i, rows: domain.Subtree(tasks, i)}
}

// blockOf is the block holding the row at i, the row itself when it is top-level.
func blockOf(tasks []domain.Task, i int) block {
	return blockAt(tasks, domain.RootIndex(tasks, i))
}

func blocks(tasks []domain.Task) []block {
	var out []block
	for _, i := range domain.TopLevel(tasks) {
		out = append(out, blockAt(tasks, i))
	}
	return out
}

// index is the place in rows of the project's row i, -1 for the head.
func (b block) index(row int) int { return row - b.at - 1 }

func (b block) row(i int) domain.Task {
	if i == b.at {
		return b.head
	}
	return b.rows[b.index(i)]
}

// titled is true when the block draws as a card with a header.
func (b block) titled() bool {
	return b.head.IsNote() || len(b.rows) > 0
}

// headed reports whether the row at i is a card's header.
func headed(tasks []domain.Task, i int) bool {
	return tasks[i].ParentID == "" && (tasks[i].IsNote() || domain.HasChildren(tasks, i))
}

func topNote(t domain.Task) bool { return t.ParentID == "" && t.IsNote() }

func (b block) statusCounts() domain.StatusCounts { return domain.CountStatuses(b.rows) }

func (b block) aggregateStatus() string { return domain.StatusOf(b.rows) }
