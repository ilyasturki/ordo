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
	return addCategory(p, Op{New: op.New, Title: name, Before: newestSide(cats)})
}

func versionTaken(cats []domain.Category, name string) bool {
	want, _ := domain.VersionNumbers(name)
	return slices.ContainsFunc(cats, func(c domain.Category) bool {
		v, ok := domain.VersionNumbers(c.Name)
		return ok && v == want
	})
}

// newestSide is the category a new version lands above, empty for last.
func newestSide(cats []domain.Category) string {
	first, last := -1, -1
	for i, c := range cats {
		if domain.HasVersion(c.Name) {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 {
		return ""
	}
	a, _ := domain.VersionNumbers(cats[first].Name)
	b, _ := domain.VersionNumbers(cats[last].Name)
	if a == b || compareVersions(a, b) > 0 {
		return cats[first].ID
	}
	return nextCategory(cats, last)
}

func compareVersions(a, b [3]int) int {
	for i := range a {
		if a[i] != b[i] {
			return a[i] - b[i]
		}
	}
	return 0
}
