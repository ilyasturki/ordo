package cli

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/ilyasturki/ordo/internal/app"
	"github.com/ilyasturki/ordo/internal/config"
	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
	"github.com/ilyasturki/ordo/internal/ui"
)

type pickTarget struct {
	projectID string
	query     string
}

func resolvePick(store *data.Store, name string) (pickTarget, error) {
	if p, err := store.LoadProject(name); err == nil {
		return pickTarget{projectID: p.ID}, nil
	} else if !errors.Is(err, data.ErrProjectNotFound) {
		return pickTarget{}, err
	}
	projects, err := store.ReadableProjects()
	if projects == nil {
		return pickTarget{}, err
	}
	return matchPick(projects, name)
}

func matchPick(projects []domain.Project, name string) (pickTarget, error) {
	name = strings.TrimSpace(name)
	needle := domain.NormalizeName(name)
	var prefix, substring []domain.Project
	for _, p := range projects {
		if strings.HasPrefix(domain.NormalizeName(p.Name), needle) {
			prefix = append(prefix, p)
		}
		if ui.Contains(p.Name, name) {
			substring = append(substring, p)
		}
	}
	for _, found := range [][]domain.Project{prefix, substring} {
		if len(found) == 1 {
			return pickTarget{projectID: found[0].ID}, nil
		}
	}
	switch {
	case len(substring) > 0:
		return pickTarget{query: name}, nil
	case len(prefix) > 0:
		return pickTarget{query: strings.ToLower(name)}, nil
	}
	return pickTarget{}, fmt.Errorf("no project matches %q", name)
}

var errNoProjectName = errors.New("a project needs a name")

func newPickCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "pick [project]",
		Aliases:           []string{"switch"},
		Short:             "Launch the TUI and open the project picker, or the project a name points to",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: completeProjects,
		RunE: func(cmd *cobra.Command, args []string) error {
			configPath, err := config.ResolveConfigPath(viper.GetString("config"))
			if err != nil {
				return err
			}
			cfgManager := config.NewManager(configPath)
			if err := cfgManager.Load(); err != nil {
				return err
			}
			dataDir, err := config.ResolveDataDir(viper.GetString("data"))
			if err != nil {
				return err
			}
			workingDir, err := os.Getwd()
			if err != nil {
				return err
			}
			if len(args) == 1 && strings.TrimSpace(args[0]) != "" {
				target, err := resolvePick(data.NewStore(dataDir), args[0])
				if err != nil {
					return err
				}
				if target.projectID != "" {
					return app.Run(dataDir, target.projectID, "", cfgManager, workingDir, false, "")
				}
				return app.Run(dataDir, viper.GetString("project"), "", cfgManager, workingDir, true, target.query)
			}
			return app.Run(dataDir, viper.GetString("project"), "", cfgManager, workingDir, true, "")
		},
	}
	return cmd
}

func newProjectsCmd() *cobra.Command {
	return newListProjectsCmd("projects", "ps")
}

func newListProjectsCmd(use, alias string) *cobra.Command {
	cmd := &cobra.Command{
		Use:     use,
		Aliases: []string{alias},
		Short:   "List all projects, by group as the picker lists them",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := storeFromViper()
			if err != nil {
				return err
			}
			projects, err := readableProjects(cmd, store)
			if err != nil {
				return err
			}
			return writeProjects(cmd.OutOrStdout(), app.OrderProjects(projects))
		},
	}
	return cmd
}

func newProjectCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "Manage projects",
	}

	cmd.AddCommand(newListProjectsCmd("list", "ls"))
	cmd.AddCommand(newProjectShowCmd())
	cmd.AddCommand(newProjectAddCmd())
	cmd.AddCommand(newProjectEditCmd())
	cmd.AddCommand(newProjectGroupCmd())
	cmd.AddCommand(newProjectPinCmd("pin", true))
	cmd.AddCommand(newProjectPinCmd("unpin", false))
	cmd.AddCommand(newProjectDeleteCmd())
	cmd.AddCommand(newProjectLinkCmd())
	cmd.AddCommand(newProjectUnlinkCmd())

	return cmd
}

func newProjectShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "show [name-or-id]",
		Aliases:           []string{"p"},
		Short:             "Show project details",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: completeProjects,
		RunE: func(cmd *cobra.Command, args []string) error {
			return viewProject(projectSelector(cmd, args), func(project domain.Project) error {
				return writeProjectDetail(cmd.OutOrStdout(), project)
			})
		},
	}
	return cmd
}

func newProjectAddCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "add <name>",
		Aliases: []string{"pa"},
		Short:   "Add a new project",
		Args:    exactArgs("name"),
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := storeFromViper()
			if err != nil {
				return err
			}
			if strings.TrimSpace(args[0]) == "" {
				return errNoProjectName
			}
			named(cmd, store, "Created project: "+args[0])
			project, err := store.CreateProject(args[0])
			if errors.Is(err, data.ErrDuplicateProjectName) && !errors.Is(err, data.ErrNameUnreadable) {
				return fmt.Errorf("%w: link this folder to it with `ordo project link %s`", err, operand(args[0]))
			}
			if err != nil {
				return err
			}
			linked := ""
			if mgr, err := stateManagerFromViper(); err == nil {
				// A link to a project that is gone is no link to keep.
				switch held := mgr.GetProjectForDir(); {
				case held != "" && store.HasProject(held):
					other := held
					if p, err := store.LoadProject(held); err == nil {
						other = p.Name
					}
					linked = fmt.Sprintf("; this folder stays linked to %s: `ordo project link %s` switches it", other, operand(project.Name))
				case mgr.SetProjectForDir(project.ID) == nil:
					linked = ", linked to this folder"
				}
			}
			return writeProjectResult(cmd.OutOrStdout(), project, fmt.Sprintf("Created project: %s (%s)%s", project.Name, project.ID, linked))
		},
	}
	return cmd
}

func newProjectEditCmd() *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:               "edit [name-or-id]",
		Aliases:           []string{"pe"},
		Short:             "Edit project (rename)",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: completeProjects,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("name") {
				return errors.New("nothing to edit: pass --name <new name>")
			}
			if strings.TrimSpace(name) == "" {
				return errNoProjectName
			}
			store, project, err := loadForWrite(args)
			if err != nil {
				return err
			}
			if project.Name == name {
				return writeProjectResult(cmd.OutOrStdout(), project, fmt.Sprintf("Nothing to change: project %s already has that name", name))
			}
			msg := fmt.Sprintf("Renamed project to: %s, was %s", name, project.Name)
			named(cmd, store, msg)
			// RenameProject takes the global lock so the duplicate-name
			// check + save are atomic across processes.
			renamed, err := store.RenameProject(project.ID, name)
			if err != nil {
				return err
			}
			return writeProjectResult(cmd.OutOrStdout(), renamed, msg)
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "new project name")

	return cmd
}

func newProjectGroupCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "group <project> [group]",
		Aliases:           []string{"pg"},
		Short:             "Show a project's group, or set it (\"\" clears it)",
		Args:              atLeast(cobra.RangeArgs(1, 2), "project"),
		ValidArgsFunction: completeProjectThenGroup,
		RunE: func(cmd *cobra.Command, args []string) error {
			store, project, err := loadStoreAndProject(args[0])
			if err != nil {
				return err
			}
			if len(args) == 1 {
				if getOutputFormat() == FormatJSON {
					return writeJSON(cmd.OutOrStdout(), struct {
						Group string `json:"group"`
					}{project.Group})
				}
				if project.Group != "" {
					fmt.Fprintln(cmd.OutOrStdout(), project.Group)
				} else if !isQuiet() {
					fmt.Fprintf(cmd.OutOrStdout(), "%s has no group.\n", project.Name)
				}
				return nil
			}
			return setProject(cmd, store, project.ID, operations.Op{Action: "project.group", Value: args[1]}, "its group")
		},
	}
	return cmd
}

// setProject applies a setting of the project, saying so when it already holds.
func setProject(cmd *cobra.Command, store *data.Store, id string, op operations.Op, setting string) error {
	_, msg, err := write(cmd, store, id, func(p *domain.Project) (string, error) {
		out, err := operations.Apply(p, op)
		if errors.Is(err, operations.ErrNoChange) {
			return fmt.Sprintf("Nothing to change: project %s already has %s set that way", p.Name, setting), errUnchanged
		}
		if err != nil {
			return "", err
		}
		return out.Msg + inProject(*p), nil
	})
	if err != nil {
		return err
	}
	writeSuccess(cmd.OutOrStdout(), msg)
	return nil
}

