package domain

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// TopLevel returns the place in tasks of each top-level row, in order.
func TopLevel(tasks []Task) []int {
	var heads []int
	for i := 0; i < len(tasks); i = BlockEnd(tasks, i) {
		heads = append(heads, i)
	}
	return heads
}

// Subtree is the rows under tasks[i], at every depth, sharing tasks' backing array and capped so an
// append to it never writes over the rows after.
func Subtree(tasks []Task, i int) []Task {
	end := BlockEnd(tasks, i)
	return tasks[i+1 : end : end]
}

// Categories derives the (category, row) pairs the TUI and the CLI work in from the rows: each
// top-level row with its subtree as Tasks. A change to a row shows in the project; a change to the
// category itself, or to the length of Tasks, does not.
func (p Project) Categories() []Category {
	n := 0
	for _, t := range p.Tasks {
		if t.ParentID == "" {
			n++
		}
	}
	cats := make([]Category, 0, n)
	for i := 0; i < len(p.Tasks); {
		end := topLevelEnd(p.Tasks, i)
		head := p.Tasks[i]
		cats = append(cats, Category{
			ID:        head.ID,
			Name:      head.Title,
			CreatedAt: head.CreatedAt,
			UpdatedAt: head.UpdatedAt,
			Pinned:    head.Pinned,
			Tasks:     p.Tasks[i+1 : end : end],
			Index:     i,
			Loose:     !head.IsNote(),
		})
		i = end
	}
	return cats
}

// CategoryAt is Categories()[index] without building the others; it panics out of range like indexing does.
func (p Project) CategoryAt(index int) Category {
	lo, hi, ok := p.categoryRange(index)
	if !ok {
		panic(fmt.Sprintf("category index %d out of range [0:%d]", index, len(p.Categories())))
	}
	head := p.Tasks[lo]
	return Category{
		ID:        head.ID,
		Name:      head.Title,
		CreatedAt: head.CreatedAt,
		UpdatedAt: head.UpdatedAt,
		Pinned:    head.Pinned,
		Tasks:     p.Tasks[lo+1 : hi : hi],
		Index:     lo,
		Loose:     !head.IsNote(),
	}
}

// topLevelEnd is the end of the top-level row i's block in rows kept in tree order: the next row with no parent.
func topLevelEnd(tasks []Task, i int) int {
	end := i + 1
	for end < len(tasks) && tasks[end].ParentID != "" {
		end++
	}
	return end
}

// categoryRange is the rows [lo, hi) of the index-th top-level row, head first.
func (p *Project) categoryRange(index int) (lo, hi int, ok bool) {
	if index < 0 {
		return 0, 0, false
	}
	for i := 0; i < len(p.Tasks); i = hi {
		hi = topLevelEnd(p.Tasks, i)
		if index == 0 {
			return i, hi, true
		}
		index--
	}
	return 0, 0, false
}

func (p *Project) FindCategoryByID(id string) (int, error) {
	n := 0
	for i := 0; i < len(p.Tasks); i = topLevelEnd(p.Tasks, i) {
		if p.Tasks[i].ID == id {
			return n, nil
		}
		n++
	}
	return -1, ErrCategoryNotFound
}

func (c *Category) FindTaskByID(id string) (int, error) {
	for i := range c.Tasks {
		if c.Tasks[i].ID == id {
			return i, nil
		}
	}
	return -1, ErrTaskNotFound
}

const minTaskIDPrefix = 4

// FindTask matches a full ID, an ID prefix or a title; separators never match.
func (p *Project) FindTask(selector string) (catIdx, taskIdx int, err error) {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return -1, -1, ErrTaskNotFound
	}
	needle := NormalizeName(selector)
	lower := strings.ToLower(selector)
	for c, cat := range p.Categories() {
		for t, task := range cat.Tasks {
			if !task.IsTask() {
				continue
			}
			if task.ID == selector ||
				(len(selector) >= minTaskIDPrefix && strings.HasPrefix(strings.ToLower(task.ID), lower)) ||
				NormalizeName(task.Title) == needle {
				return c, t, nil
			}
		}
	}
	return -1, -1, ErrTaskNotFound
}

// InsertRows puts rows at place at among the project's rows, as given: their parents are the caller's.
func (p *Project) InsertRows(at int, rows ...Task) {
	p.Tasks = slices.Insert(p.Tasks, at, rows...)
	p.UpdatedAt = NowTimestamp()
}

