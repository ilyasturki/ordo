package app

import (
	"strings"
	"testing"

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
