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

func renderProjectLine(name string, selected, focused, filtered, visualMode bool, unsavedMark, statusText string, width int) string {
	prefix := "  "
	if selected {
		prefix = "> "
	}
	line := fmt.Sprintf("%s■ %s", prefix, name)
	if selected {
		if visualMode {
			line = ui.GetVisualSelectedStyle(focused).Render(line)
		} else {
			line = ui.GetSelectedStyle(focused).Render(line)
		}
	} else {
		line = ui.HeaderStyle.Render(line)
	}
	if filtered {
		line += " " + ui.FilterTagStyle.Render("[filtered]")
	}
	if visualMode {
		line += " " + ui.VisualTagStyle.Render("[visual]")
	}
	return withStatus(withUnsavedMark(line, unsavedMark), statusText, width)
}

func withUnsavedMark(line, mark string) string {
	if mark == "" {
		return line
	}
	return line + " " + ui.UnsavedTagStyle.Render(mark)
}

func renderHiddenLine(hidden int, peeking bool, indent int, selected, focused bool, width int) string {
	text := fmt.Sprintf("(%d hidden by the filter)", hidden)
	if peeking {
		text = fmt.Sprintf("(hide the %d filtered out)", hidden)
	}
	line := ui.MutedStyle.Render("  " + strings.Repeat(" ", indent) + text)
	if selected {
		line = ui.GetSelectedStyle(focused).Render("> " + strings.Repeat(" ", indent) + text)
	}
	if width > 0 {
		line = ansi.Truncate(line, width, "")
	}
	return line
}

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
	prefix := "> " + ui.HeaderStyle.Render("■ ")
	cursorStyle := ui.GetCursorStyle(m.ui.Screen.WindowFocused)
	return m.withEditError(renderEditRows(m.editRows(projectPrefixWidth), projectPrefixWidth, prefix, ui.HeaderStyle, cursorStyle), projectPrefixWidth)
}

// withEditError adds the editor's error as one row under the edited text.
func (m model) withEditError(rows string, overhead int) string {
	if m.ui.Edit.err == "" {
		return rows
	}
	msg := truncateText(m.ui.Edit.err, safeWidth(m.ui.Screen.Width, overhead))
	return rows + "\n" + strings.Repeat(" ", overhead) + ui.ErrorStyle.Render(msg)
}

