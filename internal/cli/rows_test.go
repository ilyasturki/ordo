package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/ilyasturki/ordo/internal/domain"
)

func rowIn(t *testing.T, p domain.Project, id string) domain.Task {
	t.Helper()
	for _, c := range p.Categories() {
		for _, row := range c.Tasks {
			if row.ID == id {
				return row
			}
		}
	}
	t.Fatalf("row %q not found", id)
	return domain.Task{}
}

func addJSON(t *testing.T, dir string, args ...string) TaskDetail {
	t.Helper()
	out, err := runCLI(t, dir, append([]string{"task", "add", "-j", "--project", "Nested"}, args...)...)
	if err != nil {
		t.Fatalf("task add %v: %v\n%s", args, err, out)
	}
	var got TaskDetailOutput
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got.Task.ID == "" {
		t.Fatalf("task add -j gave no id:\n%s", out)
	}
	return got.Task
}

func TestTaskAddTakesAKind(t *testing.T) {
	dir := nestedDir(t)

	note := addJSON(t, dir, "Standup 12/07", "-C", "ui", "--kind", "note", "--description", "Who came")
	sep := addJSON(t, dir, "-C", "ui", "--kind", "separator")
	labelled := addJSON(t, dir, "Later", "-C", "ui", "--kind", "separator")
	under := addJSON(t, dir, "Ship it", "--parent", note.ID)

	p := loadNested(t, dir)
	if got := rowIn(t, p, note.ID); !got.IsNote() || got.Description != "Who came" || got.Status != "" {
		t.Fatalf("note = %+v", got)
	}
	if got := rowIn(t, p, sep.ID); !got.IsSeparator() || got.Title != "" {
		t.Fatalf("a separator needs no label: %+v", got)
	}
	if got := rowIn(t, p, labelled.ID); !got.IsSeparator() || got.Title != "Later" {
		t.Fatalf("labelled separator = %+v", got)
	}
	if got := rowIn(t, p, under.ID); got.ParentID != note.ID || !got.IsTask() {
		t.Fatalf("a task under the note = %+v", got)
	}
	if note.Kind != domain.KindNote || note.Status != "" || note.Priority != "" {
		t.Fatalf("a note's JSON has its kind and no status: %+v", note)
	}

	for _, refused := range [][]string{
		{"-C", "ui"},
		{"-C", "ui", "--kind", "note"},
		{"x", "-C", "ui", "--kind", "note", "--priority", "high"},
		{"x", "-C", "ui", "--kind", "separator", "--description", "d"},
		{"x", "--kind", "separator", "--parent", note.ID},
		{"x", "--parent", sep.ID},
		{"x", "-C", "ui", "--kind", "heading"},
	} {
		if out, err := runCLI(t, dir, append([]string{"task", "add", "--project", "Nested"}, refused...)...); err == nil {
			t.Errorf("task add %v went through:\n%s", refused, out)
		}
	}
}

func TestTaskEditTurnsATaskIntoANoteAndBack(t *testing.T) {
	dir := nestedDir(t)

	if out, err := runCLI(t, dir, "task", "edit", "Rest timer", "--kind", "note", "--project", "Nested"); err != nil || !strings.Contains(out, "Updated note: Rest timer") {
		t.Fatalf("to a note: %v\n%s", err, out)
	}
	p := loadNested(t, dir)
	if got := rowIn(t, p, "timer"); !got.IsNote() || got.Status != "" {
		t.Fatalf("timer = %+v", got)
	}
	if got := rowIn(t, p, "pick"); got.ParentID != "timer" {
		t.Fatalf("the rows under it stay: %+v", got)
	}

	if out, err := runCLI(t, dir, "task", "edit", "Rest timer", "--kind", "task", "--priority", "high", "--project", "Nested"); err != nil {
		t.Fatalf("back to a task: %v\n%s", err, out)
	}
	if got := rowIn(t, loadNested(t, dir), "timer"); !got.IsTask() || got.Status != domain.StatusTodo || got.Priority != domain.PriorityHigh {
		t.Fatalf("timer = %+v", got)
	}

	if out, err := runCLI(t, dir, "task", "edit", "Ask Sam", "--priority", "high", "--project", "Nested"); err == nil {
		t.Fatalf("a note took a priority:\n%s", out)
	}
	if out, err := runCLI(t, dir, "task", "edit", "Fix sets", "--kind", "separator", "--project", "Nested"); err == nil {
		t.Fatalf("a task became a separator:\n%s", out)
	}
}

