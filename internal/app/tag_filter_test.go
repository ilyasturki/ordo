package app

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ilyasturki/ordo/internal/domain"
)

// enableTagFilter toggles the given tag rows on via the filter's public
// navigation + toggle API, exercising the same path the UI drives.
func enableTagFilter(f *FilterState, colors ...string) {
	f.SetView(FilterViewTag)
	for _, want := range colors {
		// Move the tag cursor to the target row, then toggle it.
		for i := range filterTagColors {
			if filterTagColors[i] == want {
				for f.Selected() < i {
					f.MoveDown(nil)
				}
				for f.Selected() > i {
					f.MoveUp()
				}
				f.ToggleSelected(nil)
				break
			}
		}
	}
}

func TestFilterState_TagVisibility(t *testing.T) {
	green := domain.Task{TagColor: domain.TagGreen}
	cyan := domain.Task{TagColor: domain.TagCyan}
	untagged := domain.Task{}

	t.Run("no tag filter shows everything", func(t *testing.T) {
		f := NewFilterState()
		assert.True(t, f.TaskVisible(block{head: domain.Task{ID: "c"}, rows: []domain.Task{green}}, 0))
		assert.True(t, f.TaskVisible(block{head: domain.Task{ID: "c"}, rows: []domain.Task{untagged}}, 0))
	})

	t.Run("color filter shows only that color", func(t *testing.T) {
		f := NewFilterState()
		enableTagFilter(&f, domain.TagGreen)
		assert.True(t, f.TaskVisible(block{head: domain.Task{ID: "c"}, rows: []domain.Task{green}}, 0))
		assert.False(t, f.TaskVisible(block{head: domain.Task{ID: "c"}, rows: []domain.Task{cyan}}, 0))
		assert.False(t, f.TaskVisible(block{head: domain.Task{ID: "c"}, rows: []domain.Task{untagged}}, 0))
	})

	t.Run("untagged bucket matches tasks with no color", func(t *testing.T) {
		f := NewFilterState()
		enableTagFilter(&f, "")
		assert.True(t, f.TaskVisible(block{head: domain.Task{ID: "c"}, rows: []domain.Task{untagged}}, 0))
		assert.False(t, f.TaskVisible(block{head: domain.Task{ID: "c"}, rows: []domain.Task{green}}, 0))
	})

	t.Run("multiple rows union together", func(t *testing.T) {
		f := NewFilterState()
		enableTagFilter(&f, domain.TagGreen, "")
		assert.True(t, f.TaskVisible(block{head: domain.Task{ID: "c"}, rows: []domain.Task{green}}, 0))
		assert.True(t, f.TaskVisible(block{head: domain.Task{ID: "c"}, rows: []domain.Task{untagged}}, 0))
		assert.False(t, f.TaskVisible(block{head: domain.Task{ID: "c"}, rows: []domain.Task{cyan}}, 0))
	})

	t.Run("clear all drops the tag filter", func(t *testing.T) {
		f := NewFilterState()
		enableTagFilter(&f, domain.TagGreen)
		f.ClearAll()
		assert.False(t, f.HasActiveFilter())
		assert.True(t, f.TaskVisible(block{head: domain.Task{ID: "c"}, rows: []domain.Task{cyan}}, 0))
	})
}
