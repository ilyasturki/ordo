package domain

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"
	"time"
)

const (
	StatusTodo       = "todo"
	StatusInProgress = "in_progress"
	StatusCompleted  = "completed"
	StatusCancelled  = "cancelled"

	PriorityCritical = "critical"
	PriorityHigh     = "high"
	PriorityMedium   = ""
	PriorityLow      = "low"
	PriorityTrivial  = "trivial"

	// KindSeparator marks a Task that is really a visual divider between tasks
	// within a category. Its Title holds the optional label; Status/Priority/etc.
	// are unused. An absent/empty Kind is an ordinary task.
	KindSeparator = "separator"

	// KindNote marks a line of free text among the tasks: its Title holds the
	// text, never empty, and like a separator it has no status. It nests like a task.
	KindNote = "note"

	// Tag marks are stored as stable names, not ANSI numbers. Each is a hue the
	// terminal theme tracks (red and yellow already mean priority, status and
	// search), drawn as a dot.
	TagGreen   = "green"
	TagBlue    = "blue"
	TagMagenta = "magenta"
	TagCyan    = "cyan"
	// Files, other apps and an older app's queued ops still carry green-diamond
	// and the like; they read as their hue's dot.
	TagDiamondSuffix = "-diamond"
)

// TagColorCycle is the canonical mark order `t` steps through and the single
// source of truth the other tag lists derive from: NextTagColor walks it, and
// the picker and filter build their rows by adding the "no tag" sentinel.
var TagColorCycle = []string{TagGreen, TagBlue, TagMagenta, TagCyan}

// LegacyPriorityMedium is how builds before 0.14.2 wrote medium, apart from a missing priority.
const LegacyPriorityMedium = "medium"

// PriorityOrder lists the levels highest-first; medium is the missing field.
var PriorityOrder = []string{PriorityCritical, PriorityHigh, PriorityMedium, PriorityLow, PriorityTrivial}

var (
	ErrDuplicateCategoryName = errors.New("category name already exists")
	ErrCategoryNotFound      = errors.New("category not found")
	ErrTaskNotFound          = errors.New("task not found")
)

// ProjectSchemaVersion is the newest on-disk project format this binary
// reads, and the one a save stamps. Files written before versioning
// existed carry no schema field and are read as version 1. Bump it when an
// older binary would misread a file, or would lose data by saving it without
// a field it does not know; never reuse a number. 3 was 0.10.0's released_at,
// which later builds read and drop. 5 is the row tree: rows nest at any depth,
// notes too, and sub-categories are gone. 6 is one flat list of rows: a category is a top-level
// note, and a top-level row may be a task too.
const ProjectSchemaVersion = 6

// ErrSchemaTooNew is returned when a project file declares a schema version
// newer than this binary understands. Refusing beats loading: saving through a
// partially-understood format would silently drop the fields the newer version
// added. Callers wrap it with the file's identity.
var ErrSchemaTooNew = errors.New("written by a newer ordo; upgrade ordo to open it")

// Project is stored as a single JSON file.
type Project struct {
	// Schema versions the on-disk format; see ProjectSchemaVersion. Zero means
	// the file predates versioning and is read as version 1. Saves stamp the
	// current version.
	Schema    int    `json:"schema,omitempty"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	Group     string `json:"group,omitempty"`
	Pinned    bool   `json:"pinned,omitempty"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	// Tasks is every row of the project in tree order: a row follows its parent, and a row with no
	// ParentID is top-level.
	Tasks []Task `json:"tasks"`
	// LegacyCategories is the categories of a file older than schema 6; NormalizeNesting turns them
	// into top-level notes and nothing writes the field back.
	LegacyCategories []Category `json:"categories,omitempty"`
}

// CheckSchema reports whether a decoded project's schema version is one this
// binary can safely operate on.
func CheckSchema(p Project) error {
	if p.Schema > ProjectSchemaVersion {
		return fmt.Errorf("schema version %d, this build reads up to %d: %w",
			p.Schema, ProjectSchemaVersion, ErrSchemaTooNew)
	}
	return nil
}

