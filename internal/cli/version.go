package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/lesliestandifer/go-template/internal/buildinfo"
)

// newVersionCmd prints detailed build information.
//
// Fang also installs a --version flag from the version passed to fang.Execute;
// this command exists for the fuller commit/date/platform breakdown.
func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show build information",
		Args:  cobra.NoArgs,

		RunE: func(cmd *cobra.Command, _ []string) error {
			fmt.Fprintln(cmd.OutOrStdout(), buildinfo.String())
			return nil
		},
	}
}
