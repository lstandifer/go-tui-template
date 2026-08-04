# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A template for Go terminal applications, cloned and renamed per project. It ships a working app — Cobra command tree, Viper config, Bubble Tea TUI — so every integration point is demonstrated by code rather than described in prose. Changes should preserve that property: a feature added here is a feature someone else copies.

## Commands

```bash
make check        # fmt + vet + test — run before pushing
make test         # go test -race ./...
make lint         # golangci-lint run ./...
make build        # build into bin/ with version metadata stamped in
make help         # all targets
```

The Makefile needs a POSIX shell. On Windows use Git Bash/WSL (the Bash tool), not PowerShell — from PowerShell, run the underlying `go` commands directly.

Single test, or a single subtest:

```bash
go test ./internal/tui/ -run TestChartsFitInsidePanel -v
go test ./internal/tui/ -run 'TestEachTabRenders/Charts' -v
```

`golangci-lint` is not part of the module and may not be on `PATH`; install with `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest` and invoke it from `$(go env GOPATH)/bin` if the bare name doesn't resolve.

CI (`.github/workflows/ci.yml`) tests on Linux/macOS/Windows and additionally **fails if `go mod tidy` produces a diff** — run `make tidy` before pushing dependency changes.

## Linter constraints that bite

`.golangci.yml` is the **v2 schema** (`version: "2"`). The v1 layout is silently wrong in a way that fails CI at config-parse time before any linting runs — most notably `exclusions` belongs under `linters:`, not under `issues:` (which only takes the counting/output knobs). Validate with `golangci-lint config verify` after editing it.

Enabled linters that reject otherwise-normal code:

- **godot** — comments on declarations must end in a period. A comment ending in `"` or a bare identifier fails.
- **errcheck** — `fmt.Fprintf`/`Fprintln` return values must be checked. In a Cobra `RunE`, return the error rather than discarding it.
- **revive (`exported`)** — exported identifiers need well-formed doc comments starting with the identifier name.

## Architecture

### Command layer: cobra-cli layout, and its one real consequence

`main.go` calls `cmd.Execute()` and nothing else. Commands live in `cmd/` as `package cmd` so `cobra-cli add <name>` keeps working; everything else lives in `internal/`.

The generator's layout keeps the command tree in **package-level variables** (`rootCmd`, `cfg`, `cfgFile`, `cfgPath`, `v`) that generated commands attach to from their own `init()`. That means command state **persists between executions within a process**: a flag set by one test still reads as `Changed` in the next. Tests in `cmd/` therefore call `reset()` (in `root_test.go`) before each run and must not use `t.Parallel()`. **Adding a flag means adding it to `reset()`** — `TestStateDoesNotLeakBetweenRuns` guards this.

Fang wraps cobra's `Execute` to supply styled help/errors, completions, and a man page. Two consequences for new commands:

- Use **`RunE`**, not `Run` — Fang renders returned errors in its error box; a command that prints and exits bypasses that.
- Write to **`cmd.OutOrStdout()`**, not `fmt.Println`, so the command stays testable.
- **Never `cobra-cli add completion`** — Fang already provides that command and a generated stub would silently override it.

### Configuration: precedence, and the binding subtlety

Resolution order, highest first: flags → env (`APP_` prefixed, dots as underscores) → config file → defaults. `initConfig` runs from the root command's `PersistentPreRunE`, so `cfg` is populated before any `Run`.

`bindFlags` in `cmd/root.go` binds **only flags the user actually changed**. Binding every flag unconditionally is the classic bug here: an unset flag's default would outrank the config file, and file settings would silently stop working.

Adding a config value is a four-file change: field + `mapstructure` tag in `internal/config/config.go`, a default in `SetDefaults`, a case in `Validate` (so a typo fails loudly at startup), and — if it needs a flag — the flag in `cmd/root.go`'s `init()` plus an entry in `flagToKey` and in `reset()`.

`internal/config` deliberately has no cobra dependency; flag binding lives in `cmd/`.

### TUI: Bubble Tea **v2**, not v1

Module paths are `charm.land/*/v2`. Most tutorials and Stack Overflow answers describe v1 and do not apply:

- `View()` returns a **`tea.View` struct**, not a string. Alt screen and mouse mode are *fields on that struct* — declared as state, not toggled with commands. There is no `tea.WithAltScreen()` program option.
- Key messages are **`tea.KeyPressMsg`** (with a `Code` and modifier bits), not `tea.KeyMsg` carrying a string.

`tui.Run` initialises bubblezone's **global** manager before the first render and closes it on exit. Any test that calls `View()` needs `zone.NewGlobal()` in `TestMain` (see `internal/tui/app_test.go`).

`KeyMap` in `keys.go` implements `help.KeyMap`, so the help bar renders straight from the struct. A new binding must be added to the struct **and** to `ShortHelp`/`FullHelp`, or it exists but is undocumented.

Adding a tab means a `tab` constant, an entry in `tabNames` (the two must stay in sync — `tabNames` is indexed by the constant), and a case in `renderContent`. Clickability is automatic: `renderTabs` already wraps each tab in a bubblezone marker.

### Mixing Charm v1 and v2 (`internal/tui/chart.go`)

**This project is on the v2 line.** A v1 component cannot be plugged into a v2 program — `bubbles` v1 implements v1's `tea.Model` and will not satisfy `bubbletea/v2`'s interface. Check which line any third-party bubble targets before adding it.

That is *not* the same as the two lines being unable to coexist: their module paths differ, so both can be in one binary. ntcharts (Charts tab) is v1 and works because it is driven **imperatively** — `Push`/`Resize`/`Draw`/`View() string` — and treated as a plain string source. Never try to forward messages to a v1 component's `Update`.

Three seams, all handled in `chart.go` and pinned by tests in `chart_test.go`:

1. **Colour profiles are detected twice, independently.** lipgloss v1 probes `os.Stdout` via termenv; Bubble Tea v2 negotiates with the terminal it is actually driving. When they disagree, v1 silently renders monochrome. `syncLegacyColorProfile` forwards v2's answer on `tea.ColorProfileMsg`. The two enums are **not** castable — their ordinals disagree, so a bare conversion maps TrueColor onto Ascii.
2. **Styles don't cross the boundary.** `internal/tui/theme` stores colours as **hex strings** — the one form both lipgloss generations accept — and each side builds its own `Style`. Keep it that way when adding colours.
3. **Fixed-size canvases don't reflow.** A chart one column wider than its container wraps and shears across rows rather than overflowing visibly. `Style.Width(n)` in lipgloss v2 *includes* border and padding, so drawable width is `panelWidth() - panelChrome`.

### Version metadata

`internal/buildinfo` is injected at link time via `-ldflags` (see the Makefile). Without them — `go run`, `go install`, `go test` — it backfills from the Go module's embedded VCS stamps, so `go install` builds still report a commit.
