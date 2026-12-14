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

func taskIndent(cat domain.Category, ti int, statusDisplay string) int {
	return rowLead + levelWidth(statusDisplay)*domain.Depth(cat.Tasks, ti)
}

const (
	foldedMark = "▶"
	openMark   = "▼"
)

// foldMark is the glyph of a row that holds rows: open or folded, "" for any other.
func foldMark(cat domain.Category, ti int, fold *FoldState) string {
	if !domain.HasChildren(cat.Tasks, ti) {
		return ""
	}
	if fold != nil && fold.IsFolded(cat.Tasks[ti].ID) {
		return foldedMark
	}
	return openMark
}

// childCount is what a parent shows of the rows under it: done/total of its
// tasks, or how many rows when it holds none.
func childCount(cat domain.Category, ti int) string {
	if !domain.HasChildren(cat.Tasks, ti) {
		return ""
	}
	if done, total := cat.ChildProgress(ti); total > 0 {
		return fmt.Sprintf("%d/%d", done, total)
	}
	return fmt.Sprintf("%d", domain.DescendantCount(cat.Tasks, ti))
}

// rowGuide is the plain text drawn left of a row: lead on its first line, rest
// on every line below it (a wrapped title, its description).
type rowGuide struct {
	lead string
	rest string
}

// treeGuides draws the guides of the rows positions shows, keyed by position
// index, so a row the filter or a fold hides never leaves a dangling branch.
func treeGuides(categories []domain.Category, positions []selection.Position, statusDisplay string, fold *FoldState) map[int]rowGuide {
	guides := make(map[int]rowGuide)
	for start := 0; start < len(positions); {
		ci := positions[start].CategoryIndex
		end := start + 1
		for end < len(positions) && positions[end].CategoryIndex == ci && positions[end].Kind != selection.FocusCategory {
			end++
		}
		if ci >= 0 && ci < len(categories) {
			categoryGuides(categories[ci], positions, start, end, statusDisplay, fold, guides)
		}
		start = end
	}
	return guides
}

func categoryGuides(cat domain.Category, positions []selection.Position, from, to int, statusDisplay string, fold *FoldState, guides map[int]rowGuide) {
	var rows []int // position indexes of the rows shown, in order
	for i := from; i < to; i++ {
		if k := positions[i].Kind; k == selection.FocusTask || k == selection.FocusSeparator {
			rows = append(rows, i)
		}
	}
	if len(rows) == 0 {
		return
	}
	depths := domain.Depths(cat.Tasks)
	depth := func(r int) int { return depths[positions[rows[r]].TaskIndex] }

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
		// A parent task's fold glyph replaces the blank before its checkbox, or the dash of its own branch.
		mark := ""
		if positions[at].Kind == selection.FocusTask && cat.Tasks[positions[at].TaskIndex].IsTask() {
			mark = foldMark(cat, positions[at].TaskIndex, fold)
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

func headerOf(p *domain.Project, ci int, fold *FoldState, cut, showCounts bool) categoryHeader {
	cat := p.Categories[ci]
	h := categoryHeader{
		name:   cat.Name,
		status: cat.AggregateStatus(),
		folded: fold != nil && fold.IsFolded(cat.ID),
		cut:    cut,
		pinned: cat.Pinned,
	}
	counts := cat.StatusCounts()
	if showCounts && counts.Total() > 0 {
		h.progress = fmt.Sprintf("%d/%d", counts.Completed+counts.Cancelled, counts.Total())
	}
	return h
}

func (m model) rowIndent(catIdx, taskIdx int) int {
	if catIdx < 0 || catIdx >= len(m.project.Categories) {
		return 0
	}
	cat := m.project.Categories[catIdx]
	if taskIdx < 0 || taskIdx >= len(cat.Tasks) {
		return 0
	}
	return taskIndent(cat, taskIdx, m.deps.CfgManager.Get().StatusDisplay)
}
