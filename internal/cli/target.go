package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/ilyasturki/ordo/internal/config"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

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

// namedProject is the project the arguments, -p or the folder's link name, empty when none does.
func namedProject(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	if flag := viper.GetString("project"); flag != "" {
		return flag
	}
	if mgr, err := stateManagerFromViper(); err == nil {
		return mgr.GetProjectForDir()
	}
	return ""
}

// A read in a folder linked to no project takes the first by name; cmd, when set, says so on stderr.
func projectSelector(cmd *cobra.Command, args []string) string {
	if selector := namedProject(args); selector != "" || cmd == nil {
		return selector
	}
	store, err := storeFromViper()
	if err != nil {
		return ""
	}
	fallback, err := store.LoadProject("")
	if err != nil {
		return ""
	}
	fmt.Fprintf(cmd.ErrOrStderr(), "ordo: %s is not linked to a project, so this reads %q: pass -p <project>, or run `ordo project link <project>` here\n", here(), fallback.Name)
	return fallback.ID
}

func here() string {
	if where, err := os.Getwd(); err == nil {
		return where
	}
	return "this folder"
}

// writeSelector refuses to guess which project a write is for.
func writeSelector(args []string) (string, error) {
	if selector := namedProject(args); selector != "" {
		return selector, nil
	}
	names := projectNames()
	if len(names) == 0 {
		return "", errors.New("there is no project yet: run `ordo project add <name>`")
	}
	return "", fmt.Errorf("%s is not linked to a project, so nothing was written: pass -p <project>, or run `ordo project link <project>` here first\nProjects: %s",
		here(), strings.Join(names, ", "))
}

func projectNames() []string {
	store, err := storeFromViper()
	if err != nil {
		return nil
	}
	projects, _ := store.ReadableProjects()
	names := make([]string, len(projects))
	for i, p := range projects {
		names[i] = quoteArg(p.Name)
	}
	return names
}

var plainArg = regexp.MustCompile(`^[\p{L}\p{N}_./:-]+$`)

