package data

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"sync"

	"github.com/ilyasturki/ordo/internal/fsutil"
)

// Cursor records which row the TUI was focused on, addressed by stable IDs
// rather than by row index: the list is rebuilt from scratch every session, and
// the CLI may have added or removed rows in between, so an index would point
// at an unrelated task. Kind is a plain string rather than the TUI's
// FocusKind so state.json stays readable and survives a reorder of that enum.
type Cursor struct {
	Kind       string `json:"kind"`
	CategoryID string `json:"category_id,omitempty"`
	TaskID     string `json:"task_id,omitempty"`
}

func (c Cursor) IsZero() bool {
	return c.Kind == ""
}

// Filter is the task filter of one project. A list holds the values to
// keep, any of which matches; a task must match every non-empty list.
// Off keeps the lists but shows every task.
type Filter struct {
	Off        bool     `json:"off,omitempty"`
	Statuses   []string `json:"statuses,omitempty"`
	Priorities []string `json:"priorities,omitempty"`
	Categories []string `json:"categories,omitempty"`
	Tags       []string `json:"tags,omitempty"`
	Sections   []string `json:"sections,omitempty"`
	// PerCategory narrows one category's rows further, keyed by its ID.
	PerCategory map[string]CategoryFilter `json:"per_category,omitempty"`
}

// CategoryFilter is a filter that applies to one category only.
type CategoryFilter struct {
	Statuses   []string `json:"statuses,omitempty"`
	Priorities []string `json:"priorities,omitempty"`
	Tags       []string `json:"tags,omitempty"`
}

func (f CategoryFilter) IsZero() bool {
	return len(f.Statuses) == 0 && len(f.Priorities) == 0 && len(f.Tags) == 0
}

func (f Filter) IsZero() bool {
	return len(f.Statuses) == 0 && len(f.Priorities) == 0 && len(f.Categories) == 0 && len(f.Tags) == 0 && len(f.Sections) == 0 &&
		len(f.PerCategory) == 0
}

type State struct {
	// Older builds kept these three here: Load moves them to projects/, and nothing writes them any more.
	DirectoryProjects map[string]string   `json:"directory_projects,omitempty"`
	FoldedCategories  map[string][]string `json:"folded_categories,omitempty"`
	Filters           map[string]Filter   `json:"filters,omitempty"`

	LastOpened map[string]string `json:"last_opened,omitempty"`
	Cursors    map[string]Cursor `json:"cursors,omitempty"`
	// Boards lists the projects this device shows as a board.
	Boards map[string]bool `json:"boards,omitempty"`
}

// StateRepository abstracts persistence of UI state. Implemented by *StateManager.
type StateRepository interface {
	GetProjectForDir() string
	SetProjectForDir(id string) error
	UnlinkDir() (string, error)
	GetLastOpened() map[string]string
	SetLastOpened(projectID, at string) error
	DeleteLastOpened(projectID string) error
	GetFoldedCategories(projectID string) []string
	SetFoldedCategories(projectID string, categoryIDs []string) error
	GetCursor(projectID string) Cursor
	SetCursor(projectID string, cursor Cursor) error
	DeleteCursor(projectID string) error
	GetBoard(projectID string) bool
	SetBoard(projectID string, on bool) error
	GetFilter(projectID string) Filter
	SetFilter(projectID string, filter Filter) error
	ViewChanged(projectID string) bool
}

// StateManager reads and writes state.json, and the view files and directory links
// beside the projects. Multiple processes may share that
// file — the TUI, the CLI, a second TUI on the same data dir — and every save
// rewrites it whole, so writes go through update: reload, apply, save.
//
// A writer started with StartWriter takes the TUI's writes off its event loop:
// each setter queues its change and returns, one goroutine lands the queue, and
// the getters read the file with the queued changes laid over it. Without one
// the setters write before they return, which is what the CLI wants.
//
// mu guards the in-memory fields and is never held across I/O: the event loop
// takes it on every key. ioMu serializes the read-modify-write of state.json
// among goroutines, and the event loop never takes it.
type StateManager struct {
	mu         sync.Mutex
	ioMu       sync.Mutex
	path       string
	currentDir string
	state      State
	views      *Store

	watchedView string
	viewWatch   *FileWatch
	viewOutside bool

	writer   *stateWriter
	pending  stateQueue
	inflight stateQueue
	busy     bool
	idle     *sync.Cond
}

var _ StateRepository = (*StateManager)(nil)

// stateQueue holds changes not yet on disk: a view change per project, coalesced
// field by field, and the state.json edits in the order they were made.
type stateQueue struct {
	views map[string]ViewChange
	state []func(*State) bool
}

