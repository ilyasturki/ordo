package components

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ilyasturki/ordo/internal/attachments"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

type TaskLineRenderer struct {
	width               int
	statusDisplay       string
	priorityColor       string
	focused             bool
	visualMode          bool
	isCursor            bool
	cut                 bool
	filteredOut         bool
	descriptionExpanded bool
	searchQuery         string
	searchMatch         lipgloss.Style
	titleRows           int
	descriptionRows     int
	indent              string
	lead                string
	rest                string
	progress            string
	imageMissing        func(target string) bool
}

// Uncapped as a row limit lets a field take every row it wraps to.
const Uncapped = 0

// MaxRows is the maxRows ui.WrapClamped takes for text under limit.
func MaxRows(limit int, text string) int {
	if limit == Uncapped {
		return utf8.RuneCountInString(text) + 1 // every row holds a rune at least
	}
	return limit
}

func NewTaskLineRenderer(width int, statusDisplay, priorityColor string, focused bool) *TaskLineRenderer {
	return &TaskLineRenderer{
		width:           width,
		statusDisplay:   statusDisplay,
		priorityColor:   priorityColor,
		focused:         focused,
		titleRows:       ui.MaxLineRows,
		descriptionRows: DescriptionPreviewLines,
	}
}

func (r *TaskLineRenderer) WithRowLimits(title, description int) *TaskLineRenderer {
	r.titleRows, r.descriptionRows = title, description
	return r
}

func (r *TaskLineRenderer) WithNesting(indent int, progress string) *TaskLineRenderer {
	r.indent, r.progress = strings.Repeat(" ", indent), progress
	return r
}

// WithGuides draws a row's tree guides: lead on its first line, as wide as its
// indent, rest on the lines below it.
func (r *TaskLineRenderer) WithGuides(lead, rest string) *TaskLineRenderer {
	r.lead, r.rest = lead, rest
	return r
}

// GuideColumns lays guide over the first width columns, the rest blank.
func GuideColumns(guide string, width int) string {
	if w := ansi.StringWidth(guide); w < width {
		return guide + strings.Repeat(" ", width-w)
	}
	return ansi.Truncate(guide, width, "")
}

func (r *TaskLineRenderer) guided(guide string, width int, selected bool) string {
	text := GuideColumns(guide, width)
	if selected {
		return text
	}
	trimmed := strings.TrimRight(text, " ")
	if trimmed == "" {
		return text
	}
	return ui.MutedStyle.Render(trimmed) + text[len(trimmed):]
}

func (r *TaskLineRenderer) WithVisualMode(v bool) *TaskLineRenderer {
	r.visualMode = v
	return r
}

func (r *TaskLineRenderer) WithCursor(c bool) *TaskLineRenderer {
	r.isCursor = c
	return r
}

func (r *TaskLineRenderer) WithCut(c bool) *TaskLineRenderer {
	r.cut = c
	return r
}

func (r *TaskLineRenderer) WithFilteredOut(v bool) *TaskLineRenderer {
	r.filteredOut = v
	return r
}

func (r *TaskLineRenderer) WithDescriptionExpanded(v bool) *TaskLineRenderer {
	r.descriptionExpanded = v
	return r
}

func (r *TaskLineRenderer) WithImages(missing func(target string) bool) *TaskLineRenderer {
	r.imageMissing = missing
	return r
}

// WithSearch enables search-match highlighting: occurrences of query within the
// title/description are rendered with match instead of the base text style.
func (r *TaskLineRenderer) WithSearch(query string, match lipgloss.Style) *TaskLineRenderer {
	r.searchQuery = query
	r.searchMatch = match
	return r
}

// highlightLine styles one already-wrapped plain line with base, emphasizing any
// active search match within it. With no active query it is just
// base.Render(line).
func (r *TaskLineRenderer) highlightLine(line string, base lipgloss.Style) string {
	if r.searchQuery == "" {
		return base.Render(line)
	}
	return ui.HighlightMatches(line, r.searchQuery, base, r.searchMatch)
}

func (r *TaskLineRenderer) maybeCut(s lipgloss.Style) lipgloss.Style {
	if r.cut {
		return ui.ApplyCut(s)
	}
	return s
}

