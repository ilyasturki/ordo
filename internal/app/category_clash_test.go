package app

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
)

func addCategoryNamed(t *testing.T, m *model, name string) {
	t.Helper()
	m.ui.Selection.MoveTo(2) // a row of Cat A
	m.startAddingCategory()
	typeText(m, name)
	pressKey(m, tea.KeyEnter)
	require.Equal(t, "c2", m.ui.Edit.clash, "the taken name opens the chooser")
}

func TestClashChooserNamesTheNewOneWithAFreeNumber(t *testing.T) {
	m := newTestModel(t, sampleProject())
	addCategoryNamed(t, m, "cat b")

	pressKey(m, 't')

	assert.True(t, m.ui.Modes.IsNormal())
	assert.Equal(t, []string{"Cat A", "cat b (2)", "Cat B"}, categoryNamesOf(m))
	assert.Equal(t, "cat b (2)", m.project.Categories()[focusIndex(t, m)].Name)
	m.undo()
	assert.Equal(t, []string{"Cat A", "Cat B"}, categoryNamesOf(m))
}

func TestClashChooserEnterTakesTheHighlightedChoice(t *testing.T) {
	m := newTestModel(t, sampleProject())
	addCategoryNamed(t, m, "Cat B")
	pressKey(m, tea.KeyEnter)
	assert.Equal(t, []string{"Cat A", "Cat B (2)", "Cat B"}, categoryNamesOf(m))
}

func TestClashChooserRenamesTheOtherOne(t *testing.T) {
	m := newTestModel(t, sampleProject())
	addCategoryNamed(t, m, "Cat B")

	pressKey(m, 'o')

	assert.True(t, m.ui.Modes.IsNormal())
	assert.Equal(t, []string{"Cat A", "Cat B", "Cat B (2)"}, categoryNamesOf(m))
	assert.Equal(t, "c2", m.project.Categories()[2].ID)
	assert.Equal(t, "Cat B", m.project.Categories()[focusIndex(t, m)].Name)
	assert.Equal(t, `Renamed "Cat B" to "Cat B (2)"`, m.ui.Screen.StatusMsg)
	m.undo()
	assert.Equal(t, []string{"Cat A", "Cat B"}, categoryNamesOf(m), "one undo takes back both names")
}

func TestClashChooserOnARename(t *testing.T) {
	t.Run("this one", func(t *testing.T) {
		m := newTestModel(t, sampleProject())
		m.ui.Selection.MoveTo(1)
		m.startEditing()
		m.ui.Edit.input.SetValue("Cat B")
		pressKey(m, tea.KeyEnter)
		pressKey(m, 't')
		assert.Equal(t, []string{"Cat B (2)", "Cat B"}, categoryNamesOf(m))
		m.undo()
		assert.Equal(t, []string{"Cat A", "Cat B"}, categoryNamesOf(m))
	})
	t.Run("the other, past the name this one still holds", func(t *testing.T) {
		p := sampleProject()
		p.Tasks[p.Categories()[0].Index].Title = "Cat B (2)"
		m := newTestModel(t, p)
		m.ui.Selection.MoveTo(1)
		m.startEditing()
		m.ui.Edit.input.SetValue("Cat B")
		pressKey(m, tea.KeyEnter)
		pressKey(m, 'o')
		assert.Equal(t, []string{"Cat B", "Cat B (3)"}, categoryNamesOf(m))
		assert.Equal(t, "c2", m.project.Categories()[1].ID)
		m.undo()
		assert.Equal(t, []string{"Cat B (2)", "Cat B"}, categoryNamesOf(m))
	})
}

func TestClashChooserEscKeepsEditing(t *testing.T) {
	m := newTestModel(t, sampleProject())
	addCategoryNamed(t, m, "Cat B")
	pressKey(m, tea.KeyEscape)
	require.True(t, m.ui.Modes.IsEdit())
	assert.Empty(t, m.ui.Edit.clash)
	assert.Equal(t, "Cat B", m.ui.Edit.input.Value())
}

func focusIndex(t *testing.T, m *model) int {
	t.Helper()
	pos, ok := m.selectedPosition()
	require.True(t, ok)
	ci, _ := coords(m.project, pos)
	return ci
}

