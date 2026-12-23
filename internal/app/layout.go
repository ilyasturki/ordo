package app

import (
	"strings"

	"github.com/ilyasturki/ordo/internal/app/components"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

type LayoutItemKind int

const (
	LayoutProject  LayoutItemKind = iota
	LayoutCategory                // A top-level row with rows under it, or a note: its card's header
	LayoutTask
	LayoutSeparator     // Separator or note row
	LayoutDescription   // Inline description block for the task above it (own focusable row)
	LayoutEmptyCategory // "(no tasks)" placeholder
	LayoutHidden        // "(N hidden by the filter)" row (own focusable row)
	LayoutSpacing       // Blank lines between elements
)

type LayoutItem struct {
	Kind          LayoutItemKind
	Height        int // Screen rows this item occupies
	PositionIndex int // Index into model.positions (-1 for non-selectable)
	// Row is the place of the row in the project's rows, -1 when the item is no row's.
	Row   int
	Guide rowGuide
	// Rule marks a top-level separator.
	Rule bool
}

type Layout struct {
	Items       []LayoutItem
	TotalHeight int
}

type LayoutConfig struct {
	FooterHeight      int
	BlankAfterProject int
	BlankBetweenCats  int
}

func DefaultLayoutConfig() LayoutConfig {
	return LayoutConfig{
		FooterHeight:      footerHeight,
		BlankAfterProject: blankAfterProj,
		BlankBetweenCats:  blankBetweenCat,
	}
}

type LayoutBuilder struct {
	config             LayoutConfig
	width              int
	statusDisplay      string
	fold               *FoldState
	expandDescriptions bool
	categoryCounts     bool
	limits             rowLimits
	// editHeight of 0 means no editor is open on editPos.
	editPos    int
	editHeight int
	// A cut row carries a ✂ badge that narrows its title.
	taskCut func(domain.Task) bool
	// A filtered-out row carries a trailing mark that narrows its title.
	filter *FilterState
}

func NewLayoutBuilder(config LayoutConfig, width int, statusDisplay string, fold *FoldState) *LayoutBuilder {
	return &LayoutBuilder{
		config:        config,
		width:         width,
		statusDisplay: statusDisplay,
		fold:          fold,
		limits:        defaultRowLimits(),
	}
}

func (b *LayoutBuilder) WithExpandedDescriptions(v bool) *LayoutBuilder {
	b.expandDescriptions = v
	return b
}

func (b *LayoutBuilder) WithCategoryCounts(v bool) *LayoutBuilder {
	b.categoryCounts = v
	return b
}

func (b *LayoutBuilder) WithRowLimits(l rowLimits) *LayoutBuilder {
	b.limits = l
	return b
}

func (b *LayoutBuilder) WithCutMarks(taskCut func(domain.Task) bool) *LayoutBuilder {
	b.taskCut = taskCut
	return b
}

func (b *LayoutBuilder) WithFilter(f *FilterState) *LayoutBuilder {
	b.filter = f
	return b
}

func (b *LayoutBuilder) WithEditOverlay(posIndex, height int) *LayoutBuilder {
	b.editPos, b.editHeight = posIndex, height
	return b
}

// rowHeight is fallback unless an editor is open on posIndex, whose live buffer
// sizes the row instead.
func (b *LayoutBuilder) rowHeight(posIndex, fallback int) int {
	if b.editHeight == 0 || b.editPos != posIndex {
		return fallback
	}
	return b.editHeight
}

func (b *LayoutBuilder) Build(project domain.Project, positions []selection.Position) Layout {
	var layout Layout
	tasks := project.Tasks
	add := func(item LayoutItem) {
		layout.Items = append(layout.Items, item)
		layout.TotalHeight += item.Height
	}
	spacing := func(height int) {
		if height > 0 {
			add(LayoutItem{Kind: LayoutSpacing, Height: height, PositionIndex: -1, Row: -1})
		}
	}
	placeholder := func(row int) {
		add(LayoutItem{Kind: LayoutEmptyCategory, Height: 1, PositionIndex: -1, Row: row})
	}

	guides := treeGuides(tasks, positions, b.statusDisplay)
	seenCard, afterLoose, afterFolded, afterRule := false, false, false, false
	// emptyHead is the header of an open card holding no row, whose placeholder waits for the header's description.
	emptyHead := -1
	for posIndex, pos := range positions {
		item := LayoutItem{PositionIndex: posIndex, Row: pos.Row, Guide: guides[posIndex]}
		switch pos.Kind {
		case selection.FocusProject:
			item.Row = -1
			item.Kind, item.Height = LayoutProject, b.rowHeight(posIndex, 1)
			add(item)
			spacing(b.config.BlankAfterProject)

		case selection.FocusHidden:
			item.Kind, item.Height = LayoutHidden, 1
			add(item)

		case selection.FocusDescription:
			task := tasks[pos.Row]
			item.Kind = LayoutDescription
			afterFolded = false
			column := titleColumn(b.statusDisplay, taskIndent(tasks, pos.Row, b.statusDisplay))
			if headed(tasks, pos.Row) {
				column = textColumn
			}
			item.Height = components.DescriptionHeight(task.Description, b.width, column, b.limits.descriptionRows(task.ID))
			add(item)
			if emptyHead == pos.Row {
				placeholder(pos.Row)
				emptyHead = -1
			}

		default:
			top := tasks[pos.Row].ParentID == ""
			if top {
				item.Rule = tasks[pos.Row].IsSeparator()
				titled := headed(tasks, pos.Row)
				// Folded top-level notes stack with no blank line between them.
				foldedNote := titled && tasks[pos.Row].IsNote() && b.fold != nil && b.fold.IsFolded(tasks[pos.Row].ID)
				// A top-level separator keeps a blank line on each side, whatever it stands between.
				if seenCard && (item.Rule || afterRule || (titled || !afterLoose) && !(foldedNote && afterFolded)) {
					spacing(b.config.BlankBetweenCats)
				}
				seenCard, afterLoose, afterFolded, afterRule = true, !titled, foldedNote, item.Rule
			}
			switch {
			case headed(tasks, pos.Row):
				folded := b.fold != nil && b.fold.IsFolded(tasks[pos.Row].ID)
				item.Kind, item.Height = LayoutCategory, b.rowHeight(posIndex, b.countCategoryLines(blockAt(tasks, pos.Row)))
				add(item)
				if !folded && !rowOfBlock(tasks, positions, posIndex+1, pos.Row) {
					if posIndex+1 < len(positions) && positions[posIndex+1].Kind == selection.FocusDescription && positions[posIndex+1].Row == pos.Row {
						emptyHead = pos.Row
					} else {
						placeholder(pos.Row)
					}
				}
			case pos.Kind == selection.FocusSeparator:
				item.Kind, item.Height = LayoutSeparator, b.rowHeight(posIndex, b.countNoteLines(tasks, pos.Row))
				add(item)
			default:
				item.Kind, item.Height = LayoutTask, b.rowHeight(posIndex, b.countTaskLines(tasks, blockOf(tasks, pos.Row), pos.Row))
				add(item)
			}
		}
	}
	return layout
}

// rowOfBlock is true when position i holds a row under the header at head, or its hidden row.
func rowOfBlock(tasks []domain.Task, positions []selection.Position, i, head int) bool {
	if i >= len(positions) {
		return false
	}
	p := positions[i]
	switch p.Kind {
	case selection.FocusHidden:
		return p.Row == head
	case selection.FocusProject:
		return false
	}
	if p.Row == head && p.Kind == selection.FocusDescription {
		return rowOfBlock(tasks, positions, i+1, head)
	}
	return p.Row > head && p.Row < domain.BlockEnd(tasks, head)
}

func (b *LayoutBuilder) rowRenderer(tasks []domain.Task, row int) *components.TaskLineRenderer {
	task := tasks[row]
	return components.NewTaskLineRenderer(b.width, b.statusDisplay, "", false).
		WithNesting(taskIndent(tasks, row, b.statusDisplay), childCount(tasks, row)).
		WithFolded(b.fold != nil && b.fold.IsFolded(task.ID)).
		WithDescriptionExpanded(b.expandDescriptions || b.limits.expands(task.ID)).
		WithCut(b.taskCut != nil && b.taskCut(task)).
		WithRowLimits(b.limits.titleRows(task.ID), components.DescriptionPreviewLines)
}

func (b *LayoutBuilder) countTaskLines(tasks []domain.Task, blk block, row int) int {
	return b.rowRenderer(tasks, row).
		WithFilteredOut(b.filter != nil && b.filter.RowFilteredOut(blk, row)).
		TitleRows(tasks[row])
}

// countNoteLines is 1 for a separator, which never wraps.
func (b *LayoutBuilder) countNoteLines(tasks []domain.Task, row int) int {
	note := tasks[row]
	if !note.IsNote() || b.width <= 0 {
		return 1
	}
	return b.rowRenderer(tasks, row).NoteRows(note)
}

func (b *LayoutBuilder) countCategoryLines(blk block) int {
	if b.width <= 0 {
		return 1
	}
	cut := b.taskCut != nil && b.taskCut(blk.head)
	header := headerOf(blk, b.fold, cut, b.categoryCounts)
	header.filtered = b.filter != nil && b.filter.HasOwn(blk.head.ID)
	available := categoryNameWidth(b.width, header)
	return ui.CountClamped(blk.head.Title, available, b.limits.categoryRows(blk.head.Title))
}

func (m *model) buildLayout() *Layout {
	w := m.contentWidth()
	limits := m.rowLimits()
	editPos, editHeight := m.editOverlay()
	cut := m.cutKey()
	c := m.ui.layout
	if c.layout != nil && c.width == w && c.limits == limits &&
		c.editPos == editPos && c.editHeight == editHeight && c.cut == cut {
		return c.layout
	}
	cfg := m.deps.CfgManager.Get()
	builder := NewLayoutBuilder(m.layoutConfig(), w, cfg.StatusDisplay, &m.ui.Fold).
		WithExpandedDescriptions(m.ui.Screen.ExpandDescriptions).
		WithCategoryCounts(cfg.ShowCategoryCounts).
		WithRowLimits(limits).
		WithEditOverlay(editPos, editHeight).
		WithCutMarks(m.taskRowCut).
		WithFilter(&m.ui.Filter)
	layout := builder.Build(m.project, m.positions())
	m.ui.layout = layoutCache{width: w, limits: limits, editPos: editPos, editHeight: editHeight, cut: cut, layout: &layout}
	return &layout
}

// cutKey exists because the clipboard changes a row's ✂ badge without touching the project.
func (m *model) cutKey() string {
	c := m.ui.Clipboard
	if !c.IsCut {
		return ""
	}
	return strings.Join(c.TaskIDs, ",")
}

// editOverlay is the row an editor is open on and the rows its live buffer
// needs, or -1, 0 when no editor is open.
func (m *model) editOverlay() (int, int) {
	if m.ui.Edit.isAdding && m.ui.Edit.input.Value() == "" {
		return -1, 0 // the placeholder is one row, whatever the field
	}
	el, ok := m.openEditRows()
	if !ok {
		return -1, 0
	}
	rows := len(el.rows)
	if m.ui.Edit.err != "" {
		rows++
	}
	return m.selected(), rows
}

// editOverhead is the width left of the edited text for the field at pos.
func (m *model) editOverhead(pos selection.Position) int {
	if pos.Kind == selection.FocusProject {
		return projectPrefixWidth
	}
	tasks := m.project.Tasks
	if headed(tasks, pos.Row) {
		return textColumn
	}
	indent := m.rowIndent(pos.Row)
	if tasks[pos.Row].IsSeparator() {
		return textColumn + indent
	}
	return titleColumn(m.deps.CfgManager.Get().StatusDisplay, indent)
}
