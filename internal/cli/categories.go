package cli

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

func newCategoriesCmd() *cobra.Command {
	var rows bool
	cmd := &cobra.Command{
		Use:     "categories",
		Aliases: []string{"cs"},
		Short:   "List categories",
		Long:    "List categories.\n\n--rows lists every top-level row in order: the categories with their open tasks, the tasks outside any category and the separators.",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return viewProject(projectSelector(cmd, nil), func(project domain.Project) error {
				if rows {
					return writeTopRows(cmd.OutOrStdout(), project)
				}
				return writeCategories(cmd.OutOrStdout(), project)
			})
		},
	}
	cmd.Flags().BoolVar(&rows, "rows", false, "list every top-level row, not only the categories")
	return cmd
}

const categoryIdentifierHelp = `The <category> argument and -C accept a category name or an ID (full or 4+ char prefix). A name is taken whole, "/" included; \/ reads as "/" too, as in the markdown export. Quote a name holding a space or a backslash: -C 'CI\/CD'.`

func newCategoryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "category",
		Short: "Manage categories",
		Long:  "Manage categories within a project.\n\n" + categoryIdentifierHelp,
	}

	cmd.AddCommand(newCategoryShowCmd())
	cmd.AddCommand(newCategoryAddCmd())
	cmd.AddCommand(newCategoryEditCmd())
	cmd.AddCommand(newCategoryDeleteCmd())
	cmd.AddCommand(newCategoryMoveCmd())

	return cmd
}

func newCategoryShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "show <category>",
		Aliases:           []string{"c"},
		Short:             "Show a category and its rows",
		Long:              "Show a category's details and its rows; -l adds their IDs.\n\n" + categoryIdentifierHelp,
		Args:              exactArgs("category"),
		ValidArgsFunction: completeCategories,
		RunE: func(cmd *cobra.Command, args []string) error {
			return viewProject(projectSelector(cmd, nil), func(project domain.Project) error {
				_, idx, err := ownCategory(project, args[0], "show %s")
				if err != nil {
					return err
				}
				return writeCategoryDetail(cmd.OutOrStdout(), project, idx, listRows(project, idx, idx+1, nil), "")
			})
		},
	}
	return cmd
}

const categoryOrderHelp = "Categories read top to bottom. A numbered series (\"dispatch 5\", \"v0.20.0\") is read as it stands: in order, or the way most of it and the other series run."

func newCategoryAddCmd() *cobra.Command {
	var (
		parent, before, after string
		first, last           bool
	)

	cmd := &cobra.Command{
		Use:     "add <name>",
		Aliases: []string{"ca"},
		Short:   "Add a category",
		Long: "Add a category. " + categoryOrderHelp + `

It is placed by its name: a number ("dispatch 5", "v0.20.0") goes beside the closest number of its
series among the members in order. The first of a series, and any other name, go just above the first
numbered category, last when there is none.
--before, --after, --first and --last place it yourself.

` + categoryIdentifierHelp,
		Args: exactArgs("name"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := emptyFlag(cmd, "before", "after"); err != nil {
				return err
			}
			name := args[0]
			store, held, err := loadForWrite(nil)
			if err != nil {
				return err
			}
			var id string
			result, msg, err := write(cmd, store, held.ID, func(project *domain.Project) (string, error) {
				if parent != "" {
					return "", operations.ErrSubCategories
				}
				place := operations.NewCategoryPlace(project.Categories(), name)
				cat, err := operations.CreateCategory(project, name)
				if err != nil {
					if errors.Is(err, domain.ErrDuplicateCategoryName) {
						return "", categoryExists(*project, name)
					}
					return "", err
				}
				id = cat.ID
				if before != "" || after != "" || first || last {
					err = placeCategory(project, cat.ID, before, after, first, last, 0)
				} else {
					_, err = operations.PlaceCategory(project, cat.ID, place)
				}
				if err != nil && !errors.Is(err, operations.ErrNoChange) {
					return "", err
				}
				ci, err := project.FindCategoryByID(cat.ID)
				if err != nil {
					return "", err
				}
				return fmt.Sprintf("Created category: %s (%s), %s,%s", cat.Name, shortID(*project, cat.ID), placeText(project.Categories(), ci), inProject(*project)), nil
			})
			if err != nil {
				return err
			}
			return writeCategoryResult(cmd.OutOrStdout(), result, id, msg)
		},
	}

	cmd.Flags().StringVar(&parent, "parent", "", "gone with sub-categories")
	_ = cmd.Flags().MarkHidden("parent")
	cmd.Flags().StringVar(&before, "before", "", "put it just above this category")
	cmd.Flags().StringVar(&after, "after", "", "put it just below this category")
	cmd.Flags().BoolVar(&first, "first", false, "put it first")
	cmd.Flags().BoolVar(&last, "last", false, "put it last")
	cmd.MarkFlagsMutuallyExclusive("before", "after", "first", "last")
	_ = cmd.RegisterFlagCompletionFunc("before", completeCategories)
	_ = cmd.RegisterFlagCompletionFunc("after", completeCategories)

	return cmd
}

