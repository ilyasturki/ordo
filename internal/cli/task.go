package cli

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

func newTasksCmd() *cobra.Command {
	var (
		statuses []string
		category string
		priority string
		search   string
		open     bool
		full     bool
	)

	cmd := &cobra.Command{
		Use:     "tasks",
		Aliases: []string{"ts"},
		Short:   "List tasks, notes and separators",
		Long: `List the rows of every category: tasks, notes and separators, each under the row that holds it.

With --open, --status or --priority only the matching tasks list, and with --search the rows that hold
every word in their title or description, case aside. The rows they sit under list too so the tree
reads right; -j leaves those out. -l adds each row's ID, which every <task> argument takes.
A title longer than 100 characters is cut; --full and -j print it whole.`,
		Example: `  ordo tasks --open
  ordo tasks -s completed,cancelled -C "dispatch 6"
  ordo tasks --search "login form" -l`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if open && cmd.Flags().Changed("status") {
				return errors.New("pass --open or --status, not both")
			}
			if open {
				statuses = []string{domain.StatusTodo, domain.StatusInProgress}
			}
			for _, status := range statuses {
				if err := checkStatus(status); err != nil {
					return err
				}
			}
			wanted, err := parsePriority(priority)
			if err != nil {
				return err
			}
			words := strings.Fields(strings.ToLower(search))
			if cmd.Flags().Changed("search") && len(words) == 0 {
				return errors.New("--search takes the words to look for")
			}
			var keep func(domain.Task) bool
			if len(statuses) > 0 || priority != "" || len(words) > 0 {
				keep = func(row domain.Task) bool {
					if (len(statuses) > 0 || priority != "") && !row.IsTask() {
						return false
					}
					text := strings.ToLower(row.Title + "\n" + row.Description)
					return (len(statuses) == 0 || slices.Contains(statuses, row.Status)) &&
						(priority == "" || row.Priority == wanted) &&
						!slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(text, w) })
				}
			}

			return viewProject(projectSelector(cmd, nil), func(project domain.Project) error {
				lo, hi := 0, len(project.Categories())
				if category != "" {
					_, idx, err := resolveCategory(project, category)
					if err != nil {
						return err
					}
					lo, hi = idx, idx+1
				}
				rows := listRows(project, lo, hi, keep)
				if len(rows) == 0 && (category != "" || keep != nil) && getOutputFormat() != FormatJSON && !isQuiet() {
					what := "No tasks found"
					if keep != nil {
						what = "No tasks match " + filterFlags(cmd)
					}
					if category != "" {
						what += " under " + asTyped(clip(project.Categories()[lo].Name))
					}
					_, err := fmt.Fprintf(cmd.OutOrStdout(), "%s%s.\n", what, inProject(project))
					return err
				}
				return writeTaskList(cmd.OutOrStdout(), project, rows, full)
			})
		},
	}

	cmd.Flags().StringSliceVarP(&statuses, "status", "s", nil, "only tasks with one of these statuses: todo,in_progress,completed,cancelled")
	cmd.Flags().BoolVar(&open, "open", false, "only open tasks: todo and in_progress")
	cmd.Flags().StringVarP(&category, "category", "C", "", "only this category: name or ID")
	cmd.Flags().StringVar(&priority, "priority", "", "only tasks with this priority (critical, high, medium, low, trivial)")
	cmd.Flags().StringVar(&search, "search", "", "only rows holding these words in their title or description")
	cmd.Flags().BoolVar(&full, "full", false, "print long titles whole")

	_ = cmd.RegisterFlagCompletionFunc("status", completeStatusList)
	_ = cmd.RegisterFlagCompletionFunc("category", completeCategories)
	_ = cmd.RegisterFlagCompletionFunc("priority", completePriorities)
	_ = cmd.RegisterFlagCompletionFunc("search", cobra.NoFileCompletions)

	return cmd
}

// filterFlags is the search and filters of a `tasks` line, as typed.
func filterFlags(cmd *cobra.Command) string {
	var flags []string
	for _, name := range []string{"search", "open", "status", "priority"} {
		f := cmd.Flags().Lookup(name)
		switch {
		case !f.Changed:
		case f.Value.Type() == "bool":
			flags = append(flags, "--"+name)
		default:
			value := f.Value.String()
			if f.Value.Type() == "stringSlice" {
				value = strings.Trim(value, "[]")
			}
			flags = append(flags, "--"+name+" "+quoteArg(clip(value)))
		}
	}
	return strings.Join(flags, " ")
}

