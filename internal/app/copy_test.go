package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/app/selection"
	"github.com/ilyasturki/ordo/internal/clipboard"
	"github.com/ilyasturki/ordo/internal/config"
	"github.com/ilyasturki/ordo/internal/domain"
)

// copyProject has a task carrying a description so the FocusDescription row is
// meaningful to copy from.
func copyProject() domain.Project {
	return domain.Project{
		ID:   "p1",
		Name: "My Project",
		Tasks: domain.Rows([]domain.Category{{
			ID:   "c1",
			Name: "Cat A",
			Tasks: []domain.Task{
				{ID: "t1", Title: "Alpha", Description: "the body of alpha", Status: domain.StatusTodo},
				{ID: "sep", Title: "— divider —", Status: domain.StatusTodo, Kind: domain.KindSeparator},
				{ID: "t2", Title: "Bravo", Status: domain.StatusTodo},
			},
		}}),
	}
}

func TestCopyTextForPosition(t *testing.T) {
	m := newTestModel(t, copyProject())

	cases := []struct {
		name string
		pos  selection.Position
		want string
	}{
		{"project", selection.Position{Kind: selection.FocusProject}, "My Project"},
		{"category", selection.Position{Kind: selection.FocusCategory, CategoryIndex: 0}, "Cat A"},
		{"task", selection.Position{Kind: selection.FocusTask, CategoryIndex: 0, TaskIndex: 0}, "Alpha\n\nthe body of alpha"},
		{"description", selection.Position{Kind: selection.FocusDescription, CategoryIndex: 0, TaskIndex: 0}, "the body of alpha"},
		{"separator", selection.Position{Kind: selection.FocusSeparator, CategoryIndex: 0, TaskIndex: 1}, "### — divider —"},
		{"task without description", selection.Position{Kind: selection.FocusTask, CategoryIndex: 0, TaskIndex: 2}, "Bravo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, m.copyTextForPosition(tc.pos))
		})
	}

	m.project.Categories()[0].Tasks[1].Title = "  "
	assert.Equal(t, "---", m.copyTextForPosition(selection.Position{Kind: selection.FocusSeparator, CategoryIndex: 0, TaskIndex: 1}), "bare separator")
}

func TestCopySelected_SeparatorPastesBackAsSeparator(t *testing.T) {
	for _, tc := range []struct {
		name, label, text string
		copiedTaskBefore  bool
	}{
		{"bare after a task copy", "", "---", true},
		{"labelled", "mid", "### mid", false},
		{"labelled after a task copy", "mid", "### mid", true},
		{"bare", "", "---", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := separatorProject()
			p.Categories()[0].Tasks[1].Title = tc.label
			m := newTestModel(t, p)
			if tc.copiedTaskBefore {
				require.True(t, m.selectTaskIdx(0, 0))
				m.copySelected()
				landWrite(m)
			}
			require.True(t, m.selectSeparator(0, 1))
			require.NotNil(t, m.copySelected())
			assert.Equal(t, tc.text, m.ui.Clipboard.Text)
			landWrite(m)

			require.True(t, m.selectTaskIdx(0, 2))
			m.resolvePaste(clipboardLinesMsg{text: tc.text})

			tasks := m.project.Categories()[0].Tasks
			require.Len(t, tasks, 4)
			assert.True(t, tasks[3].IsSeparator(), "pasted %+v", tasks[3])
			assert.Equal(t, tc.label, tasks[3].Title)
			assert.NotEqual(t, "s1", tasks[3].ID)

			other := newTestModel(t, sampleProject())
			require.True(t, other.selectTaskIdx(0, 0))
			other.resolvePaste(clipboardLinesMsg{text: tc.text})
			got := other.project.Categories()[0].Tasks[1]
			assert.True(t, got.IsSeparator(), "another session pastes %+v", got)
			assert.Equal(t, tc.label, got.Title)
		})
	}
}

