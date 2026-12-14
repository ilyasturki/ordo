package merge

import (
	"maps"
	"slices"
	"strconv"

	"github.com/ilyasturki/ordo/internal/domain"
)

// Collision is one field both copies changed to different values. Task or Cat names the row,
// neither for the project's own name.
type Collision struct {
	Task, Cat    string
	Row, Field   string
	Mine, Theirs string
	take         func(p *domain.Project)
	copyRow      domain.Task
}

func (c Collision) CanCopy() bool { return c.Task != "" }

type Pick int

const (
	PickTheirs Pick = iota
	PickMine
	PickBoth
)

// Result holds theirs at every collision until Resolve says otherwise.
type Result struct {
	Project    domain.Project
	Collisions []Collision
}

type field[T any] struct {
	label string
	value func(T) string
	take  func(dst *T, src T)
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}

var taskFields = []field[domain.Task]{
	{"title", func(t domain.Task) string { return t.Title }, func(d *domain.Task, s domain.Task) { d.Title = s.Title }},
	{"details", func(t domain.Task) string { return t.Description }, func(d *domain.Task, s domain.Task) { d.Description = s.Description }},
	{"status", func(t domain.Task) string { return t.Status }, func(d *domain.Task, s domain.Task) {
		d.Status, d.CompletionDate = s.Status, s.CompletionDate
	}},
	{"priority", func(t domain.Task) string {
		if t.Priority == domain.PriorityMedium {
			return "medium"
		}
		return t.Priority
	}, func(d *domain.Task, s domain.Task) { d.Priority = s.Priority }},
	{"mark", func(t domain.Task) string { return orNone(t.TagColor) }, func(d *domain.Task, s domain.Task) { d.TagColor = s.TagColor }},
	{"kind", func(t domain.Task) string {
		if t.Kind == "" {
			return "task"
		}
		return t.Kind
	}, func(d *domain.Task, s domain.Task) { d.Kind = s.Kind }},
}

func pinField() field[domain.Task] {
	return field[domain.Task]{"pin", func(t domain.Task) string { return strconv.FormatBool(t.Pinned) }, func(d *domain.Task, s domain.Task) { d.Pinned = s.Pinned }}
}

// A top-level row is merged as a category when all three copies hold a note there, as a task otherwise.
var (
	noteFields = []field[domain.Task]{
		{"name", func(t domain.Task) string { return t.Title }, func(d *domain.Task, s domain.Task) { d.Title = s.Title }},
		taskFields[1],
		pinField(),
	}
	topTaskFields = append(slices.Clone(taskFields), pinField())
)

func headFields(base, mine, theirs domain.Task) []field[domain.Task] {
	if base.IsNote() && mine.IsNote() && theirs.IsNote() {
		return noteFields
	}
	return topTaskFields
}

var projectFields = []field[domain.Project]{
	{"name", func(p domain.Project) string { return p.Name }, func(d *domain.Project, s domain.Project) { d.Name = s.Name }},
	{"group", func(p domain.Project) string { return orNone(p.Group) }, func(d *domain.Project, s domain.Project) { d.Group = s.Group }},
	{"pin", func(p domain.Project) string { return strconv.FormatBool(p.Pinned) }, func(d *domain.Project, s domain.Project) { d.Pinned = s.Pinned }},
}

func mergeFields[T any](fields []field[T], base, mine, theirs T) (T, []field[T]) {
	out := theirs
	var clashes []field[T]
	for _, f := range fields {
		b, m, t := f.value(base), f.value(mine), f.value(theirs)
		switch {
		case m == t || m == b:
		case t == b:
			f.take(&out, mine)
		default:
			clashes = append(clashes, f)
		}
	}
	return out, clashes
}

func unchanged[T any](fields []field[T], a, b T) bool {
	return !slices.ContainsFunc(fields, func(f field[T]) bool { return f.value(a) != f.value(b) })
}

// pick settles a value that never collides: theirs wins a tie.
func pick(base, mine, theirs string) string {
	if theirs == base {
		return mine
	}
	return theirs
}

// placedTask is a row and the top-level row it lies under, empty for a top-level row itself.
type placedTask struct {
	task domain.Task
	cat  string
}

