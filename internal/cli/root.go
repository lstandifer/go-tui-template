// Package cli assembles the command tree.
//
// Layering: cobra defines the commands and flags, viper resolves configuration
// from all sources, and fang wraps execution to supply styled help, styled
// errors, shell completions, a man page, and signal handling.
package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/lesliestandifer/go-template/internal/config"
	"github.com/lesliestandifer/go-template/internal/tui"
)

// AppName is the binary name; it also drives the config directory lookup.
const AppName = "go-template"

// Execute is deliberately not part of this package — see cmd/go-template/main.go,
// which calls fang.Execute with the command returned by NewRootCmd.

// NewRootCmd builds the command tree. It returns a fresh tree on every call so
// tests can execute commands in isolation.
func NewRootCmd() *cobra.Command {
	var (
		v          = config.New(AppName)
		cfgFile    string
		cfg        *config.Config
		configPath string
	)

	root := &cobra.Command{
		Use:   AppName,
		Short: "A template for building terminal applications in Go",
		Long: "A starting point for Go TUI applications, wiring together Cobra, Viper,\n" +
			"Fang, Bubble Tea, Bubbles, Lip Gloss, and BubbleZone.\n\n" +
			"Running it with no subcommand launches the TUI.",

		// Errors from a command are usage problems only at parse time; past
		// that, printing usage on every runtime failure is just noise.
		SilenceUsage: true,

		// Fang renders errors itself, so cobra shouldn't also print them.
		SilenceErrors: true,

		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			if cfgFile != "" {
				v.SetConfigFile(cfgFile)
			}

			if err := bindFlags(v, cmd); err != nil {
				return err
			}

			loaded, err := config.Load(v)
			if err != nil {
				return err
			}

			cfg, configPath = loaded, config.FileUsed(v)
			return nil
		},

		RunE: func(cmd *cobra.Command, _ []string) error {
			return tui.Run(cmd.Context(), cfg, configPath)
		},
	}

	root.PersistentFlags().StringVar(&cfgFile, "config", "",
		"config file (default: ./config.yaml or $XDG_CONFIG_HOME/"+AppName+"/config.yaml)")
	root.PersistentFlags().String("log-level", "info", "log level (debug, info, warn, error)")
	root.PersistentFlags().String("theme", "dark", "colour theme (dark, light)")
	root.PersistentFlags().Bool("mouse", true, "enable mouse support in the TUI")

	root.AddCommand(
		newConfigCmd(&cfg, &configPath),
		newVersionCmd(),
	)

	return root
}

// flagToKey maps a command-line flag to its configuration key. Keeping the
// mapping explicit means a flag rename can't silently detach from its config
// key the way a naming convention would.
var flagToKey = map[string]string{
	"log-level": "log_level",
	"theme":     "ui.theme",
	"mouse":     "ui.mouse",
}

// bindFlags binds only the flags the user actually set, so that an unset flag's
// default doesn't outrank a value from the config file or environment.
func bindFlags(v *viper.Viper, cmd *cobra.Command) error {
	var err error

	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		if err != nil || !f.Changed {
			return
		}

		key, ok := flagToKey[f.Name]
		if !ok {
			return
		}

		if bindErr := v.BindPFlag(key, f); bindErr != nil {
			err = fmt.Errorf("bind flag %q: %w", f.Name, bindErr)
		}
	})

	return err
}

// Run is a convenience wrapper used by tests; production code goes through
// fang.Execute in main.
func Run(ctx context.Context, args []string) error {
	root := NewRootCmd()
	root.SetArgs(args)
	return root.ExecuteContext(ctx)
}
