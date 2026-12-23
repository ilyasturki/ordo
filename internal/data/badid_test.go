package data

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ilyasturki/ordo/internal/domain"
)

// badIDProbes calls each Store method that takes a project ID, and returns an error when it took the bad ID.
var badIDProbes = map[string]func(s *Store, id string) error{
	"LoadProjectByID": func(s *Store, id string) error { return took(s.LoadProjectByID(id)) },
	"LoadProject": func(s *Store, id string) error {
		p, err := s.LoadProject(id)
		if err == nil && p.ID == id {
			return errors.New("loaded the decoy")
		}
		return nil
	},
	"RenameProject": func(s *Store, id string) error { return took(s.RenameProject(id, "Renamed")) },
	"DeleteProject": func(s *Store, id string) error { return refused(s.DeleteProject(id)) },
	"WithProjectLocked": func(s *Store, id string) error {
		called := false
		_, err := s.WithProjectLocked(id, func(p *domain.Project) error { called = true; p.Name = "Edited"; return nil })
		if called {
			return errors.New("ran the edit")
		}
		return refused(err)
	},
	"SaveProjectLocked":  func(s *Store, id string) error { return refused(s.SaveProjectLocked(decoy(id))) },
	"CreateEmptyProject": func(s *Store, id string) error { return took(s.CreateEmptyProject(id, "Created")) },
	"ImportProject": func(s *Store, id string) error {
		p, err := s.ImportProject(decoy(id))
		if err != nil {
			return nil
		}
		if p.ID == id || domain.ValidateID(p.ID) != nil {
			return errors.New("imported under " + p.ID)
		}
		minted, _ := filepath.Glob(filepath.Join(filepath.Dir(s.Dir), "*", p.ID+"*"))
		for _, f := range minted {
			if err := os.Remove(f); err != nil {
				return err
			}
		}
		return nil
	},
	"HasUndo":     func(s *Store, id string) error { return truth(s.HasUndo(id)) },
	"Undo":        func(s *Store, id string) error { return took(s.Undo(id)) },
	"LoadOutside": func(s *Store, id string) error { return took(s.LoadOutside(id)) },
	"WriteRecovery": func(s *Store, id string) error {
		_, err := s.WriteRecovery(decoy(id), "mine")
		return refused(err)
	},
	"HasProject": func(s *Store, id string) error { return truth(s.HasProject(id)) },
	"View": func(s *Store, id string) error {
		_, ok := s.View(id)
		return truth(ok)
	},
	"MergeView": func(s *Store, id string) error {
		folds := []string{"c1"}
		return refused(s.MergeView(id, ViewChange{Folds: &folds}))
	},
	"Stamp":         func(s *Store, id string) error { return truth(s.Stamp(id) != "") },
	"OutsideChange": func(s *Store, id string) error { return truth(s.OutsideChange(id)) },
	"Unsaved": func(s *Store, id string) error {
		s.Refuse(id, errors.New("refused"))
		s.DropUnsaved(id)
		n, err := s.Unsaved(id)
		return truth(n != 0 || err != nil)
	},
}

func took[T any](_ T, err error) error { return refused(err) }

func refused(err error) error {
	if err == nil {
		return errors.New("took it")
	}
	return nil
}

func truth(b bool) error {
	if b {
		return errors.New("answered for it")
	}
	return nil
}

func decoy(id string) domain.Project {
	return domain.Project{ID: id, Name: "Decoy", Tasks: domain.Rows([]domain.Category{{ID: "c1", Name: "Inbox", Tasks: []domain.Task{}}})}
}

// TestEveryStoreMethodRefusesABadID plants a project file where each bad ID's path leads, in the
// data directory or out of it, and checks no method reads it, writes there, or writes anywhere.
func TestEveryStoreMethodRefusesABadID(t *testing.T) {
	ids := []string{"../x", "", "a/b", "..", strings.Repeat("a", domain.MaxIDLen+1)}
	for name, probe := range badIDProbes {
		for _, id := range ids {
			t.Run(name+"/"+id[:min(len(id), 8)], func(t *testing.T) {
				root := t.TempDir()
				s := NewStore(filepath.Join(root, "data"))
				if _, err := s.CreateEmptyProject("p1", "Kept"); err != nil {
					t.Fatal(err)
				}
				path := s.projectPath(id)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				raw, err := json.Marshal(decoy(id))
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, raw, 0o644); err != nil {
					t.Fatal(err)
				}
				was := tree(t, root)
				if err := probe(s, id); err != nil {
					t.Fatalf("%s(%q): %v", name, id, err)
				}
				if now := tree(t, root); !mapsEqual(was, now) {
					t.Fatalf("%s(%q) changed the files:\n%v\nto\n%v", name, id, keys(was), keys(now))
				}
			})
		}
	}
}

func tree(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		files[strings.TrimPrefix(path, root)] = string(raw)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

func keys(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