// FindTaskRow is FindTask's match as a place among the project's rows.
func (p *Project) FindTaskRow(selector string) (int, error) {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return -1, ErrTaskNotFound
	}
	needle := NormalizeName(selector)
	lower := strings.ToLower(selector)
	for i, task := range p.Tasks {
		if !task.IsTask() {
			continue
		}
		if task.ID == selector ||
			(len(selector) >= minTaskIDPrefix && strings.HasPrefix(strings.ToLower(task.ID), lower)) ||
			NormalizeName(task.Title) == needle {
			return i, nil
		}
	}
	return -1, ErrTaskNotFound
}

// CategoryHead is the note a category becomes.
func CategoryHead(c Category) Task {
	return Task{
		ID:        c.ID,
		Title:     c.Name,
		Kind:      KindNote,
		CreatedAt: c.CreatedAt,
		UpdatedAt: cmp.Or(c.UpdatedAt, c.CreatedAt),
		Pinned:    c.Pinned,
	}
}

// CategoryRows is a category as rows: its note, then its rows, those with no parent under the note.
func CategoryRows(c Category) []Task {
	rows := make([]Task, 0, len(c.Tasks)+1)
	rows = append(rows, CategoryHead(c))
	for _, t := range c.Tasks {
		if t.ParentID == "" {
			t.ParentID = c.ID
		}
		rows = append(rows, t)
	}
	return rows
}

func (p *Project) AddCategory(c Category) {
	p.InsertCategory(-1, c)
}

// InsertCategory puts c as a note with its rows among the top-level rows at index, last when out of range.
func (p *Project) InsertCategory(index int, c Category) {
	at := len(p.Tasks)
	if lo, _, ok := p.categoryRange(index); ok {
		at = lo
	}
	p.Tasks = slices.Insert(p.Tasks, at, CategoryRows(c)...)
	p.UpdatedAt = NowTimestamp()
}

func (p *Project) RemoveCategory(index int) error {
	lo, hi, ok := p.categoryRange(index)
	if !ok {
		return errors.New("category index out of range")
	}
	p.Tasks = slices.Delete(p.Tasks, lo, hi)
	p.UpdatedAt = NowTimestamp()
	return nil
}

func (p *Project) RenameCategory(index int, name string) error {
	lo, _, ok := p.categoryRange(index)
	if !ok {
		return errors.New("category index out of range")
	}
	if p.Tasks[lo].IsNote() && CategoryNameConflict(p.Categories(), name, index) >= 0 {
		return ErrDuplicateCategoryName
	}
	now := NowTimestamp()
	p.Tasks[lo].Title = name
	p.Tasks[lo].UpdatedAt = now
	p.UpdatedAt = now
	return nil
}

// AddCategoryWithID adds a note last, keeping an ID the caller minted; empty mints one.
func (p *Project) AddCategoryWithID(id, name string) (Category, error) {
	if CategoryNameConflict(p.Categories(), name, -1) >= 0 {
		return Category{}, ErrDuplicateCategoryName
	}
	cat, err := NewCategory(name)
	if err != nil {
		return Category{}, err
	}
	if id != "" {
		cat.ID = id
	}
	p.AddCategory(cat)
	cats := p.Categories()
	return cats[len(cats)-1], nil
}

// AddTask puts task last in category ci, a row with no parent under the category.
func (p *Project) AddTask(ci int, task Task) {
	p.InsertTask(ci, -1, task)
}

// InsertTask puts task at index of category ci's rows, last when out of range, a row with no parent
// under the category.
func (p *Project) InsertTask(ci, index int, task Task) {
	p.InsertTasks(ci, index, []Task{task})
}

// InsertTasks is InsertTask for a run of rows, those with no parent going under the category.
func (p *Project) InsertTasks(ci, index int, rows []Task) {
	lo, hi, ok := p.categoryRange(ci)
	if !ok {
		return
	}
	rows = slices.Clone(rows)
	for i := range rows {
		if rows[i].ParentID == "" {
			rows[i].ParentID = p.Tasks[lo].ID
		}
	}
	at := hi
	if index >= 0 && lo+1+index < hi {
		at = lo + 1 + index
	}
	p.Tasks = slices.Insert(p.Tasks, at, rows...)
}

// CategoryCopy is c apart from a project's rows: its Tasks cloned, and its direct rows without a
// parent, the way a category holds them outside the project.
func CategoryCopy(c Category) Category {
	c.Tasks = slices.Clone(c.Tasks)
	if c.Tasks == nil {
		c.Tasks = []Task{}
	}
	for i := range c.Tasks {
		if c.Tasks[i].ParentID == c.ID {
			c.Tasks[i].ParentID = ""
		}
	}
	return c
}

func (p *Project) RemoveTask(ci, index int) error {
	lo, hi, ok := p.categoryRange(ci)
	if !ok || index < 0 || lo+1+index >= hi {
		return errors.New("task index out of range")
	}
	p.Tasks = slices.Delete(p.Tasks, lo+1+index, lo+2+index)
	return nil
}

