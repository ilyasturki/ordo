package operations

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/ilyasturki/ordo/internal/domain"
)

// Op is one edit addressed by IDs: what the app queues while offline and what `ordo serve`
// replays. docs/sync.md is its wire contract.
type Op struct {
	Action string   `json:"action"`
	IDs    []string `json:"ids,omitempty"`
	// New is the ID of the row an add creates, minted by the client.
	New    string `json:"new,omitempty"`
	Cat    string `json:"cat,omitempty"`
	Parent string `json:"parent,omitempty"`
	// Before is the row a placed run or a new category lands above; empty lands it last.
	Before string `json:"before,omitempty"`
	Value  string `json:"value,omitempty"`
	Title  string `json:"title,omitempty"`
	Text   string `json:"text,omitempty"`
	// Base is the text a title or description edit was typed over.
	Base    string   `json:"base,omitempty"`
	Keep    bool     `json:"keep,omitempty"`
	Reverse bool     `json:"reverse,omitempty"`
	Up      bool     `json:"up,omitempty"`
	Lines   []string `json:"lines,omitempty"`
	// Rows are the rows a task.restore puts back: one row, then every row under it in file order.
	Rows []domain.Task `json:"rows,omitempty"`
	// Cats is the category a category.restore puts back, alone.
	Cats []domain.Category `json:"cats,omitempty"`
	// BaseTitle is the title a task.text was made on; empty skips the check.
	BaseTitle string `json:"base_title,omitempty"`
}

type Outcome struct {
	Msg string
	// Row is the row an add created or a move took along first.
	Row string
	// Saved tells a text field that the file now holds what it sent.
	Saved bool
}

// Conflict refuses a text edit typed over text the file no longer holds.
type Conflict struct{ Theirs string }

func (c *Conflict) Error() string { return "Changed on another device: reload to see it" }

var ErrUnknownAction = errors.New("unknown action")

type applier func(p *domain.Project, op Op) (Outcome, error)

var appliers = map[string]applier{
	"task.add":         addTask,
	"task.insert":      insertRow(""),
	"separator.add":    insertRow(domain.KindSeparator),
	"note.add":         insertRow(domain.KindNote),
	"task.title":       editTitle,
	"task.description": editDescription,
	"task.swap":        swapText,
	"task.text":        setText,
	"task.attach":      attachLines,
	"task.delete":      deleteRows,
	"status.cycle":     cycleStatus,
	"status.set":       setStatus,
	"priority.set":     setPriority,
	"tag.set":          setTag,
	"task.kind":        setKind,
	"task.nest":        nestRows(true),
	"task.unnest":      nestRows(false),
	"task.shift":       shiftRows(AllShown),
	"task.move":        moveRows,
	"task.place":       placeRows,
	"task.restore":     restoreRows,
	"category.add":     addCategory,
	"version.next":     nextVersion,
	"category.rename":  renameCategory,
	"category.renames": renameCategories,
	"category.place":   placeCategory,
	"category.pin":     pinCategory,
	"category.reverse": reverseCategories,
	"category.delete":  deleteCategory,
	"category.restore": restoreCategories,
	"category.nest":    refuseSubCategories,
	"row.pin":          pinRows,
	"project.group":    setGroup,
	"project.pin":      pinProject,
}

func refuseSubCategories(*domain.Project, Op) (Outcome, error) { return Outcome{}, ErrSubCategories }

var gestures = map[string]bool{"version.next": true, "status.cycle": true, "task.shift": true, "task.nest": true, "task.unnest": true, "task.swap": true}

// Replayable reports whether an op can wait in a queue and land later as it is. A gesture
// steps from the state it was made on, so it travels as the op Perform returns instead.
func Replayable(action string) bool {
	_, ok := appliers[action]
	return ok && !gestures[action]
}

// Apply runs op on p, and leaves p as it was on any error, ErrNoChange included.
func Apply(p *domain.Project, op Op) (Outcome, error) {
	return applyIn(p, op, AllShown)
}

func applyIn(p *domain.Project, op Op, v View) (Outcome, error) {
	fn, ok := appliers[op.Action]
	if !ok {
		return Outcome{}, fmt.Errorf("%w: %s", ErrUnknownAction, op.Action)
	}
	if op.Action == "task.shift" {
		fn = shiftRows(v)
	}
	before := Clone(*p)
	out, err := fn(p, op)
	if err == nil && sameContent(before, *p) {
		err = ErrNoChange
	}
	if err != nil {
		*p = before
	}
	return out, err
}