// quoteArg is s as a shell reads it back, for the commands a message suggests.
func quoteArg(s string) string {
	if plainArg.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// operand is quoteArg for the last argument of a command, which "--" keeps from reading as a flag.
func operand(s string) string {
	if strings.HasPrefix(s, "-") {
		return "-- " + quoteArg(s)
	}
	return quoteArg(s)
}

func inProject(p domain.Project) string { return " in project " + p.Name }

func projectNotFound(selector string, err error) error {
	if !errors.Is(err, data.ErrProjectNotFound) {
		return err
	}
	names := projectNames()
	if len(names) == 0 {
		return fmt.Errorf("%w: there is no project yet: run `ordo project add <name>`", err)
	}
	if selector == "" {
		return err
	}
	if mgr, e := stateManagerFromViper(); e == nil && mgr.GetProjectForDir() == selector {
		return fmt.Errorf("%w: %s is linked to a project that is gone: pass -p <project>, or run `ordo project link <project>` here\nProjects: %s", err, here(), strings.Join(names, ", "))
	}
	return fmt.Errorf("%w: no project is named %q\nProjects: %s%s", err, selector, strings.Join(names, ", "), unreadableNote())
}

// unreadableNote names the project files left out of a list, one of which may be the one asked for.
func unreadableNote() string {
	store, err := storeFromViper()
	if err != nil {
		return ""
	}
	if _, err := store.ReadableProjects(); err != nil {
		return "\nCan't read: " + strings.ReplaceAll(err.Error(), "\n", "\nCan't read: ")
	}
	return ""
}

// readableProjects is every project that reads, saying on stderr which files don't.
func readableProjects(cmd *cobra.Command, store *data.Store) ([]domain.Project, error) {
	projects, err := store.ReadableProjects()
	// With nothing left to list, the files that don't read are the answer.
	if len(projects) == 0 && err != nil {
		return nil, err
	}
	if err != nil {
		for _, line := range strings.Split(err.Error(), "\n") {
			fmt.Fprintf(cmd.ErrOrStderr(), "ordo: left out %s\n", line)
		}
	}
	return projects, nil
}

func loadStoreAndProject(selector string) (*data.Store, domain.Project, error) {
	store, err := storeFromViper()
	if err != nil {
		return nil, domain.Project{}, err
	}
	project, err := store.LoadProject(selector)
	if err != nil {
		return nil, domain.Project{}, projectNotFound(selector, err)
	}
	return store, project, nil
}

func loadForWrite(args []string) (*data.Store, domain.Project, error) {
	selector, err := writeSelector(args)
	if err != nil {
		return nil, domain.Project{}, err
	}
	return loadStoreAndProject(selector)
}

func viewProject(selector string, fn func(domain.Project) error) error {
	_, project, err := loadStoreAndProject(selector)
	if err != nil {
		return err
	}
	return fn(project)
}

// errUnchanged keeps a command that changes nothing from writing the file.
var errUnchanged = errors.New("nothing to change")

// named keeps the store's next writes for `ordo undo` under what, and says when one can't be.
func named(cmd *cobra.Command, store *data.Store, what string) {
	store.Change, store.Command = what, commandLine(cmd)
	store.Unrecorded = func(err error) {
		fmt.Fprintf(cmd.ErrOrStderr(), "ordo: the change is saved, but `ordo undo` can't take it back: %v\n", err)
	}
}

// commandLine is cmd as it was typed, on one line, for `ordo undo` to name.
func commandLine(cmd *cobra.Command) string {
	args := cmd.Flags().Args()
	if cmd.Flags().Lookup("up") != nil {
		// `--up 3` parses as --up=1 and an argument 3.
		if category, flag, n, ok := spacedPlaces(cmd, args); ok {
			args = []string{category}
			defer func(f *pflag.Flag, was string) { _ = f.Value.Set(was) }(cmd.Flags().Lookup(flag), cmd.Flags().Lookup(flag).Value.String())
			_ = cmd.Flags().Lookup(flag).Value.Set(strconv.Itoa(n))
		}
	}
	words := []string{cmd.CommandPath()}
	for _, arg := range args {
		words = append(words, quoteArg(clip(arg)))
	}
	cmd.Flags().Visit(func(f *pflag.Flag) {
		switch {
		case slices.Contains([]string{"config", "data", "project", "json", "quiet", "long"}, f.Name):
		case f.Value.Type() == "bool":
			words = append(words, "--"+f.Name)
		case f.Value.Type() == "stringSlice":
			words = append(words, "--"+f.Name+" "+quoteArg(strings.Trim(f.Value.String(), "[]")))
		default:
			words = append(words, "--"+f.Name+" "+quoteArg(clip(f.Value.String())))
		}
	})
	return strings.ReplaceAll(strings.Join(words, " "), "\n", " ")
}

// write runs fn on the project under its lock. The message fn returns is what `ordo undo` will name.
// fn runs again when the file is swapped under it, so it sets what it captures afresh.
func write(cmd *cobra.Command, store *data.Store, id string, fn func(*domain.Project) (string, error)) (after domain.Project, msg string, err error) {
	named(cmd, store, cmd.CommandPath())
	_, err = store.WithProjectLocked(id, func(p *domain.Project) error {
		had := noteClashes(*p)
		var err error
		msg, err = fn(p)
		if err == nil {
			err = noteClash(*p, had)
		}
		if msg != "" {
			store.Change = msg
		}
		after = operations.Clone(*p)
		return err
	})
	if errors.Is(err, errUnchanged) {
		err = nil
	}
	return after, msg, err
}

// noteClashes is the top-level notes sharing their name with another, keyed by ID and name.
func noteClashes(p domain.Project) map[[2]string]string {
	found := map[[2]string]string{}
	for _, i := range domain.TopLevel(p.Tasks) {
		row := p.Tasks[i]
		if row.IsNote() && domain.NoteNameConflict(p.Tasks, row.Title, row.ID) >= 0 {
			found[[2]string{row.ID, domain.NormalizeName(row.Title)}] = row.Title
		}
	}
	return found
}

// A clash the file already held is let through: refusing it would block every write to the project.
func noteClash(p domain.Project, had map[[2]string]string) error {
	for key, title := range noteClashes(p) {
		if _, ok := had[key]; !ok {
			return fmt.Errorf("a note at the top level is a category, and project %s already has one named %s: pick another name", p.Name, asTyped(title))
		}
	}
	return nil
}

func writeProject(cmd *cobra.Command, fn func(*domain.Project) (string, error)) (domain.Project, string, error) {
	store, project, err := loadForWrite(nil)
	if err != nil {
		return domain.Project{}, "", err
	}
	return write(cmd, store, project.ID, fn)
}
