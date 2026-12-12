package data

import (
	"slices"
	"testing"
	"time"

	"github.com/ilyasturki/ordo/internal/fsutil"
)

const writerFrame = 16 * time.Millisecond

func writerManager(t *testing.T) (*StateManager, string) {
	t.Helper()
	dir := stateDirWithP1(t)
	m := newLoadedStateManager(t, dir, "")
	m.StartWriter()
	t.Cleanup(m.Close)
	return m, dir
}

func within(t *testing.T, what string, f func()) {
	t.Helper()
	start := time.Now()
	f()
	if d := time.Since(start); d > writerFrame {
		t.Errorf("%s took %v, over a frame", what, d)
	}
}

func TestQueuedViewWritesReturnAtOnceAndReadBack(t *testing.T) {
	m, dir := writerManager(t)
	defer fsutil.SetSyncDelay(150 * time.Millisecond)()

	within(t, "SetFoldedCategories", func() { _ = m.SetFoldedCategories("p1", []string{"a", "b"}) })
	within(t, "SetFilter", func() { _ = m.SetFilter("p1", Filter{Statuses: []string{"todo"}}) })
	within(t, "SetCursor", func() { _ = m.SetCursor("p1", Cursor{Kind: "task", TaskID: "t1"}) })
	within(t, "SetLastOpened", func() { _ = m.SetLastOpened("p1", "2026-01-02T03:04:05Z") })

	if got := m.GetFoldedCategories("p1"); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("folds read back before landing: %v", got)
	}
	if got := m.GetFilter("p1"); !slices.Equal(got.Statuses, []string{"todo"}) {
		t.Errorf("filter read back before landing: %v", got)
	}
	if got := m.GetCursor("p1"); got.TaskID != "t1" {
		t.Errorf("cursor read back before landing: %v", got)
	}
	if got := m.GetLastOpened()["p1"]; got != "2026-01-02T03:04:05Z" {
		t.Errorf("last opened read back before landing: %q", got)
	}
	within(t, "ViewChanged", func() { m.ViewChanged("p1") })

	other := newLoadedStateManager(t, dir, "")
	if got := other.GetFoldedCategories("p1"); len(got) != 0 {
		t.Errorf("the fold was on disk before the writer ran: %v", got)
	}

	m.Flush()
	if got := other.GetFoldedCategories("p1"); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("folds after Flush: %v", got)
	}
	if got := other.GetFilter("p1"); !slices.Equal(got.Statuses, []string{"todo"}) {
		t.Errorf("filter after Flush: %v", got)
	}
	if got := other.GetCursor("p1"); got.TaskID != "t1" {
		t.Errorf("cursor after Flush: %v", got)
	}
}

func TestQueuedWritesKeepTheLastValueAndTheirOrder(t *testing.T) {
	m, dir := writerManager(t)
	defer fsutil.SetSyncDelay(30 * time.Millisecond)()

	for i := range 20 {
		_ = m.SetFoldedCategories("p1", []string{string(rune('a' + i))})
		_ = m.SetCursor("p1", Cursor{Kind: "task", TaskID: string(rune('a' + i))})
	}
	_ = m.SetFilter("p1", Filter{Statuses: []string{"todo"}})
	_ = m.SetFilter("p1", Filter{})
	_ = m.SetCursor("p1", Cursor{Kind: "task", TaskID: "gone"})
	_ = m.DeleteCursor("p1")
	m.Flush()

	fresh := newLoadedStateManager(t, dir, "")
	if got := fresh.GetFoldedCategories("p1"); !slices.Equal(got, []string{"t"}) {
		t.Errorf("folds: %v", got)
	}
	if got := fresh.GetFilter("p1"); !got.IsZero() {
		t.Errorf("the filter set then cleared is back: %v", got)
	}
	if got := fresh.GetCursor("p1"); !got.IsZero() {
		t.Errorf("the cursor set then deleted is back: %v", got)
	}
}

func TestQueuedFoldAndFilterOfOneProjectBothLand(t *testing.T) {
	m, dir := writerManager(t)
	defer fsutil.SetSyncDelay(30 * time.Millisecond)()

	_ = m.SetFoldedCategories("p1", []string{"a"})
	_ = m.SetFilter("p1", Filter{Statuses: []string{"todo"}})
	m.Flush()

	fresh := newLoadedStateManager(t, dir, "")
	if got := fresh.GetFoldedCategories("p1"); !slices.Equal(got, []string{"a"}) {
		t.Errorf("folds: %v", got)
	}
	if got := fresh.GetFilter("p1"); !slices.Equal(got.Statuses, []string{"todo"}) {
		t.Errorf("filter: %v", got)
	}
}

func TestCloseLandsWhatIsQueuedAndLaterWritesGoStraightThrough(t *testing.T) {
	m, dir := writerManager(t)
	defer fsutil.SetSyncDelay(60 * time.Millisecond)()

	_ = m.SetFoldedCategories("p1", []string{"a"})
	_ = m.SetCursor("p1", Cursor{Kind: "task", TaskID: "t1"})
	m.Close()

	fresh := newLoadedStateManager(t, dir, "")
	if got := fresh.GetFoldedCategories("p1"); !slices.Equal(got, []string{"a"}) {
		t.Errorf("folds after Close: %v", got)
	}
	if got := fresh.GetCursor("p1"); got.TaskID != "t1" {
		t.Errorf("cursor after Close: %v", got)
	}

	_ = m.SetFoldedCategories("p1", []string{"z"})
	if got := newLoadedStateManager(t, dir, "").GetFoldedCategories("p1"); !slices.Equal(got, []string{"z"}) {
		t.Errorf("a write after Close did not land at once: %v", got)
	}
	m.Close()
}

func TestQueuedWritesKeepWhatAnotherProcessWroteBefore(t *testing.T) {
	m, dir := writerManager(t)
	other := newLoadedStateManager(t, dir, "")
	defer fsutil.SetSyncDelay(30 * time.Millisecond)()

	_ = other.SetLastOpened("p1", "2026-01-02T03:04:05Z")
	_ = m.SetCursor("p1", Cursor{Kind: "task", TaskID: "mine"})
	m.Flush()

	fresh := newLoadedStateManager(t, dir, "")
	if got := fresh.GetCursor("p1"); got.TaskID != "mine" {
		t.Errorf("cursor: %v", got)
	}
	if got := fresh.GetLastOpened()["p1"]; got != "2026-01-02T03:04:05Z" {
		t.Errorf("the other process's write was dropped: %q", got)
	}
}