func (q stateQueue) empty() bool { return len(q.views) == 0 && len(q.state) == 0 }

func (q *stateQueue) addView(id string, change ViewChange) {
	if q.views == nil {
		q.views = make(map[string]ViewChange)
	}
	held := q.views[id]
	if change.Folds != nil {
		held.Folds = change.Folds
	}
	if change.Filter != nil {
		held.Filter = change.Filter
	}
	q.views[id] = held
}

type stateWriter struct {
	wake chan struct{}
	done chan struct{}
}

// NewStateManager creates a state manager that persists to <stateDir>/state.json,
// with the view files and directory links in <stateDir>/projects.
// currentDir is the working directory that owns the linked project; pass "" for no directory.
func NewStateManager(stateDir, currentDir string) *StateManager {
	m := &StateManager{
		path:       filepath.Join(stateDir, "state.json"),
		currentDir: currentDir,
		views:      NewStore(filepath.Join(stateDir, "projects")),
	}
	m.idle = sync.NewCond(&m.mu)
	return m
}

// StartWriter moves the setters' disk writes onto a goroutine of their own. Call
// Close to land what is queued and stop it.
func (m *StateManager) StartWriter() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.writer != nil {
		return
	}
	w := &stateWriter{wake: make(chan struct{}, 1), done: make(chan struct{})}
	m.writer = w
	go m.runWriter(w)
}

// Flush returns once every change queued so far is on disk or has failed.
func (m *StateManager) Flush() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for m.busy || !m.pending.empty() {
		m.idle.Wait()
	}
}

// Close lands the queue and stops the writer; setters write directly afterwards.
func (m *StateManager) Close() {
	m.mu.Lock()
	w := m.writer
	m.mu.Unlock()
	if w == nil {
		return
	}
	m.Flush()
	m.mu.Lock()
	m.writer = nil
	m.mu.Unlock()
	close(w.wake)
	<-w.done
}

func (m *StateManager) runWriter(w *stateWriter) {
	defer close(w.done)
	for range w.wake {
		m.mu.Lock()
		batch := m.pending
		m.pending, m.inflight, m.busy = stateQueue{}, batch, true
		m.mu.Unlock()

		m.land(batch)

		m.mu.Lock()
		m.inflight, m.busy = stateQueue{}, false
		m.idle.Broadcast()
		m.mu.Unlock()
	}
}

// land writes a batch. A failed write is dropped: the queued setters had nobody left to tell.
func (m *StateManager) land(batch stateQueue) {
	for id, change := range batch.views {
		_ = m.writeViewNow(id, change)
	}
	if len(batch.state) > 0 {
		_ = m.update(func(s *State) bool {
			changed := false
			for _, edit := range batch.state {
				if edit(s) {
					changed = true
				}
			}
			return changed
		})
	}
}

// queueView returns false when no writer runs, and the caller writes itself.
func (m *StateManager) queueView(id string, change ViewChange) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.writer == nil {
		return false
	}
	m.pending.addView(id, change)
	m.wake()
	return true
}

func (m *StateManager) queueState(edit func(*State) bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.writer == nil {
		return false
	}
	m.pending.state = append(m.pending.state, edit)
	m.wake()
	return true
}

func (m *StateManager) wake() {
	select {
	case m.writer.wake <- struct{}{}:
	default:
	}
}

// edit runs fn on state.json now, or queues it for the writer.
func (m *StateManager) edit(fn func(*State) bool) error {
	if m.queueState(fn) {
		return nil
	}
	return m.update(fn)
}

func (m *StateManager) Load() error {
	m.ioMu.Lock()
	defer m.ioMu.Unlock()
	st, err := m.read()
	if err != nil {
		return err
	}
	m.migrate(&st)
	m.remember(st)
	return nil
}

// migrate moves what older builds kept in state.json. The file is saved last, so a
// crash on the way repeats the move; an entry that can't move yet, for a project
// not on disk or a write that failed, waits for the next start.
func (m *StateManager) migrate(s *State) {
	if len(s.DirectoryProjects)+len(s.FoldedCategories)+len(s.Filters) == 0 {
		return
	}
	ids := make(map[string]bool)
	for id := range s.FoldedCategories {
		ids[id] = true
	}
	for id := range s.Filters {
		ids[id] = true
	}
	moved := false
	for id := range ids {
		if !m.views.HasProject(id) || m.views.seedView(id, View{Folds: s.FoldedCategories[id], Filter: s.Filters[id]}) != nil {
			continue
		}
		delete(s.FoldedCategories, id)
		delete(s.Filters, id)
		moved = true
	}
	for dir, id := range s.DirectoryProjects {
		// "" came from a last_project_id of long ago: no directory ever read it.
		if dir != "" {
			if _, err := m.views.mergeLink(dir, id, true); err != nil {
				continue
			}
		}
		delete(s.DirectoryProjects, dir)
		moved = true
	}
	if moved {
		_ = m.write(*s)
	}
}

