package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

func nestedDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	nestedStoreProject(t, dir)
	return dir
}

func loadNested(t *testing.T, dir string) domain.Project {
	t.Helper()
	p, err := data.NewStore(filepath.Join(dir, "projects")).LoadProject("Nested")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func rowShape(cat domain.Category) string {
	titles := make(map[string]string, len(cat.Tasks))
	for _, task := range cat.Tasks {
		titles[task.ID] = task.Title
	}
	out := make([]string, len(cat.Tasks))
	for i, task := range cat.Tasks {
		out[i] = task.Title + "<" + titles[task.ParentID]
	}
	return strings.Join(out, "|")
}

func TestCategoryAddParentIsRefused(t *testing.T) {
	dir := nestedDir(t)
	out, err := runCLI(t, dir, "category", "add", "web", "--parent", "v0.1.0", "--project", "Nested")
	if err == nil || err.Error() != operations.ErrSubCategories.Error() {
		t.Fatalf("err = %v, want %q\n%s", err, operations.ErrSubCategories, out)
	}
	if got := categoryNames(loadNested(t, dir)); strings.Join(got, "|") != "v0.2.0|ui|v0.1.0" {
		t.Fatalf("categories = %q, want none added", got)
	}

	out, err = runCLI(t, dir, "category", "add", "--help")
	if err != nil || strings.Contains(out, "--parent") {
		t.Fatalf("the help still offers --parent: %v\n%s", err, out)
	}

	if out, err := runCLI(t, dir, "category", "add", "UI", "--project", "Nested"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("a name is unique in the project: err = %v\n%s", err, out)
	}
}

func TestTaskAddParentAtAnyDepth(t *testing.T) {
	dir := nestedDir(t)
	for _, args := range [][]string{
		{"task", "add", "Vibrate", "--parent", "Rest timer"},
		{"task", "add", "Thirty seconds", "--parent", "Pick a default"},
		{"task", "add", "Sixty seconds", "--parent", "Thirty seconds"},
	} {
		if out, err := runCLI(t, dir, append(args, "--project", "Nested")...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	ui := loadNested(t, dir).Categories()[1]
	want := "Workout<|Rest timer<Workout|Pick a default<Rest timer|Thirty seconds<Pick a default|Sixty seconds<Thirty seconds|Ask Sam<Rest timer|Vibrate<Rest timer|Fix sets<"
	if got := rowShape(ui); got != want {
		t.Fatalf("ui = %q, want %q", got, want)
	}
	if depths := domain.Depths(ui.Tasks); depths[4] != 4 {
		t.Fatalf("depths = %v, want Sixty seconds four levels down", depths)
	}

	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"task", "add", "x", "--parent", "Rest timer", "-C", "v0.1.0"}, "is in category"},
		{[]string{"task", "add", "x", "--parent", "Nowhere"}, "not found"},
		{[]string{"task", "add", "x"}, "--category is required"},
	} {
		if out, err := runCLI(t, dir, append(tc.args, "--project", "Nested")...); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v: err = %v, want %q\n%s", tc.args, err, tc.want, out)
		}
	}
}

