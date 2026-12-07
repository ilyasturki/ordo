package app

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
)

func TestGsSwapsTheTitleAndTheDescriptionAsOneUndoStep(t *testing.T) {
	p := sampleProject()
	p.Categories[0].Tasks[1].Description = "Call the ferry office\n\nAsk about the winter timetable"
	m := newTestModel(t, p)
	require.True(t, m.selectRow("t2"))
	depth := m.ui.History.UndoDepth()

	m, _ = pressKeys(m, "g", "s")

	task := m.project.Categories[0].Tasks[1]
	assert.Equal(t, "Call the ferry office", task.Title)
	assert.Equal(t, "Beta\n\nAsk about the winter timetable", task.Description)
	assert.Equal(t, "Swapped the title and the description", m.ui.Screen.StatusMsg)
	assert.Equal(t, depth+1, m.ui.History.UndoDepth())
	assert.Equal(t, "task:t2", cursorItem(t, m))

	m, _ = pressKeys(m, "u")
	task = m.project.Categories[0].Tasks[1]
	assert.Equal(t, "Beta", task.Title)
	assert.Equal(t, "Call the ferry office\n\nAsk about the winter timetable", task.Description)
}

func TestGsRefusesAnEmptyDescription(t *testing.T) {
	m := newTestModel(t, sampleProject())
	require.True(t, m.selectRow("t1"))
	depth := m.ui.History.UndoDepth()

	m, _ = pressKeys(m, "g", "s")

	assert.Equal(t, "Alpha", m.project.Categories[0].Tasks[0].Title)
	assert.Equal(t, "No description to swap with the title", m.ui.Screen.StatusMsg)
	assert.Equal(t, depth, m.ui.History.UndoDepth())
}

func TestGsOnASeparatorOrAHeaderSaysWhy(t *testing.T) {
	p := sampleProject()
	p.Categories[0].Tasks = append(p.Categories[0].Tasks, domain.Task{ID: "s1", Title: "later", Kind: domain.KindSeparator})
	m := newTestModel(t, p)
	require.True(t, m.selectRow("s1"))
	m, _ = pressKeys(m, "g", "s")
	assert.Equal(t, "A separator has no description", m.ui.Screen.StatusMsg)

	m, _ = pressKeys(m, "g", "g")
	m, _ = pressKeys(m, "g", "s")
	assert.Equal(t, "gs swaps a task's title and its description", m.ui.Screen.StatusMsg)
}
