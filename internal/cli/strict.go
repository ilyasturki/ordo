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

// renamed is where each command that groups others keeps a rename.
var renamed = map[string]string{
	"ordo category": `ordo category edit <category> --name <new name>`,
	"ordo project":  `ordo project edit <project> --name <new name>`,
	"ordo task":     `ordo task edit <task> --title <new title>`,
}

var aliased = map[string]string{"remove": "delete", "rm": "delete", "create": "add", "new": "add", "mv": "move"}

// unknownSubcommand refuses a line naming a subcommand that isn't one, which cobra would answer
// with the group's help or a complaint about that subcommand's flags.
func unknownSubcommand(root *cobra.Command, args []string) error {
	cmd, rest, err := root.Find(args)
	if err != nil || cmd == root || !cmd.HasAvailableSubCommands() {
		return nil
	}
	name := ""
	for i := 0; i < len(rest) && name == ""; i++ {
		arg := rest[i]
		switch {
		case arg == "--":
			return nil
		case !strings.HasPrefix(arg, "-"):
			name = arg
		case !strings.Contains(arg, "="):
			flag := cmd.Flag(strings.TrimLeft(arg, "-"))
			if len(arg) == 2 {
				flag = cmd.Root().PersistentFlags().ShorthandLookup(arg[1:])
			}
			if flag != nil && flag.NoOptDefVal == "" {
				i++
			}
		}
	}
	if name == "" {
		return nil
	}
	if right := renamed[cmd.CommandPath()]; right != "" && name == "rename" {
		return fmt.Errorf("unknown command %q for %q: a rename is `%s`", name, cmd.CommandPath(), right)
	}
	if sub, _, err := cmd.Find([]string{aliased[name]}); err == nil && sub != cmd {
		return fmt.Errorf("unknown command %q for %q: it is `%s`", name, cmd.CommandPath(), sub.CommandPath())
	}
	return noArgs(cmd, []string{name})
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
