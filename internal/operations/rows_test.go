package operations

import (
	"errors"
	"slices"
	"testing"

	"github.com/ilyasturki/ordo/internal/domain"
)

// outline builds categories from specs: "cat:" opens one, ">x" is a subtask, "--x" a separator.
func outline(t *testing.T, specs ...string) *domain.Project {
	t.Helper()
	p, err := domain.NewProject("Test")
	if err != nil {
		t.Fatal(err)
	}
	parent, scope := "", ""
	for _, s := range specs {
		switch {
		case len(s) > 4 && s[:4] == "cat:":
			cat, err := domain.NewCategory(s[4:])
			if err != nil {
				t.Fatal(err)
			}
			cat.ID = s[4:]
			p.AddCategory(cat)
			scope = cat.ID
			continue
		}
		var task domain.Task
		inside := scope
		if s[0] == '^' {
			s, scope, inside, parent = s[1:], "", "", ""
		}
		switch {
		case len(s) > 2 && s[:2] == "--":
			task, _ = domain.NewSeparator()
			s = s[2:]
			task.Title = s
			task.ParentID = inside
			parent = ""
		case s[0] == '>':
			s = s[1:]
			task, _ = domain.NewTask(s)
			task.ParentID = parent
		default:
			task, _ = domain.NewTask(s)
			task.ParentID = inside
			parent = s
		}
		task.ID = s
		p.Tasks = append(p.Tasks, task)
	}
	return &p
}

// layout renders every category as "cat:" then its rows, in the outline spec form.
func layout(p *domain.Project) []string {
	var out []string
	for _, c := range p.Categories() {
		out = append(out, "cat:"+c.ID)
		for _, task := range c.Tasks {
			switch {
			case task.IsSeparator():
				out = append(out, "--"+task.ID)
			case task.ParentID != c.ID:
				out = append(out, ">"+task.ID)
			default:
				out = append(out, task.ID)
			}
		}
	}
	return out
}

func wantLayout(t *testing.T, p *domain.Project, want ...string) {
	t.Helper()
	if got := layout(p); !slices.Equal(got, want) {
		t.Fatalf("layout\n got %v\nwant %v", got, want)
	}
}

func wantRefusal(t *testing.T, err error, msg string) {
	t.Helper()
	var r *Refusal
	if !errors.As(err, &r) || r.Msg != msg {
		t.Fatalf("err = %v, want refusal %q", err, msg)
	}
}

func TestTaskRunRefusesScatteredSelections(t *testing.T) {
	p := outline(t, "cat:a", "x", "y", "z", "cat:b", "w")
	_, _, _, err := TaskRun(p, []string{"x", "w"})
	wantRefusal(t, err, "Can't: selection spans multiple top-level notes")
	_, _, _, err = TaskRun(p, []string{"x", "z"})
	wantRefusal(t, err, "Can't: selection isn't contiguous (rows hidden by filter)")
	if _, _, _, err := TaskRun(p, []string{"ghost"}); !errors.Is(err, domain.ErrTaskNotFound) {
		t.Fatalf("unknown id: err = %v", err)
	}
	ci, lo, hi, err := TaskRun(p, []string{"z", "y"})
	if err != nil || ci != 0 || lo != 1 || hi != 3 {
		t.Fatalf("run = %d [%d,%d) %v", ci, lo, hi, err)
	}
}

func TestMoveRowsCarriesSubtasksAcrossCategories(t *testing.T) {
	p := outline(t, "cat:a", "p", ">c", "q", "cat:b", "r")
	rows, err := MoveRows(p, []string{"p"}, "b", 1, "")
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows = %v, err = %v", rows, err)
	}
	wantLayout(t, p, "cat:a", "q", "cat:b", "r", "p", ">c")
}

func TestMoveRowsCountsTheIndexBeforeTheLift(t *testing.T) {
	p := outline(t, "cat:a", "x", "y", "z")
	if _, err := MoveRows(p, []string{"x"}, "a", 3, ""); err != nil {
		t.Fatal(err)
	}
	wantLayout(t, p, "cat:a", "y", "z", "x")
}

func TestMoveRowsNestsUnderAParent(t *testing.T) {
	p := outline(t, "cat:a", "p", ">c", "x")
	if _, err := MoveRows(p, []string{"x"}, "a", 1, "p"); err != nil {
		t.Fatal(err)
	}
	wantLayout(t, p, "cat:a", "p", ">x", ">c")
	if _, err := MoveRows(p, []string{"ghost"}, "a", 0, ""); !errors.Is(err, ErrNoChange) {
		t.Fatalf("gone rows: err = %v", err)
	}
}

