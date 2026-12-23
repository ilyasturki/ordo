package cli

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// strict makes every command under cmd refuse an argument or a subcommand it doesn't know.
func strict(cmd *cobra.Command) {
	switch {
	case !cmd.HasParent():
		// cobra refuses an unknown command on the root by itself.
	case cmd.RunE == nil && cmd.Run == nil:
		cmd.RunE = func(cmd *cobra.Command, _ []string) error { return cmd.Help() }
		cmd.Args = noArgs
	case cmd.Args == nil:
		cmd.Args = noArgs
	default:
		cmd.Args = withUsage(cmd.Args)
	}
	for _, sub := range cmd.Commands() {
		strict(sub)
	}
}

func withUsage(valid cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		err := valid(cmd, args)
		if err != nil && strings.HasPrefix(err.Error(), "accepts ") {
			return fmt.Errorf("too many arguments: got %d\n\nUsage:\n  %s", len(args), cmd.UseLine())
		}
		return err
	}
}

func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	if !cmd.HasAvailableSubCommands() {
		return fmt.Errorf("unexpected argument %q: `%s` takes none\nRun `%[2]s --help` for what it takes", args[0], cmd.CommandPath())
	}
	var names []string
	for _, sub := range cmd.Commands() {
		if sub.IsAvailableCommand() {
			names = append(names, sub.Name())
		}
	}
	return fmt.Errorf("unknown command %q for %q: use one of %s", args[0], cmd.CommandPath(), strings.Join(names, ", "))
}

// newHelpCmd is cobra's, except that an unknown topic fails.
func newHelpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "help [command]",
		Short: "Help about any command",
		Args:  cobra.ArbitraryArgs,
		ValidArgsFunction: func(cmd *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
			topic, _, err := cmd.Root().Find(args)
			if err != nil {
				return nil, cobra.ShellCompDirectiveNoFileComp
			}
			var names []string
			for _, sub := range topic.Commands() {
				if sub.IsAvailableCommand() {
					names = append(names, sub.Name())
				}
			}
			return names, cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			topic, rest, err := cmd.Root().Find(args)
			if err != nil || topic == nil || len(rest) > 0 {
				return fmt.Errorf("no help topic %q: run `ordo --help` for the commands", strings.Join(args, " "))
			}
			return topic.Help()
		},
	}
}

func flagError(cmd *cobra.Command, err error) error {
	return fmt.Errorf("%w\nRun `%s --help` for the flags; a title or value that starts with - goes after --, with every flag before it",
		err, cmd.CommandPath())
}

// reportError prints err as cobra does, or as JSON when the command line asked for it.
func reportError(w io.Writer, args []string, err error) {
	if end := slices.Index(args, "--"); end >= 0 {
		args = args[:end]
	}
	// A line refused before its flags were read has not set "json" yet.
	if viper.GetBool("json") || slices.Contains(args, "--json") || slices.Contains(args, "-j") {
		var ambiguous *ambiguousError
		var matches []Match
		if errors.As(err, &ambiguous) {
			matches = ambiguous.matches
		}
		_ = writeJSON(w, struct {
			Error   string  `json:"error"`
			Matches []Match `json:"matches,omitempty"`
		}{err.Error(), matches})
		return
	}
	fmt.Fprintln(w, "Error:", err.Error())
}