// Perform applies op and returns the replayable op that reproduces its result on a file that
// may have moved on since: an add with the ID it minted, a cycle as the status it landed on,
// a nest, un-nest or shift as the place its rows landed.
func Perform(p *domain.Project, op Op) (Outcome, Op, error) {
	return PerformIn(p, op, AllShown)
}

// PerformIn is Perform for a list that hides rows: a shift steps over what v hides, as the TUI's.
func PerformIn(p *domain.Project, op Op, v View) (Outcome, Op, error) {
	switch op.Action {
	case "task.add", "task.insert", "separator.add", "note.add", "category.add", "version.next":
		if op.New == "" {
			id, err := domain.NewID()
			if err != nil {
				return Outcome{}, Op{}, err
			}
			op.New = id
		}
	}
	var base, baseTitle string
	if t, _, err := oneTask(p, op.IDs); err == nil && op.Action == "task.swap" {
		base, baseTitle = t.Description, t.Title
	}
	out, err := applyIn(p, op, v)
	if err != nil {
		return out, Op{}, err
	}
	switch op.Action {
	case "version.next":
		ci, err := p.FindCategoryByID(op.New)
		if err != nil {
			return out, Op{}, err
		}
		cats := p.Categories()
		return out, Op{Action: "category.add", New: cats[ci].ID, Title: cats[ci].Name, Before: nextCategory(cats, ci)}, nil
	case "status.cycle":
		return out, Op{Action: "status.set", IDs: op.IDs, Value: realTasks(p, op.IDs)[0].Status}, nil
	case "task.swap":
		t, _, err := oneTask(p, op.IDs)
		if err != nil {
			return out, Op{}, err
		}
		return out, Op{Action: "task.text", IDs: op.IDs[:1], Title: t.Title, Text: t.Description, Base: base, BaseTitle: baseTitle}, nil
	case "task.nest", "task.unnest", "task.shift":
		if _, hi, top, err := TopRun(p, op.IDs); err != nil || top {
			if err != nil {
				return out, Op{}, err
			}
			place := Op{Action: "task.place", IDs: op.IDs}
			if hi < len(p.Tasks) && p.Tasks[hi].ParentID == "" {
				place.Before = p.Tasks[hi].ID
			}
			return out, place, nil
		}
		ci, lo, hi, err := TaskRun(p, op.IDs)
		if err != nil {
			return out, Op{}, err
		}
		cat := p.Categories()[ci]
		place := Op{Action: "task.place", IDs: op.IDs, Parent: cat.Tasks[lo].ParentID}
		if hi < len(cat.Tasks) && cat.Tasks[hi].ParentID == place.Parent {
			place.Before = cat.Tasks[hi].ID
		}
		return out, place, nil
	}
	return out, op, nil
}

// Clone copies p deep enough that editing the copy leaves p untouched.
func Clone(p domain.Project) domain.Project {
	p.Tasks = slices.Clone(p.Tasks)
	return p
}

func sameContent(a, b domain.Project) bool {
	return reflect.DeepEqual(unstamped(a), unstamped(b))
}

func unstamped(p domain.Project) domain.Project {
	p = Clone(p)
	p.UpdatedAt, p.Schema = "", 0
	for i := range p.Tasks {
		p.Tasks[i].UpdatedAt = ""
	}
	return p
}

// present lets an edit to rows deleted elsewhere read as gone rather than as a no-op.
func present(p *domain.Project, ids []string) error {
	if len(ids) == 0 {
		return ErrNoChange
	}
	for _, id := range ids {
		if _, err := RowIndex(p, id); err == nil {
			return nil
		}
	}
	return domain.ErrTaskNotFound
}

// oneTask is the row ids[0] names and the top-level row it lies under, empty for a top-level row.
func oneTask(p *domain.Project, ids []string) (*domain.Task, string, error) {
	if len(ids) == 0 {
		return nil, "", ErrNoChange
	}
	i, err := RowIndex(p, ids[0])
	if err != nil {
		return nil, "", err
	}
	scope := ""
	if p.Tasks[i].ParentID != "" {
		scope = p.Tasks[domain.RootIndex(p.Tasks, i)].ID
	}
	return &p.Tasks[i], scope, nil
}

