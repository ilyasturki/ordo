package app

import (
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/config"
	"github.com/ilyasturki/ordo/internal/domain"
)

// noteProject is Cat A [Alpha (Alpha1), note n1, Beta].
func noteProject() domain.Project {
	return domain.Project{
		ID: "p1", Name: "P",
		Tasks: domain.Rows([]domain.Category{{
			ID: "c1", Name: "Cat A",
			Tasks: []domain.Task{
				{ID: "t1", Title: "Alpha", Status: domain.StatusTodo},
				{ID: "t1a", ParentID: "t1", Title: "Alpha1", Status: domain.StatusTodo},
				{ID: "n1", Kind: domain.KindNote, Title: "ask Sam before merging"},
				{ID: "t2", Title: "Beta", Status: domain.StatusTodo},
			},
		}}),
	}
}

func (m *model) selectRow(id string) bool {
	return m.ui.Selection.SelectByPredicate(func(p selection.Position) bool { return p.ID == id })
}

func TestNoteIsALineRow(t *testing.T) {
	m := newTestModel(t, noteProject())
	require.True(t, m.selectRow("n1"))
	pos, _ := m.selectedPosition()
	assert.Equal(t, selection.FocusSeparator, pos.Kind, "a note takes the separator's handling")

	m, _ = pressKeys(m, ">")
	assert.Equal(t, "t1", m.project.Categories()[0].Tasks[2].ParentID, "a note nests like a task")
	pos, _ = m.selectedPosition()
	assert.Equal(t, "> ask Sam before merging", m.copyTextForPosition(pos))
	assert.Contains(t, ansi.Strip(strings.Join(m.infoLines(), "\n")), "Note Info")
}

func TestAddNoteAtTheCursorsDepth(t *testing.T) {
	m := newTestModel(t, noteProject())
	require.True(t, m.selectRow("t1a"))
	depth := m.ui.History.UndoDepth()

	m, _ = pressKeys(m, "-")
	require.True(t, m.ui.Modes.IsEdit(), "- opens the note's editor at once")
	assert.Contains(t, ansi.Strip(m.View().Content), "Enter note text...")
	m, _ = pressKeys(m, "c", "a", "l", "l", "enter")

	tasks := m.project.Categories()[0].Tasks
	require.Len(t, tasks, 5)
	assert.True(t, tasks[2].IsNote())
	assert.Equal(t, "call", tasks[2].Title)
	assert.Equal(t, "t1", tasks[2].ParentID, "a note below a subtask joins it under their parent")
	assert.True(t, m.ui.Modes.IsNormal())
	assert.Equal(t, depth+1, m.ui.History.UndoDepth(), "adding a note is one undo step")

	m, _ = pressKeys(m, "u")
	assert.Len(t, m.project.Categories()[0].Tasks, 4)
}

func TestOAddsANoteLikeDash(t *testing.T) {
	m := newTestModel(t, noteProject())
	require.True(t, m.selectRow("t1a"))

	m, _ = pressKeys(m, "o")
	require.True(t, m.ui.Modes.IsEdit())
	m, _ = pressKeys(m, "h", "i", "enter")

	tasks := m.project.Categories()[0].Tasks
	require.Len(t, tasks, 5)
	assert.True(t, tasks[2].IsNote())
	assert.Equal(t, "hi", tasks[2].Title)
}

func TestAddNoteLeftEmptyIsDropped(t *testing.T) {
	for _, key := range []string{"esc", "enter"} {
		t.Run(key, func(t *testing.T) {
			m := newTestModel(t, noteProject())
			require.True(t, m.selectRow("t2"))
			depth := m.ui.History.UndoDepth()
			m, _ = pressKeys(m, "-", " ", key)
			assert.Len(t, m.project.Categories()[0].Tasks, 4)
			assert.Equal(t, depth, m.ui.History.UndoDepth())
			assert.True(t, m.ui.Modes.IsNormal())
		})
	}
}

func TestEditNoteNeverEmptiesIt(t *testing.T) {
	m := newTestModel(t, noteProject())
	require.True(t, m.selectRow("n1"))

	m, _ = pressKeys(m, "enter")
	m.ui.Edit.input.SetValue("ask Sam")
	m, _ = pressKeys(m, "enter")
	assert.Equal(t, "ask Sam", m.project.Categories()[0].Tasks[2].Title)

	m, _ = pressKeys(m, "enter")
	m.ui.Edit.input.SetValue("  ")
	m, _ = pressKeys(m, "enter")
	assert.Equal(t, "ask Sam", m.project.Categories()[0].Tasks[2].Title, "an emptied note keeps its text")
	assert.Len(t, m.project.Categories()[0].Tasks, 4)
}