// read parses state.json without taking any lock. On any error the caller keeps
// what it had, so a transient read failure degrades to stale data rather than to empty data.
func (m *StateManager) read() (State, error) {
	data, err := os.ReadFile(m.path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return State{}, nil
		}
		return State{}, err
	}
	var fresh State
	if err := json.Unmarshal(data, &fresh); err != nil {
		return State{}, err
	}
	return fresh, nil
}

func (m *StateManager) remember(s State) {
	m.mu.Lock()
	m.state = s
	m.mu.Unlock()
}

// fresh is the file as it is now with the queued edits laid over it, the way the next write will leave it.
func (m *StateManager) fresh() State {
	st, err := m.read()
	m.mu.Lock()
	defer m.mu.Unlock()
	if err != nil {
		st = m.state
		st.LastOpened, st.Cursors = maps.Clone(st.LastOpened), maps.Clone(st.Cursors)
	}
	for _, edit := range m.inflight.state {
		edit(&st)
	}
	for _, edit := range m.pending.state {
		edit(&st)
	}
	return st
}

func (m *StateManager) Save() error {
	m.ioMu.Lock()
	defer m.ioMu.Unlock()
	m.mu.Lock()
	st := m.state
	m.mu.Unlock()
	return m.write(st)
}

// write puts s on disk whole. Callers hold ioMu.
func (m *StateManager) write(s State) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(m.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	// Same atomic write the project store uses. state.json is rewritten whole on
	// every cursor move and project switch, so a crash mid-write would truncate
	// it and lose the cursors and the open times — cheap to prevent, and
	// the projects beside it already get this treatment.
	return fsutil.WriteAtomic(m.path, data, 0o644)
}

// update re-reads state.json, applies fn to the fresh state, and writes it back
// when fn reports a change. The reload is what keeps two processes from
// clobbering each other: without it, a save built from a cache loaded at
// startup would drop keys another process wrote in the meantime, because each
// save rewrites the entire file.
func (m *StateManager) update(fn func(*State) bool) error {
	m.ioMu.Lock()
	defer m.ioMu.Unlock()
	st, err := m.read()
	if err != nil {
		return err
	}
	changed := fn(&st)
	m.remember(st)
	if !changed {
		return nil
	}
	return m.write(st)
}

// GetProjectForDir returns the project ID owned by the manager's current
// directory, or "" if none is linked.
func (m *StateManager) GetProjectForDir() string {
	if m.currentDir == "" {
		return ""
	}
	return m.views.directoryProject(m.currentDir)
}

// SetProjectForDir links the manager's current directory to the given project ID.
func (m *StateManager) SetProjectForDir(id string) error {
	if m.currentDir == "" {
		return nil
	}
	_, err := m.views.mergeLink(m.currentDir, id, false)
	return err
}

// UnlinkDir removes the link for the manager's current directory. Returns the
// previously linked project ID (empty if none was linked).
func (m *StateManager) UnlinkDir() (string, error) {
	if m.currentDir == "" {
		return "", nil
	}
	return m.views.mergeLink(m.currentDir, "", false)
}

// GetLastOpened re-reads state.json first: another TUI
// may have opened a project since this manager last loaded. The values are
// RFC 3339 timestamps, the format of a project's updated_at.
func (m *StateManager) GetLastOpened() map[string]string {
	return maps.Clone(m.fresh().LastOpened)
}

func (m *StateManager) SetLastOpened(projectID, at string) error {
	return m.edit(func(s *State) bool {
		if s.LastOpened[projectID] == at {
			return false
		}
		if s.LastOpened == nil {
			s.LastOpened = make(map[string]string)
		}
		s.LastOpened[projectID] = at
		return true
	})
}

func (m *StateManager) DeleteLastOpened(projectID string) error {
	return m.edit(func(s *State) bool {
		if _, ok := s.LastOpened[projectID]; !ok {
			return false
		}
		delete(s.LastOpened, projectID)
		return true
	})
}

// GetFoldedCategories returns the folded category and task IDs for a project.
func (m *StateManager) GetFoldedCategories(projectID string) []string {
	return m.view(projectID).Folds
}

