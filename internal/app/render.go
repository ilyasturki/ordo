package app

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ilyasturki/ordo/internal/app/components"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/config"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

const projectPrefixWidth = textColumn // "■   "

// textColumn is where titles, header names and separator labels start: past a 4-cell mark.
const textColumn = 4

// titleColumn is where a row's title starts, and its description's bar with it.
func titleColumn(statusDisplay string, indent int) int {
	return indent + statusSlot(statusDisplay) + 1
}

// markSelected puts ">" over the blank at column of the first line, keeping the styles around it:
// a terminal without colour may not show the band.
func markSelected(rendered string, column int) string {
	var state byte
	at := 0
	for i := 0; i < len(rendered) && rendered[i] != '\n'; {
		_, width, n, next := ansi.DecodeSequence(rendered[i:], state, nil)
		if width > 0 && at == column {
			return rendered[:i] + ">" + rendered[i+n:]
		}
		at, i, state = at+width, i+n, next
	}
	first, rest, more := strings.Cut(rendered, "\n")
	first += strings.Repeat(" ", max(column-at, 0)) + ">"
	if more {
		return first + "\n" + rest
	}
	return first
}

func renderProjectLine(name string, selected, focused, filtered, visualMode bool, unsavedMark, statusText string, width int) string {
	header := func(names []string) string {
		line := ui.HeaderStyle.Render("■   " + names[0])
		if filtered {
			line += " " + ui.FilterTagStyle.Render("[filtered]")
		}
		if visualMode {
			line += " " + ui.VisualTagStyle.Render("[visual]")
		}
		return withUnsavedMark(line, unsavedMark)
	}
	var line string
	if shortFitStatus(statusText) != statusText {
		line = fitHeader(statusText, width, header, name)
	} else {
		line = withStatus(header([]string{name}), statusText, width)
	}
	if !selected {
		return line
	}
	style := ui.GetSelectedStyle(focused)
	if visualMode {
		style = ui.GetVisualSelectedStyle(focused)
	}
	return ui.PadToStyle(style.Render(ansi.Strip(line)), width, style)
}

func withUnsavedMark(line, mark string) string {
	if mark == "" {
		return line
	}
	return line + " " + ui.UnsavedTagStyle.Render(mark)
}

func renderHiddenLine(hidden int, peeking bool, selected, focused bool, width int) string {
	text := fmt.Sprintf("(%d hidden by the filter)", hidden)
	if peeking {
		text = fmt.Sprintf("(hide the %d filtered out)", hidden)
	}
	text = strings.Repeat(" ", textColumn) + text
	style := ui.MutedStyle
	if selected {
		style = ui.GetSelectedStyle(focused)
	}
	line := style.Render(text)
	if width > 0 {
		line = ansi.Truncate(line, width, "")
		if selected {
			line = ui.PadToStyle(line, width, style)
		}
	}
	return line
}

// fitHeader is withStatus keeping the status whole: a header too wide for it takes the shorter
// wording, then cuts names in the order given.
func fitHeader(status string, width int, header func(names []string) string, names ...string) string {
	over := func() int {
		if status == "" || width <= 0 {
			return 0
		}
		return ansi.StringWidth(header(names)) + 1 + ansi.StringWidth(ui.StatusLineStyle.Render(status)) - width
	}
	if over() > 0 {
		status = shortFitStatus(status)
	}
	for i := range names {
		if cut := over(); cut > 0 {
			names[i] = ansi.Truncate(names[i], max(ansi.StringWidth(names[i])-cut, shortestName), "…")
		}
	}
	return withStatus(header(names), status, width)
}

const shortestName = 6

// withStatus right-aligns statusText on line, truncating both to width.
func withStatus(line, statusText string, width int) string {
	if statusText == "" {
		if width > 0 {
			line = ansi.Truncate(line, width, "")
		}
		return line
	}

	suffix := ui.StatusLineStyle.Render(statusText)
	if width <= 0 {
		return line + " " + suffix
	}

	leftW := ansi.StringWidth(line)
	suffixW := ansi.StringWidth(suffix)
	if leftW+1+suffixW > width {
		return ansi.Truncate(line+" "+suffix, width, "")
	}
	padding := width - leftW - suffixW
	return line + strings.Repeat(" ", padding) + suffix
}