// Category is a category of a file older than schema 6, and what Categories derives from the rows:
// a top-level row and its subtree, whose Tasks share the project's backing array.
type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// LegacyParentID is a sub-category's parent in a file older than schema 5; NormalizeNesting
	// turns the sub-category into a note row and nothing writes the field back.
	LegacyParentID string `json:"parent_id,omitempty"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at,omitempty"`
	Pinned         bool   `json:"pinned,omitempty"`
	Tasks          []Task `json:"tasks"`
	// Index and Loose are set only by Categories: the top-level row's place in Project.Tasks, and
	// whether it is something other than a note.
	Index int  `json:"-"`
	Loose bool `json:"-"`
}

type Task struct {
	ID             string `json:"id"`
	ParentID       string `json:"parent_id,omitempty"`
	Title          string `json:"title"`
	Status         string `json:"status"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
	Priority       string `json:"priority,omitempty"`
	CompletionDate string `json:"completion_date,omitempty"`
	Description    string `json:"description,omitempty"`
	Kind           string `json:"kind,omitempty"`
	TagColor       string `json:"tag_color,omitempty"`
	// Pinned keeps a top-level row first among the top-level rows.
	Pinned bool `json:"pinned,omitempty"`
}

// IsSeparator reports whether this task is a separator row rather than a real
// task. Separator-aware consumers (status tallies, filters, CLI listings)
// should skip these entries.
func (t Task) IsSeparator() bool {
	return t.Kind == KindSeparator
}

func (t Task) IsNote() bool {
	return t.Kind == KindNote
}

// IsTask reports whether this row is an ordinary task: any kind marks a line row with no status.
func (t Task) IsTask() bool {
	return t.Kind == ""
}

var Now = time.Now

func NowTimestamp() string {
	return Now().UTC().Format(time.RFC3339)
}

func NormalizeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func EscapeSlashes(name string) string {
	return strings.ReplaceAll(name, "/", `\/`)
}

func UnescapeSlashes(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, `\/`, "/"))
}

// MaxIDLen caps an identifier's length so a hand-written or hostile ID cannot
// produce a filename the OS rejects.
const MaxIDLen = 64

// ErrInvalidID is returned when an identifier contains anything outside
// [A-Za-z0-9_-], is empty, or exceeds MaxIDLen.
var ErrInvalidID = errors.New("invalid id")

// ValidateID checks an identifier that will be interpolated into a filename.
//
// The store maps a project ID straight to <dir>/<id>.json, so the ID is a path
// component and an unchecked one escapes the data directory ("../../x") or
// collides with the .lock and .tmp siblings. This is an allowlist rather than a
// denylist of "../" and friends: excluding '/' makes traversal unrepresentable,
// and excluding '.' rules out both ".." and any confusion with those suffixes,
// without needing to enumerate what an attacker might try.
//
// The set is deliberately wider than what NewID emits so that a hand-written
// project imported with a readable ID keeps it.
func ValidateID(id string) error {
	if id == "" || len(id) > MaxIDLen {
		return ErrInvalidID
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-' || r == '_':
		default:
			return ErrInvalidID
		}
	}
	return nil
}

func NewID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	// Format as UUID-like string.
	parts := []string{
		hex.EncodeToString(b[0:4]),
		hex.EncodeToString(b[4:6]),
		hex.EncodeToString(b[6:8]),
		hex.EncodeToString(b[8:10]),
		hex.EncodeToString(b[10:16]),
	}
	return strings.Join(parts, "-"), nil
}

func NewProject(name string) (Project, error) {
	id, err := NewID()
	if err != nil {
		return Project{}, err
	}
	now := NowTimestamp()
	project := Project{
		ID:        id,
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
		Tasks:     []Task{},
	}
	return project, nil
}

func NewCategory(name string) (Category, error) {
	id, err := NewID()
	if err != nil {
		return Category{}, err
	}
	now := NowTimestamp()
	return Category{
		ID:        id,
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
		Tasks:     []Task{},
	}, nil
}

func NewTask(title string) (Task, error) {
	id, err := NewID()
	if err != nil {
		return Task{}, err
	}
	now := NowTimestamp()
	return Task{
		ID:        id,
		Title:     title,
		Status:    StatusTodo,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// NewSeparator creates a bare (unlabeled) separator row. The label lives in
// Title and is set later via editing; an empty label renders as a plain rule.
func NewSeparator() (Task, error) {
	return NewLine(KindSeparator, "")
}

func NewLine(kind, title string) (Task, error) {
	id, err := NewID()
	if err != nil {
		return Task{}, err
	}
	now := NowTimestamp()
	return Task{
		ID:        id,
		Title:     title,
		Kind:      kind,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func ValidateStatus(status string) error {
	switch status {
	case StatusTodo, StatusInProgress, StatusCompleted, StatusCancelled:
		return nil
	default:
		return errors.New("invalid status")
	}
}

func ValidatePriority(priority string) error {
	if slices.Contains(PriorityOrder, CanonicalPriority(priority)) {
		return nil
	}
	return errors.New("invalid priority")
}

func (t *Task) SetStatus(status string) error {
	if err := ValidateStatus(status); err != nil {
		return err
	}
	t.Status = status
	t.UpdatedAt = NowTimestamp()
	if status == StatusCompleted {
		t.CompletionDate = NowTimestamp()
	} else {
		t.CompletionDate = ""
	}
	return nil
}

func (t *Task) SetPriority(priority string) error {
	if err := ValidatePriority(priority); err != nil {
		return err
	}
	t.Priority = CanonicalPriority(priority)
	t.UpdatedAt = NowTimestamp()
	return nil
}

func (t *Task) IncreasePriority() bool {
	var newPriority string
	switch t.Priority {
	case PriorityTrivial:
		newPriority = PriorityLow
	case PriorityLow:
		newPriority = PriorityMedium
	case PriorityMedium, LegacyPriorityMedium:
		newPriority = PriorityHigh
	case PriorityHigh:
		newPriority = PriorityCritical
	case PriorityCritical:
		return false
	default:
		newPriority = PriorityMedium
	}
	t.Priority = newPriority
	t.UpdatedAt = NowTimestamp()
	return true
}

func (t *Task) DecreasePriority() bool {
	var newPriority string
	switch t.Priority {
	case PriorityCritical:
		newPriority = PriorityHigh
	case PriorityHigh:
		newPriority = PriorityMedium
	case PriorityMedium, LegacyPriorityMedium:
		newPriority = PriorityLow
	case PriorityLow:
		newPriority = PriorityTrivial
	case PriorityTrivial:
		return false
	default:
		newPriority = PriorityMedium
	}
	t.Priority = newPriority
	t.UpdatedAt = NowTimestamp()
	return true
}

// NextStatus returns the status one step along the cycle
// (todo→in_progress→completed→cancelled→todo), walking it backwards when
// reverse is set. Any unrecognized value resets to todo.
func NextStatus(status string, reverse bool) string {
	if reverse {
		switch status {
		case StatusTodo:
			return StatusCancelled
		case StatusCancelled:
			return StatusCompleted
		case StatusCompleted:
			return StatusInProgress
		case StatusInProgress:
			return StatusTodo
		default:
			return StatusTodo
		}
	}
	switch status {
	case StatusTodo:
		return StatusInProgress
	case StatusInProgress:
		return StatusCompleted
	case StatusCompleted:
		return StatusCancelled
	case StatusCancelled:
		return StatusTodo
	default:
		return StatusTodo
	}
}

func (t *Task) CycleStatus() bool {
	nextStatus := NextStatus(t.Status, false)
	if nextStatus == t.Status {
		return false
	}
	_ = t.SetStatus(nextStatus)
	return true
}

func CanonicalTagColor(color string) string {
	if hue, ok := strings.CutSuffix(color, TagDiamondSuffix); ok && slices.Contains(TagColorCycle, hue) {
		return hue
	}
	return color
}

func CanonicalPriority(priority string) string {
	if priority == LegacyPriorityMedium {
		return PriorityMedium
	}
	return priority
}

func NormalizeTags(p *Project) {
	for i := range p.Tasks {
		t := &p.Tasks[i]
		t.TagColor = CanonicalTagColor(t.TagColor)
		t.Priority = CanonicalPriority(t.Priority)
	}
}

func ValidateTagColor(color string) error {
	color = CanonicalTagColor(color)
	if color == "" || slices.Contains(TagColorCycle, color) {
		return nil
	}
	return errors.New("invalid tag color")
}

// NextTagColor returns the color that follows color in TagColorCycle, wrapping
// from the last color back to "" (no tag). An empty color starts the cycle at
// the first color; any unrecognized value resets to "" (no tag).
func NextTagColor(color string) string {
	color = CanonicalTagColor(color)
	if color == "" {
		return TagColorCycle[0]
	}
	for i, c := range TagColorCycle {
		if c == color && i+1 < len(TagColorCycle) {
			return TagColorCycle[i+1]
		}
	}
	return "" // last color, or any unrecognized value, wraps to no tag
}

// RotateTagColor steps color round the palette starting at free: no tag takes free,
// and the step that would come back to free takes no tag instead, so every mark is reachable.
func RotateTagColor(color, free string) string {
	color = CanonicalTagColor(color)
	if color == "" {
		return free
	}
	i := slices.Index(TagColorCycle, color)
	if i < 0 {
		return ""
	}
	if next := TagColorCycle[(i+1)%len(TagColorCycle)]; next != free {
		return next
	}
	return ""
}

// FreeTagColor picks a mark for a new batch among tasks: the first mark in
// TagColorCycle that no open (todo or in progress) task uses, or, when every
// mark is taken, the one the fewest open tasks use.
func FreeTagColor(tasks []Task) string {
	open := make(map[string]int)
	for _, t := range tasks {
		if t.IsTask() && t.TagColor != "" &&
			(t.Status == StatusTodo || t.Status == StatusInProgress) {
			open[CanonicalTagColor(t.TagColor)]++
		}
	}
	best := TagColorCycle[0]
	for _, c := range TagColorCycle {
		if open[c] < open[best] {
			best = c
		}
		if open[c] == 0 {
			return c
		}
	}
	return best
}

// CycleTag advances the tag one step through the palette, wrapping through none.
// Always reports a change.
func (t *Task) CycleTag() bool {
	t.TagColor = NextTagColor(t.TagColor)
	t.UpdatedAt = NowTimestamp()
	return true
}

// SetTagColor sets a validated palette color, or "" to clear the tag.
func (t *Task) SetTagColor(color string) error {
	if err := ValidateTagColor(color); err != nil {
		return err
	}
	t.TagColor = CanonicalTagColor(color)
	t.UpdatedAt = NowTimestamp()
	return nil
}

func (t *Task) CycleStatusReverse() bool {
	nextStatus := NextStatus(t.Status, true)
	if nextStatus == t.Status {
		return false
	}
	_ = t.SetStatus(nextStatus)
	return true
}

type StatusCounts struct {
	Todo       int
	InProgress int
	Completed  int
	Cancelled  int
}

func (s StatusCounts) Total() int {
	return s.Todo + s.InProgress + s.Completed + s.Cancelled
}

// TaskCount is the number of real tasks in the category, excluding separator
// rows. Use it wherever a "task count" is surfaced to the user.
func (c *Category) TaskCount() int {
	n := 0
	for _, task := range c.Tasks {
		if task.IsTask() {
			n++
		}
	}
	return n
}

func (c *Category) StatusCounts() StatusCounts {
	return statusCounts(slices.Values(c.Tasks))
}

// CountStatuses counts the tasks among rows by status.
func CountStatuses(rows []Task) StatusCounts {
	return statusCounts(slices.Values(rows))
}

// StatusOf is the status the tasks among rows add up to, "" when there is none.
func StatusOf(rows []Task) string {
	return aggregateStatus(slices.Values(rows))
}

func statusCounts(tasks iter.Seq[Task]) StatusCounts {
	var counts StatusCounts
	for task := range tasks {
		if !task.IsTask() {
			continue
		}
		switch task.Status {
		case StatusTodo:
			counts.Todo++
		case StatusInProgress:
			counts.InProgress++
		case StatusCompleted:
			counts.Completed++
		case StatusCancelled:
			counts.Cancelled++
		}
	}
	return counts
}

func (p *Project) StatusCounts() StatusCounts {
	return statusCounts(slices.Values(p.Tasks))
}

func (c *Category) AggregateStatus() string {
	return aggregateStatus(slices.Values(c.Tasks))
}

func aggregateStatus(tasks iter.Seq[Task]) string {
	allFinished := true
	hasInProgress := false
	hasFinished := false
	hasTask := false
	for t := range tasks {
		if !t.IsTask() {
			continue
		}
		hasTask = true
		if t.Status == StatusInProgress {
			hasInProgress = true
		}
		if t.Status == StatusCompleted || t.Status == StatusCancelled {
			hasFinished = true
		} else {
			allFinished = false
		}
	}
	if !hasTask {
		return ""
	}
	if hasInProgress {
		return StatusInProgress
	}
	if allFinished {
		return StatusCompleted
	}
	if hasFinished {
		return StatusInProgress
	}
	return StatusTodo
}