func (r *TaskLineRenderer) muteFilteredOut(s lipgloss.Style) lipgloss.Style {
	if r.filteredOut {
		return s.Faint(true)
	}
	return s
}

func (r *TaskLineRenderer) selectedStyle() lipgloss.Style {
	if r.visualMode {
		if r.isCursor {
			return r.maybeCut(ui.GetVisualCursorStyle(r.focused))
		}
		return r.maybeCut(ui.GetVisualSelectedStyle(r.focused))
	}
	return r.maybeCut(ui.GetSelectedStyle(r.focused))
}

func (r *TaskLineRenderer) Render(task domain.Task, selected bool) string {
	prefix := "  " + r.guided(r.lead, len(r.indent), false)
	if selected {
		prefix = "> " + r.guided(r.lead, len(r.indent), true)
	}
	priorityIcon := ui.PriorityIcon(task.Priority)

	if selected {
		return r.padToWidth(r.renderSelected(task, prefix, priorityIcon))
	}
	return r.renderUnselected(task, prefix, priorityIcon)
}

// padToWidth extends each rendered line to the full row width using the
// active selection style, so a visual-mode highlight reads as a solid band
// rather than stopping at the end of the text. Only active when the row
// participates in the visual range (r.visualMode); normal-mode selection
// keeps its current "text-width" highlight.
func (r *TaskLineRenderer) padToWidth(rendered string) string {
	if r.width <= 0 || !r.visualMode {
		return rendered
	}
	style := r.selectedStyle()
	lines := strings.Split(rendered, "\n")
	for i, l := range lines {
		lines[i] = ui.PadToStyle(l, r.width, style)
	}
	return strings.Join(lines, "\n")
}

const descriptionBar = "▎ "

const descriptionMark = "¶"

// descriptionPreviewMin is the free columns a title row needs before its description preview shows.
const descriptionPreviewMin = 12

// DescriptionPreviewLines is how many description lines an unfocused row shows
// before truncating to a "… +N more lines" tail row.
const DescriptionPreviewLines = 3

// descriptionLine is one display row. An image's chip takes a row of its own,
// cut to fit, so whether its file is there never changes a height.
type descriptionLine struct {
	text  string
	flags []mdFlag
	ref   *attachments.Ref
}

// wrapDescriptionLines returns the description as the rows it renders as with
// `available` content columns (<= 0 disables wrapping): markers dropped, blank
// lines skipped, each image a chip row of its own.
func wrapDescriptionLines(description string, available int) []descriptionLine {
	var lines []descriptionLine
	for _, l := range renderedLines(description) {
		for _, p := range l.pieces() {
			if p.ref != nil {
				lines = append(lines, descriptionLine{text: p.ref.Label(), ref: p.ref})
				continue
			}
			lines = append(lines, wrapPiece(p, available)...)
		}
	}
	return lines
}

// descriptionWindow caps only when that saves a row, since the tail takes one; focus is -1 or a line to keep in view.
func descriptionWindow(lines, maxRows, focus int) (int, int) {
	if maxRows == Uncapped || lines <= maxRows+1 {
		return 0, lines
	}
	start := 0
	if focus >= maxRows {
		start = min(focus-1, lines-maxRows)
	}
	return start, start + maxRows
}

// descriptionAvailable returns the content columns left for description text
// after the title-column indent and the blockquote bar (0 = no wrapping).
func descriptionAvailable(width, indent int) int {
	available := width - indent - ansi.StringWidth(descriptionBar)
	if width <= 0 || available < 1 {
		return 0
	}
	return available
}

// DescriptionHeight must match RenderDescription, whose window size a search match never changes.
func DescriptionHeight(description string, width, indent, maxRows int) int {
	lines := wrapDescriptionLines(description, descriptionAvailable(width, indent))
	start, end := descriptionWindow(len(lines), maxRows, -1)
	if end-start < len(lines) {
		return end - start + 1
	}
	return len(lines)
}