func TestDeleteNoteAtOnce(t *testing.T) {
	m := newTestModel(t, noteProject())
	require.True(t, m.selectRow("n1"))
	m, _ = pressKeys(m, "d")
	assert.True(t, m.ui.Modes.IsNormal(), "a note deletes with no confirm, like a separator")
	assert.Len(t, m.project.Categories()[0].Tasks, 3)
}

func TestNoteRendersADashUnderTheStatusGlyph(t *testing.T) {
	for display, lead := range map[string]string{
		config.StatusDisplayIcons: "     -  ",
		config.StatusDisplayText:  "         -      ",
	} {
		t.Run(display, func(t *testing.T) {
			p := noteProject()
			p.Categories()[0].Tasks[2].Title = strings.Repeat("word ", 40)
			m := newTestModel(t, p)
			m.ui.Screen.Width = 40
			_ = m.deps.CfgManager.Update(func(cfg *config.Config) { cfg.StatusDisplay = display })
			m.invalidateLayout()

			task := ansi.Strip(m.renderTaskLine(rowAt(m.project, 0, 3), rowGuide{}, false, m.ui.Screen.Width, true, false, false, false))
			titleColumn := strings.Index(task, "Beta")
			require.Equal(t, len(lead), titleColumn, "the note's text starts where titles start")
			assert.Equal(t, "-", lead[strings.Index(task, "[")+len(statusLabel("", display))/2+1:][:1], "the dash sits under the status glyph")

			item := itemFor(t, m, LayoutSeparator, 2)
			rendered := m.renderNoteLine(rowAt(m.project, 0, 2), rowGuide{}, false, true, false, false, false)
			lines := strings.Split(ansi.Strip(rendered), "\n")
			assert.Len(t, lines, 3, "a long note clamps like a title")
			assert.Equal(t, item.Height, len(lines), "the layout reserves the rows the note draws")
			assert.Equal(t, lead+"word", lines[0][:len(lead)+4])
			for _, line := range lines[1:] {
				assert.Equal(t, strings.Repeat(" ", titleColumn)+"word", line[:titleColumn+4], "a wrapped line hangs under the text")
			}
			assert.NotContains(t, rendered, "[")
			assert.NotContains(t, rendered, "━")
			assert.True(t, strings.HasSuffix(lines[2], "…"))

			require.True(t, m.selectRow("n1"))
			m, _ = pressKeys(m, "enter")
			editor := strings.Split(ansi.Strip(m.renderEditNoteLine(m.project.Categories()[0].Tasks[2], rowLead, "")), "\n")[0]
			assert.Equal(t, ">"+lead[1:]+"word", editor[:len(lead)+4], "the editor keeps the dash and the column")
		})
	}
}

func TestNoteLayoutMatchesRender(t *testing.T) {
	for _, display := range []string{config.StatusDisplayIcons, config.StatusDisplayText} {
		for _, cut := range []bool{false, true} {
			for _, desc := range []string{"", "said Sam\n![shot](attachments/0123456789abcdef0123456789abcdef.png)"} {
				for n := 1; n <= 40; n++ {
					p := noteProject()
					p.Categories()[0].Tasks[2].Title = strings.TrimSpace(strings.Repeat("word ", n))
					p.Categories()[0].Tasks[2].Description = desc
					m := newTestModel(t, p)
					m.ui.Screen.Width = 50
					_ = m.deps.CfgManager.Update(func(cfg *config.Config) { cfg.StatusDisplay = display })
					if cut {
						m.ui.Clipboard = ClipboardState{IsCut: true, TaskIDs: []string{"n1"}}
					}
					m.invalidateLayout()
					item := itemFor(t, m, LayoutSeparator, 2)
					drawn := strings.Count(m.renderLayoutItem(item), "\n") + 1
					assert.Equal(t, item.Height, drawn, "%s cut=%v desc=%q n=%d", display, cut, desc, n)
				}
			}
		}
	}
}

func TestExpandShowsANoteInFull(t *testing.T) {
	p := noteProject()
	p.Categories()[0].Tasks[2].Title = strings.Repeat("word ", 40)
	m := newTestModel(t, p)
	m.ui.Screen.Width = 40

	require.True(t, m.selectRow("n1"))
	m.toggleExpandRow()
	assert.Equal(t, "n1", m.ui.Screen.ExpandedTaskID, "ze shows a note in full")
	assert.Greater(t, itemFor(t, m, LayoutSeparator, 2).Height, 3)
}

func TestVisualCopyWritesNoteLines(t *testing.T) {
	m := newTestModel(t, noteProject())
	require.True(t, m.selectRow("n1"))
	m.enterVisualMode()
	m.visualMoveCursor(1)

	assert.Equal(t, "> ask Sam before merging\n- [ ] Beta", m.visualMarkdownText(m.visualSelectedPositions(), true))
}

