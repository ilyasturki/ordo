package operations_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

func projectWithCategories(names ...string) *domain.Project {
	p := &domain.Project{ID: "p1", Name: "Test"}
	for _, n := range names {
		cat, _ := domain.NewCategory(n)
		p.AddCategory(cat)
	}
	return p
}

func categoryOrder(p *domain.Project) []string {
	names := make([]string, len(p.Categories()))
	for i, c := range p.Categories() {
		names[i] = c.Name
	}
	return names
}

func TestCreateCategory(t *testing.T) {
	p := projectWithCategories()

	got, err := operations.CreateCategory(p, "Feature")
	if err != nil {
		t.Fatalf("CreateCategory: %v", err)
	}
	if got.Name != "Feature" || got.ID == "" {
		t.Fatalf("returned category = %+v", got)
	}
	if len(p.Categories()) != 1 {
		t.Fatalf("project holds %d categories, want 1", len(p.Categories()))
	}
}

func TestCreateCategory_DuplicateCaseInsensitive(t *testing.T) {
	p := projectWithCategories("Feature")

	_, err := operations.CreateCategory(p, "feature")
	if !errors.Is(err, domain.ErrDuplicateCategoryName) {
		t.Fatalf("err = %v, want ErrDuplicateCategoryName", err)
	}
}

func TestCreateCategory_EmptyRejected(t *testing.T) {
	p := projectWithCategories()

	_, err := operations.CreateCategory(p, "   ")
	if !errors.Is(err, operations.ErrNameRequired) {
		t.Fatalf("err = %v, want ErrNameRequired", err)
	}
}

func TestRenameCategory(t *testing.T) {
	p := projectWithCategories("Feature")
	id := p.Categories()[0].ID

	got, err := operations.RenameCategory(p, id, "Fix")
	if err != nil {
		t.Fatalf("RenameCategory: %v", err)
	}
	if got.Name != "Fix" {
		t.Fatalf("returned name = %q, want Fix", got.Name)
	}
	if p.Categories()[0].Name != "Fix" {
		t.Fatalf("stored name = %q, want Fix", p.Categories()[0].Name)
	}
}

func TestRenameCategory_DuplicateRejected(t *testing.T) {
	p := projectWithCategories("Feature", "Fix")
	id := p.Categories()[1].ID

	_, err := operations.RenameCategory(p, id, "feature")
	if !errors.Is(err, domain.ErrDuplicateCategoryName) {
		t.Fatalf("err = %v, want ErrDuplicateCategoryName", err)
	}
}

func TestRenameCategory_UnknownCategory(t *testing.T) {
	p := projectWithCategories("Feature")

	_, err := operations.RenameCategory(p, "nope", "Fix")
	if !errors.Is(err, domain.ErrCategoryNotFound) {
		t.Fatalf("err = %v, want ErrCategoryNotFound", err)
	}
}

func TestMoveCategory_Down(t *testing.T) {
	p := projectWithCategories("A", "B", "C")
	id := p.Categories()[0].ID

	_, err := operations.MoveCategory(p, id, 1)
	if err != nil {
		t.Fatalf("MoveCategory: %v", err)
	}
	if order := categoryOrder(p); order[0] != "B" || order[1] != "A" {
		t.Fatalf("order = %v, want B,A,C", order)
	}
}

func TestMoveCategory_UpAtTopIsNoChange(t *testing.T) {
	p := projectWithCategories("A", "B")
	id := p.Categories()[0].ID

	_, err := operations.MoveCategory(p, id, -1)
	if !errors.Is(err, operations.ErrNoChange) {
		t.Fatalf("err = %v, want ErrNoChange", err)
	}
}

func categoryIDs(p *domain.Project) []string {
	ids := make([]string, len(p.Categories()))
	for i, c := range p.Categories() {
		ids[i] = c.ID
	}
	return ids
}