func TestMoveRowsRefusesATaskUnderItself(t *testing.T) {
	p := outline(t, "cat:a", "p", "x")
	_, err := MoveRows(p, []string{"p"}, "a", 1, "p")
	wantRefusal(t, err, "Can't nest a row under itself")
	wantLayout(t, p, "cat:a", "p", "x")
}

func TestDeleteTasksTakesOrFreesSubtasks(t *testing.T) {
	p := outline(t, "cat:a", "p", ">c", "x")
	removed, err := DeleteTasks(p, []string{"p"}, true)
	if err != nil || len(removed) != 1 {
		t.Fatalf("removed = %v, err = %v", removed, err)
	}
	wantLayout(t, p, "cat:a", "c", "x")

	p = outline(t, "cat:a", "p", ">c", "x")
	removed, err = DeleteTasks(p, []string{"p", "c"}, false)
	if err != nil || len(removed) != 2 {
		t.Fatalf("removed = %v, err = %v", removed, err)
	}
	wantLayout(t, p, "cat:a", "x")
	if _, err := DeleteTasks(p, []string{"p"}, false); !errors.Is(err, ErrNoChange) {
		t.Fatalf("second delete: err = %v", err)
	}
}

func TestNestTasksPhrasesItsRefusals(t *testing.T) {
	p := outline(t, "cat:a", "p", ">c", "x", "--s")
	_, err := NestTasks(p, []string{"p"}, true, AllShown)
	wantRefusal(t, err, "Nothing above to nest under")
	_, err = NestTasks(p, []string{"c"}, true, AllShown)
	wantRefusal(t, err, "Nothing above to nest under")
	_, err = NestTasks(p, []string{"a"}, false, AllShown)
	wantRefusal(t, err, "Already at the top level")
	_, err = NestTasks(p, []string{"s"}, true, AllShown)
	wantRefusal(t, err, "A separator doesn't nest")

	parent, err := NestTasks(p, []string{"x"}, true, AllShown)
	if err != nil || parent != "p" {
		t.Fatalf("parent = %q, err = %v", parent, err)
	}
	wantLayout(t, p, "cat:a", "p", ">c", ">x", "--s")
	if _, err := NestTasks(p, []string{"c"}, false, AllShown); err != nil {
		t.Fatal(err)
	}
	wantLayout(t, p, "cat:a", "p", ">x", "c", "--s")
}

type hiding struct {
	allShown
	hidden map[string]bool
	folded map[string]bool
}

func (h hiding) Shown(cat domain.Category) []bool {
	shown := make([]bool, len(cat.Tasks))
	for i, t := range cat.Tasks {
		shown[i] = !h.hidden[t.ID]
	}
	return shown
}

func (h hiding) Filtering() bool       { return len(h.hidden) > 0 }
func (h hiding) Folded(id string) bool { return h.folded[id] }

func TestNestTasksRefusesUnderAHiddenRow(t *testing.T) {
	p := outline(t, "cat:a", "p", "x")
	_, err := NestTasks(p, []string{"x"}, true, hiding{hidden: map[string]bool{"p": true}})
	wantRefusal(t, err, "Can't nest: the filter hides the row above")
}

func TestShiftTasksSkipsHiddenBlocks(t *testing.T) {
	p := outline(t, "cat:a", "x", "h", "y")
	if err := ShiftTasks(p, []string{"x"}, 1, hiding{hidden: map[string]bool{"h": true}}); err != nil {
		t.Fatal(err)
	}
	wantLayout(t, p, "cat:a", "h", "y", "x")
}