func renderCategoryLine(h categoryHeader, selected bool, width, maxRows int, focused bool, visualMode bool, isCursor bool, searchQuery string, searchMatch lipgloss.Style) string {
	name, aggregateStatus, cut := h.name, h.status, h.cut
	prefix := "  "
	if selected {
		prefix = "> "
	}
	style := ui.CategoryStyle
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

	foldIndicator := "▼ "
	if h.folded {
		foldIndicator = "▶ "
	}

	statusBadge := ""
	statusBadgeText := ""
	if aggregateStatus != "" {
		statusBadgeText = " [" + statusIcon(aggregateStatus) + "]"
		switch {
		case selected && visualMode && isCursor:
			statusBadge = ui.GetVisualCursorStyle(focused).Render(statusBadgeText)
		case selected && visualMode:
			statusBadge = ui.GetVisualSelectedStyle(focused).Render(statusBadgeText)
		case selected:
			statusBadge = ui.GetSelectedStatusStyle(aggregateStatus, focused).Render(statusBadgeText)
		default:
			statusBadge = ui.StatusStyle(aggregateStatus).Render(statusBadgeText)
		}
	}

	progressBadge := ""
	if h.progress != "" {
		text := " " + h.progress
		switch {
		case selected && visualMode && isCursor:
			progressBadge = ui.GetVisualCursorStyle(focused).Render(text)
		case selected && visualMode:
			progressBadge = ui.GetVisualSelectedStyle(focused).Render(text)
		case selected:
			progressBadge = ui.GetSelectedStyle(focused).Render(text)
		default:
			progressBadge = ui.MutedStyle.Render(text)
		}
	}

	cutBadge := ""
	cutBadgeText := ""
	if cut {
		cutBadgeText = ui.CutMark
		if selected {
			cutBadge = style.Render(cutBadgeText)
		} else {
			cutBadge = ui.CutBadgeStyle.Render(cutBadgeText)
		}
	}

	pinBadge := ""
	if h.pinned {
		switch {
		case selected && visualMode && isCursor:
			pinBadge = ui.GetVisualCursorStyle(focused).Render(ui.PinMark)
		case selected && visualMode:
			pinBadge = ui.GetVisualSelectedStyle(focused).Render(ui.PinMark)
		case selected:
			pinBadge = ui.GetSelectedStyle(focused).Render(ui.PinMark)
		default:
			pinBadge = ui.MutedStyle.Render(ui.PinMark)
		}
	}

	filterBadge := ""
	if h.filtered {
		switch {
		case selected && visualMode && isCursor:
			filterBadge = ui.GetVisualCursorStyle(focused).Render(categoryFilterBadge)
		case selected && visualMode:
			filterBadge = ui.GetVisualSelectedStyle(focused).Render(categoryFilterBadge)
		case selected:
			filterBadge = ui.GetSelectedStyle(focused).Render(categoryFilterBadge)
		default:
			filterBadge = ui.FilterTagStyle.Render(categoryFilterBadge)
		}
	}

	suffix := pinBadge + cutBadge + statusBadge + progressBadge + filterBadge

	if width <= 0 {
		return style.Render(prefix+foldIndicator) + ui.HighlightMatches(name, searchQuery, style, searchMatch) + suffix
	}

	available := categoryNameWidth(width, h)
	lines := ui.WrapClamped(name, available, components.MaxRows(maxRows, name), ui.FirstMatchIndex(name, searchQuery))
	indent := strings.Repeat(" ", prefixWidth+categoryFoldWidth)

	var result []string
	for i, line := range lines {
		styledLine := ui.HighlightMatches(line, searchQuery, style, searchMatch)
		if i == 0 {
			result = append(result, style.Render(prefix+foldIndicator)+styledLine+suffix)
		} else {
			result = append(result, style.Render(indent)+styledLine)
		}
	}
	if selected && visualMode {
		for i, l := range result {
			result[i] = ui.PadToStyle(l, width, style)
		}
	}
	return strings.Join(result, "\n")
}

const categoryFoldWidth = 2 // "▼ "

// categoryNameWidth is shared by the renderer and the layout so both count the same rows.
const categoryFilterBadge = " [filtered]"