// listRows is the rows of categories [lo, hi) that keep takes, all when nil, with the rows they sit under.
func listRows(project domain.Project, lo, hi int, keep func(domain.Task) bool) []TaskListItem {
	var tasks []TaskListItem
	for ci := lo; ci < hi; ci++ {
		cat := project.Categories()[ci]
		rows, name := cat.Tasks, cat.Name
		if cat.Loose {
			rows, name = project.Tasks[cat.Index:cat.Index+1+len(cat.Tasks)], ""
		}
		depths := domain.Depths(rows)
		shown := make([]bool, len(rows))
		context := make([]bool, len(rows))
		for ti, row := range rows {
			if keep != nil && !keep(row) {
				continue
			}
			shown[ti], context[ti] = true, false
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
	return tasks
}

func checkStatus(status string) error {
	if domain.ValidateStatus(status) != nil {
		return fmt.Errorf("invalid status %q: use todo, in_progress, completed or cancelled", clip(status))
	}
	return nil
}

const taskIdentifierHelp = "The <task> argument takes a row's whole ID, its whole title or the start of its ID (4+ characters). " +
	"A note answers to its text and a separator to its label. When several rows answer, nothing is written and their IDs are listed."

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
					return err
				}
				return writeTaskDetail(cmd.OutOrStdout(), project, ref.CategoryIndex, ref.TaskIndex, images)
			})
		},
	}
	return cmd
}

// rowLabel is a row as a message names it: `task: Title (1a2b3c4d)`.
func rowLabel(p domain.Project, row domain.Task) string {
	if strings.TrimSpace(row.Title) == "" {
		return fmt.Sprintf("%s (%s)", rowNoun(row), shortID(p, row.ID))
	}
	return fmt.Sprintf("%s: %s (%s)", rowNoun(row), clip(row.Title), shortID(p, row.ID))
}

type addFlags struct {
	category, parent, before, after string
	priority, description, kind     string
	top, first                      bool
}

// addPlace is where new rows go: in cat ("" the top level) under parent, above the row before when set.
// rank says "first" or "last" in the answer, and beside has it name the rows either side.
type addPlace struct {
	cat, parent, before, rank string
	beside                    bool
}

