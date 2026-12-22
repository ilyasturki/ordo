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
	folded              bool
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

func (r *TaskLineRenderer) WithFolded(v bool) *TaskLineRenderer {
	r.folded = v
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
	box := "[" + r.statusLabel(task.Status) + "]"
	finished := task.Status == domain.StatusCompleted || task.Status == domain.StatusCancelled
	titleStyle := ui.TaskTitleStyle(task.Priority, task.Status, r.priorityColor)
	if r.progress != "" {
		titleStyle = titleStyle.Bold(true)
	}
	titleStyle = r.muteFilteredOut(r.maybeCut(titleStyle))

	column := r.textColumn()
	lead := r.guided(r.lead, len(r.indent), selected)
	rest := r.guided(r.rest, column, selected)
	var first string
	if selected {
		sel := r.selectedStyle()
		titleStyle = sel
		first = sel.Render(lead + box + " ")
		rest = sel.Render(rest)
	} else {
		first = lead + r.styleStatusBox(task.Status) + " "
	}
	return r.renderRow(task.Title, task.Description, r.taskMarks(task, finished, selected), titleStyle, first, rest, selected)
}

// textColumn is where a task's title and a note's text start: past the guides and the status box.
func (r *TaskLineRenderer) textColumn() int {
	return len(r.indent) + ansi.StringWidth("["+r.statusLabel("")+"] ")
}

func (r *TaskLineRenderer) styleStatusBox(status string) string {
	label := r.statusLabel(status)
	if r.statusDisplay == "icons" {
		return r.muteFilteredOut(ui.StatusBoxStyle(status)).Render("[" + label + "]")
	}
	return "[" + r.muteFilteredOut(ui.StatusStyle(status)).Render(label) + "]"
}

// rowMark is one mark hung behind a title: the gap before it and its glyph.
type rowMark struct {
	gap, glyph string
	style      lipgloss.Style
}

func (m rowMark) width() int { return ansi.StringWidth(m.gap + m.glyph) }

// In a visual range a mark's hue would fill its cell as a solid block on the band.
func (r *TaskLineRenderer) inBand() bool { return r.visualMode && !r.isCursor }

// mark takes the band style on a selected row, and style elsewhere.
func (r *TaskLineRenderer) mark(gap, glyph string, style lipgloss.Style, selected bool) rowMark {
	if selected {
		style = r.selectedStyle()
	}
	return rowMark{gap: gap, glyph: glyph, style: style}
}

func (r *TaskLineRenderer) tagMark(row domain.Task, finished, selected bool) []rowMark {
	if !ui.TagDotVisible(row.TagColor) {
		return nil
	}
	// A highlighted row keeps the hue, as a reverse color block in the band.
	style, _ := ui.TagDotStyle(row.TagColor, finished)
	if selected {
		style, _ = ui.TagBlockStyle(row.TagColor)
		if r.inBand() {
			style = r.selectedStyle()
		}
	}
	return []rowMark{{gap: " ", glyph: ui.TagGlyph, style: r.muteFilteredOut(r.maybeCut(style))}}
}

func (r *TaskLineRenderer) priorityMark(task domain.Task, finished, selected bool) []rowMark {
	icon := ui.PriorityIcon(task.Priority)
	if icon == "" {
		return nil
	}
	style := ui.PriorityIconStyle(task.Priority, r.priorityColor)
	if finished {
		style = style.Faint(true)
	}
	style = r.muteFilteredOut(r.maybeCut(style))
	if selected {
		block, ok := ui.PriorityIconBlockStyle(task.Priority, r.priorityColor)
		if !ok || r.inBand() {
			block = r.selectedStyle()
		}
		style = r.maybeCut(block)
	}
	return []rowMark{{gap: " ", glyph: icon, style: style}}
}

// EditMarks are the priority and tag marks a title editor shows behind its text, unstyled by any band.
func (r *TaskLineRenderer) EditMarks(row domain.Task) string {
	return renderMarks(append(r.priorityMark(row, false, false), r.tagMark(row, false, false)...), lipgloss.NewStyle())
}

func (r *TaskLineRenderer) foldMarks(selected bool) []rowMark {
	if r.progress == "" {
		return nil
	}
	glyph := "▾ "
	if r.folded {
		glyph = "▸ "
	}
	return []rowMark{r.mark("  ", glyph+r.progress, ui.MutedStyle, selected)}
}

