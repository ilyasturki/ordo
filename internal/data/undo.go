package data

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/fsutil"
)

const undoKept = 20

var (
	ErrNothingToUndo = errors.New("nothing to undo")
	ErrChangedSince  = errors.New("changed since that write")
)

// undoEntry is one write of a Store with Change set. Before is nil for a create, After empty for a delete.
type undoEntry struct {
	What   string `json:"what"`
	After  string `json:"after,omitempty"`
	Before []byte `json:"before,omitempty"`
}

type Undone struct {
	What string
	// Project is what the undo left, or the deleted project when it undid a create.
	Project domain.Project
	Removed bool
	Left    int
}

// Outside projects/ so it never syncs, like the write log.
func (s *Store) undoDir(id string) string {
	return filepath.Join(filepath.Dir(s.Dir), "undo", id)
}

// undoStack is the sequence numbers of id's entries, oldest first.
func (s *Store) undoStack(id string) []int {
	entries, err := os.ReadDir(s.undoDir(id))
	if err != nil {
		return nil
	}
	var seqs []int
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok {
			continue
		}
		if n, err := strconv.Atoi(name); err == nil {
			seqs = append(seqs, n)
		}
	}
	slices.Sort(seqs)
	return seqs
}

func (s *Store) undoPath(id string, seq int) string {
	return filepath.Join(s.undoDir(id), fmt.Sprintf("%09d.json", seq))
}

func (s *Store) readUndo(id string, seq int) (undoEntry, error) {
	var e undoEntry
	raw, err := os.ReadFile(s.undoPath(id, seq))
	if err != nil {
		return e, err
	}
	return e, json.Unmarshal(raw, &e)
}

// leaves reports whether current, nil for no file, is what the entry's write left.
func (e undoEntry) leaves(current []byte) bool {
	if current == nil || e.After == "" {
		return current == nil && e.After == ""
	}
	return StampOf(current) == e.After
}

// record runs under the project flock, after the write landed: an entry that fails to
// land leaves the file differing from the last one, so Undo refuses rather than guesses.
func (s *Store) record(id string, before, after []byte) {
	if s.Change == "" {
		return
	}
	e := undoEntry{What: s.Change, Before: before}
	if after != nil {
		e.After = StampOf(after)
	}
	raw, err := json.Marshal(e)
	if err != nil || os.MkdirAll(s.undoDir(id), 0o755) != nil {
		return
	}
	stack := s.undoStack(id)
	next := 1
	if len(stack) > 0 {
		next = stack[len(stack)-1] + 1
	}
	if fsutil.WriteAtomic(s.undoPath(id, next), raw, 0o644) != nil {
		return
	}
	for len(stack) >= undoKept {
		_ = os.Remove(s.undoPath(id, stack[0]))
		stack = stack[1:]
	}
}

// HasUndo reports whether a recorded write of id is left to take back.
func (s *Store) HasUndo(id string) bool {
	return domain.ValidateID(id) == nil && len(s.undoStack(id)) > 0
}

// Undo takes back the last recorded write of id, only if the file is still what that write left.
func (s *Store) Undo(id string) (Undone, error) {
	if domain.ValidateID(id) != nil {
		return Undone{}, ErrProjectNotFound
	}
	g, err := s.acquireGlobalLock()
	if err != nil {
		return Undone{}, err
	}
	defer g.Close()
	f, err := s.acquireProjectLock(id)
	if err != nil {
		return Undone{}, err
	}
	defer f.Close()

	stack := s.undoStack(id)
	if len(stack) == 0 {
		return Undone{}, ErrNothingToUndo
	}
	top := stack[len(stack)-1]
	e, err := s.readUndo(id, top)
	if err != nil {
		return Undone{}, fmt.Errorf("reading the undo history: %w", err)
	}
	out := Undone{What: e.What, Left: len(stack) - 1}

	var current []byte
	unchanged := func() error {
		raw, err := os.ReadFile(s.projectPath(id))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			raw = nil
		case err != nil:
			return err
		}
		if !e.leaves(raw) {
			return ErrChangedSince
		}
		current = raw
		return nil
	}
	if err := unchanged(); err != nil {
		return out, err
	}

	if e.Before == nil {
		if out.Project, err = decodeProject(current, id); err != nil {
			return out, err
		}
		out.Removed = true
		change := s.Change
		s.Change = ""
		err = s.removeProject(id)
		s.Change = change
		if err != nil {
			return out, err
		}
	} else {
		if out.Project, err = decodeProject(e.Before, id); err != nil {
			return out, err
		}
		if err := s.checkProjectNameAvailableLocked(out.Project.Name, id); err != nil {
			return out, fmt.Errorf("another project is named %q now: %w", out.Project.Name, err)
		}
		change := s.Change
		s.Change = ""
		err = s.saveBytes(id, e.Before, unchanged)
		s.Change = change
		if err != nil {
			return out, err
		}
	}
	return out, os.Remove(s.undoPath(id, top))
}

// DeletedProject is the ID of the project a recorded delete removed, matched by ID or name,
// the latest delete when several match.
func (s *Store) DeletedProject(selector string) (string, bool) {
	entries, err := os.ReadDir(filepath.Join(filepath.Dir(s.Dir), "undo"))
	if err != nil {
		return "", false
	}
	needle := domain.NormalizeName(selector)
	found, at := "", time.Time{}
	for _, dir := range entries {
		id := dir.Name()
		stack := s.undoStack(id)
		if len(stack) == 0 || domain.ValidateID(id) != nil || s.projectExists(id) {
			continue
		}
		e, err := s.readUndo(id, stack[len(stack)-1])
		if err != nil || e.After != "" || e.Before == nil {
			continue
		}
		p, err := decodeProject(e.Before, id)
		if err != nil || (!strings.EqualFold(id, selector) && domain.NormalizeName(p.Name) != needle) {
			continue
		}
		info, err := os.Stat(s.undoPath(id, stack[len(stack)-1]))
		if err == nil && info.ModTime().After(at) {
			found, at = id, info.ModTime()
		}
	}
	return found, found != ""
}
