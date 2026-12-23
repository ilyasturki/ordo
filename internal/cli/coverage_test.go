package cli

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// The commands no script can run with success (no terminal, no shell named), or whose output is no JSON.
var (
	cannotSucceed = []string{"ordo", "ordo pick", "ordo completion"}
	printsNoJSON  = []string{
		"ordo", "ordo pick", "ordo serve", "ordo help", "ordo changelog",
		"ordo completion bash", "ordo completion zsh", "ordo completion fish",
	}
)

func TestEveryCommandAndFlagHasAScript(t *testing.T) {
	root := newRootCmd()
	ran := map[string]bool{}
	for _, file := range scriptFiles(t) {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		ar := parseArchive(string(raw))
		i := slices.IndexFunc(ar.files, func(s section) bool { return s.name == "script" })
		if i < 0 {
			t.Fatalf("%s: no script", file)
		}
		commands, err := scriptCommands(ar.files[i].data)
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		for _, c := range commands {
			cmd, _, err := root.Find(c.args)
			if err != nil {
				continue
			}
			if !c.fails {
				ran[cmd.CommandPath()] = true
			}
			cmd.InheritedFlags()
			for _, arg := range c.args {
				if arg == "--" {
					break
				}
				var flag *pflag.Flag
				if name, long := strings.CutPrefix(arg, "--"); long {
					name, _, _ = strings.Cut(name, "=")
					flag = cmd.Flag(name)
				} else if len(arg) == 2 && arg[0] == '-' {
					flag = cmd.Flags().ShorthandLookup(arg[1:])
				}
				// A hidden flag is a refusal or an old spelling: a run that fails covers it.
				if flag == nil || c.fails && !flag.Hidden {
					continue
				}
				ran[cmd.CommandPath()+" --"+flag.Name] = true
				if root.PersistentFlags().Lookup(flag.Name) == flag {
					ran["--"+flag.Name] = true
				}
			}
		}
	}

	var check func(*cobra.Command)
	check = func(cmd *cobra.Command) {
		path := cmd.CommandPath()
		if cmd.Runnable() && !cmd.Hidden && !slices.Contains(cannotSucceed, path) {
			if !ran[path] {
				t.Errorf("no script runs `%s` with success", path)
			}
			if !ran[path+" --json"] && !slices.Contains(printsNoJSON, path) && !cmd.HasAvailableSubCommands() {
				t.Errorf("no script runs `%s` with --json", path)
			}
			cmd.LocalNonPersistentFlags().VisitAll(func(f *pflag.Flag) {
				if f.Name != "help" && !ran[path+" --"+f.Name] {
					t.Errorf("no script runs `%s` with --%s", path, f.Name)
				}
			})
		}
		for _, sub := range cmd.Commands() {
			check(sub)
		}
	}
	check(root)
	root.PersistentFlags().VisitAll(func(f *pflag.Flag) {
		if !ran["--"+f.Name] {
			t.Errorf("no script uses --%s", f.Name)
		}
	})
}
