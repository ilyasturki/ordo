package cli

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

const (
	minIDPrefix = 4
	shortIDLen  = 8
	// listedMax is how many names an error lists before it only shows the close ones.
	listedMax = 10
)

var ErrNotFound = errors.New("not found")

// match returns the candidates selector names: by whole ID, else by whole name or ID prefix.
func match(n int, id, name func(int) string, selector string) []int {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return nil
	}
	needle, lower := domain.NormalizeName(selector), strings.ToLower(selector)
	for _, is := range []func(int) bool{
		func(i int) bool { return strings.EqualFold(id(i), selector) },
		// A name that is also the start of another row's ID is ambiguous.
		func(i int) bool {
			return domain.NormalizeName(name(i)) == needle ||
				len(selector) >= minIDPrefix && strings.HasPrefix(strings.ToLower(id(i)), lower)
		},
	} {
		var found []int
		for i := range n {
			if is(i) {
				found = append(found, i)
			}
		}
		if len(found) > 0 {
			return found
		}
	}
	return nil
}

// closeNames is the candidates worth showing for a selector that named none: all when few.
func closeNames(n int, name func(int) string, selector string) []int {
	all := make([]int, n)
	for i := range all {
		all[i] = i
	}
	if n <= listedMax {
		return all
	}
	words := slices.DeleteFunc(strings.Fields(strings.ToLower(selector)), func(w string) bool { return len(w) < 3 })
	whole := strings.ToLower(strings.TrimSpace(selector))
	score := make([]int, n)
	for i := range n {
		title := strings.ToLower(name(i))
		if whole != "" && strings.Contains(title, whole) {
			score[i] = len(words) + 1
			continue
		}
		for _, w := range words {
			if strings.Contains(title, w) {
				score[i]++
			}
		}
	}
	near := slices.DeleteFunc(all, func(i int) bool { return score[i] == 0 })
	slices.SortStableFunc(near, func(a, b int) int { return score[b] - score[a] })
	return near[:min(len(near), listedMax)]
}

// shortID is the shortest prefix of id, 8 characters or more, that no other row shares.
func shortID(p domain.Project, id string) string {
	for n := shortIDLen; n < len(id); n++ {
		prefix := strings.ToLower(id[:n])
		if !slices.ContainsFunc(p.Tasks, func(t domain.Task) bool {
			return t.ID != id && strings.HasPrefix(strings.ToLower(t.ID), prefix)
		}) {
			return id[:n]
		}
	}
	return id
}

type TaskRef struct {
	Task          *domain.Task
	CategoryName  string
	CategoryIndex int
	// TaskIndex is -1 for a top-level row, which Categories holds as the head of its category.
	TaskIndex int
}

func (r TaskRef) Top() bool { return r.TaskIndex < 0 }

func refAt(p domain.Project, i int) TaskRef {
	cats := p.Categories()
	ci := 0
	for ci+1 < len(cats) && cats[ci+1].Index <= i {
		ci++
	}
	cat := cats[ci]
	return TaskRef{Task: &p.Tasks[i], CategoryName: cat.Name, CategoryIndex: ci, TaskIndex: i - cat.Index - 1}
}

// where names the category a row is in, for a listing.
func where(p domain.Project, ref TaskRef) string {
	switch {
	case ref.Top() && ref.Task.IsNote():
		return "(category)"
	case ref.Top() || p.Categories()[ref.CategoryIndex].Loose:
		return "(top level)"
	}
	return ref.CategoryName
}

func rowTable(p domain.Project, rows []int) string {
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	for _, i := range rows {
		t := p.Tasks[i]
		state := t.Status
		if !t.IsTask() {
			state = t.Kind
		}
		fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\n", shortID(p, t.ID), clip(where(p, refAt(p, i))), state, clip(t.Title))
	}
	_ = tw.Flush()
	return strings.TrimRight(b.String(), "\n")
}

// resolveTask is the one row selector names, a note, a separator or a top-level row included.
func resolveTask(p domain.Project, selector string) (TaskRef, error) {
	id := func(i int) string { return p.Tasks[i].ID }
	title := func(i int) string { return p.Tasks[i].Title }
	switch found := match(len(p.Tasks), id, title, selector); len(found) {
	case 1:
		return refAt(p, found[0]), nil
	case 0:
		msg := fmt.Sprintf("task %q %%w%s", clip(selector), inProject(p))
		list := fmt.Sprintf("Run `ordo tasks -p %s -l` to list every row and its ID.", quoteArg(p.Name))
		if near := closeNames(len(p.Tasks), title, selector); len(near) > 0 {
			head := "Close ones:"
			if len(near) == len(p.Tasks) {
				head = "Its rows:"
			}
			list = head + "\n" + rowTable(p, near) + "\n" + list
		}
		return TaskRef{}, notFound(msg, list)
	default:
		matches := make([]Match, len(found))
		for j, i := range found {
			t := p.Tasks[i]
			matches[j] = Match{ID: t.ID, Title: t.Title, Kind: t.Kind, Status: t.Status}
			if ref := refAt(p, i); !ref.Top() && !p.Categories()[ref.CategoryIndex].Loose {
				matches[j].Category = ref.CategoryName
			}
		}
		return TaskRef{}, &ambiguousError{fmt.Sprintf("%d rows match %q%s; pass the ID of the one you mean:\n%s",
			len(found), clip(selector), inProject(p), rowTable(p, found)), matches}
	}
}

