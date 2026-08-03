/*
Copyright © 2026 Leslie Standifer lesliestandifer@msn.com
built by go
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// configCmd represents the config command.
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Show the resolved configuration",
	Long: `Prints the configuration after merging every source, which makes it easy
to see which value actually won.

Precedence, highest first: flags, environment (APP_*), config file, defaults.`,
	Args: cobra.NoArgs,

	RunE: func(cmd *cobra.Command, _ []string) error {
		out := cmd.OutOrStdout()

		source := cfgPath
		if source == "" {
			source = "(none — using defaults)"
		}

		fmt.Fprintf(out, "config file: %s\n", source)
		fmt.Fprintf(out, "log_level:   %s\n", cfg.LogLevel)
		fmt.Fprintf(out, "ui.theme:    %s\n", cfg.UI.Theme)
		fmt.Fprintf(out, "ui.mouse:    %t\n", cfg.UI.Mouse)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
}
