package data

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
)

type seedFile struct {
	ID         string `json:"id"`
	Categories []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		ParentID string `json:"parent_id"`
		Pinned   bool   `json:"pinned"`
		Tasks    []struct {
			ID    string `json:"id"`
			Kind  string `json:"kind"`
			Title string `json:"title"`
		} `json:"tasks"`
	} `json:"categories"`
}

func TestCommittedSchema5SeedsLoadAndSaveAsSchema6WithEveryRow(t *testing.T) {
	root := filepath.Join("..", "..")
	var paths []string
	for _, pattern := range []string{"testdata/vhs/*.json", "testdata/native/*.json", "assets/demo/*.json"} {
		found, err := filepath.Glob(filepath.Join(root, pattern))
		require.NoError(t, err)
		paths = append(paths, found...)
	}
	require.NotEmpty(t, paths)

	for _, path := range paths {
		raw, err := os.ReadFile(path)
		require.NoError(t, err)
		var seed seedFile
		require.NoError(t, json.Unmarshal(raw, &seed))
		if seed.ID == "" || len(seed.Categories) == 0 {
			continue
		}
		t.Run(filepath.ToSlash(path), func(t *testing.T) {
			dir := t.TempDir()
			store := NewStore(filepath.Join(dir, "projects"))
			require.NoError(t, store.Ensure())
			require.NoError(t, os.WriteFile(filepath.Join(store.Dir, seed.ID+".json"), raw, 0o644))

			p, err := store.LoadProjectByID(seed.ID)
			require.NoError(t, err)
			have := map[string]domain.Task{}
			for _, row := range p.Tasks {
				have[row.ID] = row
			}
			subs := map[string]bool{}
			for _, c := range seed.Categories {
				if c.ParentID != "" {
					subs[c.ID] = true
				}
			}
			for _, c := range seed.Categories {
				head, ok := have[c.ID]
				require.True(t, ok, "category %s is a row", c.ID)
				assert.True(t, head.IsNote(), "category %s is a note", c.ID)
				assert.True(t, strings.HasPrefix(head.Title, strings.TrimSpace(c.Name)) || strings.TrimSpace(c.Name) == "", c.Name)
				assert.Equal(t, c.Pinned && c.ParentID == "", head.Pinned, "the pin of %s", c.Name)
				for _, row := range c.Tasks {
					if subs[c.ID] && row.Kind == domain.KindSeparator && row.Title == "" {
						continue
					}
					_, ok := have[row.ID]
					assert.True(t, ok, "row %s of %s survives", row.ID, c.Name)
				}
			}

			require.NoError(t, store.SaveProjectLocked(p))
			written, err := os.ReadFile(filepath.Join(store.Dir, seed.ID+".json"))
			require.NoError(t, err)
			assert.NotContains(t, string(written), `"categories"`)
			assert.Contains(t, string(written), `"schema": 6`)
			kept, err := os.ReadFile(filepath.Join(dir, "recovery", seed.ID+".schema5.json"))
			require.NoError(t, err)
			assert.Equal(t, string(raw), string(kept))

			again, err := store.LoadProjectByID(seed.ID)
			require.NoError(t, err)
			assert.Equal(t, p.Tasks, again.Tasks)
		})
	}
}
