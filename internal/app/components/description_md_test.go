package components

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"

	"github.com/ilyasturki/ordo/internal/domain"
)

const everyKind = "# Dashboard v1\n\nTop-level **status** and `focus`, see [notes](docs/DE).\n\n- [x] wire the store\n- [ ] empty-state *copy*\n\n> quoted\n```go\nstore.Counts()\n```\n---"

func plainRows(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		out = append(out, strings.TrimRight(ansi.Strip(l), " "))
	}
	return out
}

func TestRenderDescription_DrawsMarkdownWithoutMarkers(t *testing.T) {
	r := NewTaskLineRenderer(60, "text", "full", true).WithRowLimits(0, Uncapped)
	got := plainRows(r.RenderDescription(domain.Task{Description: everyKind}, 4, false))
	assert.Equal(t, []string{
		"    ▎ Dashboard v1",
		"    ▎ Top-level status and focus, see notes.",
		"    ▎ ☑ wire the store",
		"    ▎ ☐ empty-state copy",
		"    ▎ quoted",
		"    ▎ store.Counts()",
		"    ▎ ───",
	}, got)
}

func TestRenderDescription_KeepsTheTextOutOfItalicAndPriorityColour(t *testing.T) {
	r := NewTaskLineRenderer(60, "text", "full", true)
	out := r.RenderDescription(domain.Task{Priority: "critical", Description: "plain words"}, 4, false)
	assert.NotContains(t, out, "\x1b[3m", "no italic")
	assert.NotContains(t, out, "\x1b[31m", "no priority red")
	assert.NotContains(t, out, "\x1b[1;3m")
}

func TestRenderDescription_StylesFollowTheMarkdown(t *testing.T) {
	r := NewTaskLineRenderer(60, "text", "full", true)
	out := r.RenderDescription(domain.Task{Description: "# Head\n**b** *i* `c` [l](u)\n- [x] done\n- [ ] todo"}, 0, false)
	for name, want := range map[string]string{
		"bold": "\x1b[1m", "italic": "\x1b[3m", "code": "\x1b[36m", "link": "\x1b[4;", "done": "\x1b[2;32m", "open": "\x1b[33m",
	} {
		assert.Contains(t, out, want, name)
	}
}

func TestRenderDescription_WrappedRowsKeepTheirStyle(t *testing.T) {
	r := NewTaskLineRenderer(24, "text", "full", true)
	out := r.RenderDescription(domain.Task{Description: "**one two three four five six seven**"}, 0, false)
	rows := strings.Split(out, "\n")
	assert.Greater(t, len(rows), 1)
	for _, row := range rows {
		assert.Contains(t, row, "\x1b[1m", ansi.Strip(row))
	}
}

func TestDescriptionHeight_CountsTheRowsOfTheRenderedMarkdown(t *testing.T) {
	for _, width := range []int{14, 30, 60} {
		for _, rows := range []int{Uncapped, 2, 5} {
			r := NewTaskLineRenderer(width, "text", "full", true).WithRowLimits(0, rows)
			task := domain.Task{Description: everyKind + "\n" + strings.Repeat("word ", 30)}
			rendered := strings.Count(r.RenderDescription(task, 4, false), "\n") + 1
			assert.Equal(t, DescriptionHeight(task.Description, width, 4, rows), rendered, "width %d rows %d", width, rows)
		}
	}
}

func TestChip_CountsCheckboxesAndImagesOfACollapsedRow(t *testing.T) {
	task := domain.Task{Title: "Build", Status: domain.StatusTodo, Description: "- [x] a\n- [ ] b\n- [ ] c\n![m](" + shotTarget + ")"}
	collapsed := ansi.Strip(NewTaskLineRenderer(70, "text", "full", true).Render(task, false))
	assert.True(t, strings.HasSuffix(strings.TrimRight(collapsed, " "), "☑ 1/3 · ▣ 1"), collapsed)
	assert.Equal(t, 70, ansi.StringWidth(strings.TrimRight(collapsed, " ")), "flush right")

	expanded := ansi.Strip(NewTaskLineRenderer(70, "text", "full", true).WithDescriptionExpanded(true).Render(task, false))
	assert.True(t, strings.HasSuffix(strings.TrimRight(expanded, " "), "☑ 1/3"), expanded)
	assert.Contains(t, expanded, "▣", "the expanded row keeps the image badge")

	none := domain.Task{Title: "Build", Status: domain.StatusTodo, Description: "- [ ] a\n- [ ] b"}
	assert.True(t, strings.HasSuffix(strings.TrimRight(ansi.Strip(NewTaskLineRenderer(70, "text", "full", true).Render(none, true)), " "), "☐ 0/2"))
	assert.Equal(t, 1, NewTaskLineRenderer(60, "text", "full", true).TitleRows(task))
}

func TestPreview_ReadsTheFirstLineWithoutMarkers(t *testing.T) {
	task := domain.Task{Title: "Build", Status: domain.StatusTodo, Description: "\n## **Dashboard** v1\nmore"}
	got := ansi.Strip(NewTaskLineRenderer(70, "text", "full", true).Render(task, false))
	assert.Contains(t, got, "Build  ¶ Dashboard v1")
}

func TestRenderDescription_StrikesTextThroughWithoutItsMarkers(t *testing.T) {
	r := NewTaskLineRenderer(60, "text", "full", true)
	out := r.RenderDescription(domain.Task{Description: "keep ~~gone~~ **~~both~~**"}, 0, false)
	assert.Contains(t, out, "\x1b[9m", "struck through")
	assert.Contains(t, out, "\x1b[1;9m", "bold and struck")
	assert.Equal(t, []string{"▎ keep gone both"}, plainRows(out))
}
