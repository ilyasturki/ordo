package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

func newTasksCmd() *cobra.Command {
	var (
		status   string
		category string
		priority string
	)

	cmd := &cobra.Command{
		Use:     "tasks",
		Aliases: []string{"ts"},
		Short:   "List tasks, notes and separators",
		Long: `List the rows of every category: tasks, notes and separators, each under the row that holds it.

With --status or --priority only the matching tasks list, with the rows they sit under so the tree
reads right; -j leaves those rows out.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if status != "" {
				if err := domain.ValidateStatus(status); err != nil {
					return err
				}
			}
			wanted, err := parsePriority(priority)
			if err != nil {
				return err
			}
			filtered := status != "" || priority != ""

			return viewProject(projectSelector(cmd, nil), func(project domain.Project) error {
				lo, hi := 0, len(project.Categories())
				if category != "" {
					_, idx, err := resolveCategory(project, category)
					if err != nil {
						return err
					}
					lo, hi = idx, idx+1
				}
				var tasks []TaskListItem
				for ci := lo; ci < hi; ci++ {
					cat := project.Categories()[ci]
					rows, name := cat.Tasks, cat.Name
					if cat.Loose {
						rows, name = project.Tasks[cat.Index:cat.Index+1+len(cat.Tasks)], "Untitled"
					}
					depths := domain.Depths(rows)
					shown := make([]bool, len(rows))
					context := make([]bool, len(rows))
					for ti, row := range rows {
						if filtered && (!row.IsTask() ||
							(status != "" && row.Status != status) ||
							(priority != "" && row.Priority != wanted)) {
							continue
						}
						shown[ti] = true
						for p := domain.ParentIndex(rows, ti); p >= 0 && !shown[p]; p = domain.ParentIndex(rows, p) {
							shown[p], context[p] = true, true
						}
					}
					for ti, row := range rows {
						if !shown[ti] {
							continue
						}
						tasks = append(tasks, TaskListItem{
							ID:       row.ID,
							ParentID: rowParent(cat, row),
							Kind:     row.Kind,
							Title:    row.Title,
							Status:   row.Status,
							Priority: rowPriority(row),
							Category: name,
							TagColor: row.TagColor,
							Depth:    depths[ti],
							Context:  context[ti],
						})
					}
				}

				return writeTaskList(cmd.OutOrStdout(), tasks)
			})
		},
	}

	cmd.Flags().StringVarP(&status, "status", "s", "", "only tasks with this status (todo, in_progress, completed, cancelled)")
	cmd.Flags().StringVarP(&category, "category", "C", "", "only this category: name or ID")
	cmd.Flags().StringVar(&priority, "priority", "", "only tasks with this priority (critical, high, medium, low, trivial)")

	_ = cmd.RegisterFlagCompletionFunc("status", completeStatuses)
	_ = cmd.RegisterFlagCompletionFunc("category", completeCategories)
	_ = cmd.RegisterFlagCompletionFunc("priority", completePriorities)

	return cmd
}

const taskIdentifierHelp = "The <task> argument accepts a task title or ID (full or 4+ char prefix). A note answers to its text or ID, and a separator to its label or ID. A top-level row, task or note, answers the same way."

const subCategoryHelp = `A task or a note that holds rows is what a sub-category was: "ordo task add --parent <id>" adds a row under it, "ordo task move <row> --parent <id>" moves one there, and "ordo task edit <id> --kind note" turns a task into a note heading.`

func newTaskCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "task",
		Short: "Manage tasks, notes and separators",
		Long:  "Manage the rows of a project: tasks, notes and separators.\n\n" + subCategoryHelp + "\n\n" + taskIdentifierHelp,
	}

	cmd.AddCommand(newTaskShowCmd())
	cmd.AddCommand(newTaskAddCmd())
	cmd.AddCommand(newTaskEditCmd())
	cmd.AddCommand(newTaskDeleteCmd())
	cmd.AddCommand(newTaskStatusCmd())
	cmd.AddCommand(newTaskPriorityCmd())
	cmd.AddCommand(newTaskMoveCmd())
	cmd.AddCommand(newTaskAttachCmd())

	return cmd
}

func newTaskShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "show <task>",
		Aliases:           []string{"t"},
		Short:             "Show a task, a note or a separator",
		Long:              "Show a row's details.\n\n" + taskIdentifierHelp,
		Args:              exactArgs("task"),
		ValidArgsFunction: completeTasks,
		RunE: func(cmd *cobra.Command, args []string) error {
			images, err := attachmentStore()
			if err != nil {
				return err
			}
			return viewProject(projectSelector(cmd, nil), func(project domain.Project) error {
				ref, err := resolveTask(project, args[0])
				if err != nil {
					return fmt.Errorf("task %q not found", args[0])
				}
				return writeTaskDetail(cmd.OutOrStdout(), project, ref.CategoryIndex, ref.TaskIndex, images)
			})
		},
	}
	return cmd
}

func rowMessage(verb string, row domain.Task) string {
	if strings.TrimSpace(row.Title) == "" {
		return verb + " " + rowNoun(row)
	}
	return fmt.Sprintf("%s %s: %s", verb, rowNoun(row), row.Title)
}

func newTaskAddCmd() *cobra.Command {
	var (
		categoryName string
		parent       string
		priority     string
		description  string
		kind         string
	)

	cmd := &cobra.Command{
		Use:     "add <title>",
		Aliases: []string{"ta"},
		Short:   "Add a task, a note or a separator",
		Long: `Add a task to a category, or with --parent under a task or a note.
--kind note adds a note, and --kind separator a separator, whose label may be left out.

` + subCategoryHelp + "\n\n" + categoryIdentifierHelp,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			k, err := parseKind(kind)
			if err != nil {
				return err
			}
			title := ""
			if len(args) == 1 {
				title = args[0]
			}
			if k != domain.KindSeparator {
				if len(args) == 0 {
					return exactArgs("title")(cmd, args)
				}
				if strings.TrimSpace(title) == "" {
					return errors.New("title is required")
				}
			}
			if strings.TrimSpace(categoryName) == "" && strings.TrimSpace(parent) == "" {
				return errors.New("--category is required")
			}
			switch {
			case k != "" && priority != "":
				return fmt.Errorf("a %s has no priority", k)
			case k == domain.KindSeparator && description != "":
				return errors.New("a separator has no description")
			case k == domain.KindSeparator && parent != "":
				return errors.New("a separator can't go under a row: pass --category alone")
			}

			level, err := parsePriority(priority)
			if err != nil {
				return err
			}

			var created domain.Task
			var after domain.Project
			err = withProject(projectSelector(cmd, nil), func(_ *data.Store, project *domain.Project) error {
				catID, parentID, err := taskDestination(*project, categoryName, parent)
				if err != nil {
					return err
				}
				created, err = operations.CreateTask(project, catID, operations.TaskFields{
					Title:       title,
					Priority:    level,
					Description: description,
					ParentID:    parentID,
					Kind:        k,
				})
				after = operations.Clone(*project)
				return err
			})
			if err != nil {
				return err
			}
			return writeRowResult(cmd.OutOrStdout(), after, created.ID, fmt.Sprintf("%s (%s)", rowMessage("Created", created), created.ID))
		},
	}

	cmd.Flags().StringVarP(&categoryName, "category", "C", "", "category: name or ID (required without --parent)")
	cmd.Flags().StringVar(&parent, "parent", "", "add it under this task or note: title or ID")
	cmd.Flags().StringVar(&priority, "priority", "", "priority: critical|high|medium|low|trivial")
	cmd.Flags().StringVar(&description, "description", "", "description, may span several lines")
	cmd.Flags().StringVar(&kind, "kind", "task", "task, note or separator")

	_ = cmd.RegisterFlagCompletionFunc("category", completeCategories)
	_ = cmd.RegisterFlagCompletionFunc("parent", completeParents)
	_ = cmd.RegisterFlagCompletionFunc("priority", completePriorities)
	_ = cmd.RegisterFlagCompletionFunc("kind", completeKinds)

	return cmd
}

func taskDestination(project domain.Project, categoryName, parent string) (catID, parentID string, err error) {
	if parent == "" {
		cat, _, err := resolveCategory(project, categoryName)
		if err != nil {
			return "", "", err
		}
		return cat.ID, "", nil
	}
	var ref TaskRef
	if strings.TrimSpace(categoryName) != "" {
		named, ni, err := resolveCategory(project, categoryName)
		if err != nil {
			return "", "", err
		}
		scoped := domain.Project{Tasks: domain.Rows([]domain.Category{*named})}
		if ref, err = resolveTask(scoped, parent); err != nil {
			if other, err := resolveTask(project, parent); err == nil {
				return "", "", fmt.Errorf("task %q is in category %s, not %s", other.Task.Title, asTyped(other.CategoryName), asTyped(categoryName))
			}
			return "", "", fmt.Errorf("task %q not found", parent)
		}
		ref.CategoryIndex = ni
	} else if ref, err = resolveTask(project, parent); err != nil {
		return "", "", fmt.Errorf("task %q not found", parent)
	}
	if !ref.Task.Nests() {
		return "", "", errors.New("a separator holds no rows: pass a task or a note to --parent")
	}
	return project.Categories()[ref.CategoryIndex].ID, ref.Task.ID, nil
}

func newTaskEditCmd() *cobra.Command {
	var (
		title       string
		priority    string
		description string
		kind        string
	)

	cmd := &cobra.Command{
		Use:     "edit <task>",
		Aliases: []string{"te"},
		Short:   "Edit a task, a note or a separator",
		Long: `Edit a task, a note or a separator.

--kind note turns a task into a note and --kind task a note into a task, each keeping its
description and the rows under it; a separator stays a separator. --title "" clears a separator's
label.

` + taskIdentifierHelp,
		Args:              exactArgs("task"),
		ValidArgsFunction: completeTasks,
		RunE: func(cmd *cobra.Command, args []string) error {
			var id string
			var after domain.Project
			err := withProject(projectSelector(cmd, nil), func(_ *data.Store, project *domain.Project) error {
				ref, err := resolveTask(*project, args[0])
				if err != nil {
					return fmt.Errorf("task %q not found", args[0])
				}
				id = ref.Task.ID
				target := ref.Task.Kind
				if cmd.Flags().Changed("kind") {
					if target, err = parseKind(kind); err != nil {
						return err
					}
					if target != ref.Task.Kind && (target == domain.KindSeparator || ref.Task.IsSeparator()) {
						return errors.New("a task and a note turn into each other, but a separator stays a separator")
					}
				}
				if target != "" && priority != "" {
					return fmt.Errorf("a %s has no priority", target)
				}
				if target != ref.Task.Kind {
					if _, err := operations.Apply(project, operations.Op{Action: "task.kind", IDs: []string{id}, Value: target}); err != nil {
						return err
					}
				}

				var u operations.TaskUpdate
				if cmd.Flags().Changed("title") {
					u.Title = &title
				}
				if priority != "" {
					level, err := parsePriority(priority)
					if err != nil {
						return err
					}
					u.Priority = &level
				}
				if cmd.Flags().Changed("description") {
					u.Description = &description
				}
				if _, err := operations.UpdateTask(project, "", id, u); err != nil && !errors.Is(err, operations.ErrNoChange) {
					return err
				}
				after = operations.Clone(*project)
				return nil
			})
			if err != nil {
				return err
			}
			i, err := operations.RowIndex(&after, id)
			if err != nil {
				return err
			}
			return writeRowResult(cmd.OutOrStdout(), after, id, rowMessage("Updated", after.Tasks[i]))
		},
	}

	cmd.Flags().StringVarP(&title, "title", "t", "", `new title, or a separator's label ("" clears it)`)
	cmd.Flags().StringVar(&priority, "priority", "", "priority: critical|high|medium|low|trivial")
	cmd.Flags().StringVar(&description, "description", "", `new description, "" clears it`)
	cmd.Flags().StringVar(&kind, "kind", "", "task or note: turn one into the other")

	_ = cmd.RegisterFlagCompletionFunc("priority", completePriorities)
	_ = cmd.RegisterFlagCompletionFunc("kind", completeKinds)

	return cmd
}

func newTaskDeleteCmd() *cobra.Command {
	var yes bool

	cmd := &cobra.Command{
		Use:               "delete <task>",
		Aliases:           []string{"td"},
		Short:             "Delete a task, a note or a separator",
		Long:              "Delete a row, with the rows under it. It asks first, unless --yes; with no terminal to ask on, it refuses.\n\n" + taskIdentifierHelp,
		Args:              exactArgs("task"),
		ValidArgsFunction: completeTasks,
		RunE: func(cmd *cobra.Command, args []string) error {
			store, project, err := loadStoreAndProject(projectSelector(cmd, nil))
			if err != nil {
				return err
			}

			ref, err := resolveTask(project, args[0])
			if err != nil {
				return fmt.Errorf("task %q not found", args[0])
			}

			subtasks := rowsUnder(project, ref)
			if !yes {
				what := rowName(*ref.Task)
				if subtasks > 0 {
					what += fmt.Sprintf(" and the %d row%s under it", subtasks, plural(subtasks, "", "s"))
				}
				if ok, err := confirm(cmd, "Delete "+what+"?"); !ok || err != nil {
					return err
				}
			}

			deleted := *ref.Task
			// Re-resolve under the project flock so a concurrent writer can't
			// shift indices between the prompt and the actual delete.
			_, err = store.WithProjectLocked(project.ID, func(p *domain.Project) error {
				r, err := resolveTask(*p, args[0])
				if err != nil {
					return fmt.Errorf("task %q not found", args[0])
				}
				if !yes && rowsUnder(*p, r) > subtasks {
					return fmt.Errorf("%s gained rows under it since the prompt; re-run with --yes to confirm", rowName(*r.Task))
				}
				if r.Top() {
					return p.RemoveCategory(r.CategoryIndex)
				}
				p.RemoveTaskBlock(r.CategoryIndex, r.TaskIndex)
				return nil
			})
			if err != nil {
				return err
			}

			writeSuccess(cmd.OutOrStdout(), rowMessage("Deleted", deleted))
			return nil
		},
	}

	addYesFlag(cmd, &yes)

	return cmd
}

func newTaskStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "status <task> <status>",
		Aliases: []string{"tst"},
		Short:   "Update task status",
		Long:    "Update task status.\n\n" + taskIdentifierHelp,
		Args:    exactArgs("task", "status"),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) == 0 {
				return completeTasks(cmd, args, toComplete)
			}
			return completeStatuses(cmd, args, toComplete)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			selector := args[0]
			status := args[1]

			if err := domain.ValidateStatus(status); err != nil {
				return err
			}

			var task domain.Task
			var after domain.Project
			err := withProject(projectSelector(cmd, nil), func(_ *data.Store, project *domain.Project) error {
				ref, err := resolveTask(*project, selector)
				if err != nil {
					return fmt.Errorf("task %q not found", selector)
				}
				if !ref.Task.IsTask() {
					return fmt.Errorf("a %s has no status", rowNoun(*ref.Task))
				}
				row := ref.Task
				if err := row.SetStatus(status); err != nil {
					return err
				}
				task, after = *row, operations.Clone(*project)
				return nil
			})
			if err != nil {
				return err
			}
			return writeRowResult(cmd.OutOrStdout(), after, task.ID, fmt.Sprintf("Updated task %s to %s", task.Title, status))
		},
	}
	return cmd
}

func newTaskPriorityCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "priority <task> <priority>",
		Aliases: []string{"tp"},
		Short:   "Update task priority",
		Long:    "Update task priority.\n\n" + taskIdentifierHelp,
		Args:    exactArgs("task", "priority"),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) == 0 {
				return completeTasks(cmd, args, toComplete)
			}
			return completePriorities(cmd, args, toComplete)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			selector := args[0]
			priority, err := parsePriority(args[1])
			if err != nil {
				return err
			}

			var task domain.Task
			var after domain.Project
			err = withProject(projectSelector(cmd, nil), func(_ *data.Store, project *domain.Project) error {
				ref, err := resolveTask(*project, selector)
				if err != nil {
					return fmt.Errorf("task %q not found", selector)
				}
				if !ref.Task.IsTask() {
					return fmt.Errorf("a %s has no priority", rowNoun(*ref.Task))
				}
				row := ref.Task
				if err := row.SetPriority(priority); err != nil {
					return err
				}
				task, after = *row, operations.Clone(*project)
				return nil
			})
			if err != nil {
				return err
			}
			return writeRowResult(cmd.OutOrStdout(), after, task.ID, fmt.Sprintf("Updated task %s priority to %s", task.Title, priorityName(priority)))
		},
	}
	return cmd
}

