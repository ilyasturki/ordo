package operations_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

// opGens makes a random op of each App action from the rows of p; TestEveryAppActionHasAGenerator keys off it.
var opGens = map[string]func(r *rand.Rand, p *domain.Project) operations.Op{
	"task.add": func(r *rand.Rand, p *domain.Project) operations.Op {
		op := operations.Op{Action: "task.add", Cat: pickCat(r, p), Title: pickTitle(r)}
		if r.IntN(3) == 0 {
			op.Parent = pickRow(r, p)
		}
		return op
	},
	"task.insert":   insertGen("task.insert"),
	"separator.add": insertGen("separator.add"),
	"note.add":      insertGen("note.add"),
	"task.title": func(r *rand.Rand, p *domain.Project) operations.Op {
		id := pickRow(r, p)
		return operations.Op{Action: "task.title", IDs: []string{id}, Title: pickTitle(r), Base: rowOf(p, id).Title}
	},
	"task.description": func(r *rand.Rand, p *domain.Project) operations.Op {
		id := pickRow(r, p)
		return operations.Op{Action: "task.description", IDs: []string{id}, Text: pick(r, "", "details", "line one\nline two"), Base: rowOf(p, id).Description}
	},
	"task.swap": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "task.swap", IDs: []string{pickRow(r, p)}}
	},
	"task.attach": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "task.attach", IDs: []string{pickRow(r, p)}, Lines: []string{"![shot](attachments/0123456789abcdef0123456789abcdef.png)"}}
	},
	"task.delete": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "task.delete", IDs: pickRun(r, p), Keep: r.IntN(3) == 0}
	},
	"status.cycle": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "status.cycle", IDs: pickRun(r, p), Reverse: r.IntN(2) == 0}
	},
	"status.set": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "status.set", IDs: pickRun(r, p), Value: pick(r, domain.StatusTodo, domain.StatusInProgress, domain.StatusCompleted, domain.StatusCancelled)}
	},
	"priority.set": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "priority.set", IDs: pickRun(r, p), Value: pick(r, domain.PriorityOrder...)}
	},
	"tag.set": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "tag.set", IDs: pickRun(r, p), Value: pick(r, append([]string{""}, domain.TagColorCycle...)...)}
	},
	"task.kind": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "task.kind", IDs: pickRun(r, p), Value: pick(r, "", domain.KindNote)}
	},
	"task.nest": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "task.nest", IDs: pickRun(r, p)}
	},
	"task.unnest": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "task.unnest", IDs: pickRun(r, p)}
	},
	"task.shift": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "task.shift", IDs: pickRun(r, p), Up: r.IntN(2) == 0}
	},
	"task.move": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "task.move", IDs: pickRun(r, p), Cat: pickCat(r, p)}
	},
	"task.place": func(r *rand.Rand, p *domain.Project) operations.Op {
		op := operations.Op{Action: "task.place", IDs: pickRun(r, p), Cat: pickCat(r, p)}
		if parent := pickRow(r, p); r.IntN(3) == 0 && !slices.Contains(op.IDs, parent) {
			op.Parent = parent
		}
		if r.IntN(3) > 0 {
			op.Before = pickRow(r, p)
		}
		return op
	},
	"version.next": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "version.next", Cat: pickCat(r, p)}
	},
	"category.add": func(r *rand.Rand, p *domain.Project) operations.Op {
		op := operations.Op{Action: "category.add", Title: pick(r, "Docs", "Inbox", "v2.0", "Fix")}
		if r.IntN(2) == 0 {
			op.Before = pickCat(r, p)
		}
		return op
	},
	"category.rename": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "category.rename", Cat: pickCat(r, p), Title: pick(r, "Docs", "Later", "v1.3", "Fix")}
	},
	"category.renames": func(r *rand.Rand, p *domain.Project) operations.Op {
		a, b := pickCat(r, p), pickCat(r, p)
		if a == b {
			return operations.Op{Action: "category.renames", IDs: []string{a}, Lines: []string{pick(r, "v1", "v2", "Docs")}}
		}
		return operations.Op{Action: "category.renames", IDs: []string{a, b}, Lines: []string{pick(r, "v1", "v2", "Docs"), pick(r, "v1", "v2", "Later")}}
	},
	"category.delete": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "category.delete", Cat: pickCat(r, p)}
	},
	"category.place": func(r *rand.Rand, p *domain.Project) operations.Op {
		op := operations.Op{Action: "category.place", Cat: pickCat(r, p)}
		if r.IntN(3) > 0 {
			op.Before = pickCat(r, p)
		}
		return op
	},
	"category.pin": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "category.pin", Cat: pickCat(r, p), Value: strconv.FormatBool(r.IntN(2) == 0)}
	},
	"category.reverse": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.ReverseOp(p)
	},
	"row.pin": func(r *rand.Rand, p *domain.Project) operations.Op {
		op := operations.Op{Action: "row.pin", IDs: []string{pickCat(r, p)}, Value: strconv.FormatBool(r.IntN(2) == 0)}
		if r.IntN(3) == 0 {
			op.IDs = append(op.IDs, pickCat(r, p))
		}
		return op
	},
	"project.pin": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "project.pin", Value: strconv.FormatBool(r.IntN(2) == 0)}
	},
	"project.group": func(r *rand.Rand, p *domain.Project) operations.Op {
		return operations.Op{Action: "project.group", Value: pick(r, "", "Work", "Home")}
	},
}

