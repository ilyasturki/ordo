package operations_test

import (
	"reflect"
	"testing"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

func catIDs(p *domain.Project) []string {
	var ids []string
	for _, c := range p.Categories {
		ids = append(ids, c.ID)
	}
	return ids
}

func threeCategories() *domain.Project {
	return &domain.Project{ID: "p", Name: "P", Categories: []domain.Category{
		{ID: "a", Name: "A", Pinned: true}, {ID: "b", Name: "B", Pinned: true},
		{ID: "c", Name: "C"}, {ID: "d", Name: "D"}, {ID: "e", Name: "E"},
	}}
}

func TestReverseFlipsThePinnedAndTheUnpinnedRunAndUndoesInOneOp(t *testing.T) {
	p := threeCategories()
	before := operations.Clone(*p)
	op := operations.ReverseOp(p)
	if _, err := operations.Apply(p, op); err != nil {
		t.Fatal(err)
	}
	if got := catIDs(p); !reflect.DeepEqual(got, []string{"b", "a", "e", "d", "c"}) {
		t.Fatalf("reversed: %v", got)
	}
	undo := operations.Undo(before, *p, op)
	if len(undo) != 1 {
		t.Fatalf("undo: %+v", undo)
	}
	if _, err := operations.Apply(p, undo[0]); err != nil {
		t.Fatal(err)
	}
	if got := catIDs(p); !reflect.DeepEqual(got, []string{"a", "b", "c", "d", "e"}) {
		t.Fatalf("undone: %v", got)
	}
}

func TestReverseReplaysOnAProjectThatDrifted(t *testing.T) {
	p := threeCategories()
	op := operations.ReverseOp(p)
	p.Categories = append(p.Categories, domain.Category{ID: "f", Name: "F"})
	p.Categories = append(p.Categories[:3], p.Categories[4:]...)
	if _, err := operations.Apply(p, op); err != nil {
		t.Fatal(err)
	}
	if got := catIDs(p); !reflect.DeepEqual(got, []string{"b", "a", "e", "c", "f"}) {
		t.Fatalf("replayed: %v", got)
	}
	if _, err := operations.Apply(p, op); err != operations.ErrNoChange {
		t.Fatalf("replayed twice: %v", err)
	}
}

func TestReverseOfOneCategoryChangesNothing(t *testing.T) {
	p := &domain.Project{ID: "p", Name: "P", Categories: []domain.Category{{ID: "a", Name: "A"}}}
	if _, err := operations.Apply(p, operations.ReverseOp(p)); err != operations.ErrNoChange {
		t.Fatalf("err = %v", err)
	}
}
