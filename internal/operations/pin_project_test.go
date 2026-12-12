package operations_test

import (
	"reflect"
	"testing"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

func pinProject(value string) operations.Op {
	return operations.Op{Action: "project.pin", Value: value}
}

func TestProjectPinSetsAndClearsKeepingTheStamp(t *testing.T) {
	p := board(t)
	p.UpdatedAt = "2026-01-02T03:04:05Z"
	out, err := operations.Apply(p, pinProject("true"))
	if err != nil || !p.Pinned || out.Msg != "Pinned “Test”" {
		t.Fatalf("pin: pinned %v, msg %q, err %v", p.Pinned, out.Msg, err)
	}
	if p.UpdatedAt != "2026-01-02T03:04:05Z" {
		t.Fatalf("a pin restamped the project: %s", p.UpdatedAt)
	}
	if _, err := operations.Apply(p, pinProject("true")); err != operations.ErrNoChange {
		t.Fatalf("pinning twice: %v", err)
	}
	out, err = operations.Apply(p, pinProject("false"))
	if err != nil || p.Pinned || out.Msg != "Unpinned “Test”" {
		t.Fatalf("unpin: pinned %v, msg %q, err %v", p.Pinned, out.Msg, err)
	}
	if _, err := operations.Apply(p, pinProject("maybe")); err == nil {
		t.Fatal("a pin to maybe applied")
	}
}

func TestUndoOfProjectPin(t *testing.T) {
	before := domain.Project{ID: "p1", Name: "Ferry"}
	after := before
	after.Pinned = true
	got := operations.Undo(before, after, pinProject("true"))
	if len(got) != 1 || !reflect.DeepEqual(got[0], pinProject("false")) {
		t.Fatalf("undo: %+v", got)
	}
	got = operations.Undo(after, before, pinProject("false"))
	if len(got) != 1 || !reflect.DeepEqual(got[0], pinProject("true")) {
		t.Fatalf("undo of an unpin: %+v", got)
	}
}