func (m *StateManager) SetFoldedCategories(projectID string, categoryIDs []string) error {
	return m.writeView(projectID, ViewChange{Folds: &categoryIDs})
}

// view is the project's view file with the queued changes laid over it.
func (m *StateManager) view(projectID string) View {
	view, _ := m.views.View(projectID)
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, q := range []stateQueue{m.inflight, m.pending} {
		change, ok := q.views[projectID]
		if !ok {
			continue
		}
		if change.Folds != nil {
			view.Folds = cleanIDs(*change.Folds)
		}
		if change.Filter != nil {
			view.Filter = change.Filter.cleaned()
		}
	}
	return view
}

func (m *StateManager) writeView(projectID string, change ViewChange) error {
	if m.queueView(projectID, change) {
		return nil
	}
	return m.writeViewNow(projectID, change)
}

// writeViewNow sees past its own write, but not past an outside one that landed just
// before it: that one's fields are in the file and not yet on screen. Both checks
// run under the project's lock, so a writer holding it can't land between them.
// A project deleted while it was open gets no file back.
func (m *StateManager) writeViewNow(projectID string, change ViewChange) error {
	lock, err := m.views.acquireProjectLock(projectID)
	if err != nil {
		return err
	}
	defer lock.Close()
	if !m.views.projectExists(projectID) {
		return nil
	}
	m.mu.Lock()
	if m.viewWatch != nil && m.watchedView == projectID && m.viewWatch.Changed() {
		m.viewOutside = true
	}
	m.mu.Unlock()
	err = m.views.mergeViewLocked(projectID, change)
	m.mu.Lock()
	if m.viewWatch != nil && m.watchedView == projectID {
		m.viewWatch.Changed()
	}
	m.mu.Unlock()
	return err
}

// ViewChanged reports, once per version, that another writer changed the project's
// view file. The first call for a project starts watching it from now.
func (m *StateManager) ViewChanged(projectID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.viewWatch == nil || m.watchedView != projectID {
		m.watchedView, m.viewOutside = projectID, false
		m.viewWatch = NewFileWatch(m.views.viewPath(projectID))
		return false
	}
	changed := m.viewWatch.Changed() || m.viewOutside
	m.viewOutside = false
	return changed
}

// GetCursor returns the remembered cursor for a project, or the zero Cursor when
// none is stored. It re-reads state.json first: the TUI
// reads this at project open, and a second TUI instance may have written its own
// cursor since this manager last loaded.
func (m *StateManager) GetCursor(projectID string) Cursor {
	return m.fresh().Cursors[projectID]
}

// SetCursor stores the focused row for a project. A zero Cursor clears the
// entry, so a project left with nothing selected does not pin the next session
// to a row that no longer means anything.
func (m *StateManager) SetCursor(projectID string, cursor Cursor) error {
	return m.edit(func(s *State) bool {
		if cursor.IsZero() {
			if s.Cursors == nil {
				return false
			}
			if _, ok := s.Cursors[projectID]; !ok {
				return false
			}
			delete(s.Cursors, projectID)
			return true
		}
		if s.Cursors == nil {
			s.Cursors = make(map[string]Cursor)
		}
		if s.Cursors[projectID] == cursor {
			return false
		}
		s.Cursors[projectID] = cursor
		return true
	})
}

func (m *StateManager) DeleteCursor(projectID string) error {
	return m.edit(func(s *State) bool {
		if s.Cursors == nil {
			return false
		}
		if _, ok := s.Cursors[projectID]; !ok {
			return false
		}
		delete(s.Cursors, projectID)
		return true
	})
}

func (m *StateManager) GetBoard(projectID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_ = m.load()
	return m.state.Boards[projectID]
}

func (m *StateManager) SetBoard(projectID string, on bool) error {
	return m.update(func(s *State) bool {
		if s.Boards[projectID] == on {
			return false
		}
		if !on {
			delete(s.Boards, projectID)
			return true
		}
		if s.Boards == nil {
			s.Boards = make(map[string]bool)
		}
		s.Boards[projectID] = true
		return true
	})
}

func (m *StateManager) GetFilter(projectID string) Filter {
	return m.view(projectID).Filter
}

// SetFilter writes the whole filter, per_category included even when empty.
func (m *StateManager) SetFilter(projectID string, filter Filter) error {
	if filter.PerCategory == nil {
		filter.PerCategory = map[string]CategoryFilter{}
	}
	return m.writeView(projectID, ViewChange{Filter: &filter})
}
