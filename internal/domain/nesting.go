package domain

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// A row's subtree follows it, children in order, at any depth; a separator stays top-level and holds nothing.

var (
	ErrNothingToNest = errors.New("nothing above to nest under")
	ErrNotNested     = errors.New("not nested")
	ErrSeparatorNest = errors.New("a separator can't nest")
	ErrNotContiguous = errors.New("not contiguous")
	ErrMixedLevels   = errors.New("mixes levels")
)

// Nests reports whether the row can hold rows or sit under one: a task or a note.
func (t Task) Nests() bool {
	return t.IsTask() || t.IsNote()
}

// BlockEnd is one past the last row of tasks[i]'s subtree, or i+1 for a row with no children.
func BlockEnd(tasks []Task, i int) int {
	id := tasks[i].ID
	end := i + 1
	// Every top-level row's parent is "", so an ID-less row would adopt all that follow it.
	if id == "" || end >= len(tasks) || tasks[end].ParentID != id {
		return end
	}
	// Tree order: a row's parent is on the path of ancestors of the row before it.
	var buf [16]string
	path := append(buf[:0], id)
	for end < len(tasks) {
		parent := tasks[end].ParentID
		if parent == "" {
			break
		}
		k := len(path) - 1
		for k >= 0 && path[k] != parent {
			k--
		}
		if k < 0 {
			break
		}
		path = append(path[:k+1], tasks[end].ID)
		end++
	}
	return end
}

// ParentIndex returns the index of tasks[i]'s parent, or -1 when it is top-level.
func ParentIndex(tasks []Task, i int) int {
	parent := tasks[i].ParentID
	if parent == "" {
		return -1
	}
	for j := i - 1; j >= 0; j-- {
		if tasks[j].ID == parent {
			return j
		}
	}
	return -1
}

func RootIndex(tasks []Task, i int) int {
	for p := ParentIndex(tasks, i); p >= 0; p = ParentIndex(tasks, i) {
		i = p
	}
	return i
}

func Depth(tasks []Task, i int) int {
	depth := 0
	for p := ParentIndex(tasks, i); p >= 0; p = ParentIndex(tasks, p) {
		depth++
	}
	return depth
}

func Depths(tasks []Task) []int {
	depths := make([]int, len(tasks))
	at := make(map[string]int, len(tasks))
	for i, t := range tasks {
		if p, ok := at[t.ParentID]; ok && t.ParentID != "" {
			depths[i] = depths[p] + 1
		}
		at[t.ID] = i
	}
	return depths
}

// LastBlockStart expects tasks[lo:hi] to be a run of whole sibling blocks.
func LastBlockStart(tasks []Task, lo, hi int) int {
	i := hi - 1
	for i > lo && tasks[i].ParentID != tasks[lo].ParentID {
		p := ParentIndex(tasks, i)
		if p < 0 {
			break
		}
		i = p
	}
	return i
}

// CoverBlocks returns the run [lo, hi) idxs cover once each row brings its subtree: whole sibling blocks.
func CoverBlocks(tasks []Task, idxs []int) (int, int, error) {
	if len(idxs) == 0 {
		return 0, 0, ErrNotContiguous
	}
	covered := make(map[int]bool)
	lo, hi := len(tasks), 0
	for _, i := range idxs {
		end := BlockEnd(tasks, i)
		for j := i; j < end; j++ {
			covered[j] = true
		}
		lo, hi = min(lo, i), max(hi, end)
	}
	if len(covered) != hi-lo {
		return lo, hi, ErrNotContiguous
	}
	i := lo
	for i < hi {
		if tasks[i].ParentID != tasks[lo].ParentID {
			return lo, hi, ErrMixedLevels
		}
		i = BlockEnd(tasks, i)
	}
	if i != hi {
		return lo, hi, ErrMixedLevels
	}
	return lo, hi, nil
}

