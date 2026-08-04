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
| [ntcharts](https://github.com/NimbleMarkets/ntcharts) | v0.5.1 | Terminal charts — sparkline and bar chart on the Charts tab |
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

A v1 component cannot be *plugged into* a v2 program: `bubbles` v1 implements
v1's `tea.Model`, so it will not satisfy `bubbletea/v2`'s interface. If you pull
in a third-party bubble, check which line it targets.

That is not the same as the two lines being unable to coexist. Their module
paths differ (`github.com/charmbracelet/bubbletea` vs `charm.land/bubbletea/v2`),
so both can be in one binary — which is how the Charts tab works, since ntcharts
still targets v1. See [Using a v1 component](#using-a-v1-component-ntcharts).

<!-- template-bootstrap:start -->
## Getting started

Press **Use this template** on GitHub — or clone and re-init — then run the
bootstrap tool once:

```bash
go run ./tools/rename github.com/you/my-app
go mod tidy && go test ./... && go run .
```

It rewrites the module path, the application name, the environment-variable
prefix and the copyright headers across the whole tree, strips this section out
of the README, and then deletes itself. It's plain Go with no dependencies, so
it behaves identically in PowerShell and in bash.

| Flag | Effect |
| --- | --- |
| `-n` | Dry run — list what would change, write nothing |
| `-author`, `-email` | Copyright holder (defaults to your `git config` identity) |
| `-keep` | Leave `tools/rename` in place afterwards |

The application name defaults to the last element of the module path; pass a
second argument to choose a different one. Everything downstream follows from
it: `buildinfo.AppName` drives the command name in help, the directory searched
under `$XDG_CONFIG_HOME`, and the `GO_TEMPLATE_` environment prefix, while the
Makefile derives the binary name from the module path.

Prefer the standard Go tooling? [`gonew`](https://pkg.go.dev/golang.org/x/tools/cmd/gonew)
handles the module path on its own — `gonew github.com/lesliestandifer/go-template github.com/you/my-app`
— but it only touches `.go` files and `go.mod`, so you would still edit
`AppName` in `internal/buildinfo`, the README, and `.golangci.yml` by hand.
<!-- template-bootstrap:end -->

## Usage

```bash
go run .            # launch the TUI
go run . config     # print the resolved configuration
go run . version    # print build information
go run . --help     # styled help, courtesy of Fang
```

In the TUI: `tab`/`shift+tab` or a mouse click switch tabs, `?` toggles the full
help, `q` quits, and `esc` unfocuses the text input. While the input has focus
it swallows printable keys, so `q` types a `q` instead of quitting — only
`ctrl+c` always exits.

The **Charts** tab renders a sparkline fed from a synthetic series, plus a static
bar chart. The data is a deterministic function of the sample index rather than
anything real — replace `sample` and `barData` in `internal/tui/chart.go` with
your own source.

## Project layout

This is the **cobra-cli layout**, so `cobra-cli add <name>` works directly
against it — see [Adding a command](#adding-a-command).

```
.
├── main.go                   Entry point — calls cmd.Execute() and nothing else
├── cmd/                      Cobra commands, package cmd
│   ├── root.go               rootCmd, Execute(), and config resolution
│   ├── config.go             `config` subcommand
│   └── version.go            `version` subcommand
├── internal/                 Private packages; unimportable from other modules
│   ├── buildinfo/            AppName, and version metadata injected via -ldflags
│   ├── config/               Viper setup, defaults, and validation
│   └── tui/                  Bubble Tea model, keymap, and rendering
│       ├── chart.go          ntcharts widgets, and the v1/v2 seam they need
│       └── theme/            Every Lip Gloss style, in one place
├── configs/
│   └── config.example.yaml   Documented template for a real config file
├── .github/workflows/        CI: test matrix and lint
├── .golangci.yml             Linter configuration
└── Makefile                  Common tasks — run `make help`
```

Why this shape:

- **`main.go` at the root, commands in `cmd/` as `package cmd`** is what
  `cobra-cli` generates and what its `add` subcommand appends to. Matching it
  means the generator keeps working for the life of the project instead of
  breaking the first time you use it.
- **Only cobra commands go in `cmd/`.** Everything else stays in `internal/`,
  which `cobra-cli` neither reads nor writes. Keeping the TUI and config logic
  out of the command layer is what makes them testable on their own.
- **`internal/`** is enforced by the Go toolchain: nothing outside this module
  can import these packages. That makes every package under it free to change
  without breaking anyone, which is exactly what you want while an application
  is young. Promote code out only when you have a real external consumer.
- **No `pkg/`.** It's a common convention, but it earns its keep only once you
  have code genuinely intended for outside reuse. Adding it up front creates a
  public API surface you didn't mean to commit to. Add it the day you need it.
- **`internal/tui/theme/`** exists so that a model's `View` method is about
  layout and nothing else, and re-theming is a one-file change.

### One consequence worth knowing

The cobra-cli layout keeps the command tree in package-level variables
(`rootCmd`) that generated commands attach to from `init()`. That's what makes
`cobra-cli add` work, but it means command state **persists between executions**
within a single process. Tests in `cmd/` therefore call `reset()` before each
run and must not use `t.Parallel()`. `TestStateDoesNotLeakBetweenRuns` guards
that this reset actually works — if you add a flag, add it to `reset()` too.

## Configuration

Values resolve in this order, highest priority first:

1. Command-line flags (`--theme light`)
2. Environment variables, `GO_TEMPLATE_` prefixed, dots as underscores
   (`GO_TEMPLATE_UI_THEME=light`)
3. A config file
4. Built-in defaults

The config file is looked up as `config.yaml` in the working directory,
`$XDG_CONFIG_HOME/go-template/`, then `$HOME/.config/go-template/`. Override it
with `--config /path/to/file`. A missing config file is fine — defaults carry
the app. A *malformed* one, or one you named explicitly that doesn't exist, is
an error.

Copy `configs/config.example.yaml` to get started; note that `config.yaml` is
gitignored so your local settings never get committed.

Both the search directory and the environment prefix come from
`buildinfo.AppName` — `config.EnvPrefixFor` upper-cases it and folds anything
outside `A-Z0-9` to an underscore, so `my-app` yields `MY_APP_UI_THEME`. Keep
them derived rather than hard-coding a generic prefix like `APP_`, which
collides the moment two of these tools run on the same machine.

One subtlety worth keeping if you extend the flag set: `bindFlags` in
`cmd/root.go` binds only flags the user actually **changed**. Binding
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
go build -trimpath -ldflags "-s -w -X <module>/internal/buildinfo.Version=1.0.0" .
```

Builds made with a plain `go install` still report a commit, because
`internal/buildinfo` falls back to the VCS stamps Go embeds automatically.

## Adding a command

Use the generator — this layout is built to match it:

```bash
go install github.com/spf13/cobra-cli@latest   # once
cobra-cli add greet
```


That writes `cmd/greet.go`, already wired into `rootCmd` via its own `init()`.
Replace the placeholder `Short`/`Long` text and the `Run` body and you're done.

Two adjustments worth making to every generated command:

- Swap `Run` for **`RunE`** and return errors instead of handling them inline.
  Fang renders returned errors in the styled error box; a command that prints
  and exits on its own bypasses that.
- Write output to **`cmd.OutOrStdout()`** rather than `fmt.Println`, so the
  command stays testable. The generated stub uses `fmt.Println`; see
  `cmd/version.go` for the shape to copy.

The resolved configuration is available to any command as the package-level
`cfg`, populated before `Run` by the root command's `PersistentPreRunE`.

Set your name and license for generated headers in `~/.cobra.yaml`:

```yaml
author: Your Name your@email.com
license: MIT
```

**Don't run `cobra-cli add completion`.** Fang already provides a real
`completion` command; a generated stub of the same name would silently override
it. See [Shell completions](#shell-completions).

## Shell completions

You don't add a completion command — Fang installs one automatically, covering
bash, zsh, fish, and powershell. There is nothing to wire up.

### Installing them (as a user of the built binary)

Each subcommand's `--help` prints the instructions for that shell. In short:

```bash
# PowerShell — current session
go-template completion powershell | Out-String | Invoke-Expression
# ...and to persist, append that same output to your $PROFILE

# bash — current session, then permanently (Linux)
source <(go-template completion bash)
go-template completion bash > /etc/bash_completion.d/go-template

# zsh — needs compinit enabled once: echo "autoload -U compinit; compinit" >> ~/.zshrc
source <(go-template completion zsh)
go-template completion zsh > "${fpath[1]}/_go-template"

# fish
go-template completion fish | source
go-template completion fish > ~/.config/fish/completions/go-template.fish
```

Bash additionally needs the `bash-completion` package installed. zsh, bash, and
fish need a new shell before the permanent install takes effect.

Pass `--no-descriptions` to any of them to omit the help text shown beside each
candidate.

### Making completions useful (as a developer)

Out of the box the shell can only suggest command names. To make it suggest
*values*, register a completion function for the flag. `cmd/root.go` does this
in `registerCompletions` for the flags with a fixed set of valid values:

```go
_ = cmd.RegisterFlagCompletionFunc("theme",
    func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
        return []string{
            "dark\tDark colour scheme",
            "light\tLight colour scheme",
        }, cobra.ShellCompDirectiveNoFileComp
    })
```

Text after a `\t` becomes the description the shell displays. The directive
tells the shell what to do with the result — the useful ones being:

| Directive | Effect |
| --- | --- |
| `ShellCompDirectiveNoFileComp` | Suggest only these values, no filenames |
| `ShellCompDirectiveFilterFileExt` | Complete files, limited to the returned extensions |
| `ShellCompDirectiveFilterDirs` | Complete directories only |
| `ShellCompDirectiveNoSpace` | Don't append a space after the completion |
| `ShellCompDirectiveDefault` | Fall back to normal file completion |

`--config` uses `FilterFileExt` to offer only `yaml`, `yml`, `json`, and `toml`
files. For positional arguments rather than flags, set `ValidArgsFunction` on
the command, or `ValidArgs` for a static list.

### Testing completions

Cobra exposes a hidden `__complete` command that runs the exact code path the
shell uses, so you can check completions without installing anything:

```bash
go run . __complete --theme ""       # dark, light
go run . __complete --log-level ""   # debug, info, warn, error
go run . __complete ""               # subcommand names
```

`cmd/completion_test.go` drives that same path. Note that
`RegisterFlagCompletionFunc` returns an error only for a flag name that doesn't
exist, and `registerCompletions` ignores it — `TestRegisterCompletionsSucceeds`
is what stops a typo there from silently dropping a flag's completions, so keep
it passing if you add flags. `TestCompletionValuesMatchValidation` separately
asserts that every value offered actually survives config validation, so the
suggestions can't drift away from what the app accepts.

## Using a v1 component (ntcharts)

The Charts tab draws a live sparkline and a bar chart with
[ntcharts](https://github.com/NimbleMarkets/ntcharts), which is built against
Bubble Tea v1 and Lip Gloss v1. It's here as a worked example of the situation
you'll hit whenever the component you want hasn't moved to v2 yet — the useful
half of the ecosystem still hasn't.

The trick is to **not** treat it as a Bubble Tea model at all. Don't try to
forward messages to its `Update`; it can't receive them, and there's no adapter
that would make it. Instead drive it through its imperative API and let it be a
plain string source. `internal/tui/chart.go` does exactly that:

```go
p.spark.Push(sample(p.n))  // feed it data
p.spark.Resize(w, h)       // size it yourself, on WindowSizeMsg
p.spark.Draw()             // rasterise
s := p.spark.View()        // a string — embed it wherever you like
```

Your own model owns the loop, so the only thing you give up is whatever
interactivity the component's `Update` provided (for ntcharts, mouse zoom and
scroll, plus its v1 BubbleZone click mapping). Everything it *draws* still works.

Three seams are worth knowing before you do this with another library:

- **Colour profiles are detected twice, independently.** Lip Gloss v1 probes
  `os.Stdout` through termenv at init; Bubble Tea v2 negotiates with the actual
  terminal it's driving. When those disagree — output is piped, or the program
  isn't writing to stdout — v1 concludes there's no colour support and silently
  renders monochrome inside an otherwise colourful UI. The fix is the
  `tea.ColorProfileMsg` handler in `Update`, which forwards v2's answer to v1 via
  `syncLegacyColorProfile`. Note the enums are *not* castable: their ordinals
  disagree, so a bare conversion maps TrueColor onto Ascii.
- **Styles don't cross the boundary.** A `lipgloss/v2` `Style` isn't a v1
  `Style`. `internal/tui/theme` therefore keeps its colours as hex strings —
  the one form both generations accept — and builds each `Style` on its own side.
- **Fixed-size canvases don't reflow.** A chart one column wider than its
  container wraps and shears across two rows rather than overflowing visibly,
  which is easy to miss. `chartWidth` does that arithmetic and
  `TestChartsFitInsidePanel` pins it.

If you don't need charts, delete `internal/tui/chart.go`, its test, the
`tabCharts` entry, and `go mod tidy` — nothing else depends on them.

## Extending it further

- **A new config value:** add the field with a `mapstructure` tag in
  `internal/config/config.go`, give it a default in `SetDefaults`, and — if it
  needs a flag — add the flag in `cmd/root.go`'s `init()` plus an entry in
  `flagToKey`, and reset it in `reset()` in `cmd/root_test.go`. Extend
  `Validate` so a typo fails loudly at startup instead of behaving oddly later.
- **A new TUI view:** add a `tab` constant and an entry in `tabNames`, then a
  case in `renderContent`. Clickability comes for free: `renderTabs` already
  wraps each tab in a BubbleZone marker.
- **A new keybinding:** add it to `KeyMap` in `internal/tui/keys.go` and to
  `ShortHelp`/`FullHelp`. The help bar renders straight from that struct, so
  bindings and their documentation can't drift apart.

## License

Add your own — no license file is included, which under copyright default means
all rights reserved. If this is going to be public, add one before you publish.