func newCategoryEditCmd() *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:     "edit <category>",
		Aliases: []string{"ce"},
		Short:   "Edit category (rename)",
		Long: "Rename a category. A new number (\"dispatch 9\") that joins a series moves it to its place in it, " +
			"unless it is pinned.\n\n" + categoryIdentifierHelp,
		Args:              exactArgs("category"),
		ValidArgsFunction: completeCategories,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("name") {
				return errors.New("nothing to edit: pass --name <new name>")
			}

			store, held, err := loadForWrite(nil)
			if err != nil {
				return err
			}
			var id string
			result, msg, err := write(cmd, store, held.ID, func(project *domain.Project) (string, error) {
				cat, _, err := ownCategory(*project, args[0], "edit %s --title "+quoteArg(name))
				if err != nil {
					return "", err
				}
				old := cat.Name
				id = cat.ID
				renamed, err := operations.RenameCategory(project, id, name)
				if errors.Is(err, domain.ErrDuplicateCategoryName) {
					return "", categoryExists(*project, name)
				}
				if err != nil {
					return "", err
				}
				if renamed.Name == old {
					return fmt.Sprintf("Nothing to change: category %s (%s) already has that name%s", old, shortID(*project, id), inProject(*project)), errUnchanged
				}
				msg := fmt.Sprintf("Renamed category to: %s (%s), was %s", renamed.Name, shortID(*project, id), asTyped(old))
				if before, ok := operations.RenamePlace(project.Categories(), id, old, renamed.Name); ok {
					if _, err := operations.PlaceCategory(project, id, before); err != nil && !errors.Is(err, operations.ErrNoChange) {
						return "", err
					}
					ci, err := project.FindCategoryByID(id)
					if err != nil {
						return "", err
					}
					msg += ", " + placeText(project.Categories(), ci)
				}
				return msg + "," + inProject(*project), nil
			})
			if err != nil {
				return err
			}
			return writeCategoryResult(cmd.OutOrStdout(), result, id, msg)
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "new category name")
	_ = cmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)

	return cmd
}

func categoryExists(p domain.Project, name string) error {
	return fmt.Errorf("category %s already exists%s: see it with `ordo category show -p %s %s`",
		asTyped(strings.TrimSpace(name)), inProject(p), quoteArg(p.Name), operand(strings.TrimSpace(name)))
}

func categoryLoad(cat domain.Category) (rows, tasks, notes int) {
	for _, t := range cat.Tasks {
		if t.IsNote() {
			notes++
		}
	}
	return len(cat.Tasks), cat.TaskCount(), notes
}