// SiblingSlot moves index back to the start of the block holding it among parent's children, the
// top-level rows for parent -1, and keeps it inside the parent's block.
func SiblingSlot(tasks []Task, parent, index int) int {
	lo, hi := 0, len(tasks)
	if parent >= 0 {
		lo, hi = parent+1, BlockEnd(tasks, parent)
	}
	index = max(lo, min(index, hi))
	for i := lo; i < hi; {
		end := BlockEnd(tasks, i)
		if index < end {
			return i
		}
		i = end
	}
	return hi
}

// SettleParents puts the rows that came without their parent under parentID (true), or under scope,
// the parent of the top level of the list they land in, when parentID is empty or one of them is a
// separator; the others keep the parent they came with.
func SettleParents(rows []Task, parentID, scope string) bool {
	came := make(map[string]bool, len(rows))
	for _, row := range rows {
		if row.ID != "" {
			came[row.ID] = true
		}
	}
	nest := parentID != ""
	for _, row := range rows {
		if !came[row.ParentID] && !row.Nests() {
			nest = false
		}
	}
	for i := range rows {
		switch {
		case came[rows[i].ParentID]:
		case nest:
			rows[i].ParentID = parentID
		default:
			rows[i].ParentID = scope
		}
	}
	return nest
}

// PickBlocks returns the picked rows, each with its subtree, in the order tasks holds them.
func PickBlocks(tasks []Task, picked map[string]bool) []Task {
	var out []Task
	for i := 0; i < len(tasks); {
		end := i + 1
		if picked[tasks[i].ID] {
			end = BlockEnd(tasks, i)
			out = append(out, tasks[i:end]...)
		}
		i = end
	}
	return out
}

func HasChildren(tasks []Task, i int) bool {
	return i+1 < len(tasks) && tasks[i].ID != "" && tasks[i+1].ParentID == tasks[i].ID
}

func DescendantCount(tasks []Task, i int) int {
	return BlockEnd(tasks, i) - i - 1
}

func NestTarget(tasks []Task, lo, hi int) (int, error) {
	if lo <= 0 || hi > len(tasks) || lo >= hi {
		return -1, ErrNothingToNest
	}
	for i := lo; i < hi; i = BlockEnd(tasks, i) {
		if !tasks[i].Nests() {
			return -1, ErrSeparatorNest
		}
	}
	target, _, ok := SiblingBlock(tasks, lo, -1)
	if !ok || !tasks[target].Nests() {
		return -1, ErrNothingToNest
	}
	return target, nil
}

// unnest moves the sibling blocks tasks[lo:hi] one level up, right after their parent's block, and returns their new start.
func unnest(tasks []Task, lo, hi int) (int, error) {
	parent := ParentIndex(tasks, lo)
	if parent < 0 {
		return lo, ErrNotNested
	}
	end := BlockEnd(tasks, parent)
	for i := lo; i < hi; i = BlockEnd(tasks, i) {
		if tasks[i].ParentID != tasks[parent].ID {
			return lo, ErrMixedLevels
		}
	}
	for i := lo; i < hi; i = BlockEnd(tasks, i) {
		tasks[i].ParentID = tasks[parent].ParentID
	}
	SwapRanges(tasks, lo, hi, end)
	return lo + end - hi, nil
}

// SiblingBlock returns the sibling block [lo, hi) next to tasks[i]'s own in direction dir.
func SiblingBlock(tasks []Task, i, dir int) (int, int, bool) {
	parent := tasks[i].ParentID
	if dir > 0 {
		next := BlockEnd(tasks, i)
		if next >= len(tasks) || tasks[next].ParentID != parent {
			return 0, 0, false
		}
		return next, BlockEnd(tasks, next), true
	}
	for prev := i - 1; prev >= 0; prev = ParentIndex(tasks, prev) {
		if tasks[prev].ParentID == parent {
			return prev, i, true
		}
	}
	return 0, 0, false
}