func TestTaskAddParentTakesANote(t *testing.T) {
	dir := nestedDir(t)
	for _, args := range [][]string{
		{"task", "add", "Stretch", "--parent", "Workout"},
		{"task", "add", "Call Sam", "--parent", "why", "-C", "ui"},
	} {
		if out, err := runCLI(t, dir, append(args, "--project", "Nested")...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	want := "Workout<|Rest timer<Workout|Pick a default<Rest timer|Ask Sam<Rest timer|Call Sam<Ask Sam|Stretch<Workout|Fix sets<"
	if got := rowShape(loadNested(t, dir).Categories()[1]); got != want {
		t.Fatalf("ui = %q, want %q", got, want)
	}
}

func TestListingsShowNesting(t *testing.T) {
	dir := nestedDir(t)

	out, err := runCLI(t, dir, "categories", "--project", "Nested")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "\nui ") || strings.Contains(out, "\n  ui ") {
		t.Fatalf("categories should list every category at the margin:\n%s", out)
	}

	out, err = runCLI(t, dir, "categories", "--project", "Nested", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var cats CategoriesOutput
	if err := json.Unmarshal([]byte(out), &cats); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(cats.Categories) != 3 || cats.Categories[0].TaskCount != 1 || cats.Categories[1].TaskCount != 3 || cats.Categories[1].Path != "ui" {
		t.Fatalf("categories json = %+v", cats.Categories)
	}
	if strings.Contains(out, "parent_id") || strings.Contains(out, "sub_categories") {
		t.Fatalf("categories json still names sub-categories:\n%s", out)
	}

	out, err = runCLI(t, dir, "category", "show", "ui", "--project", "Nested", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"path": "ui"`) || strings.Contains(out, "parent_id") || strings.Contains(out, "sub_categories") {
		t.Fatalf("category show json:\n%s", out)
	}

	out, err = runCLI(t, dir, "tasks", "-C", "ui", "--project", "Nested", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var tasks TasksOutput
	if err := json.Unmarshal([]byte(out), &tasks); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(tasks.Tasks) != 5 {
		t.Fatalf("-C ui should list its rows at every depth, notes too: %+v", tasks.Tasks)
	}
	if note := tasks.Tasks[0]; note.Kind != domain.KindNote || note.Status != "" || note.Priority != "" {
		t.Fatalf("a note lists with its kind and no status: %+v", note)
	}
	if tasks.Tasks[2].Category != "ui" || tasks.Tasks[2].ParentID != tasks.Tasks[1].ID || tasks.Tasks[1].ParentID != "area" {
		t.Fatalf("nested items = %+v", tasks.Tasks[:3])
	}

	out, err = runCLI(t, dir, "tasks", "-C", "v0.2.0", "--project", "Nested")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Loose") || strings.Contains(out, "Rest timer") {
		t.Fatalf("-C v0.2.0 takes its own tasks only:\n%s", out)
	}

	out, err = runCLI(t, dir, "tasks", "-C", "ui", "--project", "Nested")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "↳ Rest timer") || !strings.Contains(out, "  ↳ Pick a default") || strings.Contains(out, "↳ Fix sets") {
		t.Fatalf("each level sits two spaces further in:\n%s", out)
	}

	out, err = runCLI(t, dir, "task", "show", "Pick a default", "--project", "Nested")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Parent:   Rest timer") || !strings.Contains(out, "Category: ui") {
		t.Fatalf("task show:\n%s", out)
	}
	out, err = runCLI(t, dir, "task", "show", "Rest timer", "--project", "Nested")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Parent:   Workout") || !strings.Contains(out, "Subtasks: 1 of 1 done") {
		t.Fatalf("task show of a parent under a note:\n%s", out)
	}
}

func TestParentProgressCountsEveryDepth(t *testing.T) {
	dir := nestedDir(t)
	if out, err := runCLI(t, dir, "task", "add", "Thirty seconds", "--parent", "Pick a default", "--project", "Nested"); err != nil {
		t.Fatalf("task add: %v\n%s", err, out)
	}
	out, err := runCLI(t, dir, "task", "show", "Rest timer", "--project", "Nested")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Subtasks: 1 of 2 done") {
		t.Fatalf("a parent counts the tasks under its subtasks, its note left out:\n%s", out)
	}
	if p := loadNested(t, dir); p.Categories()[1].Tasks[1].Status != domain.StatusInProgress {
		t.Fatalf("Rest timer = %q, want its own status kept", p.Categories()[1].Tasks[1].Status)
	}
}

func TestDeletesTakeTheWholeSubtree(t *testing.T) {
	dir := nestedDir(t)
	if out, err := runCLI(t, dir, "task", "add", "Thirty seconds", "--parent", "Pick a default", "--project", "Nested"); err != nil {
		t.Fatalf("task add: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "task", "delete", "Rest timer", "-f", "--project", "Nested"); err != nil {
		t.Fatalf("task delete: %v\n%s", err, out)
	}
	p := loadNested(t, dir)
	if got := rowShape(p.Categories()[1]); got != "Workout<|Fix sets<" {
		t.Fatalf("ui = %q, want Rest timer gone with every row under it", got)
	}

	if out, err := runCLI(t, dir, "category", "delete", "v0.2.0", "-f", "--project", "Nested"); err != nil {
		t.Fatalf("category delete: %v\n%s", err, out)
	}
	if got := categoryNames(loadNested(t, dir)); strings.Join(got, "|") != "ui|v0.1.0" {
		t.Fatalf("categories = %q, want v0.2.0 alone gone", got)
	}
}

func declineDelete(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := newRootCmd()
	var buf strings.Builder
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetIn(strings.NewReader("n\n"))
	cmd.SetArgs(append([]string{"--data", dir}, args...))
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestDeletePromptNamesTheRowsUnderATask(t *testing.T) {
	dir := nestedDir(t)
	if out, err := runCLI(t, dir, "task", "add", "Thirty seconds", "--parent", "Pick a default", "--project", "Nested"); err != nil {
		t.Fatalf("task add: %v\n%s", err, out)
	}
	if got := declineDelete(t, dir, "task", "delete", "Rest timer", "--project", "Nested"); !strings.Contains(got, "and the 3 rows under it") {
		t.Fatalf("prompt = %q", got)
	}
	if got := declineDelete(t, dir, "task", "delete", "Pick a default", "--project", "Nested"); !strings.Contains(got, "and the 1 row under it") {
		t.Fatalf("prompt = %q", got)
	}
	if got := declineDelete(t, dir, "task", "delete", "Fix sets", "--project", "Nested"); strings.Contains(got, "under it") {
		t.Fatalf("prompt of a leaf = %q", got)
	}
	if got := declineDelete(t, dir, "category", "delete", "ui", "--project", "Nested"); !strings.Contains(got, "4 tasks and 2 notes") {
		t.Fatalf("prompt = %q", got)
	}
	if got := rowShape(loadNested(t, dir).Categories()[1]); !strings.Contains(got, "Thirty seconds<Pick a default") {
		t.Fatalf("ui = %q, want nothing deleted", got)
	}
}

func TestDeleteAsksForACategoryOfSeparators(t *testing.T) {
	dir := t.TempDir()
	sep, err := domain.NewSeparator()
	if err != nil {
		t.Fatal(err)
	}
	sep.Title = "later"
	note, err := domain.NewLine(domain.KindNote, "ask first")
	if err != nil {
		t.Fatal(err)
	}
	project := domain.Project{ID: "seps-1", Name: "Seps", Tasks: domain.Rows([]domain.Category{
		{ID: "cat-a", Name: "A", Tasks: []domain.Task{sep, note}},
	})}
	if _, err := data.NewStore(filepath.Join(dir, "projects")).ImportProject(project); err != nil {
		t.Fatal(err)
	}
	if got := declineDelete(t, dir, "category", "delete", "A", "--project", "Seps"); !strings.Contains(got, "0 tasks, 1 separator and 1 note") {
		t.Fatalf("prompt = %q", got)
	}
	p, err := data.NewStore(filepath.Join(dir, "projects")).LoadProject("Seps")
	if err != nil || len(p.Categories()) != 1 {
		t.Fatalf("categories = %v, err = %v; want A kept", p.Categories(), err)
	}
}

func TestResolveCategoryByNameOrID(t *testing.T) {
	p := domain.Project{Tasks: domain.Rows([]domain.Category{
		{ID: "v2-id", Name: "v0.2.0"},
		{ID: "ux-id", Name: "ui/ux"},
		{ID: "ui2-id", Name: "ui"},
		{ID: "v1-id", Name: "v0.1.0"},
	})}
	for selector, want := range map[string]string{
		"ui/ux":      "ux-id",
		"UI":         "ui2-id",
		"  v0.2.0  ": "v2-id",
		"v1-id":      "v1-id",
		"ui2-":       "ui2-id",
	} {
		cat, _, err := resolveCategory(p, selector)
		if err != nil || cat.ID != want {
			t.Errorf("resolveCategory(%q) = %v, %v; want %s", selector, cat, err, want)
		}
	}
	for _, selector := range []string{"v0.2.0/ui", "v0.2.0 / ui"} {
		if cat, _, err := resolveCategory(p, selector); err == nil {
			t.Errorf("resolveCategory(%q) = %s; a parent/name path names nothing any more", selector, cat.ID)
		}
	}

	p.AddCategory(domain.Category{ID: "ui3-id", Name: "UI"})
	if _, _, err := resolveCategory(p, "ui"); err == nil || !strings.Contains(err.Error(), "pass an ID instead") ||
		!strings.Contains(err.Error(), "ui2-id") || !strings.Contains(err.Error(), "ui3-id") {
		t.Fatalf("a name two categories hold: err = %v, want both IDs", err)
	}
}

func TestTaskAddParentLooksInTheNamedCategory(t *testing.T) {
	dir := nestedDir(t)
	for _, args := range [][]string{
		{"task", "add", "Rest timer", "-C", "v0.1.0"},
		{"task", "add", "Old vibrate", "--parent", "Rest timer", "-C", "v0.1.0"},
	} {
		if out, err := runCLI(t, dir, append(args, "--project", "Nested")...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	p := loadNested(t, dir)
	if got := rowShape(p.Categories()[2]); got != "Rest timer<|Old vibrate<Rest timer" {
		t.Fatalf("v0.1.0 = %q, want Old vibrate under its own Rest timer", got)
	}
	if got := len(p.Categories()[1].Tasks); got != 5 {
		t.Fatalf("ui holds %d rows, want its 5 untouched", got)
	}
}

func TestImportJSONMakesNamesUniqueAfterTheRepair(t *testing.T) {
	in := `{"id":"p1","name":"P","categories":[
		{"id":"a","name":"Work","tasks":[]},
		{"id":"b","name":"Work","parent_id":"gone","tasks":[]}]}`
	p, err := importJSON(strings.NewReader(in), "")
	if err != nil {
		t.Fatalf("importJSON: %v", err)
	}
	if got := categoryNames(p); len(got) != 2 || got[1] != "Work (2)" || p.Categories()[1].LegacyParentID != "" {
		t.Fatalf("names = %q, parent = %q; want the orphan kept as the category Work (2)", got, p.Categories()[1].LegacyParentID)
	}
}

const subCategoryFile = `{"id":"old-1","name":"Old","schema":2,"categories":[
	{"id":"v2","name":"v0.2.0","tasks":[{"id":"loose","title":"Loose","status":"todo"}]},
	{"id":"ui","name":"ui","parent_id":"v2","tasks":[
		{"id":"timer","title":"Rest timer","status":"todo"},
		{"id":"pick","parent_id":"timer","title":"Pick a default","status":"completed"}]},
	{"id":"v1","name":"v0.1.0","tasks":[]}]}`

func TestImportJSONTurnsASubCategoryIntoANote(t *testing.T) {
	p, err := importJSON(strings.NewReader(subCategoryFile), "")
	if err != nil {
		t.Fatalf("importJSON: %v", err)
	}
	if got := categoryNames(p); strings.Join(got, "|") != "v0.2.0|v0.1.0" {
		t.Fatalf("categories = %q, want the sub-category gone from them", got)
	}
	v2 := p.Categories()[0]
	if got := rowShape(v2); got != "Loose<|ui<|Rest timer<ui|Pick a default<Rest timer" {
		t.Fatalf("v0.2.0 = %q, want ui as a row holding its tasks", got)
	}
	if note := v2.Tasks[1]; !note.IsNote() || note.ID != "ui" {
		t.Fatalf("ui = %+v, want a note keeping the sub-category's ID", note)
	}
}

func TestAFileWithASubCategoryOpensAsANote(t *testing.T) {
	dir := t.TempDir()
	projects := filepath.Join(dir, "projects")
	if err := os.MkdirAll(projects, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projects, "old-1.json"), []byte(subCategoryFile), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runCLI(t, dir, "categories", "--project", "Old")
	if err != nil {
		t.Fatalf("categories: %v\n%s", err, out)
	}
	if strings.Contains(out, "ui") || !strings.Contains(out, "v0.2.0") || !strings.Contains(out, "v0.1.0") {
		t.Fatalf("categories should hold the two top-level ones:\n%s", out)
	}
	out, err = runCLI(t, dir, "tasks", "-C", "v0.2.0", "--project", "Old")
	if err != nil {
		t.Fatalf("tasks: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Loose") || !strings.Contains(out, "↳ Rest timer") || !strings.Contains(out, "  ↳ Pick a default") {
		t.Fatalf("the sub-category's tasks should sit in v0.2.0, a level down each:\n%s", out)
	}

	if out, err := runCLI(t, dir, "task", "add", "Sound", "--parent", "ui", "--project", "Old"); err != nil {
		t.Fatalf("task add under the note: %v\n%s", err, out)
	}
	p, err := data.NewStore(projects).LoadProject("Old")
	if err != nil {
		t.Fatal(err)
	}
	if got := rowShape(p.Categories()[0]); got != "Loose<|ui<|Rest timer<ui|Pick a default<Rest timer|Sound<ui" {
		t.Fatalf("v0.2.0 = %q", got)
	}
	if p.Schema != domain.ProjectSchemaVersion {
		t.Fatalf("schema = %d, want the save to stamp %d", p.Schema, domain.ProjectSchemaVersion)
	}
}

func TestParentCompletionOffersTasksAtEveryDepth(t *testing.T) {
	dir := nestedDir(t)
	complete := func(args ...string) []string {
		t.Helper()
		out, err := runCLI(t, dir, append([]string{"__complete"}, args...)...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		var got []string
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(line, ":") {
				break
			}
			got = append(got, line)
		}
		return got
	}

	if got := complete("tasks", "--project", "Nested", "-C", ""); strings.Join(got, "|") != "v0.2.0|ui|v0.1.0" {
		t.Errorf("tasks -C offers %q, want every category by name", got)
	}
	got := strings.Join(complete("task", "add", "x", "--project", "Nested", "--parent", ""), "|")
	if !strings.Contains(got, "timer") || !strings.Contains(got, "pick") {
		t.Errorf("task add --parent offers %q, want tasks at every depth", got)
	}
	for _, row := range loadNested(t, dir).Categories()[1].Tasks {
		if row.IsNote() && !strings.Contains(got, row.ID) {
			t.Errorf("task add --parent offers %q, want the note %s too", got, row.ID)
		}
	}
}

func TestExportJSONStampsTheSchemaASaveWrites(t *testing.T) {
	dir := t.TempDir()
	projects := filepath.Join(dir, "projects")
	if err := os.MkdirAll(projects, 0o755); err != nil {
		t.Fatal(err)
	}
	file := strings.Replace(subCategoryFile, `"schema":2`, `"schema":4`, 1)
	if err := os.WriteFile(filepath.Join(projects, "old-1.json"), []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runCLI(t, dir, "export", "-f", "json", "--project", "Old")
	if err != nil {
		t.Fatalf("export: %v\n%s", err, out)
	}
	if !strings.Contains(out, "\n  \"schema\": 6,") {
		t.Fatalf("export should stamp schema 6, the one a save writes:\n%s", out)
	}
}
