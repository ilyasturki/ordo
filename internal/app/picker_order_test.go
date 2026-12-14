package app

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/data"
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
	got := orderSummaries(summaries(
		projectUpdated("Alpha", "2026-01-01T00:00:00Z"),
		projectUpdated("Beta", "2026-03-01T00:00:00Z"),
		pinned(projectUpdated("Cedar", "2026-02-01T00:00:00Z")),
		projectUpdated("beta2", "2026-03-01T00:00:00Z"),
	))
	assert.Equal(t, []string{"Cedar", "Beta", "beta2", "Alpha"}, pickerNames(got))
}

func TestOrderProjectsLeavesItsInputAlone(t *testing.T) {
	in := summaries(projectUpdated("Beta", "2026-01-01T00:00:00Z"), projectUpdated("Alpha", "2026-02-01T00:00:00Z"))
	orderSummaries(in)
	assert.Equal(t, []string{"Beta", "Alpha"}, pickerNames(in))
}

func TestPickerRanksTheOpenProjectByEditsStillWaitingToSave(t *testing.T) {
	m, _, alpha, beta := newPickerTestModel(t, "")
	m.rebuildPositions()
	older := []data.ProjectSummary{
		{ID: alpha.ID, Name: "Alpha", UpdatedAt: "2020-01-01T00:00:00Z"},
		{ID: beta.ID, Name: "Beta", UpdatedAt: "2020-01-02T00:00:00Z"},
	}
	assert.Equal(t, older, m.withOpenEdits(older), "nothing waits to save")

	gone(t, m, alpha)
	m.selectItem(selection.FocusTask, tasksIn(alpha, 1)[0].ID)
	hit(m, "ctrl+a")
	got := orderSummaries(m.withOpenEdits(older))
	assert.Equal(t, []string{alpha.ID, beta.ID}, []string{got[0].ID, got[1].ID}, "the edit puts the open project first")
	assert.Equal(t, "2020-01-01T00:00:00Z", older[0].UpdatedAt, "the caller's list is left as it was")
}