// moveBlock swaps tasks[i]'s block with the next sibling block in dir; returns i's new index.
func moveBlock(tasks []Task, i, dir int) (int, bool) {
	lo, hi, ok := SiblingBlock(tasks, i, dir)
	if !ok {
		return i, false
	}
	end := BlockEnd(tasks, i)
	if dir > 0 {
		SwapRanges(tasks, i, lo, hi)
		return i + hi - lo, true
	}
	SwapRanges(tasks, lo, i, end)
	return lo, true
}

// SwapRanges swaps the adjacent ranges [a, b) and [b, c) of items.
func SwapRanges[T any](items []T, a, b, c int) {
	slices.Reverse(items[a:b])
	slices.Reverse(items[b:c])
	slices.Reverse(items[a:c])
}

// normalizeCategoryRows repairs the rows of a category of a file older than schema 6, where a separator
// is never a child.
func normalizeCategoryRows(tasks []Task) []Task {
	first := make(map[string]int, len(tasks))
	for i, t := range tasks {
		if _, dup := first[t.ID]; !dup {
			first[t.ID] = i
		}
	}
	parentOf := make([]int, len(tasks))
	for i, t := range tasks {
		parentOf[i] = -1
		if j, ok := first[t.ParentID]; ok && t.ParentID != "" && j != i && t.Nests() && tasks[j].Nests() {
			parentOf[i] = j
		}
	}
	for i := range tasks {
		for j, steps := parentOf[i], 0; j >= 0 && steps <= len(tasks); j, steps = parentOf[j], steps+1 {
			if j == i {
				parentOf[i] = -1
				break
			}
		}
	}

	children := make(map[int][]int)
	for i, j := range parentOf {
		if j >= 0 {
			children[j] = append(children[j], i)
		}
	}
	out := make([]Task, 0, len(tasks))
	var emit func(i int)
	emit = func(i int) {
		out = append(out, tasks[i])
		for _, c := range children[i] {
			emit(c)
		}
	}
	for i := range tasks {
		if parentOf[i] < 0 {
			at := len(out)
			emit(i)
			out[at].ParentID = ""
		}
	}
	return out
}

// NormalizeRows implements the repair docs/file-format.md promises; change them together. A row's
// parent must be a task or a note before it; a separator is a leaf and sits only under a top-level
// row, and only top-level rows are pinned.
func NormalizeRows(tasks []Task) []Task {
	first := make(map[string]int, len(tasks))
	for i, t := range tasks {
		if _, dup := first[t.ID]; !dup {
			first[t.ID] = i
		}
	}
	parentOf := make([]int, len(tasks))
	for i, t := range tasks {
		parentOf[i] = -1
		if j, ok := first[t.ParentID]; ok && t.ParentID != "" && j != i && t.Nests() && tasks[j].Nests() {
			parentOf[i] = j
		}
	}
	for i := range tasks {
		for j, steps := parentOf[i], 0; j >= 0 && steps <= len(tasks); j, steps = parentOf[j], steps+1 {
			if j == i {
				parentOf[i] = -1
				break
			}
		}
	}
	for i, t := range tasks {
		if j, ok := first[t.ParentID]; ok && t.ParentID != "" && t.IsSeparator() && j != i && tasks[j].Nests() && parentOf[j] < 0 {
			parentOf[i] = j
		}
	}

	children := make(map[int][]int)
	for i, j := range parentOf {
		if j >= 0 {
			children[j] = append(children[j], i)
		}
	}
	out := make([]Task, 0, len(tasks))
	var emit func(i int)
	emit = func(i int) {
		out = append(out, tasks[i])
		for _, c := range children[i] {
			emit(c)
		}
	}
	for i := range tasks {
		if parentOf[i] < 0 {
			at := len(out)
			emit(i)
			out[at].ParentID = ""
		}
	}
	for i := range out {
		if out[i].ParentID != "" {
			out[i].Pinned = false
		}
	}
	return out
}

