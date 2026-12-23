package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
)

const looseTopLevelFile = `{"id":"top-1","name":"Top","schema":6,"tasks":[
	{"id":"stray","title":"Stray task","status":"todo"},
	{"id":"stray-kid","parent_id":"stray","title":"Stray child","status":"todo"},
	{"id":"inbox","title":"Inbox","kind":"note"},
	{"id":"filed","parent_id":"inbox","title":"Filed task","status":"todo"}]}`

func TestATopLevelTaskIsNamedByCAndKeepsItsPlaceInTasks(t *testing.T) {
	dir := t.TempDir()
	projects := filepath.Join(dir, "projects")
	if err := os.MkdirAll(projects, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projects, "top-1.json"), []byte(looseTopLevelFile), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runCLI(t, dir, "categories", "--project", "Top")
	if err != nil {
		t.Fatalf("categories: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Inbox") || strings.Contains(out, "Stray") {
		t.Fatalf("categories lists the top-level notes only:\n%s", out)
	}

	out, err = runCLI(t, dir, "tasks", "--project", "Top")
	if err != nil {
		t.Fatalf("tasks: %v\n%s", err, out)
	}
	for _, want := range []string{"Stray task", "Stray child", "Filed task"} {
		if !strings.Contains(out, want) {
			t.Fatalf("tasks lost %q:\n%s", want, out)
		}
	}

	for _, selector := range []string{"Stray task", "stray"} {
		out, err = runCLI(t, dir, "tasks", "-C", selector, "--project", "Top")
		if err != nil {
			t.Fatalf("tasks -C %q: %v\n%s", selector, err, out)
		}
		if !strings.Contains(out, "Stray task") || !strings.Contains(out, "Stray child") || strings.Contains(out, "Filed task") {
			t.Fatalf("tasks -C %q should hold the top-level task and its child only:\n%s", selector, out)
		}
	}

	out, err = runCLI(t, dir, "tasks", "-C", "Inbox", "-j", "--project", "Top")
	if err != nil {
		t.Fatalf("tasks -C Inbox -j: %v\n%s", err, out)
	}
	if strings.Contains(out, `"parent_id"`) {
		t.Fatalf("a row directly under a note has no parent_id:\n%s", out)
	}
}

const topLevelRowsFile = `{"id":"top-2","name":"TopRows","schema":6,"tasks":[
	{"id":"inbox","title":"Inbox","kind":"note"},
	{"id":"two","parent_id":"inbox","title":"two","status":"todo"},
	{"id":"loose1","title":"TEST loose1","status":"todo"},
	{"id":"loose2","title":"TEST loose2","status":"todo"},
	{"id":"kidrow","parent_id":"loose2","title":"loose kid","status":"todo"}]}`

func topLevelRowsDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	projects := filepath.Join(dir, "projects")
	if err := os.MkdirAll(projects, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projects, "top-2.json"), []byte(topLevelRowsFile), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func topLevelShape(t *testing.T, dir string) string {
	t.Helper()
	p, err := data.NewStore(filepath.Join(dir, "projects")).LoadProject("TopRows")
	if err != nil {
		t.Fatal(err)
	}
	parts := make([]string, len(p.Tasks))
	for i, row := range p.Tasks {
		parts[i] = row.ID + "<" + row.ParentID
	}
	return strings.Join(parts, "|")
}

func TestTaskCommandsResolveTopLevelRows(t *testing.T) {
	dir := topLevelRowsDir(t)
	run := func(args ...string) string {
		t.Helper()
		out, err := runCLI(t, dir, append(args, "--project", "TopRows")...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return out
	}

	for selector, title := range map[string]string{"Inbox": "Inbox", "inbox": "Inbox", "TEST loose1": "TEST loose1", "loose1": "TEST loose1"} {
		if out := run("task", "show", selector); !strings.Contains(out, "Title:    "+title) {
			t.Fatalf("task show %q:\n%s", selector, out)
		}
	}
	if out := run("task", "show", "Inbox"); !strings.Contains(out, "Kind:     note") || !strings.Contains(out, "Subtasks: 0 of 1 done") {
		t.Fatalf("a top-level note shows its kind and the rows under it:\n%s", out)
	}
	var shown TaskDetailOutput
	if err := json.Unmarshal([]byte(run("task", "show", "TEST loose2", "-j")), &shown); err != nil || shown.Task.ID != "loose2" || shown.Task.ParentID != "" {
		t.Fatalf("task show -j of a top-level task: %v %+v", err, shown)
	}

	if out := run("task", "status", "TEST loose1", "completed"); !strings.Contains(out, "TEST loose1") {
		t.Fatalf("task status: %s", out)
	}
	run("task", "priority", "loose1", "high")
	run("task", "edit", "Inbox", "--title", "Inbox 2")
	run("task", "edit", "TEST loose1", "--description", "kept")
	p, err := data.NewStore(filepath.Join(dir, "projects")).LoadProject("TopRows")
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]domain.Task{}
	for _, row := range p.Tasks {
		byID[row.ID] = row
	}
	if got := byID["loose1"]; got.Status != domain.StatusCompleted || got.Priority != domain.PriorityHigh || got.Description != "kept" {
		t.Fatalf("a top-level task keeps its status, priority and description: %+v", got)
	}
	if byID["inbox"].Title != "Inbox 2" {
		t.Fatalf("a top-level note renames: %+v", byID["inbox"])
	}
	if _, err := runCLI(t, dir, "task", "priority", "Inbox 2", "high", "--project", "TopRows"); err == nil {
		t.Fatal("a note has no priority")
	}

	if _, err := runCLI(t, dir, "task", "delete", "TEST loose2", "--project", "TopRows"); err == nil {
		t.Fatal("a delete with no terminal and no --yes goes through")
	}
	if out := run("task", "delete", "TEST loose2", "--yes"); !strings.Contains(out, "TEST loose2") {
		t.Fatalf("task delete: %s", out)
	}
	if got, want := topLevelShape(t, dir), "inbox<|two<inbox|loose1<"; got != want {
		t.Fatalf("deleting a top-level task takes its rows with it:\n got %s\nwant %s", got, want)
	}
	if _, err := runCLI(t, dir, "task", "delete", "Inbox 2", "--yes", "--project", "TopRows"); err == nil || !strings.Contains(err.Error(), "ordo category delete inbox") {
		t.Fatalf("task delete of a category points at category delete: %v", err)
	}
	run("category", "delete", "Inbox 2", "--yes")
	if got, want := topLevelShape(t, dir), "loose1<"; got != want {
		t.Fatalf("deleting a top-level note takes its rows with it:\n got %s\nwant %s", got, want)
	}
	if out, err := runCLI(t, dir, "task", "show", "nothing here", "--project", "TopRows"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("an unknown row stays not found: %v\n%s", err, out)
	}
}

func TestTaskMoveWithTopLevelRows(t *testing.T) {
	dir := topLevelRowsDir(t)
	move := func(args ...string) string {
		t.Helper()
		out, err := runCLI(t, dir, append([]string{"task", "move", "--project", "TopRows"}, args...)...)
		if err != nil {
			t.Fatalf("task move %v: %v\n%s", args, err, out)
		}
		return out
	}

	move("TEST loose2", "--after", "two")
	if got, want := topLevelShape(t, dir), "inbox<|two<inbox|loose2<inbox|kidrow<loose2|loose1<"; got != want {
		t.Fatalf("a top-level task moves below a row of a note, with its rows:\n got %s\nwant %s", got, want)
	}

	if out := move("two", "--top"); !strings.Contains(out, "two") {
		t.Fatalf("message: %s", out)
	}
	if got, want := topLevelShape(t, dir), "inbox<|loose2<inbox|kidrow<loose2|two<|loose1<"; got != want {
		t.Fatalf("--top takes a row directly under a top-level note out of it, right after its block:\n got %s\nwant %s", got, want)
	}

	move("loose2", "--top")
	if got, want := topLevelShape(t, dir), "inbox<|loose2<|kidrow<loose2|two<|loose1<"; got != want {
		t.Fatalf("--top on a row of a top-level note, after the note's block:\n got %s\nwant %s", got, want)
	}
	if out, err := runCLI(t, dir, "task", "move", "loose2", "--top", "--project", "TopRows"); err == nil || !strings.Contains(err.Error(), "already at the top level") {
		t.Fatalf("a top-level task is at the top level: %v\n%s", err, out)
	}

	move("loose1", "--before", "two")
	move("loose2", "--after", "loose1")
	if got, want := topLevelShape(t, dir), "inbox<|loose1<|loose2<|kidrow<loose2|two<"; got != want {
		t.Fatalf("--before and --after beside top-level rows:\n got %s\nwant %s", got, want)
	}

	move("two", "--parent", "loose1")
	move("loose2", "Inbox")
	if got, want := topLevelShape(t, dir), "inbox<|loose2<inbox|kidrow<loose2|loose1<|two<loose1"; got != want {
		t.Fatalf("--parent a top-level task, and a top-level task into a note:\n got %s\nwant %s", got, want)
	}
	if out, err := runCLI(t, dir, "task", "move", "Inbox", "Inbox", "--project", "TopRows"); err == nil {
		t.Fatalf("a row moves into itself:\n%s", out)
	}
}
