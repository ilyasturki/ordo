package data

import (
	"bytes"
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
	ErrNothingToUndo     = errors.New("nothing to undo")
	ErrChangedSince      = errors.New("changed since that write")
	ErrHistoryUnreadable = errors.New("the undo history can't be read")
)

// undoEntry is one write of a Store with Change set. Before is nil for a create, After empty for a delete.
type undoEntry struct {
	What    string      `json:"what"`
	Command string      `json:"command,omitempty"`
	After   string      `json:"after,omitempty"`
	Before  []byte      `json:"before,omitempty"`
	Folder  *undoFolder `json:"folder,omitempty"`
}

// undoFolder is the folder a create or a delete ran in, and the project it was linked to then.
type undoFolder struct {
	Dir     string `json:"dir"`
	Project string `json:"project,omitempty"`
}

type Undone struct {
	What string
	// Project is what the undo left, or the deleted project when it undid a create.
	Project domain.Project
	Removed bool
	Left    int
	// Relinked is the folder whose link the undo put back, and Linked the project it now names.
	Relinked, Linked string
	// Stuck is why the entry just taken back is still on file.
	Stuck error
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
	err = json.Unmarshal(raw, &e)
	if err == nil && e.What == "" {
		err = errors.New("it names no change")
	}
	return e, err
}

// Past is a project as it was before one recorded write of Command.
type Past struct {
	Command string
	Project domain.Project
}

// History is what id's recorded writes replaced, oldest first, leaving out what can't be read.
func (s *Store) History(id string) []Past {
	var past []Past
	for _, seq := range s.undoStack(id) {
		e, err := s.readUndo(id, seq)
		if err != nil || e.Before == nil {
			continue
		}
		if p, err := decodeProject(e.Before, id); err == nil {
			past = append(past, Past{e.Command, p})
		}
	}
	return past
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
	if err := s.keepUndo(id, before, after); err != nil && s.Unrecorded != nil {
		s.Unrecorded(err)
	}
}

func (s *Store) keepUndo(id string, before, after []byte) error {
	e := undoEntry{What: s.Change, Command: s.Command, Before: before}
	if after != nil {
		e.After = StampOf(after)
	}
	if s.Folder != "" && (before == nil || after == nil) {
		e.Folder = &undoFolder{s.Folder, s.directoryProject(s.Folder)}
	}
	raw, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.undoDir(id), 0o755); err != nil {
		return err
	}
	stack := s.undoStack(id)
	next := 1
	if len(stack) > 0 {
		next = stack[len(stack)-1] + 1
	}
	if err := fsutil.WriteAtomic(s.undoPath(id, next), raw, 0o644); err != nil {
		return err
	}
	for len(stack) >= undoKept {
		_ = os.Remove(s.undoPath(id, stack[0]))
		stack = stack[1:]
	}
	return nil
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

	read := func() ([]byte, error) {
		raw, err := os.ReadFile(s.projectPath(id))
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return raw, err
	}
	current, err := read()
	if err != nil {
		return Undone{}, err
	}
	var (
		e     undoEntry
		top   int
		stack = s.undoStack(id)
	)
	for {
		if len(stack) == 0 {
			return Undone{}, ErrNothingToUndo
		}
		top = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if e, err = s.readUndo(id, top); err != nil {
			return Undone{}, fmt.Errorf("%w: %s: %w", ErrHistoryUnreadable, s.undoPath(id, top), err)
		}
		// An entry taken back before, which couldn't be removed then, is passed over.
		if e.leaves(current) || (current == nil) != (e.Before == nil) || !bytes.Equal(current, e.Before) {
			break
		}
		_ = os.Remove(s.undoPath(id, top))
	}
	out := Undone{What: e.What}
	for _, seq := range slices.Backward(stack) {
		if _, err := s.readUndo(id, seq); err != nil {
			break
		}
		out.Left++
	}

	unchanged := func() error {
		raw, err := read()
		if err != nil {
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
	s.relink(&out, id, e)
	out.Stuck = os.Remove(s.undoPath(id, top))
	return out, nil
}

// relink puts back the link a taken back create or delete had changed in its folder.
func (s *Store) relink(out *Undone, id string, e undoEntry) {
	f := e.Folder
	if f == nil {
		return
	}
	now := s.directoryProject(f.Dir)
	want := now
	switch {
	case out.Removed && now == id:
		want = f.Project
	case e.After == "" && f.Project == id && !s.projectExists(now):
		want = id
	}
	if want == now {
		return
	}
	if _, err := s.mergeLink(f.Dir, want, false); err == nil {
		out.Relinked, out.Linked = f.Dir, want
	}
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