func newTaskAddCmd() *cobra.Command {
	var f addFlags

	cmd := &cobra.Command{
		Use:               "add <title>...",
		Aliases:           []string{"ta"},
		Short:             "Add tasks, notes or a separator",
		Args:              cobra.ArbitraryArgs,
		ValidArgsFunction: cobra.NoFileCompletions,
		Long: `Add a task, or several in one go, one per <title>: all are added or none is.
Say where with one of:
  -C <category>        last in that category
  --parent <row>       last under that task or note
  --top                last at the top level of the project, outside every category
  --first              first instead of last: in -C, under --parent, or at the top level below the pinned rows
  --before <row>       just above that row, at its level
  --after <row>        just below that row and the rows under it, at its level
--kind note adds a note, and --kind separator a separator, whose label may be left out.
A title that starts with - goes after --, with every flag before it.

` + subCategoryHelp + "\n\n" + categoryIdentifierHelp,
		Example: `  ordo task add "Fix login" "Write docs" -C "dispatch 6"
  ordo task add "Reply to Ana" --top --priority high
  printf 'first line\nsecond line\n' | ordo task add "Fix login" -C Web --description -`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := emptyFlag(cmd, "before", "after", "parent"); err != nil {
				return err
			}
			k, err := parseKind(f.kind)
			if err != nil {
				return err
			}
			titles := args
			if len(titles) == 0 {
				if k != domain.KindSeparator {
					return atLeastArgs(1, "title")(cmd, args)
				}
				titles = []string{""}
			}
			if k != domain.KindSeparator && slices.ContainsFunc(titles, func(t string) bool { return strings.TrimSpace(t) == "" }) {
				return errors.New("title is required: one of them is empty")
			}
			switch {
			case k != "" && f.priority != "":
				return fmt.Errorf("a %s has no priority", k)
			case k == domain.KindSeparator && f.description != "":
				return errors.New("a separator has no description")
			case k == domain.KindSeparator && f.parent != "":
				return errors.New("a separator can't go under a row: pass --category alone")
			case f.description != "" && len(titles) > 1:
				return errors.New("--description goes with one title: add the others apart")
			case f.top && (f.category != "" || f.parent != ""):
				return errors.New("--top is the top level of the project: leave out --category and --parent")
			}

			level, err := parsePriority(f.priority)
			if err != nil {
				return err
			}
			description, err := readText(cmd, f.description)
			if err != nil {
				return err
			}

			var created []string
			after, msg, err := writeProject(cmd, func(project *domain.Project) (string, error) {
				created = nil
				place, err := f.place(*project, k)
				if err != nil {
					return "", err
				}
				var rows []domain.Task
				for _, title := range titles {
					row, err := operations.CreateTask(project, place.cat, operations.TaskFields{
						Title:       title,
						Priority:    level,
						Description: description,
						ParentID:    place.parent,
						Kind:        k,
					})
					if err != nil {
						return "", err
					}
					if place.before != "" {
						op := operations.Op{Action: "task.place", IDs: []string{row.ID}, Cat: place.cat, Parent: place.parent, Before: place.before}
						if _, err := operations.Apply(project, op); err != nil && !errors.Is(err, operations.ErrNoChange) {
							return "", err
						}
					}
					rows = append(rows, row)
					created = append(created, row.ID)
				}
				return addedMessage(*project, rows, place), nil
			})
			if err != nil {
				return err
			}
			return writeRowsResult(cmd.OutOrStdout(), after, created, msg)
		},
	}

	cmd.Flags().StringVarP(&f.category, "category", "C", "", "category to add to: name or ID")
	cmd.Flags().StringVar(&f.parent, "parent", "", "add under this task or note: title or ID")
	cmd.Flags().BoolVar(&f.top, "top", false, "add at the top level, outside every category")
	cmd.Flags().StringVar(&f.before, "before", "", "add just above this row: title or ID")
	cmd.Flags().StringVar(&f.after, "after", "", "add just below this row: title or ID")
	cmd.Flags().BoolVar(&f.first, "first", false, "add first rather than last")
	cmd.Flags().StringVar(&f.priority, "priority", "", "priority: critical|high|medium|low|trivial")
	cmd.Flags().StringVar(&f.description, "description", "", "description, may span several lines; - reads it from stdin")
	cmd.Flags().StringVar(&f.kind, "kind", "task", "task, note or separator")
	cmd.MarkFlagsMutuallyExclusive("before", "after", "first")

	_ = cmd.RegisterFlagCompletionFunc("category", completeCategories)
	_ = cmd.RegisterFlagCompletionFunc("parent", completeParents)
	_ = cmd.RegisterFlagCompletionFunc("before", completeTasks)
	_ = cmd.RegisterFlagCompletionFunc("after", completeTasks)
	_ = cmd.RegisterFlagCompletionFunc("priority", completePriorities)
	_ = cmd.RegisterFlagCompletionFunc("kind", completeKinds)

	return cmd
}

// place reads where the flags put new rows of kind, from the project as it is before they are added.
func (f addFlags) place(project domain.Project, kind string) (addPlace, error) {
	anchor := f.before + f.after
	if anchor == "" {
		var place addPlace
		switch {
		case f.top || f.first && strings.TrimSpace(f.category+f.parent) == "":
			place.rank = "last"
		case strings.TrimSpace(f.category+f.parent) == "":
			return place, errors.New("say where: --category <name>, --parent <row>, --top, --first, or --before/--after <row>")
		default:
			cat, parent, err := taskDestination(project, f.category, f.parent)
			if err != nil {
				return place, err
			}
			if parent == cat {
				parent = ""
			}
			place.cat, place.parent = cat, parent
		}
		if f.first {
			place.rank = "first"
			holder := cmp.Or(place.parent, place.cat)
			// Pinned rows stay first at the top level.
			if at := slices.IndexFunc(project.Tasks, func(t domain.Task) bool { return t.ParentID == holder && !(holder == "" && t.Pinned) }); at >= 0 {
				place.before = project.Tasks[at].ID
			}
		}
		return place, nil
	}

	ref, err := resolveTask(project, anchor)
	if err != nil {
		return addPlace{}, err
	}
	if f.before != "" && ref.Top() && ref.Task.Pinned {
		return addPlace{}, pinnedStaysFirst(project, *ref.Task)
	}
	place := addPlace{beside: true}
	cat := project.Categories()[ref.CategoryIndex]
	if !ref.Top() {
		if f.top {
			return place, fmt.Errorf("%s is not at the top level: leave out --top to add beside it", rowLabel(project, *ref.Task))
		}
		place.cat, place.parent = cat.ID, rowParent(cat, *ref.Task)
		if place.parent == cat.ID {
			place.parent = ""
		}
		if kind == domain.KindSeparator && place.parent != "" {
			return place, errors.New("a separator stays at the top level of its category")
		}
	}
	if f.category != "" {
		named, _, err := resolveCategory(project, f.category)
		if err != nil {
			return place, err
		}
		if named.ID != place.cat {
			return place, fmt.Errorf("%s is not in category %s: leave out --category, --before and --after find it", rowLabel(project, *ref.Task), asTyped(named.Name))
		}
	}
	if f.parent != "" {
		p, err := resolveTask(project, f.parent)
		if err != nil {
			return place, err
		}
		if p.Task.ID != ref.Task.ParentID {
			return place, fmt.Errorf("%s is not directly under %s: leave out --parent, --before and --after find it", rowLabel(project, *ref.Task), rowLabel(project, *p.Task))
		}
	}
	if f.before != "" {
		place.before = ref.Task.ID
		return place, nil
	}
	i, err := operations.RowIndex(&project, ref.Task.ID)
	if err != nil {
		return place, err
	}
	if end := domain.BlockEnd(project.Tasks, i); end < len(project.Tasks) && project.Tasks[end].ParentID == ref.Task.ParentID {
		place.before = project.Tasks[end].ID
	}
	return place, nil
}

