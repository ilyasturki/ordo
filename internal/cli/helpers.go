package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/ilyasturki/ordo/internal/domain"
)

// argHint returns a short description of what an argument placeholder accepts,
// or "" if no extra hint is useful.
func argHint(name string) string {
	switch name {
	case "task":
		return "task title or ID (full or 4+ char prefix)"
	case "row":
		return "task or note title, or the ID (full or 4+ char prefix) of a task, a note or a separator"
	case "category":
		return "category name or ID (full or 4+ char prefix)"
	case "project":
		return "project name or ID"
	case "input":
		return "a markdown or JSON file written by `ordo export`"
	case "file":
		return "png, jpeg, gif or webp image, or - to read it from stdin"
	}
	return ""
}

func atLeast(valid cobra.PositionalArgs, names ...string) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) < len(names) {
			return exactArgs(names...)(cmd, args)
		}
		return valid(cmd, args)
	}
}

// examples are the arguments a command shows when one is missing.
var examples = map[string]string{
	"ordo task show":       `"Fix login"`,
	"ordo task add":        `"Fix login" -C "dispatch 6"`,
	"ordo task edit":       `"Fix login" --title "Fix the login form"`,
	"ordo task delete":     `"Fix login"`,
	"ordo task status":     `"Fix login" completed`,
	"ordo task priority":   `"Fix login" high`,
	"ordo task move":       `"Fix login" "dispatch 6"`,
	"ordo task attach":     `"Fix login" shot.png`,
	"ordo category show":   `"dispatch 6"`,
	"ordo category add":    `"dispatch 7"`,
	"ordo category edit":   `"dispatch 6" --name "dispatch 7"`,
	"ordo category delete": `"dispatch 6"`,
	"ordo category move":   `"dispatch 6" --first`,
	"ordo project add":     `Home`,
	"ordo project group":   `Home Work`,
	"ordo project pin":     `Home`,
	"ordo project unpin":   `Home`,
	"ordo project link":    `Home`,
	"ordo import":          `backup.md`,
	"ordo config set":      `status_display icons`,
	"ordo serve revoke":    `"Ana's phone"`,
}

// exactArgs validates positional argument count and produces a clearer error
// than cobra.ExactArgs when args are missing or extra. Each name describes the
// expected positional in order, e.g. exactArgs("task", "status").
func exactArgs(names ...string) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) == len(names) {
			return nil
		}
		if len(args) < len(names) {
			missing := names[len(args):]
			placeholders := make([]string, len(missing))
			var hints []string
			for i, n := range missing {
				placeholders[i] = "<" + n + ">"
				if h := argHint(n); h != "" {
					hints = append(hints, "  <"+n+">: "+h)
				}
			}
			msg := fmt.Sprintf("missing argument: %s", strings.Join(placeholders, " "))
			if len(hints) > 0 {
				msg += "\n\n" + strings.Join(hints, "\n")
			}
			msg += "\n\nUsage:\n  " + cmd.UseLine()
			if example := examples[cmd.CommandPath()]; example != "" {
				msg += "\n\nExample:\n  " + cmd.CommandPath() + " " + example
			}
			return errors.New(msg)
		}
		return fmt.Errorf("too many arguments: expected %d, got %d\n\nUsage:\n  %s", len(names), len(args), cmd.UseLine())
	}
}

// rowParent is the row t sits under in cat, empty for a row directly under the category's own note.
func rowParent(cat domain.Category, t domain.Task) string {
	if t.ParentID == cat.ID && !cat.Loose {
		return ""
	}
	return t.ParentID
}

func rowNoun(t domain.Task) string {
	switch {
	// A note at the top level is a category.
	case t.IsNote() && t.ParentID == "":
		return "category"
	case t.IsNote():
		return "note"
	case t.IsSeparator():
		return "separator"
	}
	return "task"
}

func rowName(t domain.Task) string {
	if strings.TrimSpace(t.Title) == "" {
		return rowNoun(t)
	}
	return fmt.Sprintf("%s %q", rowNoun(t), clip(t.Title))
}

// rowTitle is what names a row in a message, its noun when it has no title.
func rowTitle(t domain.Task) string {
	return cmp.Or(strings.TrimSpace(t.Title), rowNoun(t))
}

const titleMax = 100

// clip is a title cut to titleMax characters, so that one long title doesn't bury a listing or an error.
func clip(title string) string {
	if utf8.RuneCountInString(title) <= titleMax {
		return title
	}
	return string([]rune(title)[:titleMax-1]) + "…"
}

func plurals(noun string) string {
	if stem, ok := strings.CutSuffix(noun, "y"); ok {
		return stem + "ies"
	}
	return noun + "s"
}

func parseKind(name string) (string, error) {
	switch name {
	case "", "task":
		return "", nil
	case domain.KindNote, domain.KindSeparator:
		return name, nil
	}
	return "", fmt.Errorf("invalid kind %q: use task, note or separator", clip(name))
}

// atLeastArgs is exactArgs for a command whose first name repeats.
func atLeastArgs(n int, names ...string) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) >= n {
			return nil
		}
		return exactArgs(names...)(cmd, args)
	}
}

var errNotATerminal = errors.New("stdin is not a terminal, so nothing can answer the prompt: pass --yes to delete without asking")

// A stdin file that is no terminal is refused, so a script fails instead of hanging.
func confirm(cmd *cobra.Command, question string) (bool, error) {
	in := cmd.InOrStdin()
	if f, ok := in.(*os.File); ok && !term.IsTerminal(f.Fd()) {
		return false, fmt.Errorf("nothing deleted. %s %w", question, errNotATerminal)
	}
	fmt.Fprintf(cmd.ErrOrStderr(), "%s [y/N]: ", question)
	var response string
	_, _ = fmt.Fscanln(in, &response)
	if response != "y" && response != "Y" {
		fmt.Fprintln(cmd.ErrOrStderr(), "Cancelled, nothing deleted.")
		return false, nil
	}
	return true, nil
}

func addYesFlag(cmd *cobra.Command, yes *bool) {
	cmd.Flags().BoolVarP(yes, "yes", "y", false, "delete without asking")
	cmd.Flags().BoolVarP(yes, "force", "f", false, "same as --yes")
	_ = cmd.Flags().MarkHidden("force")
}

// An empty value, an unset shell variable most often, would read as the flag left out.
func emptyFlag(cmd *cobra.Command, names ...string) error {
	for _, name := range names {
		if f := cmd.Flags().Lookup(name); f.Changed && strings.TrimSpace(f.Value.String()) == "" {
			return fmt.Errorf("--%s is empty: give it a name or an ID, or leave it out", name)
		}
	}
	return nil
}

// readText is value, or stdin's content when value is "-".
func readText(cmd *cobra.Command, value string) (string, error) {
	if value != "-" {
		return value, nil
	}
	var raw []byte
	// A terminal pipes nothing: reading it would only wait.
	if f, ok := cmd.InOrStdin().(*os.File); !ok || !term.IsTerminal(f.Fd()) {
		var err error
		if raw, err = io.ReadAll(cmd.InOrStdin()); err != nil {
			return "", err
		}
	}
	text := strings.TrimRight(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	if strings.TrimSpace(text) == "" {
		return "", errors.New(`nothing was piped in for "-", so nothing was written: --description "" clears a description`)
	}
	return text, nil
}