// NormalizeNesting turns a file older than schema 6 into rows (its categories into top-level notes,
// its sub-categories into notes under them) and repairs the rows; it changes nothing in a project
// it already settled, and stamps nothing, so every device settles a file the same way.
func NormalizeNesting(p *Project) {
	foldSubCategories(p)
	migrateCategories(p)
	p.Tasks = NormalizeRows(p.Tasks)
	p.SettlePinned()
}

// migrateCategories turns each category into a note with the category's ID, name, pin and stamps,
// followed by its rows: those with no parent, separators included, go under the note.
func migrateCategories(p *Project) {
	if len(p.LegacyCategories) == 0 {
		p.LegacyCategories = nil
		return
	}
	taken := make(map[string]bool, len(p.Tasks))
	for _, t := range p.Tasks {
		taken[t.ID] = true
	}
	for _, c := range p.LegacyCategories {
		for _, t := range c.Tasks {
			taken[t.ID] = true
		}
	}
	notes := make([]Category, 0, len(p.LegacyCategories))
	for _, c := range p.LegacyCategories {
		c.Name = strings.TrimSpace(c.Name)
		if c.Name == "" {
			c.Name = "Untitled"
		}
		c.Name = UniqueCategoryName(notes, c.Name)
		c.Tasks = normalizeCategoryRows(c.Tasks)
		if taken[c.ID] {
			c = withFreeID(c, taken)
		}
		taken[c.ID] = true
		notes = append(notes, c)
		p.Tasks = append(p.Tasks, CategoryRows(c)...)
	}
	p.LegacyCategories = nil
}

// withFreeID gives c an ID derived from its own, the same on every device, that no row holds.
func withFreeID(c Category, taken map[string]bool) Category {
	sum := sha256.Sum256([]byte(c.ID))
	base := c.ID[:min(len(c.ID), MaxIDLen-16)] + "-" + hex.EncodeToString(sum[:4])
	id := base
	for n := 2; taken[id]; n++ {
		id = fmt.Sprintf("%s-%d", base, n)
	}
	c.ID = id
	return c
}

// foldSubCategories gives each sub-category's rows to its parent, under a note that takes the
// sub-category's ID and name, after the parent's own rows and in the order the list showed them:
// pinned first. It stamps nothing, so every device folds a file the same way.
func foldSubCategories(p *Project) {
	cats := p.LegacyCategories
	if !slices.ContainsFunc(cats, func(c Category) bool { return c.LegacyParentID != "" }) {
		return
	}
	at := make(map[string]int, len(cats))
	for i, c := range cats {
		if _, dup := at[c.ID]; !dup {
			at[c.ID] = i
		}
	}
	parentOf := make([]int, len(cats))
	for i, c := range cats {
		parentOf[i] = -1
		if j, ok := at[c.LegacyParentID]; ok && c.LegacyParentID != "" && j != i {
			parentOf[i] = j
		}
	}
	subs := make(map[int][]int)
	for i, parent := range parentOf {
		if parent >= 0 && parentOf[parent] < 0 {
			subs[parent] = append(subs[parent], i)
		}
	}
	folded := make(map[int]bool)
	for parent, list := range subs {
		slices.SortStableFunc(list, func(a, b int) int {
			return cmp.Compare(pinRank(cats[a]), pinRank(cats[b]))
		})
		for _, i := range list {
			cats[parent].Tasks = append(cats[parent].Tasks, subCategoryRows(cats[i])...)
			folded[i] = true
		}
	}
	kept := cats[:0]
	var stayed []int
	for i, c := range cats {
		if !folded[i] {
			if c.LegacyParentID != "" {
				stayed = append(stayed, len(kept))
			}
			c.LegacyParentID = ""
			kept = append(kept, c)
		}
	}
	for _, i := range stayed {
		kept[i].Name = UniqueCategoryName(slices.Concat(kept[:i], kept[i+1:]), kept[i].Name)
	}
	p.LegacyCategories = kept
}