func addedMessage(p domain.Project, rows []domain.Task, place addPlace) string {
	rank := place.rank
	if rank != "" {
		rank += " "
	}
	at := func(row domain.Task) string {
		i, err := operations.RowIndex(&p, row.ID)
		if err != nil {
			return ""
		}
		ref := refAt(p, i)
		if i := domain.ParentIndex(p.Tasks, i); i >= 0 {
			if ref.TaskIndex >= 0 && p.Tasks[i].ID == p.Categories()[ref.CategoryIndex].ID && p.Tasks[i].IsNote() {
				if rank == "" {
					return ", category " + clip(p.Tasks[i].Title)
				}
				return ", " + rank + "in category " + clip(p.Tasks[i].Title)
			}
			return ", " + rank + "under " + clip(rowTitle(p.Tasks[i]))
		}
		if rank == "" {
			return ", top level"
		}
		return ", " + rank + "at the top level"
	}
	// The rows are read back: the ones added before these may have moved what they hold.
	if i, err := operations.RowIndex(&p, rows[0].ID); err == nil {
		rows[0] = p.Tasks[i]
	}
	where := at(rows[0])
	if place.beside {
		where += ", " + besides(p, rows[0].ID, rows[len(rows)-1].ID)
	}
	if len(rows) == 1 {
		return "Created " + rowLabel(p, rows[0]) + where + "," + inProject(p)
	}
	lines := []string{fmt.Sprintf("Created %d %s%s,%s:", len(rows), plurals(rowNoun(rows[0])), where, inProject(p))}
	for _, row := range rows {
		lines = append(lines, fmt.Sprintf("  %s  %s", shortID(p, row.ID), clip(row.Title)))
	}
	return strings.Join(lines, "\n")
}

