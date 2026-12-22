package components

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/ui"
)

func TestNewTaskLineRenderer(t *testing.T) {
	renderer := NewTaskLineRenderer(80, "text", "full", true)
	assert.NotNil(t, renderer)
	assert.Equal(t, 80, renderer.width)
	assert.Equal(t, "text", renderer.statusDisplay)
	assert.True(t, renderer.focused)
}

func TestTaskLineRenderer_Render(t *testing.T) {
	t.Run("renders unselected task", func(t *testing.T) {
		renderer := NewTaskLineRenderer(0, "text", "full", true)
		task := domain.Task{
			Title:    "Test task",
			Status:   domain.StatusTodo,
			Priority: domain.PriorityMedium,
		}
		result := renderer.Render(task, false)
		assert.Contains(t, result, "Test task")
		assert.Contains(t, result, "todo")
		assert.True(t, strings.HasPrefix(ansi.Strip(result), "["), "the box starts at the left edge")
	})

	t.Run("renders selected task with cursor prefix", func(t *testing.T) {
		renderer := NewTaskLineRenderer(0, "text", "full", true)
		task := domain.Task{
			Title:    "Test task",
			Status:   domain.StatusInProgress,
			Priority: domain.PriorityHigh,
		}
		result := renderer.Render(task, true)
		assert.Contains(t, result, "Test task")
		assert.Contains(t, result, "progress")
	})

	t.Run("wraps long task titles", func(t *testing.T) {
		renderer := NewTaskLineRenderer(40, "text", "full", true)
		task := domain.Task{
			Title:  "This is a very long task title that should wrap to multiple lines",
			Status: domain.StatusTodo,
		}
		result := renderer.Render(task, false)
		lines := strings.Split(result, "\n")
		assert.True(t, len(lines) > 1)
	})

	t.Run("priority icon follows the title; wrapped lines align under it", func(t *testing.T) {
		renderer := NewTaskLineRenderer(40, "text", "full", true)
		task := domain.Task{
			Title:    "This is a very long task title that should wrap to multiple lines",
			Status:   domain.StatusTodo,
			Priority: domain.PriorityHigh,
		}
		result := renderer.Render(task, false)
		lines := strings.Split(result, "\n")
		assert.True(t, len(lines) > 1, "expected wrapping")
		titleCol := strings.Index(ansi.Strip(lines[0]), "This")
		for i, line := range lines[1:] {
			plain := ansi.Strip(line)
			leading := len(plain) - len(strings.TrimLeft(plain, " "))
			assert.Equal(t, titleCol, leading, "continuation line %d should align under the title (line=%q)", i+1, plain)
		}
		assert.True(t, strings.HasSuffix(ansi.Strip(lines[len(lines)-1]), " ▲"), "the icon follows the last word")
	})

	t.Run("renders with icon status display", func(t *testing.T) {
		renderer := NewTaskLineRenderer(0, "icons", "full", true)
		task := domain.Task{
			Title:  "Test task",
			Status: domain.StatusCompleted,
		}
		result := renderer.Render(task, false)
		assert.Contains(t, result, "[")
		assert.Contains(t, result, "]")
	})
}

func TestTaskLineRenderer_RenderDescription(t *testing.T) {
	t.Run("renders description with blockquote bar at given indent", func(t *testing.T) {
		renderer := NewTaskLineRenderer(80, "text", "full", true)
		result := renderer.RenderDescription(domain.Task{Description: "Some details about the task"}, 9, false)
		assert.Contains(t, result, "Some details about the task")
		// Each line should start with 9 spaces of indent + the bar glyph (after stripping styles).
		for _, line := range strings.Split(result, "\n") {
			plain := ansi.Strip(line)
			assert.True(t, strings.HasPrefix(plain, "         ▎ "), "line %q lacks indented blockquote prefix", line)
		}
	})

	t.Run("empty description renders nothing", func(t *testing.T) {
		renderer := NewTaskLineRenderer(80, "text", "full", true)
		assert.Equal(t, "", renderer.RenderDescription(domain.Task{}, 9, false))
	})

	t.Run("drops blank lines between paragraphs", func(t *testing.T) {
		renderer := NewTaskLineRenderer(80, "text", "full", true)
		result := renderer.RenderDescription(domain.Task{Description: "First paragraph\n\nSecond paragraph"}, 9, false)
		assert.Contains(t, result, "First paragraph")
		assert.Contains(t, result, "Second paragraph")
		assert.Equal(t, 2, len(strings.Split(result, "\n")))
	})

	t.Run("Render no longer appends description to task line", func(t *testing.T) {
		renderer := NewTaskLineRenderer(80, "text", "full", true).WithDescriptionExpanded(true)
		task := domain.Task{
			Title:       "Test task",
			Status:      domain.StatusTodo,
			Description: "Some details",
		}
		result := renderer.Render(task, false)
		assert.NotContains(t, result, "Some details",
			"task-line render should not embed description; that's a separate row now")
	})
}