// subCategoryRows is the note a sub-category becomes, then its rows under it. A separator can't
// nest: a labelled one becomes a note holding its section, an unlabelled one only ends a section.
func subCategoryRows(sub Category) []Task {
	head := Task{
		ID:        sub.ID,
		Title:     strings.TrimSpace(sub.Name),
		Kind:      KindNote,
		CreatedAt: sub.CreatedAt,
		UpdatedAt: cmp.Or(sub.UpdatedAt, sub.CreatedAt),
	}
	if head.Title == "" {
		head.Title = "Untitled"
	}
	rows := []Task{head}
	section := head.ID
	for _, t := range normalizeCategoryRows(sub.Tasks) {
		switch {
		case t.IsSeparator() && strings.TrimSpace(t.Title) == "":
			section = head.ID
			continue
		case t.IsSeparator():
			t.Kind, t.ParentID = KindNote, head.ID
			section = t.ID
		case t.ParentID == "":
			t.ParentID = section
		}
		rows = append(rows, t)
	}
	return rows
}

func pinRank(c Category) int {
	if c.Pinned {
		return 0
	}
	return 1
}

func (c *Category) IndentTasks(lo, hi int) error {
	parent, err := NestTarget(c.Tasks, lo, hi)
	if err != nil {
		return err
	}
	now := NowTimestamp()
	for i := lo; i < hi; i = BlockEnd(c.Tasks, i) {
		c.Tasks[i].ParentID = c.Tasks[parent].ID
		c.Tasks[i].UpdatedAt = now
	}
	c.UpdatedAt = now
	return nil
}

func (c *Category) OutdentTasks(lo, hi int) (int, error) {
	heads := make(map[string]bool)
	for i := lo; i < hi; i = BlockEnd(c.Tasks, i) {
		heads[c.Tasks[i].ID] = true
	}
	at, err := unnest(c.Tasks, lo, hi)
	if err != nil {
		return lo, err
	}
	now := NowTimestamp()
	for i := at; i < at+hi-lo; i++ {
		if heads[c.Tasks[i].ID] {
			c.Tasks[i].UpdatedAt = now
		}
	}
	c.UpdatedAt = now
	return at, nil
}

// Progress counts the tasks under tasks[i], at every depth, and the finished ones among them.
func Progress(tasks []Task, i int) (done, total int) {
	for _, t := range tasks[i+1 : BlockEnd(tasks, i)] {
		if !t.IsTask() {
			continue
		}
		total++
		if t.Status == StatusCompleted || t.Status == StatusCancelled {
			done++
		}
	}
	return done, total
}

// ChildProgress counts the tasks under c.Tasks[i], at every depth, and the finished ones among them.
func (c *Category) ChildProgress(i int) (done, total int) {
	for _, t := range c.Tasks[i+1 : BlockEnd(c.Tasks, i)] {
		if !t.IsTask() {
			continue
		}
		total++
		if t.Status == StatusCompleted || t.Status == StatusCancelled {
			done++
		}
	}
	return done, total
}

func (c *Category) MoveTaskBlock(i, dir int) (int, bool) {
	at, ok := moveBlock(c.Tasks, i, dir)
	if ok {
		c.UpdatedAt = NowTimestamp()
	}
	return at, ok
}

func (c *Category) ReleaseChildren(i int) {
	now := NowTimestamp()
	id, parent := c.Tasks[i].ID, c.Tasks[i].ParentID
	for j, end := i+1, BlockEnd(c.Tasks, i); j < end; j++ {
		if c.Tasks[j].ParentID == id {
			c.Tasks[j].ParentID = parent
			c.Tasks[j].UpdatedAt = now
		}
	}
}

func ShowAncestors(tasks []Task, shown []bool) {
	at := make(map[string]int, len(tasks))
	for i, t := range tasks {
		at[t.ID] = i
	}
	for i := len(tasks) - 1; i >= 0; i-- {
		if !shown[i] || tasks[i].ParentID == "" {
			continue
		}
		if p, ok := at[tasks[i].ParentID]; ok {
			shown[p] = true
		}
	}
}