// besides names the rows either side of the siblings from first to last: "between A and B".
func besides(p domain.Project, first, last string) string {
	i, err := operations.RowIndex(&p, first)
	if err != nil {
		return ""
	}
	j, err := operations.RowIndex(&p, last)
	if err != nil {
		return ""
	}
	name := func(t domain.Task) string {
		if strings.TrimSpace(t.Title) == "" {
			return "the " + rowNoun(t)
		}
		return t.Title
	}
	parent := p.Tasks[i].ParentID
	var next, prev string
	for k := i - 1; k >= 0 && p.Tasks[k].ID != parent; k-- {
		if p.Tasks[k].ParentID == parent {
			prev = name(p.Tasks[k])
			break
		}
	}
	if end := domain.BlockEnd(p.Tasks, j); end < len(p.Tasks) && p.Tasks[end].ParentID == parent {
		next = name(p.Tasks[end])
	}
	return between(next, prev)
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
		scoped := domain.Project{Name: project.Name, Tasks: domain.Rows([]domain.Category{*named})}
		if ref, err = resolveTask(scoped, parent); err != nil {
			if other, oerr := resolveTask(project, parent); oerr == nil {
				return "", "", fmt.Errorf("task %q is in category %s, not %s", clip(other.Task.Title), asTyped(other.CategoryName), asTyped(categoryName))
			}
			return "", "", err
		}
		ref.CategoryIndex = ni
	} else if ref, err = resolveTask(project, parent); err != nil {
		return "", "", err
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
		Long: `Edit a task, a note or a separator. Pass at least one flag.

--kind note turns a task into a note and --kind task a note into a task, each keeping its
description and the rows under it; a separator stays a separator. --title "" clears a separator's
label. On a category (a top-level note) --title renames it where it is; "ordo category edit" also
moves a numbered name to its place.

` + taskIdentifierHelp,
		Args:              exactArgs("task"),
		ValidArgsFunction: completeTasks,
		RunE: func(cmd *cobra.Command, args []string) error {
			changed := cmd.Flags().Changed
			if !changed("title") && !changed("priority") && !changed("description") && !changed("kind") {
				return errors.New("nothing to edit: pass --title, --priority, --description or --kind")
			}
			var level string
			if changed("priority") {
				var err error
				if level, err = parsePriority(priority); err != nil {
					return err
				}
			}
			text, err := readText(cmd, description)
			if err != nil {
				return err
			}

			var id string
			after, msg, err := writeProject(cmd, func(project *domain.Project) (string, error) {
				ref, err := resolveTask(*project, args[0])
				if err != nil {
					return "", err
				}
				was := *ref.Task
				id = was.ID
				target := was.Kind
				if changed("kind") {
					if target, err = parseKind(kind); err != nil {
						return "", err
					}
					if target != was.Kind && (target == domain.KindSeparator || was.IsSeparator()) {
						return "", errors.New("a task and a note turn into each other, but a separator stays a separator")
					}
				}
				if target != "" && changed("priority") {
					return "", fmt.Errorf("a %s has no priority", target)
				}
				if target != was.Kind {
					if _, err := operations.Apply(project, operations.Op{Action: "task.kind", IDs: []string{id}, Value: target}); err != nil {
						return "", err
					}
				}

				var u operations.TaskUpdate
				if changed("title") {
					u.Title = &title
				}
				if changed("priority") {
					u.Priority = &level
				}
				if changed("description") {
					u.Description = &text
				}
				i, err := operations.RowIndex(project, id)
				if err != nil {
					return "", err
				}
				before := project.Tasks[i]
				if u != (operations.TaskUpdate{}) {
					if _, err := operations.UpdateTask(project, "", id, u); err != nil && !errors.Is(err, operations.ErrNoChange) {
						return "", err
					}
				}
				now := project.Tasks[i]

				var what []string
				if now.Title != was.Title {
					what = append(what, fmt.Sprintf("title was %q", was.Title))
				}
				if now.Kind != was.Kind {
					what = append(what, "now a "+rowNoun(now))
				}
				if u.Priority != nil && now.Priority != before.Priority {
					what = append(what, fmt.Sprintf("priority %s (was %s)", priorityName(now.Priority), priorityName(before.Priority)))
				}
				if now.Description != was.Description {
					if now.Description == "" {
						what = append(what, "description cleared")
					} else {
						what = append(what, "description changed")
					}
				}
				if len(what) == 0 {
					return fmt.Sprintf("Nothing to change: %s%s already reads that way", rowLabel(*project, now), inProject(*project)), errUnchanged
				}
				return fmt.Sprintf("Updated %s, %s,%s", rowLabel(*project, now), strings.Join(what, ", "), inProject(*project)), nil
			})
			if err != nil {
				return err
			}
			return writeRowResult(cmd.OutOrStdout(), after, id, msg)
		},
	}

	cmd.Flags().StringVarP(&title, "title", "t", "", `new title, or a separator's label ("" clears it)`)
	cmd.Flags().StringVar(&priority, "priority", "", "priority: critical|high|medium|low|trivial")
	cmd.Flags().StringVar(&description, "description", "", `new description, "" clears it, - reads it from stdin`)
	cmd.Flags().StringVar(&kind, "kind", "", "task or note: turn one into the other")

	_ = cmd.RegisterFlagCompletionFunc("priority", completePriorities)
	_ = cmd.RegisterFlagCompletionFunc("kind", completeKinds)

	return cmd
}

