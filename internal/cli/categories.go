package cli

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/operations"
)

func newCategoriesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "categories",
		Aliases: []string{"cs"},
		Short:   "List categories",
		RunE: func(cmd *cobra.Command, args []string) error {
			return viewProject(projectSelector(cmd, nil), func(project domain.Project) error {
				return writeCategories(cmd.OutOrStdout(), project)
			})
		},
	}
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
		Short:             "Show category details",
		Long:              "Show category details.\n\n" + categoryIdentifierHelp,
		Args:              exactArgs("category"),
		ValidArgsFunction: completeCategories,
		RunE: func(cmd *cobra.Command, args []string) error {
			return viewProject(projectSelector(cmd, nil), func(project domain.Project) error {
				_, idx, err := resolveCategory(project, args[0])
				if err != nil {
					return err
				}
				return writeCategoryDetail(cmd.OutOrStdout(), project, idx)
			})
		},
	}
	return cmd
}

const categoryOrderHelp = "Categories read top to bottom, newest or next work first."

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

It is placed by its name: a number ("dispatch 5", "v0.20.0") goes beside its series, in the
direction the series already has, newest on top when that can't be told. The first of a series,
and any other name, go just above the first numbered category, last when there is none.
--before, --after, --first and --last place it yourself.

` + categoryIdentifierHelp,
		Args: exactArgs("name"),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			var created domain.Category
			var result domain.Project
			err := withProject(projectSelector(cmd, nil), func(_ *data.Store, project *domain.Project) error {
				if parent != "" {
					return operations.ErrSubCategories
				}
				place := operations.NewCategoryPlace(project.Categories(), name)
				cat, err := operations.CreateCategory(project, name)
				if err != nil {
					if errors.Is(err, domain.ErrDuplicateCategoryName) {
						return fmt.Errorf("category %s already exists", asTyped(strings.TrimSpace(name)))
					}
					return err
				}
				if before != "" || after != "" || first || last {
					err = placeCategory(project, cat.ID, before, after, first, last, 0)
				} else {
					_, err = operations.PlaceCategory(project, cat.ID, place)
				}
				if err != nil {
					return err
				}
				created, result = cat, operations.Clone(*project)
				return nil
			})
			if err != nil {
				return err
			}
			ci, err := result.FindCategoryByID(created.ID)
			if err != nil {
				return err
			}
			msg := fmt.Sprintf("Created category: %s (%s), %s", created.Name, created.ID, placeText(result.Categories(), ci))
			return writeCategoryResult(cmd.OutOrStdout(), result, created.ID, msg)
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
		Use:               "edit <category>",
		Aliases:           []string{"ce"},
		Short:             "Edit category (rename)",
		Long:              "Rename a category.\n\n" + categoryIdentifierHelp,
		Args:              exactArgs("category"),
		ValidArgsFunction: completeCategories,
		RunE: func(cmd *cobra.Command, args []string) error {
			if name == "" {
				return fmt.Errorf("--name is required")
			}

			var renamed domain.Category
			var after domain.Project
			err := withProject(projectSelector(cmd, nil), func(_ *data.Store, project *domain.Project) error {
				cat, _, err := resolveCategory(*project, args[0])
				if err != nil {
					return err
				}
				renamed, err = operations.RenameCategory(project, cat.ID, name)
				if errors.Is(err, domain.ErrDuplicateCategoryName) {
					return fmt.Errorf("category %s already exists", asTyped(strings.TrimSpace(name)))
				}
				after = operations.Clone(*project)
				return err
			})
			if err != nil {
				return err
			}
			return writeCategoryResult(cmd.OutOrStdout(), after, renamed.ID, fmt.Sprintf("Renamed category to: %s", renamed.Name))
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "new category name")

	return cmd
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
			store, project, err := loadStoreAndProject(projectSelector(cmd, nil))
			if err != nil {
				return err
			}

			cat, _, err := resolveCategory(project, args[0])
			if err != nil {
				return err
			}

			rows, tasks, notes := categoryLoad(*cat)
			if rows > 0 && !force {
				parts := []string{fmt.Sprintf("%d tasks", tasks)}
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

			// Re-resolve under the project flock so a concurrent writer can't
			// shift indices between the prompt and the actual delete, and
			// re-check the task count so the destructive guard isn't bypassed
			// by tasks added between the unlocked load and the locked delete.
			var deletedName string
			_, err = store.WithProjectLocked(project.ID, func(p *domain.Project) error {
				lockedCat, idx, rerr := resolveCategory(*p, args[0])
				if rerr != nil {
					return rerr
				}
				if lockedRows, _, _ := categoryLoad(*lockedCat); !force && lockedRows > rows {
					return fmt.Errorf("category %s gained tasks since the prompt; re-run with --yes to confirm", asTyped(lockedCat.Name))
				}
				deletedName = lockedCat.Name
				return p.RemoveCategory(idx)
			})
			if err != nil {
				return err
			}

			writeSuccess(cmd.OutOrStdout(), fmt.Sprintf("Deleted category: %s", deletedName))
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

			var moved domain.Category
			var result domain.Project
			var stayed bool
			err := withProject(projectSelector(cmd, nil), func(_ *data.Store, project *domain.Project) error {
				cat, _, err := resolveCategory(*project, args[0])
				if err != nil {
					return err
				}
				moved = *cat
				order := categoryOrder(*project)
				if err := placeCategory(project, cat.ID, before, after, first, last, down-up); err != nil {
					return err
				}
				stayed = slices.Equal(order, categoryOrder(*project))
				result = operations.Clone(*project)
				return nil
			})
			if err != nil {
				return err
			}
			at, _ := result.FindCategoryByID(moved.ID)
			msg := fmt.Sprintf("Moved category %s to place %d of %d", moved.Name, at+1, len(result.Categories()))
			if stayed {
				msg = fmt.Sprintf("Category %s is already there, at place %d of %d", moved.Name, at+1, len(result.Categories()))
			}
			return writeCategoryResult(cmd.OutOrStdout(), result, moved.ID, msg)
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

// placeText says where category i sits: "2 of 9, above dispatch 4".
func placeText(cats []domain.Category, i int) string {
	position, count := listedPlace(cats, i)
	text := fmt.Sprintf("%d of %d", position, count)
	if above, below := neighbours(cats, i); above != "" {
		text += ", above " + above
	} else if below != "" {
		text += ", below " + below
	}
	return text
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
	case first:
		if p.Categories()[0].ID == id {
			return nil
		}
		above = p.Categories()[0].ID
	case last:
	default:
		for i := range max(steps, -steps) {
			if err := operations.ShiftCategories(p, []string{id}, sign(steps)); err != nil {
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

func sign(n int) int {
	if n < 0 {
		return -1
	}
	return 1
}
