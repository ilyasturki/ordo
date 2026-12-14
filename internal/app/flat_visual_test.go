package app

import (
	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/domain"
)

func coordCat(p domain.Project, pos selection.Position) int {
	ci, _ := coords(p, pos)
	return ci
}

func coordTask(p domain.Project, pos selection.Position) int {
	_, ti := coords(p, pos)
	return ti
}
