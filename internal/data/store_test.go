package data

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
)

func TestDeleteProject(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	project, err := store.CreateProject("Test Project")
	require.NoError(t, err)

	projectPath := filepath.Join(tmpDir, project.ID+".json")
	_, err = os.Stat(projectPath)
	require.NoError(t, err, "project file should exist")

	err = store.DeleteProject(project.ID)
	require.NoError(t, err)

	_, err = os.Stat(projectPath)
	assert.True(t, os.IsNotExist(err), "project file should be deleted")

	projects, err := store.ListProjects()
	require.NoError(t, err)
	assert.Empty(t, projects)
}

func TestDeleteProject_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	err := store.DeleteProject("nonexistent-id")
	assert.ErrorIs(t, err, ErrProjectNotFound)
}

func TestCreateEmptyProjectKeepsTheClientsID(t *testing.T) {
	store := NewStore(t.TempDir())
	require.NoError(t, store.Ensure())
	_, err := store.CreateProject("Alpha")
	require.NoError(t, err)

	created, err := store.CreateEmptyProject("phone-made", "Beta")
	require.NoError(t, err)
	loaded, err := store.LoadProjectByID("phone-made")
	require.NoError(t, err)
	assert.Equal(t, "Beta", loaded.Name)
	assert.Equal(t, created.CreatedAt, loaded.CreatedAt)
	assert.NotNil(t, loaded.Categories)
	assert.Empty(t, loaded.Categories, "no sample categories")

	_, err = store.CreateEmptyProject("phone-made", "Beta")
	assert.ErrorIs(t, err, ErrProjectExists, "the ID is checked before the name")
	_, err = store.CreateEmptyProject("other", " alpha ")
	assert.ErrorIs(t, err, ErrDuplicateProjectName)
	_, err = store.CreateEmptyProject("../escape", "Gamma")
	assert.ErrorIs(t, err, domain.ErrInvalidID)
	_, err = os.Stat(filepath.Join(store.Dir, "..", "escape.json"))
	assert.True(t, os.IsNotExist(err))
}

func TestRenameProject_RejectsDuplicateName(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	a, err := store.CreateProject("Alpha")
	require.NoError(t, err)
	_, err = store.CreateProject("Beta")
	require.NoError(t, err)

	_, err = store.RenameProject(a.ID, "Beta")
	assert.ErrorIs(t, err, ErrDuplicateProjectName)

	got, err := store.LoadProjectByID(a.ID)
	require.NoError(t, err)
	assert.Equal(t, "Alpha", got.Name, "rename must not partially apply when rejected")
}

func TestRenameProject_AllowsSameName(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	p, err := store.CreateProject("Alpha")
	require.NoError(t, err)

	updated, err := store.RenameProject(p.ID, "Alpha")
	require.NoError(t, err, "renaming a project to its current name must not trip the duplicate check")
	assert.Equal(t, "Alpha", updated.Name)
}

func TestRenameProject_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	_, err := store.RenameProject("nonexistent-id", "Anything")
	assert.ErrorIs(t, err, ErrProjectNotFound)
}

func TestSaveProjectLocked_RejectsMissing(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	p, err := store.CreateProject("Ghost")
	require.NoError(t, err)
	require.NoError(t, store.DeleteProject(p.ID))

	// Simulates a TUI/CLI process holding a stale in-memory snapshot and
	// trying to save after another process deleted the project. The save
	// must refuse rather than resurrect the deleted file.
	err = store.SaveProjectLocked(p)
	assert.ErrorIs(t, err, ErrProjectNotFound)

	_, statErr := os.Stat(filepath.Join(tmpDir, p.ID+".json"))
	assert.True(t, os.IsNotExist(statErr), "deleted project must not be resurrected by SaveProjectLocked")
}