func insertGen(action string) func(r *rand.Rand, p *domain.Project) operations.Op {
	return func(r *rand.Rand, p *domain.Project) operations.Op {
		op := operations.Op{Action: action, Cat: pickCat(r, p)}
		if action != "separator.add" || r.IntN(2) == 0 {
			op.Title = pickTitle(r)
		}
		if r.IntN(4) > 0 {
			op.IDs = []string{pickRow(r, p)}
		}
		if action == "note.add" && r.IntN(3) == 0 {
			op.Parent = pickRow(r, p)
		}
		return op
	}
}

func TestEveryAppActionHasAGenerator(t *testing.T) {
	for _, a := range operations.Actions {
		if a.Surface&operations.App != 0 && opGens[a.ID] == nil {
			t.Errorf("%s is offered in the app but property_test.go has no generator for it", a.ID)
		}
	}
}

// TestOpsRoundTrip applies random ops to random boards and checks each one that lands:
// the file stays valid and round-trips, the op Perform sends replays to the same project
// and changes nothing more the second time, and its Undo gives the project back.
func TestOpsRoundTrip(t *testing.T) {
	for seed := range uint64(150) {
		opsRoundTrip(t, seed, 25)
	}
}

func FuzzOpsRoundTrip(f *testing.F) {
	f.Add(uint64(0))
	f.Fuzz(func(t *testing.T, seed uint64) { opsRoundTrip(t, seed, 40) })
}

func opsRoundTrip(t *testing.T, seed uint64, steps int) {
	t.Helper()
	now := domain.Now
	domain.Now = func() time.Time { return time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { domain.Now = now })
	r := rand.New(rand.NewPCG(seed, 0x0d0))
	p := randomBoard(t, r)
	actions := slices.Sorted(func(yield func(string) bool) {
		for a := range opGens {
			if !yield(a) {
				return
			}
		}
	})
	for step := range steps {
		op := opGens[actions[r.IntN(len(actions))]](r, p)
		where := fmt.Sprintf("seed %d step %d %+v", seed, step, op)
		before := operations.Clone(*p)

		var view operations.View = operations.AllShown
		if op.Action == "task.shift" && r.IntN(2) == 0 {
			view = randomView(r, p)
		}
		_, wire, err := operations.PerformIn(p, op, view)
		if err != nil {
			if !reflect.DeepEqual(before, *p) {
				t.Fatalf("%s: refused with %v but changed the project", where, err)
			}
			continue
		}
		after := operations.Clone(*p)
		checkFile(t, where, after)

		if !operations.Replayable(wire.Action) {
			t.Fatalf("%s: Perform sent %s, which can't be queued", where, wire.Action)
		}
		replayed := operations.Clone(before)
		if _, err := operations.Apply(&replayed, wire); err != nil {
			t.Fatalf("%s: replaying %+v on the project before: %v", where, wire, err)
		}
		if got, want := plain(t, replayed), plain(t, after); got != want {
			t.Fatalf("%s: replaying %+v gave\n%s\nthe gesture gave\n%s", where, wire, got, want)
		}
		again := operations.Clone(after)
		if _, err := operations.Apply(&again, wire); !errors.Is(err, operations.ErrNoChange) {
			t.Fatalf("%s: replaying %+v twice = %v, want ErrNoChange", where, wire, err)
		}

		undo := operations.Undo(before, after, wire)
		if len(undo) == 0 {
			t.Fatalf("%s: %s has no undo", where, wire.Action)
		}
		undone := operations.Clone(after)
		for _, u := range undo {
			if _, err := operations.Apply(&undone, u); err != nil && !errors.Is(err, operations.ErrNoChange) {
				t.Fatalf("%s: undo %+v: %v", where, u, err)
			}
		}
		if got, want := plain(t, undone), plain(t, before); got != want {
			t.Fatalf("%s: undo %+v gave\n%s\nwant\n%s", where, undo, got, want)
		}
	}
}

