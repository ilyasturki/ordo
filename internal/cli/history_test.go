package cli

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
)

func TestUndo_AnEntryThatStaysOnFileStillRestores(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root removes from a read-only directory")
	}
	dir := initDefault(t)
	for _, title := range []string{"First", "Second"} {
		out, err := runCLI(t, dir, "task", "add", title, "--top", "--project", "Default")
		require.NoError(t, err, out)
	}
	histories, err := filepath.Glob(filepath.Join(dir, "undo", "*"))
	require.NoError(t, err)
	require.Len(t, histories, 1)
	require.NoError(t, os.Chmod(histories[0], 0o500))
	t.Cleanup(func() { _ = os.Chmod(histories[0], 0o755) })

	out, err := runCLI(t, dir, "undo", "--project", "Default")
	require.NoError(t, err, out)
	assert.Contains(t, out, "Created task: Second")
	assert.Contains(t, out, "history entry can't be removed")

	// The entry left behind is passed over, so the next undo takes back the one before.
	out, err = runCLI(t, dir, "undo", "--project", "Default")
	require.NoError(t, err, out)
	assert.Contains(t, out, "Created task: First")
	assert.Len(t, loadDefault(t, dir).Tasks, 2, "the two categories are left")
}

type answer struct {
	before func()
	text   *strings.Reader
}

func (a *answer) Read(p []byte) (int, error) {
	if a.before != nil {
		a.before()
		a.before = nil
	}
	return a.text.Read(p)
}

// A delete takes what the question named: rows added under the task while it waits call it off.
func TestTaskDelete_RowsAddedWhileItAsksCallItOff(t *testing.T) {
	dir := initDefault(t)
	out, err := runCLI(t, dir, "task", "add", "Parent", "--top", "--project", "Default")
	require.NoError(t, err, out)
	t.Cleanup(viper.Reset)

	viper.Reset()
	cmd := newRootCmd()
	var said strings.Builder
	cmd.SetOut(&said)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--data", dir, "--config", dir, "task", "delete", "Parent", "--project", "Default"})
	cmd.SetIn(&answer{text: strings.NewReader("y\n"), before: func() {
		store := data.NewStore(filepath.Join(dir, "projects"))
		_, err := store.WithProjectLocked(loadDefault(t, dir).ID, func(p *domain.Project) error {
			at := slices.IndexFunc(p.Tasks, func(t domain.Task) bool { return t.Title == "Parent" })
			child := p.Tasks[at]
			child.ID, child.Title, child.ParentID = "0b9d5a4e-0000-4000-8000-000000000001", "Child", child.ID
			p.Tasks = slices.Insert(p.Tasks, at+1, child)
			return nil
		})
		require.NoError(t, err)
	}})

	err = cmd.Execute()
	require.Error(t, err)
	assert.Len(t, loadDefault(t, dir).Tasks, 4, "%v\n%s", err, said.String())
}