func TestImportProject_RejectsDuplicateName(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	original, err := withSamples(t, store, "Roadmap")
	require.NoError(t, err)

	// Re-importing a project that still exists must not silently overwrite it;
	// the duplicate-name check rejects it (a different ID doesn't help).
	_, err = store.ImportProject(domain.Project{ID: "some-other-id", Name: "Roadmap"})
	assert.ErrorIs(t, err, ErrDuplicateProjectName)

	reloaded, err := store.LoadProjectByID(original.ID)
	require.NoError(t, err)
	assert.NotEmpty(t, reloaded.Categories, "the original project must be left intact")
}

func TestImportProject_CollidingIDGetsFreshID(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	original, err := store.CreateProject("Alpha")
	require.NoError(t, err)

	// An import whose ID collides with a live project (but whose name is
	// unique) must be saved under a fresh ID rather than clobbering the
	// existing file.
	imported, err := store.ImportProject(domain.Project{ID: original.ID, Name: "Beta"})
	require.NoError(t, err)
	assert.NotEqual(t, original.ID, imported.ID, "colliding import ID must be replaced")

	reloaded, err := store.LoadProjectByID(original.ID)
	require.NoError(t, err)
	assert.Equal(t, "Alpha", reloaded.Name, "the original project must survive the import")
}

func TestImportProject_FillsBlankIDAndTimestamp(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	imported, err := store.ImportProject(domain.Project{Name: "Hand-written"})
	require.NoError(t, err)
	assert.NotEmpty(t, imported.ID, "a blank ID must be filled in")
	assert.NotEmpty(t, imported.CreatedAt, "a blank CreatedAt must be filled in")

	_, err = store.LoadProjectByID(imported.ID)
	require.NoError(t, err)
}

func TestLoadProjectByID_RejectsBlankIDFile(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	// A file with empty "id" would otherwise load as a zero-ID project and
	// later be saved back to "<dir>/.json", splitting state.
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "broken.json"), []byte(`{"id":"","name":"x"}`), 0o644))

	_, err := store.LoadProjectByID("broken")
	assert.ErrorIs(t, err, ErrProjectNotFound)
}

func TestSchemaStampedOnSave(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	project, err := store.CreateProject("Versioned")
	require.NoError(t, err)

	loaded, err := store.LoadProjectByID(project.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, loaded.Schema, "a project without nesting stays readable by older builds")
}

func TestSchemaFollowsNesting(t *testing.T) {
	store := NewStore(t.TempDir())
	project, err := withSamples(t, store, "Nested")
	require.NoError(t, err)
	schemaOnDisk := func() int {
		t.Helper()
		loaded, err := store.LoadProjectByID(project.ID)
		require.NoError(t, err)
		return loaded.Schema
	}
	require.Equal(t, 1, schemaOnDisk())

	cat := &project.Categories[0]
	require.GreaterOrEqual(t, len(cat.Tasks), 2)
	require.NoError(t, cat.IndentTasks(1, 2))
	require.NoError(t, store.SaveProjectLocked(project))
	assert.Equal(t, 2, schemaOnDisk(), "a subtask needs schema 2")

	_, err = cat.OutdentTasks(1, 2)
	require.NoError(t, err)
	require.NoError(t, store.SaveProjectLocked(project))
	assert.Equal(t, 1, schemaOnDisk(), "without nesting the file drops back to 1")

	third, err := domain.NewTask("Feature three")
	require.NoError(t, err)
	cat.AddTask(third)
	require.NoError(t, cat.IndentTasks(1, 2))
	require.NoError(t, cat.IndentTasks(2, 3))
	require.NoError(t, cat.IndentTasks(2, 3))
	require.Equal(t, cat.Tasks[1].ID, cat.Tasks[2].ParentID)
	require.NoError(t, store.SaveProjectLocked(project))
	assert.Equal(t, 5, schemaOnDisk(), "a row two levels down needs schema 5")

	_, err = cat.OutdentTasks(2, 3)
	require.NoError(t, err)
	require.NoError(t, store.SaveProjectLocked(project))
	assert.Equal(t, 2, schemaOnDisk(), "one level of subtasks drops back to 2")

	note, err := domain.NewLine(domain.KindNote, "ask first")
	require.NoError(t, err)
	note.ParentID = cat.Tasks[0].ID
	cat.InsertTask(1, note)
	require.NoError(t, store.SaveProjectLocked(project))
	assert.Equal(t, 5, schemaOnDisk(), "a note under a task needs schema 5")
}