func tasksOf(p domain.Project) map[string]placedTask {
	out := make(map[string]placedTask, len(p.Tasks))
	for i := 0; i < len(p.Tasks); {
		end := domain.BlockEnd(p.Tasks, i)
		head := p.Tasks[i]
		out[head.ID] = placedTask{head, ""}
		for _, t := range p.Tasks[i+1 : end] {
			out[t.ID] = placedTask{t, head.ID}
		}
		i = end
	}
	return out
}

func idsOf[T any](items []T, id func(T) string) []string {
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = id(item)
	}
	return out
}

func taskID(t domain.Task) string { return t.ID }

func settled(p domain.Project) domain.Project {
	p = Clone(p)
	domain.NormalizeNesting(&p)
	return p
}

// Three keeps a row one side deleted and the other changed: a delete can be redone, an edit can't.
func Three(base, mine, theirs domain.Project) Result {
	base, mine, theirs = settled(base), settled(mine), settled(theirs)
	var res Result
	merged, clashes := mergeFields(projectFields, base, mine, theirs)
	for _, f := range clashes {
		res.Collisions = append(res.Collisions, Collision{
			Row: "Project", Field: f.label, Mine: f.value(mine), Theirs: f.value(theirs),
			take: func(p *domain.Project) { f.take(p, mine) },
		})
	}

	tasks, taskClashes := mergeTasks(base, mine, theirs)
	res.Collisions = append(res.Collisions, taskClashes...)
	keepHeld(tasks, base, mine, theirs)
	foldTwinNotes(tasks, base, mine, theirs)
	reroot(tasks)

	keepHeads := make(map[string]bool)
	keepRows := make(map[string]map[string]bool)
	for id, row := range tasks {
		if row.cat == "" {
			keepHeads[id] = true
			continue
		}
		if keepRows[row.cat] == nil {
			keepRows[row.cat] = make(map[string]bool)
		}
		keepRows[row.cat][id] = true
	}
	baseRows, mineRows, theirRows := rowsByHead(base), rowsByHead(mine), rowsByHead(theirs)
	merged.Tasks = make([]domain.Task, 0, len(tasks))
	for _, id := range mergeOrder(headsOf(base), headsOf(mine), headsOf(theirs), keepHeads) {
		head := tasks[id].task
		head.ParentID = ""
		merged.Tasks = append(merged.Tasks, head)
		merged.Tasks = append(merged.Tasks, placeTasks(keepRows[id], baseRows[id], mineRows[id], theirRows[id], tasks)...)
	}
	domain.NormalizeNesting(&merged)
	res.Project = merged
	return res
}

func mergeTasks(base, mine, theirs domain.Project) (map[string]placedTask, []Collision) {
	b, m, t := tasksOf(base), tasksOf(mine), tasksOf(theirs)
	out := make(map[string]placedTask, len(t))
	var clashes []Collision
	for _, id := range slices.Sorted(maps.Keys(m)) {
		mt, inTheirs := t[id]
		if !inTheirs {
			if old, inBase := b[id]; !inBase || !unchanged(rowFields(old, m[id], m[id]), old.task, m[id].task) {
				out[id] = m[id]
			}
			continue
		}
		old, inBase := b[id]
		if !inBase {
			old = placedTask{mt.task, mt.cat}
		}
		mine := m[id]
		fields := rowFields(old, mine, mt)
		task, clashing := mergeFields(fields, old.task, mine.task, mt.task)
		task.ParentID = pick(old.task.ParentID, mine.task.ParentID, mt.task.ParentID)
		task.UpdatedAt = max(mine.task.UpdatedAt, mt.task.UpdatedAt)
		out[id] = placedTask{task, pick(old.cat, mine.cat, mt.cat)}
		for _, f := range clashing {
			c := Collision{
				Task: id, Row: orTitle(mt.task), Field: f.label,
				Mine: f.value(mine.task), Theirs: f.value(mt.task),
				take:    takeTask(id, f, mine.task),
				copyRow: mine.task,
			}
			if mine.cat == "" && mt.cat == "" {
				c.Task, c.Cat, c.copyRow = "", id, domain.Task{}
			}
			clashes = append(clashes, c)
		}
	}
	for id, row := range t {
		if _, inMine := m[id]; inMine {
			continue
		}
		if old, inBase := b[id]; !inBase || !unchanged(rowFields(old, row, row), old.task, row.task) {
			out[id] = row
		}
	}
	return out, clashes
}

// rowFields are the fields a row is merged by: a top-level row's own, a nested row's task fields.
func rowFields(base, mine, theirs placedTask) []field[domain.Task] {
	if mine.cat == "" && theirs.cat == "" {
		return headFields(base.task, mine.task, theirs.task)
	}
	return taskFields
}