// trailingMarks are those a task and a note share, ¶ last so its preview can follow it.
func (r *TaskLineRenderer) trailingMarks(row domain.Task, filteredOut string, selected bool) []rowMark {
	var marks []rowMark
	if r.cut {
		marks = append(marks, r.mark(" ", strings.TrimSpace(ui.CutMark), ui.CutBadgeStyle, selected))
	}
	if badge := r.imageBadgeText(row); badge != "" {
		marks = append(marks, r.mark(" ", strings.TrimSpace(badge), r.maybeCut(ui.MutedStyle), selected))
	}
	if filteredOut != "" {
		marks = append(marks, r.mark(" ", filteredOut, ui.MutedStyle, selected))
	}
	if r.descriptionBadgeText(row.Description) != "" {
		marks = append(marks, r.mark(" ", descriptionMark, r.muteFilteredOut(r.maybeCut(ui.MutedStyle)), selected))
	}
	return marks
}

func (r *TaskLineRenderer) taskMarks(task domain.Task, finished, selected bool) []rowMark {
	filteredOut := ""
	if r.filteredOut {
		filteredOut = "(filtered out)"
	}
	marks := append(r.priorityMark(task, finished, selected), r.tagMark(task, finished, selected)...)
	marks = append(marks, r.foldMarks(selected)...)
	return append(marks, r.trailingMarks(task, filteredOut, selected)...)
}

func (r *TaskLineRenderer) noteMarks(note domain.Task, selected bool) []rowMark {
	marks := append(r.tagMark(note, false, selected), r.foldMarks(selected)...)
	return append(marks, r.trailingMarks(note, "", selected)...)
}

func renderMarks(marks []rowMark, gap lipgloss.Style) string {
	out := ""
	for _, m := range marks {
		if m.gap != "" {
			out += gap.Render(m.gap)
		}
		out += m.style.Render(m.glyph)
	}
	return out
}

type rowLine struct {
	text  string
	marks []rowMark
}

// layoutRow wraps text and hangs marks behind it, the last word going down with them rather than leaving them alone.
// The renderer and TitleRows both size from here, so their row counts agree.
func (r *TaskLineRenderer) layoutRow(text, description string, marks []rowMark) []rowLine {
	wrapped := []string{text}
	available := 0
	if r.width > 0 {
		available = safeWidth(r.width, r.textColumn())
		wrapped = ui.WrapClamped(text, available, r.maxTitleRows(text), ui.FirstMatchIndex(text, r.searchQuery))
	}
	chip := r.descriptionChipText(text, description)
	chipWidth := 0
	if chip != "" {
		chipWidth = 1 + ansi.StringWidth(chip)
	}
	total := chipWidth
	for _, m := range marks {
		total += m.width()
	}
	if available > 0 && total > 0 {
		last := wrapped[len(wrapped)-1]
		if ansi.StringWidth(last)+total > available {
			if i := strings.LastIndex(strings.TrimRight(last, " "), " "); i > 0 && strings.TrimSpace(last[:i]) != "" {
				wrapped[len(wrapped)-1] = strings.TrimRight(last[:i], " ")
				wrapped = append(wrapped, last[i+1:])
			}
		}
	}
	lines := make([]rowLine, len(wrapped))
	for i, l := range wrapped {
		lines[i] = rowLine{text: l}
	}
	used := ansi.StringWidth(wrapped[len(wrapped)-1])
	for _, m := range marks {
		if available > 0 && used > 0 && used+m.width() > available {
			lines = append(lines, rowLine{})
			m.gap, used = "", 0
		}
		lines[len(lines)-1].marks = append(lines[len(lines)-1].marks, m)
		used += m.width()
	}
	if available > 0 && used > 0 && used+chipWidth > available {
		lines = append(lines, rowLine{})
	}
	return lines
}