// noteRenameFree refuses a top-level note taking the name another one has.
func noteRenameFree(p *domain.Project, t domain.Task, title string) error {
	if t.IsNote() && t.ParentID == "" && domain.NormalizeName(title) != domain.NormalizeName(t.Title) &&
		domain.NoteNameConflict(p.Tasks, title, t.ID) >= 0 {
		return domain.ErrDuplicateCategoryName
	}
	return nil
}

func addTask(p *domain.Project, op Op) (Outcome, error) {
	t, err := addUnder(p, op, "")
	if err != nil {
		return Outcome{Row: op.New}, err
	}
	return Outcome{Msg: "Added " + quote(t.Title), Row: t.ID}, nil
}

// addUnder falls back to a top-level row of op.Cat when the parent is gone, so an add queued offline survives it.
func addUnder(p *domain.Project, op Op, kind string) (domain.Task, error) {
	scope, under, _ := resolveParent(p, op.Cat, op.Parent)
	return CreateTask(p, scope, TaskFields{Kind: kind, Title: op.Title, ParentID: under, ID: op.New})
}

// insertRow puts the row below the block of op.IDs[0], or first under op.Parent without one or once it is gone; a note with op.Parent lands last under it.
func insertRow(kind string) applier {
	return func(p *domain.Project, op Op) (Outcome, error) {
		f := TaskFields{Kind: kind, Title: op.Title, ID: op.New}
		var (
			t   domain.Task
			err error
		)
		if kind == domain.KindNote && op.Parent != "" {
			t, err = addUnder(p, op, kind)
		} else if _, scope, lookup := oneTask(p, op.IDs); lookup == nil {
			t, err = CreateTaskAfter(p, scope, f, op.IDs[0])
		} else {
			scope, _, _ := resolveParent(p, op.Cat, op.Parent)
			t, err = CreateTaskAtTop(p, scope, f)
		}
		if err != nil {
			return Outcome{Row: op.New}, err
		}
		if t.IsNote() && t.ParentID == "" && domain.NoteNameConflict(p.Tasks, t.Title, t.ID) >= 0 {
			if op.Cat == "" && op.Parent == "" {
				return Outcome{Row: op.New}, domain.ErrDuplicateCategoryName
			}
			// The row it was made under is gone: it lands anyway, as docs/sync.md says.
			i, _ := RowIndex(p, t.ID)
			p.Tasks[i].Title = domain.UniqueCategoryName(slices.DeleteFunc(p.Categories(),
				func(c domain.Category) bool { return c.ID == t.ID }), t.Title)
		}
		switch kind {
		case domain.KindSeparator:
			return Outcome{Msg: "Added a separator", Row: t.ID}, nil
		case domain.KindNote:
			return Outcome{Msg: "Added a note", Row: t.ID}, nil
		}
		return Outcome{Row: t.ID}, nil
	}
}

func editTitle(p *domain.Project, op Op) (Outcome, error) {
	t, cat, err := oneTask(p, op.IDs)
	if err != nil {
		return Outcome{}, err
	}
	title := strings.TrimSpace(op.Title)
	if title == t.Title {
		return Outcome{Saved: true}, ErrNoChange
	}
	if t.Title != op.Base {
		return Outcome{}, &Conflict{Theirs: t.Title}
	}
	if err := noteRenameFree(p, *t, title); err != nil {
		return Outcome{}, err
	}
	if _, err := UpdateTask(p, cat, t.ID, TaskUpdate{Title: &title}); err != nil {
		return Outcome{}, err
	}
	return Outcome{Saved: true}, nil
}

func editDescription(p *domain.Project, op Op) (Outcome, error) {
	t, cat, err := oneTask(p, op.IDs)
	if err != nil {
		return Outcome{}, err
	}
	desc := trimText(op.Text)
	if desc == strings.TrimRight(t.Description, "\n") {
		return Outcome{Saved: true}, ErrNoChange
	}
	if strings.TrimRight(t.Description, "\n") != trimText(op.Base) {
		return Outcome{}, &Conflict{Theirs: t.Description}
	}
	if _, err := UpdateTask(p, cat, t.ID, TaskUpdate{Description: &desc}); err != nil {
		return Outcome{}, err
	}
	return Outcome{Saved: true}, nil
}

