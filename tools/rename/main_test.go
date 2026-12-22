package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppNameFromModule(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"github.com/you/my-app":    "my-app",
		"github.com/you/my-app/v2": "my-app",
		"example.com/tools/cli/v0": "cli",
		"single":                   "single",
		"":                         "",
	}

	for module, want := range tests {
		if got := appNameFromModule(module); got != want {
			t.Errorf("appNameFromModule(%q) = %q, want %q", module, got, want)
		}
	}
}

func TestPlanRewritesEveryFlavourOfTheName(t *testing.T) {
	t.Parallel()

	p := testPlan(t, "github.com/you/my-app", "")

	in := strings.Join([]string{
		`module github.com/lstandifer/go-tui-template`,
		`import "github.com/lstandifer/go-tui-template/internal/config"`,
		`const AppName = "go-tui-template"`,
		`GO_TUI_TEMPLATE_UI_THEME=dark`,
		`$HOME/.config/go-tui-template/config.yaml`,
	}, "\n")

	want := strings.Join([]string{
		`module github.com/you/my-app`,
		`import "github.com/you/my-app/internal/config"`,
		`const AppName = "my-app"`,
		`MY_APP_UI_THEME=dark`,
		`$HOME/.config/my-app/config.yaml`,
	}, "\n")

	if got := p.apply(in); got != want {
		t.Errorf("apply() =\n%s\nwant\n%s", got, want)
	}
}

// A new module path containing the old application name must not be rewritten
// twice — that is what the placeholder pass exists to prevent.
func TestPlanDoesNotRewriteInsideTheNewModulePath(t *testing.T) {
	t.Parallel()

	p := testPlan(t, "github.com/you/go-tui-template-fork", "forked")

	const in = `import "github.com/lstandifer/go-tui-template/internal/config"`
	const want = `import "github.com/you/go-tui-template-fork/internal/config"`

	if got := p.apply(in); got != want {
		t.Errorf("apply() = %q, want %q", got, want)
	}
}

func TestPlanReplacesCopyrightLine(t *testing.T) {
	t.Parallel()

	p := testPlan(t, "github.com/you/my-app", "")
	p.copyright = "Copyright © 2030 Ada Lovelace ada@example.com"

	const in = "/*\nCopyright © 2026 Leslie Standifer\nbuilt by go\n*/"

	got := p.apply(in)
	if strings.Contains(got, "Leslie Standifer") {
		t.Errorf("old copyright survived:\n%s", got)
	}
	if !strings.Contains(got, p.copyright) {
		t.Errorf("new copyright missing:\n%s", got)
	}
}

func TestPlanRejectsBadInput(t *testing.T) {
	t.Parallel()

	const old = "github.com/lstandifer/go-tui-template"

	for name, module := range map[string]string{
		"empty":     "",
		"unchanged": old,
		"spaces":    "github.com/you/my app",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := newPlan(old, module, "", "nobody", ""); err == nil {
				t.Errorf("newPlan(%q) = nil error, want one", module)
			}
		})
	}
}

func TestBootstrapSectionIsStripped(t *testing.T) {
	t.Parallel()

	const in = "# Title\n\n<!-- template-bootstrap:start -->\nrun the tool\n<!-- template-bootstrap:end -->\n\n## Usage\n"
	const want = "# Title\n\n## Usage\n"

	// The blank line matters: markdown will not treat "## Usage" as a heading
	// if the previous paragraph runs straight into it.
	if got := stripBootstrap(in); got != want {
		t.Errorf("stripBootstrap() = %q, want %q", got, want)
	}
}

func TestWalkSkipsBinaryAndIgnoredDirectories(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	write(t, root, "go.mod", "module github.com/lstandifer/go-tui-template\n")
	write(t, root, "main.go", `import "github.com/lstandifer/go-tui-template/cmd"`)
	write(t, root, ".git/config", "url = github.com/lstandifer/go-tui-template")
	write(t, root, "bin/go-tui-template.exe", "go-tui-template\x00binary")

	p := testPlan(t, "github.com/you/my-app", "")

	changed, err := p.walk(root, false)
	if err != nil {
		t.Fatalf("walk: %v", err)
	}

	if len(changed) != 2 {
		t.Errorf("changed = %v, want go.mod and main.go only", changed)
	}
	if got := read(t, root, ".git/config"); !strings.Contains(got, "go-tui-template") {
		t.Error(".git was rewritten; it must be skipped")
	}
	if got := read(t, root, "bin/go-tui-template.exe"); !strings.Contains(got, "go-tui-template") {
		t.Error("binary file was rewritten; it must be skipped")
	}
}

func TestWalkStripsBootstrapFromReadmeAndAgents(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	const doc = "# go-tui-template\n\n<!-- template-bootstrap:start -->\nrun the tool\n<!-- template-bootstrap:end -->\n\n## Usage\n"
	write(t, root, "README.md", doc)
	write(t, root, "AGENTS.md", doc)
	write(t, root, "docs/other.md", doc)

	p := testPlan(t, "github.com/you/my-app", "")
	if _, err := p.walk(root, false); err != nil {
		t.Fatalf("walk: %v", err)
	}

	for _, f := range []string{"README.md", "AGENTS.md"} {
		if got := read(t, root, f); strings.Contains(got, "run the tool") || !strings.Contains(got, "# my-app") {
			t.Errorf("%s = %q, want the bootstrap section gone and the name rewritten", f, got)
		}
	}
	if got := read(t, root, "docs/other.md"); !strings.Contains(got, "run the tool") {
		t.Error("docs/other.md lost its section; only README.md and AGENTS.md are bootstrap docs")
	}
}

func TestWalkDryRunWritesNothing(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	const original = "module github.com/lstandifer/go-tui-template\n"
	write(t, root, "go.mod", original)

	p := testPlan(t, "github.com/you/my-app", "")

	changed, err := p.walk(root, true)
	if err != nil {
		t.Fatalf("walk: %v", err)
	}

	if len(changed) != 1 {
		t.Errorf("changed = %v, want go.mod", changed)
	}
	if got := read(t, root, "go.mod"); got != original {
		t.Errorf("dry run wrote to disk: %q", got)
	}
}

func TestRemoveSelfDropsAnEmptyToolsDirectory(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	write(t, root, "tools/rename/main.go", "package main")

	if err := removeSelf(root); err != nil {
		t.Fatalf("removeSelf: %v", err)
	}

	if _, err := os.Stat(filepath.Join(root, "tools")); !os.IsNotExist(err) {
		t.Errorf("tools/ survived: %v", err)
	}
}

func testPlan(t *testing.T, module, appName string) plan {
	t.Helper()

	p, err := newPlan("github.com/lstandifer/go-tui-template", module, appName, "nobody", "")
	if err != nil {
		t.Fatalf("newPlan: %v", err)
	}

	// The copyright line depends on the local git identity and the current
	// year; the tests that care set it explicitly.
	p.copyright = ""
	return p
}

func write(t *testing.T, root, rel, contents string) {
	t.Helper()

	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, root, rel string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}