func (m model) renderEditProjectLine() string {
	prefix := ui.HeaderStyle.Render("■   ")
	cursorStyle := ui.GetCursorStyle(m.ui.Screen.WindowFocused)
	return m.withEditError(renderEditRows(m.editRows(projectPrefixWidth), projectPrefixWidth, "", prefix, ui.HeaderStyle, cursorStyle), projectPrefixWidth)
}

// withEditError adds the editor's error as one row under the edited text.
func (m model) withEditError(rows string, overhead int) string {
	if m.ui.Edit.err == "" {
		return rows
	}
	msg := truncateText(m.ui.Edit.err, safeWidth(m.contentWidth(), overhead))
	return rows + "\n" + strings.Repeat(" ", overhead) + ui.ErrorStyle.Render(msg)
}

// headerLead is a header's fold glyph and what fills the 4 cells up to its name.
func headerLead(folded, bare bool) (string, string) {
	switch {
	case folded:
		return "▶", "   "
	case bare:
		return "▼", "   "
	}
	return "▼", "━━ "
}

func renderCategoryLine(h categoryHeader, selected bool, width, maxRows int, focused bool, visualMode bool, isCursor bool, searchQuery string, searchMatch lipgloss.Style) string {
	name, cut := h.name, h.cut
	done := h.folded && h.status == domain.StatusCompleted
	style := ui.CategoryStyle
	if done {
		style = lipgloss.NewStyle()
	}
	if selected {
		switch {
		case visualMode && isCursor:
			style = ui.GetVisualCursorStyle(focused)
		case visualMode:
			style = ui.GetVisualSelectedStyle(focused)
		default:
			style = ui.GetSelectedStyle(focused)
		}
	}
	if cut {
		style = ui.ApplyCut(style)
	}
	// badge takes the band on a selected row, and own elsewhere.
	badge := func(text string, own lipgloss.Style) string {
		switch {
		case text == "":
			return ""
		case selected:
			return style.Render(text)
		}
		return own.Render(text)
	}

	glyph, fill := headerLead(h.folded, h.bare)
	glyphStyle := ui.HeaderStyle
	if done {
		glyphStyle = ui.MutedStyle
	}
	lead := badge(glyph, glyphStyle)
	if fill != "" {
		lead += badge(fill, ui.MutedStyle)
	}

	suffix := ""
	if h.pinned {
		suffix += badge(ui.PinMark, ui.MutedStyle)
	}
	if cut {
		suffix += badge(ui.CutMark, ui.CutBadgeStyle)
	}
	if text := h.statusBadge(); text != "" {
		suffix += badge(" ", lipgloss.NewStyle()) + badge(text, ui.StatusBoxStyle(h.status))
	}
	if h.progress != "" {
		suffix += badge(" "+h.progress, ui.MutedStyle)
	}
	if h.filtered {
		suffix += badge(categoryFilterBadge, ui.FilterTagStyle)
	}

	if width <= 0 {
		return lead + ui.HighlightMatches(name, searchQuery, style, searchMatch) + suffix
	}

	available := categoryNameWidth(width, h)
	lines := ui.WrapClamped(name, available, components.MaxRows(maxRows, name), ui.FirstMatchIndex(name, searchQuery))

	var result []string
	for i, line := range lines {
		styledLine := ui.HighlightMatches(line, searchQuery, style, searchMatch)
		if i == 0 {
			result = append(result, lead+styledLine+suffix)
		} else {
			result = append(result, style.Render(strings.Repeat(" ", textColumn))+styledLine)
		}
	}
	switch {
	case selected:
		for i, l := range result {
			result[i] = ui.PadToStyle(l, width, style)
		}
	case !h.folded && !h.bare && len(result) == 1:
		// A blank, the rule, and the last column left free.
		if n := width - ansi.StringWidth(result[0]) - 2; n > 0 {
			result[0] += " " + ui.MutedStyle.Render(strings.Repeat("━", n))
		}
	}
	return strings.Join(result, "\n")
}

// statusBadge is the box behind a header's name; a todo shows none.
func (h categoryHeader) statusBadge() string {
	if h.status == "" || h.status == domain.StatusTodo {
		return ""
	}
	return "[" + statusIcon(h.status) + "]"
}

// categoryNameWidth is shared by the renderer and the layout so both count the same rows.
const categoryFilterBadge = " [filtered]"