// parsePriority reads a priority flag or argument; "none" names medium, as older builds called it.
func parsePriority(name string) (string, error) {
	if name == "none" {
		return domain.PriorityMedium, nil
	}
	if err := domain.ValidatePriority(name); err != nil {
		return "", err
	}
	return domain.CanonicalPriority(name), nil
}

func newTaskMoveCmd() *cobra.Command {
	var (
		parent string
		top    bool
		before string
		after  string
	)

	cmd := &cobra.Command{
		Use:     "move <task> [category]",
		Aliases: []string{"tm"},
		Short:   "Move a row to another category, under another row, or beside one",
		Long: `Move a task, a note or a separator with the rows under it:
  ordo task move <task> <category>         last in that category, at the top level
  ordo task move <task> --parent <row>     last under that task or note, in any category
  ordo task move <task> --top              out of every row it sits under, right after them; a row directly under a top-level note leaves the note, to the top level of the project
  ordo task move <task> --before <row>     just above that row, at its level
  ordo task move <task> --after <row>      just below that row and the rows under it, at its level

` + subCategoryHelp + "\n\n" + taskIdentifierHelp + "\n" + categoryIdentifierHelp,
		Args: cobra.RangeArgs(1, 2),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) == 0 {
				return completeTasks(cmd, args, toComplete)
			}
			return completeCategories(cmd, args, toComplete)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			selector := args[0]
			placed := 0
			for _, set := range []bool{parent != "", top, before != "", after != ""} {
				if set {
					placed++
				}
			}
			switch {
			case placed > 1:
				return errors.New("pass one of --parent, --top, --before and --after")
			case placed == 0 && len(args) < 2:
				return exactArgs("task", "category")(cmd, args)
			case len(args) == 2 && placed == 1 && !top:
				return errors.New("--parent, --before and --after find the category themselves: leave it out")
			}

			var moved domain.Task
			var msg string
			var result domain.Project
			err := withProject(projectSelector(cmd, nil), func(_ *data.Store, project *domain.Project) error {
				ref, err := resolveTask(*project, selector)
				if err != nil {
					return fmt.Errorf("task %q not found", selector)
				}
				moved = *ref.Task
				if placed == 0 {
					_, dstCatIdx, err := resolveCategory(*project, args[1])
					if err != nil {
						return err
					}
					switch {
					case ref.Top():
						if err := moveTopInto(project, moved, dstCatIdx, &msg); err != nil {
							return err
						}
					case ref.CategoryIndex == dstCatIdx:
						return fmt.Errorf("task is already in category %s", asTyped(args[1]))
					default:
						if err := project.MoveTask(ref.CategoryIndex, ref.TaskIndex, dstCatIdx); err != nil {
							return err
						}
						msg = fmt.Sprintf("Moved %s %s to %s", rowNoun(moved), moved.Title, project.Categories()[dstCatIdx].Name)
					}
				} else {
					op, where, err := placeOp(*project, ref, parent, top, before, after, args[1:])
					if err != nil {
						return err
					}
					_, err = operations.Apply(project, op)
					switch {
					case errors.Is(err, operations.ErrNoChange):
						msg = fmt.Sprintf("%s is already %s", rowName(moved), where)
					case err != nil:
						return err
					default:
						msg = rowMessage("Moved", moved) + " " + where
					}
				}
				result = operations.Clone(*project)
				return nil
			})
			if err != nil {
				return err
			}
			return writeRowResult(cmd.OutOrStdout(), result, moved.ID, strings.TrimSpace(msg))
		},
	}

	cmd.Flags().StringVar(&parent, "parent", "", "move it under this task or note: title or ID")
	cmd.Flags().BoolVar(&top, "top", false, "take it out of the rows it sits under")
	cmd.Flags().StringVar(&before, "before", "", "move it just above this row: title or ID")
	cmd.Flags().StringVar(&after, "after", "", "move it just below this row: title or ID")

	_ = cmd.RegisterFlagCompletionFunc("parent", completeParents)
	_ = cmd.RegisterFlagCompletionFunc("before", completeTasks)
	_ = cmd.RegisterFlagCompletionFunc("after", completeTasks)

	return cmd
}

