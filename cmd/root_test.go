package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

// The cobra-cli layout keeps the command tree in package-level variables, so
// state survives between executions: a flag set by one test would still read as
// "changed" in the next, and the resolved config would linger. Tests here must
// therefore reset that state and must not run in parallel.
func reset() {
	cfgFile, cfg, cfgPath, v = "", nil, "", nil

	resetFlags := func(fs *pflag.FlagSet) {
		fs.VisitAll(func(f *pflag.Flag) {
			f.Changed = false
			_ = f.Value.Set(f.DefValue)
		})
	}

	resetFlags(rootCmd.PersistentFlags())
	resetFlags(rootCmd.Flags())
	for _, c := range rootCmd.Commands() {
		resetFlags(c.Flags())
	}
}

// execute runs the command tree with args and returns its combined output.
func execute(t *testing.T, args ...string) (string, error) {
	t.Helper()

	reset()

	var out bytes.Buffer
	rootCmd.SetArgs(args)
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)

	err := rootCmd.ExecuteContext(context.Background())
	return out.String(), err
}

func TestVersionCommand(t *testing.T) {
	out, err := execute(t, "version")
	if err != nil {
		t.Fatalf("version: %v", err)
	}

	if !strings.Contains(out, "version:") {
		t.Errorf("version output missing version line:\n%s", out)
	}
}

func TestConfigCommandUsesDefaults(t *testing.T) {
	out, err := execute(t, "config")
	if err != nil {
		t.Fatalf("config: %v", err)
	}

	for _, want := range []string{"log_level:   info", "ui.theme:    dark", "ui.mouse:    true"} {
		if !strings.Contains(out, want) {
			t.Errorf("config output missing %q:\n%s", want, out)
		}
	}
}

func TestFlagsOverrideDefaults(t *testing.T) {
	out, err := execute(t, "config", "--theme", "light", "--log-level", "debug", "--mouse=false")
	if err != nil {
		t.Fatalf("config: %v", err)
	}

	for _, want := range []string{"log_level:   debug", "ui.theme:    light", "ui.mouse:    false"} {
		if !strings.Contains(out, want) {
			t.Errorf("config output missing %q:\n%s", want, out)
		}
	}
}

// TestFlagsOutrankFile is the reason bindFlags only binds changed flags: an
// unset flag's default must not shadow a value the user put in a config file.
func TestFlagsOutrankFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("log_level: warn\nui:\n  theme: light\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// theme comes from the flag; log_level must still come from the file even
	// though --log-level has a non-empty default.
	out, err := execute(t, "config", "--config", path, "--theme", "dark")
	if err != nil {
		t.Fatalf("config: %v", err)
	}

	if !strings.Contains(out, "ui.theme:    dark") {
		t.Errorf("flag did not override file:\n%s", out)
	}
	if !strings.Contains(out, "log_level:   warn") {
		t.Errorf("unset flag's default shadowed the config file:\n%s", out)
	}
}

// TestStateDoesNotLeakBetweenRuns guards the reset helper itself. Without it,
// this would read the theme set by the previous test.
func TestStateDoesNotLeakBetweenRuns(t *testing.T) {
	if _, err := execute(t, "config", "--theme", "light"); err != nil {
		t.Fatalf("first run: %v", err)
	}

	out, err := execute(t, "config")
	if err != nil {
		t.Fatalf("second run: %v", err)
	}

	if !strings.Contains(out, "ui.theme:    dark") {
		t.Errorf("flag from the previous run leaked into this one:\n%s", out)
	}
}

func TestInvalidValueIsRejected(t *testing.T) {
	if _, err := execute(t, "config", "--theme", "chartreuse"); err == nil {
		t.Error("expected an error for an invalid theme, got nil")
	}
}

func TestMissingConfigFileIsAnError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope.yaml")

	if _, err := execute(t, "config", "--config", missing); err == nil {
		t.Error("expected an error for an explicitly named missing config file, got nil")
	}
}
