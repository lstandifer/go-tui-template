package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// execute runs the command tree with args and returns its combined output.
func execute(t *testing.T, args ...string) (string, error) {
	t.Helper()

	var out bytes.Buffer

	root := NewRootCmd()
	root.SetArgs(args)
	root.SetOut(&out)
	root.SetErr(&out)

	err := root.ExecuteContext(context.Background())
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