// RenderDescription renders a task description as a standalone, focusable block
// with a blockquote-style left bar. The bar sits at `indent` columns (aligned
// with the title on the task row) and text follows after it, its markdown drawn
// without the markers; faint when the task is completed or cancelled.
func (r *TaskLineRenderer) RenderDescription(task domain.Task, indent int, selected bool) string {
	description := task.Description
	if description == "" {
		return ""
	}
	indentStr := strings.Repeat(" ", indent)
	if indent >= 2 {
		indentStr = "  " + r.guided(r.rest, indent-2, selected)
	}
	available := descriptionAvailable(r.width, indent)

	textStyle := lipgloss.NewStyle()
	if task.Status == domain.StatusCompleted || task.Status == domain.StatusCancelled {
		textStyle = textStyle.Faint(true)
	}
	barStyle := ui.DescriptionBarStyle
	tailStyle := ui.MutedStyle
	chipStyle := ui.MutedStyle
	if r.cut {
		textStyle = ui.ApplyCut(textStyle)
		barStyle = ui.ApplyCut(barStyle)
		tailStyle = ui.ApplyCut(tailStyle)
		chipStyle = ui.ApplyCut(chipStyle)
	}

	// When selected, every visual line gets padded to the full row width so the
	// highlight rectangle is uniform — otherwise blank-line indents and short
	// paragraph tails produce a ragged selection band.
	shouldPad := selected && r.width > 0

	lines := wrapDescriptionLines(description, available)
	start, end := descriptionWindow(len(lines), r.descriptionRows, r.firstMatchLine(lines))
	shown := slices.Clone(lines[start:end])
	for i, l := range shown {
		if l.ref != nil {
			shown[i].text = fitChip(l.text+r.missingSuffix(*l.ref), available)
		}
	}
	if start > 0 {
		shown[0] = withEllipsis(shown[0], available)
	}
	out := make([]string, 0, len(shown)+1)
	for _, l := range shown {
		style := textStyle
		if l.ref != nil {
			style = chipStyle
		}
		out = append(out, r.styleDescriptionLine(indentStr, l, style, barStyle, selected, shouldPad))
	}
	if len(shown) < len(lines) {
		tail := fmt.Sprintf("… +%d more lines", len(lines)-end)
		if end == len(lines) {
			tail = fmt.Sprintf("… %d lines above", start)
		}
		if r.isCursor {
			tail += " · gi full view"
		}
		out = append(out, r.styleDescriptionLine(indentStr, descriptionLine{text: fitWidth(tail, available)}, tailStyle, barStyle, selected, shouldPad))
	}
	return strings.Join(out, "\n")
}

// firstMatchLine is the index of the first line holding a search match, or -1.
func (r *TaskLineRenderer) firstMatchLine(lines []descriptionLine) int {
	if r.searchQuery == "" {
		return -1
	}
	for i, l := range lines {
		if ui.FirstMatchIndex(l.text, r.searchQuery) >= 0 {
			return i
		}
	}
	return -1
}

func (r *TaskLineRenderer) missingSuffix(ref attachments.Ref) string {
	switch {
	case r.imageMissing == nil || !r.imageMissing(ref.Target):
		return ""
	case ref.Internal():
		return " (not synced yet)"
	}
	return " (missing)"
}

func fitChip(s string, width int) string {
	if width <= 0 {
		return s
	}
	return ansi.Truncate(s, width, ui.Ellipsis)
}

// fitWidth treats width <= 0 as no wrapping, so no limit.
func fitWidth(s string, width int) string {
	if width <= 0 {
		return s
	}
	return ansi.Truncate(s, width, "")
}

func (r *TaskLineRenderer) styleDescriptionLine(indentStr string, line descriptionLine, textStyle, barStyle lipgloss.Style, selected, shouldPad bool) string {
	if selected {
		sel := r.selectedStyle()
		prefix := indentStr + descriptionBar
		// Render the bar and text separately so a search match keeps its own
		// styling inside the selection band; pad with the band style to width.
		rendered := sel.Render(prefix) + r.highlightLine(line.text, sel)
		if shouldPad {
			rendered = ui.PadToStyle(rendered, r.width, sel)
		}
		return rendered
	}
	return indentStr + barStyle.Render(descriptionBar) + r.renderMd(line.text, line.flags, textStyle)
}

