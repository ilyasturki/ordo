package app

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ilyasturki/ordo/internal/domain"
)

func projectUpdated(name, updated string) domain.Project {
	return domain.Project{ID: name, Name: name, UpdatedAt: updated}
}

func TestRankProjectsPutsPinnedFirstThenTheLastChangeThenTheName(t *testing.T) {
	pinned := func(p domain.Project) domain.Project { p.Pinned = true; return p }
	got := RankProjects([]domain.Project{
		projectUpdated("old", "2026-01-01T00:00:00Z"),
		pinned(projectUpdated("pinned-old", "2026-01-02T00:00:00Z")),
		projectUpdated("new", "2026-03-01T00:00:00Z"),
		pinned(projectUpdated("pinned-new", "2026-02-01T00:00:00Z")),
		projectUpdated("Beta", "2026-02-01T00:00:00Z"),
		projectUpdated("alpha", "2026-02-01T00:00:00Z"),
	})
	var names []string
	for _, p := range got {
		names = append(names, p.Name)
	}
	assert.Equal(t, []string{"pinned-new", "pinned-old", "new", "alpha", "Beta", "old"}, names)
}

func TestOrderProjectsRanksByPinThenLastChangeThenName(t *testing.T) {
	pinned := func(p domain.Project) domain.Project { p.Pinned = true; return p }
	got := orderProjects([]domain.Project{
		projectUpdated("Alpha", "2026-01-01T00:00:00Z"),
		projectUpdated("Beta", "2026-03-01T00:00:00Z"),
		pinned(projectUpdated("Cedar", "2026-02-01T00:00:00Z")),
		projectUpdated("beta2", "2026-03-01T00:00:00Z"),
	})
	assert.Equal(t, []string{"Cedar", "Beta", "beta2", "Alpha"}, pickerNames(got))
}

func TestOrderProjectsLeavesItsInputAlone(t *testing.T) {
	in := []domain.Project{projectUpdated("Beta", "2026-01-01T00:00:00Z"), projectUpdated("Alpha", "2026-02-01T00:00:00Z")}
	orderProjects(in)
	assert.Equal(t, []string{"Beta", "Alpha"}, pickerNames(in))
}
