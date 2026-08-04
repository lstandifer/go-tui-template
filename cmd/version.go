/*
Copyright © 2026 Leslie Standifer lesliestandifer@msn.com
built by go
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/lesliestandifer/go-template/internal/buildinfo"
)

// versionCmd represents the version command.
//
// Fang also installs a --version flag from the version passed to fang.Execute;
// this command exists for the fuller commit/date/platform breakdown.
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show build information",
	Args:  cobra.NoArgs,

	RunE: func(cmd *cobra.Command, _ []string) error {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), buildinfo.String())
		return err
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
