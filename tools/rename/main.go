/*
Copyright © 2026 Leslie Standifer
built by go
*/

// Command rename rebrands this template for a new project. It rewrites the
// module path, the application name, the environment-variable prefix and the
// copyright headers across every text file in the repository, strips the
// bootstrap section out of README.md and AGENTS.md, and then deletes itself so
// the rename can only happen once.
//
// Usage:
//
//	go run ./tools/rename github.com/you/my-app
//	go run ./tools/rename github.com/you/my-app my-cli
//
// The application name defaults to the last element of the module path,
// ignoring a /vN major-version suffix. Finish with:
//
//	go mod tidy && go test ./... && go run .
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/lstandifer/go-tui-template/internal/config"
)

// skipDirs are never descended into. VCS metadata, build output and editor
// state hold nothing worth rewriting and plenty worth not corrupting.
var skipDirs = map[string]bool{
	".git":         true,
	".idea":        true,
	".vscode":      true,
	"bin":          true,
	"dist":         true,
	"vendor":       true,
	"node_modules": true,
}

// maxFileSize caps what this tool is willing to read into memory. Nothing in a
// source tree that needs rewriting is larger.
const maxFileSize = 4 << 20

// sniffLen is how much of a file is inspected for a NUL byte before deciding
// it is binary and leaving it alone.
const sniffLen = 8000

// modulePlaceholder stands in for the new module path while the shorter
// application name is being replaced, so that a new module path which happens
// to contain the old application name is not rewritten a second time. Files
// containing a NUL byte are skipped as binary, so this cannot collide.
const modulePlaceholder = "\x00module\x00"

// copyrightRe matches the copyright line in the generated file headers.
var copyrightRe = regexp.MustCompile(`(?m)^Copyright © \d{4} .*$`)

// bootstrapDocs are the files whose bootstrap section is stripped. Each
// documents this tool, which stops being true the moment the tool has run.
var bootstrapDocs = map[string]bool{"README.md": true, "AGENTS.md": true}

// bootstrapRe matches the section of a bootstrap doc that documents this tool.
var bootstrapRe = regexp.MustCompile(
	`(?s)\n*<!-- template-bootstrap:start -->.*?<!-- template-bootstrap:end -->\n*`)

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "rename:", err)
		os.Exit(1)
	}
}

func run() error {
	author := flag.String("author", "", "copyright holder (default: git config user.name)")
	email := flag.String("email", "", "copyright email, if any (not taken from git config: the headers are public)")
	keep := flag.Bool("keep", false, "keep tools/rename instead of deleting it afterwards")
	dry := flag.Bool("n", false, "report what would change without writing anything")

	flag.Usage = usage
	flag.Parse()

	if flag.NArg() < 1 || flag.NArg() > 2 {
		flag.Usage()
		return errors.New("expected a new module path")
	}

	root, err := moduleRoot()
	if err != nil {
		return err
	}

	oldModule, err := readModulePath(filepath.Join(root, "go.mod"))
	if err != nil {
		return err
	}

	p, err := newPlan(oldModule, flag.Arg(0), flag.Arg(1), *author, *email)
	if err != nil {
		return err
	}

	changed, err := p.walk(root, *dry)
	if err != nil {
		return err
	}

	if !*dry && !*keep {
		if err := removeSelf(root); err != nil {
			return err
		}
	}

	p.report(changed, *dry, *keep)
	return nil
}

func usage() {
	_, _ = fmt.Fprint(flag.CommandLine.Output(), `rename rebrands this template for a new project.

Usage:
  go run ./tools/rename [flags] <new-module-path> [app-name]

Flags:
`)
	flag.PrintDefaults()
}

// plan describes a rename: every literal to be replaced, and what with.
type plan struct {
	oldModule, newModule string
	oldApp, newApp       string
	oldEnv, newEnv       string

	// copyright is the replacement copyright line. Empty leaves the existing
	// headers untouched, which is what happens when no author can be found.
	copyright string
}

func newPlan(oldModule, newModule, appName, author, email string) (plan, error) {
	newModule = strings.Trim(strings.TrimSpace(newModule), "/")
	if newModule == "" || strings.ContainsAny(newModule, " \t\"'") {
		return plan{}, fmt.Errorf("invalid module path %q", newModule)
	}
	if newModule == oldModule {
		return plan{}, fmt.Errorf("module path is already %q", newModule)
	}

	if appName == "" {
		appName = appNameFromModule(newModule)
	}
	if appName == "" {
		return plan{}, fmt.Errorf("cannot derive an application name from %q", newModule)
	}

	oldApp := appNameFromModule(oldModule)

	return plan{
		oldModule: oldModule,
		newModule: newModule,
		oldApp:    oldApp,
		newApp:    appName,
		oldEnv:    config.EnvPrefixFor(oldApp),
		newEnv:    config.EnvPrefixFor(appName),
		copyright: copyrightLine(author, email),
	}, nil
}

// apply rewrites one file's contents. The module path goes to a placeholder
// first so that the application-name pass, which matches a shorter string,
// cannot reach inside the module path it just wrote.
func (p plan) apply(content string) string {
	content = strings.ReplaceAll(content, p.oldModule, modulePlaceholder)
	content = strings.ReplaceAll(content, p.oldEnv, p.newEnv)
	content = strings.ReplaceAll(content, p.oldApp, p.newApp)
	content = strings.ReplaceAll(content, modulePlaceholder, p.newModule)

	if p.copyright != "" {
		content = copyrightRe.ReplaceAllLiteralString(content, p.copyright)
	}

	return content
}

