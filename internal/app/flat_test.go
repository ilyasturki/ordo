package app

import (
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
)

// rowAt is the place in p.Tasks of the ti-th row under the ci-th former category, or of its note when ti < 0.
func rowAt(p domain.Project, ci, ti int) int {
	c := p.CategoryAt(ci)
	if ti < 0 {
		return c.Index
	}
	return c.Index + 1 + ti
}

// posAt is the cursor position of that row, as the list keeps it.
func posAt(p domain.Project, kind selection.FocusKind, ci, ti int) selection.Position {
	row := rowAt(p, ci, ti)
	return selection.Position{Kind: kind, Row: row, ID: p.Tasks[row].ID}
}

// coords is the (category, row) place of a position, the way the tests wrote it before the cursor went flat.
func coords(p domain.Project, pos selection.Position) (ci, ti int) {
	if pos.Row < 0 {
		return -1, -1
	}
	root := domain.RootIndex(p.Tasks, pos.Row)
	for i, c := range p.Categories() {
		if c.Index == root {
			return i, pos.Row - root - 1
		}
	}
	return -1, -1
}
