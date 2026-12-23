package data

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
)

func rename(t *testing.T, s *Store, id, name string) {
	t.Helper()
	s.Change = "renamed to " + name
	_, err := s.WithProjectLocked(id, func(p *domain.Project) error { p.Name = name; return nil })
	require.NoError(t, err)
}

func TestUndo_PutsBackTheBytesOfEachNamedWriteNewestFirst(t *testing.T) {
	s, _, p := twoStores(t)
	before, err := os.ReadFile(s.projectPath(p.ID))
	require.NoError(t, err)
	rename(t, s, p.ID, "one")
	rename(t, s, p.ID, "two")

	undone, err := s.Undo(p.ID)
	require.NoError(t, err)
	assert.Equal(t, "renamed to two", undone.What)
	assert.Equal(t, "one", undone.Project.Name)
	assert.Equal(t, 1, undone.Left)

	_, err = s.Undo(p.ID)
	require.NoError(t, err)
	after, err := os.ReadFile(s.projectPath(p.ID))
	require.NoError(t, err)
	assert.Equal(t, string(before), string(after))

	_, err = s.Undo(p.ID)
	assert.ErrorIs(t, err, ErrNothingToUndo)
}

func TestUndo_LeavesAWriteNobodyNamed(t *testing.T) {
	a, b, p := twoStores(t)
	rename(t, a, p.ID, "from the command line")
	_, err := b.WithProjectLocked(p.ID, func(p *domain.Project) error { p.Name = "from the app"; return nil })
	require.NoError(t, err)

	undone, err := a.Undo(p.ID)

	assert.ErrorIs(t, err, ErrChangedSince)
	assert.Equal(t, "renamed to from the command line", undone.What)
	kept, err := a.LoadProjectByID(p.ID)
	require.NoError(t, err)
	assert.Equal(t, "from the app", kept.Name)
}

func TestUndo_KeepsTheLastWritesOnly(t *testing.T) {
	s, _, p := twoStores(t)
	for i := range undoKept + 3 {
		rename(t, s, p.ID, fmt.Sprint(i))
	}
	assert.Len(t, s.undoStack(p.ID), undoKept)
}

func TestUndo_LeavesAFileReplacedBeforeItsRename(t *testing.T) {
	s, _, p := twoStores(t)
	rename(t, s, p.ID, "from the command line")
	syncthingSwaps(t, s, p.ID, func(p *domain.Project) { p.Name = "from another device" })

	_, err := s.Undo(p.ID)

	assert.ErrorIs(t, err, ErrChangedSince)
	kept, err := s.LoadProjectByID(p.ID)
	require.NoError(t, err)
	assert.Equal(t, "from another device", kept.Name)
	assert.Len(t, s.undoStack(p.ID), 1)
}