func TestShiftTasksStepsOverAHiddenSection(t *testing.T) {
	shift := func(t *testing.T, hidden []string, ids []string, dir int, rows ...string) *domain.Project {
		t.Helper()
		h := hiding{hidden: map[string]bool{}}
		for _, id := range hidden {
			h.hidden[id] = true
		}
		p := outline(t, append([]string{"cat:a"}, rows...)...)
		if err := ShiftTasks(p, ids, dir, h); err != nil {
			t.Fatal(err)
		}
		return p
	}
	section := []string{"done", "b", "k"}
	rows := []string{"p", "--done", "b", "k", "--next", "c", "r"}
	t.Run("K lands at the end of the section", func(t *testing.T) {
		wantLayout(t, shift(t, section, []string{"c"}, -1, rows...), "cat:a", "p", "--done", "b", "k", "c", "--next", "r")
	})
	t.Run("K again lands above it", func(t *testing.T) {
		p := shift(t, []string{"b", "k"}, []string{"c"}, -1, "p", "--done", "b", "k", "c", "--next", "r")
		wantLayout(t, p, "cat:a", "p", "c", "--done", "b", "k", "--next", "r")
	})
	t.Run("J lands at the end of the section", func(t *testing.T) {
		wantLayout(t, shift(t, section, []string{"p"}, 1, rows...), "cat:a", "--done", "b", "k", "p", "--next", "c", "r")
	})
	t.Run("J again leaves it", func(t *testing.T) {
		p := shift(t, []string{"b", "k"}, []string{"p"}, 1, "--done", "b", "k", "p", "--next", "c", "r")
		wantLayout(t, p, "cat:a", "--done", "b", "k", "--next", "p", "c", "r")
	})
	t.Run("block", func(t *testing.T) {
		wantLayout(t, shift(t, section, []string{"c", "r"}, -1, rows...), "cat:a", "p", "--done", "b", "k", "c", "r", "--next")
	})
	t.Run("first in the category", func(t *testing.T) {
		p := shift(t, section, []string{"c"}, -1, "--done", "b", "k", "--next", "c")
		wantLayout(t, p, "cat:a", "--done", "b", "k", "c", "--next")
	})
	t.Run("K from right under the section", func(t *testing.T) {
		p := shift(t, []string{"ideas", "x"}, []string{"n"}, -1, "p", "--ideas", "x", "n", "--next")
		wantLayout(t, p, "cat:a", "p", "n", "--ideas", "x", "--next")
	})
	t.Run("J stops before a row the section's filter shows", func(t *testing.T) {
		p := shift(t, []string{"ideas", "x", "y"}, []string{"p"}, 1, "p", "--ideas", "x", "n", "y", "--next")
		wantLayout(t, p, "cat:a", "--ideas", "x", "p", "n", "y", "--next")
	})
	t.Run("an empty section", func(t *testing.T) {
		wantLayout(t, shift(t, []string{"later"}, []string{"p"}, 1, "p", "--later", "--next", "c"), "cat:a", "--later", "p", "--next", "c")
		wantLayout(t, shift(t, []string{"later"}, []string{"c"}, -1, "p", "--later", "--next", "c"), "cat:a", "p", "--later", "c", "--next")
	})
	t.Run("its separator moves alone", func(t *testing.T) {
		wantLayout(t, shift(t, section, []string{"done"}, -1, rows...), "cat:a", "--done", "p", "b", "k", "--next", "c", "r")
		wantLayout(t, shift(t, section, []string{"done"}, 1, rows...), "cat:a", "p", "b", "k", "--next", "--done", "c", "r")
	})
	t.Run("a shown separator moves alone", func(t *testing.T) {
		wantLayout(t, shift(t, nil, []string{"next"}, 1, rows...), "cat:a", "p", "--done", "b", "k", "c", "--next", "r")
		wantLayout(t, shift(t, []string{"h"}, []string{"next"}, 1, "p", "--next", "c", "h", "r"), "cat:a", "p", "c", "--next", "h", "r")
	})
	t.Run("hidden plain rows unchanged", func(t *testing.T) {
		p := shift(t, []string{"b", "k"}, []string{"c"}, -1, "p", "b", "k", "--next", "c", "r")
		wantLayout(t, p, "cat:a", "p", "b", "k", "c", "--next", "r")
	})
	t.Run("hidden run opening on a plain row unchanged", func(t *testing.T) {
		p := shift(t, section, []string{"c"}, -1, "p", "b", "--done", "k", "--next", "c")
		wantLayout(t, p, "cat:a", "p", "b", "--done", "k", "c", "--next")
	})
}

func TestShiftTasksCrossesIntoTheNextCategory(t *testing.T) {
	p := outline(t, "cat:a", "x", "cat:b", "y")
	if err := ShiftTasks(p, []string{"x"}, 1, AllShown); err != nil {
		t.Fatal(err)
	}
	wantLayout(t, p, "cat:a", "cat:b", "x", "y")
	if err := ShiftTasks(p, []string{"y"}, -1, AllShown); err != nil {
		t.Fatal(err)
	}
	if err := ShiftTasks(p, []string{"y"}, -1, AllShown); err != nil {
		t.Fatal(err)
	}
	wantLayout(t, p, "cat:a", "y", "cat:b", "x")
	wantRefusal(t, ShiftTasks(p, []string{"y"}, -1, AllShown), "Already at the top")
	wantRefusal(t, ShiftTasks(p, []string{"y"}, 1, hiding{folded: map[string]bool{"b": true}}),
		"Can't move into a folded top-level note")
}