func TestAFileWithASubCategoryLoadsItAsANote(t *testing.T) {
	store := NewStore(t.TempDir())
	require.NoError(t, store.Ensure())
	old := `{"id":"old-1","name":"Old","schema":2,"categories":[
		{"id":"v2","name":"v0.2.0","tasks":[{"id":"loose","title":"Loose","status":"todo"}]},
		{"id":"ui","name":"ui","parent_id":"v2","tasks":[
			{"id":"timer","title":"Rest timer","status":"todo"},
			{"id":"pick","parent_id":"timer","title":"Pick a default","status":"todo"}]}]}`
	require.NoError(t, os.WriteFile(filepath.Join(store.Dir, "old-1.json"), []byte(old), 0o644))

	p, err := store.LoadProjectByID("old-1")
	require.NoError(t, err)
	require.Len(t, p.Categories, 1)
	rows := p.Categories[0].Tasks
	require.Len(t, rows, 4)
	assert.True(t, rows[1].IsNote())
	assert.Equal(t, "ui", rows[1].ID, "the note keeps the sub-category's ID")
	assert.Equal(t, "ui", rows[1].Title)
	assert.Equal(t, "ui", rows[2].ParentID)
	assert.Equal(t, "timer", rows[3].ParentID)

	require.NoError(t, store.SaveProjectLocked(p))
	raw, err := os.ReadFile(filepath.Join(store.Dir, "old-1.json"))
	require.NoError(t, err)
	assert.Equal(t, 2, strings.Count(string(raw), `"parent_id"`), "the two rows under a row keep theirs, the category's is gone")
	reloaded, err := store.LoadProjectByID("old-1")
	require.NoError(t, err)
	assert.Equal(t, 5, reloaded.Schema, "the save stamps schema 5")
}

func TestSchemaFollowsNotes(t *testing.T) {
	store := NewStore(t.TempDir())
	project, err := withSamples(t, store, "Noted")
	require.NoError(t, err)
	schemaOnDisk := func() int {
		t.Helper()
		loaded, err := store.LoadProjectByID(project.ID)
		require.NoError(t, err)
		return loaded.Schema
	}

	note, err := domain.NewLine(domain.KindNote, "ask before merging")
	require.NoError(t, err)
	cat := &project.Categories[0]
	cat.InsertTask(0, note)
	require.NoError(t, store.SaveProjectLocked(project))
	assert.Equal(t, 4, schemaOnDisk(), "a note needs schema 4")
	loaded, err := store.LoadProjectByID(project.ID)
	require.NoError(t, err)
	assert.True(t, loaded.Categories[0].Tasks[0].IsNote(), "a note reads back as a note")

	cat.Tasks = cat.Tasks[1:]
	require.NoError(t, store.SaveProjectLocked(project))
	assert.Equal(t, 1, schemaOnDisk(), "without a note the file drops back")
}

func TestLoadRepairsNesting(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	raw := `{"schema":2,"id":"nest-1","name":"N","created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-01T00:00:00Z","categories":[
	  {"id":"c1","name":"C","created_at":"2024-01-01T00:00:00Z","tasks":[
	    {"id":"a","title":"A","status":"todo","created_at":"x","updated_at":"x"},
	    {"id":"b","title":"B","status":"todo","created_at":"x","updated_at":"x"},
	    {"id":"a1","parent_id":"a","title":"A1","status":"todo","created_at":"x","updated_at":"x"},
	    {"id":"o","parent_id":"gone","title":"O","status":"todo","created_at":"x","updated_at":"x"}
	  ]}]}`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "nest-1.json"), []byte(raw), 0o644))

	project, err := store.LoadProjectByID("nest-1")
	require.NoError(t, err)
	tasks := project.Categories[0].Tasks
	var got []string
	for _, task := range tasks {
		got = append(got, task.ID+":"+task.ParentID)
	}
	assert.Equal(t, []string{"a:", "a1:a", "b:", "o:"}, got)
}