func TestCutSelected_SeparatorMovesBackAsSeparator(t *testing.T) {
	for _, tc := range []struct{ name, label, text, status string }{
		{"labelled", "mid", "### mid", `Cut: separator "mid", p moves it here, esc cancels`},
		{"bare", "", "---", "Cut: separator, p moves it here, esc cancels"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := separatorProject()
			p.Categories()[0].Tasks[1].Title = tc.label
			m := newTestModel(t, p)
			require.True(t, m.selectSeparator(0, 1))
			require.NotNil(t, m.cutSelectedTask())
			assert.Equal(t, tc.text, m.ui.Clipboard.Text)
			assert.True(t, m.ui.Clipboard.IsCut)
			assert.True(t, m.isTaskCut("s1"))
			assert.Equal(t, tc.status, m.ui.Screen.StatusMsg)
			landWrite(m)
			before := cloneProject(m.project)

			require.True(t, m.selectTaskIdx(0, 2))
			m.resolvePaste(clipboardLinesMsg{text: tc.text})

			tasks := m.project.Categories()[0].Tasks
			require.Equal(t, []string{"t1", "t2", "s1"}, taskIDs(m.project.Categories()[0]))
			assert.True(t, tasks[2].IsSeparator())
			assert.Equal(t, tc.label, tasks[2].Title)
			assert.Equal(t, "Moved!", m.ui.Screen.StatusMsg)

			m.undo()
			assert.Equal(t, before, m.project)
			assert.True(t, m.isTaskCut("s1"), "undo brings the pending cut back")
		})
	}
}

func TestDeleteSelected_SeparatorPastesBackAsSeparator(t *testing.T) {
	for _, tc := range []struct{ name, label string }{{"labelled", "mid"}, {"bare", ""}} {
		t.Run(tc.name, func(t *testing.T) {
			label := tc.label
			p := separatorProject()
			p.Categories()[0].Tasks[1].Title = label
			m := newTestModel(t, p)
			before := cloneProject(m.project)
			require.True(t, m.selectSeparator(0, 1))
			m.deleteSelected()

			require.Equal(t, []string{"t1", "t2"}, taskIDs(m.project.Categories()[0]))
			require.Len(t, m.ui.Clipboard.Tasks, 1)
			assert.False(t, m.ui.Clipboard.Written, "d writes nothing to the system clipboard")

			require.True(t, m.selectTaskIdx(0, 1))
			assert.Nil(t, m.paste())
			tasks := m.project.Categories()[0].Tasks
			require.Len(t, tasks, 3)
			assert.True(t, tasks[2].IsSeparator(), "pasted %+v", tasks[2])
			assert.Equal(t, label, tasks[2].Title)
			assert.Equal(t, "Pasted!", m.ui.Screen.StatusMsg)

			m.undo()
			m.undo()
			assert.Equal(t, before, m.project)
			assert.True(t, m.ui.Clipboard.empty(), "undoing the delete gives the register back")
		})
	}
}

// Regression: pressing `y` while focused on a description row must copy the
// description body, not an empty string.
func TestCopySelected_CopiesDescriptionBody(t *testing.T) {
	m := newTestModel(t, copyProject())
	// Description rows only exist as navigable positions when expanded.
	m.ui.Screen.ExpandDescriptions = true
	m.rebuildPositions()
	m.ui.Selection.SelectByPredicate(func(p selection.Position) bool {
		return p.Kind == selection.FocusDescription && p.CategoryIndex == 0 && p.TaskIndex == 0
	})

	pos, ok := m.selectedPosition()
	if !ok || pos.Kind != selection.FocusDescription {
		t.Fatalf("expected a focused description row, got %+v ok=%v", pos, ok)
	}
	assert.Equal(t, "the body of alpha", m.copyTextForPosition(pos))

	// A description copy is text-only: it must not stash a paste-able task.
	m.copySelected()
	assert.Empty(t, m.ui.Clipboard.Tasks)
}

