# go-template

A starting point for building terminal applications in Go. Clone it, rename it,
and start writing features instead of wiring libraries together.

It ships a small but complete application — a Cobra command tree, layered
configuration through Viper, and a Bubble Tea TUI with clickable tabs — so every
integration point is already demonstrated by working code rather than described
in prose.

## What's included

| Library | Version | Role in the template |
| --- | --- | --- |
| [Bubble Tea](https://github.com/charmbracelet/bubbletea) | v2.0.8 | The TUI runtime and Elm-style architecture |
| [Bubbles](https://github.com/charmbracelet/bubbles) | v2.1.1 | Prebuilt components — spinner, text input, help |
| [Lip Gloss](https://github.com/charmbracelet/lipgloss) | v2.0.5 | Styling and layout |
| [BubbleZone](https://github.com/lrstanley/bubblezone) | v2.0.0 | Mouse hit-testing, so rendered regions become clickable |
| [Fang](https://github.com/charmbracelet/fang) | v2.0.1 | Styled help and errors, completions, man pages |
| [Cobra](https://github.com/spf13/cobra) | v1.10.2 | Command and flag definitions |
| [Viper](https://github.com/spf13/viper) | v1.21.0 | Configuration from file, environment, and flags |

**A note on versions.** The Charm libraries have moved to `charm.land/*` module
paths for their v2 line, and v2 is a breaking change — most tutorials and
Stack Overflow answers you'll find still describe v1. Two differences bite
first:

- A model's `View()` returns a `tea.View` struct, not a `string`. Terminal modes
  like the alt screen and mouse reporting are *fields on that struct*, declared
  as state, rather than commands you send. There is no `tea.WithAltScreen()`
  program option any more.
- Key messages are `tea.KeyPressMsg` (with a `Code` and modifier bits), not
  `tea.KeyMsg` carrying a string.

The v1 and v2 lines cannot be mixed: `bubbles` v1 implements v1's `tea.Model`
interface, so it will not compile against `bubbletea/v2`. If you pull in a
third-party bubble, check which line it targets.

## Getting started

```bash
# 1. Clone and rename
git clone https://github.com/lesliestandifer/go-template.git my-app
cd my-app
rm -rf .git && git init

# 2. Point the module at your own path (this rewrites every internal import)
go mod edit -module github.com/you/my-app
grep -rl 'github.com/lesliestandifer/go-template' --include='*.go' . \
  | xargs sed -i 's|github.com/lesliestandifer/go-template|github.com/you/my-app|g'

# 3. Verify
go mod tidy && go test ./... && go run ./cmd/go-template
```

On Windows PowerShell, step 2 is:

```powershell
go mod edit -module github.com/you/my-app
Get-ChildItem -Recurse -Filter *.go |
  ForEach-Object {
    (Get-Content $_.FullName) -replace 'github.com/lesliestandifer/go-template','github.com/you/my-app' |
      Set-Content $_.FullName
  }
```

Then rename the `cmd/go-template/` directory and the `BINARY` and `AppName`
values in `Makefile` and `internal/cli/root.go`.

## Usage

```bash
go run ./cmd/go-template            # launch the TUI
go run ./cmd/go-template config     # print the resolved configuration
go run ./cmd/go-template version    # print build information
go run ./cmd/go-template --help     # styled help, courtesy of Fang
```

In the TUI: `tab`/`shift+tab` or a mouse click switch tabs, `?` toggles the full
help, `q` quits, and `esc` unfocuses the text input. While the input has focus
it swallows printable keys, so `q` types a `q` instead of quitting — only
`ctrl+c` always exits.

## Project layout

```
.
├── cmd/
│   └── go-template/          Entry point — thin main, no logic
├── internal/                 Private packages; unimportable from other modules
│   ├── buildinfo/            Version metadata, injected via -ldflags
│   ├── cli/                  Cobra command tree and flag-to-config binding
│   ├── config/               Viper setup, defaults, and validation
│   └── tui/                  Bubble Tea model, keymap, and rendering
│       └── theme/            Every Lip Gloss style, in one place
├── configs/
│   └── config.example.yaml   Documented template for a real config file
├── .github/workflows/        CI: test matrix and lint
├── .golangci.yml             Linter configuration
└── Makefile                  Common tasks — run `make help`
```

Why this shape:

- **`cmd/<binary>/`** is the conventional home for entry points, and the
  directory name becomes the binary name. Keeping `main` to a dozen lines means
  everything it calls stays testable.
- **`internal/`** is enforced by the Go toolchain: nothing outside this module
  can import these packages. That makes every package under it free to change
  without breaking anyone, which is exactly what you want while an application
  is young. Start here and promote code out only when you have a real external
  consumer.
- **No `pkg/`.** It's a common convention, but it earns its keep only once you
  have code genuinely intended for outside reuse. Adding it up front creates a
  public API surface you didn't mean to commit to. Add it the day you need it.
- **`internal/tui/theme/`** exists so that a model's `View` method is about
  layout and nothing else, and re-theming is a one-file change.

## Configuration

Values resolve in this order, highest priority first:

1. Command-line flags (`--theme light`)
2. Environment variables, `APP_` prefixed, dots as underscores (`APP_UI_THEME=light`)
3. A config file
4. Built-in defaults

The config file is looked up as `config.yaml` in the working directory,
`$XDG_CONFIG_HOME/go-template/`, then `$HOME/.config/go-template/`. Override it
with `--config /path/to/file`. A missing config file is fine — defaults carry
the app. A *malformed* one, or one you named explicitly that doesn't exist, is
an error.

Copy `configs/config.example.yaml` to get started; note that `config.yaml` is
gitignored so your local settings never get committed.

One subtlety worth keeping if you extend the flag set: `bindFlags` in
`internal/cli/root.go` binds only flags the user actually **changed**. Binding
every flag unconditionally is the usual bug here — an unset flag's default would
outrank the config file, and file settings would silently stop working.

## Development

```bash
make help     # list all targets
make check    # fmt + vet + test — run before pushing
make test     # go test -race ./...
make build    # build into bin/, with version metadata stamped in
make lint     # golangci-lint
```

The Makefile targets `git describe` for the version string, so tagged builds
report their tag and `version` shows commit and build date. Without Make, the
equivalent build is:

```bash
go build -trimpath -ldflags "-s -w -X <module>/internal/buildinfo.Version=1.0.0" ./cmd/go-template
```

Builds made with a plain `go install` still report a commit, because
`internal/buildinfo` falls back to the VCS stamps Go embeds automatically.

## Extending it

- **A new command:** add a file to `internal/cli/` following `version.go`, and
  register it in `NewRootCmd`.
- **A new config value:** add the field with a `mapstructure` tag in
  `internal/config/config.go`, give it a default in `SetDefaults`, and — if it
  needs a flag — add the flag in `NewRootCmd` plus an entry in `flagToKey`.
  Extend `Validate` so a typo fails loudly at startup instead of behaving oddly
  later.
- **A new TUI view:** add a `tab` constant and an entry in `tabNames`, then a
  case in `renderContent`. Clickability comes for free: `renderTabs` already
  wraps each tab in a BubbleZone marker.
- **A new keybinding:** add it to `KeyMap` in `internal/tui/keys.go` and to
  `ShortHelp`/`FullHelp`. The help bar renders straight from that struct, so
  bindings and their documentation can't drift apart.

## License

Add your own — no license file is included, which under copyright default means
all rights reserved. If this is going to be public, add one before you publish.
