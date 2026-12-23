package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ilyasturki/ordo/internal/data"
)

func runWithStdin(t *testing.T, dir string, in *os.File, args ...string) (string, error) {
	t.Helper()
	cmd := newRootCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetIn(in)
	cmd.SetArgs(append([]string{"--data", dir}, args...))
	err := cmd.Execute()
	return buf.String(), err
}

func TestAddsAnswerWithTheirIDUnderJSON(t *testing.T) {
	dir := initDefault(t)

	out, err := runCLI(t, dir, "category", "add", "Docs", "-j", "--project", "Default")
	var cat CategoryDetailOutput
	if err != nil || json.Unmarshal([]byte(out), &cat) != nil || cat.Category.ID == "" || cat.Category.Name != "Docs" {
		t.Fatalf("category add -j: %v\n%s", err, out)
	}
	out, err = runCLI(t, dir, "task", "add", "Write it", "-C", cat.Category.ID, "-j", "--project", "Default")
	var task TaskDetailOutput
	if err != nil || json.Unmarshal([]byte(out), &task) != nil || task.Task.ID == "" || task.Task.Category != "Docs" {
		t.Fatalf("task add -j: %v\n%s", err, out)
	}
	out, err = runCLI(t, dir, "project", "add", "TEST json", "-j")
	var project ProjectDetailOutput
	if err != nil || json.Unmarshal([]byte(out), &project) != nil || project.Project.ID == "" {
		t.Fatalf("project add -j: %v\n%s", err, out)
	}

	out, err = runCLI(t, dir, "task", "status", task.Task.ID, "in_progress", "-j", "--project", "Default")
	task = TaskDetailOutput{}
	if err != nil || json.Unmarshal([]byte(out), &task) != nil || task.Task.Status != "in_progress" {
		t.Fatalf("task status -j: %v\n%s", err, out)
	}
	out, err = runCLI(t, dir, "task", "delete", task.Task.ID, "-y", "-j", "--project", "Default")
	var msg struct{ Message string }
	if err != nil || json.Unmarshal([]byte(out), &msg) != nil || !strings.Contains(msg.Message, "Write it") {
		t.Fatalf("task delete -j: %v\n%s", err, out)
	}
	out, err = runCLI(t, dir, "attachments", "path", "-j")
	var path struct{ Path string }
	if err != nil || json.Unmarshal([]byte(out), &path) != nil || path.Path == "" {
		t.Fatalf("attachments path -j: %v\n%s", err, out)
	}
}

func TestDeleteRefusesWithoutATerminal(t *testing.T) {
	dir := initDefault(t)
	if _, err := runCLI(t, dir, "task", "add", "Keep me", "-C", "Feature", "--project", "Default"); err != nil {
		t.Fatal(err)
	}
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()

	for _, args := range [][]string{
		{"task", "delete", "Keep me", "--project", "Default"},
		{"category", "delete", "Feature", "--project", "Default"},
		{"project", "delete", "Default"},
	} {
		out, err := runWithStdin(t, dir, devNull, args...)
		if err == nil || !strings.Contains(err.Error(), "pass --yes") {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	if got := firstCategoryTasks(t, loadDefault(t, dir), "Feature"); len(got) != 1 {
		t.Fatalf("a refused delete removed something: %+v", got)
	}

	for _, args := range [][]string{
		{"task", "delete", "Keep me", "--yes", "--project", "Default"},
		{"category", "delete", "Feature", "-y", "--project", "Default"},
		{"project", "delete", "Default", "--yes"},
	} {
		if out, err := runWithStdin(t, dir, devNull, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	if _, err := data.NewStore(filepath.Join(dir, "projects")).LoadProject("Default"); err == nil {
		t.Fatal("the project is still there")
	}
}

func TestCountsNotesBesideTasks(t *testing.T) {
	dir := nestedDir(t)
	out, err := runCLI(t, dir, "categories", "--project", "Nested")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(strings.Fields(out), " "), "NAME STATUS OPEN TASKS NOTES") ||
		!strings.Contains(strings.Join(strings.Fields(out), " "), "ui in_progress 2 3 2") {
		t.Fatalf("categories:\n%s", out)
	}
	out, err = runCLI(t, dir, "categories", "-j", "--project", "Nested")
	var cats CategoriesOutput
	if err != nil || json.Unmarshal([]byte(out), &cats) != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if c := cats.Categories[1]; c.TaskCount != 3 || c.NoteCount != 2 {
		t.Fatalf("ui = %+v", c)
	}
	out, err = runCLI(t, dir, "project", "show", "Nested", "-j")
	var project ProjectDetailOutput
	if err != nil || json.Unmarshal([]byte(out), &project) != nil || project.Project.NoteCount != 2 {
		t.Fatalf("project show -j: %v\n%s", err, out)
	}
}

func TestUnlinkedFolderWarnsOfItsFallback(t *testing.T) {
	dir := initDefault(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Chdir(home)

	out, err := runCLI(t, dir, "categories")
	if err != nil || !strings.Contains(out, `is not linked to a project, so this reads "Default"`) || !strings.Contains(out, "ordo project link") {
		t.Fatalf("no warning: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "category", "add", "Nope"); err == nil || !strings.Contains(err.Error(), "nothing was written") {
		t.Fatalf("a write in an unlinked folder goes through: %v\n%s", err, out)
	}
	for _, args := range [][]string{{"categories", "-p", "Default"}, {"project", "link", "Default"}, {"categories"}} {
		out, err := runCLI(t, dir, args...)
		if err != nil {
			t.Fatal(err)
		}
		if args[0] == "categories" && strings.Contains(out, "not linked") {
			t.Fatalf("%v still warns:\n%s", args, out)
		}
	}
}

type answerAfter struct {
	meanwhile func()
	answer    io.Reader
}

func (a *answerAfter) Read(p []byte) (int, error) {
	if a.meanwhile != nil {
		a.meanwhile()
		a.meanwhile = nil
	}
	return a.answer.Read(p)
}

func TestCategoryDeleteKeepsARowSwappedInDuringThePrompt(t *testing.T) {
	dir := initDefault(t)
	if out, err := runCLI(t, dir, "task", "add", "Seen", "-C", "Feature", "--project", "Default"); err != nil {
		t.Fatalf("task add: %v\n%s", err, out)
	}
	cmd := newRootCmd()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetIn(&answerAfter{answer: strings.NewReader("y\n"), meanwhile: func() {
		for _, args := range [][]string{{"task", "delete", "Seen", "-y"}, {"task", "add", "Unseen", "-C", "Feature"}} {
			if out, err := runCLI(t, dir, append(args, "--project", "Default")...); err != nil {
				t.Fatalf("%v: %v\n%s", args, err, out)
			}
		}
	}})
	cmd.SetArgs([]string{"--data", dir, "category", "delete", "Feature", "--project", "Default"})

	err := cmd.Execute()

	if got := firstCategoryTasks(t, loadDefault(t, dir), "Feature"); err == nil || len(got) != 1 {
		t.Fatalf("err = %v, rows = %+v", err, got)
	}
}
