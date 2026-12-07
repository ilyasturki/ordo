package app

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
)

// foldedBelow puts the cursor on t3, Cat A's last task, above the folded Cat B.
func foldedBelow(t *testing.T) (*model, *stubStateManager) {
	t.Helper()
	m := newTestModel(t, sampleProject())
	stub := withStubStateManager(m)
	m.ui.Fold.Toggle("c2")
	m.saveFoldState()
	m.rebuildPositions()
	require.True(t, m.selectTaskIdx(0, 2))
	return m, stub
}

func TestJIntoAFoldedCategoryUnfoldsItAndMovesIn(t *testing.T) {
	m, stub := foldedBelow(t)
	m = pressAll(m, "J")
	assert.Equal(t, []string{"t3", "t4", "t5"}, taskIDs(m.project.Categories[1]))
	assert.False(t, m.ui.Fold.IsFolded("c2"))
	assert.Empty(t, stub.folded["p1"], "the unfold is saved")
	assert.Equal(t, "t3", m.selectedRow().ID)
}

func TestKRightAfterTakesItBackAndRefolds(t *testing.T) {
	m, stub := foldedBelow(t)
	m = pressAll(m, "J", "K")
	assert.Equal(t, []string{"t1", "t2", "t3"}, taskIDs(m.project.Categories[0]))
	assert.True(t, m.ui.Fold.IsFolded("c2"))
	assert.Equal(t, []string{"c2"}, stub.folded["p1"])
}

func TestAnyOtherKeyKeepsTheCategoryOpen(t *testing.T) {
	for _, key := range []string{"j", "J", "x"} {
		t.Run(key, func(t *testing.T) {
			m, stub := foldedBelow(t)
			m = pressAll(m, "J", key)
			if key == "j" {
				m = pressAll(m, "k")
			}
			m = pressAll(m, "K")
			assert.False(t, m.ui.Fold.IsFolded("c2"))
			assert.Empty(t, stub.folded["p1"])
		})
	}
}

func TestOneUndoTakesBackTheMoveAndTheUnfold(t *testing.T) {
	m, stub := foldedBelow(t)
	m = pressAll(m, "J", "u")
	assert.Equal(t, []string{"t1", "t2", "t3"}, taskIDs(m.project.Categories[0]))
	assert.True(t, m.ui.Fold.IsFolded("c2"))
	assert.Equal(t, []string{"c2"}, stub.folded["p1"])

	m.redo()
	assert.Equal(t, []string{"t3", "t4", "t5"}, taskIDs(m.project.Categories[1]))
	assert.False(t, m.ui.Fold.IsFolded("c2"))
}

func TestUndoingTheRefoldOpensTheCategoryAgain(t *testing.T) {
	m, _ := foldedBelow(t)
	m = pressAll(m, "J", "K", "u")
	assert.Equal(t, []string{"t3", "t4", "t5"}, taskIDs(m.project.Categories[1]))
	assert.False(t, m.ui.Fold.IsFolded("c2"))
	assert.Equal(t, "t3", m.selectedRow().ID)
	m = pressAll(m, "u")
	assert.Equal(t, []string{"t1", "t2", "t3"}, taskIDs(m.project.Categories[0]))
	assert.True(t, m.ui.Fold.IsFolded("c2"))
}

func TestKIntoAFoldedCategoryAbove(t *testing.T) {
	m := newTestModel(t, sampleProject())
	withStubStateManager(m)
	m.ui.Fold.Toggle("c1")
	m.rebuildPositions()
	require.True(t, m.selectTaskIdx(1, 0))
	m = pressAll(m, "K")
	assert.Equal(t, []string{"t1", "t2", "t3", "t4"}, taskIDs(m.project.Categories[0]))
	assert.False(t, m.ui.Fold.IsFolded("c1"))
	m = pressAll(m, "J")
	assert.Equal(t, []string{"t4", "t5"}, taskIDs(m.project.Categories[1]))
	assert.True(t, m.ui.Fold.IsFolded("c1"))
}

func TestMovingUpIntoAFoldedParentOpensItAndItsLastSubCategory(t *testing.T) {
	p := domain.Project{ID: "p1", Categories: []domain.Category{
		{ID: "top", Name: "Top", Tasks: []domain.Task{{ID: "a", Title: "a", Status: domain.StatusTodo}}},
		{ID: "sub", Name: "Sub", ParentID: "top", Tasks: []domain.Task{{ID: "b", Title: "b", Status: domain.StatusTodo}}},
		{ID: "next", Name: "Next", Tasks: []domain.Task{{ID: "c", Title: "c", Status: domain.StatusTodo}}},
	}}
	m := newTestModel(t, p)
	withStubStateManager(m)
	m.ui.Fold.Toggle("top")
	m.ui.Fold.Toggle("sub")
	m.rebuildPositions()
	require.True(t, m.selectTaskIdx(2, 0))
	m = pressAll(m, "K")
	assert.Equal(t, []string{"b", "c"}, taskIDs(m.project.Categories[1]))
	assert.False(t, m.ui.Fold.IsFolded("top"))
	assert.False(t, m.ui.Fold.IsFolded("sub"))
	m = pressAll(m, "J")
	assert.True(t, m.ui.Fold.IsFolded("top"))
	assert.True(t, m.ui.Fold.IsFolded("sub"))
}

func TestAVisualSelectionMovesIntoAFoldedCategoryAndBack(t *testing.T) {
	m, _ := foldedBelow(t)
	require.True(t, m.selectTaskIdx(0, 1))
	m = pressAll(m, "v", "j", "J")
	assert.Equal(t, []string{"t2", "t3", "t4", "t5"}, taskIDs(m.project.Categories[1]))
	assert.False(t, m.ui.Fold.IsFolded("c2"))
	m = pressAll(m, "K")
	assert.Equal(t, []string{"t1", "t2", "t3"}, taskIDs(m.project.Categories[0]))
	assert.True(t, m.ui.Fold.IsFolded("c2"))
	m = pressAll(m, "esc", "u")
	assert.Equal(t, []string{"t2", "t3", "t4", "t5"}, taskIDs(m.project.Categories[1]))
	assert.False(t, m.ui.Fold.IsFolded("c2"))
}

func TestAMoveTheFilterRefusesLeavesTheFold(t *testing.T) {
	m, _ := foldedBelow(t)
	m.ui.Filter.categories = map[string]bool{"c1": true}
	m.rebuildPositions()
	require.True(t, m.selectTaskIdx(0, 2))
	m = pressAll(m, "J")
	assert.Contains(t, m.ui.Screen.StatusMsg, "filter")
	assert.True(t, m.ui.Fold.IsFolded("c2"))
}
