package cli

import (
	"strings"
	"testing"
)

func TestCategoryPlaceCountsOnlyListedCategories(t *testing.T) {
	dir := initDefault(t)
	run := func(args ...string) string {
		t.Helper()
		out, err := runCLI(t, dir, append(args, "--project", "Default")...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return out
	}
	for _, title := range []string{"loose one", "loose two"} {
		run("task", "add", title, "-C", "Fix")
		run("task", "move", title, "--top")
	}
	if n := len(loadDefault(t, dir).Categories()); n < 3 {
		t.Fatalf("no loose rows: %d categories", n)
	}
	if out := run("category", "add", "Home", "--last"); !strings.Contains(out, "3 of 3, below Fix") {
		t.Fatalf("want the three listed categories counted:\n%s", out)
	}
	out := run("category", "add", "Work", "--last", "-j")
	if !strings.Contains(out, `"position": 4`) || !strings.Contains(out, `"count": 4`) {
		t.Fatalf("want position 4 of 4:\n%s", out)
	}
}

func TestCategoryAddPlacesAndSaysWhere(t *testing.T) {
	dir := initDefault(t)
	order := func() string {
		t.Helper()
		return strings.Join(categoryNames(loadDefault(t, dir)), " | ")
	}
	add := func(args ...string) string {
		t.Helper()
		out, err := runCLI(t, dir, append([]string{"category", "add", "--project", "Default"}, args...)...)
		if err != nil {
			t.Fatalf("category add %v: %v\n%s", args, err, out)
		}
		return out
	}
	for _, step := range []struct {
		args []string
		says string
		want string
	}{
		{[]string{"dispatch 1"}, "3 of 3, below Fix", "Feature | Fix | dispatch 1"},
		{[]string{"dispatch 2"}, "3 of 4, between Fix and dispatch 1", "Feature | Fix | dispatch 2 | dispatch 1"},
		{[]string{"ideas"}, "3 of 5, between Fix and dispatch 2", "Feature | Fix | ideas | dispatch 2 | dispatch 1"},
		{[]string{"top", "--first"}, "1 of 6, above Feature", "top | Feature | Fix | ideas | dispatch 2 | dispatch 1"},
		{[]string{"end", "--last"}, "7 of 7, below dispatch 1", "top | Feature | Fix | ideas | dispatch 2 | dispatch 1 | end"},
		{[]string{"a", "--before", "ideas"}, "4 of 8, between Fix and ideas", "top | Feature | Fix | a | ideas | dispatch 2 | dispatch 1 | end"},
		{[]string{"b", "--after", "a"}, "5 of 9, between a and ideas", "top | Feature | Fix | a | b | ideas | dispatch 2 | dispatch 1 | end"},
	} {
		if out := add(step.args...); !strings.Contains(out, step.says) {
			t.Fatalf("category add %v: want %q in\n%s", step.args, step.says, out)
		}
		if got := order(); got != step.want {
			t.Fatalf("category add %v:\n got %s\nwant %s", step.args, got, step.want)
		}
	}

	out := add("dispatch 3", "-j")
	for _, field := range []string{`"position": 7`, `"count": 10`, `"above": "dispatch 2"`, `"below": "ideas"`} {
		if !strings.Contains(out, field) {
			t.Errorf("want %s in\n%s", field, out)
		}
	}

	before := order()
	for _, refused := range [][]string{
		{"x", "--before", "nope"},
		{"x", "--first", "--last"},
		{"ideas"},
	} {
		if out, err := runCLI(t, dir, append([]string{"category", "add", "--project", "Default"}, refused...)...); err == nil {
			t.Errorf("category add %v went through:\n%s", refused, out)
		}
		if got := order(); got != before {
			t.Errorf("category add %v changed the order: %s", refused, got)
		}
	}
}
