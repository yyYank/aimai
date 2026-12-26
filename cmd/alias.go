package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newAliasCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "alias",
		Short: `claude と codex を aimai 経由にする alias を表示する。例: eval "$(aimai alias)"`,
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			for _, name := range agents {
				if _, err := fmt.Fprintf(c.OutOrStdout(), "alias %s='aimai %s'\n", name, name); err != nil {
					return err
				}
			}
			return nil
		},
	}
}