// A file written before versioning existed has no schema field; it must load
// as version 1 and gain the field on its next save.
func TestSchemaLegacyFileLoadsAndMigrates(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	legacy := `{"id":"legacy-1","name":"Old","created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-01T00:00:00Z","categories":[]}`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "legacy-1.json"), []byte(legacy), 0o644))

	project, err := store.LoadProjectByID("legacy-1")
	require.NoError(t, err)
	assert.Zero(t, project.Schema, "legacy file carries no schema before a save")

	require.NoError(t, store.SaveProjectLocked(project))
	migrated, err := store.LoadProjectByID("legacy-1")
	require.NoError(t, err)
	assert.Equal(t, 1, migrated.Schema)
}

func TestSchemaThreeFileLoadsAndDropsReleasedAt(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	shipped := `{"schema":3,"id":"ship-1","name":"Old","created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-01T00:00:00Z","categories":[
	  {"id":"c1","name":"v0.9.0","created_at":"2024-01-01T00:00:00Z","released_at":"2026-09-12T16:20:00Z","tasks":[]}]}`
	path := filepath.Join(tmpDir, "ship-1.json")
	require.NoError(t, os.WriteFile(path, []byte(shipped), 0o644))

	project, err := store.LoadProjectByID("ship-1")
	require.NoError(t, err)
	require.NoError(t, store.SaveProjectLocked(project))

	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "released_at")
	saved, err := store.LoadProjectByID("ship-1")
	require.NoError(t, err)
	assert.Equal(t, 1, saved.Schema)
}

func TestLoadDropsEstimatesOnSave(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	old := `{"schema":4,"id":"est-1","name":"Old","created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-01T00:00:00Z","categories":[
	  {"id":"c1","name":"Work","created_at":"2024-01-01T00:00:00Z","estimate_minutes":480,"tasks":[
	    {"id":"a","title":"A","status":"todo","created_at":"x","updated_at":"x","estimate_minutes":90}]}]}`
	path := filepath.Join(tmpDir, "est-1.json")
	require.NoError(t, os.WriteFile(path, []byte(old), 0o644))

	project, err := store.LoadProjectByID("est-1")
	require.NoError(t, err)
	require.Equal(t, "A", project.Categories[0].Tasks[0].Title)
	require.NoError(t, store.SaveProjectLocked(project))

	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "estimate_minutes")
}

// A half-upgraded machine sharing a data directory must refuse a file from a
// newer binary instead of rewriting it through an older format.
func TestSchemaTooNewRefused(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	future := `{"schema":99,"id":"future-1","name":"Future","created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-01T00:00:00Z","categories":[]}`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "future-1.json"), []byte(future), 0o644))

	_, err := store.LoadProjectByID("future-1")
	require.ErrorIs(t, err, domain.ErrSchemaTooNew)
	assert.Contains(t, err.Error(), "future-1.json", "error must name the file")

	_, err = store.ListProjects()
	require.ErrorIs(t, err, domain.ErrSchemaTooNew)
}

func TestListProjects_SkipsStrays(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	project, err := store.CreateProject("Live")
	require.NoError(t, err)

	conflict := filepath.Join(tmpDir, project.ID+".sync-conflict-20260921-203208-ICE5FOT.json")
	require.NoError(t, os.WriteFile(conflict, []byte("not json"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "renamed.json"), []byte(`{"id":"original","name":"Copy"}`), 0o644))

	projects, err := store.ListProjects()
	require.NoError(t, err)
	require.Len(t, projects, 1)
	assert.Equal(t, project.ID, projects[0].ID)

	got, err := os.ReadFile(conflict)
	require.NoError(t, err)
	assert.Equal(t, "not json", string(got), "the conflict file is left as it was")
}

