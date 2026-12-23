package operations

import (
	"errors"
	"slices"

	"github.com/ilyasturki/ordo/internal/domain"
)

// RowIndex finds a row, a top-level one included, by ID anywhere in the project.
func RowIndex(p *domain.Project, id string) (int, error) {
	if id != "" {
		for i := range p.Tasks {
			if p.Tasks[i].ID == id {
				return i, nil
			}
		}
	}
	return -1, domain.ErrTaskNotFound
}

// LocateTask finds a row under a top-level row by ID: its place in the categories the project
// shows, and in that category's rows. A top-level row is no match.
func LocateTask(p *domain.Project, id string) (catIdx, taskIdx int, err error) {
	i, err := RowIndex(p, id)
	if err != nil {
		return -1, -1, err
	}
	for ci, cat := range p.Categories() {
		if i > cat.Index && i <= cat.Index+len(cat.Tasks) {
			return ci, i - cat.Index - 1, nil
		}
	}
	return -1, -1, domain.ErrTaskNotFound
}

// scopeRange is the rows [lo, hi) of the top-level row scope's subtree, or all rows for an empty
// scope; head is the scope's own place, -1 for none.
func scopeRange(p *domain.Project, scope string) (head, lo, hi int, err error) {
	if scope == "" {
		return -1, 0, len(p.Tasks), nil
	}
	head, err = RowIndex(p, scope)
	if err != nil || p.Tasks[head].ParentID != "" {
		return -1, 0, 0, domain.ErrCategoryNotFound
	}
	return head, head + 1, domain.BlockEnd(p.Tasks, head), nil
}

// resolveParent reads the parent an op names, an empty one the top level, as the top-level row it
// lies under and the row within that one ("" for the scope's own children). ok is false for a
// parent that is gone.
func resolveParent(p *domain.Project, cat, parent string) (scope, under string, ok bool) {
	if parent == "" || parent == cat {
		return cat, "", true
	}
	i, err := RowIndex(p, parent)
	if err != nil {
		return cat, "", false
	}
	root := p.Tasks[domain.RootIndex(p.Tasks, i)].ID
	if root == parent {
		return root, "", true
	}
	return root, parent, true
}

// stamp marks the top-level row head of scope and the project as edited.
func stamp(p *domain.Project, scope, now string) {
	if i, err := RowIndex(p, scope); err == nil && scope != "" {
		p.Tasks[i].UpdatedAt = now
	}
	p.UpdatedAt = now
}

// TaskRun resolves ids to the run of whole sibling blocks [lo, hi) they cover in one category.
func TaskRun(p *domain.Project, ids []string) (catIdx, lo, hi int, err error) {
	catIdx = -1
	idxs := make([]int, 0, len(ids))
	for _, id := range ids {
		ci, ti, err := LocateTask(p, id)
		if err != nil {
			return 0, 0, 0, err
		}
		if catIdx >= 0 && ci != catIdx {
			return 0, 0, 0, refuse("Can't: selection spans multiple top-level notes")
		}
		catIdx = ci
		idxs = append(idxs, ti)
	}
	if catIdx < 0 {
		return 0, 0, 0, ErrNoChange
	}
	lo, hi, err = domain.CoverBlocks(p.Categories()[catIdx].Tasks, idxs)
	if err = coverRefusal(err); err != nil {
		return 0, 0, 0, err
	}
	return catIdx, lo, hi, nil
}

func coverRefusal(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, domain.ErrNotContiguous):
		return refuse("Can't: selection isn't contiguous (rows hidden by filter)")
	}
	return refuse("Can't: the selection mixes levels")
}

// TopRun resolves ids to the run of whole top-level blocks [lo, hi) of the project they cover; top
// is false when none of the ids is a top-level row.
func TopRun(p *domain.Project, ids []string) (lo, hi int, top bool, err error) {
	idxs := make([]int, 0, len(ids))
	for _, id := range ids {
		i, err := RowIndex(p, id)
		if err != nil {
			return 0, 0, false, err
		}
		top = top || p.Tasks[i].ParentID == ""
		idxs = append(idxs, i)
	}
	if !top {
		return 0, 0, false, nil
	}
	lo, hi, err = domain.CoverBlocks(p.Tasks, idxs)
	return lo, hi, true, coverRefusal(err)
}