func categoryNameWidth(width int, h categoryHeader) int {
	badges := 0
	if h.status != "" {
		badges += ansi.StringWidth(" [" + statusIcon(h.status) + "]")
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
	return safeWidth(width, prefixWidth+categoryFoldWidth+badges)
}

func (m model) renderTaskLine(catIdx, taskIdx int, guide rowGuide, selected bool, width int, focused bool, visualMode bool, isCursor bool, cut bool) string {
	cfg := m.deps.CfgManager.Get()
	cat := m.project.Categories[catIdx]
	task := cat.Tasks[taskIdx]
	limits := m.rowLimits()
	renderer := components.NewTaskLineRenderer(width, cfg.StatusDisplay, cfg.PriorityColor, focused).
		WithNesting(taskIndent(cat, taskIdx, cfg.StatusDisplay), foldBadge(cat, taskIdx, &m.ui.Fold)).
		WithGuides(guide.lead, guide.rest).
		WithVisualMode(visualMode).
		WithCursor(isCursor).
		WithCut(cut).
		WithFilteredOut(m.ui.Filter.FilteredOut(cat, taskIdx)).
		WithDescriptionExpanded(m.ui.Screen.ExpandDescriptions || limits.expands(task.ID)).
		WithRowLimits(limits.titleRows(task.ID), components.DescriptionPreviewLines)
	if q := m.searchQuery(); q != "" {
		renderer = renderer.WithSearch(q, m.searchMatchStyle(isCursor))
	}
	return renderer.Render(task, selected)
}

func (m model) renderTaskDescription(catIdx, taskIdx int, guide rowGuide, descriptionRows int, selected bool, width int, focused bool, visualMode bool, isCursor bool, cut bool) string {
	cfg := m.deps.CfgManager.Get()
	task := m.project.Categories[catIdx].Tasks[taskIdx]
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
	indent := taskTitleColumn(task, cfg.StatusDisplay, m.rowIndent(catIdx, taskIdx))
	return renderer.RenderDescription(task, indent, selected)
}

// taskTitleColumn is where the title starts, so the description's bar can sit flush with it.
func taskTitleColumn(task domain.Task, statusDisplay string, indent int) int {
	prefix := "  " + strings.Repeat(" ", indent)
	dotText := ui.TagSegmentText(task.TagColor)
	priorityIcon := ui.PriorityIcon(task.Priority)
	iconText := ""
	if priorityIcon != "" {
		iconText = priorityIcon + " "
	}
	statusText := statusLabel(task.Status, statusDisplay)
	return ansi.StringWidth(prefix + "[" + statusText + "] " + dotText + iconText)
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

func formatStatus(status, displayMode string) string {
	return ui.StatusStyle(status).Render(statusLabel(status, displayMode))
}

func (m model) renderEditCategoryLine(indent int) string {
	prefix := "> " + strings.Repeat(" ", indent)
	cursorStyle := ui.GetCursorStyle(m.ui.Screen.WindowFocused)
	if m.ui.Edit.isAdding && m.ui.Edit.input.Value() == "" {
		placeholder := ui.MutedStyle.Render("Enter category name...")
		styledText := cursorStyle.Render(" ") + placeholder
		return prefixLine(styledText, m.ui.Screen.Width, prefixWidth+indent, prefix)
	}
	return m.withEditError(renderEditRows(m.editRows(prefixWidth+indent), prefixWidth+indent, prefix, ui.CategoryStyle, cursorStyle), prefixWidth+indent)
}

func (m model) renderEditTaskLine(task domain.Task, indent int, lead string) string {
	prefix := "> " + fainted(guideText(lead, indent))
	cfg := m.deps.CfgManager.Get()
	statusText := formatStatus(task.Status, cfg.StatusDisplay)
	titleStyle := ui.PriorityStyle(task.Priority, cfg.PriorityColor)
	iconStyle := ui.PriorityIconStyle(task.Priority, cfg.PriorityColor)
	icon := ui.PriorityIcon(task.Priority)
	iconPrefix := ""
	if icon != "" {
		iconPrefix = iconStyle.Render(icon) + " "
	}
	dotPrefix := ""
	dotPlain := ui.TagSegmentText(task.TagColor)
	if dotPlain != "" {
		dotStyle, _ := ui.TagDotStyle(task.TagColor, task.Status == domain.StatusCompleted || task.Status == domain.StatusCancelled)
		dotPrefix = dotStyle.Render(dotPlain)
	}
	prefixPart := fmt.Sprintf("%s[%s] %s%s", prefix, statusText, dotPrefix, iconPrefix)
	overhead := taskTitleColumn(task, cfg.StatusDisplay, indent)
	cursorStyle := ui.GetCursorStyle(m.ui.Screen.WindowFocused)
	if m.ui.Edit.isAdding && m.ui.Edit.input.Value() == "" {
		placeholder := ui.MutedStyle.Render("Enter task title...")
		styledText := cursorStyle.Render(" ") + placeholder
		return prefixLine(styledText, m.ui.Screen.Width, overhead, prefixPart)
	}
	return renderEditRows(m.editRows(overhead), overhead, prefixPart, titleStyle, cursorStyle)
}

// separatorRule is the heavy box-drawing glyph the divider is built from.
const separatorRule = "━"

// separatorLead is the short rule that precedes a labeled separator's text.
const separatorLead = separatorRule + separatorRule

// Columns left of the edited text: "> ■ " and "> ━━ ".
const (
	projectPrefixWidth   = 4
	separatorPrefixWidth = 5
)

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
// is the leading rule, dot the tag mark, label the text, right the trailing rule.
// It is the single source of the divider geometry, shared by the selected and
// unselected render paths. width is assumed >= 1 (see sepContentWidth).
type separatorLayout struct {
	left  string
	dot   string
	label string
	right string
}

// layoutSeparator takes dot as ui.TagSegmentText gives it, "" when untagged.
func layoutSeparator(prefix, label, dot string, width int) separatorLayout {
	if label == "" && dot == "" {
		return separatorLayout{left: prefix + strings.Repeat(separatorRule, width)}
	}
	head := separatorLead + " "
	used := ansi.StringWidth(head + dot)
	gap := ""
	if label != "" {
		gap = " "
		used += ansi.StringWidth(label + gap)
	}
	if used >= width {
		if dot == "" {
			return separatorLayout{left: prefix + ansi.Truncate(head+label, width, "…")}
		}
		return separatorLayout{left: prefix + head, dot: dot, label: ansi.Truncate(label, max(width-ansi.StringWidth(head+dot), 0), "…")}
	}
	trailing := strings.Repeat(separatorRule, width-used)
	return separatorLayout{left: prefix + head, dot: dot, label: label, right: gap + trailing}
}

// renderSeparatorLine draws an in-category divider: a heavy rule capped to the
// content column. A labeled separator reads "━━ label ━━━━" with the label set
// off from the rule. When selected the whole row takes the selection band; in
// visual mode it takes the visual cursor or visual range band so a divider
// swept into a task selection reads as part of the block. hidden, the tasks of
// its section the filter hides, reads faint after the label.
func (m model) renderSeparatorLine(sep domain.Task, hidden, indent int, selected, focused, visualMode, isCursor, cut bool, width int, searchQuery string, searchMatch lipgloss.Style) string {
	prefix := "  " + strings.Repeat(" ", indent)
	if selected {
		prefix = "> " + strings.Repeat(" ", indent)
	}
	avail := 0
	if width > 0 {
		avail = safeWidth(width, prefixWidth+indent)
	}
	title := strings.TrimSpace(sep.Title)
	label := title
	if hidden > 0 {
		label = strings.TrimPrefix(title+" · ", " · ") + fmt.Sprintf("%d hidden", hidden)
	}
	layout := layoutSeparator(prefix, label, ui.TagSegmentText(sep.TagColor), sepContentWidth(avail))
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
		dot := lineTagSegment(sep, layout.dot, true, cut)
		if cut {
			style = ui.ApplyCut(style)
			return style.Render(layout.left) + dot + style.Render(layout.label+layout.right) + style.Render(ui.CutMark)
		}
		return style.Render(layout.left) + dot + style.Render(layout.label+layout.right)
	}

	ruleStyle := ui.SeparatorStyle
	labelStyle := ui.HeaderStyle
	cutBadge := ""
	if cut {
		ruleStyle = ui.ApplyCut(ruleStyle)
		labelStyle = ui.ApplyCut(labelStyle)
		cutBadge = ui.CutBadgeStyle.Render(ui.CutMark)
	}
	dot := lineTagSegment(sep, layout.dot, false, cut)
	if layout.label == "" {
		return ruleStyle.Render(layout.left) + dot + ruleStyle.Render(layout.right) + cutBadge
	}
	// Labeled: heavy rule with the label emphasized so it anchors the row,
	// honoring any active search highlight (a no-op when the query is empty).
	styledLabel := ui.HighlightMatches(ownLabel, searchQuery, labelStyle, searchMatch) + ui.MutedStyle.Render(count)
	return ruleStyle.Render(layout.left) + dot + styledLabel + ruleStyle.Render(layout.right) + cutBadge
}

// lineTagSegment draws a separator's or a note's mark as a task's tagSegment does.
func lineTagSegment(row domain.Task, seg string, selected, cut bool) string {
	if seg == "" {
		return ""
	}
	style, _ := ui.TagDotStyle(row.TagColor, false)
	if selected {
		style, _ = ui.TagBlockStyle(row.TagColor)
	}
	if cut {
		style = ui.ApplyCut(style)
	}
	return style.Render(seg)
}

// renderEditSeparatorLine draws the inline editor for a separator's label,
// entered with Enter. An empty value shows a placeholder rather than a rule.
func (m model) renderEditSeparatorLine(sep domain.Task, indent int) string {
	dot := ui.TagSegmentText(sep.TagColor)
	styledPrefix := ui.SeparatorStyle.Render("> "+strings.Repeat(" ", indent)+separatorLead+" ") + lineTagSegment(sep, dot, false, false)
	overhead := separatorPrefixWidth + indent + ansi.StringWidth(dot)
	cursorStyle := ui.GetCursorStyle(m.ui.Screen.WindowFocused)

	if m.ui.Edit.input.Value() == "" {
		placeholder := ui.MutedStyle.Render("Enter separator label...")
		styledText := cursorStyle.Render(" ") + placeholder
		return prefixLine(styledText, m.ui.Screen.Width, overhead, styledPrefix)
	}
	return renderEditRows(m.editRows(overhead), overhead, styledPrefix, ui.HeaderStyle, cursorStyle)
}

// noteLead puts mark (a dash, or a parent's fold glyph) under a task's status glyph and ends where a task's title starts.
func noteLead(cursor, guide string, indent int, statusDisplay, mark string) string {
	slot := statusSlot(statusDisplay)
	return cursor + guide + strings.Repeat(" ", indent-ansi.StringWidth(guide)+slot/2) + mark + strings.Repeat(" ", slot-slot/2)
}

// noteMark is the dash of a note, or the fold glyph of one that holds rows.
func noteMark(cat domain.Category, ti int, fold *FoldState) string {
	if mark := foldMark(cat, ti, fold); mark != "" {
		return mark
	}
	return "-"
}

func noteFoldText(count string) string {
	if count == "" {
		return ""
	}
	return " " + count
}

func noteTextColumn(note domain.Task, statusDisplay string, indent int) int {
	return taskTitleColumn(domain.Task{TagColor: note.TagColor}, statusDisplay, indent)
}

// noteTextWidth is shared by the renderer and the layout so both count the same rows.
func noteTextWidth(width, column int, cut bool, badges string) int {
	overhead := column + ansi.StringWidth(badges)
	if cut {
		overhead += ansi.StringWidth(ui.CutMark)
	}
	return safeWidth(width, overhead)
}

func noteRows(limits rowLimits, note domain.Task) int {
	return components.MaxRows(limits.titleRows(note.ID), note.Title)
}

// renderNoteLine draws a note: a dash under the status glyph and its text where
// titles start, in the terminal's own colour and weight, wrapped and clamped like a title.
// A note that holds rows reads bold, as the heading of the rows under it.
func (m model) renderNoteLine(catIdx, taskIdx int, guide rowGuide, selected, focused, visualMode, isCursor, cut bool) string {
	cat := m.project.Categories[catIdx]
	note := cat.Tasks[taskIdx]
	indent := m.rowIndent(catIdx, taskIdx)
	width := m.ui.Screen.Width
	statusDisplay := m.deps.CfgManager.Get().StatusDisplay
	lead := guideText(guide.lead, indent)
	mark := noteMark(cat, taskIdx, &m.ui.Fold)
	faintMark := mark
	if mark != "-" {
		faintMark = fainted(mark)
	}
	prefix := noteLead("  ", fainted(lead), indent, statusDisplay, faintMark)
	style := lipgloss.NewStyle()
	if domain.HasChildren(cat.Tasks, taskIdx) {
		style = style.Bold(true)
	}
	foldText := noteFoldText(childCount(cat, taskIdx))
	foldMark := fainted(foldText)
	if selected {
		prefix = noteLead("> ", lead, indent, statusDisplay, mark)
		switch {
		case visualMode && isCursor:
			style = ui.GetVisualCursorStyle(focused)
		case visualMode:
			style = ui.GetVisualSelectedStyle(focused)
		default:
			style = ui.GetSelectedStyle(focused)
		}
	}
	cutBadge := ""
	if cut {
		style = ui.ApplyCut(style)
		cutBadge = ui.CutBadgeStyle.Render(ui.CutMark)
		if selected {
			cutBadge = style.Render(ui.CutMark)
		}
	}
	if selected {
		foldMark = style.Render(foldText)
	}
	query, match := m.searchQuery(), m.searchMatchStyle(isCursor)
	limits := m.rowLimits()
	expanded := m.ui.Screen.ExpandDescriptions || limits.expands(note.ID)
	badges := components.NewTaskLineRenderer(width, statusDisplay, "", focused).
		WithVisualMode(visualMode).
		WithCursor(isCursor).
		WithCut(cut).
		WithDescriptionExpanded(expanded)
	if query != "" {
		badges = badges.WithSearch(query, match)
	}
	dot := lineTagSegment(note, ui.TagSegmentText(note.TagColor), selected, cut)
	if width <= 0 {
		line := style.Render(prefix) + dot + ui.HighlightMatches(note.Title, query, style, match) + foldMark + cutBadge
		return line + badges.RenderNoteBadges(note, line, selected)
	}
	column := noteTextColumn(note, statusDisplay, indent)
	lines := ui.WrapClamped(note.Title, noteTextWidth(width, column, cut, foldText+components.NoteBadgesText(note, expanded)), noteRows(limits, note), ui.FirstMatchIndex(note.Title, query))
	rest := guideText(guide.rest, column-2)
	continuation := "  " + fainted(rest)
	if selected {
		continuation = style.Render("  " + rest)
	}
	out := make([]string, len(lines))
	for i, line := range lines {
		lead := continuation
		if i == 0 {
			lead = style.Render(prefix) + dot
		}
		out[i] = lead + ui.HighlightMatches(line, query, style, match)
	}
	out[len(out)-1] += foldMark + cutBadge
	out[len(out)-1] += badges.RenderNoteBadges(note, out[len(out)-1], selected)
	if selected && visualMode {
		for i := range out {
			out[i] = ui.PadToStyle(out[i], width, style)
		}
	}
	return strings.Join(out, "\n")
}

func (m model) renderEditNoteLine(note domain.Task, indent int, lead string) string {
	statusDisplay := m.deps.CfgManager.Get().StatusDisplay
	prefix := noteLead("> ", fainted(guideText(lead, indent)), indent, statusDisplay, "-") + lineTagSegment(note, ui.TagSegmentText(note.TagColor), false, false)
	overhead := noteTextColumn(note, statusDisplay, indent)
	cursorStyle := ui.GetCursorStyle(m.ui.Screen.WindowFocused)
	if m.ui.Edit.input.Value() == "" {
		placeholder := ui.MutedStyle.Render("Enter note text...")
		return prefixLine(cursorStyle.Render(" ")+placeholder, m.ui.Screen.Width, overhead, prefix)
	}
	return renderEditRows(m.editRows(overhead), overhead, prefix, lipgloss.NewStyle(), cursorStyle)
}

func (m model) statusText() string {
	if m.ui.Screen.StatusMsg != "" {
		return m.ui.Screen.StatusMsg
	}
	if m.ui.Modes.IsVisual() {
		positions := m.visualSelectedPositions()
		count := len(positions)
		noun := plural(count, "category", "categories")
		if m.ui.Visual.Kind != selection.FocusCategory {
			return "-- VISUAL -- " + m.visualRowsLabel(positions) + " selected"
		}
		return fmt.Sprintf("-- VISUAL -- %d %s selected", count, noun)
	}
	return ""
}

// visualRowsLabel counts a task-level selection by kind, a description standing for its task.
func (m model) visualRowsLabel(positions []selection.Position) string {
	tasks, seps, notes, folded, hidden := 0, 0, 0, 0, 0
	for _, p := range visualRoundUpPositions(m.project.Categories, positions) {
		switch p.Kind {
		case selection.FocusTask:
			tasks++
		case selection.FocusSeparator:
			if m.project.Categories[p.CategoryIndex].Tasks[p.TaskIndex].IsNote() {
				notes++
			} else {
				seps++
			}
		case selection.FocusCategory:
			folded++
			hidden += countTasks(m.foldedCategoryRows(p.CategoryIndex))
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
	label := strings.Join(kinds, ", ")
	if folded > 0 {
		fold := fmt.Sprintf("%d folded categor%s (%d %s)", folded, plural(folded, "y", "ies"), hidden, plural(hidden, "task", "tasks"))
		label = strings.TrimPrefix(label+" + "+fold, " + ")
	}
	return label
}

func truncateText(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max]) + "..."
}