func (r *TaskLineRenderer) renderUnselected(task domain.Task, prefix, priorityIcon string) string {
	status := r.formatStatus(task.Status, false)
	finished := task.Status == domain.StatusCompleted || task.Status == domain.StatusCancelled
	iconStyled := ""
	if priorityIcon != "" {
		iconStyle := ui.PriorityIconStyle(task.Priority, r.priorityColor)
		if finished {
			iconStyle = iconStyle.Faint(true)
		}
		iconStyle = r.muteFilteredOut(r.maybeCut(iconStyle))
		iconStyled = iconStyle.Render(priorityIcon) + " "
	}
	tagStyled := r.tagSegment(task, finished, false)
	leading := tagStyled + iconStyled
	imageBadge := r.formatImageBadge(task, false)
	cutBadge, _ := r.formatCutBadge(false)
	suffix := cutBadge + r.formatProgressBadge(false) + imageBadge + r.formatFilteredOutBadge(false) + r.formatDescriptionBadge(task.Description, false)
	titleStyle := ui.TaskTitleStyle(task.Priority, task.Status, r.priorityColor)
	if r.progress != "" {
		titleStyle = titleStyle.Bold(true)
	}
	titleStyle = r.muteFilteredOut(r.maybeCut(titleStyle))
	prefixPart := fmt.Sprintf("%s[%s] ", prefix, status)

	if r.width <= 0 {
		return prefixPart + leading + r.highlightLine(task.Title, titleStyle) + suffix
	}

	indent := "  " + r.guided(r.rest, ansi.StringWidth(prefixPart)-2, false)
	return r.wrapContentWithSuffix(task, prefixPart, leading, indent, titleStyle, suffix, false)
}

// tagSegment renders the leading tag mark and its trailing space, or "" when
// untagged. On a highlighted row the mark becomes a reverse color block so it
// joins the selection bar; finished dims it on unselected rows only.
func (r *TaskLineRenderer) tagSegment(task domain.Task, finished, selected bool) string {
	seg := ui.TagSegmentText(task.TagColor)
	if seg == "" {
		return ""
	}
	if selected {
		style, _ := ui.TagBlockStyle(task.TagColor)
		return r.maybeCut(style).Render(seg)
	}
	style, _ := ui.TagDotStyle(task.TagColor, finished)
	return r.muteFilteredOut(r.maybeCut(style)).Render(seg)
}

func (r *TaskLineRenderer) renderSelected(task domain.Task, prefix, priorityIcon string) string {
	statusText := r.statusLabel(task.Status)
	selectedStyle := r.selectedStyle()
	priorityStyle := selectedStyle
	statusStyle := selectedStyle

	iconStyled := ""
	if priorityIcon != "" {
		// Keep the priority color visible on the selection bar by rendering the
		// icon as a reverse color block, the same treatment the tag dot gets in
		// tagSegment; fall back to the plain selection style when icon color is
		// off so the icon still sits in the band.
		iconStyle, ok := ui.PriorityIconBlockStyle(task.Priority, r.priorityColor)
		if !ok {
			iconStyle = selectedStyle
		}
		iconStyled = r.maybeCut(iconStyle).Render(priorityIcon + " ")
	}
	finished := task.Status == domain.StatusCompleted || task.Status == domain.StatusCancelled
	tagStyled := r.tagSegment(task, finished, true)
	leading := tagStyled + iconStyled

	imageBadge := r.formatImageBadge(task, true)
	cutBadge, _ := r.formatCutBadge(true)
	suffix := cutBadge + r.formatProgressBadge(true) + imageBadge + r.formatFilteredOutBadge(true) + r.formatDescriptionBadge(task.Description, true)

	prefixPart := selectedStyle.Render(prefix+"[") +
		statusStyle.Render(statusText) +
		selectedStyle.Render("] ")

	if r.width <= 0 {
		return prefixPart + leading + r.highlightLine(task.Title, priorityStyle) + suffix
	}

	indent := r.selectedStyle().Render("  " + r.guided(r.rest, ansi.StringWidth(prefix+"["+statusText+"] ")-2, true))
	return r.wrapContentWithSuffix(task, prefixPart, leading, indent, priorityStyle, suffix, true)
}

// titleWidth reserves the trailing badges on every row although only the last carries them.
func (r *TaskLineRenderer) titleWidth(task domain.Task) int {
	lead := "  " + r.indent + "[" + r.statusLabel(task.Status) + "] " + ui.TagSegmentText(task.TagColor)
	if icon := ui.PriorityIcon(task.Priority); icon != "" {
		lead += icon + " "
	}
	_, cutText := r.formatCutBadge(false)
	badges := cutText + r.progressBadgeText() + r.imageBadgeText(task) + r.filteredOutBadgeText() + r.descriptionBadgeText(task.Description)
	if chip := r.descriptionChipText(task.Title, task.Description); chip != "" {
		badges += " " + chip
	}
	return safeWidth(r.width, ansi.StringWidth(lead+badges))
}

