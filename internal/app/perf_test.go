package app

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyasturki/ordo/internal/config"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/fsutil"
)

const frameBudget = 16 * time.Millisecond

const slowFsync = 50 * time.Millisecond

// By default a bound is loose enough for a loaded machine and still fails on a cliff; ORDO_PERF=1 asserts the tight one.
func perfBound(loose, tight time.Duration) time.Duration {
	if os.Getenv("ORDO_PERF") != "" {
		return tight
	}
	return loose
}

// sonarSized is the size of the project the slowness was seen on: 15 categories, 420 rows.
func sonarSized(id string) domain.Project {
	return sonarNamed(id, "Perf board")
}

func sonarNamed(id, name string) domain.Project {
	statuses := []string{domain.StatusTodo, domain.StatusInProgress, domain.StatusCompleted, domain.StatusCancelled}
	prios := []string{domain.PriorityLow, domain.PriorityMedium, domain.PriorityHigh}
	p := domain.Project{ID: id, Name: name}
	for c := range 15 {
		cat := domain.Category{ID: fmt.Sprintf("cat%02d", c), Name: fmt.Sprintf("Category number %d", c)}
		parent := ""
		for t := range 28 {
			task := domain.Task{
				ID:       fmt.Sprintf("c%02dt%02d", c, t),
				Title:    fmt.Sprintf("Task %d of category %d, with a title long enough to wrap on a narrow terminal", t, c),
				Status:   statuses[t%len(statuses)],
				Priority: prios[t%len(prios)],
			}
			switch {
			case t%3 == 0:
				parent = task.ID
			default:
				task.ParentID = parent
			}
			if t%5 == 0 {
				task.Description = "A description over two lines.\nThe second one is long enough to wrap across the width of the screen."
			}
			cat.Tasks = append(cat.Tasks, task)
		}
		p.AddCategory(cat)
	}
	return p
}

type perfRun struct {
	t        *testing.T
	m        model
	dir      string
	close    func() error
	worst    time.Duration
	worstKey string
}

func perfDataDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "projects")
	require.NoError(t, data.NewStore(dir).Ensure())
	return dir
}

func importPerfProject(t *testing.T, dataDir string, p domain.Project) domain.Project {
	t.Helper()
	p, err := data.NewStore(dataDir).ImportProject(p)
	require.NoError(t, err)
	return p
}

func startPerf(t *testing.T, dataDir, projectID, workingDir string) *perfRun {
	t.Helper()
	m, closeSession, err := newSession(dataDir, projectID, "", &stubConfigReader{cfg: config.DefaultConfig()}, workingDir, false, "")
	require.NoError(t, err)
	r := &perfRun{t: t, m: m, dir: dataDir, close: closeSession}
	t.Cleanup(func() { _ = r.close() })
	r.update(tea.WindowSizeMsg{Width: 120, Height: 40})
	r.view()
	r.worst = 0
	return r
}

func (r *perfRun) update(msg tea.Msg) time.Duration {
	start := time.Now()
	next, _ := r.m.Update(msg)
	took := time.Since(start)
	switch v := next.(type) {
	case model:
		r.m = v
	case *model:
		r.m = *v
	}
	return took
}

func (r *perfRun) view() time.Duration {
	start := time.Now()
	_ = r.m.View()
	return time.Since(start)
}

func (r *perfRun) press(keys ...string) time.Duration {
	var worst time.Duration
	for _, k := range keys {
		took := r.update(scriptKey(k))
		r.view()
		if took > worst {
			worst = took
		}
		if took > r.worst {
			r.worst, r.worstKey = took, k
		}
	}
	return worst
}

func (r *perfRun) resetWorst() { r.worst, r.worstKey = 0, "" }

var perfActions = []struct {
	name string
	keys []string
}{
	{"fold a parent row", []string{"tab"}},
	{"nest into it", []string{"j", ">"}},
	{"undo the nest", []string{"u"}},
	{"redo the nest", []string{"ctrl+r"}},
	{"fold a category", []string{"}", "tab"}},
	{"unfold it", []string{"tab"}},
	{"fold all", []string{"z", "c"}},
	{"search into a fold", append(append([]string{"/"}, perfTyped("Task 3 of category 7")...), "enter", "esc")},
	{"next match", []string{"n"}},
	{"unfold all", []string{"z", "o"}},
	{"set a filter", []string{"f", "enter", "space", "esc", "esc"}},
	{"clear the filter", []string{"f", "enter", "space", "esc", "esc"}},
	{"filter off", []string{"F"}},
	{"filter on", []string{"F"}},
	{"cycle a status", []string{"space"}},
	{"undo the status", []string{"u"}},
}

