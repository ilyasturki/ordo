package cli

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
)

// nestedStoreProject is v0.2.0 [Loose], ui [note Workout [Rest timer [Pick a default, note Ask Sam]], Fix sets], v0.1.0 [].
func nestedStoreProject(t *testing.T, dataDir string) domain.Project {
	t.Helper()
	p := domain.Project{
		ID:   "nested-1",
		Name: "Nested",
		Tasks: domain.Rows([]domain.Category{
			{ID: "cat-v2", Name: "v0.2.0", Tasks: []domain.Task{{ID: "loose", Title: "Loose", Status: domain.StatusTodo}}},
			{ID: "cat-ui", Name: "ui", Tasks: []domain.Task{
				{ID: "area", Kind: domain.KindNote, Title: "Workout"},
				{ID: "timer", ParentID: "area", Title: "Rest timer", Status: domain.StatusInProgress},
				{ID: "pick", ParentID: "timer", Title: "Pick a default", Status: domain.StatusCompleted},
				{ID: "why", ParentID: "timer", Kind: domain.KindNote, Title: "Ask Sam"},
				{ID: "sets", Title: "Fix sets", Status: domain.StatusTodo},
			}},
			{ID: "cat-v1", Name: "v0.1.0"},
		}),
	}
	saved, err := data.NewStore(filepath.Join(dataDir, "projects")).ImportProject(p)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	return saved
}

func structure(p domain.Project) []string {
	var out []string
	for _, c := range p.Categories() {
		out = append(out, c.Name)
		depths := domain.Depths(c.Tasks)
		for ti, task := range c.Tasks {
			out = append(out, fmt.Sprintf("%s%s %s %s", strings.Repeat("  ", depths[ti]+1), task.Kind, task.Title, task.Status))
		}
	}
	return out
}

func TestExportImportRoundTripsNesting(t *testing.T) {
	for _, format := range []string{"json", "markdown"} {
		t.Run(format, func(t *testing.T) {
			dir := t.TempDir()
			want := nestedStoreProject(t, dir)
			file := filepath.Join(t.TempDir(), "out."+map[string]string{"json": "json", "markdown": "md"}[format])
			if out, err := runCLI(t, dir, "export", "--project", "Nested", "--format", format, "-o", file); err != nil {
				t.Fatalf("export: %v\n%s", err, out)
			}
			if out, err := runCLI(t, dir, "import", file, "--name", "Back"); err != nil {
				t.Fatalf("import: %v\n%s", err, out)
			}
			got, err := data.NewStore(filepath.Join(dir, "projects")).LoadProject("Back")
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			a, b := structure(want), structure(got)
			if strings.Join(a, "\n") != strings.Join(b, "\n") {
				t.Fatalf("structure =\n%s\nwant\n%s", strings.Join(b, "\n"), strings.Join(a, "\n"))
			}
			if depths := domain.Depths(got.Categories()[1].Tasks); depths[2] != 2 || depths[3] != 2 {
				t.Fatalf("depths = %v, want the rows under Rest timer two levels down", depths)
			}
		})
	}
}
