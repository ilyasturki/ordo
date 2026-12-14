package app

import "github.com/ilyasturki/ordo/internal/app/selection"

// taskIdxOf is the index of the position's row under its former category.
func (m *model) taskIdxOf(pos selection.Position) int {
	_, ti := coords(m.project, pos)
	return ti
}