func perfTyped(s string) []string {
	keys := make([]string, 0, len(s))
	for _, c := range s {
		keys = append(keys, string(c))
	}
	return keys
}

func TestPerfKeysThresholds(t *testing.T) {
	skipTimingUnderRace(t)
	dataDir := perfDataDir(t)
	p := importPerfProject(t, dataDir, sonarSized("perfboard"))
	r := startPerf(t, dataDir, p.ID, t.TempDir())

	for range 3 {
		for _, k := range []string{"j", "k", "J", "K", "G", "g"} {
			r.press(k)
		}
	}
	r.resetWorst()
	var views []time.Duration
	for range 200 {
		r.press("j")
		views = append(views, r.view())
	}
	for range 200 {
		r.press("k")
	}
	t.Logf("navigation: slowest Update %s on %q", r.worst, r.worstKey)
	assert.Less(t, r.worst, perfBound(250*time.Millisecond, 5*time.Millisecond), "navigation: slowest Update was %s on %q", r.worst, r.worstKey)
	slices.Sort(views)
	t.Logf("median View %s", views[len(views)/2])
	assert.Less(t, views[len(views)/2], perfBound(300*time.Millisecond, 20*time.Millisecond), "median View")

	for _, a := range perfActions {
		took := r.press(a.keys...)
		t.Logf("%s: slowest Update %s", a.name, took)
		assert.Less(t, took, perfBound(time.Second, 100*time.Millisecond), "%s: slowest Update", a.name)
	}
}

func TestPerfSlowFsyncKeepsKeysUnderAFrame(t *testing.T) {
	skipTimingUnderRace(t)
	dataDir := perfDataDir(t)
	p := importPerfProject(t, dataDir, sonarSized("perfboard"))
	r := startPerf(t, dataDir, p.ID, t.TempDir())
	defer fsutil.SetSyncDelay(slowFsync)()

	for round := range 2 {
		for _, a := range perfActions {
			took := r.press(a.keys...)
			t.Logf("round %d, %s: %s", round, a.name, took)
			assert.Less(t, took, perfBound(250*time.Millisecond, frameBudget), "round %d, %s: slowest Update", round, a.name)
		}
	}
	for range 100 {
		r.press("j")
		r.press("k")
	}
	t.Logf("slowest Update %s on %q", r.worst, r.worstKey)
	assert.Less(t, r.worst, perfBound(250*time.Millisecond, frameBudget), "slowest Update was on %q", r.worstKey)
}

func TestPerfCursorFlushNeverBlocksUpdate(t *testing.T) {
	skipTimingUnderRace(t)
	dataDir := perfDataDir(t)
	p := importPerfProject(t, dataDir, sonarSized("perfboard"))
	r := startPerf(t, dataDir, p.ID, t.TempDir())
	defer fsutil.SetSyncDelay(slowFsync)()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		r.press("j")
		time.Sleep(2 * time.Millisecond)
	}
	t.Logf("slowest Update %s on %q", r.worst, r.worstKey)
	assert.Less(t, r.worst, perfBound(250*time.Millisecond, frameBudget), "slowest Update was on %q", r.worstKey)
}

func TestPerfTwoSessionsOneDataDir(t *testing.T) {
	skipTimingUnderRace(t)
	dataDir := perfDataDir(t)
	a := importPerfProject(t, dataDir, sonarNamed("boarda", "Board A"))
	b := importPerfProject(t, dataDir, sonarNamed("boardb", "Board B"))
	one := startPerf(t, dataDir, a.ID, t.TempDir())
	two := startPerf(t, dataDir, b.ID, t.TempDir())
	defer fsutil.SetSyncDelay(slowFsync)()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		one.press("j")
		two.press("j")
		one.update(diskTickMsg{})
		two.update(diskTickMsg{})
		time.Sleep(2 * time.Millisecond)
	}
	one.press("tab")
	two.press("tab")
	t.Logf("slowest Update %s on %q and %s on %q", one.worst, one.worstKey, two.worst, two.worstKey)
	assert.Less(t, one.worst, perfBound(250*time.Millisecond, frameBudget), "first session, slowest Update was on %q", one.worstKey)
	assert.Less(t, two.worst, perfBound(250*time.Millisecond, frameBudget), "second session, slowest Update was on %q", two.worstKey)

	require.NoError(t, one.close())
	require.NoError(t, two.close())
	state := data.NewStateManager(filepath.Dir(dataDir), "")
	require.NoError(t, state.Load())
	assert.False(t, state.GetCursor(a.ID).IsZero(), "first session's cursor survives the second's writes")
	assert.False(t, state.GetCursor(b.ID).IsZero(), "second session's cursor survives the first's writes")
}