func categoryNameWidth(width int, h categoryHeader) int {
	badges := 0
	if text := h.statusBadge(); text != "" {
		badges += ansi.StringWidth(" " + text)
	}
	if h.progress != "" {
		badges += ansi.StringWidth(" " + h.progress)
	}
	if h.cut {
		badges += ansi.StringWidth(ui.CutMark)
	}
	if h.pinned {
		badges += ansi.StringWidth(ui.PinMark)
	}
	if h.filtered {
		badges += ansi.StringWidth(categoryFilterBadge)
	}
	return safeWidth(width, textColumn+badges)
}

func (m model) renderTaskLine(row int, guide rowGuide, selected bool, width int, focused bool, visualMode bool, isCursor bool, cut bool) string {
	cfg := m.deps.CfgManager.Get()
	tasks := m.project.Tasks
	task := tasks[row]
	limits := m.rowLimits()
	renderer := components.NewTaskLineRenderer(width, cfg.StatusDisplay, cfg.PriorityColor, focused).
		WithNesting(taskIndent(tasks, row, cfg.StatusDisplay), childCount(tasks, row)).
		WithFolded(m.ui.Fold.IsFolded(task.ID)).
		WithGuides(guide.lead, guide.rest).
		WithVisualMode(visualMode).
		WithCursor(isCursor).
		WithCut(cut).
		WithFilteredOut(m.ui.Filter.RowFilteredOut(blockOf(tasks, row), row)).
		WithDescriptionExpanded(m.ui.Screen.ExpandDescriptions || limits.expands(task.ID)).
		WithRowLimits(limits.titleRows(task.ID), components.DescriptionPreviewLines)
	if q := m.searchQuery(); q != "" {
		renderer = renderer.WithSearch(q, m.searchMatchStyle(isCursor))
	}
	return renderer.Render(task, selected)
}

func (m model) renderTaskDescription(row int, guide rowGuide, descriptionRows int, selected bool, width int, focused bool, visualMode bool, isCursor bool, cut bool) string {
	cfg := m.deps.CfgManager.Get()
	task := m.project.Tasks[row]
	renderer := components.NewTaskLineRenderer(width, cfg.StatusDisplay, cfg.PriorityColor, focused).
		WithGuides(guide.lead, guide.rest).
		WithVisualMode(visualMode).
		WithCursor(isCursor).
		WithCut(cut).
		WithRowLimits(ui.MaxLineRows, descriptionRows).
		WithImages(m.imageMissing)
	if q := m.searchQuery(); q != "" {
		renderer = renderer.WithSearch(q, m.searchMatchStyle(selected))
	}
	indent := titleColumn(cfg.StatusDisplay, m.rowIndent(row))
	if headed(m.project.Tasks, row) {
		indent = textColumn
	}
	return renderer.RenderDescription(task, indent, selected)
}

func statusLabel(status, displayMode string) string {
	if displayMode == config.StatusDisplayIcons {
		return statusIcon(status)
	}
	switch status {
	case domain.StatusInProgress:
		return " progress"
	case domain.StatusCompleted:
		return "completed"
	case domain.StatusCancelled:
		return "cancelled"
	default:
		return "  todo   "
	}
}

func statusIcon(status string) string {
	switch status {
	case domain.StatusInProgress:
		return "/"
	case domain.StatusCompleted:
		return "x"
	case domain.StatusCancelled:
		return "-"
	default:
		return " "
	}
}

func (m model) renderEditCategoryLine(indent int, bare bool) string {
	folded := false
	if pos, ok := m.selectedPosition(); ok && !m.ui.Edit.isAdding && pos.Row >= 0 && pos.Row < len(m.project.Tasks) {
		folded = m.ui.Fold.IsFolded(m.project.Tasks[pos.Row].ID)
	}
	glyph, fill := headerLead(folded, bare)
	prefix := strings.Repeat(" ", indent) + ui.HeaderStyle.Render(glyph) + ui.MutedStyle.Render(fill)
	cursorStyle := ui.GetCursorStyle(m.ui.Screen.WindowFocused)
	if m.ui.Edit.isAdding && m.ui.Edit.input.Value() == "" {
		placeholder := ui.MutedStyle.Render("Enter top-level note...")
		styledText := cursorStyle.Render(" ") + placeholder
		return prefixLine(styledText, m.contentWidth(), textColumn+indent, prefix)
	}
	return m.withEditError(renderEditRows(m.editRows(textColumn+indent), textColumn+indent, "", prefix, ui.CategoryStyle, cursorStyle), textColumn+indent)
}