func plural(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

func newCategoryDeleteCmd() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:               "delete <category>",
		Aliases:           []string{"cd"},
		Short:             "Delete a category",
		Long:              "Delete a category with its rows. One that holds rows asks first, unless --yes; with no terminal to ask on, it refuses.\n\n" + categoryIdentifierHelp,
		Args:              exactArgs("category"),
		ValidArgsFunction: completeCategories,
		RunE: func(cmd *cobra.Command, args []string) error {
			store, project, err := loadForWrite(nil)
			if err != nil {
				return err
			}

			cat, _, err := ownCategory(project, args[0], "delete %s")
			if err != nil {
				return err
			}

			rows, tasks, notes := categoryLoad(*cat)
			confirmed := map[string]bool{}
			for _, t := range cat.Tasks {
				confirmed[t.ID] = true
			}
			if rows > 0 && !force {
				parts := []string{fmt.Sprintf("%d task%s", tasks, plural(tasks, "", "s"))}
				if seps := rows - tasks - notes; seps > 0 {
					parts = append(parts, fmt.Sprintf("%d separator%s", seps, plural(seps, "", "s")))
				}
				if notes > 0 {
					parts = append(parts, fmt.Sprintf("%d note%s", notes, plural(notes, "", "s")))
				}
				what := parts[len(parts)-1]
				if len(parts) > 1 {
					what = strings.Join(parts[:len(parts)-1], ", ") + " and " + what
				}
				if ok, err := confirm(cmd, fmt.Sprintf("Category %s has %s. Delete anyway?", asTyped(cat.Name), what)); !ok || err != nil {
					return err
				}
			}

			// The category confirmed is the one written, by ID, under the project lock.
			_, msg, err := write(cmd, store, project.ID, func(p *domain.Project) (string, error) {
				locked, idx, err := ownCategory(*p, cat.ID, "delete %s")
				if err != nil {
					return "", err
				}
				lockedRows, _, _ := categoryLoad(*locked)
				if !force && slices.ContainsFunc(locked.Tasks, func(t domain.Task) bool { return !confirmed[t.ID] }) {
					return "", fmt.Errorf("category %s gained tasks since the prompt; re-run with --yes to confirm", asTyped(locked.Name))
				}
				msg := fmt.Sprintf("Deleted category: %s (%s), which was empty,%s",
					locked.Name, shortID(*p, locked.ID), inProject(*p))
				if lockedRows > 0 {
					msg = fmt.Sprintf("Deleted category: %s (%s) and the %d row%s in it,%s",
						locked.Name, shortID(*p, locked.ID), lockedRows, plural(lockedRows, "", "s"), inProject(*p))
				}
				return msg, p.RemoveCategory(idx)
			})
			if err != nil {
				return err
			}

			writeSuccess(cmd.OutOrStdout(), msg)
			return nil
		},
	}

	addYesFlag(cmd, &force)

	return cmd
}

// spacedPlaces reads `--up 3`, which pflag parses as --up's default 1 and an argument 3.
func spacedPlaces(cmd *cobra.Command, args []string) (category, flag string, places int, ok bool) {
	if len(args) != 2 {
		return "", "", 0, false
	}
	for _, name := range []string{"up", "down"} {
		if f := cmd.Flags().Lookup(name); f.Changed && f.Value.String() == f.NoOptDefVal {
			if flag != "" {
				return "", "", 0, false
			}
			flag = name
		}
	}
	if flag == "" {
		return "", "", 0, false
	}
	for i := 1; i >= 0; i-- {
		if n, err := strconv.Atoi(args[i]); err == nil {
			return args[1-i], flag, n, true
		}
	}
	return "", "", 0, false
}