func TestPerfStartupWithFiftyProjects(t *testing.T) {
	skipTimingUnderRace(t)
	dataDir := perfDataDir(t)
	var last domain.Project
	for i := range 50 {
		last = importPerfProject(t, dataDir, sonarNamed(fmt.Sprintf("board%02d", i), fmt.Sprintf("Board %d", i)))
	}
	start := time.Now()
	m, closeSession, err := newSession(dataDir, last.ID, "", &stubConfigReader{cfg: config.DefaultConfig()}, t.TempDir(), false, "")
	took := time.Since(start)
	require.NoError(t, err)
	t.Cleanup(func() { _ = closeSession() })
	_ = m
	assert.Less(t, took, 2*time.Second, "newSession with 50 projects")

	picker := time.Now()
	r := &perfRun{t: t, m: m, dir: dataDir, close: closeSession}
	r.update(tea.WindowSizeMsg{Width: 120, Height: 40})
	r.press("ctrl+p")
	require.True(t, r.m.ui.Modes.IsProjectPicker())
	assert.Less(t, time.Since(picker), 2*time.Second, "opening the picker with 50 projects")
}

func TestPerfProjectPickerOpensWithinAFrameOnceWarm(t *testing.T) {
	skipTimingUnderRace(t)
	dataDir := perfDataDir(t)
	var last domain.Project
	for i := range 50 {
		last = importPerfProject(t, dataDir, sonarNamed(fmt.Sprintf("board%02d", i), fmt.Sprintf("Board %d", i)))
	}
	r := startPerf(t, dataDir, last.ID, t.TempDir())

	var worst time.Duration
	for range 5 {
		took := r.update(scriptKey("ctrl+p"))
		worst = max(worst, took)
		require.True(t, r.m.ui.Modes.IsProjectPicker())
		r.update(scriptKey("esc"))
	}
	t.Logf("ctrl+p with 50 projects, slowest Update %s", worst)
	assert.Less(t, worst, perfBound(250*time.Millisecond, frameBudget), "ctrl+p with 50 projects, slowest Update")
}

func TestPerfIdleTick(t *testing.T) {
	skipTimingUnderRace(t)
	dataDir := perfDataDir(t)
	p := importPerfProject(t, dataDir, sonarSized("perfboard"))
	r := startPerf(t, dataDir, p.ID, t.TempDir())

	const ticks = 1000
	start := time.Now()
	for range ticks {
		r.update(diskTickMsg{})
	}
	per := time.Since(start) / ticks
	t.Logf("one idle tick %s", per)
	assert.Less(t, per, perfBound(20*time.Millisecond, 2*time.Millisecond), "one idle tick")
}

func TestPerfReport(t *testing.T) {
	if os.Getenv("ORDO_PERF_REPORT") == "" {
		t.Skip("set ORDO_PERF_REPORT=1 to print the numbers")
	}
	for _, delay := range []time.Duration{0, slowFsync} {
		dataDir := perfDataDir(t)
		p := importPerfProject(t, dataDir, sonarSized("perfboard"))
		r := startPerf(t, dataDir, p.ID, t.TempDir())
		restore := fsutil.SetSyncDelay(delay)
		for _, a := range perfActions {
			t.Logf("fsync %-4s %-18s %8.2f ms", delay, a.name, float64(r.press(a.keys...))/float64(time.Millisecond))
		}
		restore()
	}
}

func TestPerfSwitchProjectAfterSavesLandUnderSlowFsync(t *testing.T) {
	skipTimingUnderRace(t)
	dataDir := perfDataDir(t)
	a := importPerfProject(t, dataDir, sonarNamed("boarda", "Board A"))
	importPerfProject(t, dataDir, sonarNamed("boardb", "Board B"))
	r := startPerf(t, dataDir, a.ID, t.TempDir())
	r.press("space", "j", "space", "tab")
	r.m.deps.Saver.Drain()
	defer fsutil.SetSyncDelay(slowFsync)()

	r.resetWorst()
	r.press("ctrl+p")
	require.True(t, r.m.ui.Modes.IsProjectPicker())
	r.press("j", "enter")
	require.Equal(t, "boardb", r.m.project.ID)
	t.Logf("slowest Update %s on %q", r.worst, r.worstKey)
	assert.Less(t, r.worst, perfBound(250*time.Millisecond, frameBudget), "slowest Update was on %q", r.worstKey)
}