// TitleRows must match the rows Render draws.
func (r *TaskLineRenderer) TitleRows(task domain.Task) int {
	if r.width <= 0 {
		return 1
	}
	return ui.CountClamped(task.Title, r.titleWidth(task), r.maxTitleRows(task.Title))
}

func (r *TaskLineRenderer) maxTitleRows(title string) int {
	return MaxRows(r.titleRows, title)
}

// wrapContentWithSuffix lays the title out behind prefixPart, continuation rows
// behind indent, with suffix on the last row.
func (r *TaskLineRenderer) wrapContentWithSuffix(task domain.Task, prefixPart, leading, indent string, titleStyle lipgloss.Style, suffix string, selected bool) string {
	wrapLines := r.clampTitle(task.Title, r.titleWidth(task))
	last := len(wrapLines) - 1

	result := make([]string, len(wrapLines))
	for i, line := range wrapLines {
		rendered := indent + r.highlightLine(line, titleStyle)
		if i == 0 {
			rendered = prefixPart + leading + r.highlightLine(line, titleStyle)
		}
		if i == last {
			rendered += suffix
			rendered += r.descriptionPreview(task.Description, rendered, r.descriptionChipText(task.Title, task.Description), selected)
		}
		result[i] = rendered
	}
	return strings.Join(result, "\n")
}

func (r *TaskLineRenderer) formatStatus(status string, selected bool) string {
	label := r.statusLabel(status)
	if selected {
		return label
	}
	return r.muteFilteredOut(ui.StatusStyle(status)).Render(label)
}

func (r *TaskLineRenderer) filteredOutBadgeText() string {
	if !r.filteredOut {
		return ""
	}
	return " (filtered out)"
}

func (r *TaskLineRenderer) formatFilteredOutBadge(selected bool) string {
	text := r.filteredOutBadgeText()
	if text == "" {
		return ""
	}
	if selected {
		return r.selectedStyle().Render(text)
	}
	return ui.MutedStyle.Render(text)
}