func orTitle(t domain.Task) string {
	if t.Title == "" {
		return "Separator"
	}
	return t.Title
}

func takeTask(id string, f field[domain.Task], mine domain.Task) func(p *domain.Project) {
	return func(p *domain.Project) {
		for i := range p.Tasks {
			if p.Tasks[i].ID == id {
				f.take(&p.Tasks[i], mine)
			}
		}
	}
}

// keepHeld puts back the top-level row of a kept row that one side deleted unchanged.
func keepHeld(tasks map[string]placedTask, sides ...domain.Project) {
	for _, row := range slices.Collect(maps.Values(tasks)) {
		if row.cat == "" {
			continue
		}
		if _, ok := tasks[row.cat]; ok {
			continue
		}
		for _, side := range slices.Backward(sides) {
			if held, ok := tasksOf(side)[row.cat]; ok {
				tasks[row.cat] = placedTask{held.task, ""}
				break
			}
		}
	}
}

// foldTwinNotes keeps names unique when both sides added the same one.
func foldTwinNotes(tasks map[string]placedTask, base, mine, theirs domain.Project) {
	b, t := tasksOf(base), tasksOf(theirs)
	for _, added := range mine.Tasks {
		if added.ParentID != "" || !added.IsNote() {
			continue
		}
		_, inBase := b[added.ID]
		_, inTheirs := t[added.ID]
		if inBase || inTheirs {
			continue
		}
		i := slices.IndexFunc(theirs.Tasks, func(c domain.Task) bool {
			kept, ok := tasks[c.ID]
			return ok && kept.cat == "" && c.IsNote() && domain.NormalizeName(c.Title) == domain.NormalizeName(added.Title)
		})
		if i < 0 {
			continue
		}
		twin := theirs.Tasks[i].ID
		for id, row := range tasks {
			if row.cat == added.ID {
				row.cat = twin
				if row.task.ParentID == added.ID {
					row.task.ParentID = twin
				}
				tasks[id] = row
			}
		}
		delete(tasks, added.ID)
	}
}

// reroot moves a row whose top-level row was itself nested by one side to the top-level row it
// ended up under, so the row is placed with the rest of that block.
func reroot(tasks map[string]placedTask) {
	for id, row := range tasks {
		at := row.cat
		for steps := 0; at != "" && steps <= len(tasks); steps++ {
			head, ok := tasks[at]
			if !ok || head.cat == "" {
				break
			}
			at = head.cat
		}
		if at != row.cat {
			row.cat = at
			tasks[id] = row
		}
	}
}

func headsOf(p domain.Project) []string {
	var out []string
	for i := 0; i < len(p.Tasks); i = domain.BlockEnd(p.Tasks, i) {
		out = append(out, p.Tasks[i].ID)
	}
	return out
}

// rowsByHead lists the rows under each top-level row, taking the first of an ID.
func rowsByHead(p domain.Project) map[string][]string {
	out := make(map[string][]string)
	for i := 0; i < len(p.Tasks); {
		end := domain.BlockEnd(p.Tasks, i)
		if _, ok := out[p.Tasks[i].ID]; !ok {
			out[p.Tasks[i].ID] = idsOf(p.Tasks[i+1:end], taskID)
		}
		i = end
	}
	return out
}

func placeTasks(keep map[string]bool, baseRows, mineRows, theirRows []string, tasks map[string]placedTask) []domain.Task {
	listed := setOf(mineRows)
	for _, id := range theirRows {
		listed[id] = true
	}
	mineRows = slices.Clip(mineRows)
	for _, id := range slices.Sorted(maps.Keys(keep)) {
		if !listed[id] {
			mineRows = append(mineRows, id)
		}
	}
	order := mergeOrder(baseRows, mineRows, theirRows, keep)
	out := make([]domain.Task, 0, len(order))
	for _, id := range order {
		out = append(out, tasks[id].task)
	}
	return out
}

func setOf(list []string) map[string]bool {
	out := make(map[string]bool, len(list))
	for _, id := range list {
		out[id] = true
	}
	return out
}

// firstIndex maps each ID to its first position, as slices.Index finds it.
func firstIndex(list []string) map[string]int {
	out := make(map[string]int, len(list))
	for i, id := range list {
		if _, ok := out[id]; !ok {
			out[id] = i
		}
	}
	return out
}

