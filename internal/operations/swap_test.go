package operations_test

import (
	"errors"
	"testing"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

func TestSwapExchangesTheTitleAndTheDescription(t *testing.T) {
	for _, tc := range []struct{ name, title, desc, wantTitle, wantDesc string }{
		{"one line", "Ship it", "Check the ferry times", "Check the ferry times", "Ship it"},
		{"several lines", "Ship it", "Check the ferry times\n\nThe winter timetable starts in May.\n- ask Sam", "Check the ferry times", "Ship it\n\nThe winter timetable starts in May.\n- ask Sam"},
		{"blank lines first", "Ship it", "\n  \n  Check the ferry times  \nthen book", "Check the ferry times", "Ship it\nthen book"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := board(t)
			if _, err := operations.Apply(p, operations.Op{Action: "task.title", IDs: []string{"a"}, Title: tc.title, Base: "a"}); err != nil {
				t.Fatal(err)
			}
			if _, err := operations.Apply(p, operations.Op{Action: "task.description", IDs: []string{"a"}, Text: tc.desc}); err != nil {
				t.Fatal(err)
			}

			if _, err := operations.Apply(p, operations.Op{Action: "task.swap", IDs: []string{"a"}}); err != nil {
				t.Fatal(err)
			}

			got := p.Categories()[0].Tasks[0]
			if got.Title != tc.wantTitle || got.Description != tc.wantDesc {
				t.Fatalf("got %q / %q, want %q / %q", got.Title, got.Description, tc.wantTitle, tc.wantDesc)
			}
		})
	}
}

func TestSwapTwiceGivesBackTheRow(t *testing.T) {
	p := board(t)
	if _, err := operations.Apply(p, operations.Op{Action: "task.description", IDs: []string{"a"}, Text: "first\n\nmore"}); err != nil {
		t.Fatal(err)
	}
	before := p.Categories()[0].Tasks[0]
	for range 2 {
		if _, err := operations.Apply(p, operations.Op{Action: "task.swap", IDs: []string{"a"}}); err != nil {
			t.Fatal(err)
		}
	}
	if got := p.Categories()[0].Tasks[0]; got.Title != before.Title || got.Description != before.Description {
		t.Fatalf("got %q / %q, want %q / %q", got.Title, got.Description, before.Title, before.Description)
	}
}

func TestSwapRefusesAnEmptyDescriptionAndASeparator(t *testing.T) {
	p := board(t)
	if _, err := operations.CreateTask(p, "c1", operations.TaskFields{ID: "s", Kind: domain.KindSeparator}); err != nil {
		t.Fatal(err)
	}
	if _, err := operations.Apply(p, operations.Op{Action: "task.description", IDs: []string{"b"}, Text: " \n "}); err != nil {
		t.Fatal(err)
	}
	before := operations.Clone(*p)
	for _, id := range []string{"a", "b", "s"} {
		_, err := operations.Apply(p, operations.Op{Action: "task.swap", IDs: []string{id}})
		if operations.VerdictOf(err) != operations.Refused {
			t.Errorf("%s: %v, want refused", id, err)
		}
	}
	_, err := operations.Apply(p, operations.Op{Action: "task.swap", IDs: []string{"a"}})
	var r *operations.Refusal
	if !errors.As(err, &r) || r.Msg != "No description to swap with the title" {
		t.Errorf("message: %v", err)
	}
	if plain(t, *p) != plain(t, before) {
		t.Fatal("a refused swap changed the project")
	}
}

func TestSwapQueuesTheTextItLandedOn(t *testing.T) {
	p := board(t)
	if _, err := operations.Apply(p, operations.Op{Action: "task.description", IDs: []string{"a"}, Text: "first\nrest"}); err != nil {
		t.Fatal(err)
	}
	if operations.Replayable("task.swap") {
		t.Fatal("a swap steps from the state it was made on")
	}
	server := operations.Clone(*p)

	_, wire, err := operations.Perform(p, operations.Op{Action: "task.swap", IDs: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	want := operations.Op{Action: "task.text", IDs: []string{"a"}, Title: "first", Text: "a\nrest", Base: "first\nrest", BaseTitle: "a"}
	if wire.Action != want.Action || wire.Title != want.Title || wire.Text != want.Text || wire.Base != want.Base || wire.BaseTitle != want.BaseTitle {
		t.Fatalf("wire %+v, want %+v", wire, want)
	}
	for range 2 {
		if _, err := operations.Apply(&server, wire); err != nil && !errors.Is(err, operations.ErrNoChange) {
			t.Fatal(err)
		}
	}
	if plain(t, server) != plain(t, *p) {
		t.Fatal("the queued op landed elsewhere than the swap")
	}
}

func TestSetTextRefusesADescriptionChangedSince(t *testing.T) {
	p := board(t)
	if _, err := operations.Apply(p, operations.Op{Action: "task.description", IDs: []string{"a"}, Text: "typed elsewhere"}); err != nil {
		t.Fatal(err)
	}
	_, err := operations.Apply(p, operations.Op{Action: "task.text", IDs: []string{"a"}, Title: "first", Text: "a", Base: "first"})
	var c *operations.Conflict
	if !errors.As(err, &c) || c.Theirs != "typed elsewhere" {
		t.Fatalf("got %v, want a conflict", err)
	}
}

func TestSwapKeepsATitleRenamedSince(t *testing.T) {
	p := board(t)
	if _, err := operations.Apply(p, operations.Op{Action: "task.description", IDs: []string{"a"}, Text: "first\nrest"}); err != nil {
		t.Fatal(err)
	}
	server := operations.Clone(*p)
	_, wire, err := operations.Perform(p, operations.Op{Action: "task.swap", IDs: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := operations.Apply(&server, operations.Op{Action: "task.title", IDs: []string{"a"}, Title: "renamed", Base: "a"}); err != nil {
		t.Fatal(err)
	}

	if _, err := operations.Apply(&server, wire); err != nil {
		t.Fatal(err)
	}
	if got := rowOf(&server, "a"); got.Title != "first" || got.Description != "renamed\nrest" {
		t.Fatalf("row = %q / %q, want the swap with the new title heading the description", got.Title, got.Description)
	}
	if _, err := operations.Apply(&server, wire); !errors.Is(err, operations.ErrNoChange) {
		t.Fatalf("a second landing = %v, want ErrNoChange", err)
	}
}

func TestSetTextRefusesATitleRenamedSinceItDoesNotHead(t *testing.T) {
	p := board(t)
	if _, err := operations.Apply(p, operations.Op{Action: "task.title", IDs: []string{"a"}, Title: "renamed", Base: "a"}); err != nil {
		t.Fatal(err)
	}
	op := operations.Op{Action: "task.text", IDs: []string{"a"}, Title: "x", Text: "other\nrest", BaseTitle: "a"}
	if _, err := operations.Apply(p, op); err == nil || operations.VerdictOf(err) != operations.Refused {
		t.Fatalf("got %v, want refused", err)
	}
}