// placeBoard is a, b, c.
func placeBoard(t *testing.T) *domain.Project {
	t.Helper()
	p := &domain.Project{ID: "p1", Name: "Test"}
	for _, id := range []string{"a", "b", "c"} {
		if _, err := operations.Apply(p, operations.Op{Action: "category.add", New: id, Title: id}); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func TestPlaceCategory(t *testing.T) {
	for _, tc := range []struct {
		name      string
		cat, dest string
		want      []string
	}{
		{"up", "b", "a", []string{"b", "a", "c"}},
		{"down", "a", "c", []string{"b", "a", "c"}},
		{"last", "a", "", []string{"b", "c", "a"}},
		{"a before that is gone lands it last", "a", "gone", []string{"b", "c", "a"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := placeBoard(t)
			out, err := operations.Apply(p, operations.Op{Action: "category.place", Cat: tc.cat, Before: tc.dest})
			if err != nil {
				t.Fatal(err)
			}
			if out.Msg != "Moved “"+tc.cat+"”" || out.Row != tc.cat {
				t.Fatalf("outcome = %+v", out)
			}
			if got := categoryIDs(p); !slices.Equal(got, tc.want) {
				t.Fatalf("order = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPlaceCategoryWhereItAlreadyIsChangesNothing(t *testing.T) {
	for _, tc := range []struct{ cat, dest string }{
		{"a", "b"}, {"c", ""}, {"c", "gone"}, {"b", "b"},
	} {
		p := placeBoard(t)
		before := operations.Clone(*p)
		if _, err := operations.Apply(p, operations.Op{Action: "category.place", Cat: tc.cat, Before: tc.dest}); !errors.Is(err, operations.ErrNoChange) {
			t.Fatalf("%s above %q: %v", tc.cat, tc.dest, err)
		}
		if !reflect.DeepEqual(before, *p) {
			t.Fatalf("%s above %q changed the project", tc.cat, tc.dest)
		}
	}
}

func TestPlacingACategoryOnAChangedFile(t *testing.T) {
	place := operations.Op{Action: "category.place", Cat: "c", Before: "b"}
	p := placeBoard(t)
	if _, err := operations.Apply(p, operations.Op{Action: "category.delete", Cat: "b"}); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.Apply(p, place); !errors.Is(err, operations.ErrNoChange) {
		t.Fatalf("already last with its before gone: %v", err)
	}
	place.Cat = "a"
	if _, err := operations.Apply(p, place); err != nil {
		t.Fatal(err)
	}
	if got, want := categoryIDs(p), []string{"c", "a"}; !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
	if _, err := operations.Apply(p, operations.Op{Action: "category.add", New: "n", Title: "n"}); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.Apply(p, operations.Op{Action: "category.place", Cat: "c", Before: "n"}); err != nil {
		t.Fatal(err)
	}
	if got, want := categoryIDs(p), []string{"a", "c", "n"}; !slices.Equal(got, want) {
		t.Fatalf("beside a category added since: order = %v, want %v", got, want)
	}
	_, err := operations.Apply(p, operations.Op{Action: "category.place", Cat: "b", Before: "c"})
	if !errors.Is(err, domain.ErrCategoryNotFound) || operations.VerdictOf(err) != operations.Gone {
		t.Fatalf("a category deleted elsewhere: %v", err)
	}
}

func TestDeleteCategory_CascadesTasks(t *testing.T) {
	p := projectWithCategories("A", "B")
	// give A a task so we prove the cascade removes it with the category
	task, _ := domain.NewTask("t")
	p.AddTask(0, task)
	id := p.Categories()[0].ID

	if err := operations.DeleteCategory(p, id); err != nil {
		t.Fatalf("DeleteCategory: %v", err)
	}
	if len(p.Categories()) != 1 || p.Categories()[0].Name != "B" {
		t.Fatalf("after delete categories = %v, want [B]", categoryOrder(p))
	}
}

func TestDeleteCategory_Unknown(t *testing.T) {
	p := projectWithCategories("A")

	if err := operations.DeleteCategory(p, "nope"); !errors.Is(err, domain.ErrCategoryNotFound) {
		t.Fatalf("err = %v, want ErrCategoryNotFound", err)
	}
}

func TestCategoryClashStepsANumber(t *testing.T) {
	p := projectWithCategories("Sprint 1", "Sprint 3", "Sprint 4")
	got := operations.CategoryClash(p, operations.Op{Action: "category.rename", Cat: p.Categories()[0].ID, Title: "Sprint 3"})
	if got == nil || got.Taken != p.Categories()[1].ID || got.This != "Sprint 3 (2)" || got.Other != "Sprint 3 (2)" || got.Up != "Sprint 5" || got.Down != "Sprint 2" {
		t.Fatalf("clash = %+v", got)
	}

	add := operations.CategoryClash(p, operations.Op{Action: "category.add", Title: "Sprint 1"})
	if add == nil || add.Up != "Sprint 2" || add.Down != "" {
		t.Fatalf("add clash = %+v, want up Sprint 2 and no down", add)
	}
}

func renames(rs []operations.Rename) string {
	var out []string
	for _, r := range rs {
		out = append(out, r.From+">"+r.To)
	}
	return strings.Join(out, ", ")
}

func TestCategoryClashProposals(t *testing.T) {
	cases := []struct {
		name      string
		cats      []string
		edit      int
		typed     string
		shiftUp   string
		shiftDown string
		up, down  string
		noClash   bool
	}{
		{name: "1 to 2 among 1 2 3", cats: []string{"1", "2", "3"}, edit: 0, typed: "2", shiftUp: "3>4, 2>3, 1>2", shiftDown: "2>1, 1>2", up: "4"},
		{name: "3 to 2 among 1 2 3", cats: []string{"1", "2", "3"}, edit: 2, typed: "2", shiftUp: "2>3, 3>2", up: "4"},
		{name: "2 to 3 among 1 2 3", cats: []string{"1", "2", "3"}, edit: 1, typed: "3", shiftUp: "3>4, 2>3", shiftDown: "3>2, 2>3", up: "4"},
		{name: "2 to 1 among 1 2 3", cats: []string{"1", "2", "3"}, edit: 1, typed: "1", shiftUp: "1>2, 2>1", up: "4"},
		{name: "3 to 1 among 1 2 3", cats: []string{"1", "2", "3"}, edit: 2, typed: "1", shiftUp: "2>3, 1>2, 3>1", up: "4"},
		{name: "1 to 3 among 1 2 3", cats: []string{"1", "2", "3"}, edit: 0, typed: "3", shiftUp: "3>4, 1>3", shiftDown: "2>1, 3>2, 1>3", up: "4"},
		{name: "versions", cats: []string{"0.16.1", "0.16.2", "0.16.3"}, edit: 0, typed: "0.16.2", shiftUp: "0.16.3>0.16.4, 0.16.2>0.16.3, 0.16.1>0.16.2", shiftDown: "0.16.2>0.16.1, 0.16.1>0.16.2", up: "0.16.4"},
		{name: "version down", cats: []string{"0.16.1", "0.16.2"}, edit: 1, typed: "0.16.1", shiftUp: "0.16.1>0.16.2, 0.16.2>0.16.1", up: "0.16.3"},
		{name: "v1 to v2", cats: []string{"v1", "v2"}, edit: 0, typed: "v2", shiftUp: "v2>v3, v1>v2", shiftDown: "v2>v1, v1>v2", up: "v3"},
		{name: "down cascade", cats: []string{"Sprint 1", "Sprint 2", "Sprint 3", "Sprint 9"}, edit: 3, typed: "Sprint 2", shiftUp: "Sprint 3>Sprint 4, Sprint 2>Sprint 3, Sprint 9>Sprint 2", up: "Sprint 4"},
		{name: "shift down", cats: []string{"5", "6", "9"}, edit: 2, typed: "6", shiftUp: "6>7, 9>6", shiftDown: "5>4, 6>5, 9>6", up: "7", down: "4"},
		{name: "down stops at one", cats: []string{"Sprint 1", "Sprint 9"}, edit: 1, typed: "Sprint 1", shiftUp: "Sprint 1>Sprint 2, Sprint 9>Sprint 1", up: "Sprint 2"},
		{name: "suffix kept", cats: []string{"v1.3.0 - polish", "v1.3.1 - polish", "x"}, edit: 2, typed: "v1.3.1 - polish", shiftUp: "v1.3.1 - polish>v1.3.2 - polish, x>v1.3.1 - polish", up: "v1.3.2 - polish"},
		{name: "words have no number", cats: []string{"one", "two"}, edit: 0, typed: "two"},
		{name: "free name", cats: []string{"1", "2"}, edit: 0, typed: "3", noClash: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := projectWithCategories(c.cats...)
			got := operations.CategoryClash(p, operations.Op{Action: "category.rename", Cat: p.Categories()[c.edit].ID, Title: c.typed})
			if c.noClash {
				if got != nil {
					t.Fatalf("clash = %+v", got)
				}
				return
			}
			if got == nil {
				t.Fatal("no clash")
			}
			if s := renames(got.ShiftUp); s != c.shiftUp {
				t.Errorf("shift up = %q, want %q", s, c.shiftUp)
			}
			if s := renames(got.ShiftDown); s != c.shiftDown {
				t.Errorf("shift down = %q, want %q", s, c.shiftDown)
			}
			if got.Up != c.up || got.Down != c.down {
				t.Errorf("up %q down %q, want %q %q", got.Up, got.Down, c.up, c.down)
			}
			for _, step := range append(got.ShiftUp, got.ShiftDown...) {
				if step.To == step.From {
					t.Errorf("a no-op step %+v", step)
				}
			}
		})
	}
}

func TestEveryProposalAppliesAndFreesTheName(t *testing.T) {
	cases := []struct {
		cats  []string
		edit  int
		typed string
	}{
		{[]string{"1", "2", "3"}, 0, "2"}, {[]string{"1", "2", "3"}, 2, "2"}, {[]string{"1", "2", "3"}, 1, "1"},
		{[]string{"1", "2", "3"}, 2, "1"}, {[]string{"1", "2", "3"}, 0, "3"}, {[]string{"0.16.1", "0.16.2"}, 1, "0.16.1"},
	}
	for _, c := range cases {
		p := projectWithCategories(c.cats...)
		clash := operations.CategoryClash(p, operations.Op{Action: "category.rename", Cat: p.Categories()[c.edit].ID, Title: c.typed})
		for _, steps := range [][]operations.Rename{clash.ShiftUp, clash.ShiftDown} {
			q := operations.Clone(*p)
			if len(steps) == 0 {
				continue
			}
			if err := operations.ApplyRenames(&q, steps); err != nil {
				t.Fatalf("%v %q: %v", c.cats, c.typed, err)
			}
			if q.Categories()[c.edit].Name != c.typed {
				t.Errorf("%v: edited is %q, want %q", c.cats, q.Categories()[c.edit].Name, c.typed)
			}
		}
	}
}

func TestClashLabelsUseFullNames(t *testing.T) {
	p := projectWithCategories("0.16.1", "0.16.2")
	got := operations.CategoryClash(p, operations.Op{Action: "category.rename", Cat: p.Categories()[1].ID, Title: "0.16.1"})
	if got.ShiftUpLabel != "0.16.1 → 0.16.2, then 0.16.2 → 0.16.1" {
		t.Fatalf("label = %q", got.ShiftUpLabel)
	}
	p = projectWithCategories("v1", "v2")
	got = operations.CategoryClash(p, operations.Op{Action: "category.rename", Cat: p.Categories()[0].ID, Title: "v2"})
	if got.ShiftUpLabel != "v2 → v3, then v1 → v2" {
		t.Fatalf("label = %q", got.ShiftUpLabel)
	}
}

func TestApplyRenamesRefusesADuplicateAndChangesNothing(t *testing.T) {
	p := projectWithCategories("1", "2")
	err := operations.ApplyRenames(p, []operations.Rename{{Cat: p.Categories()[0].ID, To: "2"}})
	if err == nil || p.Categories()[0].Name != "1" {
		t.Fatalf("err %v, names %q", err, p.Categories()[0].Name)
	}
}

func TestRenamesApplyAsASwapAndUndoAsOne(t *testing.T) {
	p := projectWithCategories("1", "2", "3")
	ids := []string{p.Categories()[0].ID, p.Categories()[1].ID, p.Categories()[2].ID}
	op := operations.Op{Action: "category.renames", IDs: ids, Lines: []string{"2", "3", "1"}}
	before := operations.Clone(*p)
	if _, err := operations.Apply(p, op); err != nil {
		t.Fatal(err)
	}
	if got := []string{p.Categories()[0].Name, p.Categories()[1].Name, p.Categories()[2].Name}; got[0] != "2" || got[1] != "3" || got[2] != "1" {
		t.Fatalf("names = %v", got)
	}
	back := operations.Undo(before, operations.Clone(*p), op)
	for _, b := range back {
		if _, err := operations.Apply(p, b); err != nil {
			t.Fatal(err)
		}
	}
	if p.Categories()[0].Name != "1" || p.Categories()[1].Name != "2" || p.Categories()[2].Name != "3" {
		t.Fatalf("after undo: %v", p.Categories())
	}
}