// renderRow draws text behind first, its further rows behind rest, the marks after the last word.
func (r *TaskLineRenderer) renderRow(text, description string, marks []rowMark, style lipgloss.Style, first, rest string, selected bool) string {
	lines := r.layoutRow(text, description, marks)
	gapStyle := lipgloss.NewStyle()
	if selected {
		gapStyle = r.selectedStyle()
	}
	out := make([]string, len(lines))
	for i, line := range lines {
		rendered := rest
		if i == 0 {
			rendered = first
		}
		if line.text != "" {
			rendered += r.highlightLine(line.text, style)
		}
		if i < len(lines)-1 {
			out[i] = rendered + renderMarks(line.marks, gapStyle)
			continue
		}
		chip := r.descriptionChipText(text, description)
		shown := line.marks
		preview := ""
		if n := len(shown); n > 0 && shown[n-1].glyph == descriptionMark {
			before := ansi.StringWidth(rendered + renderMarks(shown[:n-1], gapStyle))
			if preview = r.descriptionPreview(description, before, chip, gapStyle, selected); preview != "" {
				if shown[n-1].gap != "" {
					shown[n-1].gap = "  "
				}
			}
		}
		out[i] = r.withChip(rendered+renderMarks(shown, gapStyle)+preview, chip, gapStyle)
	}
	if selected && r.width > 0 {
		sel := r.selectedStyle()
		for i, l := range out {
			out[i] = ui.PadToStyle(l, r.width, sel)
		}
	}
	return strings.Join(out, "\n")
}

// descriptionPreview is the first line of the description behind ¶, "" when too few columns are left of before.
func (r *TaskLineRenderer) descriptionPreview(description string, before int, chip string, gap lipgloss.Style, selected bool) string {
	if r.width <= 0 {
		return ""
	}
	room := r.width - before - ansi.StringWidth("  "+descriptionMark+" ")
	if chip != "" {
		room -= ansi.StringWidth(chip) + 1
	}
	if room < descriptionPreviewMin {
		return ""
	}
	text, flags := firstDescriptionText(description)
	if text == "" {
		return ""
	}
	text, flags = truncateEllipsis(text, flags, room)
	if selected {
		return gap.Render(" ") + r.highlightLine(text, r.selectedStyle())
	}
	return " " + r.renderMd(text, flags, r.maybeCut(ui.MutedStyle))
}

// withChip pushes chip flush right of line, or drops it when there is no room.
func (r *TaskLineRenderer) withChip(line, chip string, gapStyle lipgloss.Style) string {
	if chip == "" {
		return line
	}
	gap := 1
	if r.width > 0 {
		gap = r.width - ansi.StringWidth(line) - ansi.StringWidth(chip)
	}
	if gap < 1 {
		return line
	}
	if _, plain := gapStyle.GetForeground().(lipgloss.NoColor); plain && !gapStyle.GetReverse() {
		return line + strings.Repeat(" ", gap) + r.maybeCut(ui.MutedStyle).Render(chip)
	}
	return line + gapStyle.Render(strings.Repeat(" ", gap)+chip)
}

func (r *TaskLineRenderer) maxTitleRows(title string) int {
	return MaxRows(r.titleRows, title)
}

// TitleRows must match the rows Render draws.
func (r *TaskLineRenderer) TitleRows(task domain.Task) int {
	return len(r.layoutRow(task.Title, task.Description, r.taskMarks(task, false, false)))
}

// NoteRows must match the rows RenderNote draws.
func (r *TaskLineRenderer) NoteRows(note domain.Task) int {
	return len(r.layoutRow(note.Title, note.Description, r.noteMarks(note, false)))
}

// RenderNote draws a note's text behind first, which ends at the text column, and its further rows behind rest.
func (r *TaskLineRenderer) RenderNote(note domain.Task, style lipgloss.Style, first, rest string, selected bool) string {
	return r.renderRow(note.Title, note.Description, r.noteMarks(note, selected), style, first, rest, selected)
}

const descriptionBar = "▎ "

const descriptionMark = "¶"

// descriptionPreviewMin is the columns a description preview needs to be worth showing.
const descriptionPreviewMin = 10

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
	indentStr := r.guided(r.rest, indent, selected)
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

func safeWidth(totalWidth, overhead int) int {
	available := totalWidth - overhead
	if available < 1 {
		return 1
	}
	return available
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
	cut = strings.TrimRight(cut, " ")
	cutFlags = cutFlags[:min(len(cutFlags), utf8.RuneCountInString(cut))]
	return cut + ui.Ellipsis, append(append([]mdFlag{}, cutFlags...), 0)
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

func (r *TaskLineRenderer) descriptionBadgeText(description string) string {
	if description == "" || r.descriptionExpanded {
		return ""
	}
	return " " + descriptionMark
}
