package app

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
)

func TestNestedEditorKeepsTheTreeGuideOnEveryLine(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("wrapping words ", 6))
	for name, row := range map[string]domain.Task{
		"task": {ID: "kid", ParentID: "top", Title: long, Status: domain.StatusTodo},
		"note": {ID: "kid", ParentID: "top", Kind: domain.KindNote, Title: long},
	} {
		m := newTestModel(t, domain.Project{ID: "p1", Name: "P", Tasks: domain.Rows([]domain.Category{{
			ID: "c1", Name: "Cat", Tasks: []domain.Task{
				{ID: "top", Title: "Parent", Status: domain.StatusTodo},
				row,
				{ID: "sib", ParentID: "top", Title: "Sibling", Status: domain.StatusTodo},
			},
		}})})
		withStubStateManager(m)
		m.ui.Screen.Width = 40
		require.True(t, m.selectRow("kid"))
		m.startEditing()

		lines := screen(m)
		first := strings.Index(strings.Join(lines, "\n"), "├")
		require.GreaterOrEqual(t, first, 0, name)
		var edited, after int
		for i, l := range lines {
			if strings.Contains(l, "├") && edited == 0 {
				edited = i
			}
			if strings.Contains(l, "Sibling") {
				after = i
			}
		}
		require.Greaterf(t, after-edited, 1, "%s: the editor wraps", name)
		guide := column(lines[edited], "├")
		for _, l := range lines[edited+1 : after] {
			assert.Equalf(t, "│", string([]rune(l)[guide]), "%s: %q", name, l)
		}
	}
}

func TestNestedSeparatorDrawsTheTreeGuide(t *testing.T) {
	m := newTestModel(t, domain.Project{ID: "p1", Name: "P", Tasks: domain.Rows([]domain.Category{{
		ID: "c1", Name: "Cat", Tasks: []domain.Task{
			{ID: "top", Title: "Parent", Status: domain.StatusTodo},
			{ID: "sep", ParentID: "top", Kind: domain.KindSeparator, Title: "later"},
			{ID: "sib", ParentID: "top", Title: "Sibling", Status: domain.StatusTodo},
		},
	}})})
	withStubStateManager(m)
	assert.Contains(t, lineWith(t, screen(m), "later"), "├─")

	require.True(t, m.selectRow("sep"))
	assert.Contains(t, lineWith(t, screen(m), "later"), "├─", "selected")
	m.startEditing()
	assert.Contains(t, lineWith(t, screen(m), "later"), "├─", "editing")
}

func TestSelectionBandEndsWithTheCursorRow(t *testing.T) {
	for _, width := range []int{40, 80, 120, 200} {
		m := newNestedModel(t)
		m.ui.Screen.Width = width
		require.True(t, m.selectRow("pick"))
		m, _ = pressKeys(m, "v", "j")
		layout := m.buildLayout()
		var ends []int
		for _, item := range layout.Items {
			if item.PositionIndex >= 0 && m.isInVisualRange(item.PositionIndex) {
				for l := range strings.SplitSeq(m.renderLayoutItem(item), "\n") {
					ends = append(ends, ansi.StringWidth(l))
				}
			}
		}
		require.GreaterOrEqual(t, len(ends), 2)
		for _, end := range ends {
			assert.Equalf(t, width, end, "%d columns", width)
		}
	}
}