func TestShiftEnterGivesANoteADescription(t *testing.T) {
	m := newTestModel(t, noteProject())
	require.True(t, m.selectRow("n1"))
	depth := m.ui.History.UndoDepth()

	m = shiftEnter(m)
	require.True(t, m.ui.Modes.IsDescriptionEdit(), "shift+enter opens a note's description like a task's")
	m = pressAll(m, "s", "a", "i", "d", "enter")

	note := m.project.Categories()[0].Tasks[2]
	assert.True(t, note.IsNote())
	assert.Empty(t, note.Status, "a note keeps no status")
	assert.Equal(t, "said", note.Description)
	assert.Equal(t, "Description added", m.ui.Screen.StatusMsg)
	assert.Equal(t, "separator:n1", cursorItem(t, m), "the cursor comes back to the note")
	assert.Equal(t, depth+1, m.ui.History.UndoDepth())

	m = pressAll(m, "u")
	assert.Empty(t, m.project.Categories()[0].Tasks[2].Description)
}

func TestANotesDescriptionShowsLikeATasks(t *testing.T) {
	p := noteProject()
	p.Categories()[0].Tasks[2].Description = "said Sam\nsecond line"
	m := newTestModel(t, p)
	m.ui.Screen.Width = 80
	m.invalidateLayout()

	row := lineWith(t, screen(m), "ask Sam before merging")
	assert.Contains(t, row, "ask Sam before merging ¶ said Sam", "the ¶ mark and the first line follow the note")

	m = pressAll(m, "z", "d")
	lines := screen(m)
	assert.NotContains(t, lineWith(t, lines, "ask Sam before merging"), "¶")
	text := strings.Index(lineWith(t, lines, "ask Sam before merging"), "ask")
	desc := lineWith(t, lines, "second line")
	assert.Equal(t, text, strings.Index(desc, "▎"), "the description's bar sits under the note's text")

	require.True(t, m.selectRow("n1"))
	m = shiftEnter(m)
	assert.Equal(t, "description:n1", cursorItem(t, m), "shift+enter steps onto the note's description")
	m = pressAll(m, "enter")
	require.True(t, m.ui.Modes.IsDescriptionEdit())
	m = pressAll(m, "esc", "d")
	assert.Empty(t, m.project.Categories()[0].Tasks[2].Description, "d on the description row clears it")
	assert.True(t, m.project.Categories()[0].Tasks[2].IsNote())
}

func TestSearchFindsANotesDescription(t *testing.T) {
	p := noteProject()
	p.Categories()[0].Tasks[2].Description = "the ferry leaves at noon"
	m := newTestModel(t, p)

	typeSearch(m, "ferry")
	assert.Equal(t, "separator:n1", cursorItem(t, m), "a collapsed description's hit lands on its note")

	m.cancelSearch()
	m = pressAll(m, "z", "d")
	typeSearch(m, "ferry")
	assert.Equal(t, "description:n1", cursorItem(t, m), "an expanded description holds its own hit")
}

func TestCopyingANoteCarriesItsDescription(t *testing.T) {
	p := noteProject()
	p.Categories()[0].Tasks[2].Description = "said Sam"
	m := newTestModel(t, p)
	require.True(t, m.selectRow("n1"))
	pos, _ := m.selectedPosition()
	assert.Equal(t, "> ask Sam before merging\n\nsaid Sam", m.copyTextForPosition(pos))

	m.ui.Screen.ExpandDescriptions = true
	m.rebuildPositions()
	require.True(t, m.selectRow("n1"))
	m.enterVisualMode()
	m.visualMoveCursor(1)
	assert.Equal(t, "> ask Sam before merging\n  said Sam", m.visualMarkdownText(m.visualSelectedPositions(), true))
	assert.Equal(t, "1 note", visualLabel(m), "a note's description row counts as the note")
}

func TestEditingANoteInTheEditorKeepsItANote(t *testing.T) {
	m := newTestModel(t, noteProject())
	require.True(t, m.selectRow("n1"))
	_ = m.startExternalEdit()
	require.Equal(t, selection.FocusTask, m.ui.ExternalEdit.ItemType, "e opens a note in the editor like a task")
	require.Equal(t, rowAt(m.project, 0, 2), m.ui.ExternalEdit.Row)
	_ = os.Remove(m.ui.ExternalEdit.TempFilePath)

	m.applyTaskEdit("ask Sam\n\nbefore merging")
	note := m.project.Categories()[0].Tasks[2]
	assert.True(t, note.IsNote())
	assert.Equal(t, "ask Sam", note.Title)
	assert.Equal(t, "before merging", note.Description)
	assert.Equal(t, "Note updated", m.ui.Screen.StatusMsg)
}
