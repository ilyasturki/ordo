package data

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/ilyasturki/ordo/internal/domain"
)

// ProjectSummary is what the project pickers show of a project.
type ProjectSummary struct {
	ID         string
	Name       string
	Group      string
	Pinned     bool
	UpdatedAt  string
	Open       int
	InProgress int
}

// summaryDecodes counts the files decoded, for tests.
var summaryDecodes atomic.Int64

type summaryKey struct {
	size  int64
	mtime int64
	ino   uint64
}

type summaryEntry struct {
	key     summaryKey
	summary ProjectSummary
}

type summaryCache struct {
	mu      sync.Mutex
	entries map[string]summaryEntry
}

type summaryFile struct {
	Schema     int          `json:"schema"`
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	Group      string       `json:"group"`
	Pinned     bool         `json:"pinned"`
	UpdatedAt  string       `json:"updated_at"`
	Tasks      []summaryRow `json:"tasks"`
	Categories []struct {
		Tasks []summaryRow `json:"tasks"`
	} `json:"categories"`
}

type summaryRow struct {
	Status string `json:"status"`
	Kind   string `json:"kind"`
}

// ProjectSummaries lists every project's summary, sorted by name. Unchanged files
// (same size, mtime and inode) are served from memory, so only a file changed on disk is decoded.
// A file that can't be read is left out and reported in the error, beside the rest of the list.
func (s *Store) ProjectSummaries() ([]ProjectSummary, error) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return []ProjectSummary{}, nil
		}
		return nil, err
	}
	s.summaries.mu.Lock()
	defer s.summaries.mu.Unlock()
	if s.summaries.entries == nil {
		s.summaries.entries = make(map[string]summaryEntry)
	}
	seen := make(map[string]bool, len(entries))
	out := make([]ProjectSummary, 0, len(entries))
	var bad []error
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		id, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || domain.ValidateID(id) != nil {
			continue
		}
		seen[id] = true
		summary, err := s.summaryOf(id)
		if err != nil {
			bad = append(bad, err)
			continue
		}
		if summary.ID != id {
			continue
		}
		out = append(out, summary)
	}
	for id := range s.summaries.entries {
		if !seen[id] {
			delete(s.summaries.entries, id)
		}
	}
	sortSummaries(out)
	return out, errors.Join(bad...)
}

func (s *Store) summaryOf(id string) (ProjectSummary, error) {
	path := s.projectPath(id)
	f, err := os.Open(path)
	if err != nil {
		delete(s.summaries.entries, id)
		return ProjectSummary{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return ProjectSummary{}, err
	}
	key := summaryKey{size: info.Size(), mtime: info.ModTime().UnixNano()}
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		key.ino = st.Ino
	}
	if cached, ok := s.summaries.entries[id]; ok && cached.key == key {
		return cached.summary, nil
	}
	raw, err := io.ReadAll(f)
	if err != nil {
		return ProjectSummary{}, err
	}
	summaryDecodes.Add(1)
	summary, err := decodeSummary(raw, id+".json")
	if err != nil {
		delete(s.summaries.entries, id)
		return ProjectSummary{}, err
	}
	s.summaries.entries[id] = summaryEntry{key: key, summary: summary}
	return summary, nil
}

func decodeSummary(raw []byte, name string) (ProjectSummary, error) {
	var file summaryFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return ProjectSummary{}, fmt.Errorf("%s: %w", name, err)
	}
	if file.Schema > domain.ProjectSchemaVersion {
		return ProjectSummary{}, fmt.Errorf("%s: schema version %d, this build reads up to %d: %w",
			name, file.Schema, domain.ProjectSchemaVersion, domain.ErrSchemaTooNew)
	}
	summary := ProjectSummary{
		ID:        domain.StripControl(file.ID, false),
		Name:      domain.StripControl(file.Name, false),
		Group:     file.Group,
		Pinned:    file.Pinned,
		UpdatedAt: domain.StripControl(file.UpdatedAt, false),
	}
	rows := file.Tasks
	for _, c := range file.Categories {
		rows = append(rows, c.Tasks...)
	}
	for _, t := range rows {
		if domain.StripControl(t.Kind, false) != "" {
			continue
		}
		switch domain.StripControl(t.Status, false) {
		case domain.StatusCompleted, domain.StatusCancelled:
		case domain.StatusInProgress:
			summary.Open++
			summary.InProgress++
		default:
			summary.Open++
		}
	}
	return summary, nil
}

func sortSummaries(list []ProjectSummary) {
	slices.SortFunc(list, func(a, b ProjectSummary) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
}
