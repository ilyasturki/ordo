package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
