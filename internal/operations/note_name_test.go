package operations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

func twoNotes() *domain.Project {
	return &domain.Project{ID: "p", Name: "P", Tasks: []domain.Task{
		{ID: "work", Title: "Work", Kind: domain.KindNote},
		{ID: "a", ParentID: "work", Title: "a", Status: domain.StatusTodo, Description: "Work\nmore"},
		{ID: "home", Title: "Home", Kind: domain.KindNote, Description: "Work\nrest"},
		{ID: "rule", Kind: domain.KindSeparator},
	}}
}

func TestATopLevelNoteKeepsItsNameToItself(t *testing.T) {
	for _, op := range []operations.Op{
		{Action: "note.add", New: "n", Title: " work "},
		{Action: "note.add", New: "n", IDs: []string{"home"}, Title: "Work"},
		{Action: "task.title", IDs: []string{"home"}, Title: "WORK", Base: "Home"},
		{Action: "task.text", IDs: []string{"home"}, Title: "Work", Text: "Home\nrest", Base: "Work\nrest"},
		{Action: "task.swap", IDs: []string{"home"}},
	} {
		p := twoNotes()
		_, err := operations.Apply(p, op)
		if op.Action == "task.swap" {
			_, _, err = operations.Perform(p, op)
		}
		assert.ErrorIs(t, err, domain.ErrDuplicateCategoryName, "%+v", op)
		assert.Equal(t, twoNotes(), p, "%+v", op)
	}
}

func TestANoteBelowANoteMayShareItsName(t *testing.T) {
	p := twoNotes()
	for _, op := range []operations.Op{
		{Action: "note.add", New: "n", Cat: "home", Title: "Work"},
		{Action: "task.title", IDs: []string{"work"}, Title: "work", Base: "Work"},
	} {
		_, err := operations.Apply(p, op)
		require.NoError(t, err, "%+v", op)
	}
}

func TestANoteWhoseParentIsGoneStillLands(t *testing.T) {
	p := twoNotes()
	op := operations.Op{Action: "note.add", New: "n", Parent: "gone", Title: "Work"}

	_, err := operations.Apply(p, op)

	require.NoError(t, err)
	i, err := operations.RowIndex(p, "n")
	require.NoError(t, err)
	assert.Equal(t, "Work (2)", p.Tasks[i].Title)
	_, err = operations.Apply(p, op)
	assert.ErrorIs(t, err, operations.ErrNoChange)
}

func TestNamingAnUnnamedTopRowUndoes(t *testing.T) {
	p := twoNotes()
	before := operations.Clone(*p)
	op := operations.Op{Action: "category.rename", Cat: "rule", Title: "Later"}
	_, err := operations.Apply(p, op)
	require.NoError(t, err)

	for _, back := range operations.Undo(before, operations.Clone(*p), op) {
		_, err = operations.Apply(p, back)
		require.NoError(t, err)
	}

	assert.Empty(t, p.Tasks[3].Title)
}

func TestUndoingADeletedNoteBringsBackItsDetailsAndTag(t *testing.T) {
	p := twoNotes()
	p.Tasks[2].TagColor = domain.TagBlue
	before := operations.Clone(*p)
	op := operations.Op{Action: "category.delete", Cat: "home"}
	_, err := operations.Apply(p, op)
	require.NoError(t, err)

	for _, back := range operations.Undo(before, operations.Clone(*p), op) {
		_, err = operations.Apply(p, back)
		require.NoError(t, err)
	}

	i, err := operations.RowIndex(p, "home")
	require.NoError(t, err)
	assert.Equal(t, "Work\nrest", p.Tasks[i].Description)
	assert.Equal(t, domain.TagBlue, p.Tasks[i].TagColor)
}
