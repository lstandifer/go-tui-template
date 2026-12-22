# AGENTS.md

Guidance for coding agents and people working in this repository.

## What this repo is

go-tui-template: a terminal application in Go: a Cobra command tree (styled by Fang), layered configuration
through Viper, and a Bubble Tea v2 TUI with clickable tabs (BubbleZone) and live charts (ntcharts). Go 1.26+,
toolchain pinned in `go.mod`.

| Path | What |
| --- | --- |
| `main.go` | Holds `main.version` (the git tag) and calls `cmd.Execute(version)`; nothing else |
| `cmd/` | Cobra commands, `package cmd`, in the cobra-cli layout (`cobra-cli add <name>` keeps working) |
| `internal/buildinfo/` | `AppName` (drives the command name, config dir and env prefix) and `Read(version)` |
| `internal/config/` | Viper setup, defaults (`SetDefaults`), validation (`Validate`) |
| `internal/tui/` | The Bubble Tea model, keymap, charts; `theme/` holds every Lip Gloss style |

<!-- template-bootstrap:start -->
**This repository is a GitHub template.** In a new copy, run `go run ./tools/rename github.com/you/my-app` once. It
rewrites the module path, app name, env prefix and copyright headers everywhere, removes this paragraph and the
README's bootstrap section, and deletes `tools/rename/`. Until then, keep `tools/rename` working: its tests pin what
it must rewrite.
<!-- template-bootstrap:end -->

## Commands

```bash
go run .                                   # the TUI
go run . version                           # build summary
go mod tidy -diff && go mod verify
golangci-lint fmt --diff && golangci-lint run ./...
go vet ./...
go test -race ./...                        # without a C compiler (plain Windows), drop -race
go tool govulncheck ./...
go run github.com/google/go-licenses/v2@v2.0.1 check ./... --ignore github.com/lstandifer/go-tui-template --allowed_licenses=MIT,Apache-2.0,BSD-2-Clause,BSD-3-Clause,ISC,MPL-2.0
make build                                 # bin/, stamped with the git tag
```

**Done means** every command above passes. CI runs them all, and the tests on Linux, macOS and Windows.

## Code rules

- **Errors:** return them, wrapped with `%w` and context; never ignore one without a comment. Commands use `RunE`, so
  Fang renders the error. No `panic`, `os.Exit` or `log.Fatal` outside `main.go` and `cmd/` (forbidigo enforces it).
- **Output:** commands write to `cmd.OutOrStdout()`, never `fmt.Print*`, so they stay testable. The TUI owns the
  terminal while it runs: never print to stdout or stderr from `internal/tui`.
- **Layout:** only cobra commands go in `cmd/`; everything else lives in `internal/`. No `pkg/` until something has a
  real external consumer.
- **cobra-cli state:** commands are package-level variables that attach from `init()`, so state persists between runs
  in one process. Tests in `cmd/` call `reset()` and never use `t.Parallel()`; a new flag is added to `reset()` too.
- **Config:** precedence is flags > env (`GO_TUI_TEMPLATE_*`) > file > defaults. A new value gets a `mapstructure`
  field, a default in `SetDefaults`, a check in `Validate`, and, if it has a flag, an entry in `flagToKey`.
- **Never weaken the checks:** do not edit `.golangci.yml`, the `go`/`toolchain` lines or CI to make a check pass.
  Exceptions are `//nolint:<linter> // <reason>` on the narrowest line (nolintlint rejects anything less).
- **Dependencies:** prefer the standard library; justify each new module; `go mod tidy` after any change. Developer
  tools that are Go programs go in `go.mod` as `tool` directives (`go get -tool`) and run with `go tool`.
- **Crypto:** depguard bans md5, sha1, des, rc4, dsa, rsa and `math/rand`. Anything secret uses `crypto/rand`; TLS,
  if added, is TLS 1.3 with the `X25519MLKEM768` hybrid group only.
- **Headers:** copyright lines carry a name only, never an email address.

## Bubble Tea v2 (most tutorials describe v1)

- Modules are `charm.land/*/v2`. A v1 bubble does not satisfy v2's `tea.Model`; check the line a component targets.
- `View()` returns a `tea.View`. Alt screen, mouse mode and the window title are fields on it, not program options.
- Keys arrive as `tea.KeyPressMsg` (a `Code` plus modifier bits), not a string `tea.KeyMsg`.
- BubbleZone's global manager must exist before the first render (`zone.NewGlobal()` in `tui.Run`, and in `TestMain`).

## Concurrency

- `Update` and `View` never block: no I/O, sleeps or locks in them. Slow or blocking work runs in a `tea.Cmd`, which
  Bubble Tea executes in its own goroutine and whose result comes back as a message. Use `tea.Batch` for several at
  once and `tea.Tick` for timers.
- A goroutine you start yourself (a watcher, a stream reader) has an owner that stops it through the program's
  context, and reports to the model only with messages (a channel read by a `tea.Cmd`, or `Program.Send`); it never
  touches the model directly.
- Channels are unbuffered unless a comment says why; every send and receive that can wait also watches `ctx.Done()`.

## Invariants

- **The version is the git tag** the build is made from, stamped into `main.version` at link time
  (`-X main.version=$(git describe --tags --always --dirty)`, as the Makefile does). Never hard-code a version.
  `buildinfo.Read` adds the commit and time from Go's own VCS stamps.
- **`AppName` equals the module path's last element.** The Makefile derives the binary name from `go.mod`; rename
  both together.
- **Fixed-size chart canvases do not reflow:** `chartWidth` keeps them inside their panel
  (`TestChartsFitInsidePanel`). Keep chart styles to colour only, and assert on `ansi.Strip(output)` in tests.
- **Don't run `cobra-cli add completion`:** it would silently replace Fang's real `completion` command.