func newTaskDeleteCmd() *cobra.Command {
	var yes bool

	cmd := &cobra.Command{
		Use:     "delete <task>...",
		Aliases: []string{"td"},
		Short:   "Delete tasks, notes or separators",
		Long: "Delete rows, each with the rows under it: all are deleted or none is. It asks first, unless --yes; " +
			"with no terminal to ask on, it refuses. A category is deleted with `ordo category delete`.\n\n" + taskIdentifierHelp,
		Args:              atLeastArgs(1, "task"),
		ValidArgsFunction: completeTasks,
		RunE: func(cmd *cobra.Command, args []string) error {
			store, project, err := loadForWrite(nil)
			if err != nil {
				return err
			}
			ids, gone, err := toDelete(project, args)
			if err != nil {
				return err
			}

			if !yes {
				if ok, err := confirm(cmd, "Delete "+deletion(project, ids, gone)+"?"); !ok || err != nil {
					return err
				}
			}

			// The rows confirmed are the rows written, by ID, under the project lock.
			_, msg, err := write(cmd, store, project.ID, func(p *domain.Project) (string, error) {
				now, under, err := toDelete(*p, ids)
				if err != nil {
					return "", fmt.Errorf("the project changed while you were asked, so nothing was deleted: %w", err)
				}
				if !yes && !slices.Equal(under, gone) {
					return "", errors.New("the rows under it changed while you were asked, so nothing was deleted: run it again")
				}
				msg := "Deleted " + deletion(*p, now, under) + "," + inProject(*p)
				if _, err := operations.DeleteTasks(p, now, false); err != nil {
					return "", err
				}
				return msg, nil
			})
			if err != nil {
				return err
			}

			writeSuccess(cmd.OutOrStdout(), msg)
			return nil
		},
	}

	addYesFlag(cmd, &yes)

	return cmd
}

// toDelete resolves every selector to a row, refusing categories. ids are the rows named that none
// of the others holds; gone is every row their deletion takes.
func toDelete(p domain.Project, selectors []string) (ids, gone []string, err error) {
	var at []int
	for _, selector := range selectors {
		ref, err := resolveTask(p, selector)
		if err != nil {
			return nil, nil, err
		}
		if ref.Top() && ref.Task.IsNote() {
			n := len(p.Categories()[ref.CategoryIndex].Tasks)
			return nil, nil, fmt.Errorf("%s is a category with %d row%s, so `task delete` leaves it be: run `ordo category delete %s -p %s`",
				asTyped(ref.Task.Title), n, plural(n, "", "s"), shortID(p, ref.Task.ID), quoteArg(p.Name))
		}
		i, err := operations.RowIndex(&p, ref.Task.ID)
		if err != nil {
			return nil, nil, err
		}
		at = append(at, i)
	}
	slices.Sort(at)
	end := 0
	for _, i := range slices.Compact(at) {
		if i < end {
			continue
		}
		end = domain.BlockEnd(p.Tasks, i)
		ids = append(ids, p.Tasks[i].ID)
		for _, t := range p.Tasks[i:end] {
			gone = append(gone, t.ID)
		}
	}
	return ids, gone, nil
}

// deletion names what goes: the rows asked for, then those they take with them.
func deletion(p domain.Project, ids, gone []string) string {
	var names []string
	for _, id := range ids {
		if i, err := operations.RowIndex(&p, id); err == nil {
			names = append(names, rowLabel(p, p.Tasks[i]))
		}
	}
	what := strings.Join(names, "; ")
	if len(names) > 1 {
		what = fmt.Sprintf("%d rows (%s)", len(names), what)
	}
	if under := len(gone) - len(ids); under > 0 {
		what += fmt.Sprintf(" and the %d row%s under %s (%s)", under, plural(under, "", "s"), plural(len(ids), "it", "them"), titlesUnder(p, ids, gone))
	}
	return what
}

func titlesUnder(p domain.Project, ids, gone []string) string {
	const shown = 5
	var titles []string
	for _, id := range gone {
		if i, err := operations.RowIndex(&p, id); err == nil && !slices.Contains(ids, id) {
			titles = append(titles, cmp.Or(strings.TrimSpace(p.Tasks[i].Title), rowNoun(p.Tasks[i])))
		}
	}
	if more := len(titles) - shown; more > 0 {
		titles = append(titles[:shown], fmt.Sprintf("and %d more", more))
	}
	return strings.Join(titles, "; ")
}

func newTaskStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "status <task>... <status>",
		Aliases: []string{"tst"},
		Short:   "Set the status of one or several tasks",
		Long: "Set tasks to todo, in_progress, completed or cancelled, the last argument: all are set or none is.\n\n" +
			taskIdentifierHelp,
		Example: `  ordo task status "Fix login" completed
  ordo task status 1a2b3c4d 5e6f7a8b in_progress`,
		Args: atLeastArgs(2, "task", "status"),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) == 0 {
				return completeTasks(cmd, args, toComplete)
			}
			statuses, _ := completeStatuses(cmd, args, toComplete)
			tasks, directive := completeTasks(cmd, args, toComplete)
			return append(statuses, tasks...), directive
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			selectors, status := args[:len(args)-1], args[len(args)-1]
			if err := checkStatus(status); err != nil {
				return fmt.Errorf("%w (the status is the last argument)", err)
			}

			var ids []string
			after, msg, err := writeProject(cmd, func(project *domain.Project) (string, error) {
				var rows []*domain.Task
				var err error
				if rows, ids, err = tasksNamed(*project, selectors, "status"); err != nil {
					return "", err
				}
				var changed []*domain.Task
				var was []string
				for _, row := range rows {
					if row.Status == status {
						continue
					}
					was = append(was, row.Status)
					if err := row.SetStatus(status); err != nil {
						return "", err
					}
					changed = append(changed, row)
				}
				return fieldMessage(*project, rows, changed, was, "", status)
			})
			if err != nil {
				return err
			}
			return writeRowsResult(cmd.OutOrStdout(), after, ids, msg)
		},
	}
	return cmd
}