func checkFile(t *testing.T, where string, p domain.Project) {
	t.Helper()
	if err := domain.ValidateProjectText(p); err != nil {
		t.Fatalf("%s: invalid text: %v", where, err)
	}
	seen := map[string]bool{}
	for _, c := range p.Categories() {
		for _, id := range append([]string{c.ID}, rowIDs(c)...) {
			if seen[id] {
				t.Fatalf("%s: id %s twice", where, id)
			}
			seen[id] = true
		}
	}
	names := map[string]bool{}
	for _, c := range p.Categories() {
		if !c.Loose {
			if names[domain.NormalizeName(c.Name)] {
				t.Fatalf("%s: two notes named %q:\n%s", where, c.Name, plain(t, p))
			}
			names[domain.NormalizeName(c.Name)] = true
		}
	}
	normal := operations.Clone(p)
	domain.NormalizeNesting(&normal)
	if !reflect.DeepEqual(normal, p) {
		t.Fatalf("%s: nesting not normal:\n%s", where, plain(t, p))
	}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var back domain.Project
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("%s: %v", where, err)
	}
	if !reflect.DeepEqual(back, p) {
		t.Fatalf("%s: the file doesn't read back as written", where)
	}
}

func rowIDs(c domain.Category) []string {
	ids := make([]string, len(c.Tasks))
	for i, row := range c.Tasks {
		ids[i] = row.ID
	}
	return ids
}

func randomBoard(t *testing.T, r *rand.Rand) *domain.Project {
	t.Helper()
	p := &domain.Project{ID: "p", Name: "P", Tasks: domain.Rows([]domain.Category{})}
	names := []string{"Feature", "v1.2", "Fix", "Later"}
	for i := range 1 + r.IntN(3) {
		p.AddCategory(domain.Category{ID: fmt.Sprintf("c%d", i), Name: names[i]})
	}
	for i := range r.IntN(3) {
		if _, err := operations.CreateTask(p, "", operations.TaskFields{ID: fmt.Sprintf("l%d", i), Title: pickTitle(r)}); err != nil {
			t.Fatal(err)
		}
	}
	for i := range r.IntN(12) {
		cat := p.Categories()[r.IntN(len(p.Categories()))].ID
		f := operations.TaskFields{ID: fmt.Sprintf("r%d", i), Title: pickTitle(r)}
		switch r.IntN(6) {
		case 0:
			f.Kind = domain.KindSeparator
		case 1:
			f.Kind = domain.KindNote
		case 2, 3:
			if ci, err := p.FindCategoryByID(cat); err == nil && len(p.Categories()[ci].Tasks) > 0 {
				f.ParentID = p.Categories()[ci].Tasks[r.IntN(len(p.Categories()[ci].Tasks))].ID
			}
		}
		if _, err := operations.CreateTask(p, cat, f); err != nil {
			f.ParentID = ""
			if _, err := operations.CreateTask(p, cat, f); err != nil {
				t.Fatalf("seeding %+v: %v", f, err)
			}
		}
	}
	return p
}

type hidingView map[string][]bool

func (v hidingView) Shown(cat domain.Category) []bool         { return v[cat.ID] }
func (v hidingView) Filtering() bool                          { return true }
func (v hidingView) Folded(string) bool                       { return false }
func (v hidingView) CategoryVisible(cat domain.Category) bool { return true }

func randomView(r *rand.Rand, p *domain.Project) hidingView {
	v := hidingView{}
	for _, c := range p.Categories() {
		shown := make([]bool, len(c.Tasks))
		for i := range shown {
			shown[i] = r.IntN(3) > 0
		}
		v[c.ID] = shown
	}
	return v
}

func pick(r *rand.Rand, values ...string) string { return values[r.IntN(len(values))] }

func pickTitle(r *rand.Rand) string {
	return pick(r, "alpha", "beta", "gamma", "delta", "release notes")
}

func pickCat(r *rand.Rand, p *domain.Project) string {
	if len(p.Categories()) == 0 || r.IntN(20) == 0 {
		return "gone"
	}
	return p.Categories()[r.IntN(len(p.Categories()))].ID
}

func allRows(p *domain.Project) []string {
	var ids []string
	for _, c := range p.Categories() {
		ids = append(ids, rowIDs(c)...)
	}
	return ids
}

func pickRow(r *rand.Rand, p *domain.Project) string {
	rows := allRows(p)
	if len(rows) == 0 || r.IntN(20) == 0 {
		return "gone"
	}
	return rows[r.IntN(len(rows))]
}

// pickRun is one row, or a run of rows in one category as a visual selection sends it.
func pickRun(r *rand.Rand, p *domain.Project) []string {
	if len(p.Categories()) == 0 || r.IntN(2) == 0 {
		return []string{pickRow(r, p)}
	}
	ids := rowIDs(p.Categories()[r.IntN(len(p.Categories()))])
	if len(ids) == 0 {
		return []string{pickRow(r, p)}
	}
	lo := r.IntN(len(ids))
	return ids[lo : lo+1+r.IntN(len(ids)-lo)]
}

func rowOf(p *domain.Project, id string) domain.Task {
	if ci, ti, err := operations.LocateTask(p, id); err == nil {
		return p.Categories()[ci].Tasks[ti]
	}
	return domain.Task{}
}
