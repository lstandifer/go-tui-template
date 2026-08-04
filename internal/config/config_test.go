package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lesliestandifer/go-template/internal/buildinfo"
	"github.com/lesliestandifer/go-template/internal/config"
)

func TestLoadDefaults(t *testing.T) {
	t.Parallel()

	// Point the search path somewhere with no config file so we exercise the
	// "defaults only" path.
	v := config.New(buildinfo.AppName)
	v.SetConfigFile("")

	cfg, err := config.Load(v)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got, want := cfg.LogLevel, "info"; got != want {
		t.Errorf("LogLevel = %q, want %q", got, want)
	}
	if got, want := cfg.UI.Theme, "dark"; got != want {
		t.Errorf("UI.Theme = %q, want %q", got, want)
	}
	if !cfg.UI.Mouse {
		t.Error("UI.Mouse = false, want true")
	}
}

func TestLoadFromFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	writeFile(t, path, "log_level: debug\nui:\n  theme: light\n  mouse: false\n")

	v := config.New(buildinfo.AppName)
	v.SetConfigFile(path)

	cfg, err := config.Load(v)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got, want := cfg.LogLevel, "debug"; got != want {
		t.Errorf("LogLevel = %q, want %q", got, want)
	}
	if got, want := cfg.UI.Theme, "light"; got != want {
		t.Errorf("UI.Theme = %q, want %q", got, want)
	}
	if cfg.UI.Mouse {
		t.Error("UI.Mouse = true, want false")
	}
}

func TestEnvOverridesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	writeFile(t, path, "ui:\n  theme: light\n")

	t.Setenv(config.EnvPrefix+"_UI_THEME", "dark")

	v := config.New(buildinfo.AppName)
	v.SetConfigFile(path)

	cfg, err := config.Load(v)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got, want := cfg.UI.Theme, "dark"; got != want {
		t.Errorf("UI.Theme = %q, want %q (env should win over file)", got, want)
	}
}

func TestValidateRejectsUnknownValues(t *testing.T) {
	t.Parallel()

	tests := map[string]config.Config{
		"bad log level": {LogLevel: "trace", UI: config.UI{Theme: "dark"}},
		"bad theme":     {LogLevel: "info", UI: config.UI{Theme: "solarized"}},
	}

	for name, cfg := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if err := cfg.Validate(); err == nil {
				t.Error("Validate() = nil, want error")
			}
		})
	}
}

func writeFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
