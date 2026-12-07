package app

import (
	"fmt"

	"github.com/ilyasturki/ordo/internal/domain"
)

const nestIndent = 2

func taskIndent(cat domain.Category, ti int) int {
	return nestIndent * domain.Depth(cat.Tasks, ti)
}

func taskProgress(cat domain.Category, ti int, fold *FoldState) string {
	done, total := cat.ChildProgress(ti)
	if total == 0 {
		return ""
	}
	badge := fmt.Sprintf("%d/%d", done, total)
	if fold != nil && fold.IsFolded(cat.Tasks[ti].ID) {
		badge = foldedMark + " " + badge
	}
	return badge
}

const foldedMark = "▸"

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
	return taskIndent(cat, taskIdx)
}