// tasksNamed resolves each selector to a task, once each; field names what a note or separator lacks.
func tasksNamed(p domain.Project, selectors []string, field string) (rows []*domain.Task, ids []string, err error) {
	for _, selector := range selectors {
		ref, err := resolveTask(p, selector)
		if err != nil {
			return nil, nil, err
		}
		if !ref.Task.IsTask() {
			return nil, nil, fmt.Errorf("a %s has no %s: %s", rowNoun(*ref.Task), field, rowLabel(p, *ref.Task))
		}
		if !slices.Contains(ids, ref.Task.ID) {
			rows, ids = append(rows, ref.Task), append(ids, ref.Task.ID)
		}
	}
	return rows, ids, nil
}

// fieldMessage reports a status or priority set on rows: changed are those it moved, from was.
func fieldMessage(p domain.Project, rows, changed []*domain.Task, was []string, field, value string) (string, error) {
	if field != "" {
		field += " "
	}
	label := func(t *domain.Task) string { return fmt.Sprintf("%s (%s)", clip(t.Title), shortID(p, t.ID)) }
	switch {
	case len(changed) == 0 && len(rows) == 1:
		return fmt.Sprintf("Nothing to change: task %s %salready %s%s", label(rows[0]), field, value, inProject(p)), errUnchanged
	case len(changed) == 0:
		return fmt.Sprintf("Nothing to change: the %d tasks are already %s%s", len(rows), value, inProject(p)), errUnchanged
	case len(rows) == 1:
		return fmt.Sprintf("Updated task %s %sto %s (was %s)%s", label(rows[0]), field, value, was[0], inProject(p)), nil
	}
	lines := []string{fmt.Sprintf("Updated %d task%s %sto %s%s:", len(changed), plural(len(changed), "", "s"), field, value, inProject(p))}
	for i, t := range changed {
		lines = append(lines, fmt.Sprintf("  %s  %s (was %s)", shortID(p, t.ID), clip(t.Title), was[i]))
	}
	if same := len(rows) - len(changed); same > 0 {
		lines = append(lines, fmt.Sprintf("  %d already %s", same, value))
	}
	return strings.Join(lines, "\n"), nil
}

func newTaskPriorityCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "priority <task> <priority>",
		Aliases: []string{"tp"},
		Short:   "Update task priority",
		Long:    "Set a task's priority: critical, high, medium, low or trivial.\n\n" + taskIdentifierHelp,
		Args:    exactArgs("task", "priority"),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) == 0 {
				return completeTasks(cmd, args, toComplete)
			}
			return completePriorities(cmd, args, toComplete)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			priority, err := parsePriority(args[1])
			if err != nil {
				return err
			}

			var ids []string
			after, msg, err := writeProject(cmd, func(project *domain.Project) (string, error) {
				var rows []*domain.Task
				var err error
				if rows, ids, err = tasksNamed(*project, args[:1], "priority"); err != nil {
					return "", err
				}
				var changed []*domain.Task
				var was []string
				if row := rows[0]; row.Priority != priority {
					was = append(was, priorityName(row.Priority))
					if err := row.SetPriority(priority); err != nil {
						return "", err
					}
					changed = rows
				}
				return fieldMessage(*project, rows, changed, was, "priority", priorityName(priority))
			})
			if err != nil {
				return err
			}
			return writeRowsResult(cmd.OutOrStdout(), after, ids, msg)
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
		return "", fmt.Errorf("invalid priority %q: use critical, high, medium, low or trivial", clip(name))
	}
	return domain.CanonicalPriority(name), nil
}