func TestTaskLineRenderer_StatusLabel(t *testing.T) {
	t.Run("returns text labels when not icons mode", func(t *testing.T) {
		renderer := NewTaskLineRenderer(0, "text", "full", true)
		assert.Contains(t, renderer.statusLabel(domain.StatusTodo), "todo")
		assert.Contains(t, renderer.statusLabel(domain.StatusInProgress), "progress")
		assert.Contains(t, renderer.statusLabel(domain.StatusCompleted), "completed")
		assert.Contains(t, renderer.statusLabel(domain.StatusCancelled), "cancelled")
	})

	t.Run("returns icons when icons mode", func(t *testing.T) {
		renderer := NewTaskLineRenderer(0, "icons", "full", true)
		assert.Equal(t, " ", renderer.statusLabel(domain.StatusTodo))
		assert.Equal(t, "/", renderer.statusLabel(domain.StatusInProgress))
		assert.Equal(t, "x", renderer.statusLabel(domain.StatusCompleted))
		assert.Equal(t, "-", renderer.statusLabel(domain.StatusCancelled))
	})
}

func TestSafeWidth(t *testing.T) {
	t.Run("returns available space", func(t *testing.T) {
		assert.Equal(t, 70, safeWidth(80, 10))
	})

	t.Run("returns minimum of 1 for negative result", func(t *testing.T) {
		assert.Equal(t, 1, safeWidth(10, 20))
	})
}

func TestTaskLineRenderer_DescriptionPreview(t *testing.T) {
	task := domain.Task{Title: "Test task", Status: domain.StatusTodo, Description: "\n  First   line here\nsecond"}
	line := func(r *TaskLineRenderer, selected bool) string { return ansi.Strip(r.Render(task, selected)) }

	t.Run("hidden descriptions show the mark and the first line", func(t *testing.T) {
		for _, selected := range []bool{false, true} {
			assert.Contains(t, line(NewTaskLineRenderer(80, "text", "full", true), selected), "Test task  ¶ First line here")
		}
	})

	t.Run("the mark sits after the other badges, right before the preview", func(t *testing.T) {
		got := ansi.Strip(NewTaskLineRenderer(80, "text", "full", true).WithNesting(0, "1/3").Render(task, false))
		assert.Contains(t, got, "Test task  ▾ 1/3  ¶ First line here")
	})

	t.Run("shown descriptions show neither", func(t *testing.T) {
		got := line(NewTaskLineRenderer(80, "text", "full", true).WithDescriptionExpanded(true), false)
		assert.NotContains(t, got, "¶")
		assert.NotContains(t, got, "First")
	})

	t.Run("the preview is cut to the free columns and never wraps", func(t *testing.T) {
		r := NewTaskLineRenderer(39, "text", "full", true)
		got := line(r, false)
		assert.Equal(t, 39, ansi.StringWidth(strings.TrimRight(got, " ")), "the row fills its width")
		assert.Contains(t, got, "…")
		assert.Equal(t, 1, r.TitleRows(task))
	})

	t.Run("no room, no preview, the mark stays", func(t *testing.T) {
		task.Title = strings.Repeat("a", 40)
		got := ansi.Strip(NewTaskLineRenderer(60, "text", "full", true).Render(task, false))
		assert.Contains(t, got, "¶")
		assert.NotContains(t, got, "First")
	})

	t.Run("an image only description leaves the preview to the chip", func(t *testing.T) {
		task.Title = "Test task"
		task.Description = "![mock](" + shotTarget + ")"
		got := line(NewTaskLineRenderer(80, "text", "full", true), false)
		assert.Contains(t, got, "Test task ¶")
		assert.True(t, strings.HasSuffix(strings.TrimRight(got, " "), "▣ 1"), got)
		assert.NotContains(t, got, "mock")
	})
}

func TestTaskLineRenderer_MarksOnAVisualRangeTakeTheBandStyle(t *testing.T) {
	task := domain.Task{Title: "Pack", Status: domain.StatusTodo, Priority: domain.PriorityHigh, TagColor: domain.TagGreen}
	r := NewTaskLineRenderer(60, "text", "full", true).WithVisualMode(true)
	band := r.selectedStyle()
	line := r.Render(task, true)
	assert.Contains(t, line, band.Render(ui.PriorityIcon(task.Priority)))
	assert.Contains(t, line, band.Render(ui.TagGlyph))
}
