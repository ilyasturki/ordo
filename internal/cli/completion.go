package cli

import (
	"errors"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ilyasturki/ordo/internal/app"
	"github.com/ilyasturki/ordo/internal/domain"
)

func newCompletionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "completion [bash|zsh|fish]",
		Short: "Generate shell completion script",
		Long: `Generate shell completion script for ordo.

Bash:
  $ source <(ordo completion bash)
  # Persist: ordo completion bash > /etc/bash_completion.d/ordo

Zsh:
  $ ordo completion zsh > "${fpath[1]}/_ordo"

Fish:
  $ ordo completion fish > ~/.config/fish/completions/ordo.fish
`,
		ValidArgs: []string{"bash", "zsh", "fish"},
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 || !slices.Contains(cmd.ValidArgs, args[0]) {
				return errors.New("say which shell: `ordo completion bash`, `zsh` or `fish`")
			}
			return nil
		},
		DisableFlagsInUseLine: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return cmd.Root().GenBashCompletion(os.Stdout)
			case "zsh":
				return cmd.Root().GenZshCompletion(os.Stdout)
			case "fish":
				return cmd.Root().GenFishCompletion(os.Stdout, true)
			}
			return nil
		},
	}
	return cmd
}

func completeProjects(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	store, err := storeFromViper()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	projects, err := store.ReadableProjects()
	if projects == nil && err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	var completions []string
	for _, p := range projects {
		completions = append(completions, p.Name)
	}
	return completions, cobra.ShellCompDirectiveNoFileComp
}

func completeProjectThenGroup(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 0 {
		return completeProjects(cmd, args, toComplete)
	}
	if len(args) > 1 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	store, err := storeFromViper()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	projects, err := store.ReadableProjects()
	if projects == nil && err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	return app.ProjectGroups(projects), cobra.ShellCompDirectiveNoFileComp
}

// completeStatusList completes the status after the last comma of -s.
func completeStatusList(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	statuses, directive := completeStatuses(cmd, args, toComplete)
	if i := strings.LastIndex(toComplete, ","); i >= 0 {
		taken := strings.Split(toComplete[:i], ",")
		statuses = slices.DeleteFunc(statuses, func(s string) bool { return slices.Contains(taken, s) })
		for j := range statuses {
			statuses[j] = toComplete[:i+1] + statuses[j]
		}
	}
	return statuses, directive
}

func completeTasks(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	project, err := completionProject()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	var completions []string
	for _, cat := range project.Categories() {
		completions = append(completions, cat.ID)
		for _, row := range cat.Tasks {
			completions = append(completions, row.ID)
		}
	}
	return completions, cobra.ShellCompDirectiveNoFileComp
}

func completeParents(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	project, err := completionProject()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	var completions []string
	for _, cat := range project.Categories() {
		if project.Tasks[cat.Index].Nests() {
			completions = append(completions, cat.ID)
		}
		for _, row := range cat.Tasks {
			if row.Nests() {
				completions = append(completions, row.ID)
			}
		}
	}
	return completions, cobra.ShellCompDirectiveNoFileComp
}

func completeCategories(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	project, err := completionProject()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	var completions []string
	for _, cat := range project.Categories() {
		completions = append(completions, cat.Name)
	}
	return completions, cobra.ShellCompDirectiveNoFileComp
}

func completionProject() (domain.Project, error) {
	store, err := storeFromViper()
	if err != nil {
		return domain.Project{}, err
	}
	return store.LoadProject(projectSelector(nil, nil))
}

func completeStatuses(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	return []string{
		domain.StatusTodo,
		domain.StatusInProgress,
		domain.StatusCompleted,
		domain.StatusCancelled,
	}, cobra.ShellCompDirectiveNoFileComp
}

func completePriorities(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	names := make([]string, len(domain.PriorityOrder))
	for i, p := range domain.PriorityOrder {
		names[i] = priorityName(p)
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}

func completeKinds(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	return []string{"task", domain.KindNote, domain.KindSeparator}, cobra.ShellCompDirectiveNoFileComp
}

func completeExportFormats(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	return []string{"json", "markdown"}, cobra.ShellCompDirectiveNoFileComp
}
