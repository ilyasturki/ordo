package export

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
)

func nestedFixture() domain.Project {
	return domain.Project{
		Name: "Versions",
		Categories: []domain.Category{
			{ID: "v2", Name: "v0.2.0", Tasks: []domain.Task{
				{ID: "loose", Title: "Loose", Status: domain.StatusTodo},
			}},
			{ID: "ui", Name: "ui/ux", Tasks: []domain.Task{
				{ID: "timer", Title: "Rest timer", Status: domain.StatusInProgress, Priority: domain.PriorityHigh, Description: "why\n  - keep this indent"},
				{ID: "pick", ParentID: "timer", Title: "Pick a default", Status: domain.StatusCompleted, Description: "first line\n\nafter a gap"},
				{ID: "five", ParentID: "pick", Title: "Five lengths", Status: domain.StatusTodo, Description: "> a quote\n- [ ] a box"},
				{ID: "why", ParentID: "pick", Kind: domain.KindNote, Title: "Ninety seconds is the usual"},
				{ID: "sound", ParentID: "timer", Title: "Add a sound", Status: domain.StatusTodo},
				{ID: "sep", Kind: domain.KindSeparator, Title: "later"},
				{ID: "meeting", Kind: domain.KindNote, Title: "Meeting of the 3rd"},
				{ID: "said", ParentID: "meeting", Kind: domain.KindNote, Title: "Ship on Friday"},
				{ID: "sets", ParentID: "meeting", Title: "Fix sets", Status: domain.StatusTodo},
			}},
		},
	}
}

func outline(p domain.Project) []string {
	var out []string
	for _, c := range p.Categories {
		out = append(out, "## "+c.Name)
		depths := domain.Depths(c.Tasks)
		for i, t := range c.Tasks {
			line := "- " + t.Status + " " + t.Title + " (" + t.Priority + ") " + strings.ReplaceAll(t.Description, "\n", "|")
			switch {
			case t.IsSeparator():
				line = "-- " + t.Title
			case t.IsNote():
				line = "> " + t.Title
			}
			out = append(out, strings.Repeat("  ", depths[i])+line)
		}
	}
	return out
}

func TestExportNesting(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, ExportMarkdown(nestedFixture(), &buf, Options{}))
	out := buf.String()

	assert.Contains(t, out, "## ui\\/ux\n", "a slash in a name is escaped")
	assert.Contains(t, out, strings.Join([]string{
		"- [~] Rest timer (high)",
		"    why",
		"      - keep this indent",
		"  - [x] Pick a default",
		"      first line",
		"",
		"      after a gap",
		"    - [ ] Five lengths",
		"        > a quote",
		"        - [ ] a box",
		"    > Ninety seconds is the usual",
		"  - [ ] Add a sound",
		"### later",
		"> Meeting of the 3rd",
		"  > Ship on Friday",
		"  - [ ] Fix sets",
		"",
	}, "\n"))
}

func TestNestingRoundTrip(t *testing.T) {
	project := nestedFixture()
	var buf bytes.Buffer
	require.NoError(t, ExportMarkdown(project, &buf, Options{}))

	back, err := ImportMarkdown(&buf, "")
	require.NoError(t, err)
	assert.Equal(t, outline(project), outline(back))
	assert.Equal(t, 5, domain.RequiredSchema(back))
}

func TestCategoryMarkdownIsOneCategory(t *testing.T) {
	project := nestedFixture()
	out := CategoryMarkdown(project, 0, Options{})
	assert.Equal(t, "## v0.2.0\n\n- [ ] Loose\n", out)
	assert.True(t, strings.HasPrefix(CategoryMarkdown(project, 1, Options{}), "## ui\\/ux\n"))
}

func TestImportNestingRules(t *testing.T) {
	t.Run("an old export's sub-category heading becomes a note under its category", func(t *testing.T) {
		md := "# P\n\n## A / B\n\n## A\n\n- [ ] own\n\n## A / C\n\n- [ ] in c\n  - [ ] deeper\n### part\n- [ ] after\n"
		p, err := ImportMarkdown(strings.NewReader(md), "")
		require.NoError(t, err)
		require.Len(t, p.Categories, 2)
		assert.Equal(t, "A / B", p.Categories[0].Name, "no A yet, so the whole heading is the name")
		assert.Equal(t, []string{
			"## A / B",
			"## A",
			"- todo own () ",
			"> C",
			"  - todo in c () ",
			"    - todo deeper () ",
			"  > part",
			"    - todo after () ",
		}, outline(p))
	})
	t.Run("a repeated heading continues its category", func(t *testing.T) {
		md := "## A\n- [ ] one\n## B\n## A / x\n- [ ] in x\n## a\n- [ ] two\n## A / X\n- [ ] more x\n"
		p, err := ImportMarkdown(strings.NewReader(md), "")
		require.NoError(t, err)
		assert.Equal(t, []string{
			"## A",
			"- todo one () ",
			"- todo two () ",
			"> x",
			"  - todo in x () ",
			"  - todo more x () ",
			"## B",
		}, outline(p))
	})
	t.Run("a row goes at most one level under the row above", func(t *testing.T) {
		md := "## A\n  - [ ] orphan\n- [ ] parent\n    - [ ] description\n  - [ ] child\n      - [ ] grandchild\n    - [ ] second\n### sep\n  - [ ] after sep\n"
		p, err := ImportMarkdown(strings.NewReader(md), "")
		require.NoError(t, err)
		assert.Equal(t, []string{
			"## A",
			"- todo orphan () ",
			"- todo parent () - [ ] description",
			"  - todo child () - [ ] grandchild",
			"    - todo second () ",
			"-- sep",
			"- todo after sep () ",
		}, outline(p))
	})
	t.Run("a name that reads like a path stays one", func(t *testing.T) {
		project := domain.Project{Name: "P", Categories: []domain.Category{
			{ID: "a", Name: "A", Tasks: []domain.Task{{ID: "a1", Title: "a", Status: domain.StatusTodo}}},
			{ID: "ab", Name: "A / B", Tasks: []domain.Task{{ID: "c1", Title: "c", Status: domain.StatusTodo}}},
			{ID: "cicd", Name: "CI/CD", Tasks: []domain.Task{{ID: "c", Title: "c", Status: domain.StatusTodo}}},
			{ID: "odd", Name: `back\/slash`, Tasks: []domain.Task{{ID: "d1", Title: "d", Status: domain.StatusTodo}}},
		}}
		var buf bytes.Buffer
		require.NoError(t, ExportMarkdown(project, &buf, Options{}))
		assert.Contains(t, buf.String(), "## A \\/ B\n")
		back, err := ImportMarkdown(&buf, "")
		require.NoError(t, err)
		assert.Equal(t, outline(project), outline(back))
	})
	t.Run("a checkbox inside a description stays description", func(t *testing.T) {
		md := "## A\n- [ ] parent\n    - [ ] not a subtask\n    > nor a note\n"
		p, err := ImportMarkdown(strings.NewReader(md), "")
		require.NoError(t, err)
		require.Len(t, p.Categories[0].Tasks, 1)
		assert.Equal(t, "- [ ] not a subtask\n> nor a note", p.Categories[0].Tasks[0].Description)
	})
}