func before(list []string, at map[string]int, id string) string {
	if i, ok := at[id]; ok && i > 0 {
		return list[i-1]
	}
	return ""
}

// mergeOrder reads moves among the rows all three hold, or a delete would pass for its neighbour moving.
func mergeOrder(base, mine, theirs []string, keep map[string]bool) []string {
	out := make([]string, 0, len(keep))
	for _, id := range theirs {
		if keep[id] {
			out = append(out, id)
		}
	}
	inBase, inMine, inTheirs := setOf(base), setOf(mine), setOf(theirs)
	shared := func(list []string) []string {
		return slices.DeleteFunc(slices.Clone(list), func(id string) bool {
			return !inBase[id] || !inMine[id] || !inTheirs[id]
		})
	}
	sharedBase, sharedMine, sharedTheirs := shared(base), shared(mine), shared(theirs)
	atBase, atMine, atTheirs := firstIndex(sharedBase), firstIndex(sharedMine), firstIndex(sharedTheirs)
	var atOut map[string]int
	indexOut := func(id string) int {
		if atOut == nil {
			atOut = firstIndex(out)
		}
		if k, ok := atOut[id]; ok {
			return k
		}
		return -1
	}
	for i, id := range mine {
		if !keep[id] {
			continue
		}
		if _, isShared := atMine[id]; isShared {
			was := before(sharedBase, atBase, id)
			if before(sharedMine, atMine, id) == was || before(sharedTheirs, atTheirs, id) != was {
				continue
			}
		} else if inTheirs[id] {
			continue
		}
		if at := indexOut(id); at >= 0 {
			out = slices.Delete(out, at, at+1)
			atOut = nil
		}
		at := 0
		for j := i - 1; j >= 0; j-- {
			if k := indexOut(mine[j]); k >= 0 {
				at = k + 1
				break
			}
		}
		if at == len(out) && atOut != nil {
			atOut[id] = at
		} else {
			atOut = nil
		}
		out = slices.Insert(out, at, id)
	}
	return out
}

func (r Result) Resolve(picks []Pick) (domain.Project, error) {
	p := Clone(r.Project)
	copied := make(map[string]bool)
	for i, c := range r.Collisions {
		switch picks[i] {
		case PickMine:
			c.take(&p)
		case PickBoth:
			if !c.CanCopy() {
				c.take(&p)
				continue
			}
			if copied[c.Task] {
				continue
			}
			copied[c.Task] = true
			if err := insertCopy(&p, c.Task, c.copyRow); err != nil {
				return domain.Project{}, err
			}
		}
	}
	domain.NormalizeNesting(&p)
	return p, nil
}

func insertCopy(p *domain.Project, id string, mine domain.Task) error {
	newID, err := domain.NewID()
	if err != nil {
		return err
	}
	ti := slices.IndexFunc(p.Tasks, func(t domain.Task) bool { return t.ID == id })
	if ti < 0 {
		return nil
	}
	row := mine
	row.ID = newID
	row.ParentID = p.Tasks[ti].ParentID
	row.Pinned = false
	p.Tasks = slices.Insert(p.Tasks, domain.BlockEnd(p.Tasks, ti), row)
	return nil
}

func Clone(p domain.Project) domain.Project {
	out := p
	out.Tasks = slices.Clone(p.Tasks)
	out.LegacyCategories = slices.Clone(p.LegacyCategories)
	for i := range out.LegacyCategories {
		out.LegacyCategories[i].Tasks = slices.Clone(out.LegacyCategories[i].Tasks)
	}
	return out
}

// Same ignores save stamps.
func Same(a, b domain.Project) bool {
	if a.Name != b.Name || a.Group != b.Group || a.Pinned != b.Pinned {
		return false
	}
	return slices.EqualFunc(a.Tasks, b.Tasks, func(s, t domain.Task) bool {
		s.UpdatedAt, t.UpdatedAt = "", ""
		return s == t
	})
}

// Holds compares whole rows, stamps included: two writers can reach one value alone, not one row.
func Holds(base, wrote, theirs domain.Project) bool {
	b, t := tasksOf(base), tasksOf(theirs)
	for id, row := range tasksOf(wrote) {
		old, inBase := b[id]
		if inBase && old.task == row.task {
			continue
		}
		if held, ok := t[id]; ok && held.task == row.task {
			return true
		}
	}
	return false
}
