package app

import (
	"maps"
	"slices"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

var filterStatuses = []string{
	domain.StatusTodo,
	domain.StatusInProgress,
	domain.StatusCompleted,
	domain.StatusCancelled,
}

var filterPriorities = domain.PriorityOrder

// filterTagColors lists the tag filter rows: the palette followed by a trailing
// "" "untagged" bucket, which matches tasks that carry no tag color.
var filterTagColors = append(append([]string{}, domain.TagColorCycle...), "")

type FilterView int

const (
	FilterViewHub FilterView = iota
	FilterViewStatus
	FilterViewPriority
	FilterViewCategory
	FilterViewTag
	FilterViewSection
)

// The hub's rows, in the order the whole project's hub lists them.
const (
	FilterHubStatus int = iota
	FilterHubPriority
	FilterHubCategory
	FilterHubSection
	FilterHubTag
	FilterHubOwn
	FilterHubClearAll
)

var (
	filterHubRows = []int{FilterHubStatus, FilterHubPriority, FilterHubCategory, FilterHubSection, FilterHubTag, FilterHubOwn, FilterHubClearAll}
	filterOwnRows = []int{FilterHubStatus, FilterHubPriority, FilterHubTag, FilterHubClearAll}
)

// filterLists holds the values a filter keeps: a row must match every list that isn't empty.
type filterLists struct {
	statuses   map[string]bool
	priorities map[string]bool
	tags       map[string]bool
}

func newFilterLists() filterLists {
	return filterLists{statuses: make(map[string]bool), priorities: make(map[string]bool), tags: make(map[string]bool)}
}

func (l filterLists) empty() bool {
	return len(l.statuses) == 0 && len(l.priorities) == 0 && len(l.tags) == 0
}

func (l filterLists) count() int { return len(l.statuses) + len(l.priorities) + len(l.tags) }

func (l filterLists) matchesTask(task domain.Task) bool {
	return (len(l.statuses) == 0 || l.statuses[task.Status]) &&
		(len(l.priorities) == 0 || l.priorities[task.Priority]) &&
		(len(l.tags) == 0 || l.tags[task.TagColor])
}

// matchesLine is a note's own verdict: it has no status or priority to fail, so only a tag list hides it.
func (l filterLists) matchesLine(line domain.Task) bool {
	return len(l.tags) == 0 || l.tags[line.TagColor]
}

func (l filterLists) equal(o filterLists) bool {
	return maps.Equal(l.statuses, o.statuses) && maps.Equal(l.priorities, o.priorities) && maps.Equal(l.tags, o.tags)
}

type FilterState struct {
	view             FilterView
	hubSelected      int
	statusSelected   int
	prioritySelected int
	categorySelected int
	sectionSelected  int
	tagSelected      int
	statuses         map[string]bool
	priorities       map[string]bool
	categories       map[string]bool
	tags             map[string]bool
	sections         map[string]bool
	// own holds each category's own lists, which apply to its rows only.
	own map[string]filterLists
	// scope is the category whose own lists the dialog edits, "" for the whole project's.
	scope string
	// off keeps the values but shows every task.
	off bool
	// held stays shown until the cursor leaves it: tasks an edit took out of the filter.
	held map[string]bool
	// peek is the category whose hidden rows show until the cursor leaves it.
	peek string
}

func NewFilterState() FilterState {
	return FilterState{
		view:       FilterViewHub,
		statuses:   make(map[string]bool),
		priorities: make(map[string]bool),
		categories: make(map[string]bool),
		tags:       make(map[string]bool),
		sections:   make(map[string]bool),
		own:        make(map[string]filterLists),
	}
}

func (f *FilterState) View() FilterView {
	return f.view
}

func (f *FilterState) SetView(v FilterView) {
	f.view = v
}

func (f *FilterState) ResetToHub() {
	f.view = FilterViewHub
}

func (f *FilterState) hubRows() []int {
	if f.scope != "" {
		return filterOwnRows
	}
	return filterHubRows
}

// HubSelected is the hub row the cursor is on, as a FilterHub value.
func (f *FilterState) HubSelected() int {
	rows := f.hubRows()
	return rows[min(f.hubSelected, len(rows)-1)]
}

// Scope is the category whose own filter the dialog edits, "" for the whole project's.
func (f *FilterState) Scope() string { return f.scope }

// enterScope edits the category's own filter, from its hub's first row.
func (f *FilterState) enterScope(categoryID string) {
	f.scope, f.view, f.hubSelected = categoryID, FilterViewHub, 0
}

// leaveScope goes back to the whole project's hub, on the category's own row.
func (f *FilterState) leaveScope() {
	f.scope, f.view, f.hubSelected = "", FilterViewHub, slices.Index(filterHubRows, FilterHubOwn)
}

func (f *FilterState) Selected() int {
	switch f.view {
	case FilterViewStatus:
		return f.statusSelected
	case FilterViewPriority:
		return f.prioritySelected
	case FilterViewCategory:
		return f.categorySelected
	case FilterViewSection:
		return f.sectionSelected
	case FilterViewTag:
		return f.tagSelected
	default:
		return f.hubSelected
	}
}

func (f *FilterState) MoveUp() {
	switch f.view {
	case FilterViewHub:
		if f.hubSelected > 0 {
			f.hubSelected--
		}
	case FilterViewStatus:
		if f.statusSelected > 0 {
			f.statusSelected--
		}
	case FilterViewPriority:
		if f.prioritySelected > 0 {
			f.prioritySelected--
		}
	case FilterViewCategory:
		if f.categorySelected > 0 {
			f.categorySelected--
		}
	case FilterViewSection:
		if f.sectionSelected > 0 {
			f.sectionSelected--
		}
	case FilterViewTag:
		if f.tagSelected > 0 {
			f.tagSelected--
		}
	}
}

func (f *FilterState) MoveDown(tasks []domain.Task) {
	switch f.view {
	case FilterViewHub:
		if f.hubSelected < len(f.hubRows())-1 {
			f.hubSelected++
		}
	case FilterViewStatus:
		if f.statusSelected < len(filterStatuses)-1 {
			f.statusSelected++
		}
	case FilterViewPriority:
		if f.prioritySelected < len(filterPriorities)-1 {
			f.prioritySelected++
		}
	case FilterViewCategory:
		if f.categorySelected < len(filterCards(tasks))-1 {
			f.categorySelected++
		}
	case FilterViewSection:
		if f.sectionSelected < len(filterSections(tasks))-1 {
			f.sectionSelected++
		}
	case FilterViewTag:
		if f.tagSelected < len(filterTagColors)-1 {
			f.tagSelected++
		}
	}
}

// filterCards lists the places of the top-level rows the category filter offers: each card's header.
func filterCards(tasks []domain.Task) []int {
	var cards []int
	for _, i := range domain.TopLevel(tasks) {
		if headed(tasks, i) {
			cards = append(cards, i)
		}
	}
	return cards
}

// filterSections lists the places of the separators under a header, in the order they show.
func filterSections(tasks []domain.Task) []int {
	var refs []int
	for _, b := range blocks(tasks) {
		for i, task := range b.rows {
			if task.IsSeparator() {
				refs = append(refs, b.at+1+i)
			}
		}
	}
	return refs
}

func (f *FilterState) ToggleSelected(tasks []domain.Task) {
	f.releaseHeld()
	f.endPeek()
	f.off = false
	lists := f.editedLists()
	switch f.view {
	case FilterViewStatus:
		if f.statusSelected >= 0 && f.statusSelected < len(filterStatuses) {
			toggleSetMember(lists.statuses, filterStatuses[f.statusSelected])
		}
	case FilterViewPriority:
		if f.prioritySelected >= 0 && f.prioritySelected < len(filterPriorities) {
			toggleSetMember(lists.priorities, filterPriorities[f.prioritySelected])
		}
	case FilterViewCategory:
		if cards := filterCards(tasks); f.categorySelected >= 0 && f.categorySelected < len(cards) {
			toggleSetMember(f.categories, tasks[cards[f.categorySelected]].ID)
		}
	case FilterViewSection:
		if refs := filterSections(tasks); f.sectionSelected >= 0 && f.sectionSelected < len(refs) {
			toggleSetMember(f.sections, tasks[refs[f.sectionSelected]].ID)
		}
	case FilterViewTag:
		if f.tagSelected >= 0 && f.tagSelected < len(filterTagColors) {
			toggleSetMember(lists.tags, filterTagColors[f.tagSelected])
		}
	}
	if f.scope != "" && lists.empty() {
		delete(f.own, f.scope)
	}
}

func toggleSetMember(set map[string]bool, key string) {
	if set[key] {
		delete(set, key)
	} else {
		set[key] = true
	}
}

func (f *FilterState) globalLists() filterLists {
	return filterLists{statuses: f.statuses, priorities: f.priorities, tags: f.tags}
}

// shownLists are the lists the dialog shows: the whole project's, or its scope's own.
func (f *FilterState) shownLists() filterLists {
	if f.scope == "" {
		return f.globalLists()
	}
	return f.own[f.scope]
}

// editedLists is shownLists, made ready to take a value.
func (f *FilterState) editedLists() filterLists {
	if f.scope == "" {
		return f.globalLists()
	}
	lists, ok := f.own[f.scope]
	if !ok {
		lists = newFilterLists()
		f.own[f.scope] = lists
	}
	return lists
}

func (f *FilterState) IsStatusEnabled(status string) bool { return f.shownLists().statuses[status] }
func (f *FilterState) IsPriorityEnabled(priority string) bool {
	return f.shownLists().priorities[priority]
}
func (f *FilterState) IsCategoryEnabled(categoryID string) bool { return f.categories[categoryID] }
func (f *FilterState) IsSectionEnabled(separatorID string) bool { return f.sections[separatorID] }
func (f *FilterState) IsTagEnabled(color string) bool           { return f.shownLists().tags[color] }

func (f *FilterState) StatusCount() int   { return len(f.shownLists().statuses) }
func (f *FilterState) PriorityCount() int { return len(f.shownLists().priorities) }
func (f *FilterState) CategoryCount() int { return len(f.categories) }
func (f *FilterState) SectionCount() int  { return len(f.sections) }
func (f *FilterState) TagCount() int      { return len(f.shownLists().tags) }

// OwnCount counts the values of the category's own filter.
func (f *FilterState) OwnCount(categoryID string) int { return f.own[categoryID].count() }

// HasOwn is true while the category's own filter narrows its rows.
func (f *FilterState) HasOwn(categoryID string) bool {
	return !f.off && f.own[categoryID].count() > 0
}

func (f *FilterState) HasValues() bool { return f.hasProjectValues() || len(f.own) > 0 }

func (f *FilterState) hasProjectValues() bool {
	return len(f.statuses) > 0 || len(f.priorities) > 0 || len(f.categories) > 0 || len(f.tags) > 0 ||
		len(f.sections) > 0
}

func (f *FilterState) HasActiveFilter() bool { return f.HasValues() && !f.off }

// HasProjectFilter is true while the whole project's filter narrows it, a top-level note's own aside.
func (f *FilterState) HasProjectFilter() bool { return f.hasProjectValues() && !f.off }

func (f *FilterState) IsOff() bool { return f.off }

// toggleOff reports whether there was a filter to turn off or on.
func (f *FilterState) toggleOff() bool {
	if !f.HasValues() {
		return false
	}
	f.releaseHeld()
	f.endPeek()
	f.off = !f.off
	return true
}

func (f *FilterState) CategoryVisible(categoryID string) bool {
	return f.off || len(f.categories) == 0 || f.categories[categoryID]
}

// TaskVisible is the filter's own verdict on the row at ti of b's rows, before the rows under it bring it back.
func (f *FilterState) TaskVisible(b block, ti int) bool {
	return f.rowVisible(b, b.rows[ti], sectionOf(b.rows, ti))
}

// headVisible is the filter's verdict on a loose top-level row.
func (f *FilterState) headVisible(b block) bool {
	return f.rowVisible(b, b.head, "")
}

// sectionOf is the ID of the separator whose section holds the row at ti, "" above the first.
func sectionOf(tasks []domain.Task, ti int) string {
	for i := ti; i >= 0; i-- {
		if tasks[i].IsSeparator() {
			return tasks[i].ID
		}
	}
	return ""
}

// rowVisible judges row of b, inside the section of separator section: a separator always shows
// in a block the filter keeps, and only a tag list hides a note.
func (f *FilterState) rowVisible(b block, row domain.Task, section string) bool {
	if !f.HasActiveFilter() {
		return true
	}
	if !f.CategoryVisible(b.head.ID) {
		return false
	}
	if row.IsSeparator() {
		return true
	}
	if len(f.sections) > 0 && !f.sections[section] {
		return false
	}
	own := f.own[b.head.ID]
	if row.IsTask() {
		return f.globalLists().matchesTask(row) && own.matchesTask(row)
	}
	return f.globalLists().matchesLine(row) && own.matchesLine(row)
}

func (f *FilterState) hold(taskID string) {
	if f.held == nil {
		f.held = make(map[string]bool)
	}
	f.held[taskID] = true
}

func (f *FilterState) unhold(taskID string)     { delete(f.held, taskID) }
func (f *FilterState) holds(taskID string) bool { return f.held[taskID] }
func (f *FilterState) holding() bool            { return len(f.held) > 0 }
func (f *FilterState) releaseHeld()             { f.held = nil }

func (f *FilterState) startPeek(categoryID string) { f.peek = categoryID }

// peeks is true for a peek at the category's hidden rows.
func (f *FilterState) peeks(categoryID string) bool { return f.peek != "" && f.peek == categoryID }

// peeksRows is a peek at the rows the category's "N hidden by the filter" row counts.
func (f *FilterState) peeksRows(categoryID string) bool { return f.peeks(categoryID) }

func (f *FilterState) endPeek() { f.peek = "" }

// FilteredOut is false for a held task an edit brought back into the filter.
func (f *FilterState) FilteredOut(b block, ti int) bool {
	return (f.holds(b.rows[ti].ID) || f.peeks(b.head.ID)) && !f.TaskVisible(b, ti)
}

// RowFilteredOut is FilteredOut for the row at row of b, which may be b's head.
func (f *FilterState) RowFilteredOut(b block, row int) bool {
	if row == b.at {
		return f.holds(b.head.ID) && !f.headVisible(b)
	}
	return f.FilteredOut(b, b.index(row))
}

func (f *FilterState) saved() data.Filter {
	out := data.Filter{
		Off:        f.off,
		Statuses:   savedValues(f.statuses),
		Priorities: savedValues(f.priorities),
		Categories: savedValues(f.categories),
		Tags:       savedValues(f.tags),
		Sections:   savedValues(f.sections),
	}
	for id, lists := range f.own {
		if lists.empty() {
			continue
		}
		if out.PerCategory == nil {
			out.PerCategory = make(map[string]data.CategoryFilter)
		}
		out.PerCategory[id] = data.CategoryFilter{
			Statuses:   savedValues(lists.statuses),
			Priorities: savedValues(lists.priorities),
			Tags:       savedValues(lists.tags),
		}
	}
	return out
}

func savedValues(set map[string]bool) []string {
	values := slices.Collect(maps.Keys(set))
	for i, v := range values {
		if v == "" {
			values[i] = data.FilterNone
		}
	}
	slices.Sort(values)
	return values
}

// filterStateFrom drops a value no filter row offers, since nothing could untick it.
func filterStateFrom(saved data.Filter) FilterState {
	f := NewFilterState()
	f.off = saved.Off
	restoreLists(f.globalLists(), saved.Statuses, saved.Priorities, saved.Tags)
	for _, id := range saved.Categories {
		f.categories[id] = true
	}
	for _, id := range saved.Sections {
		f.sections[id] = true
	}
	for id, own := range saved.PerCategory {
		lists := newFilterLists()
		restoreLists(lists, own.Statuses, own.Priorities, own.Tags)
		if !lists.empty() {
			f.own[id] = lists
		}
	}
	return f
}

func restoreLists(lists filterLists, statuses, savedPriorities, savedTags []string) {
	restoreValues(lists.statuses, statuses, filterStatuses)
	priorities := make([]string, len(savedPriorities))
	for i, v := range savedPriorities {
		priorities[i] = domain.CanonicalPriority(v)
	}
	restoreValues(lists.priorities, priorities, filterPriorities)
	tags := make([]string, len(savedTags))
	for i, v := range savedTags {
		tags[i] = domain.CanonicalTagColor(v)
	}
	restoreValues(lists.tags, tags, filterTagColors)
}

func restoreValues(set map[string]bool, saved, offered []string) {
	for _, v := range saved {
		if v == data.FilterNone {
			v = ""
		}
		if slices.Contains(offered, v) {
			set[v] = true
		}
	}
}

// prune drops top-level rows and separators the project doesn't hold, which would otherwise
// hide every task. In memory only: a view can arrive before the project holding its rows.
func (f *FilterState) prune(tasks []domain.Task) {
	held := func(id string) bool {
		i := slices.IndexFunc(tasks, func(t domain.Task) bool { return t.ID == id })
		return i >= 0 && tasks[i].ParentID == ""
	}
	for id := range f.categories {
		if !held(id) {
			delete(f.categories, id)
		}
	}
	for id := range f.own {
		if !held(id) {
			delete(f.own, id)
		}
	}
	if f.scope != "" && !held(f.scope) {
		f.leaveScope()
	}
	if len(f.sections) == 0 {
		return
	}
	separators := make(map[string]bool)
	for _, row := range filterSections(tasks) {
		separators[tasks[row].ID] = true
	}
	for id := range f.sections {
		if !separators[id] {
			delete(f.sections, id)
		}
	}
}

func (f *FilterState) sameValues(o FilterState) bool {
	return f.off == o.off && f.globalLists().equal(o.globalLists()) && maps.Equal(f.categories, o.categories) &&
		maps.Equal(f.sections, o.sections) && maps.EqualFunc(f.own, o.own, filterLists.equal)
}

// takeValues takes a filter set elsewhere; rows held or peeked at go with the old one.
func (f *FilterState) takeValues(o FilterState) {
	f.releaseHeld()
	f.endPeek()
	f.statuses, f.priorities, f.categories, f.tags = o.statuses, o.priorities, o.categories, o.tags
	f.sections, f.own = o.sections, o.own
	f.off = o.off
}

// ClearAll clears the whole filter, or only the category's own one while the dialog edits it.
func (f *FilterState) ClearAll() {
	f.releaseHeld()
	f.endPeek()
	if f.scope != "" {
		delete(f.own, f.scope)
		return
	}
	f.off = false
	f.statuses = make(map[string]bool)
	f.priorities = make(map[string]bool)
	f.categories = make(map[string]bool)
	f.tags = make(map[string]bool)
	f.sections = make(map[string]bool)
	f.own = make(map[string]filterLists)
	f.statusSelected = 0
	f.prioritySelected = 0
	f.categorySelected = 0
	f.sectionSelected = 0
	f.tagSelected = 0
}

type OptionsState struct {
	selectedOption int
}

type ProjectPickerState struct {
	projects     []data.ProjectSummary
	selected     int  // index into projects; meaningful only when !onNew
	onNew        bool // the pinned "+ New Project" affordance is selected
	scrollOffset int
	isAdding     bool
	input        lineField
	// filtering narrows the list to projects whose name matches query (fzf
	// style). While filtering, allProjects holds the full ordered set that
	// projects is derived from; query is the live filter text, filter its input.
	filtering   bool
	filter      lineField
	query       string
	allProjects []data.ProjectSummary
	fullscreen  bool
	// choosingGroup picks the group of groupFor; grouping types a new one in input.
	choosingGroup bool
	groupPick     int
	grouping      bool
	groupFor      string
	// moveIDs are the rows M is choosing a project for; the picker then only picks.
	moveIDs []string
}

func (p *ProjectPickerState) moving() bool { return p.moveIDs != nil }

func (p *ProjectPickerState) reset() {
	*p = ProjectPickerState{}
}

type ConfirmDeleteKind int

const (
	ConfirmDeleteSelection ConfirmDeleteKind = iota
	ConfirmDeleteProject
	ConfirmDeleteVisualRange
)

type ConfirmDeleteState struct {
	Kind      ConfirmDeleteKind
	ProjectID string
	TaskIDs   []string
	Cursor    int // visual range: position index the cursor lands on once the rows are gone
	Pick      int
}

func (c *ConfirmDeleteState) reset() {
	c.Kind = ConfirmDeleteSelection
	c.ProjectID = ""
	c.TaskIDs = nil
	c.Cursor = 0
	c.Pick = 0
}

func (p *ProjectPickerState) isOnNewProject() bool {
	return p.onNew
}

// virtualIndex flattens the cursor onto a single list where 0 is the pinned
// New Project row and 1..n are the projects, which makes relative moves (j/k,
// paging) uniform across the boundary.
func (p *ProjectPickerState) virtualIndex() int {
	if p.onNew {
		return 0
	}
	return p.selected + 1
}

// setVirtual maps a virtual index back onto the (onNew, selected) pair,
// clamping to range. Index 0 (or an empty list) lands on New Project.
func (p *ProjectPickerState) setVirtual(v int) {
	n := len(p.projects)
	if p.moving() {
		v = max(v, 1)
	}
	if v <= 0 || n == 0 {
		p.onNew = true
		p.selected = 0
		return
	}
	p.onNew = false
	p.selected = v - 1
	if p.selected >= n {
		p.selected = n - 1
	}
}

func (p *ProjectPickerState) startAdding() {
	p.isAdding = true
	p.input = newTextInput()
	p.input.Focus()
}

func (p *ProjectPickerState) cancelAdding() {
	p.isAdding = false
	p.input = lineField{}
}

// startFiltering enters the type-to-filter sub-mode, snapshotting the full
// ordered list so clearing the filter restores it. The cursor moves onto the
// first project (never the pinned New Project row, which isn't a filter target).
func (p *ProjectPickerState) startFiltering() {
	p.filtering = true
	p.allProjects = p.projects
	p.query = ""
	p.filter = newTextInput()
	p.filter.Focus()
	p.onNew = false
	p.selected = 0
	p.scrollOffset = 0
}

func (p *ProjectPickerState) prefillFilter(query string, visible int) {
	p.startFiltering()
	p.filter.SetValue(query)
	p.query = query
	p.applyFilter(visible)
}

// cancelFiltering leaves the filter sub-mode and restores the full project list,
// keeping the highlighted project selected when it survives the restore.
func (p *ProjectPickerState) cancelFiltering(visible int) {
	var keep string
	if p.selected < len(p.projects) {
		keep = p.projects[p.selected].ID
	}
	p.filtering = false
	p.filter = lineField{}
	p.query = ""
	p.projects = p.allProjects
	p.allProjects = nil
	p.onNew = false
	p.selected = 0
	for i, pr := range p.projects {
		if pr.ID == keep {
			p.selected = i
			break
		}
	}
	p.ensureVisible(visible)
}

type FoldState struct {
	folded map[string]bool
}

func NewFoldState() FoldState {
	return NewFoldStateFrom(nil)
}

func NewFoldStateFrom(foldedIDs []string) FoldState {
	f := FoldState{folded: make(map[string]bool, len(foldedIDs))}
	for _, id := range foldedIDs {
		f.folded[id] = true
	}
	return f
}

func (f FoldState) Clone() FoldState {
	return FoldState{folded: maps.Clone(f.folded)}
}

func (f *FoldState) sameAs(o FoldState) bool { return maps.Equal(f.folded, o.folded) }

func (f *FoldState) FoldedIDs() []string {
	return slices.Collect(maps.Keys(f.folded))
}

func (f *FoldState) IsFolded(id string) bool {
	return f.folded[id]
}

func (f *FoldState) Toggle(id string) {
	if f.folded[id] {
		delete(f.folded, id)
		return
	}
	f.folded[id] = true
}

func (f *FoldState) Set(ids []string, folded bool) {
	for _, id := range ids {
		if folded {
			f.folded[id] = true
		} else {
			delete(f.folded, id)
		}
	}
}

func (f *FoldState) FoldAll(categoryIDs []string) {
	for _, id := range categoryIDs {
		f.folded[id] = true
	}
}

func (f *FoldState) UnfoldAll() {
	f.folded = make(map[string]bool)
}

func (f *FoldState) HasFolded() bool {
	return len(f.folded) > 0
}

type EditState struct {
	input     lineField
	isAdding  bool
	newItemID string
	itemType  selection.FocusKind
	wrap      editWrapCache
	// err is shown under the edited row until the text changes.
	err string
	// clash is the ID of the category whose name the edit collides with while
	// the chooser of what to do about it is open.
	clash     string
	clashPick int
	paths     pathSuggest
	// fills is the note whose rows enter keeps adding after this one is saved.
	fills string
}

type editWrapCache struct {
	value     string
	available int
	rows      []ui.LineSpan
}

// wrapFor reuses the last wrap: a keystroke lays the buffer out several times
// over, and an editor's wrap is linear in the buffer.
func (e *EditState) wrapFor(value string, available int) []ui.LineSpan {
	if c := e.wrap; c.rows != nil && c.available == available && c.value == value {
		return c.rows
	}
	e.wrap = editWrapCache{value: value, available: available, rows: ui.WrapSpans(value, available)}
	return e.wrap.rows
}

func (e *EditState) reset() {
	e.input = newTextInput()
	e.isAdding = false
	e.newItemID = ""
	e.itemType = selection.FocusProject
	e.wrap = editWrapCache{}
	e.err = ""
	e.clash, e.clashPick = "", 0
	e.paths = pathSuggest{}
}

func newEditState(value string, isAdding bool, newID string, kind selection.FocusKind) EditState {
	ti := newTextInput()
	// No CharLimit: a title may be any length; the row it renders into is what
	// stays bounded.
	ti.SetValue(value)
	ti.SetCursor(len([]rune(value)))
	ti.Focus()
	return EditState{
		input:     ti,
		isAdding:  isAdding,
		newItemID: newID,
		itemType:  kind,
	}
}
