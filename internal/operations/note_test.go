package operations

import (
	"errors"
	"testing"

	"github.com/ilyasturki/ordo/internal/domain"
)

func TestNoteAddLandsBelowTheBlock(t *testing.T) {
	p, cid := projectWithTasks(t, "first", "second")
	parent := p.Categories()[0].Tasks[0].ID
	sub, err := CreateTask(p, cid, TaskFields{Title: "sub", ParentID: parent})
	if err != nil {
		t.Fatal(err)
	}

	out, err := Apply(p, Op{Action: "note.add", New: "n1", Cat: cid, IDs: []string{sub.ID}, Title: "  ask Sam  "})
	if err != nil {
		t.Fatal(err)
	}
	if out.Msg != "Added a note" || out.Row != "n1" {
		t.Fatalf("outcome %+v", out)
	}
	note := p.Categories()[0].Tasks[2]
	if !note.IsNote() || note.Title != "ask Sam" || note.ParentID != parent || note.Status != "" {
		t.Fatalf("a note below a subtask is its sibling, statusless: %+v", note)
	}
}

func TestNoteAddLandsLastUnderItsParent(t *testing.T) {
	p, cid := projectWithTasks(t, "first", "second")
	parent := p.Categories()[0].Tasks[0].ID
	sub, err := CreateTask(p, cid, TaskFields{Title: "sub", ParentID: parent})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CreateTask(p, cid, TaskFields{Title: "deeper", ParentID: sub.ID}); err != nil {
		t.Fatal(err)
	}

	out, err := Apply(p, Op{Action: "note.add", New: "n1", Cat: "elsewhere", Parent: parent, Title: "ask Sam"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Msg != "Added a note" || out.Row != "n1" {
		t.Fatalf("outcome %+v", out)
	}
	tasks := p.Categories()[0].Tasks
	if note := tasks[3]; note.ID != "n1" || !note.IsNote() || note.ParentID != parent || tasks[4].Title != "second" {
		t.Fatalf("the note lands last under its parent, past the rows under its last child: %+v", tasks)
	}

	if _, err := Apply(p, Op{Action: "note.add", New: "n2", Cat: cid, Parent: "gone", Title: "orphan"}); err != nil {
		t.Fatal(err)
	}
	if last := p.Categories()[0].Tasks[len(p.Categories()[0].Tasks)-1]; last.ID != "n2" || last.ParentID != cid {
		t.Fatalf("a note under a parent since gone lands last at the top level: %+v", last)
	}
}

func TestNoteNeedsText(t *testing.T) {
	p, cid := projectWithTasks(t, "first")
	if _, err := Apply(p, Op{Action: "note.add", New: "n1", Cat: cid, Title: "  "}); !errors.Is(err, ErrTitleRequired) {
		t.Fatalf("empty note.add = %v, want ErrTitleRequired", err)
	}
	note, err := CreateTaskAtTop(p, cid, TaskFields{Kind: domain.KindNote, Title: "text"})
	if err != nil {
		t.Fatal(err)
	}
	empty := " "
	if _, err := UpdateTask(p, cid, note.ID, TaskUpdate{Title: &empty}); !errors.Is(err, ErrTitleRequired) {
		t.Fatalf("emptying a note = %v, want ErrTitleRequired", err)
	}
	if got := p.Categories()[0].Tasks[0].Title; got != "text" {
		t.Fatalf("a refused edit changed the note to %q", got)
	}
}

func TestNoteRefusesTaskFields(t *testing.T) {
	p, cid := projectWithTasks(t, "first")
	if _, err := CreateTask(p, cid, TaskFields{Kind: domain.KindNote, Title: "n", Status: domain.StatusTodo}); !errors.Is(err, ErrSeparatorFieldNotAllowed) {
		t.Fatalf("a note with a status = %v", err)
	}
	note, err := CreateTask(p, cid, TaskFields{Kind: domain.KindNote, Title: "n"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(p, Op{Action: "status.set", IDs: []string{note.ID}, Value: domain.StatusCompleted}); !errors.Is(err, ErrNoChange) {
		t.Fatalf("status.set on a note = %v, want ErrNoChange", err)
	}
	if _, err := Apply(p, Op{Action: "priority.set", IDs: []string{note.ID}, Value: domain.PriorityHigh}); !errors.Is(err, ErrNoChange) {
		t.Fatalf("priority.set on a note = %v, want ErrNoChange", err)
	}
}

func TestNoteNests(t *testing.T) {
	p, cid := projectWithTasks(t, "first")
	note, err := CreateTask(p, cid, TaskFields{Kind: domain.KindNote, Title: "n"})
	if err != nil {
		t.Fatal(err)
	}
	if parent, err := NestTasks(p, []string{note.ID}, true, AllShown); err != nil || parent != p.Categories()[0].Tasks[0].ID {
		t.Fatalf("nesting a note = %q, %v", parent, err)
	}
	task, err := CreateTask(p, cid, TaskFields{Title: "below"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := MoveRows(p, []string{task.ID}, cid, 2, note.ID); err != nil {
		t.Fatalf("placing under a note = %v", err)
	}
	if got := p.Categories()[0].Tasks[2]; got.ID != task.ID || got.ParentID != note.ID {
		t.Fatalf("a task under a note under a task: %+v", p.Categories()[0].Tasks)
	}
}

func TestDeleteNotesSaysNotes(t *testing.T) {
	for _, tc := range []struct {
		kinds []string
		want  string
	}{
		{[]string{domain.KindNote}, "Note deleted"},
		{[]string{domain.KindNote, domain.KindNote}, "2 notes deleted"},
		{[]string{domain.KindNote, domain.KindSeparator}, "2 rows deleted"},
		{[]string{domain.KindSeparator}, "Separator deleted"},
		{[]string{domain.KindNote, ""}, "1 task deleted"},
	} {
		p, cid := projectWithTasks(t)
		var ids []string
		for _, kind := range tc.kinds {
			row, err := CreateTask(p, cid, TaskFields{Kind: kind, Title: "t"})
			if err != nil {
				t.Fatal(err)
			}
			ids = append(ids, row.ID)
		}
		out, err := Apply(p, Op{Action: "task.delete", IDs: ids})
		if err != nil {
			t.Fatal(err)
		}
		if out.Msg != tc.want {
			t.Errorf("deleting %v says %q, want %q", tc.kinds, out.Msg, tc.want)
		}
	}
}

func TestRestoreChecksANote(t *testing.T) {
	if err := checkRow(domain.Task{ID: "n", Kind: domain.KindNote, Title: "back"}); err != nil {
		t.Fatalf("a note row: %v", err)
	}
	if err := checkRow(domain.Task{ID: "n", Kind: domain.KindNote}); !errors.Is(err, ErrTitleRequired) {
		t.Fatalf("an empty note row = %v", err)
	}
	if err := checkRow(domain.Task{ID: "n", Kind: "sticker", Title: "x"}); !errors.Is(err, ErrInvalidKind) {
		t.Fatalf("an unknown kind = %v", err)
	}
}

func TestTaskKindTurnsTasksIntoNotesAndBack(t *testing.T) {
	p := outline(t, "cat:a", "x", "y", "--s")
	x := &p.Categories()[0].Tasks[0]
	x.Status, x.Priority, x.CompletionDate, x.TagColor = domain.StatusCompleted, domain.PriorityHigh, "2026-11-18T00:00:00Z", domain.TagBlue

	op := Op{Action: "task.kind", IDs: []string{"x", "y", "s"}, Value: domain.KindNote}
	out, err := Apply(p, op)
	if err != nil || out.Msg != "Turned into 2 notes" {
		t.Fatalf("out = %+v, err = %v", out, err)
	}
	got := p.Categories()[0].Tasks[0]
	if !got.IsNote() || got.Status != "" || got.Priority != "" || got.CompletionDate != "" || got.TagColor != domain.TagBlue {
		t.Fatalf("a note keeps its title and tag alone: %+v", got)
	}
	if !p.Categories()[0].Tasks[2].IsSeparator() {
		t.Fatal("a separator stays one")
	}
	if _, err := Apply(p, op); !errors.Is(err, ErrNoChange) {
		t.Fatalf("landing twice = %v, want ErrNoChange", err)
	}
	if _, err := Apply(p, Op{Action: "task.kind", IDs: []string{"x"}, Value: "sticker"}); !errors.Is(err, ErrInvalidKind) {
		t.Fatalf("an unknown kind = %v", err)
	}

	if _, err := Apply(p, Op{Action: "task.kind", IDs: []string{"y"}}); err != nil {
		t.Fatal(err)
	}
	if got := p.Categories()[0].Tasks[1]; !got.IsTask() || got.Status != domain.StatusTodo {
		t.Fatalf("a note turns into a todo task: %+v", got)
	}
}

func TestTaskKindKeepsTheDescription(t *testing.T) {
	p := outline(t, "cat:a", "described")
	desc := "more\n![shot](attachments/0123456789abcdef0123456789abcdef.png)"
	p.Categories()[0].Tasks[0].Description = desc
	for _, kind := range []string{domain.KindNote, ""} {
		if _, err := Apply(p, Op{Action: "task.kind", IDs: []string{"described"}, Value: kind}); err != nil {
			t.Fatal(err)
		}
		if got := p.Categories()[0].Tasks[0]; got.Kind != kind || got.Description != desc {
			t.Fatalf("turned to %q: %+v", kind, got)
		}
	}
}

func TestNoteTakesADescription(t *testing.T) {
	p, cid := projectWithTasks(t, "first")
	note, err := CreateTask(p, cid, TaskFields{Kind: domain.KindNote, Title: "n", Description: "said Sam\n"})
	if err != nil {
		t.Fatal(err)
	}
	if note.Description != "said Sam" {
		t.Fatalf("a note added with a description = %+v", note)
	}

	op := Op{Action: "task.description", IDs: []string{note.ID}, Text: "said Sam, twice", Base: "said Sam"}
	if _, err := Apply(p, op); err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(p, op); !errors.Is(err, ErrNoChange) {
		t.Fatalf("landing twice = %v, want ErrNoChange", err)
	}
	shot := "![shot](attachments/0123456789abcdef0123456789abcdef.png)"
	if _, err := Apply(p, Op{Action: "task.attach", IDs: []string{note.ID}, Lines: []string{shot}}); err != nil {
		t.Fatal(err)
	}
	got := p.Categories()[0].Tasks[1]
	if !got.IsNote() || got.Status != "" || got.Description != "said Sam, twice\n"+shot {
		t.Fatalf("note after its edits: %+v", got)
	}

	sep, err := CreateTask(p, cid, TaskFields{Kind: domain.KindSeparator})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CreateTask(p, cid, TaskFields{Kind: domain.KindSeparator, Description: "x"}); !errors.Is(err, ErrSeparatorFieldNotAllowed) {
		t.Fatalf("a separator added with a description = %v", err)
	}
	if _, err := Apply(p, Op{Action: "task.description", IDs: []string{sep.ID}, Text: "x"}); !errors.Is(err, ErrSeparatorFieldNotAllowed) {
		t.Fatalf("a separator's description = %v", err)
	}
	if _, err := Apply(p, Op{Action: "task.attach", IDs: []string{sep.ID}, Lines: []string{shot}}); !errors.Is(err, domain.ErrTaskNotFound) {
		t.Fatalf("attach to a separator = %v", err)
	}
}

func TestTaskKindUndoBringsTheTaskBack(t *testing.T) {
	p := outline(t, "cat:a", "x", "y")
	x := &p.Categories()[0].Tasks[0]
	x.Status, x.Priority = domain.StatusInProgress, domain.PriorityHigh
	if _, err := Apply(p, Op{Action: "task.kind", IDs: []string{"y"}, Value: domain.KindNote}); err != nil {
		t.Fatal(err)
	}

	before := Clone(*p)
	op := Op{Action: "task.kind", IDs: []string{"x", "y"}, Value: domain.KindNote}
	if _, err := Apply(p, op); err != nil {
		t.Fatal(err)
	}
	for _, u := range Undo(before, *p, op) {
		if _, err := Apply(p, u); err != nil {
			t.Fatalf("undo %+v: %v", u, err)
		}
	}
	got := p.Categories()[0].Tasks[0]
	if !got.IsTask() || got.Status != domain.StatusInProgress || got.Priority != domain.PriorityHigh {
		t.Fatalf("undo left %+v", got)
	}
	if !p.Categories()[0].Tasks[1].IsNote() {
		t.Fatal("undo touched the row that was a note already")
	}

	before = Clone(*p)
	op = Op{Action: "task.kind", IDs: []string{"y"}}
	if _, err := Apply(p, op); err != nil {
		t.Fatal(err)
	}
	undo := Undo(before, *p, op)
	if len(undo) != 1 || undo[0].Value != domain.KindNote {
		t.Fatalf("undo of note to task = %+v", undo)
	}
}
