package core_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/ilyasturki/ordo/internal/operations"
)

func TestATakenCategoryNameAnswersTheNamesThatFreeIt(t *testing.T) {
	s, pid := opened(t)
	add := s.Perform(pid, op(operations.Op{Action: "category.add", Title: "feature"}))
	if add.Status != operations.Refused || add.Clash == nil || add.Queue != nil {
		t.Fatalf("add = %+v", add)
	}
	if c := add.Clash; c.Taken != "c1" || c.This != "feature (2)" || c.Other != "Feature (2)" || c.ShiftUp != nil || c.ShiftDown != nil {
		t.Fatalf("clash = %+v", *c)
	}
	s.Perform(pid, op(operations.Op{Action: "category.add", New: "c2", Title: "Fix"}))
	rename := s.Perform(pid, op(operations.Op{Action: "category.rename", Cat: "c2", Title: "Feature"}))
	if rename.Clash == nil || rename.Clash.Taken != "c1" || rename.Clash.This != "Feature (2)" {
		t.Fatalf("rename = %+v", rename)
	}
	if free := s.Perform(pid, op(operations.Op{Action: "category.add", Title: "Docs"})); free.Clash != nil {
		t.Fatalf("a free name = %+v", free)
	}
}

func TestANumberedClashAnswersTheShifts(t *testing.T) {
	s, pid := opened(t)
	for i, n := range []string{"Sprint 1", "Sprint 2", "Sprint 3"} {
		s.Perform(pid, op(operations.Op{Action: "category.add", New: "s" + string(rune('1'+i)), Title: n}))
	}
	r := s.Perform(pid, op(operations.Op{Action: "category.rename", Cat: "s1", Title: "Sprint 2"}))
	if r.Clash == nil || len(r.Clash.ShiftUp) != 3 {
		t.Fatalf("rename = %+v", r)
	}
	if last := r.Clash.ShiftUp[2]; last.Cat != "s1" || last.To != "Sprint 2" {
		t.Fatalf("the edited one goes last: %+v", r.Clash.ShiftUp)
	}
	if first := r.Clash.ShiftUp[0]; first.Cat != "s3" || first.To != "Sprint 4" {
		t.Fatalf("the last holder goes first: %+v", r.Clash.ShiftUp)
	}
	raw, _ := json.Marshal(r.Clash)
	if !strings.Contains(string(raw), `"shift_up":[{"cat":"s3","from":"Sprint 3","to":"Sprint 4"}`) {
		t.Fatalf("wire = %s", raw)
	}
}
