package operations_test

import (
	"testing"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func topLevel(p *domain.Project) []string {
	var ids []string
	for i := 0; i < len(p.Tasks); i = domain.BlockEnd(p.Tasks, i) {
		ids = append(ids, p.Tasks[i].ID)
	}
	return ids
}

func flatBoard() *domain.Project {
	return &domain.Project{Tasks: []domain.Task{
		{ID: "n1", Title: "One", Kind: domain.KindNote},
		{ID: "a", ParentID: "n1", Title: "a", Status: domain.StatusTodo},
		{ID: "n2", Title: "Two", Kind: domain.KindNote},
		{ID: "t1", Title: "loose", Status: domain.StatusTodo},
		{ID: "t2", Title: "other", Status: domain.StatusTodo},
	}}
}

func TestRowPinPinsTopLevelRowsToTheFrontAndUndoPutsThemBack(t *testing.T) {
	p := flatBoard()
	before := operations.Clone(*p)
	_, wire, err := operations.Perform(p, operations.Op{Action: "row.pin", IDs: []string{"t2", "n2"}, Value: "true"})
	require.NoError(t, err)
	assert.Equal(t, []string{"n2", "t2", "n1", "t1"}, topLevel(p))
	assert.True(t, p.Tasks[0].Pinned)

	for _, op := range operations.Undo(before, *p, wire) {
		_, err := operations.Apply(p, op)
		require.NoError(t, err)
	}
	assert.Equal(t, []string{"n1", "n2", "t1", "t2"}, topLevel(p))
	for _, task := range p.Tasks {
		assert.False(t, task.Pinned, task.ID)
	}
}

func TestRowPinRefusesANestedRow(t *testing.T) {
	_, err := operations.Apply(flatBoard(), operations.Op{Action: "row.pin", IDs: []string{"a"}, Value: "true"})
	assert.Equal(t, operations.Refused, operations.VerdictOf(err))
}

func TestTopLevelRowsMoveUnderANoteAndBack(t *testing.T) {
	p := flatBoard()
	_, err := operations.Apply(p, operations.Op{Action: "task.place", IDs: []string{"t1"}, Parent: "n2"})
	require.NoError(t, err)
	assert.Equal(t, []string{"n1", "n2", "t2"}, topLevel(p))
	assert.Equal(t, "n2", p.Tasks[3].ParentID)

	_, err = operations.Apply(p, operations.Op{Action: "task.place", IDs: []string{"t1"}, Before: "n1"})
	require.NoError(t, err)
	assert.Equal(t, []string{"t1", "n1", "n2", "t2"}, topLevel(p))
	assert.Empty(t, p.Tasks[0].ParentID)
}

func TestANoteWithASeparatorMovesUnderAnotherNoteWithoutNestingTheSeparatorDeeper(t *testing.T) {
	p := flatBoard()
	p.Tasks = append(p.Tasks[:2], append([]domain.Task{{ID: "s", ParentID: "n1", Kind: domain.KindSeparator}}, p.Tasks[2:]...)...)
	before := operations.Clone(*p)
	_, err := operations.Apply(p, operations.Op{Action: "task.place", IDs: []string{"n1"}, Parent: "n2"})
	assert.Equal(t, operations.Refused, operations.VerdictOf(err))
	assert.Equal(t, before, *p)
}

func TestAddingWithNoParentMakesALooseTopLevelRow(t *testing.T) {
	p := flatBoard()
	_, err := operations.Apply(p, operations.Op{Action: "task.add", New: "t3", Title: "fresh"})
	require.NoError(t, err)
	assert.Equal(t, []string{"n1", "n2", "t1", "t2", "t3"}, topLevel(p))
	assert.Empty(t, p.Tasks[len(p.Tasks)-1].ParentID)
}

func TestReverseKeepsThePinnedRunFirst(t *testing.T) {
	p := flatBoard()
	p.Tasks[2].Pinned = true
	p = &domain.Project{Tasks: domain.SettlePinned(p.Tasks)}
	op := operations.ReverseOp(p)
	_, err := operations.Apply(p, op)
	require.NoError(t, err)
	assert.Equal(t, []string{"n2", "t2", "t1", "n1"}, topLevel(p))
}

func TestMoveToTheTopLevelNamesIt(t *testing.T) {
	p := flatBoard()
	out, err := operations.Apply(p, operations.Op{Action: "task.move", IDs: []string{"a"}})
	require.NoError(t, err)
	assert.Equal(t, "Moved to the top level", out.Msg)
	assert.Equal(t, []string{"n1", "n2", "t1", "t2", "a"}, topLevel(p))
}