// SwappedText is t's title and description exchanged: the description's first line becomes the
// title, and the old title heads what remains of the description.
func SwappedText(t domain.Task) (title, desc string, err error) {
	if t.IsSeparator() {
		return "", "", refuse("A separator has no description")
	}
	lines := strings.Split(trimText(t.Description), "\n")
	for i, line := range lines {
		if title = strings.TrimSpace(line); title != "" {
			lines = lines[i+1:]
			break
		}
	}
	if title == "" {
		return "", "", refuse("No description to swap with the title")
	}
	return title, strings.Join(append([]string{t.Title}, lines...), "\n"), nil
}

func swapText(p *domain.Project, op Op) (Outcome, error) {
	t, cat, err := oneTask(p, op.IDs)
	if err != nil {
		return Outcome{}, err
	}
	title, desc, err := SwappedText(*t)
	if err != nil {
		return Outcome{}, err
	}
	if err := noteRenameFree(p, *t, title); err != nil {
		return Outcome{}, err
	}
	if _, err := UpdateTask(p, cat, t.ID, TaskUpdate{Title: &title, Description: &desc}); err != nil {
		return Outcome{}, err
	}
	return Outcome{Msg: "Swapped the title and the description"}, nil
}

// setText sets a row's title and description together, if the file's description is still base.
func setText(p *domain.Project, op Op) (Outcome, error) {
	t, cat, err := oneTask(p, op.IDs)
	if err != nil {
		return Outcome{}, err
	}
	title, desc := strings.TrimSpace(op.Title), trimText(op.Text)
	if title == t.Title && desc == trimText(t.Description) {
		return Outcome{Saved: true}, ErrNoChange
	}
	if op.BaseTitle != "" && t.Title != op.BaseTitle {
		head, tail, _ := strings.Cut(desc, "\n")
		if title == t.Title && afterFirstLine(t.Description) == tail {
			return Outcome{Saved: true}, ErrNoChange
		}
		if strings.TrimSpace(head) != op.BaseTitle {
			return Outcome{}, refuse("Renamed on another device: swap again")
		}
		desc = strings.TrimRight(t.Title+"\n"+tail, "\n")
	}
	if trimText(t.Description) != trimText(op.Base) {
		return Outcome{}, &Conflict{Theirs: t.Description}
	}
	if err := noteRenameFree(p, *t, title); err != nil {
		return Outcome{}, err
	}
	if _, err := UpdateTask(p, cat, t.ID, TaskUpdate{Title: &title, Description: &desc}); err != nil {
		return Outcome{}, err
	}
	return Outcome{Saved: true}, nil
}

func afterFirstLine(s string) string {
	_, tail, _ := strings.Cut(trimText(s), "\n")
	return tail
}

