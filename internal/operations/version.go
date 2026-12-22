package operations

import (
	"errors"
	"slices"

	"github.com/ilyasturki/ordo/internal/domain"
)

// nextVersion adds the category of the next minor version of categoryID's name, on the newest
// side of the categories that hold a version.
func nextVersion(p *domain.Project, op Op) (Outcome, error) {
	ci, err := p.FindCategoryByID(op.Cat)
	if err != nil {
		return Outcome{}, err
	}
	all := p.Categories()
	name := all[ci].Name
	cats := slices.DeleteFunc(slices.Clone(all), func(c domain.Category) bool { return c.Loose })
	for range 1000 {
		next, err := domain.NextMinorVersion(name)
		if err != nil {
			if errors.Is(err, domain.ErrNoVersion) {
				return Outcome{}, refuse("No version in this name")
			}
			return Outcome{}, err
		}
		name = next
		if !versionTaken(cats, name) {
			break
		}
	}
	return addCategory(p, Op{New: op.New, Title: name, Before: newestVersionPlace(all)})
}

func versionTaken(cats []domain.Category, name string) bool {
	want, _ := domain.VersionNumbers(name)
	return slices.ContainsFunc(cats, func(c domain.Category) bool {
		v, ok := domain.VersionNumbers(c.Name)
		return ok && v == want
	})
}