// A switch waits for the open project's queued save: it has to know whether those edits reached the disk before it lets go of them.
func TestPerfLeavingWaitsForTheOpenProjectsSave(t *testing.T) {
	dataDir := perfDataDir(t)
	a := importPerfProject(t, dataDir, sonarNamed("boarda", "Board A"))
	importPerfProject(t, dataDir, sonarNamed("boardb", "Board B"))
	r := startPerf(t, dataDir, a.ID, t.TempDir())
	defer fsutil.SetSyncDelay(slowFsync)()

	r.press("space")
	r.press("ctrl+p")
	took := r.press("j", "enter")
	require.Equal(t, "boardb", r.m.project.ID)
	assert.Less(t, took, 2*time.Second)
	saved, err := data.NewStore(dataDir).LoadProjectByID(a.ID)
	require.NoError(t, err)
	assert.NotEqual(t, sonarSized("x").Categories()[0].Tasks[0].Status, saved.Categories()[0].Tasks[0].Status, "the edit was on disk before the switch finished")
}

func TestPerfOutsideChangeUnderSlowFsync(t *testing.T) {
	skipTimingUnderRace(t)
	dataDir := perfDataDir(t)
	p := importPerfProject(t, dataDir, sonarSized("perfboard"))
	r := startPerf(t, dataDir, p.ID, t.TempDir())
	defer fsutil.SetSyncDelay(slowFsync)()
	r.press("space")

	outside := data.NewStore(dataDir)
	for i := range 3 {
		_, err := outside.WithProjectLocked(p.ID, func(p *domain.Project) error {
			p.Categories()[5].Tasks[1].Title = fmt.Sprintf("Retitled from outside %d", i)
			return nil
		})
		require.NoError(t, err)
		r.resetWorst()
		r.update(diskTickMsg{})
		r.press("j", "space", "j")
		t.Logf("round %d: slowest Update %s on %q", i, r.worst, r.worstKey)
		assert.Less(t, r.worst, perfBound(250*time.Millisecond, frameBudget), "round %d: slowest Update was on %q", i, r.worstKey)
	}
	assert.Contains(t, r.m.project.Categories()[5].Tasks[1].Title, "Retitled from outside")
}

func skipTimingUnderRace(t *testing.T) {
	t.Helper()
	if raceEnabled {
		t.Skip("the race detector slows every Update past the frame budgets")
	}
}

func longDescription(lines int) string {
	var b strings.Builder
	for i := range lines {
		fmt.Fprintf(&b, "Line %d of a long description with a [link](https://example.com/%d), some **bold** words and enough plain text to wrap on a narrow screen.\n", i, i)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func startLongDescriptionEdit(t *testing.T, description string) *perfRun {
	t.Helper()
	dataDir := perfDataDir(t)
	p := sonarSized("perfdesc")
	p.Categories()[0].Tasks[0].Description = description
	p = importPerfProject(t, dataDir, p)
	r := startPerf(t, dataDir, p.ID, t.TempDir())
	r.m.startDescriptionInlineEdit(rowAt(r.m.project, 0, 0))
	require.True(t, r.m.ui.Modes.IsDescriptionEdit())
	r.view()
	return r
}

// The Update of a key is bubbles' textarea redrawing and re-measuring its whole text, which ordo cannot shorten.
// By default the bounds sit between today's cost and the cost before the wrap cache, so a loaded machine passes and a return of the cliff fails; ORDO_PERF=1 asserts the tight bounds.
func TestPerfLongDescriptionKeys(t *testing.T) {
	skipTimingUnderRace(t)
	strict := os.Getenv("ORDO_PERF") != ""
	paragraph := strings.TrimSpace(strings.Repeat("a word of the paragraph ", 750))
	for _, c := range []struct {
		name                       string
		text                       string
		maxUpdate, maxUpdateStrict time.Duration
	}{
		{"1000 lines", longDescription(1000), 300 * time.Millisecond, 100 * time.Millisecond},
		{"3000 lines", longDescription(3000), 1000 * time.Millisecond, 300 * time.Millisecond},
		{"one paragraph of 3000 words", paragraph, 150 * time.Millisecond, 100 * time.Millisecond},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := startLongDescriptionEdit(t, c.text)
			for range 3 {
				r.update(scriptKey("x"))
				r.view()
			}
			update, view := time.Duration(1<<62), time.Duration(1<<62)
			var updates, views time.Duration
			const keys = 10
			for range keys {
				u, v := r.update(scriptKey("x")), r.view()
				update, view = min(update, u), min(view, v)
				updates, views = updates+u, views+v
			}
			t.Logf("%s: Update %s, View %s per key, fastest %s and %s", c.name, updates/keys, views/keys, update, view)
			maxUpdate, maxView := c.maxUpdate, 20*frameBudget
			if strict {
				maxUpdate, maxView = c.maxUpdateStrict, frameBudget
			}
			assert.Less(t, update, maxUpdate, "fastest Update of the keys")
			assert.Less(t, view, maxView, "fastest View of the keys")
		})
	}
}