// SettleTasks nests rows for an insert at index of tasks, among parentID's children or at the top
// level of tasks, whose rows have scope for a parent, and returns the index to insert at.
func SettleTasks(scope string, tasks, rows []domain.Task, index int, parentID string) int {
	pi := -1
	if parentID != "" {
		pi = slices.IndexFunc(tasks, func(t domain.Task) bool { return t.ID == parentID })
	}
	if pi < 0 {
		parentID = ""
	}
	switch {
	case domain.SettleParents(rows, parentID, scope) || pi < 0:
		return domain.SiblingSlot(tasks, pi, index)
	default:
		return domain.BlockEnd(tasks, domain.RootIndex(tasks, pi))
	}
}

// MoveRows lifts the ids' blocks and inserts them at index of the rows under categoryID (counted
// before the lift), among parentID's children or at the top level of that category; an empty
// categoryID is the project's top level.
func MoveRows(p *domain.Project, ids []string, categoryID string, index int, parentID string) ([]domain.Task, error) {
	head, _, _, err := scopeRange(p, categoryID)
	if err != nil {
		return nil, err
	}
	if head >= 0 && !p.Tasks[head].Nests() {
		return nil, refuse("A separator holds no rows")
	}
	picked := make(map[string]bool, len(ids))
	for _, id := range ids {
		picked[id] = true
	}
	// Project order, not the caller's: a row nested since it was picked follows its parent.
	moved := domain.PickBlocks(p.Tasks, picked)
	if len(moved) == 0 {
		return nil, ErrNoChange
	}
	parents := make([]string, len(moved))
	lifted := make(map[string]bool, len(moved))
	for i, t := range moved {
		parents[i] = t.ParentID
		lifted[t.ID] = true
	}
	if lifted[categoryID] {
		return nil, errNestUnderItself
	}
	if parentID != "" {
		pi, err := RowIndex(p, parentID)
		switch {
		case lifted[parentID]:
			return nil, errNestUnderItself
		case err != nil:
			return nil, domain.ErrTaskNotFound
		case !p.Tasks[pi].Nests():
			return nil, refuse("A separator holds no rows")
		}
	}
	if categoryID != "" || parentID != "" {
		for _, t := range moved {
			if t.IsSeparator() && lifted[t.ParentID] {
				return nil, refuse("Can't nest a row that holds a separator")
			}
		}
	}
	if categoryID == "" && parentID == "" {
		var arriving []domain.Task
		for _, t := range moved {
			if t.ParentID != "" && !lifted[t.ParentID] {
				arriving = append(arriving, t)
			}
		}
		if err := noteNamesFree(p, arriving, nil); err != nil {
			return nil, err
		}
	}
	_, lo, hi, _ := scopeRange(p, categoryID)
	at := lo + max(0, min(index, hi-lo))
	before := 0
	for _, t := range p.Tasks[lo:at] {
		if lifted[t.ID] {
			before++
		}
	}
	index = at - lo - before
	now := domain.NowTimestamp()
	sources := make(map[string]bool)
	for i, t := range p.Tasks {
		if lifted[t.ID] && !lifted[t.ParentID] {
			if root := p.Tasks[domain.RootIndex(p.Tasks, i)]; root.ID != t.ID {
				sources[root.ID] = true
			}
		}
	}
	p.Tasks = slices.DeleteFunc(p.Tasks, func(t domain.Task) bool { return lifted[t.ID] })
	_, lo, hi, _ = scopeRange(p, categoryID)
	index = SettleTasks(categoryID, p.Tasks[lo:hi], moved, index, parentID)
	for i := range moved {
		if moved[i].ParentID != parents[i] {
			moved[i].UpdatedAt = now
		}
		if moved[i].ParentID != "" {
			moved[i].Pinned = false
		}
	}
	p.Tasks = slices.Insert(p.Tasks, lo+index, moved...)
	if categoryID == "" {
		p.SettlePinned()
	}
	for id := range sources {
		stamp(p, id, now)
	}
	stamp(p, categoryID, now)
	return moved, nil
}