func TestShiftTasksKeepsASubtaskInsideItsParent(t *testing.T) {
	p := outline(t, "cat:a", "p", ">c", "cat:b")
	wantRefusal(t, ShiftTasks(p, []string{"c"}, 1, AllShown), "Already at the bottom of its parent")
}

func TestCycleStatusStepsTheBatchFromItsFirstTask(t *testing.T) {
	p := outline(t, "cat:a", "x", "y", "--s")
	p.Categories()[0].Tasks[1].Status = domain.StatusCompleted
	next, n, err := CycleStatus(p, []string{"x", "y", "s"}, false)
	if err != nil || next != domain.StatusInProgress || n != 2 {
		t.Fatalf("next = %q, n = %d, err = %v", next, n, err)
	}
	if _, _, err := CycleStatus(p, []string{"s"}, false); !errors.Is(err, ErrNoChange) {
		t.Fatalf("separator alone: err = %v", err)
	}
}

func TestCycleTagsPicksAFreeMarkForAnUntaggedBatch(t *testing.T) {
	p := outline(t, "cat:a", "x", "y", "z")
	p.Categories()[0].Tasks[2].TagColor = domain.TagGreen
	color, err := CycleTags(p, []string{"x", "y"})
	if err != nil || color == "" || color == domain.TagGreen {
		t.Fatalf("color = %q, err = %v", color, err)
	}
	if p.Categories()[0].Tasks[0].TagColor != color || p.Categories()[0].Tasks[1].TagColor != color {
		t.Fatal("batch not tagged together")
	}
	if color, _ = CycleTags(p, []string{"x"}); color != "" {
		t.Fatalf("x stepped to %q: blue taken by y leaves magenta free, where the round ends on no tag", color)
	}
}

func TestCycleTagsReachesAMarkAnotherTaskUses(t *testing.T) {
	p := outline(t, "cat:a", "x", "y")
	p.Categories()[0].Tasks[0].TagColor = domain.TagGreen
	var got []string
	for range len(domain.TagColorCycle) + 1 {
		color, err := CycleTags(p, []string{"y"})
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, color)
	}
	want := []string{domain.TagBlue, domain.TagMagenta, domain.TagCyan, domain.TagGreen, ""}
	if !slices.Equal(got, want) {
		t.Fatalf("t on y walked %v, want %v", got, want)
	}
}

func TestSetTagsCountsOnlyChanges(t *testing.T) {
	p := outline(t, "cat:a", "x", "y")
	p.Categories()[0].Tasks[0].TagColor = domain.TagBlue
	if n, err := SetTags(p, []string{"x", "y"}, domain.TagBlue); err != nil || n != 1 {
		t.Fatalf("n = %d, err = %v", n, err)
	}
	if _, err := SetTags(p, []string{"x"}, domain.TagBlue); !errors.Is(err, ErrNoChange) {
		t.Fatalf("err = %v", err)
	}
	if _, err := SetTags(p, []string{"x"}, "orange"); err == nil {
		t.Fatal("bad color accepted")
	}
}

func TestTagsMarkSeparatorsAndNotes(t *testing.T) {
	p := outline(t, "cat:a", "--s", "x")
	note, _ := domain.NewLine(domain.KindNote, "n")
	note.ID = "n"
	p.AddTask(0, note)
	if n, err := SetTags(p, []string{"s", "n"}, domain.TagCyan); err != nil || n != 2 {
		t.Fatalf("n = %d, err = %v", n, err)
	}
	if got := p.Categories()[0].Tasks[1].TagColor; got != "" {
		t.Fatalf("the task below took %q", got)
	}
	if color, err := CycleTags(p, []string{"s"}); err != nil || color != domain.NextTagColor(domain.TagCyan) {
		t.Fatalf("color = %q, err = %v", color, err)
	}
	if _, err := Apply(p, Op{Action: "tag.set", IDs: []string{"n"}, Value: ""}); err != nil || p.Categories()[0].Tasks[2].TagColor != "" {
		t.Fatalf("tag.set on a note: err = %v", err)
	}

	before := Clone(*p)
	op := Op{Action: "tag.set", IDs: []string{"s"}, Value: domain.TagMagenta}
	if _, err := Apply(p, op); err != nil {
		t.Fatal(err)
	}
	for _, u := range Undo(before, *p, op) {
		if _, err := Apply(p, u); err != nil {
			t.Fatalf("undo %+v: %v", u, err)
		}
	}
	if got := p.Categories()[0].Tasks[0].TagColor; got != before.Categories()[0].Tasks[0].TagColor {
		t.Fatalf("undo left the separator %q", got)
	}
}