func TestSeparatorsAndNotesAnswerByID(t *testing.T) {
	dir := nestedDir(t)
	sep := addJSON(t, dir, "Later", "-C", "ui", "--kind", "separator")

	out, err := runCLI(t, dir, "task", "show", sep.ID[:6], "--project", "Nested")
	if err != nil || !strings.Contains(out, "Kind:     separator") || strings.Contains(out, "Status:") {
		t.Fatalf("show a separator by an ID prefix: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "task", "edit", sep.ID, "--title", "", "--project", "Nested"); err != nil || !strings.Contains(out, `title was "Later"`) {
		t.Fatalf("clear the label: %v\n%s", err, out)
	}
	if got := rowIn(t, loadNested(t, dir), sep.ID); got.Title != "" {
		t.Fatalf("label = %q", got.Title)
	}
	if out, err := runCLI(t, dir, "task", "show", "Ask Sam", "--project", "Nested"); err != nil || !strings.Contains(out, "Kind:     note") {
		t.Fatalf("show a note by its text: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "task", "status", "Ask Sam", "completed", "--project", "Nested"); err == nil || !strings.Contains(err.Error(), "a note has no status") {
		t.Fatalf("status on a note: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "task", "delete", sep.ID, "--yes", "--project", "Nested"); err != nil || !strings.Contains(out, "Deleted separator") {
		t.Fatalf("delete the separator: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "task", "delete", "why", "-y", "--project", "Nested"); err != nil || !strings.Contains(out, "Deleted note: Ask Sam") {
		t.Fatalf("delete a note by ID: %v\n%s", err, out)
	}

	out, err = runCLI(t, dir, "__complete", "--project", "Nested", "task", "show", "")
	if err != nil || !strings.Contains(out, "area\n") || !strings.Contains(out, "loose\n") {
		t.Fatalf("completion offers notes beside tasks: %v\n%s", err, out)
	}
}

func TestTasksListsNotesAndSeparatorsInTheirTree(t *testing.T) {
	dir := nestedDir(t)
	addJSON(t, dir, "Done", "-C", "ui", "--kind", "separator")

	out, err := runCLI(t, dir, "tasks", "-C", "ui", "--project", "Nested")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ui note Workout", "ui note ↳ Ask Sam", "ui separator ── Done"} {
		if !strings.Contains(strings.Join(strings.Fields(out), " "), want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
	if strings.Index(out, "Workout") > strings.Index(out, "↳ Rest timer") {
		t.Fatalf("the note heads the task under it:\n%s", out)
	}

	out, err = runCLI(t, dir, "tasks", "-s", "completed", "--project", "Nested")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Workout") || !strings.Contains(out, "↳ Rest timer") || !strings.Contains(out, "  ↳ Pick a default") ||
		strings.Contains(out, "Ask Sam") || strings.Contains(out, "Fix sets") || strings.Contains(out, "Done") {
		t.Fatalf("a filter keeps the rows a match sits under, and no more:\n%s", out)
	}

	out, err = runCLI(t, dir, "tasks", "-s", "completed", "-j", "--project", "Nested")
	if err != nil {
		t.Fatal(err)
	}
	var tasks TasksOutput
	if err := json.Unmarshal([]byte(out), &tasks); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(tasks.Tasks) != 1 || tasks.Tasks[0].ID != "pick" {
		t.Fatalf("-j lists the matches alone: %+v", tasks.Tasks)
	}
}

func TestTaskMovePlacesAndNests(t *testing.T) {
	dir := nestedDir(t)
	move := func(args ...string) string {
		t.Helper()
		out, err := runCLI(t, dir, append([]string{"task", "move", "--project", "Nested"}, args...)...)
		if err != nil {
			t.Fatalf("task move %v: %v\n%s", args, err, out)
		}
		return out
	}
	ui := func() string {
		t.Helper()
		p := loadNested(t, dir)
		return rowShape(p.Categories()[1])
	}

	if out := move("Loose", "--parent", "Fix sets"); !strings.Contains(out, "under Fix sets") {
		t.Fatalf("message: %s", out)
	}
	if got, want := ui(), "Workout<|Rest timer<Workout|Pick a default<Rest timer|Ask Sam<Rest timer|Fix sets<|Loose<Fix sets"; got != want {
		t.Fatalf("--parent across categories:\n got %s\nwant %s", got, want)
	}
	move("Loose", "--before", "Pick a default")
	if got, want := ui(), "Workout<|Rest timer<Workout|Loose<Rest timer|Pick a default<Rest timer|Ask Sam<Rest timer|Fix sets<"; got != want {
		t.Fatalf("--before:\n got %s\nwant %s", got, want)
	}
	move("Fix sets", "--after", "Rest timer")
	if got, want := ui(), "Workout<|Rest timer<Workout|Loose<Rest timer|Pick a default<Rest timer|Ask Sam<Rest timer|Fix sets<Workout"; got != want {
		t.Fatalf("--after takes the row past the rows under its anchor:\n got %s\nwant %s", got, want)
	}
	move("Rest timer", "--top")
	if got, want := ui(), "Workout<|Fix sets<Workout|Rest timer<|Loose<Rest timer|Pick a default<Rest timer|Ask Sam<Rest timer"; got != want {
		t.Fatalf("--top lands right after the block it left:\n got %s\nwant %s", got, want)
	}
	move("Workout", "--after", "Rest timer")
	move("Fix sets", "--after", "Rest timer")
	if got, want := ui(), "Rest timer<|Loose<Rest timer|Pick a default<Rest timer|Ask Sam<Rest timer|Fix sets<|Workout<"; got != want {
		t.Fatalf("--after lands past its anchor's rows, above the sibling after them:\n got %s\nwant %s", got, want)
	}
}

func TestTaskMoveRefuses(t *testing.T) {
	dir := nestedDir(t)
	if out, err := runCLI(t, dir, "task", "move", "Fix sets", "ui", "--top", "--project", "Nested"); err != nil || !strings.Contains(out, "already at the top level of category ui") {
		t.Fatalf("a move that changes nothing says so: %v\n%s", err, out)
	}
	sep := addJSON(t, dir, "-C", "ui", "--kind", "separator")
	for _, refused := range [][]string{
		{"Rest timer", "--parent", "Pick a default"},
		{"Rest timer", "--parent", "Fix sets", "--top"},
		{"Rest timer", "ui", "--parent", "Fix sets"},
		{"Rest timer", "--before", "Rest timer"},
		{sep.ID, "--parent", "Fix sets"},
		{sep.ID, "--before", "Pick a default"},
		{"Fix sets", "--parent", sep.ID},
		{"Fix sets"},
	} {
		if out, err := runCLI(t, dir, append([]string{"task", "move", "--project", "Nested"}, refused...)...); err == nil {
			t.Errorf("task move %v went through:\n%s", refused, out)
		}
	}
	if out, err := runCLI(t, dir, "task", "move", "ui", "--top", "--project", "Nested"); err == nil || !strings.Contains(err.Error(), "already at the top level") {
		t.Fatalf("a top-level row: %v\n%s", err, out)
	}
}

func TestTaskHelpSaysHowToMakeASubCategory(t *testing.T) {
	dir := nestedDir(t)
	for _, cmd := range []string{"add", "move"} {
		out, err := runCLI(t, dir, "task", cmd, "--help")
		if err != nil || !strings.Contains(out, "what a sub-category was") || !strings.Contains(out, "--kind note") {
			t.Fatalf("task %s --help: %v\n%s", cmd, err, out)
		}
	}
}
