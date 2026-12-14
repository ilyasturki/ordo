package operations

import (
	"errors"
	"strings"
	"testing"

	"github.com/ilyasturki/ordo/internal/domain"
)

// shape renders the first category as titles, each prefixed with one ">" per level.
func shape(p *domain.Project) []string {
	tasks := p.Categories()[0].Tasks
	out := make([]string, 0, len(tasks))
	for i, task := range tasks {
		title := strings.Repeat(">", domain.Depth(tasks, i)) + task.Title
		if task.IsSeparator() {
			title = "--" + task.Title
		}
		out = append(out, title)
	}
	return out
}

func TestCreateSubtaskLandsLastUnderItsParent(t *testing.T) {
	p, cid := projectWithTasks(t, "parent", "next")
	parent := p.Categories()[0].Tasks[0].ID

	for _, title := range []string{"one", "two"} {
		if _, err := CreateTask(p, cid, TaskFields{Title: title, ParentID: parent}); err != nil {
			t.Fatalf("create %s: %v", title, err)
		}
	}
	if got := shape(p); !equal(got, []string{"parent", ">one", ">two", "next"}) {
		t.Fatalf("shape = %v", got)
	}

	child := p.Categories()[0].Tasks[1].ID
	if _, err := CreateTask(p, cid, TaskFields{Title: "deep", ParentID: child}); err != nil {
		t.Fatalf("nesting under a subtask: %v", err)
	}
	note, err := CreateTask(p, cid, TaskFields{Kind: domain.KindNote, Title: "why", ParentID: child})
	if err != nil {
		t.Fatalf("a note under a subtask: %v", err)
	}
	if _, err := CreateTask(p, cid, TaskFields{Title: "from the note", ParentID: note.ID}); err != nil {
		t.Fatalf("a task under a note: %v", err)
	}
	want := []string{"parent", ">one", ">>deep", ">>why", ">>>from the note", ">two", "next"}
	if got := shape(p); !equal(got, want) {
		t.Fatalf("shape = %v, want %v", got, want)
	}
	if _, err := CreateTask(p, cid, TaskFields{Title: "x", ParentID: "ghost"}); !errors.Is(err, domain.ErrTaskNotFound) {
		t.Fatalf("unknown parent: err = %v, want ErrTaskNotFound", err)
	}
	if _, err := CreateTask(p, cid, TaskFields{Kind: domain.KindSeparator, ParentID: parent}); !errors.Is(err, domain.ErrSeparatorNest) {
		t.Fatalf("nested separator: err = %v, want ErrSeparatorNest", err)
	}
	sep, err := CreateTask(p, cid, TaskFields{Kind: domain.KindSeparator, Title: "later"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CreateTask(p, cid, TaskFields{Title: "x", ParentID: sep.ID}); !errors.Is(err, domain.ErrSeparatorNest) {
		t.Fatalf("a row under a separator: err = %v, want ErrSeparatorNest", err)
	}
}

func TestCreateTaskAfterKeepsBlocksWhole(t *testing.T) {
	p, cid := projectWithTasks(t, "parent", "next")
	parent := p.Categories()[0].Tasks[0].ID
	if _, err := CreateTask(p, cid, TaskFields{Title: "child", ParentID: parent}); err != nil {
		t.Fatal(err)
	}
	child := p.Categories()[0].Tasks[1].ID

	if _, err := CreateTaskAfter(p, cid, TaskFields{Title: "sibling"}, parent); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateTaskAfter(p, cid, TaskFields{Title: "twin"}, child); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateTaskAfter(p, cid, TaskFields{Kind: domain.KindSeparator}, child); err != nil {
		t.Fatal(err)
	}
	want := []string{"parent", ">child", ">twin", "--", "sibling", "next"}
	if got := shape(p); !equal(got, want) {
		t.Fatalf("shape = %v, want %v", got, want)
	}
}

func TestDeleteTaskTakesSubtasks(t *testing.T) {
	p, cid := projectWithTasks(t, "parent", "next")
	parent := p.Categories()[0].Tasks[0].ID
	if _, err := CreateTask(p, cid, TaskFields{Title: "child", ParentID: parent}); err != nil {
		t.Fatal(err)
	}
	if _, err := DeleteTask(p, cid, parent); err != nil {
		t.Fatal(err)
	}
	if got := shape(p); !equal(got, []string{"next"}) {
		t.Fatalf("shape = %v", got)
	}
}

func TestMoveTaskWithinCategoryMovesBlocks(t *testing.T) {
	p, cid := projectWithTasks(t, "a", "b")
	a := p.Categories()[0].Tasks[0].ID
	if _, err := CreateTask(p, cid, TaskFields{Title: "a1", ParentID: a}); err != nil {
		t.Fatal(err)
	}
	if _, err := MoveTaskWithinCategory(p, cid, a, 1); err != nil {
		t.Fatal(err)
	}
	if got := shape(p); !equal(got, []string{"b", "a", ">a1"}) {
		t.Fatalf("shape = %v", got)
	}
	if _, err := MoveTaskWithinCategory(p, cid, p.Categories()[0].Tasks[2].ID, -1); !errors.Is(err, ErrNoChange) {
		t.Fatalf("a lone subtask can't leave its parent: err = %v", err)
	}

	const stamp = "2000-01-01T00:00:00Z"
	p.Tasks[0].UpdatedAt = stamp
	if _, err := MoveTaskWithinCategory(p, cid, p.Categories()[0].Tasks[0].ID, 2); !errors.Is(err, ErrNoChange) {
		t.Fatalf("a move past the end: err = %v", err)
	}
	if got := shape(p); !equal(got, []string{"b", "a", ">a1"}) || p.Categories()[0].UpdatedAt != stamp {
		t.Fatalf("a refused move left shape %v and updated_at %q", got, p.Categories()[0].UpdatedAt)
	}
}

func TestPlacingARowUnderOneItHoldsIsRefusedInAnyCategory(t *testing.T) {
	p, cid := projectWithTasks(t, "parent")
	parent := p.Categories()[0].Tasks[0].ID
	child, err := CreateTask(p, cid, TaskFields{Title: "child", ParentID: parent})
	if err != nil {
		t.Fatal(err)
	}
	p.AddCategory(domain.Category{ID: "other", Name: "Other"})

	for _, cat := range []string{cid, "other"} {
		_, err := Apply(p, Op{Action: "task.place", IDs: []string{parent}, Cat: cat, Parent: child.ID})
		if msg, _ := Explain(err); VerdictOf(err) != Refused || msg != "Can't nest a row under itself" {
			t.Fatalf("into %s: err = %v", cat, err)
		}
	}
	if got := shape(p); !equal(got, []string{"parent", ">child"}) {
		t.Fatalf("shape = %v", got)
	}
}

func TestSubCategoriesAreRefused(t *testing.T) {
	p, _ := projectWithTasks(t)
	parent := p.Categories()[0].ID
	if _, err := Apply(p, Op{Action: "category.add", New: "new", Title: "sub", Parent: parent}); !errors.Is(err, ErrSubCategories) {
		t.Fatalf("category.add with a parent: err = %v, want ErrSubCategories", err)
	}
	if _, err := Apply(p, Op{Action: "category.nest", Cat: parent, Parent: parent}); !errors.Is(err, ErrSubCategories) {
		t.Fatalf("category.nest: err = %v, want ErrSubCategories", err)
	}
	if len(p.Categories()) != 1 {
		t.Fatalf("categories = %+v", p.Categories())
	}
}

func TestAnAddQueuedInASubCategoryIsGoneOnceItIsANote(t *testing.T) {
	p := &domain.Project{LegacyCategories: []domain.Category{
		{ID: "work", Name: "work"},
		{ID: "meeting", Name: "meeting", LegacyParentID: "work", Tasks: []domain.Task{{ID: "said", Title: "said", Kind: domain.KindNote}}},
	}}
	domain.NormalizeNesting(p)
	_, err := Apply(p, Op{Action: "task.add", New: "late", Cat: "meeting", Title: "late"})
	if VerdictOf(err) != Gone {
		t.Fatalf("err = %v, want gone", err)
	}
	if got := shape(p); !equal(got, []string{"meeting", ">said"}) {
		t.Fatalf("shape = %v", got)
	}
}