func TestClipboardResultMsg_ReportsTheCopy(t *testing.T) {
	cases := []struct {
		name string
		msg  clipboardResultMsg
		want string
	}{
		{"plain", clipboardResultMsg{}, "Copied!"},
		{"labelled", clipboardResultMsg{label: "URL: x"}, "Copied URL: x"},
		{"failure", clipboardResultMsg{err: assert.AnError}, "Copy failed: " + assert.AnError.Error()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestModel(t, copyProject())
			updated, _ := m.Update(tc.msg)
			assert.Equal(t, tc.want, updated.(model).ui.Screen.StatusMsg)
		})
	}
}

func TestCopy_GoesOutAsOSC52ByDefault(t *testing.T) {
	t.Setenv(clipboard.EnvFile, "")
	t.Setenv("PATH", t.TempDir())
	m := newTestModel(t, copyProject())
	require.True(t, m.selectTaskIdx(0, 0))

	cmd := m.copySelected()

	require.NotNil(t, cmd)
	assert.Contains(t, runSequence(t, cmd()), tea.SetClipboard("Alpha\n\nthe body of alpha")())
}

func TestCopy_RunsWlCopyWhenAskedTo(t *testing.T) {
	out := filepath.Join(t.TempDir(), "copied")
	fakeWlCopy(t, "cat > "+out)
	m := newTestModel(t, copyProject())
	require.True(t, m.selectTaskIdx(0, 0))
	require.NoError(t, m.deps.CfgManager.Update(func(cfg *config.Config) { cfg.CopyVia = config.CopyViaWlCopy }))

	msg := m.copySelected()()

	assert.Equal(t, clipboardResultMsg{text: "Alpha\n\nthe body of alpha", ofCopy: true}, msg)
	got, err := os.ReadFile(out)
	require.NoError(t, err)
	assert.Equal(t, "Alpha\n\nthe body of alpha", string(got))
}

func TestCopy_FallsBackToOSC52WithoutWlCopy(t *testing.T) {
	t.Setenv(clipboard.EnvFile, "")
	t.Setenv("PATH", t.TempDir())
	m := newTestModel(t, copyProject())
	require.True(t, m.selectTaskIdx(0, 0))
	require.NoError(t, m.deps.CfgManager.Update(func(cfg *config.Config) { cfg.CopyVia = config.CopyViaWlCopy }))

	msg := m.copySelected()()

	assert.Contains(t, runSequence(t, msg), tea.SetClipboard("Alpha\n\nthe body of alpha")())
}

func runSequence(t *testing.T, msg tea.Msg) []tea.Msg {
	t.Helper()
	v := reflect.ValueOf(msg)
	require.Equal(t, reflect.Slice, v.Kind(), "got %T", msg)
	var msgs []tea.Msg
	for i := range v.Len() {
		msgs = append(msgs, v.Index(i).Interface().(tea.Cmd)())
	}
	return msgs
}

// fakeWlCopy stands body in for wl-copy (pbcopy on macOS), behind a socket name no compositor answers to.
func fakeWlCopy(t *testing.T, body string) {
	t.Helper()
	sh, err := exec.LookPath("sh")
	require.NoError(t, err)
	cat, err := exec.LookPath("cat")
	require.NoError(t, err)
	dir := t.TempDir()
	script := "#!" + sh + "\nPATH=" + filepath.Dir(cat) + "\n" + body + "\n"
	for _, name := range []string{"wl-copy", "pbcopy"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755))
	}
	t.Setenv(clipboard.EnvFile, "")
	t.Setenv("PATH", dir)
	t.Setenv("WAYLAND_DISPLAY", "wayland-test")
}

func TestClipboardFile_CarriesCopiesBothWays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "clipboard")
	t.Setenv(clipboard.EnvFile, path)
	m := newTestModel(t, copyProject())
	require.True(t, m.selectTaskIdx(0, 0))

	send(t, m, m.copySelected()())
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "Alpha\n\nthe body of alpha", string(got))

	require.NoError(t, os.WriteFile(path, []byte("from the browser"), 0o600))
	require.True(t, m.selectTaskIdx(0, 2))
	send(t, m, m.paste()())
	assert.Equal(t, []string{"Alpha", "— divider —", "Bravo", "from the browser"}, taskTitles(m.project.Categories()[0]))
}