// withEditMarks hangs marks behind an editor's last row where they fit, never adding a row the layout didn't count.
func (m model) withEditMarks(rows, marks string) string {
	last := rows[strings.LastIndex(rows, "\n")+1:]
	if m.ui.Edit.err != "" || ansi.StringWidth(last)+ansi.StringWidth(marks) > m.contentWidth() {
		return rows
	}
	return rows + marks
}

func (m model) renderEditTaskLine(task domain.Task, indent int, guide rowGuide) string {
	cfg := m.deps.CfgManager.Get()
	box := "[" + statusLabel(task.Status, cfg.StatusDisplay) + "]"
	if cfg.StatusDisplay == config.StatusDisplayIcons {
		box = ui.StatusBoxStyle(task.Status).Render(box)
	} else {
		box = "[" + ui.StatusStyle(task.Status).Render(statusLabel(task.Status, cfg.StatusDisplay)) + "]"
	}
	prefix := fainted(guideText(guide.lead, indent)) + box + " "
	titleStyle := ui.PriorityStyle(task.Priority, cfg.PriorityColor)
	marks := components.NewTaskLineRenderer(0, cfg.StatusDisplay, cfg.PriorityColor, true).EditMarks(task)
	overhead := titleColumn(cfg.StatusDisplay, indent)
	cursorStyle := ui.GetCursorStyle(m.ui.Screen.WindowFocused)
	if m.ui.Edit.isAdding && m.ui.Edit.input.Value() == "" {
		placeholder := ui.MutedStyle.Render("Enter task title...")
		styledText := cursorStyle.Render(" ") + placeholder
		return prefixLine(styledText, m.contentWidth(), overhead, prefix)
	}
	return m.withEditMarks(renderEditRows(m.editRows(overhead), overhead, guide.rest, prefix, titleStyle, cursorStyle), marks)
}

// separatorRule is the faint dotted glyph the divider is built from.
const separatorRule = "┄"

// separatorLead is the short rule that precedes a labeled separator's text.
const separatorLead = separatorRule + separatorRule + separatorRule

// sepContentCap caps the divider to the content column so it stops short of the
// empty right side of the screen instead of spanning the whole terminal.
const sepContentCap = 44

// sepContentWidth caps the rule to the content column. Fixed rather than
// computed per-category so the divider reads at a consistent width everywhere.
// The result is always >= 1 (safeWidth floors at 1, and the avail<=0 path caps).
func sepContentWidth(avail int) int {
	if avail <= 0 || avail > sepContentCap {
		return sepContentCap
	}
	return avail
}

// separatorLayout is a divider row split into styleable segments. A bare,
// untagged or over-wide label collapses the whole row into left; otherwise left
// is the leading rule, label the text, dot the tag mark, right the trailing rule.
// It is the single source of the divider geometry, shared by the selected and
// unselected render paths. width is assumed >= 1 (see sepContentWidth).
type separatorLayout struct {
	left  string
	label string
	dot   string
	right string
}

// layoutSeparator takes dot as the tag glyph, "" when untagged.
func layoutSeparator(prefix, label, dot string, width int) separatorLayout {
	if label == "" && dot == "" {
		return separatorLayout{left: prefix + strings.Repeat(separatorRule, width)}
	}
	head := separatorLead
	if label != "" {
		head += " "
	}
	if dot != "" {
		dot = " " + dot
	}
	used := ansi.StringWidth(head + label + dot + " ")
	if used >= width {
		if dot == "" {
			return separatorLayout{left: prefix + ansi.Truncate(head+label, width, "…")}
		}
		return separatorLayout{left: prefix + head, label: ansi.Truncate(label, max(width-ansi.StringWidth(head+dot), 0), "…"), dot: dot}
	}
	return separatorLayout{left: prefix + head, label: label, dot: dot, right: " " + strings.Repeat(separatorRule, width-used)}
}

