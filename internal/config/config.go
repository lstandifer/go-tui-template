// Package config loads application configuration from (in increasing order of
// precedence) built-in defaults, a config file, environment variables, and
// command-line flags.
//
// Flag binding happens in internal/cli so that this package stays free of any
// cobra dependency and remains trivially testable.
package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// EnvPrefix namespaces environment variables, e.g. APP_UI_THEME.
const EnvPrefix = "APP"

// Config is the fully resolved application configuration.
type Config struct {
	LogLevel string `mapstructure:"log_level"`
	UI       UI     `mapstructure:"ui"`
}

// UI holds presentation settings for the terminal interface.
type UI struct {
	Theme string `mapstructure:"theme"`
	Mouse bool   `mapstructure:"mouse"`
}

// Validate reports whether the configuration is usable.
func (c *Config) Validate() error {
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid log_level %q: want one of debug, info, warn, error", c.LogLevel)
	}

	switch c.UI.Theme {
	case "dark", "light":
	default:
		return fmt.Errorf("invalid ui.theme %q: want one of dark, light", c.UI.Theme)
	}

	return nil
}

// SetDefaults registers the built-in defaults on v. Exported so that callers
// wiring up flags can reuse the same values as the flag defaults.
func SetDefaults(v *viper.Viper) {
	v.SetDefault("log_level", "info")
	v.SetDefault("ui.theme", "dark")
	v.SetDefault("ui.mouse", true)
}

// New returns a viper instance configured with this application's defaults,
// search paths, and environment-variable bindings. It does not read any file;
// call Load for that.
//
// appName determines both the config file base name and the directory searched
// under the user's config home.
func New(appName string) *viper.Viper {
	v := viper.New()

	SetDefaults(v)

	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath(fmt.Sprintf("$XDG_CONFIG_HOME/%s", appName))
	v.AddConfigPath(fmt.Sprintf("$HOME/.config/%s", appName))

	// APP_UI_THEME -> ui.theme
	v.SetEnvPrefix(EnvPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	return v
}

// Load reads the config file if one is present and unmarshals the result.
//
// A missing config file is not an error: defaults, environment variables, and
// flags are enough to run. A malformed one is.
func Load(v *viper.Viper) (*Config, error) {
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// FileUsed reports the config file that was loaded, or "" when running purely
// on defaults, environment, and flags.
func FileUsed(v *viper.Viper) string { return v.ConfigFileUsed() }