func TestLoadProjectByID_RejectsMismatchedID(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "renamed.json"), []byte(`{"id":"original","name":"Copy"}`), 0o644))

	_, err := store.LoadProjectByID("renamed")
	assert.ErrorIs(t, err, ErrProjectNotFound)
}

func TestLoadReadsADiamondTagAsItsDot(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	raw := `{"id":"tags-1","name":"T","created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-01T00:00:00Z","categories":[
	  {"id":"c1","name":"C","created_at":"2024-01-01T00:00:00Z","tasks":[
	    {"id":"a","title":"A","status":"todo","tag_color":"magenta-diamond","created_at":"x","updated_at":"x"}
	  ]}]}`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "tags-1.json"), []byte(raw), 0o644))

	project, err := store.LoadProjectByID("tags-1")
	require.NoError(t, err)
	assert.Equal(t, domain.TagMagenta, project.Categories[0].Tasks[0].TagColor)
}

func TestLoadReadsLegacyMediumAsMissingAndSavesNone(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(tmpDir)
	require.NoError(t, store.Ensure())

	raw := `{"id":"prio-1","name":"P","created_at":"2024-01-01T00:00:00Z","updated_at":"2024-01-01T00:00:00Z","categories":[
	  {"id":"c1","name":"C","created_at":"2024-01-01T00:00:00Z","tasks":[
	    {"id":"a","title":"A","status":"todo","priority":"medium","created_at":"x","updated_at":"x"},
	    {"id":"b","title":"B","status":"todo","created_at":"x","updated_at":"x"},
	    {"id":"c","title":"C","status":"todo","priority":"high","created_at":"x","updated_at":"x"}
	  ]}]}`
	path := filepath.Join(tmpDir, "prio-1.json")
	require.NoError(t, os.WriteFile(path, []byte(raw), 0o644))

	project, err := store.LoadProjectByID("prio-1")
	require.NoError(t, err)
	tasks := project.Categories[0].Tasks
	assert.Equal(t, []string{domain.PriorityMedium, domain.PriorityMedium, domain.PriorityHigh}, []string{tasks[0].Priority, tasks[1].Priority, tasks[2].Priority})

	require.NoError(t, store.SaveProjectLocked(project))
	saved, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotContains(t, string(saved), `"medium"`)
	assert.Contains(t, string(saved), `"high"`)
}

func TestNewProjectsStartEmpty(t *testing.T) {
	store := NewStore(t.TempDir())
	require.NoError(t, store.Ensure())
	first, err := store.InitDefault()
	require.NoError(t, err)
	assert.Equal(t, "Default", first.Name)
	assert.Empty(t, first.Categories)
	next, err := store.CreateProject("Next")
	require.NoError(t, err)
	assert.Empty(t, next.Categories)
	loaded, err := store.LoadProjectByID(next.ID)
	require.NoError(t, err)
	assert.Empty(t, loaded.Categories)
}

// withSamples creates a project holding two categories of two tasks each, as tests expect rows to exist.
func withSamples(t *testing.T, s *Store, name string) (domain.Project, error) {
	t.Helper()
	p, err := s.CreateProject(name)
	if err != nil {
		return p, err
	}
	p.Categories = sampleCategories(t)
	require.NoError(t, s.SaveProjectLocked(p))
	return s.LoadProjectByID(p.ID)
}

func sampleCategories(t *testing.T) []domain.Category {
	t.Helper()
	var cats []domain.Category
	for _, name := range []string{"Feature", "Fix"} {
		c, err := domain.NewCategory(name)
		require.NoError(t, err)
		for _, title := range []string{name + " one", name + " two"} {
			task, err := domain.NewTask(title)
			require.NoError(t, err)
			c.AddTask(task)
		}
		cats = append(cats, c)
	}
	return cats
}