func newCategoryMoveCmd() *cobra.Command {
	var (
		before, after string
		first, last   bool
		up, down      int
	)

	cmd := &cobra.Command{
		Use:     "move <category>",
		Aliases: []string{"cm"},
		Short:   "Reorder a category",
		Long: `Move a category above or below another, first, last, or a few places up or down:
  ordo category move <category> --before <other>
  ordo category move <category> --after <other>
  ordo category move <category> --first
  ordo category move <category> --last
  ordo category move <category> --up      (--up 3 for three places; --down alike)

` + categoryOrderHelp + `
A pinned category stays among the pinned ones at the top, and an unpinned one among the rest.

` + categoryIdentifierHelp,
		Args: func(cmd *cobra.Command, args []string) error {
			if _, _, _, ok := spacedPlaces(cmd, args); ok {
				return nil
			}
			return exactArgs("category")(cmd, args)
		},
		ValidArgsFunction: completeCategories,
		RunE: func(cmd *cobra.Command, args []string) error {
			if category, flag, places, ok := spacedPlaces(cmd, args); ok {
				args = []string{category}
				if flag == "up" {
					up = places
				} else {
					down = places
				}
			}
			picked := 0
			for _, set := range []bool{before != "", after != "", first, last, cmd.Flags().Changed("up"), cmd.Flags().Changed("down")} {
				if set {
					picked++
				}
			}
			if picked != 1 {
				return errors.New("pass one of --before, --after, --first, --last, --up and --down")
			}
			if up < 0 || down < 0 || (cmd.Flags().Changed("up") && up == 0) || (cmd.Flags().Changed("down") && down == 0) {
				return errors.New("--up and --down take a number of places, 1 or more")
			}

			store, held, err := loadForWrite(nil)
			if err != nil {
				return err
			}
			var id, warning string
			result, msg, err := write(cmd, store, held.ID, func(project *domain.Project) (string, error) {
				warning = ""
				instead := "move %s --before <row>"
				switch {
				case before != "":
					instead = "move %s --before " + quoteArg(before)
				case after != "":
					instead = "move %s --after " + quoteArg(after)
				}
				cat, _, err := ownCategory(*project, args[0], instead)
				if err != nil {
					return "", err
				}
				moved := *cat
				id = moved.ID
				was := operations.Clone(*project)
				order := categoryOrder(*project)
				if err := placeCategory(project, id, before, after, first, last, down-up); err != nil && !errors.Is(err, operations.ErrNoChange) {
					return "", err
				}
				at, err := project.FindCategoryByID(id)
				if err != nil {
					return "", err
				}
				position, count := listedPlace(project.Categories(), at)
				where := placeText(project.Categories(), at)
				label := fmt.Sprintf("%s (%s)", moved.Name, shortID(*project, id))
				if slices.Equal(order, categoryOrder(*project)) {
					return fmt.Sprintf("Nothing to change: category %s is already there, at place %d of %d%s", label, position, count, inProject(*project)), errUnchanged
				}
				if newestOnTop, broke := operations.SeriesBreak(was.Categories(), project.Categories(), id); broke {
					direction := "newest on top (highest number first)"
					if !newestOnTop {
						direction = "oldest on top (lowest number first)"
					}
					warning = fmt.Sprintf("%s went %s, but its numbered series ran the other way, %s.",
						moved.Name, between(neighbours(project.Categories(), at)), direction)
					how, target, err := seriesFix(was, *project, id)
					if err != nil {
						return "", err
					}
					if how == "" {
						warning += " "
					} else {
						from, err := target.FindCategoryByID(id)
						if err != nil {
							return "", err
						}
						warning += fmt.Sprintf(" To %s %s:\n  ordo category move %s %s -p %s\n",
							how, between(neighbours(target.Categories(), from)), shortID(*project, id), putBack(target, id), quoteArg(project.Name))
					}
					warning += "If the new place is the one you want, there is nothing else to do."
				}
				return fmt.Sprintf("Moved category %s to place %s,%s", label, where, inProject(*project)), nil
			})
			if err != nil {
				return err
			}
			if err := writeCategoryResult(cmd.OutOrStdout(), result, id, msg, warning); err != nil {
				return err
			}
			if warning != "" && getOutputFormat() != FormatJSON {
				fmt.Fprintln(cmd.ErrOrStderr(), "warning: "+warning)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&before, "before", "", "move it just above this category")
	cmd.Flags().StringVar(&after, "after", "", "move it just below this category")
	cmd.Flags().BoolVar(&first, "first", false, "move it first")
	cmd.Flags().BoolVar(&last, "last", false, "move it last")
	cmd.Flags().IntVar(&up, "up", 0, "move it up one place, or --up N places")
	cmd.Flags().IntVar(&down, "down", 0, "move it down one place, or --down N places")
	cmd.Flags().Lookup("up").NoOptDefVal = "1"
	cmd.Flags().Lookup("down").NoOptDefVal = "1"

	_ = cmd.RegisterFlagCompletionFunc("before", completeCategories)
	_ = cmd.RegisterFlagCompletionFunc("after", completeCategories)

	return cmd
}

// seriesFix is what the warning advises for id, moved from was to now: how says it, empty when no
// move would be silent, and target is the project once done. Back where it was when that is in order,
// else at its place in the series.
func seriesFix(was, now domain.Project, id string) (how string, target domain.Project, err error) {
	silent := func(p domain.Project) bool {
		_, broke := operations.SeriesBreak(now.Categories(), p.Categories(), id)
		return !broke && !slices.Equal(categoryOrder(p), categoryOrder(now))
	}
	if silent(was) {
		return "put it back", was, nil
	}
	target = operations.Clone(now)
	_, err = operations.PlaceCategory(&target, id, operations.SeriesPlace(now.Categories(), id))
	if errors.Is(err, operations.ErrNoChange) {
		return "", target, nil
	}
	if err != nil || !silent(target) {
		return "", target, err
	}
	return "put it in its place", target, nil
}

// putBack is the move flag that returns category id to where it is in p.
func putBack(p domain.Project, id string) string {
	cats := p.Categories()
	i, err := p.FindCategoryByID(id)
	switch {
	case err != nil:
		return "--last"
	case i+1 < len(cats) && !cats[i+1].Loose:
		return "--before " + shortID(p, cats[i+1].ID)
	case i == 0:
		return "--first"
	case !cats[i-1].Loose:
		return "--after " + shortID(p, cats[i-1].ID)
	}
	return "--last"
}

func categoryOrder(p domain.Project) []string {
	ids := make([]string, len(p.Categories()))
	for i, c := range p.Categories() {
		ids[i] = c.ID
	}
	return ids
}

// neighbours are the titled categories around i, empty where there is none.
func neighbours(cats []domain.Category, i int) (above, below string) {
	for _, c := range cats[i+1:] {
		if !c.Loose {
			above = c.Name
			break
		}
	}
	for _, c := range slices.Backward(cats[:i]) {
		if !c.Loose {
			below = c.Name
			break
		}
	}
	return above, below
}

// listedPlace is category i's place, from 1, among those `ordo categories` lists.
func listedPlace(cats []domain.Category, i int) (position, count int) {
	for j, c := range cats {
		if c.Loose {
			continue
		}
		count++
		if j <= i {
			position++
		}
	}
	return position, count
}

// placeText says where category i sits: "2 of 9, between dispatch 6 and dispatch 4".
func placeText(cats []domain.Category, i int) string {
	position, count := listedPlace(cats, i)
	text := fmt.Sprintf("%d of %d", position, count)
	if above, below := neighbours(cats, i); above != "" || below != "" {
		text += ", " + between(above, below)
	}
	return text
}

// between names a place by neighbours' names: above is the one it sits above, below the one under which it sits.
func between(above, below string) string {
	switch {
	case above != "" && below != "":
		return "between " + clip(below) + " and " + clip(above)
	case above != "":
		return "above " + clip(above)
	case below != "":
		return "below " + clip(below)
	}
	return "where it was"
}

// placeCategory moves id by one of move's flags; steps counts places down, negative up.
func placeCategory(p *domain.Project, id, before, after string, first, last bool, steps int) error {
	other := func(selector string) (int, error) {
		_, i, err := resolveCategory(*p, selector)
		if err == nil && p.Categories()[i].ID == id {
			return i, errors.New("a category can't move relative to itself")
		}
		return i, err
	}
	var above string
	switch {
	case before != "":
		i, err := other(before)
		if err != nil {
			return err
		}
		above = p.Categories()[i].ID
	case after != "":
		i, err := other(after)
		if err != nil {
			return err
		}
		for _, c := range p.Categories()[i+1:] {
			if c.ID != id {
				above = c.ID
				break
			}
		}
	// First and last are among the listed categories: top-level tasks before and after them stay put.
	case first:
		i := slices.IndexFunc(p.Categories(), listed)
		if i < 0 || p.Categories()[i].ID == id {
			return nil
		}
		above = p.Categories()[i].ID
	case last:
		cats := p.Categories()
		i := len(cats) - 1
		for i >= 0 && !listed(cats[i]) {
			i--
		}
		if i < 0 || cats[i].ID == id {
			return nil
		}
		for _, c := range cats[i+1:] {
			if c.ID != id {
				above = c.ID
				break
			}
		}
	default:
		for i := range max(steps, -steps) {
			if err := shiftListed(p, id, sign(steps)); err != nil {
				if i > 0 {
					return nil
				}
				return err
			}
		}
		return nil
	}
	_, err := operations.PlaceCategory(p, id, above)
	return err
}

func listed(c domain.Category) bool { return !c.Loose }

// shiftListed moves id past the next listed category in dir, leaving p as it was when there is none.
func shiftListed(p *domain.Project, id string, dir int) error {
	was := operations.Clone(*p)
	place := func() int {
		i, _ := p.FindCategoryByID(id)
		position, _ := listedPlace(p.Categories(), i)
		return position
	}
	for from := place(); place() == from; {
		if err := operations.ShiftCategories(p, []string{id}, dir); err != nil {
			*p = was
			return err
		}
	}
	return nil
}

func sign(n int) int {
	if n < 0 {
		return -1
	}
	return 1
}