func newProjectPinCmd(use string, pinned bool) *cobra.Command {
	short := "Pin a project, so it lists first"
	if !pinned {
		short = "Unpin a project"
	}
	return &cobra.Command{
		Use:               use + " <project>",
		Short:             short,
		Args:              exactArgs("project"),
		ValidArgsFunction: completeProjects,
		RunE: func(cmd *cobra.Command, args []string) error {
			store, project, err := loadStoreAndProject(args[0])
			if err != nil {
				return err
			}
			return setProject(cmd, store, project.ID, operations.Op{Action: "project.pin", Value: strconv.FormatBool(pinned)}, "its pin")
		},
	}
}

func newProjectDeleteCmd() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:               "delete [name-or-id]",
		Aliases:           []string{"pd"},
		Short:             "Delete a project",
		Long:              "Delete a project. It asks first, unless --yes; with no terminal to ask on, it refuses. `ordo undo -p <name>` brings it back.",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: completeProjects,
		RunE: func(cmd *cobra.Command, args []string) error {
			store, project, err := loadForWrite(args)
			if err != nil {
				return err
			}

			tasks := taskCount(project.Tasks)
			if !force {
				prompt := fmt.Sprintf("Delete the empty project %q?", project.Name)
				if n := len(project.Tasks); n > 0 {
					prompt = fmt.Sprintf("Delete project %q with its %d row%s?", project.Name, n, plural(n, "", "s"))
				}
				if ok, err := confirm(cmd, prompt); !ok || err != nil {
					return err
				}
			}

			msg := fmt.Sprintf("Deleted project: %s, which was empty", project.Name)
			if n := len(project.Tasks); n > 0 {
				msg = fmt.Sprintf("Deleted project: %s and its %d row%s (%d task%s)",
					project.Name, n, plural(n, "", "s"), tasks, plural(tasks, "", "s"))
			}
			named(cmd, store, msg)
			if err := store.DeleteProject(project.ID); err != nil {
				return err
			}

			writeSuccess(cmd.OutOrStdout(), fmt.Sprintf("%s. `ordo undo -p %s` brings it back.", msg, quoteArg(project.Name)))
			return nil
		},
	}

	addYesFlag(cmd, &force)

	return cmd
}

func newProjectLinkCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "link <project>",
		Aliases:           []string{"pl"},
		Short:             "Link the current directory to a project",
		Args:              exactArgs("project"),
		ValidArgsFunction: completeProjects,
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := storeFromViper()
			if err != nil {
				return err
			}
			project, err := store.LoadProject(args[0])
			if err != nil {
				return projectNotFound(args[0], err)
			}
			mgr, err := stateManagerFromViper()
			if err != nil {
				return err
			}
			if err := mgr.SetProjectForDir(project.ID); err != nil {
				return err
			}
			writeSuccess(cmd.OutOrStdout(), fmt.Sprintf("Linked directory to project: %s", project.Name))
			return nil
		},
	}
	return cmd
}

func newProjectUnlinkCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "unlink",
		Aliases: []string{"pul"},
		Short:   "Remove the link between the current directory and its project",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			mgr, err := stateManagerFromViper()
			if err != nil {
				return err
			}
			prevID, err := mgr.UnlinkDir()
			if err != nil {
				return err
			}
			if prevID == "" {
				writeSuccess(cmd.OutOrStdout(), "No project linked to this directory.")
				return nil
			}
			store, err := storeFromViper()
			if err != nil {
				return err
			}
			name := prevID
			if p, err := store.LoadProject(prevID); err == nil {
				name = p.Name
			}
			writeSuccess(cmd.OutOrStdout(), fmt.Sprintf("Unlinked directory from project: %s", name))
			return nil
		},
	}
	return cmd
}

func storeFromViper() (*data.Store, error) {
	dataDir, err := config.ResolveDataDir(viper.GetString("data"))
	if err != nil {
		return nil, err
	}
	store := data.NewStore(dataDir)
	store.Folder, _ = os.Getwd()
	return store, nil
}
