/*
Copyright © 2026 Leslie Standifer
built by go
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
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
		_, err := fmt.Fprintln(cmd.OutOrStdout(), build.String())
		return err
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