// RemoveTaskBlock removes row i of category ci with its subtree.
func (p *Project) RemoveTaskBlock(ci, i int) {
	lo, hi, ok := p.categoryRange(ci)
	if !ok || i < 0 || lo+1+i >= hi {
		return
	}
	at := lo + 1 + i
	p.Tasks = slices.Delete(p.Tasks, at, BlockEnd(p.Tasks, at))
}

// UniqueCategoryName returns name, or name with the first free " (n)" suffix
// from 2 up when a category in cats already carries it.
func UniqueCategoryName(cats []Category, name string) string {
	candidate := name
	for n := 2; CategoryNameConflict(cats, candidate, -1) >= 0; n++ {
		candidate = fmt.Sprintf("%s (%d)", name, n)
	}
	return candidate
}

// CategoryNameConflict is the one name rule, unique among the top-level notes: a clash's index, or -1.
func CategoryNameConflict(cats []Category, name string, except int) int {
	normalized := NormalizeName(name)
	for i, cat := range cats {
		if i != except && !cat.Loose && NormalizeName(cat.Name) == normalized {
			return i
		}
	}
	return -1
}

// NoteNameConflict is the one name rule among the rows: the place of the top-level note other than
// the row exceptID that already carries name, or -1.
func NoteNameConflict(tasks []Task, name, exceptID string) int {
	normalized := NormalizeName(name)
	for _, i := range TopLevel(tasks) {
		if tasks[i].IsNote() && tasks[i].ID != exceptID && NormalizeName(tasks[i].Title) == normalized {
			return i
		}
	}
	return -1
}

// MergeNotes appends the rows under the top-level note srcID to the top-level note dstID, under a
// separator named after src, and drops src.
func (p *Project) MergeNotes(srcID, dstID string) error {
	src, dst := -1, -1
	for _, i := range TopLevel(p.Tasks) {
		switch p.Tasks[i].ID {
		case srcID:
			src = i
		case dstID:
			dst = i
		}
	}
	if src < 0 || dst < 0 {
		return errors.New("category not found")
	}
	if src == dst {
		return errors.New("cannot merge a category into itself")
	}
	if !p.Tasks[src].IsNote() {
		return errors.New("only a note merges as a category")
	}
	srcHead := p.Tasks[src]
	rows := slices.Clone(Subtree(p.Tasks, src))
	if len(rows) > 0 {
		sep, err := NewSeparator()
		if err != nil {
			return err
		}
		sep.Title = strings.TrimSpace(srcHead.Title)
		sep.ParentID = dstID
		for i := range rows {
			if rows[i].ParentID == srcHead.ID {
				rows[i].ParentID = dstID
			}
		}
		rows = append([]Task{sep}, rows...)
	}
	p.Tasks = slices.Delete(p.Tasks, src, BlockEnd(p.Tasks, src))
	at := slices.IndexFunc(p.Tasks, func(t Task) bool { return t.ID == dstID })
	p.Tasks = slices.Insert(p.Tasks, BlockEnd(p.Tasks, at), rows...)
	p.UpdatedAt = NowTimestamp()
	return nil
}

// MergeCategory appends src's rows to dst under a separator named src.
func (p *Project) MergeCategory(src, dst int) error {
	slo, shi, sok := p.categoryRange(src)
	dlo, _, dok := p.categoryRange(dst)
	if !sok || !dok {
		return errors.New("category index out of range")
	}
	if src == dst {
		return errors.New("cannot merge a category into itself")
	}
	if !p.Tasks[slo].IsNote() {
		return errors.New("only a note merges as a category")
	}
	srcHead, dstID := p.Tasks[slo], p.Tasks[dlo].ID
	rows := slices.Clone(p.Tasks[slo+1 : shi])
	if len(rows) > 0 {
		sep, err := NewSeparator()
		if err != nil {
			return err
		}
		sep.Title = strings.TrimSpace(srcHead.Title)
		sep.ParentID = dstID
		for i := range rows {
			if rows[i].ParentID == srcHead.ID {
				rows[i].ParentID = dstID
			}
		}
		rows = append([]Task{sep}, rows...)
	}
	p.Tasks = slices.Delete(p.Tasks, slo, shi)
	_, dhi, _ := p.categoryRange(dstIndexAfter(src, dst))
	p.Tasks = slices.Insert(p.Tasks, dhi, rows...)
	p.UpdatedAt = NowTimestamp()
	return nil
}

// dstIndexAfter is dst's index once src, a top-level row, is gone.
func dstIndexAfter(src, dst int) int {
	if src < dst {
		return dst - 1
	}
	return dst
}

