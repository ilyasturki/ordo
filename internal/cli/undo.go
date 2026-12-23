package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
)

func newUndoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "undo",
		Short: "Take back the last change the command line made to a project",
		Long: `Take back the last change an ordo command made to the project, and again to go one further,
up to the last 20. It refuses once anything else has written the project since (the TUI, the app,
sync, a hand edit), so it never drops someone else's change. It puts back the project's file; an
attached image stays on disk, and a link or a config setting is not a change to a project.`,
		Example: `  ordo undo
  ordo undo -p Home`,
		Args:              noArgs,
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			selector, err := writeSelector(nil)
			if err != nil && len(projectNames()) == 0 {
				return errors.New("there is no project: to bring back a deleted one, run `ordo undo -p <name>`")
			}
			if err != nil {
				return err
			}
			store, err := storeFromViper()
			if err != nil {
				return err
			}
			id, err := undoTarget(store, selector)
			if err != nil {
				return err
			}

			named(cmd, store, "")
			undone, err := store.Undo(id)
			name := undone.Project.Name
			if name == "" {
				if p, lerr := store.LoadProject(id); lerr == nil {
					name = p.Name
				} else {
					name = selector
				}
			}
			switch {
			case errors.Is(err, data.ErrNothingToUndo):
				return fmt.Errorf("nothing to undo in project %s: undo only takes back changes made with ordo commands", name)
			case errors.Is(err, data.ErrHistoryUnreadable):
				return fmt.Errorf("nothing to undo in project %s: that change and the older ones stay, as %w", name, err)
			case errors.Is(err, data.ErrChangedSince):
				return fmt.Errorf("project %s was changed by something else after this command line change, so nothing was undone:\n  %s\nUndo would drop that newer change; put this one back by hand", name, undone.What)
			case err != nil:
				return err
			}

			if undone.Removed {
				if mgr, err := stateManagerFromViper(); err == nil && mgr.GetProjectForDir() == id {
					_, _ = mgr.UnlinkDir()
				}
			}
			state := "back as it was"
			if undone.Removed {
				state = "gone again"
			}
			msg := fmt.Sprintf("Project %s is %s, undoing: %s", name, state, oneLine(undone.What, name))
			if undone.Relinked != "" {
				msg += "; " + relinked(store, undone)
			}
			if undone.Stuck != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "ordo: the change is taken back, but its history entry can't be removed: %v\n", undone.Stuck)
			}
			switch {
			case undone.Removed:
				msg += "."
			case undone.Left == 0:
				msg += "; nothing more to undo."
			default:
				msg += fmt.Sprintf("; %d more to undo.", undone.Left)
			}
			writeSuccess(cmd.OutOrStdout(), msg)
			return nil
		},
	}
}

// oneLine folds a success message that listed its rows, one "id  title" a line, under its first.
func oneLine(what, project string) string {
	head, rest, listed := strings.Cut(what, "\n")
	// The line already opens on the project.
	for _, tail := range []string{", in project " + project, " in project " + project} {
		head = strings.Replace(head, tail, "", 1)
	}
	if listed {
		var rows []string
		for _, line := range strings.Split(rest, "\n") {
			line = strings.TrimSpace(line)
			if _, title, ok := strings.Cut(line, "  "); ok {
				line = title
			}
			rows = append(rows, line)
		}
		head = strings.TrimSuffix(head, ":") + ": " + strings.Join(rows, ", ")
	}
	if r := []rune(head); len(r) > undoneMax {
		return string(r[:undoneMax-1]) + "…"
	}
	return strings.TrimSuffix(head, ".")
}

const undoneMax = 200

func relinked(store *data.Store, undone data.Undone) string {
	if undone.Linked == "" {
		return undone.Relinked + " is linked to no project again"
	}
	p, err := store.LoadProject(undone.Linked)
	if err != nil {
		return undone.Relinked + " is linked as it was before"
	}
	return fmt.Sprintf("%s is linked to %s again", undone.Relinked, p.Name)
}

// undoTarget is the ID of the project selector names, a deleted one included.
func undoTarget(store *data.Store, selector string) (string, error) {
	project, err := store.LoadProject(selector)
	if err == nil {
		return project.ID, nil
	}
	if !errors.Is(err, data.ErrProjectNotFound) {
		return "", err
	}
	if id, ok := store.DeletedProject(selector); ok {
		return id, nil
	}
	if domain.ValidateID(selector) == nil && store.HasUndo(selector) {
		return selector, nil
	}
	return "", projectNotFound(selector, err)
}
