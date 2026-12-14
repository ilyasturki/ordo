package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/ilyasturki/ordo/internal/config"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

// argHint returns a short description of what an argument placeholder accepts,
// or "" if no extra hint is useful.
func argHint(name string) string {
	switch name {
	case "task":
		return "task title or ID (full or 4+ char prefix)"
	case "row":
		return "task or note title, or the ID (full or 4+ char prefix) of a task, a note or a separator"
	case "category":
		return "category name or ID (full or 4+ char prefix)"
	case "project":
		return "project name or ID"
	case "file":
		return "png, jpeg, gif or webp image, or - to read it from stdin"
	}
	return ""
}

// exactArgs validates positional argument count and produces a clearer error
// than cobra.ExactArgs when args are missing or extra. Each name describes the
// expected positional in order, e.g. exactArgs("task", "status").
func exactArgs(names ...string) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) == len(names) {
			return nil
		}
		if len(args) < len(names) {
			missing := names[len(args):]
			placeholders := make([]string, len(missing))
			var hints []string
			for i, n := range missing {
				placeholders[i] = "<" + n + ">"
				if h := argHint(n); h != "" {
					hints = append(hints, "  <"+n+">: "+h)
				}
			}
			msg := fmt.Sprintf("missing argument: %s", strings.Join(placeholders, " "))
			if len(hints) > 0 {
				msg += "\n\n" + strings.Join(hints, "\n")
			}
			msg += "\n\nUsage:\n  " + cmd.UseLine()
			return errors.New(msg)
		}
		return fmt.Errorf("too many arguments: expected %d, got %d\n\nUsage:\n  %s", len(names), len(args), cmd.UseLine())
	}
}

var ErrNotFound = errors.New("not found")

// A folder linked to no project falls back to the first by name; cmd, when set, warns on stderr.
func projectSelector(cmd *cobra.Command, args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	if flag := viper.GetString("project"); flag != "" {
		return flag
	}
	if mgr, err := stateManagerFromViper(); err == nil {
		if id := mgr.GetProjectForDir(); id != "" {
			return id
		}
	}
	if cmd == nil {
		return ""
	}
	store, err := storeFromViper()
	if err != nil {
		return ""
	}
	fallback, err := store.LoadProject("")
	if err != nil {
		return ""
	}
	where, err := os.Getwd()
	if err != nil {
		where = "this folder"
	}
	fmt.Fprintf(cmd.ErrOrStderr(), "ordo: %s is not linked to a project, so this uses %q: pass -p <project>, or run `ordo project link <project>` here\n", where, fallback.Name)
	return fallback.ID
}

// stateManagerFromViper builds a StateManager scoped to the current working
// directory, using the same paths the root command resolves.
func stateManagerFromViper() (*data.StateManager, error) {
	dataDir, err := config.ResolveDataDir(viper.GetString("data"))
	if err != nil {
		return nil, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	mgr := data.NewStateManager(filepath.Dir(dataDir), cwd)
	if err := mgr.Load(); err != nil {
		return nil, err
	}
	return mgr, nil
}

func loadStoreAndProject(selector string) (*data.Store, domain.Project, error) {
	store, err := storeFromViper()
	if err != nil {
		return nil, domain.Project{}, err
	}
	project, err := store.LoadProject(selector)
	if err != nil {
		return nil, domain.Project{}, err
	}
	return store, project, nil
}

func withProject(selector string, fn func(*data.Store, *domain.Project) error) error {
	store, err := storeFromViper()
	if err != nil {
		return err
	}
	// Resolve the (possibly fuzzy) selector to an exact ID first, then load
	// and save under the project flock so a concurrent writer (the TUI, a
	// second CLI) can't clobber our update.
	initial, err := store.LoadProject(selector)
	if err != nil {
		return err
	}
	_, err = store.WithProjectLocked(initial.ID, func(p *domain.Project) error {
		return fn(store, p)
	})
	return err
}

func viewProject(selector string, fn func(domain.Project) error) error {
	_, project, err := loadStoreAndProject(selector)
	if err != nil {
		return err
	}
	return fn(project)
}

type TaskRef struct {
	Task          *domain.Task
	CategoryName  string
	CategoryIndex int
	// TaskIndex is -1 for a top-level row, which Categories holds as the head of its category.
	TaskIndex int
}

func (r TaskRef) Top() bool { return r.TaskIndex < 0 }

// resolveTask also finds a note, a separator or a top-level row, by ID, ID prefix or text.
func resolveTask(project domain.Project, selector string) (TaskRef, error) {
	cIdx, tIdx, err := project.FindTask(selector)
	if err != nil {
		var ok bool
		if cIdx, tIdx, ok = findLine(project, selector); !ok {
			if cIdx, ok = findTop(project, selector); !ok {
				return TaskRef{}, ErrNotFound
			}
			tIdx = -1
		}
	}
	cat := project.Categories()[cIdx]
	row := &project.Tasks[cat.Index]
	if tIdx >= 0 {
		row = &cat.Tasks[tIdx]
	}
	return TaskRef{Task: row, CategoryName: cat.Name, CategoryIndex: cIdx, TaskIndex: tIdx}, nil
}

// locateRow is operations.LocateTask for a top-level row too, which answers task index -1.
func locateRow(project *domain.Project, id string) (catIdx, taskIdx int, err error) {
	if catIdx, taskIdx, err = operations.LocateTask(project, id); err == nil {
		return catIdx, taskIdx, nil
	}
	if i, rerr := operations.RowIndex(project, id); rerr == nil && project.Tasks[i].ParentID == "" {
		for ci, cat := range project.Categories() {
			if cat.Index == i {
				return ci, -1, nil
			}
		}
	}
	return -1, -1, err
}

func findTop(project domain.Project, selector string) (catIdx int, ok bool) {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return -1, false
	}
	needle := domain.NormalizeName(selector)
	lower := strings.ToLower(selector)
	for ci, c := range project.Categories() {
		row := project.Tasks[c.Index]
		if row.ID == selector ||
			(len(selector) >= minIDPrefix && strings.HasPrefix(strings.ToLower(row.ID), lower)) ||
			(row.Title != "" && domain.NormalizeName(row.Title) == needle) {
			return ci, true
		}
	}
	return -1, false
}

