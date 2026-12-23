package cli

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/domain"
)

func newWriterRun(t *testing.T) (*scriptRun, string) {
	t.Helper()
	r := &scriptRun{t: t, work: t.TempDir(), seeded: map[string]bool{}}
	r.cwd = r.work
	raw, err := os.ReadFile("testdata/board.json")
	require.NoError(t, err)
	r.seed(string(raw))
	return r, "aaaaaaaa-0000-4000-8000-000000000000"
}

func titles(t *testing.T, r *scriptRun, id string) []string {
	t.Helper()
	p, err := r.store().LoadProjectByID(id)
	require.NoError(t, err)
	var all []string
	for _, row := range p.Tasks {
		all = append(all, row.Title)
	}
	return all
}

func TestWritersAtOnceLoseNothing(t *testing.T) {
	t.Parallel()
	r, id := newWriterRun(t)

	var want []string
	var errs []*bytes.Buffer
	var wait []func() error
	for i := range 8 {
		title := fmt.Sprintf("writer %d", i)
		want = append(want, title)
		cmd := r.command([]string{"task", "add", title, "--top", "-p", "Board"})
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		require.NoError(t, cmd.Start())
		errs, wait = append(errs, &stderr), append(wait, cmd.Wait)
	}
	for i, done := range wait {
		assert.NoError(t, done(), errs[i].String())
	}

	assert.Subset(t, titles(t, r, id), want)
}

func TestAWriteWaitsForTheLockAndReadsWhatItsHolderWrote(t *testing.T) {
	t.Parallel()
	r, id := newWriterRun(t)
	cmd := r.command([]string{"task", "add", "after the lock", "--top", "-p", "Board"})
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	done := make(chan error, 1)

	_, err := r.store().WithProjectLocked(id, func(p *domain.Project) error {
		require.NoError(t, cmd.Start())
		go func() { done <- cmd.Wait() }()
		waitForBlockedLock(t, cmd.Process.Pid, done)
		p.Tasks = append(p.Tasks, domain.Task{ID: "dddddddd-0000-4000-8000-000000000001", Title: "written by the holder", Status: domain.StatusTodo})
		return nil
	})
	require.NoError(t, err)
	select {
	case err := <-done:
		require.NoError(t, err, stderr.String())
	case <-time.After(time.Minute):
		require.NoError(t, syscall.Kill(cmd.Process.Pid, syscall.SIGKILL))
		t.Fatal("the writer never finished")
	}

	all := titles(t, r, id)
	assert.Contains(t, all, "written by the holder")
	assert.Contains(t, all, "after the lock")
}

// waitForBlockedLock returns once the kernel lists pid as waiting for a file lock.
func waitForBlockedLock(t *testing.T, pid int, done <-chan error) {
	t.Helper()
	deadline := time.Now().Add(time.Minute)
	for time.Now().Before(deadline) {
		locks, err := os.ReadFile("/proc/locks")
		require.NoError(t, err)
		if slices.ContainsFunc(strings.Split(string(locks), "\n"), func(line string) bool {
			f := strings.Fields(line)
			return len(f) > 5 && f[1] == "->" && f[5] == fmt.Sprint(pid)
		}) {
			return
		}
		select {
		case err := <-done:
			t.Fatalf("the writer did not wait for the lock: %v", err)
		case <-time.After(time.Millisecond):
		}
	}
	t.Fatal("the writer never asked for the lock")
}
