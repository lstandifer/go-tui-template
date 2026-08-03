package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/lesliestandifer/go-template/internal/config"
)

// newConfigCmd prints the fully resolved configuration. Pointers-to-pointer are
// used because the config is loaded in the root command's PersistentPreRunE,
// which runs after this command is constructed.
func newConfigCmd(cfg **config.Config, path *string) *cobra.Command {
	return &cobra.Command{
		Use:   "config",
		Short: "Show the resolved configuration",
		Long: "Prints the configuration after merging every source, which makes it easy\n" +
			"to see which value actually won.",
		Args: cobra.NoArgs,

		RunE: func(cmd *cobra.Command, _ []string) error {
			c := *cfg
			out := cmd.OutOrStdout()

			source := *path
			if source == "" {
				source = "(none — using defaults)"
			}

			fmt.Fprintf(out, "config file: %s\n", source)
			fmt.Fprintf(out, "log_level:   %s\n", c.LogLevel)
			fmt.Fprintf(out, "ui.theme:    %s\n", c.UI.Theme)
			fmt.Fprintf(out, "ui.mouse:    %t\n", c.UI.Mouse)

			return nil
		},
	}
}