func (r *TaskLineRenderer) statusLabel(status string) string {
	if r.statusDisplay == "icons" {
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

// clampTitle wraps a title into the rows a list row may occupy, with the window
// aimed at the search match so a hit past the cap is still visible.
func (r *TaskLineRenderer) clampTitle(title string, available int) []string {
	return ui.WrapClamped(title, available, r.maxTitleRows(title), ui.FirstMatchIndex(title, r.searchQuery))
}

func safeWidth(totalWidth, overhead int) int {
	available := totalWidth - overhead
	if available < 1 {
		return 1
	}
	return available
}

func (r *TaskLineRenderer) progressBadgeText() string {
	if r.progress == "" {
		return ""
	}
	return "  " + r.progress
}

func (r *TaskLineRenderer) formatProgressBadge(selected bool) string {
	text := r.progressBadgeText()
	if text == "" {
		return ""
	}
	if selected {
		return r.selectedStyle().Render(text)
	}
	return ui.MutedStyle.Render(text)
}

func (r *TaskLineRenderer) formatDescriptionBadge(description string, selected bool) string {
	text := r.descriptionBadgeText(description)
	if text == "" {
		return ""
	}
	if selected {
		return r.selectedStyle().Render(text)
	}
	return " " + r.muteFilteredOut(r.maybeCut(ui.DescriptionMarkStyle)).Render(descriptionMark)
}

// descriptionPreview is the first line of the description behind the title's last row, then chip flush right.
func (r *TaskLineRenderer) descriptionPreview(description, rendered, chip string, selected bool) string {
	chipWidth := ansi.StringWidth(chip)
	reserved := 0
	if chipWidth > 0 {
		reserved = chipWidth + 1
	}
	left := r.width - ansi.StringWidth(rendered) - reserved
	out := ""
	if r.descriptionBadgeText(description) != "" && left >= descriptionPreviewMin {
		text, flags := firstDescriptionText(description)
		text, flags = truncateEllipsis(text, flags, left-1)
		if selected {
			out = r.selectedStyle().Render(" ") + r.highlightLine(text, r.selectedStyle())
		} else {
			out = " " + r.renderMd(text, flags, r.maybeCut(ui.MutedStyle))
		}
	}
	if chipWidth == 0 {
		return out
	}
	gap := 1
	if r.width > 0 {
		gap = r.width - ansi.StringWidth(rendered) - ansi.StringWidth(out) - chipWidth
	}
	if gap < 1 {
		return out
	}
	if selected {
		return out + r.selectedStyle().Render(strings.Repeat(" ", gap)+chip)
	}
	return out + strings.Repeat(" ", gap) + r.maybeCut(ui.MutedStyle).Render(chip)
}

// firstDescriptionText is the first line of text the description renders, markers gone.
func firstDescriptionText(description string) (string, []mdFlag) {
	for _, l := range renderedLines(description) {
		for _, p := range l.pieces() {
			if p.ref != nil {
				continue
			}
			var rs []rune
			var flags []mdFlag
			for i, r := range p.runes {
				if unicode.IsSpace(r) {
					if len(rs) == 0 || rs[len(rs)-1] == ' ' {
						continue
					}
					r = ' '
				}
				rs, flags = append(rs, r), append(flags, p.flags[i])
			}
			return strings.TrimRight(string(rs), " "), flags[:len([]rune(strings.TrimRight(string(rs), " ")))]
		}
	}
	return "", nil
}

// truncateEllipsis cuts text to width cells, an … in the last one when it cut.
func truncateEllipsis(text string, flags []mdFlag, width int) (string, []mdFlag) {
	if width < 1 {
		return "", nil
	}
	if ansi.StringWidth(text) <= width {
		return text, flags
	}
	cut, cutFlags := cutRunes(text, flags, width-1)
	return cut + ui.Ellipsis, append(append([]mdFlag{}, cutFlags...), 0)
}

func (r *TaskLineRenderer) formatImageBadge(task domain.Task, selected bool) string {
	return r.styleImageBadge(r.imageBadgeText(task), selected)
}

func (r *TaskLineRenderer) styleImageBadge(text string, selected bool) string {
	if text == "" {
		return ""
	}
	if selected {
		return r.selectedStyle().Render(text)
	}
	return r.maybeCut(ui.MutedStyle).Render(text)
}

// imageBadgeText is the badge after the title, which a collapsed description's chip takes over.
func (r *TaskLineRenderer) imageBadgeText(task domain.Task) string {
	if r.chipHoldsImages(task.Description) {
		return ""
	}
	return imageBadgeText(task)
}

// Shown with descriptions expanded too, unlike ¶, so a task carrying a
// screenshot stands out while picking tasks. It counts what gi lists.
func imageBadgeText(task domain.Task) string {
	switch n := len(attachments.Refs(task.Title + "\n" + task.Description)); n {
	case 0:
		return ""
	case 1:
		return " " + attachments.Glyph
	default:
		return fmt.Sprintf(" %s%d", attachments.Glyph, n)
	}
}

// NoteBadgesText is the plain text of the badges a note's last row carries, which every row of its text leaves room for.
func NoteBadgesText(note domain.Task, descriptionExpanded bool) string {
	r := TaskLineRenderer{descriptionExpanded: descriptionExpanded}
	return imageBadgeText(note) + r.descriptionBadgeText(note.Description)
}

// RenderNoteBadges draws a note's badges behind its last row, rendered, then its description's first line where room is left.
func (r *TaskLineRenderer) RenderNoteBadges(note domain.Task, rendered string, selected bool) string {
	suffix := r.styleImageBadge(imageBadgeText(note), selected) + r.formatDescriptionBadge(note.Description, selected)
	return suffix + r.descriptionPreview(note.Description, rendered+suffix, "", selected)
}

func (r *TaskLineRenderer) descriptionBadgeText(description string) string {
	if description == "" || r.descriptionExpanded {
		return ""
	}
	return " " + descriptionMark
}

func (r *TaskLineRenderer) formatCutBadge(selected bool) (string, string) {
	if !r.cut {
		return "", ""
	}
	text := ui.CutMark
	if selected {
		return r.selectedStyle().Render(text), text
	}
	return ui.CutBadgeStyle.Render(text), text
}
