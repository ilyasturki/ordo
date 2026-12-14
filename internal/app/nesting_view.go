package app

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/ilyasturki/ordo/internal/app/components"
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

// rowLead puts a category's rows under its name, past the fold glyph.
const rowLead = categoryFoldWidth

func statusSlot(statusDisplay string) int {
	return ansi.StringWidth("[" + statusLabel("", statusDisplay) + "]")
}

// levelWidth puts a child's guide under its parent's status glyph, then "├─ ".
func levelWidth(statusDisplay string) int {
	return statusSlot(statusDisplay)/2 + 3
}

// rowDepth is how deep row i draws: a card's rows hang from its header, one level up from their tree depth.
func rowDepth(tasks []domain.Task, i int) int {
	return max(domain.Depth(tasks, i)-1, 0)
}

func taskIndent(tasks []domain.Task, i int, statusDisplay string) int {
	return rowLead + levelWidth(statusDisplay)*rowDepth(tasks, i)
}

const (
	foldedMark = "▶"
	openMark   = "▼"
)

// foldMark is the glyph of a row that holds rows: open or folded, "" for any other.
func foldMark(tasks []domain.Task, i int, fold *FoldState) string {
	if !domain.HasChildren(tasks, i) {
		return ""
	}
	if fold != nil && fold.IsFolded(tasks[i].ID) {
		return foldedMark
	}
	return openMark
}

// childCount is what a parent shows of the rows under it: done/total of its
// tasks, or how many rows when it holds none.
func childCount(tasks []domain.Task, i int) string {
	if !domain.HasChildren(tasks, i) {
		return ""
	}
	if done, total := domain.Progress(tasks, i); total > 0 {
		return fmt.Sprintf("%d/%d", done, total)
	}
	return fmt.Sprintf("%d", domain.DescendantCount(tasks, i))
}

// rowGuide is the plain text drawn left of a row: lead on its first line, rest
// on every line below it (a wrapped title, its description).
type rowGuide struct {
	lead string
	rest string
}

// treeGuides draws the guides of the rows positions shows, keyed by position
// index, so a row the filter or a fold hides never leaves a dangling branch.
func treeGuides(tasks []domain.Task, positions []selection.Position, statusDisplay string, fold *FoldState) map[int]rowGuide {
	guides := make(map[int]rowGuide)
	depths := domain.Depths(tasks)
	for start := 1; start < len(positions); {
		root := rootRow(tasks, positions[start])
		end := start + 1
		for end < len(positions) && rootRow(tasks, positions[end]) == root {
			end++
		}
		blockGuides(tasks, depths, positions, start, end, statusDisplay, fold, guides)
		start = end
	}
	return guides
}

// rootRow is the top-level row that holds the row pos is on, -1 on the project row.
func rootRow(tasks []domain.Task, pos selection.Position) int {
	if pos.Kind == selection.FocusProject || pos.Row < 0 || pos.Row >= len(tasks) {
		return -1
	}
	return domain.RootIndex(tasks, pos.Row)
}

func blockGuides(tasks []domain.Task, depths []int, positions []selection.Position, from, to int, statusDisplay string, fold *FoldState, guides map[int]rowGuide) {
	var rows []int // position indexes of the rows shown, in order
	for i := from; i < to; i++ {
		pos := positions[i]
		if (pos.Kind == selection.FocusTask || pos.Kind == selection.FocusSeparator) && !headed(tasks, pos.Row) {
			rows = append(rows, i)
		}
	}
	if len(rows) == 0 {
		return
	}
	depth := func(r int) int { return max(depths[positions[rows[r]].Row]-1, 0) }

	hasNext := make([]bool, len(rows))
	var seen []bool
	for r := len(rows) - 1; r >= 0; r-- {
		d := depth(r)
		for len(seen) <= d {
			seen = append(seen, false)
		}
		hasNext[r] = seen[d]
		seen[d] = true
		clear(seen[d+1:])
	}

	half := statusSlot(statusDisplay) / 2
	pad := strings.Repeat(" ", half)
	segment := func(glyph string) string { return pad + glyph }
	var open []bool
	for r, at := range rows {
		d := depth(r)
		open = open[:min(d, len(open))]
		for len(open) < d {
			open = append(open, false)
		}
		open = append(open, hasNext[r])
		mark := ""
		if positions[at].Kind == selection.FocusTask && tasks[positions[at].Row].IsTask() {
			mark = foldMark(tasks, positions[at].Row, fold)
		}
		var lead, rest strings.Builder
		if d == 0 && mark != "" {
			lead.WriteString(mark + strings.Repeat(" ", rowLead-1))
		} else {
			lead.WriteString(strings.Repeat(" ", rowLead))
		}
		rest.WriteString(strings.Repeat(" ", rowLead))
		for j := 1; j <= d; j++ {
			through := " "
			if open[j] {
				through = "│"
			}
			rest.WriteString(segment(through + "  "))
			if j < d {
				lead.WriteString(segment(through + "  "))
			} else {
				branch := "└"
				if hasNext[r] {
					branch = "├"
				}
				if mark == "" {
					mark = "─"
				}
				lead.WriteString(segment(branch + mark + " "))
			}
		}
		if r+1 < len(rows) && depth(r+1) == d+1 {
			rest.WriteString(segment("│"))
		}
		g := rowGuide{lead: lead.String(), rest: strings.TrimRight(rest.String(), " ")}
		guides[at] = g
		for i := at + 1; i < to && positions[i].Kind == selection.FocusDescription; i++ {
			guides[i] = g
		}
	}
}

// guideText lays a guide over the first width columns, the rest blank.
func guideText(guide string, width int) string { return components.GuideColumns(guide, width) }

// fainted dims a guide's glyphs and leaves its blanks plain.
func fainted(s string) string {
	glyphs := strings.TrimRight(s, " ")
	if glyphs == "" {
		return s
	}
	return ui.MutedStyle.Render(glyphs) + s[len(glyphs):]
}

type categoryHeader struct {
	name     string
	status   string
	progress string
	folded   bool
	cut      bool
	pinned   bool
	// filtered marks a category whose own filter narrows its rows.
	filtered bool
}

// headerOf is the header of the card b heads: a note shows what its tasks add up to, a task its own status.
func headerOf(b block, fold *FoldState, cut, showCounts bool) categoryHeader {
	h := categoryHeader{
		name:   b.head.Title,
		status: b.aggregateStatus(),
		folded: fold != nil && fold.IsFolded(b.head.ID),
		cut:    cut,
		pinned: b.head.Pinned,
	}
	if b.head.IsTask() {
		h.status = b.head.Status
	}
	counts := b.statusCounts()
	if showCounts && counts.Total() > 0 {
		h.progress = fmt.Sprintf("%d/%d", counts.Completed+counts.Cancelled, counts.Total())
	}
	return h
}

func (m model) rowIndent(row int) int {
	if row < 0 || row >= len(m.project.Tasks) {
		return 0
	}
	return taskIndent(m.project.Tasks, row, m.deps.CfgManager.Get().StatusDisplay)
}
