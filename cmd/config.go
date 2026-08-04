/*
Copyright © 2026 Leslie Standifer lesliestandifer@msn.com
built by go
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/lesliestandifer/go-template/internal/config"
)

// configCmd represents the config command.
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Show the resolved configuration",
	Long: fmt.Sprintf(`Prints the configuration after merging every source, which makes it easy
to see which value actually won.

Precedence, highest first: flags, environment (%s_*), config file, defaults.`, config.EnvPrefix),
	Args: cobra.NoArgs,

	RunE: func(cmd *cobra.Command, _ []string) error {
		source := cfgPath
		if source == "" {
			source = "(none — using defaults)"
		}

		_, err := fmt.Fprintf(cmd.OutOrStdout(),
			"config file: %s\nlog_level:   %s\nui.theme:    %s\nui.mouse:    %t\n",
			source, cfg.LogLevel, cfg.UI.Theme, cfg.UI.Mouse,
		)

		return err
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
}
