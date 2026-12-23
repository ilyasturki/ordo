package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ilyasturki/ordo"
)

func newChangelogCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "changelog",
		Short: "Print the changelog",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if getOutputFormat() == FormatJSON {
				return writeJSON(cmd.OutOrStdout(), struct {
					Changelog string `json:"changelog"`
				}{ordo.Changelog})
			}
			_, err := fmt.Fprint(cmd.OutOrStdout(), ordo.Changelog)
			return err
		},
	}
}
