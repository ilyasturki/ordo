package operations_test

import (
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

const maxRandomDepth = 4

func randomTree(r *rand.Rand) *domain.Project {
	p := &domain.Project{ID: "p1", Name: "Random"}
	n := 0
	for c := range 1 + r.Intn(3) {
		cat := domain.Category{ID: fmt.Sprintf("c%d", c), Name: fmt.Sprintf("c%d", c), Tasks: []domain.Task{}}
		var open []string
		for range r.Intn(12) {
			n++
			row := domain.Task{ID: fmt.Sprintf("r%d", n), Title: fmt.Sprintf("r%d", n)}
			switch k := r.Intn(10); {
			case k == 0:
				row.Kind, open = domain.KindSeparator, nil
				cat.Tasks = append(cat.Tasks, row)
				continue
			case k < 3:
				row.Kind = domain.KindNote
			default:
				row.Status = domain.StatusTodo
			}
			depth := r.Intn(min(len(open), maxRandomDepth) + 1)
			if depth > 0 {
				row.ParentID = open[depth-1]
			}
			open = append(open[:depth], row.ID)
			cat.Tasks = append(cat.Tasks, row)
		}
		p.AddCategory(cat)
	}
	if r.Intn(2) == 0 {
		loose := domain.Task{ID: "loose", Title: "loose", Status: domain.StatusTodo}
		p.Tasks = slices.Insert(p.Tasks, r.Intn(len(p.Categories())+1), loose)
		p.Tasks = domain.NormalizeRows(p.Tasks)
	}
	return p
}

func allRowIDs(p *domain.Project) []string {
	var ids []string
	for _, c := range p.Categories() {
		for _, t := range c.Tasks {
			ids = append(ids, t.ID)
		}
	}
	return ids
}

func randomTreeOp(r *rand.Rand, p *domain.Project) operations.Op {
	ids := allRowIDs(p)
	pick := func() string { return ids[r.Intn(len(ids))] }
	maybe := func() string {
		if r.Intn(2) == 0 {
			return ""
		}
		return pick()
	}
	some := func() []string {
		out := []string{pick()}
		for range r.Intn(3) {
			if id := pick(); !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
		return out
	}
	switch r.Intn(4) {
	case 0:
		return operations.Op{Action: "task.nest", IDs: []string{pick()}}
	case 1:
		return operations.Op{Action: "task.unnest", IDs: []string{pick()}}
	case 2:
		return operations.Op{Action: "task.delete", IDs: some(), Keep: r.Intn(2) == 0}
	}
	cat := p.Categories()[r.Intn(len(p.Categories()))].ID
	if r.Intn(4) == 0 {
		cat = ""
	}
	return operations.Op{Action: "task.place", IDs: some(), Cat: cat, Parent: maybe(), Before: maybe()}
}

// treeFault names the first way p breaks the row tree's rules, or is empty.
func treeFault(p *domain.Project) string {
	seen := make(map[string]domain.Task, len(p.Tasks))
	for _, t := range p.Tasks {
		if _, dup := seen[t.ID]; dup {
			return "row " + t.ID + " is there twice"
		}
		if parent, ok := seen[t.ParentID]; t.ParentID != "" && (!ok || !parent.Nests() || (!t.Nests() && parent.ParentID != "")) {
			return "row " + t.ID + " sits under " + t.ParentID
		}
		seen[t.ID] = t
	}
	if !reflect.DeepEqual(domain.NormalizeRows(slices.Clone(p.Tasks)), p.Tasks) {
		return "the rows are out of order"
	}
	return ""
}

func treeShape(p *domain.Project) string {
	var b strings.Builder
	for _, c := range p.Categories() {
		b.WriteString(c.ID + ":")
		for i, t := range c.Tasks {
			b.WriteString(" " + strings.Repeat(">", domain.Depth(c.Tasks, i)) + t.ID)
			if t.Kind != "" {
				b.WriteString("(" + t.Kind + ")")
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

func land(t *testing.T, p *domain.Project, ops ...operations.Op) {
	t.Helper()
	for _, op := range ops {
		_, err := operations.Apply(p, op)
		if v := operations.VerdictOf(err); err != nil && !errors.Is(err, operations.ErrNoChange) && v != operations.Refused && v != operations.Gone {
			t.Fatalf("%+v: %v", op, err)
		}
	}
}

func TestRandomTreesSurviveNestPlaceDeleteUndoAndReplay(t *testing.T) {
	for seed := range int64(400) {
		r := rand.New(rand.NewSource(seed))
		p := randomTree(r)
		if fault := treeFault(p); fault != "" {
			t.Fatalf("seed %d: the generator's tree: %s\n%s", seed, fault, treeShape(p))
		}
		for step := range 25 {
			if len(allRowIDs(p)) == 0 {
				break
			}
			before := operations.Clone(*p)
			op := randomTreeOp(r, p)
			other := randomTreeOp(r, p)
			fail := func(format string, args ...any) {
				t.Helper()
				t.Fatalf("seed %d step %d, %+v on\n%s%s", seed, step, op, treeShape(&before), fmt.Sprintf(format, args...))
			}

			_, wire, err := operations.Perform(p, op)
			if err != nil {
				if plain(t, *p) != plain(t, before) {
					fail("refused with %v, yet it left\n%s", err, treeShape(p))
				}
				continue
			}
			if fault := treeFault(p); fault != "" {
				fail("%s:\n%s", fault, treeShape(p))
			}
			if !operations.Replayable(wire.Action) {
				fail("queued %+v", wire)
			}
			if op.Action != "task.delete" && len(p.Tasks) != len(before.Tasks) {
				fail("lost or gained rows:\n%s", treeShape(p))
			}

			file := operations.Clone(before)
			for range 2 {
				land(t, &file, wire)
				if plain(t, file) != plain(t, *p) {
					fail("the queued %+v left the file at\n%swant\n%s", wire, treeShape(&file), treeShape(p))
				}
			}

			changed := operations.Clone(before)
			land(t, &changed, other, wire)
			once := operations.Clone(changed)
			land(t, &changed, wire)
			if fault := treeFault(&changed); fault != "" {
				fail("after %+v, the queued %+v: %s:\n%s", other, wire, fault, treeShape(&changed))
			}
			if plain(t, changed) != plain(t, once) {
				fail("after %+v, the queued %+v landed twice left\n%swant\n%s", other, wire, treeShape(&changed), treeShape(&once))
			}

			undone := operations.Clone(*p)
			undo := operations.Undo(before, *p, wire)
			for range 2 {
				land(t, &undone, undo...)
				if plain(t, undone) != plain(t, before) {
					fail("undo %+v left\n%s", undo, treeShape(&undone))
				}
			}
		}
	}
}