// SettlePinned puts the pinned top-level rows first, the order otherwise kept: a row pinned last
// ends the pinned run, one unpinned starts the rest.
func (p *Project) SettlePinned() {
	p.Tasks = SettlePinned(p.Tasks)
}

// SettlePinned is tasks with the pinned top-level blocks first, each run in its order.
func SettlePinned(tasks []Task) []Task {
	heads := TopLevel(tasks)
	if !slices.ContainsFunc(heads, func(i int) bool { return tasks[i].Pinned }) {
		return tasks
	}
	out := make([]Task, 0, len(tasks))
	for _, pinned := range []bool{true, false} {
		for _, i := range heads {
			if tasks[i].Pinned == pinned {
				out = append(out, tasks[i:BlockEnd(tasks, i)]...)
			}
		}
	}
	return out
}

// ReverseCategories reverses the pinned and the unpinned run; it is its own inverse.
func (p *Project) ReverseCategories() {
	heads := TopLevel(p.Tasks)
	if len(heads) < 2 {
		return
	}
	out := make([]Task, 0, len(p.Tasks))
	for k := len(heads) - 1; k >= 0; k-- {
		out = append(out, p.Tasks[heads[k]:BlockEnd(p.Tasks, heads[k])]...)
	}
	p.Tasks = SettlePinned(out)
	p.UpdatedAt = NowTimestamp()
}

// MoveTask moves row taskIdx of category srcCatIdx, with its subtree, to the end of dstCatIdx.
func (p *Project) MoveTask(srcCatIdx, taskIdx, dstCatIdx int) error {
	slo, shi, ok := p.categoryRange(srcCatIdx)
	if !ok {
		return errors.New("source category index out of range")
	}
	if _, _, ok := p.categoryRange(dstCatIdx); !ok {
		return errors.New("destination category index out of range")
	}
	if srcCatIdx == dstCatIdx {
		return errors.New("source and destination categories are the same")
	}
	if taskIdx < 0 || slo+1+taskIdx >= shi {
		return errors.New("task index out of range")
	}
	now := NowTimestamp()
	at := slo + 1 + taskIdx
	end := BlockEnd(p.Tasks, at)
	block := slices.Clone(p.Tasks[at:end])
	p.Tasks = slices.Delete(p.Tasks, at, end)
	dlo, dhi, _ := p.categoryRange(dstCatIdx)
	dstID := p.Tasks[dlo].ID
	if block[0].ParentID != dstID {
		block[0].ParentID = dstID
		block[0].UpdatedAt = now
	}
	p.Tasks = slices.Insert(p.Tasks, dhi, block...)
	p.UpdatedAt = now
	return nil
}

// UniqueNoteNames renames the top-level notes that carry a name an earlier one already holds.
func (p *Project) UniqueNoteNames() {
	cats := p.Categories()
	for i, c := range cats {
		if c.Loose {
			continue
		}
		name := UniqueCategoryName(cats[:i], c.Name)
		if name != c.Name {
			p.Tasks[c.Index].Title = name
			cats[i].Name = name
		}
	}
}

// Rows is the rows of cats, each category as its note then its rows, in order.
func Rows(cats []Category) []Task {
	var rows []Task
	for i, c := range cats {
		if c.ID == "" {
			c.ID = "category-" + strconv.Itoa(i)
		}
		rows = append(rows, CategoryRows(c)...)
	}
	return rows
}

// LegacyShape is p's rows as the schema 5 categories a phone or web build that predates top-level
// rows reads: each top-level note is a category holding its subtree, its direct rows with no parent;
// a run of loose top-level rows gathers into one untitled category. Rows(LegacyShape(p)) is p.Tasks
// when p has no loose top-level row.
func LegacyShape(p Project) []Category {
	var cats []Category
	var loose *Category
	for i := 0; i < len(p.Tasks); {
		end := BlockEnd(p.Tasks, i)
		head := p.Tasks[i]
		if !head.IsNote() {
			if loose == nil {
				cats = append(cats, Category{ID: "loose-" + head.ID, Name: UniqueCategoryName(cats, "Untitled")})
				loose = &cats[len(cats)-1]
			}
			loose.Tasks = append(loose.Tasks, p.Tasks[i:end]...)
			i = end
			continue
		}
		loose = nil
		c := Category{
			ID:        head.ID,
			Name:      head.Title,
			CreatedAt: head.CreatedAt,
			UpdatedAt: head.UpdatedAt,
			Pinned:    head.Pinned,
			Tasks:     slices.Clone(p.Tasks[i+1 : end]),
		}
		for j := range c.Tasks {
			if c.Tasks[j].ParentID == head.ID {
				c.Tasks[j].ParentID = ""
			}
		}
		cats = append(cats, c)
		i = end
	}
	return cats
}