// noteNamesFree refuses rows that would reach the top level as notes under a name a note there has,
// the rows of leaving aside.
func noteNamesFree(p *domain.Project, arriving []domain.Task, leaving []string) error {
	taken := make(map[string]bool)
	for _, t := range p.Tasks {
		if t.ParentID == "" && t.IsNote() && !slices.Contains(leaving, t.ID) {
			taken[domain.NormalizeName(t.Title)] = true
		}
	}
	for _, t := range arriving {
		if !t.IsNote() {
			continue
		}
		name := domain.NormalizeName(t.Title)
		if taken[name] {
			return refuse("A top-level note named %q already exists", t.Title)
		}
		taken[name] = true
	}
	return nil
}

// DeleteTasks removes each id with the rows under it, or hands those to its parent when keepChildren.
func DeleteTasks(p *domain.Project, ids []string, keepChildren bool) ([]domain.Task, error) {
	if keepChildren {
		var released []domain.Task
		for _, id := range ids {
			if i, err := RowIndex(p, id); err == nil && p.Tasks[i].ParentID == "" {
				for _, t := range domain.Subtree(p.Tasks, i) {
					if t.ParentID == id {
						released = append(released, t)
					}
				}
			}
		}
		if err := noteNamesFree(p, released, ids); err != nil {
			return nil, err
		}
	}
	var removed []domain.Task
	now := domain.NowTimestamp()
	for _, id := range ids {
		i, err := RowIndex(p, id)
		if err != nil {
			continue
		}
		if root := p.Tasks[domain.RootIndex(p.Tasks, i)]; root.ID != id {
			stamp(p, root.ID, now)
		}
		if keepChildren {
			all := domain.Category{Tasks: p.Tasks}
			all.ReleaseChildren(i)
		}
		end := domain.BlockEnd(p.Tasks, i)
		removed = append(removed, slices.Clone(p.Tasks[i:end])...)
		p.Tasks = slices.Delete(p.Tasks, i, end)
	}
	if len(removed) == 0 {
		return nil, ErrNoChange
	}
	p.UpdatedAt = now
	return removed, nil
}

// NestTasks nests the ids' run under the sibling above it, or takes it one level out; returns its new parent's ID.
func NestTasks(p *domain.Project, ids []string, in bool, v View) (string, error) {
	if lo, hi, top, err := TopRun(p, ids); err != nil || top {
		if err != nil {
			return "", err
		}
		return nestTop(p, lo, hi, in)
	}
	catIdx, lo, hi, err := TaskRun(p, ids)
	if err != nil {
		return "", err
	}
	cat := p.Categories()[catIdx]
	head := cat.Tasks[lo].ID
	if !in && cat.Tasks[lo].ParentID == cat.ID {
		return "", unnestToTop(p, cat, lo, hi)
	}
	if target, terr := domain.NestTarget(cat.Tasks, lo, hi); in && terr == nil && v.Filtering() && !v.Shown(cat)[target] {
		return "", refuse("Can't nest: the filter hides the row above")
	}
	if in {
		err = cat.IndentTasks(lo, hi)
	} else {
		_, err = cat.OutdentTasks(lo, hi)
	}
	if err != nil {
		return "", NestRefusal(err)
	}
	stamp(p, cat.ID, domain.NowTimestamp())
	at, _ := cat.FindTaskByID(head)
	return nestParent(cat, cat.Tasks[at]), nil
}

// unnestToTop takes the children [lo, hi) of the top-level row cat out, right below its block.
func unnestToTop(p *domain.Project, cat domain.Category, lo, hi int) error {
	var ids []string
	for i := lo; i < hi; i = domain.BlockEnd(cat.Tasks, i) {
		ids = append(ids, cat.Tasks[i].ID)
	}
	_, err := MoveRows(p, ids, "", cat.Index+1+len(cat.Tasks), "")
	return err
}

