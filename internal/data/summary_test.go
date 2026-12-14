package data

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
)

func summaryProject(id, name string, statuses ...string) domain.Project {
	p := domain.Project{ID: id, Name: name, UpdatedAt: "2026-01-02T03:04:05Z"}
	cat := domain.Category{ID: "c1", Name: "Cat"}
	for i, st := range statuses {
		cat.Tasks = append(cat.Tasks, domain.Task{ID: "t" + string(rune('a'+i)), Title: "T", Status: st})
	}
	cat.Tasks = append(cat.Tasks, domain.Task{ID: "note", Title: "N", Kind: domain.KindNote})
	p.Tasks = domain.Rows([]domain.Category{cat})
	return p
}

func decodesDuring(t *testing.T, s *Store) (int64, []ProjectSummary, error) {
	t.Helper()
	before := summaryDecodes.Load()
	list, err := s.ProjectSummaries()
	return summaryDecodes.Load() - before, list, err
}

func TestSummariesCountOpenAndInProgress(t *testing.T) {
	s := NewStore(t.TempDir())
	_, err := s.ImportProject(summaryProject("aaaa1111", "Ferry",
		domain.StatusTodo, domain.StatusInProgress, domain.StatusCompleted, domain.StatusCancelled))
	require.NoError(t, err)

	_, list, err := decodesDuring(t, s)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, 2, list[0].Open)
	assert.Equal(t, 1, list[0].InProgress)
	assert.Equal(t, "Ferry", list[0].Name)
}

func TestSummariesDecodeOnlyWhatChanged(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	for _, p := range []domain.Project{
		summaryProject("aaaa1111", "Alpha", domain.StatusTodo),
		summaryProject("bbbb2222", "Beta", domain.StatusTodo),
		summaryProject("cccc3333", "Gamma", domain.StatusTodo),
	} {
		_, err := s.ImportProject(p)
		require.NoError(t, err)
	}

	n, list, err := decodesDuring(t, s)
	require.NoError(t, err)
	assert.Equal(t, int64(3), n, "cold")
	assert.Len(t, list, 3)

	n, _, err = decodesDuring(t, s)
	require.NoError(t, err)
	assert.Zero(t, n, "unchanged files")

	t.Run("size change", func(t *testing.T) {
		_, err := NewStore(dir).WithProjectLocked("aaaa1111", func(p *domain.Project) error {
			p.Categories()[0].Tasks[0].Status = domain.StatusInProgress
			p.Name = "Alpha longer"
			return nil
		})
		require.NoError(t, err)
		n, list, err := decodesDuring(t, s)
		require.NoError(t, err)
		assert.Equal(t, int64(1), n)
		assert.Equal(t, "Alpha longer", list[0].Name)
		assert.Equal(t, 1, list[0].InProgress)
	})

	t.Run("mtime change alone", func(t *testing.T) {
		path := s.projectPath("bbbb2222")
		later := time.Now().Add(time.Hour)
		require.NoError(t, os.Chtimes(path, later, later))
		n, _, err := decodesDuring(t, s)
		require.NoError(t, err)
		assert.Equal(t, int64(1), n)
	})

	t.Run("same size and mtime, replaced file", func(t *testing.T) {
		path := s.projectPath("cccc3333")
		before, err := os.Stat(path)
		require.NoError(t, err)
		raw, err := os.ReadFile(path)
		require.NoError(t, err)
		renamed := []byte(string(raw))
		i := bytes.Index(renamed, []byte("Gamma"))
		require.GreaterOrEqual(t, i, 0)
		copy(renamed[i:], "Gamme")
		tmp := path + ".sync"
		require.NoError(t, os.WriteFile(tmp, renamed, 0o644))
		require.NoError(t, os.Chtimes(tmp, before.ModTime(), before.ModTime()))
		require.NoError(t, os.Rename(tmp, path))
		n, list, err := decodesDuring(t, s)
		require.NoError(t, err)
		assert.Equal(t, int64(1), n)
		names := []string{}
		for _, p := range list {
			names = append(names, p.Name)
		}
		assert.Contains(t, names, "Gamme")
	})

	t.Run("deleted file", func(t *testing.T) {
		require.NoError(t, os.Remove(s.projectPath("bbbb2222")))
		n, list, err := decodesDuring(t, s)
		require.NoError(t, err)
		assert.Zero(t, n)
		assert.Len(t, list, 2)
		assert.NotContains(t, s.summaries.entries, "bbbb2222")
	})

	t.Run("bad file", func(t *testing.T) {
		require.NoError(t, os.WriteFile(s.projectPath("dddd4444"), []byte("{nope"), 0o644))
		n, list, err := decodesDuring(t, s)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "dddd4444.json")
		assert.Equal(t, int64(1), n)
		assert.Len(t, list, 2, "the rest still lists")
	})
}

func TestSummariesCountOnlyTasks(t *testing.T) {
	s := NewStore(t.TempDir())
	p := summaryProject("aaaa1111", "Nested", domain.StatusTodo, domain.StatusInProgress)
	p.InsertTasks(0, -1, []domain.Task{
		{ID: "sub", Title: "Sub", Status: domain.StatusTodo, ParentID: "ta"},
		{ID: "sep", Title: "", Kind: domain.KindSeparator},
	})
	_, err := s.ImportProject(p)
	require.NoError(t, err)

	list, err := s.ProjectSummaries()
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, 3, list[0].Open, "a subtask counts, a note or a separator doesn't")
	assert.Equal(t, 1, list[0].InProgress)
}

func TestSummariesCountARowsFileAndACategoriesFile(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	require.NoError(t, s.Ensure())
	old := `{"schema":5,"id":"old-1","name":"Old","categories":[{"id":"c","name":"C","tasks":[
		{"id":"a","title":"A","status":"todo"},{"id":"b","title":"B","status":"in_progress"},{"id":"n","title":"N","kind":"note"}]}]}`
	rows := `{"schema":6,"id":"new-1","name":"New","tasks":[
		{"id":"c","title":"C","kind":"note"},{"id":"a","parent_id":"c","title":"A","status":"todo"},
		{"id":"b","title":"B","status":"in_progress"},{"id":"d","title":"D","status":"completed"}]}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "old-1.json"), []byte(old), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "new-1.json"), []byte(rows), 0o644))

	list, err := s.ProjectSummaries()
	require.NoError(t, err)
	require.Len(t, list, 2)
	byName := map[string]ProjectSummary{}
	for _, p := range list {
		byName[p.Name] = p
	}
	assert.Equal(t, 2, byName["Old"].Open)
	assert.Equal(t, 1, byName["Old"].InProgress)
	assert.Equal(t, 2, byName["New"].Open)
	assert.Equal(t, 1, byName["New"].InProgress)
}