// renderSeparatorLine draws an in-category divider: a faint dotted rule capped to
// the content column, a labeled one reading "┄┄┄ label ┄┄┄". When selected the
// whole row takes the selection band; in visual mode the visual cursor or range
// band. hidden, the tasks of its section the filter hides, reads after the label.
func (m model) renderSeparatorLine(sep domain.Task, guide rowGuide, hidden, indent int, selected, focused, visualMode, isCursor, cut bool, width int, searchQuery string, searchMatch lipgloss.Style) string {
	prefix := strings.Repeat(" ", indent)
	marks := ""
	if sep.Pinned {
		marks += ui.PinMark
	}
	if cut {
		marks += ui.CutMark
	}
	avail := 0
	if width > 0 {
		avail = safeWidth(width, indent+ansi.StringWidth(marks))
	}
	title := strings.TrimSpace(sep.Title)
	label := title
	if hidden > 0 {
		label = strings.TrimPrefix(title+" · ", " · ") + fmt.Sprintf("%d hidden", hidden)
	}
	dotGlyph := ""
	if ui.TagDotVisible(sep.TagColor) {
		dotGlyph = ui.TagGlyph
	}
	layout := layoutSeparator(prefix, label, dotGlyph, sepContentWidth(avail))
	lead := guideText(guide.lead, indent)
	head := strings.TrimPrefix(layout.left, prefix)
	ownLabel, count := layout.label, ""
	if strings.HasPrefix(layout.label, title) {
		ownLabel, count = title, layout.label[len(title):]
	}

	if selected {
		style := ui.GetSelectedStyle(focused)
		switch {
		case visualMode && isCursor:
			style = ui.GetVisualCursorStyle(focused)
		case visualMode:
			style = ui.GetVisualSelectedStyle(focused)
		}
		if cut {
			style = ui.ApplyCut(style)
		}
		line := style.Render(lead+head+layout.label) + lineTagSegment(sep, layout.dot, style, true, visualMode && !isCursor, cut) + style.Render(layout.right+marks)
		if width > 0 {
			line = ui.PadToStyle(line, width, style)
		}
		return line
	}

	ruleStyle := ui.SeparatorStyle
	labelStyle := lipgloss.NewStyle()
	badges := ""
	if sep.Pinned {
		badges += ui.MutedStyle.Render(ui.PinMark)
	}
	if cut {
		ruleStyle = ui.ApplyCut(ruleStyle)
		labelStyle = ui.ApplyCut(labelStyle)
		badges += ui.CutBadgeStyle.Render(ui.CutMark)
	}
	styledLabel := ui.HighlightMatches(ownLabel, searchQuery, labelStyle, searchMatch) + ui.MutedStyle.Render(count)
	return fainted(lead) + ruleStyle.Render(head) + styledLabel + lineTagSegment(sep, layout.dot, ruleStyle, false, false, cut) + ruleStyle.Render(layout.right) + badges
}

// lineTagSegment draws a separator's " ●", its blank in gap and the dot as a task's mark.
func lineTagSegment(row domain.Task, seg string, gap lipgloss.Style, selected, inBand, cut bool) string {
	if seg == "" {
		return ""
	}
	style, _ := ui.TagDotStyle(row.TagColor, false)
	if selected {
		style, _ = ui.TagBlockStyle(row.TagColor)
	}
	if inBand {
		style = gap
	}
	if cut {
		style = ui.ApplyCut(style)
	}
	return gap.Render(" ") + style.Render(strings.TrimPrefix(seg, " "))
}

// renderEditSeparatorLine draws the inline editor for a separator's label,
// entered with Enter. An empty value shows a placeholder rather than a rule.
func (m model) renderEditSeparatorLine(sep domain.Task, indent int, guide rowGuide) string {
	prefix := fainted(guideText(guide.lead, indent)) + ui.SeparatorStyle.Render(separatorLead) + " "
	overhead := textColumn + indent
	cursorStyle := ui.GetCursorStyle(m.ui.Screen.WindowFocused)

	if m.ui.Edit.input.Value() == "" {
		placeholder := ui.MutedStyle.Render("Enter separator label...")
		styledText := cursorStyle.Render(" ") + placeholder
		return prefixLine(styledText, m.contentWidth(), overhead, prefix)
	}
	dot := components.NewTaskLineRenderer(0, "", "", true).EditMarks(domain.Task{TagColor: sep.TagColor})
	return m.withEditMarks(renderEditRows(m.editRows(overhead), overhead, "", prefix, ui.HeaderStyle, cursorStyle), dot)
}

// noteLead puts a note's dash under a task's status glyph and ends where a task's title starts.
func noteLead(guide string, indent int, statusDisplay string) string {
	slot := statusSlot(statusDisplay)
	return guide + strings.Repeat(" ", indent-ansi.StringWidth(guide)+slot/2) + "-" + strings.Repeat(" ", slot-slot/2)
}