func TestEveryActionHasASurface(t *testing.T) {
	seen := make(map[string]bool)
	for _, a := range Actions {
		if a.Surface&Both == 0 || a.Label == "" || seen[a.ID] {
			t.Errorf("action %+v", a)
		}
		seen[a.ID] = true
	}
}

func TestMoveRowsKeepsTheOutlineValid(t *testing.T) {
	p := outline(t, "cat:a", "x", ">c", "y", "--s", "z")
	wantRefusal(t, func() error { _, err := MoveRows(p, []string{"x"}, "a", 2, "c"); return err }(), "Can't nest a row under itself")
	wantRefusal(t, func() error { _, err := MoveRows(p, []string{"z"}, "a", 4, "s"); return err }(), "A separator holds no rows")
	if _, err := MoveRows(p, []string{"y"}, "a", 1, ""); err != nil {
		t.Fatal(err)
	}
	wantLayout(t, p, "cat:a", "y", "x", ">c", "--s", "z")
	if _, err := MoveRows(p, []string{"z"}, "a", 0, "x"); err != nil {
		t.Fatal(err)
	}
	wantLayout(t, p, "cat:a", "y", "x", ">z", ">c", "--s")
}

func TestNestTasksTakesAChildOutBelowItsNote(t *testing.T) {
	p := outline(t, "cat:a", "x", ">c", "y", "--s", "cat:b", "z")
	if _, err := NestTasks(p, []string{"x", "y"}, false, AllShown); err != nil {
		t.Fatal(err)
	}
	wantLayout(t, p, "cat:a", "--s", "cat:x", "c", "cat:y", "cat:b", "z")
}

func TestShiftTasksPassesTheRowsBetweenTwoNotes(t *testing.T) {
	p := outline(t, "cat:a", "x", "^--s", "^t", "^--u", "cat:b", "y", "^--z")
	for _, step := range []struct {
		dir  int
		want []string
	}{
		{1, []string{"cat:a", "cat:s", "cat:t", "cat:u", "cat:b", "x", "y", "cat:z"}},
		{-1, []string{"cat:a", "x", "cat:s", "cat:t", "cat:u", "cat:b", "y", "cat:z"}},
	} {
		before := Clone(*p)
		_, wire, err := PerformIn(p, Op{Action: "task.shift", IDs: []string{"x"}, Up: step.dir < 0}, AllShown)
		if err != nil {
			t.Fatal(err)
		}
		wantLayout(t, p, step.want...)
		if _, err := Apply(&before, wire); err != nil {
			t.Fatalf("replaying %+v: %v", wire, err)
		}
		wantLayout(t, &before, step.want...)
	}
	wantRefusal(t, ShiftTasks(p, []string{"x"}, -1, AllShown), "Already at the top")
	wantRefusal(t, ShiftTasks(p, []string{"y"}, 1, AllShown), "No top-level note below")

	p = outline(t, "^t", "cat:a", "x")
	wantRefusal(t, ShiftTasks(p, []string{"x"}, -1, AllShown), "No top-level note above")
}

func TestUnnestOutOfANoteReplays(t *testing.T) {
	p := outline(t, "cat:a", "x", ">c", "y", "^t", "cat:b")
	before := Clone(*p)
	_, wire, err := PerformIn(p, Op{Action: "task.unnest", IDs: []string{"x"}}, AllShown)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"cat:a", "y", "cat:x", "c", "cat:t", "cat:b"}
	wantLayout(t, p, want...)
	if _, err := Apply(&before, wire); err != nil {
		t.Fatalf("replaying %+v: %v", wire, err)
	}
	wantLayout(t, &before, want...)
}

func TestRowsReachingTheTopLevelKeepNoteNamesUnique(t *testing.T) {
	const refusal = `A top-level note named "a" already exists`
	note := func() *domain.Project {
		p := outline(t, "cat:a", "cat:b", "a")
		p.Tasks[2].Kind, p.Tasks[2].Status, p.Tasks[2].ID = domain.KindNote, "", "n"
		return p
	}
	_, err := MoveRows(note(), []string{"n"}, "", 0, "")
	wantRefusal(t, err, refusal)
	_, err = NestTasks(note(), []string{"n"}, false, AllShown)
	wantRefusal(t, err, refusal)
	_, err = DeleteTasks(note(), []string{"b"}, true)
	wantRefusal(t, err, refusal)

	p := outline(t, "cat:a", "^a")
	p.Tasks[1].ID = "t"
	_, err = SetKinds(p, []string{"t"}, domain.KindNote)
	wantRefusal(t, err, refusal)
}