func nestTop(p *domain.Project, lo, hi int, in bool) (string, error) {
	if !in {
		return "", NestRefusal(domain.ErrNotNested)
	}
	flat := domain.Category{Tasks: p.Tasks}
	if err := flat.IndentTasks(lo, hi); err != nil {
		return "", NestRefusal(err)
	}
	for i := lo; i < hi; i = domain.BlockEnd(p.Tasks, i) {
		p.Tasks[i].Pinned = false
	}
	p.UpdatedAt = domain.NowTimestamp()
	return p.Tasks[lo].ParentID, nil
}

// nestParent is the row t hangs under within cat, empty for a row of the category itself.
func nestParent(cat domain.Category, t domain.Task) string {
	if t.ParentID == cat.ID {
		return ""
	}
	return t.ParentID
}

// ShiftTasks moves the ids' run one shown sibling block in dir, into the next category at an edge.
func ShiftTasks(p *domain.Project, ids []string, dir int, v View) error {
	if lo, hi, top, err := TopRun(p, ids); top || err != nil {
		if err != nil {
			return err
		}
		return shiftTopLevel(p, lo, hi, dir)
	}
	catIdx, lo, hi, err := TaskRun(p, ids)
	if err != nil {
		return err
	}
	cat := p.Categories()[catIdx]
	nested := cat.Tasks[lo].ParentID != cat.ID
	a, b, ok := nextShownBlocks(cat, v.Shown(cat), lo, hi, dir)
	if !ok {
		if nested {
			return EdgeRefusal(dir, true)
		}
		return shiftTasksAcross(p, v, catIdx, lo, hi, dir)
	}
	if dir > 0 {
		domain.SwapRanges(cat.Tasks, lo, hi, b)
	} else {
		domain.SwapRanges(cat.Tasks, a, lo, hi)
	}
	stamp(p, cat.ID, domain.NowTimestamp())
	return nil
}

// nextShownBlocks spans [a, b) from the run through the first shown sibling block in dir, a hidden
// section counting as one block.
func nextShownBlocks(cat domain.Category, shown []bool, lo, hi, dir int) (int, int, bool) {
	if dir > 0 {
		head := domain.LastBlockStart(cat.Tasks, lo, hi)
		for {
			nlo, nhi, ok := domain.SiblingBlock(cat.Tasks, head, 1)
			if !ok {
				return 0, 0, false
			}
			if slices.Contains(shown[nlo:nhi], true) {
				return hi, nhi, true
			}
			if cat.Tasks[nlo].IsSeparator() {
				return hi, HiddenSectionEnd(cat.Tasks, shown, nlo), true
			}
			head = nlo
		}
	}
	head := lo
	for {
		nlo, _, ok := domain.SiblingBlock(cat.Tasks, head, -1)
		if !ok {
			return 0, 0, false
		}
		if slices.Contains(shown[nlo:head], true) || cat.Tasks[nlo].IsSeparator() {
			return nlo, lo, true
		}
		head = nlo
	}
}

// shiftTasksAcross moves the children [lo, hi) of the top-level row catIdx into the next top-level
// note in dir, past the separators and tasks between them.
func shiftTasksAcross(p *domain.Project, v View, catIdx, lo, hi, dir int) error {
	cats := p.Categories()
	dstIdx := catIdx + dir
	if dstIdx < 0 || dstIdx >= len(cats) {
		return EdgeRefusal(dir, false)
	}
	for cats[dstIdx].Loose {
		if dstIdx += dir; dstIdx < 0 || dstIdx >= len(cats) {
			return NoNoteRefusal(dir)
		}
	}
	src, dst := cats[catIdx], cats[dstIdx]
	if v.Folded(dst.ID) {
		return refuse("Can't move into a folded top-level note")
	}
	if !v.CategoryVisible(dst) {
		return refuse("Can't move: the filter would hide it there")
	}
	block := slices.Clone(src.Tasks[lo:hi])
	now := domain.NowTimestamp()
	for i := 0; i < len(block); i = domain.BlockEnd(block, i) {
		block[i].ParentID = dst.ID
		block[i].UpdatedAt = now
	}
	from := src.Index + 1 + lo
	p.Tasks = slices.Delete(p.Tasks, from, from+len(block))
	at := dst.Index + 1
	if dir < 0 {
		at = dst.Index + 1 + len(dst.Tasks)
	}
	if dir > 0 {
		at -= len(block)
	}
	p.Tasks = slices.Insert(p.Tasks, at, block...)
	stamp(p, src.ID, now)
	stamp(p, dst.ID, now)
	return nil
}