// renderNoteLine draws a note: a dash under the status glyph and its text where
// titles start, in the terminal's own colour and weight, wrapped and clamped like a title.
// A note that holds rows reads bold, as the heading of the rows under it.
func (m model) renderNoteLine(row int, guide rowGuide, selected, focused, visualMode, isCursor, cut bool) string {
	tasks := m.project.Tasks
	note := tasks[row]
	indent := m.rowIndent(row)
	width := m.contentWidth()
	cfg := m.deps.CfgManager.Get()
	column := titleColumn(cfg.StatusDisplay, indent)
	limits := m.rowLimits()

	style := lipgloss.NewStyle()
	if domain.HasChildren(tasks, row) {
		style = style.Bold(true)
	}
	first := noteLead(fainted(guideText(guide.lead, indent)), indent, cfg.StatusDisplay)
	rest := fainted(guideText(guide.rest, column))
	if selected {
		switch {
		case visualMode && isCursor:
			style = ui.GetVisualCursorStyle(focused)
		case visualMode:
			style = ui.GetVisualSelectedStyle(focused)
		default:
			style = ui.GetSelectedStyle(focused)
		}
	}
	if cut {
		style = ui.ApplyCut(style)
	}
	if selected {
		first = style.Render(noteLead(guideText(guide.lead, indent), indent, cfg.StatusDisplay))
		rest = style.Render(guideText(guide.rest, column))
	}

	renderer := components.NewTaskLineRenderer(width, cfg.StatusDisplay, cfg.PriorityColor, focused).
		WithNesting(indent, childCount(tasks, row)).
		WithFolded(m.ui.Fold.IsFolded(note.ID)).
		WithVisualMode(visualMode).
		WithCursor(isCursor).
		WithCut(cut).
		WithDescriptionExpanded(m.ui.Screen.ExpandDescriptions || limits.expands(note.ID)).
		WithRowLimits(limits.titleRows(note.ID), components.DescriptionPreviewLines)
	if q := m.searchQuery(); q != "" {
		renderer = renderer.WithSearch(q, m.searchMatchStyle(isCursor))
	}
	return renderer.RenderNote(note, style, first, rest, selected)
}

func (m model) renderEditNoteLine(note domain.Task, indent int, guide rowGuide) string {
	statusDisplay := m.deps.CfgManager.Get().StatusDisplay
	prefix := noteLead(fainted(guideText(guide.lead, indent)), indent, statusDisplay)
	overhead := titleColumn(statusDisplay, indent)
	cursorStyle := ui.GetCursorStyle(m.ui.Screen.WindowFocused)
	if m.ui.Edit.input.Value() == "" {
		placeholder := ui.MutedStyle.Render("Enter note text...")
		return prefixLine(cursorStyle.Render(" ")+placeholder, m.contentWidth(), overhead, prefix)
	}
	dot := components.NewTaskLineRenderer(0, "", "", true).EditMarks(domain.Task{TagColor: note.TagColor})
	return m.withEditMarks(renderEditRows(m.editRows(overhead), overhead, guide.rest, prefix, lipgloss.NewStyle(), cursorStyle), dot)
}

func (m model) statusText() string {
	if m.ui.Screen.StatusMsg != "" {
		return m.ui.Screen.StatusMsg
	}
	if m.ui.Modes.IsVisual() {
		return "-- VISUAL -- " + m.visualRowsLabel(m.visualSelectedPositions()) + " selected"
	}
	return ""
}

// visualRowsLabel counts a task-level selection by kind, a description standing for its task.
func (m model) visualRowsLabel(positions []selection.Position) string {
	tasks, seps, notes := 0, 0, 0
	for _, p := range visualRoundUpPositions(m.project.Tasks, positions) {
		switch row := m.project.Tasks[p.Row]; {
		case row.IsTask():
			tasks++
		case row.IsNote():
			notes++
		default:
			seps++
		}
	}
	var kinds []string
	for _, k := range []struct {
		n         int
		one, many string
	}{{tasks, "task", "tasks"}, {notes, "note", "notes"}, {seps, "separator", "separators"}} {
		if k.n > 0 {
			kinds = append(kinds, fmt.Sprintf("%d %s", k.n, plural(k.n, k.one, k.many)))
		}
	}
	return strings.Join(kinds, ", ")
}

func truncateText(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max]) + "..."
}