// rowsUnder counts the rows a row holds, at every depth.
func rowsUnder(project domain.Project, ref TaskRef) int {
	cat := project.Categories()[ref.CategoryIndex]
	if ref.Top() {
		return len(cat.Tasks)
	}
	return domain.DescendantCount(cat.Tasks, ref.TaskIndex)
}

// moveTopInto puts a top-level row, with its rows, last under the top-level row at dst.
func moveTopInto(project *domain.Project, moved domain.Task, dst int, msg *string) error {
	cat := project.Categories()[dst]
	if cat.ID == moved.ID {
		return errors.New("a row can't move relative to itself")
	}
	op := operations.Op{Action: "task.place", IDs: []string{moved.ID}, Cat: cat.ID}
	if _, err := operations.Apply(project, op); err != nil {
		return err
	}
	*msg = fmt.Sprintf("Moved %s %s to %s", rowNoun(moved), moved.Title, cat.Name)
	return nil
}

func placeOp(project domain.Project, ref TaskRef, parent string, top bool, before, after string, category []string) (operations.Op, string, error) {
	op := operations.Op{Action: "task.place", IDs: []string{ref.Task.ID}, Cat: project.Categories()[ref.CategoryIndex].ID}
	anchor := func(selector string) (TaskRef, error) {
		a, err := resolveTask(project, selector)
		switch {
		case err != nil:
			return a, fmt.Errorf("task %q not found", selector)
		case a.Task.ID == ref.Task.ID:
			return a, errors.New("a row can't move relative to itself")
		case ref.Task.IsSeparator() && rowParent(project.Categories()[a.CategoryIndex], *a.Task) != "":
			return a, errors.New("a separator stays at the top level of its category")
		}
		if a.Top() {
			op.Cat, op.Parent = "", ""
			return a, nil
		}
		op.Cat, op.Parent = project.Categories()[a.CategoryIndex].ID, rowParent(project.Categories()[a.CategoryIndex], *a.Task)
		return a, nil
	}
	switch {
	case parent != "":
		if ref.Task.IsSeparator() {
			return op, "", errors.New("a separator stays at the top level of its category")
		}
		p, err := anchor(parent)
		if err != nil {
			return op, "", err
		}
		if !p.Task.Nests() {
			return op, "", errors.New("a separator holds no rows: pass a task or a note to --parent")
		}
		if p.Top() {
			op.Cat = p.Task.ID
		}
		op.Parent = p.Task.ID
		return op, "under " + p.Task.Title, nil
	case before != "":
		b, err := anchor(before)
		if err != nil {
			return op, "", err
		}
		op.Before = b.Task.ID
		return op, "above " + rowName(*b.Task), nil
	case after != "":
		a, err := anchor(after)
		if err != nil {
			return op, "", err
		}
		tasks, at := project.Categories()[a.CategoryIndex].Tasks, a.TaskIndex
		if a.Top() {
			tasks, at = project.Tasks, project.Categories()[a.CategoryIndex].Index
		}
		if end := domain.BlockEnd(tasks, at); end < len(tasks) && tasks[end].ParentID == a.Task.ParentID {
			op.Before = tasks[end].ID
		}
		return op, "below " + rowName(*a.Task), nil
	}
	if len(category) > 0 {
		cat, _, err := resolveCategory(project, category[0])
		if err != nil {
			return op, "", err
		}
		op.Cat = cat.ID
		return op, "at the top level of " + cat.Name, nil
	}
	cat := project.Categories()[ref.CategoryIndex]
	if ref.Top() {
		return op, "", fmt.Errorf("%s is already at the top level", rowName(*ref.Task))
	}
	tasks := cat.Tasks
	root := domain.RootIndex(tasks, ref.TaskIndex)
	if root == ref.TaskIndex {
		op.Cat = ""
		if end := domain.BlockEnd(project.Tasks, cat.Index); end < len(project.Tasks) {
			op.Before = project.Tasks[end].ID
		}
		return op, "out of " + rowName(project.Tasks[cat.Index]) + ", at the top level", nil
	}
	if end := domain.BlockEnd(tasks, root); end < len(tasks) {
		op.Before = tasks[end].ID
	}
	return op, "at the top level, below " + rowName(tasks[root]), nil
}