func findLine(project domain.Project, selector string) (catIdx, rowIdx int, ok bool) {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return -1, -1, false
	}
	needle := domain.NormalizeName(selector)
	lower := strings.ToLower(selector)
	for ci, c := range project.Categories() {
		for ti, row := range c.Tasks {
			if row.IsTask() {
				continue
			}
			if row.ID == selector ||
				(len(selector) >= minIDPrefix && strings.HasPrefix(strings.ToLower(row.ID), lower)) ||
				(row.Title != "" && domain.NormalizeName(row.Title) == needle) {
				return ci, ti, true
			}
		}
	}
	return -1, -1, false
}

const minIDPrefix = 4

// rowParent is the row t sits under in cat, empty for a row directly under the category's own note.
func rowParent(cat domain.Category, t domain.Task) string {
	if t.ParentID == cat.ID && !cat.Loose {
		return ""
	}
	return t.ParentID
}

func rowNoun(t domain.Task) string {
	switch {
	case t.IsNote():
		return "note"
	case t.IsSeparator():
		return "separator"
	}
	return "task"
}

func rowName(t domain.Task) string {
	if strings.TrimSpace(t.Title) == "" {
		return rowNoun(t)
	}
	return fmt.Sprintf("%s %q", rowNoun(t), t.Title)
}

func parseKind(name string) (string, error) {
	switch name {
	case "", "task":
		return "", nil
	case domain.KindNote, domain.KindSeparator:
		return name, nil
	}
	return "", fmt.Errorf("invalid kind %q: use task, note or separator", name)
}

var errNotATerminal = errors.New("stdin is not a terminal, so nothing can answer the prompt: pass --yes to delete without asking")

// A stdin file that is no terminal is refused, so a script fails instead of hanging.
func confirm(cmd *cobra.Command, question string) (bool, error) {
	in := cmd.InOrStdin()
	if f, ok := in.(*os.File); ok && !term.IsTerminal(f.Fd()) {
		return false, errNotATerminal
	}
	fmt.Fprintf(cmd.ErrOrStderr(), "%s [y/N]: ", question)
	var response string
	_, _ = fmt.Fscanln(in, &response)
	if response != "y" && response != "Y" {
		fmt.Fprintln(cmd.ErrOrStderr(), "Cancelled.")
		return false, nil
	}
	return true, nil
}

func addYesFlag(cmd *cobra.Command, yes *bool) {
	cmd.Flags().BoolVarP(yes, "yes", "y", false, "delete without asking")
	cmd.Flags().BoolVarP(yes, "force", "f", false, "same as --yes")
	_ = cmd.Flags().MarkHidden("force")
}

// resolveCategory tries an ID, a name, then an ID prefix; a name two categories hold is refused.
// A name may hold "/", and `\/` reads as "/" too, as the markdown export writes it.
func resolveCategory(project domain.Project, selector string) (*domain.Category, int, error) {
	cat, idx, err := resolveCategoryAs(project, selector)
	if err != nil && strings.Contains(selector, `\/`) {
		if c, i, e := resolveCategoryAs(project, domain.UnescapeSlashes(selector)); e == nil {
			return c, i, nil
		}
	}
	return cat, idx, err
}

// asTyped quotes a category name without %q's escapes, which double the backslash of \/.
func asTyped(name string) string {
	return `"` + name + `"`
}

func resolveCategoryAs(project domain.Project, selector string) (*domain.Category, int, error) {
	trimmed := strings.TrimSpace(selector)
	notFound := fmt.Errorf("category %s not found", asTyped(selector))
	if trimmed == "" {
		return nil, -1, notFound
	}
	cats := project.Categories()
	for i := range cats {
		if cats[i].ID == trimmed {
			return &cats[i], i, nil
		}
	}

	switch named := nameMatches(project, trimmed); len(named) {
	case 0:
	case 1:
		return &cats[named[0]], named[0], nil
	default:
		ids := make([]string, len(named))
		for j, i := range named {
			ids[j] = cats[i].ID
		}
		return nil, -1, fmt.Errorf("%d categories are named %s; pass an ID instead: %s",
			len(named), asTyped(trimmed), strings.Join(ids, ", "))
	}

	if len(trimmed) >= minIDPrefix {
		for i := range cats {
			if strings.HasPrefix(strings.ToLower(cats[i].ID), strings.ToLower(trimmed)) {
				return &cats[i], i, nil
			}
		}
	}
	return nil, -1, notFound
}

func nameMatches(project domain.Project, name string) []int {
	needle := domain.NormalizeName(name)
	var out []int
	for i, c := range project.Categories() {
		if domain.NormalizeName(c.Name) == needle {
			out = append(out, i)
		}
	}
	return out
}