// walk rewrites every text file under root, returning the paths it changed.
func (p plan) walk(root string, dry bool) ([]string, error) {
	var changed []string

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if path != root && skipDirs[d.Name()] {
				return fs.SkipDir
			}
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > maxFileSize {
			return nil
		}

		data, err := os.ReadFile(path) //nolint:gosec // G304: the path comes from walking the tree this tool was invoked in
		if err != nil {
			return err
		}
		if isBinary(data) {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		next := p.apply(string(data))
		if bootstrapDocs[filepath.ToSlash(rel)] {
			next = stripBootstrap(next)
		}

		if next == string(data) {
			return nil
		}

		changed = append(changed, filepath.ToSlash(rel))
		if dry {
			return nil
		}

		// The file is written back with the mode it already had.
		return os.WriteFile(path, []byte(next), info.Mode().Perm()) //nolint:gosec // the path came from walking root
	})

	return changed, err
}

func (p plan) report(changed []string, dry, keep bool) {
	verb := "rewrote"
	if dry {
		verb = "would rewrite"
	}

	_, _ = fmt.Printf("module      %s -> %s\n", p.oldModule, p.newModule)
	_, _ = fmt.Printf("app name    %s -> %s\n", p.oldApp, p.newApp)
	_, _ = fmt.Printf("env prefix  %s_ -> %s_\n", p.oldEnv, p.newEnv)
	if p.copyright != "" {
		_, _ = fmt.Printf("copyright   %s\n", p.copyright)
	}

	_, _ = fmt.Printf("\n%s %d file(s):\n", verb, len(changed))
	for _, f := range changed {
		_, _ = fmt.Printf("  %s\n", f)
	}

	if dry {
		_, _ = fmt.Print("\nDry run — nothing was written.\n")
		return
	}

	if !keep {
		_, _ = fmt.Print("\nremoved tools/rename\n")
	}

	_, _ = fmt.Print("\nNext: go mod tidy && go test ./... && go run .\n")
}

// stripBootstrap removes the README section documenting this tool. It leaves a
// blank line behind: the regexp eats the newlines on both sides, and markdown
// needs one before the heading that follows.
func stripBootstrap(content string) string {
	return bootstrapRe.ReplaceAllString(content, "\n\n")
}

// removeSelf deletes this tool, and the tools directory with it if nothing
// else lives there.
func removeSelf(root string) error {
	tools := filepath.Join(root, "tools")

	if err := os.RemoveAll(filepath.Join(tools, "rename")); err != nil {
		return err
	}

	entries, err := os.ReadDir(tools)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return os.Remove(tools)
	}

	return nil
}

// moduleRoot walks up from the working directory to the directory holding
// go.mod, so the tool works no matter where it was invoked from.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no go.mod found in any parent directory")
		}
		dir = parent
	}
}

// readModulePath returns the module path declared in a go.mod file.
func readModulePath(path string) (string, error) {
	data, err := os.ReadFile(path) //nolint:gosec // G304: the path is derived from moduleRoot, not from user input
	if err != nil {
		return "", err
	}

	for line := range strings.Lines(string(data)) {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.Trim(strings.TrimSpace(rest), `"`), nil
		}
	}

	return "", fmt.Errorf("no module declaration in %s", path)
}

// appNameFromModule returns the last element of a module path, ignoring a /vN
// major-version suffix: "github.com/you/my-app/v2" gives "my-app".
func appNameFromModule(module string) string {
	parts := strings.Split(strings.Trim(module, "/"), "/")

	for _, part := range slices.Backward(parts) {
		if isMajorVersion(part) {
			continue
		}
		return part
	}

	return ""
}

func isMajorVersion(s string) bool {
	digits, ok := strings.CutPrefix(s, "v")
	if !ok || digits == "" {
		return false
	}

	return strings.IndexFunc(digits, func(r rune) bool { return r < '0' || r > '9' }) < 0
}

// copyrightLine builds the replacement copyright line, falling back to the
// local git user.name for the author. The email is included only when given
// with -email, never taken from git config: the headers end up in public
// source, and an address there is harvested. It returns "" when there is no
// name to use, which leaves the existing headers alone rather than writing a
// half-filled one.
func copyrightLine(author, email string) string {
	if author == "" {
		author = gitConfig("user.name")
	}

	if author == "" {
		return ""
	}

	line := fmt.Sprintf("Copyright © %d %s", time.Now().Year(), author)
	if email != "" {
		line += " " + email
	}

	return line
}

// gitConfig reads a single git configuration value, returning "" if git is
// unavailable or the key is unset.
func gitConfig(key string) string {
	// The key is a constant supplied by this package, not by the caller.
	out, err := exec.CommandContext(context.Background(), "git", "config", "--get", key).Output() //nolint:gosec // G204: constant key
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(out))
}

// isBinary reports whether data looks like a binary file, using the same
// NUL-byte heuristic git does.
func isBinary(data []byte) bool {
	if len(data) > sniffLen {
		data = data[:sniffLen]
	}

	return bytes.IndexByte(data, 0) >= 0
}