func trimText(s string) string {
	return strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

// attachLines appends the image lines the description doesn't hold yet.
func attachLines(p *domain.Project, op Op) (Outcome, error) {
	tasks := describedRows(p, op.IDs[:min(1, len(op.IDs))])
	if len(tasks) == 0 {
		return Outcome{}, domain.ErrTaskNotFound
	}
	have := make(map[string]bool)
	for _, line := range strings.Split(tasks[0].Description, "\n") {
		have[strings.TrimSpace(line)] = true
	}
	var add []string
	for _, line := range op.Lines {
		line = strings.TrimSpace(line)
		if err := domain.ValidateLine(line); err != nil {
			return Outcome{}, err
		}
		if line != "" && !have[line] {
			have[line] = true
			add = append(add, line)
		}
	}
	if len(add) == 0 {
		return Outcome{}, ErrNoChange
	}
	if _, err := AppendDescription(p, tasks[0].ID, strings.Join(add, "\n")); err != nil {
		return Outcome{}, err
	}
	return Outcome{Msg: plural(len(add), "Image attached", "%d images attached")}, nil
}

func deleteRows(p *domain.Project, op Op) (Outcome, error) {
	removed, err := DeleteTasks(p, op.IDs, op.Keep)
	if err != nil {
		return Outcome{}, err
	}
	tasks, seps, notes := 0, 0, 0
	for _, t := range removed {
		switch {
		case t.IsSeparator():
			seps++
		case t.IsNote():
			notes++
		default:
			tasks++
		}
	}
	switch {
	case tasks == 0 && notes == 0:
		return Outcome{Msg: plural(seps, "Separator deleted", "%d separators deleted")}, nil
	case tasks == 0 && seps == 0:
		return Outcome{Msg: plural(notes, "Note deleted", "%d notes deleted")}, nil
	case tasks == 0:
		return Outcome{Msg: fmt.Sprintf("%d rows deleted", len(removed))}, nil
	}
	if len(removed) == 1 {
		return Outcome{Msg: "Deleted " + quote(removed[0].Title)}, nil
	}
	return Outcome{Msg: plural(tasks, "1 task deleted", "%d tasks deleted")}, nil
}

func statusOutcome(status string, n int) Outcome {
	if n == 1 {
		return Outcome{Msg: "Marked " + strings.ToLower(StatusLabels[status])}
	}
	return Outcome{Msg: fmt.Sprintf("%d tasks marked %s", n, strings.ToLower(StatusLabels[status]))}
}

func cycleStatus(p *domain.Project, op Op) (Outcome, error) {
	if err := present(p, op.IDs); err != nil {
		return Outcome{}, err
	}
	next, n, err := CycleStatus(p, op.IDs, op.Reverse)
	if err != nil {
		return Outcome{}, err
	}
	return statusOutcome(next, n), nil
}

func setStatus(p *domain.Project, op Op) (Outcome, error) {
	if err := present(p, op.IDs); err != nil {
		return Outcome{}, err
	}
	n, err := SetStatuses(p, op.IDs, op.Value)
	if err != nil {
		return Outcome{}, err
	}
	return statusOutcome(op.Value, n), nil
}

func onMany(what string, n int) string {
	if n > 1 {
		return what + fmt.Sprintf(" on %d tasks", n)
	}
	return what
}

func setPriority(p *domain.Project, op Op) (Outcome, error) {
	if err := present(p, op.IDs); err != nil {
		return Outcome{}, err
	}
	n, err := SetPriorities(p, op.IDs, op.Value)
	if err != nil {
		return Outcome{}, err
	}
	what := "Priority " + strings.ToLower(PriorityLabels[domain.CanonicalPriority(op.Value)])
	return Outcome{Msg: onMany(what, n)}, nil
}

func setTag(p *domain.Project, op Op) (Outcome, error) {
	if err := present(p, op.IDs); err != nil {
		return Outcome{}, err
	}
	n, err := SetTags(p, op.IDs, op.Value)
	if err != nil {
		return Outcome{}, err
	}
	what := "Tagged " + strings.ToLower(TagName(op.Value))
	if op.Value == "" {
		what = "Tag removed"
	}
	return Outcome{Msg: onMany(what, n)}, nil
}

func setKind(p *domain.Project, op Op) (Outcome, error) {
	if err := present(p, op.IDs); err != nil {
		return Outcome{}, err
	}
	n, err := SetKinds(p, op.IDs, op.Value)
	if err != nil {
		return Outcome{}, err
	}
	if op.Value == domain.KindNote {
		return Outcome{Msg: plural(n, "Turned into a note", "Turned into %d notes")}, nil
	}
	return Outcome{Msg: plural(n, "Turned into a task", "Turned into %d tasks")}, nil
}

func nestRows(in bool) applier {
	return func(p *domain.Project, op Op) (Outcome, error) {
		if len(op.IDs) == 0 {
			return Outcome{}, ErrNoChange
		}
		parent, err := NestTasks(p, op.IDs, in, AllShown)
		if err != nil {
			return Outcome{}, err
		}
		if !in {
			return Outcome{Msg: "Un-nested", Row: op.IDs[0]}, nil
		}
		t, _, err := oneTask(p, []string{parent})
		if err != nil {
			return Outcome{}, err
		}
		return Outcome{Msg: "Nested under " + quote(t.Title), Row: op.IDs[0]}, nil
	}
}

func shiftRows(v View) func(*domain.Project, Op) (Outcome, error) {
	return func(p *domain.Project, op Op) (Outcome, error) {
		if len(op.IDs) == 0 {
			return Outcome{}, ErrNoChange
		}
		dir := 1
		if op.Up {
			dir = -1
		}
		if err := ShiftTasks(p, op.IDs, dir, v); err != nil {
			return Outcome{}, err
		}
		return Outcome{Row: op.IDs[0]}, nil
	}
}

func moveRows(p *domain.Project, op Op) (Outcome, error) {
	if err := present(p, op.IDs); err != nil {
		return Outcome{}, err
	}
	scope, under, ok := resolveParent(p, op.Cat, op.Parent)
	if !ok {
		return Outcome{}, refuse("That top-level note is gone")
	}
	if _, _, _, err := scopeRange(p, scope); err != nil {
		return Outcome{}, refuse("That top-level note is gone")
	}
	if i, err := RowIndex(p, op.IDs[0]); err == nil && len(op.IDs) == 1 && under == "" && p.Tasks[i].ParentID != "" {
		if p.Tasks[domain.RootIndex(p.Tasks, i)].ID == scope {
			return Outcome{}, ErrNoChange
		}
	}
	_, lo, hi, _ := scopeRange(p, scope)
	rows, err := MoveRows(p, op.IDs, scope, hi-lo, under)
	if err != nil {
		return Outcome{}, err
	}
	what := "Moved"
	if len(rows) > 1 {
		what = fmt.Sprintf("Moved %d rows", len(rows))
	}
	to := rowName(p, scope)
	if scope == "" {
		to = "the top level"
	}
	return Outcome{Msg: what + " to " + to, Row: rows[0].ID}, nil
}

func rowName(p *domain.Project, id string) string {
	if i, err := RowIndex(p, id); err == nil {
		return p.Tasks[i].Title
	}
	return ""
}

// placeRows drops the rows above op.Before, or last in their list without it. A parent that is
// gone leaves them top-level, so a drag queued offline survives it.
func placeRows(p *domain.Project, op Op) (Outcome, error) {
	if err := present(p, op.IDs); err != nil {
		return Outcome{}, err
	}
	scope, under, ok := resolveParent(p, op.Cat, op.Parent)
	if !ok && op.Cat != "" {
		if _, _, _, err := scopeRange(p, op.Cat); err != nil {
			return Outcome{}, refuse("That top-level note is gone")
		}
	}
	if _, _, _, err := scopeRange(p, scope); err != nil {
		return Outcome{}, refuse("That top-level note is gone")
	}
	if op.Parent != "" && holds(p, op.IDs, op.Parent) {
		return Outcome{}, errNestUnderItself
	}
	_, lo, hi, _ := scopeRange(p, scope)
	tasks := p.Tasks[lo:hi]
	index := len(tasks)
	if pi := slices.IndexFunc(tasks, func(t domain.Task) bool { return t.ID == under }); under != "" && pi >= 0 {
		index = domain.BlockEnd(tasks, pi)
	}
	if op.Before != "" {
		if bi := slices.IndexFunc(tasks, func(t domain.Task) bool { return t.ID == op.Before }); bi >= 0 {
			index = bi
		}
	}
	rows, err := MoveRows(p, op.IDs, scope, index, under)
	if err != nil {
		return Outcome{}, err
	}
	if rows[0].ParentID != scope {
		if t, _, err := oneTask(p, []string{rows[0].ParentID}); err == nil {
			return Outcome{Msg: "Nested under " + quote(t.Title), Row: rows[0].ID}, nil
		}
	}
	return Outcome{Msg: "Moved", Row: rows[0].ID}, nil
}

func holds(p *domain.Project, ids []string, row string) bool {
	for _, id := range ids {
		i, err := RowIndex(p, id)
		if err != nil {
			continue
		}
		if slices.ContainsFunc(p.Tasks[i:domain.BlockEnd(p.Tasks, i)], func(t domain.Task) bool { return t.ID == row }) {
			return true
		}
	}
	return false
}

// pinRows pins or unpins top-level rows, which settle among the top level.
func pinRows(p *domain.Project, op Op) (Outcome, error) {
	pinned, err := strconv.ParseBool(op.Value)
	if err != nil {
		return Outcome{}, refuse("Can't pin to %q: true or false", op.Value)
	}
	if len(op.IDs) == 0 {
		return Outcome{}, ErrNoChange
	}
	now := domain.NowTimestamp()
	first := ""
	for _, id := range op.IDs {
		i, err := RowIndex(p, id)
		if err != nil {
			return Outcome{}, err
		}
		if p.Tasks[i].ParentID != "" {
			return Outcome{}, refuse("Only a top-level row pins")
		}
		if p.Tasks[i].Pinned != pinned {
			p.Tasks[i].Pinned, p.Tasks[i].UpdatedAt = pinned, now
		}
		if first == "" {
			first = id
		}
	}
	p.UpdatedAt = now
	p.SettlePinned()
	if pinned {
		return Outcome{Msg: plural(len(op.IDs), "Pinned", "Pinned %d rows"), Row: first}, nil
	}
	return Outcome{Msg: plural(len(op.IDs), "Unpinned", "Unpinned %d rows"), Row: first}, nil
}

func addCategory(p *domain.Project, op Op) (Outcome, error) {
	if op.Parent != "" {
		return Outcome{}, ErrSubCategories
	}
	if op.New != "" {
		if err := domain.ValidateID(op.New); err != nil {
			return Outcome{}, err
		}
		if _, err := p.FindCategoryByID(op.New); err == nil {
			return Outcome{}, ErrNoChange
		}
	}
	cat, err := createCategory(p, op.New, op.Title)
	if err != nil {
		return Outcome{}, err
	}
	if op.Before != "" {
		if cat, err = PlaceCategory(p, cat.ID, op.Before); err != nil {
			return Outcome{}, err
		}
	}
	return Outcome{Msg: "Added " + quote(cat.Name), Row: cat.ID}, nil
}

func renameCategory(p *domain.Project, op Op) (Outcome, error) {
	ci, err := p.FindCategoryByID(op.Cat)
	if err != nil {
		return Outcome{}, err
	}
	if p.Categories()[ci].Name == strings.TrimSpace(op.Title) {
		return Outcome{}, ErrNoChange
	}
	cat, err := RenameCategory(p, op.Cat, op.Title)
	if err != nil {
		return Outcome{}, err
	}
	return Outcome{Msg: "Renamed to " + quote(cat.Name)}, nil
}

func renameCategories(p *domain.Project, op Op) (Outcome, error) {
	if len(op.IDs) == 0 || len(op.IDs) != len(op.Lines) {
		return Outcome{}, ErrNoChange
	}
	steps := make([]Rename, 0, len(op.IDs))
	for i, id := range op.IDs {
		ci, err := p.FindCategoryByID(id)
		if err != nil {
			return Outcome{}, err
		}
		if p.Categories()[ci].Name != strings.TrimSpace(op.Lines[i]) {
			steps = append(steps, Rename{Cat: id, To: op.Lines[i]})
		}
	}
	if len(steps) == 0 {
		return Outcome{}, ErrNoChange
	}
	if err := ApplyRenames(p, steps); err != nil {
		return Outcome{}, err
	}
	return Outcome{Msg: fmt.Sprintf("Renamed %d top-level notes", len(steps))}, nil
}

func placeCategory(p *domain.Project, op Op) (Outcome, error) {
	cat, err := PlaceCategory(p, op.Cat, op.Before)
	if err != nil {
		return Outcome{}, err
	}
	return Outcome{Msg: "Moved " + quote(cat.Name), Row: cat.ID}, nil
}

func reverseCategories(p *domain.Project, op Op) (Outcome, error) {
	if err := OrderCategories(p, op.IDs); err != nil {
		return Outcome{}, err
	}
	return Outcome{Msg: "Reversed the top-level order"}, nil
}

func pinCategory(p *domain.Project, op Op) (Outcome, error) {
	pinned, err := strconv.ParseBool(op.Value)
	if err != nil {
		return Outcome{}, refuse("Can't pin to %q: true or false", op.Value)
	}
	cat, err := PinCategory(p, op.Cat, pinned)
	if err != nil {
		return Outcome{}, err
	}
	if pinned {
		return Outcome{Msg: "Pinned " + quote(cat.Name), Row: cat.ID}, nil
	}
	return Outcome{Msg: "Unpinned " + quote(cat.Name), Row: cat.ID}, nil
}

func deleteCategory(p *domain.Project, op Op) (Outcome, error) {
	ci, err := p.FindCategoryByID(op.Cat)
	if err != nil {
		return Outcome{}, ErrNoChange
	}
	name := p.Categories()[ci].Name
	if err := DeleteCategory(p, op.Cat); err != nil {
		return Outcome{}, err
	}
	return Outcome{Msg: "Deleted " + quote(name)}, nil
}

func quote(s string) string {
	r := []rune(s)
	if len(r) > 40 {
		s = string(r[:39]) + "…"
	}
	return "“" + s + "”"
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return fmt.Sprintf(many, n)
}
