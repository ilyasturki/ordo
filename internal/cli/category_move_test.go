package cli

import (
	"strings"
	"testing"
)

func TestCategoryMove(t *testing.T) {
	dir := initDefault(t)
	for _, name := range []string{"Docs", "Ops"} {
		if _, err := runCLI(t, dir, "category", "add", name, "--project", "Default"); err != nil {
			t.Fatal(err)
		}
	}
	order := func() string {
		t.Helper()
		return strings.Join(categoryNames(loadDefault(t, dir)), " ")
	}
	for _, step := range []struct {
		args []string
		want string
		says string
	}{
		{[]string{"Ops", "--first"}, "Ops Feature Fix Docs", "Moved category Ops to place 1 of"},
		{[]string{"Ops", "--first"}, "Ops Feature Fix Docs", "Category Ops is already there, at place 1 of"},
		{[]string{"Ops", "--last"}, "Feature Fix Docs Ops", "Moved category Ops"},
		{[]string{"Feature", "--after", "Docs"}, "Fix Docs Feature Ops", "Moved category Feature"},
		{[]string{"Ops", "--before", "Fix"}, "Ops Fix Docs Feature", "Moved category Ops"},
		{[]string{"Feature", "--up=2"}, "Ops Feature Fix Docs", "Moved category Feature"},
		{[]string{"Ops", "--down"}, "Feature Ops Fix Docs", "Moved category Ops"},
		{[]string{"Fix", "--up=9"}, "Fix Feature Ops Docs", "Moved category Fix to place 1 of"},
		{[]string{"Ops", "--down=9"}, "Fix Feature Docs Ops", "Moved category Ops to place 4 of"},
		{[]string{"Ops", "--up", "2"}, "Fix Ops Feature Docs", "Moved category Ops to place 2 of"},
		{[]string{"--down", "2", "Ops"}, "Fix Feature Docs Ops", "Moved category Ops to place 4 of"},
	} {
		out, err := runCLI(t, dir, append([]string{"category", "move", "--project", "Default"}, step.args...)...)
		if err != nil || !strings.Contains(out, step.says) {
			t.Fatalf("category move %v: %v\n%s", step.args, err, out)
		}
		if got := order(); got != step.want {
			t.Fatalf("category move %v:\n got %s\nwant %s", step.args, got, step.want)
		}
	}

	for _, refused := range [][]string{
		{"Ops"},
		{"Ops", "--first", "--last"},
		{"Ops", "--before", "Ops"},
		{"Ops", "--down"},
		{"Fix", "--up=3"},
		{"Docs", "--up=-2"},
		{"Docs", "--down=0"},
		{"Docs", "--down", "0"},
		{"Docs", "--up", "x"},
		{"Docs", "--up", "1", "2"},
		{"Nope", "--first"},
	} {
		before := order()
		if out, err := runCLI(t, dir, append([]string{"category", "move", "--project", "Default"}, refused...)...); err == nil {
			t.Errorf("category move %v went through:\n%s", refused, out)
		}
		if got := order(); got != before {
			t.Fatalf("a refused move changed the order: %s", got)
		}
	}
}

func TestCategorySelectorTakesASlash(t *testing.T) {
	dir := initDefault(t)
	if _, err := runCLI(t, dir, "category", "add", "CI/CD", "--project", "Default"); err != nil {
		t.Fatal(err)
	}
	for _, selector := range []string{`CI\/CD`, "CI/CD"} {
		if out, err := runCLI(t, dir, "task", "add", "Pipeline "+selector, "-C", selector, "--project", "Default"); err != nil {
			t.Fatalf("-C %s: %v\n%s", selector, err, out)
		}
	}
	if got := len(firstCategoryTasks(t, loadDefault(t, dir), "CI/CD")); got != 2 {
		t.Fatalf("CI/CD holds %d tasks", got)
	}
	out, err := runCLI(t, dir, "category", "--help")
	if err != nil || !strings.Contains(out, `-C 'CI\/CD'`) {
		t.Fatalf("help says how to quote it: %v\n%s", err, out)
	}
}