func oneRowMoved(args cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, given []string) error {
		if len(given) > 2 {
			return fmt.Errorf("`task move` takes one row and its category: run it once for each row, and quote a title holding spaces\n\nUsage:\n  %s", cmd.UseLine())
		}
		return args(cmd, given)
	}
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
		Args: oneRowMoved(atLeast(cobra.RangeArgs(1, 2), "task")),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
			if len(args) == 0 {
				return completeTasks(cmd, args, toComplete)
			}
			return completeCategories(cmd, args, toComplete)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := emptyFlag(cmd, "before", "after", "parent"); err != nil {
				return err
			}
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
				return errors.New("say where: a category, --parent <row>, --top, or --before/--after <row>")
			case len(args) == 2 && placed == 1 && !top:
				return errors.New("--parent, --before and --after find the category themselves: leave it out")
			}

			var id string
			result, msg, err := writeProject(cmd, func(project *domain.Project) (string, error) {
				ref, err := resolveTask(*project, selector)
				if err != nil {
					return "", err
				}
				moved := *ref.Task
				id = moved.ID
				label := rowLabel(*project, moved)
				if n := rowsUnder(*project, ref); n > 0 {
					label += fmt.Sprintf(" and the %d row%s under it", n, plural(n, "", "s"))
				}
				done := func(where string) (string, error) {
					return fmt.Sprintf("Moved %s %s%s", label, where, inProject(*project)), nil
				}
				stayed := func(where string) (string, error) {
					return fmt.Sprintf("Nothing to change: %s is already %s%s", label, where, inProject(*project)), errUnchanged
				}
				if placed == 0 {
					dst, idx, err := resolveCategory(*project, args[1])
					if err != nil {
						return "", err
					}
					name := "category " + clip(dst.Name)
					if dst.Loose {
						name = clip(rowTitle(project.Tasks[dst.Index]))
					}
					switch {
					case ref.Top():
						if err := moveTopInto(project, moved, idx); err != nil {
							return "", err
						}
					case ref.CategoryIndex == idx && moved.ParentID == dst.ID:
						return stayed("in " + name)
					case ref.CategoryIndex == idx:
						// Out of the row it sits under, to the end of its own category.
						if _, err := operations.Apply(project, operations.Op{Action: "task.place", IDs: []string{id}, Cat: dst.ID}); err != nil {
							return "", err
						}
					default:
						if err := project.MoveTask(ref.CategoryIndex, ref.TaskIndex, idx); err != nil {
							return "", err
						}
					}
					return done("to " + name)
				}
				op, where, err := placeOp(*project, ref, parent, top, before, after, args[1:])
				if err != nil {
					return "", err
				}
				switch _, err = operations.Apply(project, op); {
				case errors.Is(err, operations.ErrNoChange):
					return stayed(cmp.Or(where, besides(*project, id, id)))
				case err != nil:
					return "", err
				}
				where = cmp.Or(where, besides(*project, id, id))
				return done(where)
			})
			if err != nil {
				return err
			}
			return writeRowResult(cmd.OutOrStdout(), result, id, msg)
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

func pinnedStaysFirst(p domain.Project, row domain.Task) error {
	return fmt.Errorf("%s is pinned and pinned rows stay first, so nothing unpinned goes above it", rowLabel(p, row))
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
func moveTopInto(project *domain.Project, moved domain.Task, dst int) error {
	cat := project.Categories()[dst]
	if cat.ID == moved.ID {
		return errors.New("a row can't move relative to itself")
	}
	_, err := operations.Apply(project, operations.Op{Action: "task.place", IDs: []string{moved.ID}, Cat: cat.ID})
	return err
}

func placeOp(project domain.Project, ref TaskRef, parent string, top bool, before, after string, category []string) (operations.Op, string, error) {
	op := operations.Op{Action: "task.place", IDs: []string{ref.Task.ID}, Cat: project.Categories()[ref.CategoryIndex].ID}
	anchor := func(selector string) (TaskRef, error) {
		a, err := resolveTask(project, selector)
		switch {
		case err != nil:
			return a, err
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
		if p.Top() && p.Task.IsNote() {
			return op, "to category " + clip(p.Task.Title), nil
		}
		return op, "under " + clip(rowTitle(*p.Task)), nil
	case before != "":
		b, err := anchor(before)
		if err != nil {
			return op, "", err
		}
		if b.Top() && b.Task.Pinned && !(ref.Top() && ref.Task.Pinned) {
			return op, "", pinnedStaysFirst(project, *b.Task)
		}
		op.Before = b.Task.ID
		return op, "", nil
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
		return op, "", nil
	}
	if len(category) > 0 {
		cat, _, err := resolveCategory(project, category[0])
		if err != nil {
			return op, "", err
		}
		op.Cat = cat.ID
		return op, "at the top level of category " + clip(cat.Name), nil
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
