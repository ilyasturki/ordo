package app

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/config"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/fsutil"
)

func TestQuitLandsTheQueuedViewAndCursor(t *testing.T) {
	for _, quitKey := range []string{"q", "ctrl+c"} {
		t.Run(quitKey, func(t *testing.T) {
			dataDir := perfDataDir(t)
			p := importPerfProject(t, dataDir, sonarSized("perfboard"))
			r := startPerf(t, dataDir, p.ID, t.TempDir())
			defer fsutil.SetSyncDelay(slowFsync)()

			r.press("tab", "j", "j", "f", "enter", "space", "esc", "esc")
			next, cmd := r.m.Update(scriptKey(quitKey))
			r.keep(next)
			require.NotNil(t, cmd)
			require.IsType(t, tea.QuitMsg{}, cmd())
			require.NoError(t, r.close())

			state := data.NewStateManager(filepath.Dir(dataDir), "")
			assert.Equal(t, []string{"c00t00"}, state.GetFoldedCategories(p.ID), "the fold")
			assert.NotEmpty(t, state.GetFilter(p.ID).Statuses, "the filter")
			assert.Equal(t, "task", state.GetCursor(p.ID).Kind, "the cursor")
			assert.NotEmpty(t, state.GetCursor(p.ID).TaskID, "the cursor's row")
		})
	}
}

func (r *perfRun) keep(next tea.Model) {
	switch v := next.(type) {
	case model:
		r.m = v
	case *model:
		r.m = *v
	}
}

// TestRunHelper is the ordo process TestSignalsLandTheQueuedWrites starts: Run on a
// data dir, with slow fsyncs, reading keys from a pipe.
func TestRunHelper(t *testing.T) {
	dir := os.Getenv("ORDO_RUN_HELPER")
	if dir == "" {
		t.Skip("started by TestSignalsLandTheQueuedWrites")
	}
	delay, _ := time.ParseDuration(os.Getenv("ORDO_RUN_HELPER_DELAY"))
	fsutil.SetSyncDelay(delay)
	runOptions = []tea.ProgramOption{tea.WithInput(os.Stdin), tea.WithOutput(os.Stdout), tea.WithWindowSize(120, 40)}
	err := Run(filepath.Join(dir, "projects"), os.Getenv("ORDO_RUN_HELPER_PROJECT"), "", &stubConfigReader{cfg: config.DefaultConfig()}, dir, false, "")
	if err != nil {
		os.Stderr.WriteString("run: " + err.Error() + "\n")
	}
	os.Exit(0)
}

// lockedBuffer is what the helper's output lands in while the test polls it.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestSignalsLandTheQueuedWrites(t *testing.T) {
	cases := []struct {
		name string
		end  func(t *testing.T, cmd *exec.Cmd, stdin io.Writer)
	}{
		{"SIGTERM", func(t *testing.T, cmd *exec.Cmd, _ io.Writer) {
			require.NoError(t, cmd.Process.Signal(syscall.SIGTERM))
		}},
		{"SIGHUP", func(t *testing.T, cmd *exec.Cmd, _ io.Writer) { require.NoError(t, cmd.Process.Signal(syscall.SIGHUP)) }},
		{"SIGINT", func(t *testing.T, cmd *exec.Cmd, _ io.Writer) { require.NoError(t, cmd.Process.Signal(syscall.SIGINT)) }},
		{"two signals", func(t *testing.T, cmd *exec.Cmd, _ io.Writer) {
			require.NoError(t, cmd.Process.Signal(syscall.SIGTERM))
			time.Sleep(100 * time.Millisecond)
			require.NoError(t, cmd.Process.Signal(syscall.SIGHUP))
			require.NoError(t, cmd.Process.Signal(syscall.SIGTERM))
		}},
		{"q", func(t *testing.T, _ *exec.Cmd, stdin io.Writer) {
			_, err := stdin.Write([]byte("q"))
			require.NoError(t, err)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dataDir := perfDataDir(t)
			p := importPerfProject(t, dataDir, sonarSized("perfboard"))
			root := filepath.Dir(dataDir)

			cmd := exec.Command(os.Args[0], "-test.run=^TestRunHelper$", "-test.v")
			cmd.Env = append(os.Environ(), "ORDO_RUN_HELPER="+root, "ORDO_RUN_HELPER_PROJECT="+p.ID, "ORDO_RUN_HELPER_DELAY=400ms")
			stdin, err := cmd.StdinPipe()
			require.NoError(t, err)
			out := &lockedBuffer{}
			cmd.Stdout, cmd.Stderr = out, out
			require.NoError(t, cmd.Start())
			exited := make(chan error, 1)
			go func() { exited <- cmd.Wait() }()
			t.Cleanup(func() { _ = cmd.Process.Kill() })

			require.Eventually(t, func() bool { return bytes.Contains([]byte(out.String()), []byte("Category number 0")) },
				10*time.Second, 20*time.Millisecond, "the first frame: %s", out.String())
			_, err = stdin.Write([]byte("\tjj"))
			require.NoError(t, err)

			// The temp file exists while the writer sleeps in its first fsync: the fold is on its way and not yet on disk.
			viewTmp := filepath.Join(dataDir, p.ID+".view.json.tmp")
			require.Eventually(t, func() bool { _, err := os.Stat(viewTmp); return err == nil },
				10*time.Second, 5*time.Millisecond, "the fold's write starting: %s", out.String())
			_, err = os.Stat(filepath.Join(dataDir, p.ID+".view.json"))
			require.Error(t, err, "the view file is not there yet")

			c.end(t, cmd, stdin)
			select {
			case <-exited:
			case <-time.After(20 * time.Second):
				t.Fatalf("ordo did not exit: %s", out.String())
			}

			state := data.NewStateManager(root, "")
			assert.Equal(t, []string{"c00t00"}, state.GetFoldedCategories(p.ID), "the fold")
		})
	}
}
