package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
)

func TestAPinKeepsTheStampAndAnEditRestampsIt(t *testing.T) {
	s := NewStore(t.TempDir())
	p, err := s.CreateProject("Ferry")
	require.NoError(t, err)
	raw, err := s.LoadProjectByID(p.ID)
	require.NoError(t, err)
	raw.UpdatedAt = "2026-01-02T03:04:05Z"
	data, err := domain.FileBytes(raw)
	require.NoError(t, err)
	require.NoError(t, s.saveBytes(p.ID, data, nil))

	_, err = s.WithProjectLocked(p.ID, func(p *domain.Project) error {
		p.Pinned = true
		return nil
	})
	require.NoError(t, err)
	got, err := s.LoadProjectByID(p.ID)
	require.NoError(t, err)
	assert.True(t, got.Pinned)
	assert.Equal(t, "2026-01-02T03:04:05Z", got.UpdatedAt)

	_, err = s.WithProjectLocked(p.ID, func(p *domain.Project) error {
		p.Pinned = false
		p.Name = "Ferry boat"
		return nil
	})
	require.NoError(t, err)
	got, err = s.LoadProjectByID(p.ID)
	require.NoError(t, err)
	assert.False(t, got.Pinned)
	assert.NotEqual(t, "2026-01-02T03:04:05Z", got.UpdatedAt)
}