func TestClashChooserStepsANumber(t *testing.T) {
	for _, c := range []struct {
		key  rune
		want []string
	}{
		{'u', []string{"Sprint 5", "Sprint 4"}},
		{'d', []string{"Sprint 2", "Sprint 4"}},
	} {
		t.Run(string(c.key), func(t *testing.T) {
			p := sampleProject()
			p.Tasks[p.Categories()[0].Index].Title, p.Tasks[p.Categories()[1].Index].Title = "Sprint 3", "Sprint 4"
			m := newTestModel(t, p)
			m.ui.Selection.MoveTo(1)
			m.startEditing()
			m.ui.Edit.input.SetValue("Sprint 4")
			pressKey(m, tea.KeyEnter)
			view := ansi.Strip(m.clashChooserView())
			assert.Contains(t, view, "Up to “Sprint 5”")
			assert.Contains(t, view, "Down to “Sprint 2”", "never its own name, Sprint 3")
			pressKey(m, c.key)
			assert.True(t, m.ui.Modes.IsNormal())
			assert.Equal(t, c.want, categoryNamesOf(m))
		})
	}

	m := newTestModel(t, sampleProject())
	addCategoryNamed(t, m, "Cat B")
	assert.NotContains(t, ansi.Strip(m.clashChooserView()), "Up to", "no trailing number, no step")
}

func shiftModel(t *testing.T, names []string, edit int, typed string) *model {
	t.Helper()
	p := sampleProject()
	p.Tasks = p.Tasks[:0]
	for i, n := range names {
		p.AddCategory(domain.Category{ID: fmt.Sprintf("k%d", i), Name: n})
	}
	m := newTestModel(t, p)
	m.ui.Selection.MoveTo(edit + 1)
	m.startEditing()
	m.ui.Edit.input.SetValue(typed)
	pressKey(m, tea.KeyEnter)
	require.NotEmpty(t, m.ui.Edit.clash)
	return m
}

func TestClashChooserShiftsTheOthersAsOneUndo(t *testing.T) {
	t.Run("up", func(t *testing.T) {
		m := shiftModel(t, []string{"1", "2", "3"}, 0, "2")
		assert.Contains(t, ansi.Strip(m.clashChooserView()), "Shift up: 3 → 4, 2 → 3, then 1 → 2")
		pressKey(m, 'U')
		assert.Equal(t, []string{"2", "3", "4"}, categoryNamesOf(m))
		m.undo()
		assert.Equal(t, []string{"1", "2", "3"}, categoryNamesOf(m), "one undo restores every name")
	})
	t.Run("down", func(t *testing.T) {
		m := shiftModel(t, []string{"5", "6", "9"}, 2, "6")
		assert.Contains(t, ansi.Strip(m.clashChooserView()), "Shift down: 5 → 4, 6 → 5, then 9 → 6")
		pressKey(m, 'D')
		assert.Equal(t, []string{"4", "5", "6"}, categoryNamesOf(m))
		m.undo()
		assert.Equal(t, []string{"5", "6", "9"}, categoryNamesOf(m))
	})
	t.Run("enter takes the first one", func(t *testing.T) {
		m := shiftModel(t, []string{"1", "2", "3"}, 0, "2")
		pressKey(m, tea.KeyEnter)
		assert.Equal(t, []string{"2", "3", "4"}, categoryNamesOf(m))
	})
	t.Run("a swap when the edited name is freed", func(t *testing.T) {
		m := shiftModel(t, []string{"1", "2", "3"}, 2, "2")
		assert.Contains(t, ansi.Strip(m.clashChooserView()), "Shift up: 2 → 3, then 3 → 2")
		pressKey(m, 'U')
		assert.Equal(t, []string{"1", "3", "2"}, categoryNamesOf(m))
		m.undo()
		assert.Equal(t, []string{"1", "2", "3"}, categoryNamesOf(m))
	})
	t.Run("down onto a lower name cascades up, as the whole chain", func(t *testing.T) {
		m := shiftModel(t, []string{"1", "2", "3"}, 2, "1")
		assert.Contains(t, ansi.Strip(m.clashChooserView()), "Shift up: 2 → 3, 1 → 2, then 3 → 1")
		pressKey(m, 'U')
		assert.Equal(t, []string{"2", "3", "1"}, categoryNamesOf(m))
		m.undo()
		assert.Equal(t, []string{"1", "2", "3"}, categoryNamesOf(m))
	})
	t.Run("up onto a higher name can shift the others down", func(t *testing.T) {
		m := shiftModel(t, []string{"1", "2", "3"}, 0, "3")
		view := ansi.Strip(m.clashChooserView())
		assert.Contains(t, view, "Shift down: 2 → 1, 3 → 2, then 1 → 3")
		pressKey(m, 'D')
		assert.Equal(t, []string{"3", "1", "2"}, categoryNamesOf(m))
		m.undo()
		assert.Equal(t, []string{"1", "2", "3"}, categoryNamesOf(m))
	})
	t.Run("versions read in full names", func(t *testing.T) {
		m := shiftModel(t, []string{"0.16.1", "0.16.2"}, 1, "0.16.1")
		assert.Contains(t, ansi.Strip(m.clashChooserView()), "Shift up: 0.16.1 → 0.16.2, then 0.16.2 → 0.16.1")
	})
}