// ShiftOverSeparators moves the top-level blocks ids cover past one block in dir while the
// top-level separators keep their places, as the board, which draws none, moves them. A lone row
// stops at a note or a row holding rows, which heads a column of its own.
func ShiftOverSeparators(p *domain.Project, ids []string, dir int) error {
	var blocks [][]domain.Task
	var slots []int
	picked := make(map[string]bool, len(ids))
	for _, id := range ids {
		picked[id] = true
	}
	lo, hi, found := -1, -1, 0
	heads := domain.TopLevel(p.Tasks)
	for _, h := range heads {
		block := p.Tasks[h:domain.BlockEnd(p.Tasks, h)]
		if !block[0].IsSeparator() {
			if picked[block[0].ID] {
				if lo < 0 {
					lo = len(slots)
				}
				hi, found = len(slots)+1, found+1
			}
			slots = append(slots, len(blocks))
		}
		blocks = append(blocks, slices.Clone(block))
	}
	if found == 0 || found != hi-lo {
		return refuse("Can't: selection isn't contiguous (rows hidden by filter)")
	}
	if dir > 0 && hi == len(slots) || dir < 0 && lo == 0 {
		return EdgeRefusal(dir, false)
	}
	next := hi
	if dir < 0 {
		next = lo - 1
	}
	lone := func(i int) bool { b := blocks[slots[i]]; return len(b) == 1 && !b[0].IsNote() }
	pinned := blocks[slots[next]][0].Pinned
	for i := lo; i < hi; i++ {
		switch {
		case blocks[slots[i]][0].Pinned == pinned:
		case dir > 0:
			return refuse("Already at the bottom of the pinned ones")
		default:
			return refuse("Already at the top of the unpinned ones")
		}
		if lone(i) && !lone(next) {
			return EdgeRefusal(dir, false)
		}
	}
	from, to := min(lo, next), max(hi, next+1)
	order := make([][]domain.Task, 0, to-from)
	for _, at := range slots[from:to] {
		order = append(order, blocks[at])
	}
	if dir > 0 {
		order = append(order[len(order)-1:], order[:len(order)-1]...)
	} else {
		order = append(order[1:], order[0])
	}
	for i, at := range slots[from:to] {
		blocks[at] = order[i]
	}
	p.Tasks = slices.Concat(blocks...)
	p.UpdatedAt = domain.NowTimestamp()
	return nil
}

// shiftTopLevel moves the top-level blocks [from, to) one top-level block in dir, never taking
// an unpinned row into the pinned run.
func shiftTopLevel(p *domain.Project, from, to, dir int) error {
	heads := domain.TopLevel(p.Tasks)
	lo := slices.Index(heads, from)
	hi := lo + 1
	for hi < len(heads) && heads[hi] < to {
		hi++
	}
	var pinned, unpinned bool
	for _, h := range heads[lo:hi] {
		pinned, unpinned = pinned || p.Tasks[h].Pinned, unpinned || !p.Tasks[h].Pinned
	}
	switch {
	case dir > 0 && hi >= len(heads), dir < 0 && lo == 0:
		return EdgeRefusal(dir, false)
	case dir > 0 && pinned && !p.Tasks[heads[hi]].Pinned:
		return refuse("Already at the bottom of the pinned ones")
	case dir < 0 && unpinned && p.Tasks[heads[lo-1]].Pinned:
		return refuse("Already at the top of the unpinned ones")
	case dir > 0:
		domain.SwapRanges(p.Tasks, heads[lo], heads[hi], domain.BlockEnd(p.Tasks, heads[hi]))
	default:
		domain.SwapRanges(p.Tasks, heads[lo-1], heads[lo], domain.BlockEnd(p.Tasks, heads[hi-1]))
	}
	p.UpdatedAt = domain.NowTimestamp()
	return nil
}