// Match is one of the rows a selector named, as a JSON error lists them.
type Match struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Kind     string `json:"kind,omitempty"`
	Status   string `json:"status,omitempty"`
	Category string `json:"category,omitempty"`
}

type ambiguousError struct {
	text    string
	matches []Match
}

func (e *ambiguousError) Error() string { return e.text }

type notFoundError struct{ text string }

func (e *notFoundError) Error() string { return e.text }
func (e *notFoundError) Unwrap() error { return ErrNotFound }

// notFound reads head, whose %w stands for "not found", then the hint on its own lines.
func notFound(head, hint string) error {
	return &notFoundError{strings.Replace(head, "%w", "not found", 1) + "\n" + hint}
}

// locateRow is operations.LocateTask for a top-level row too, which answers task index -1.
func locateRow(project *domain.Project, id string) (catIdx, taskIdx int, err error) {
	i, err := operations.RowIndex(project, id)
	if err != nil {
		return -1, -1, err
	}
	ref := refAt(*project, i)
	return ref.CategoryIndex, ref.TaskIndex, nil
}

// resolveCategory is resolveTask among the categories, then among the other top-level rows. A name
// may hold "/", and `\/` reads as "/" too, as the markdown export writes it.
func resolveCategory(project domain.Project, selector string) (*domain.Category, int, error) {
	cats := project.Categories()
	var real, loose []int
	for i, c := range cats {
		if c.Loose {
			loose = append(loose, i)
		} else {
			real = append(real, i)
		}
	}
	var found []int
	for _, among := range [][]int{real, loose} {
		id := func(i int) string { return cats[among[i]].ID }
		name := func(i int) string { return cats[among[i]].Name }
		at := match(len(among), id, name, selector)
		if len(at) == 0 && strings.Contains(selector, `\/`) {
			at = match(len(among), id, name, domain.UnescapeSlashes(selector))
		}
		for _, i := range at {
			found = append(found, among[i])
		}
		if len(found) > 0 {
			break
		}
	}
	name := func(i int) string { return cats[real[i]].Name }
	switch len(found) {
	case 1:
		return &cats[found[0]], found[0], nil
	case 0:
		list := fmt.Sprintf("Run `ordo categories -p %s` to list them.", quoteArg(project.Name))
		if near := closeNames(len(real), name, selector); len(near) > 0 {
			names := make([]string, len(near))
			for j, i := range near {
				names[j] = asTyped(name(i))
			}
			head := "Close ones: "
			if len(near) == len(real) {
				head = "Categories: "
			}
			list = head + strings.Join(names, ", ")
		}
		return nil, -1, notFound(fmt.Sprintf("category %s %%w%s", asTyped(selector), inProject(project)), list)
	}
	what := "categories"
	lines := make([]string, len(found))
	matches := make([]Match, len(found))
	for j, i := range found {
		c := cats[i]
		if c.Loose {
			what = "rows"
		}
		lines[j] = fmt.Sprintf("  %s  %s  (%d rows)", shortID(project, c.ID), clip(c.Name), len(c.Tasks))
		matches[j] = Match{ID: c.ID, Title: c.Name, Kind: project.Tasks[c.Index].Kind}
	}
	return nil, -1, &ambiguousError{fmt.Sprintf("%d %s match %s%s; pass an ID instead:\n%s",
		len(found), what, asTyped(selector), inProject(project), strings.Join(lines, "\n")), matches}
}

// ownCategory is resolveCategory for a command that acts on the category itself: a top-level task
// is refused, naming the `task` command that does the same to it.
func ownCategory(project domain.Project, selector, instead string) (*domain.Category, int, error) {
	cat, i, err := resolveCategory(project, selector)
	if err != nil || !cat.Loose {
		return cat, i, err
	}
	row := project.Tasks[cat.Index]
	return nil, -1, fmt.Errorf("%s is a top-level %s, not a category: run `ordo task %s -p %s`",
		asTyped(rowTitle(row)), rowNoun(row), fmt.Sprintf(instead, shortID(project, row.ID)), quoteArg(project.Name))
}

// asTyped quotes a category name without %q's escapes, which double the backslash of \/.
func asTyped(name string) string {
	return `"` + clip(name) + `"`
}
