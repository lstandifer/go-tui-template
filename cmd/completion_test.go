package cmd

import (
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestRegisterCompletionsSucceeds guards the ignored errors in
// registerCompletions: RegisterFlagCompletionFunc fails on an unknown flag
// name, so a typo there would silently drop that flag's completions.
//
// A fresh command is used because registering twice on the same flag is itself
// an error, and rootCmd already registered during init().
func TestRegisterCompletionsSucceeds(t *testing.T) {
	c := &cobra.Command{Use: "probe"}
	c.PersistentFlags().String("config", "", "")
	c.PersistentFlags().String("log-level", "info", "")
	c.PersistentFlags().String("theme", "dark", "")

	for _, flag := range []string{"config", "log-level", "theme"} {
		if c.Flags().Lookup(flag) == nil && c.PersistentFlags().Lookup(flag) == nil {
			t.Fatalf("test setup is missing flag %q", flag)
		}
	}

	registerCompletions(c)

	// Re-registering returns an error, which proves the first call took effect.
	for _, flag := range []string{"config", "log-level", "theme"} {
		err := c.RegisterFlagCompletionFunc(flag,
			func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
				return nil, cobra.ShellCompDirectiveNoFileComp
			})
		if err == nil {
			t.Errorf("flag %q was never registered by registerCompletions", flag)
		}
	}
}

// TestFlagCompletionValues runs the real completion path the shell uses.
func TestFlagCompletionValues(t *testing.T) {
	tests := []struct {
		flag string
		want []string
	}{
		{"theme", []string{"dark", "light"}},
		{"log-level", []string{"debug", "info", "warn", "error"}},
	}

	for _, tc := range tests {
		t.Run(tc.flag, func(t *testing.T) {
			out, err := execute(t, cobra.ShellCompNoDescRequestCmd, "--"+tc.flag, "")
			if err != nil {
				t.Fatalf("__completeNoDesc: %v", err)
			}

			got := completionCandidates(out)
			for _, want := range tc.want {
				if !slices.Contains(got, want) {
					t.Errorf("--%s completions %v missing %q", tc.flag, got, want)
				}
			}
			if len(got) != len(tc.want) {
				t.Errorf("--%s completions = %v, want exactly %v", tc.flag, got, tc.want)
			}
		})
	}
}

// TestCompletionValuesMatchValidation keeps the suggested values honest: every
// value the shell offers must actually survive config validation.
func TestCompletionValuesMatchValidation(t *testing.T) {
	out, err := execute(t, cobra.ShellCompNoDescRequestCmd, "--theme", "")
	if err != nil {
		t.Fatalf("__completeNoDesc: %v", err)
	}

	for _, candidate := range completionCandidates(out) {
		if _, err := execute(t, "config", "--theme", candidate); err != nil {
			t.Errorf("completion offers --theme %q but it fails validation: %v", candidate, err)
		}
	}
}

func TestSubcommandsAreCompleted(t *testing.T) {
	out, err := execute(t, cobra.ShellCompNoDescRequestCmd, "")
	if err != nil {
		t.Fatalf("__completeNoDesc: %v", err)
	}

	got := completionCandidates(out)
	for _, want := range []string{"completion", "config", "version"} {
		if !slices.Contains(got, want) {
			t.Errorf("subcommand completions %v missing %q", got, want)
		}
	}
}

// completionCandidates strips cobra's trailing directive lines, leaving just
// the suggestions.
func completionCandidates(out string) []string {
	var candidates []string

	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, ":") || strings.HasPrefix(line, "Completion ended") {
			continue
		}
		// Descriptions follow a tab; keep only the value.
		candidates = append(candidates, strings.SplitN(line, "\t", 2)[0])
	}

	return candidates
}
