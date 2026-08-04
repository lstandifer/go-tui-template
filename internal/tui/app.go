// Package tui contains the Bubble Tea application: the root model, its
// keybindings, and the styles it renders with.
//
// The model follows the standard Elm architecture that Bubble Tea expects —
// Init/Update/View, with all state changes flowing through Update. Note that
// Bubble Tea v2's View returns a tea.View struct rather than a string: terminal
// modes such as the alt screen and mouse reporting are declared there as state,
// not toggled with commands.
package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"

	"github.com/lesliestandifer/go-template/internal/buildinfo"
	"github.com/lesliestandifer/go-template/internal/config"
	"github.com/lesliestandifer/go-template/internal/tui/theme"
)

type tab int

const (
	tabHome tab = iota
	tabCharts
	tabConfig
	tabAbout
)

var tabNames = [...]string{"Home", "Charts", "Config", "About"}

// panelChrome is the width the content panel spends on its own border and
// padding: 2 border columns plus 4 padding columns.
const panelChrome = 6

// zoneID is the bubblezone marker id for this tab's clickable region.
func (t tab) zoneID() string { return fmt.Sprintf("tab-%d", int(t)) }

func (t tab) String() string { return tabNames[t] }

// Model is the root Bubble Tea model.
type Model struct {
	cfg        *config.Config
	configFile string
	theme      theme.Theme
	keys       KeyMap

	help   help.Model
	spin   spinner.Model
	input  textinput.Model
	charts chartPanel

	active tab
	width  int
	height int
}

// New builds the root model. configFile is the path the configuration was read
// from, or "" when running on defaults alone.
func New(cfg *config.Config, configFile string) Model {
	th := theme.New(cfg.UI.Theme)

	in := textinput.New()
	in.Placeholder = "type here, esc to unfocus"
	in.Prompt = "› "
	in.SetWidth(40)

	return Model{
		cfg:        cfg,
		configFile: configFile,
		theme:      th,
		keys:       DefaultKeyMap(),
		help:       help.New(),
		spin:       spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(th.Accent)),
		input:      in,
		charts:     newChartPanel(th),
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spin.Tick, m.input.Focus(), chartTick())
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.SetWidth(msg.Width)
		m.charts.resize(m.chartWidth())

	case tea.ColorProfileMsg:
		// ntcharts draws through lipgloss v1, which does its own terminal
		// detection; hand it the profile Bubble Tea just negotiated.
		syncLegacyColorProfile(msg.Profile)

	case chartTickMsg:
		m.charts.advance()
		cmds = append(cmds, chartTick())

	case tea.KeyPressMsg:
		if quit, cmd := m.handleKey(msg); quit {
			return m, cmd
		} else if cmd != nil {
			cmds = append(cmds, cmd)
		}

	case tea.MouseClickMsg:
		m.active = m.tabAtMouse(msg, m.active)

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		cmds = append(cmds, cmd)
	}

	// The text input owns its own key handling once focused; forwarding every
	// message keeps its cursor blink running too.
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

// handleKey applies the keymap. It reports whether the program should quit,
// along with any command to run.
//
// While the text input has focus it swallows printable keys, so only the
// bindings that can't be typed stay live. This is the usual way to stop a
// single-letter binding like "q" from hijacking the user's typing.
func (m *Model) handleKey(msg tea.KeyPressMsg) (quit bool, cmd tea.Cmd) {
	focused := m.input.Focused()

	switch {
	case msg.String() == "ctrl+c":
		return true, tea.Quit

	case focused && msg.String() == "esc":
		m.input.Blur()
		return false, nil

	case !focused && key.Matches(msg, m.keys.Quit):
		return true, tea.Quit

	case key.Matches(msg, m.keys.NextTab):
		m.active = (m.active + 1) % tab(len(tabNames))
		return false, nil

	case key.Matches(msg, m.keys.PrevTab):
		m.active = (m.active + tab(len(tabNames)) - 1) % tab(len(tabNames))
		return false, nil

	case !focused && key.Matches(msg, m.keys.Help):
		m.help.ShowAll = !m.help.ShowAll
		return false, nil

	case !focused && msg.String() == "enter" && m.active == tabHome:
		return false, m.input.Focus()
	}

	return false, nil
}

// tabAtMouse returns the tab whose clickable zone contains the mouse event,
// falling back to fallback when the click landed elsewhere.
func (m Model) tabAtMouse(msg tea.MouseMsg, fallback tab) tab {
	for i := range tabNames {
		t := tab(i)
		if z := zone.Get(t.zoneID()); !z.IsZero() && z.InBounds(msg) {
			return t
		}
	}
	return fallback
}

// View implements tea.Model.
func (m Model) View() tea.View {
	body := strings.Join([]string{
		m.theme.Title.Render(buildinfo.AppName),
		"",
		m.renderTabs(),
		"",
		m.renderContent(),
		"",
		m.help.View(m.keys),
	}, "\n")

	v := tea.NewView(zone.Scan(body))
	v.AltScreen = true
	if m.cfg.UI.Mouse {
		v.MouseMode = tea.MouseModeCellMotion
	}
	v.WindowTitle = buildinfo.AppName

	return v
}

// renderTabs draws the tab bar, wrapping each tab in a bubblezone marker so it
// can be resolved back to a screen region when a mouse click arrives.
func (m Model) renderTabs() string {
	rendered := make([]string, 0, len(tabNames))

	for i, name := range tabNames {
		t := tab(i)

		style := m.theme.Tab
		if t == m.active {
			style = m.theme.ActiveTab
		}

		rendered = append(rendered, zone.Mark(t.zoneID(), style.Render(name)))
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, rendered...)
}

func (m Model) renderContent() string {
	var b strings.Builder

	switch m.active {
	case tabHome:
		fmt.Fprintf(&b, "%s working…\n\n", m.spin.View())
		b.WriteString(m.input.View())
		b.WriteString("\n\n")
		b.WriteString(m.theme.Subtle.Render("Click a tab above — mouse zones are resolved by bubblezone."))

	case tabCharts:
		b.WriteString(m.charts.view(m.theme))

	case tabConfig:
		file := m.configFile
		if file == "" {
			file = "(none — using defaults)"
		}

		b.WriteString(m.field("config file", file))
		b.WriteString(m.field("log_level", m.cfg.LogLevel))
		b.WriteString(m.field("ui.theme", m.cfg.UI.Theme))
		b.WriteString(m.field("ui.mouse", fmt.Sprintf("%t", m.cfg.UI.Mouse)))
		b.WriteString("\n")
		b.WriteString(m.theme.Subtle.Render(
			fmt.Sprintf("Precedence: flags > env (%s_*) > file > defaults.", config.EnvPrefix)))

	case tabAbout:
		b.WriteString(buildinfo.String())
	}

	return m.theme.Panel.Width(m.panelWidth()).Render(b.String())
}

func (m Model) field(k, v string) string {
	return fmt.Sprintf("%s %s\n", m.theme.Key.Render(fmt.Sprintf("%-13s", k)), m.theme.Value.Render(v))
}

// panelWidth sizes the content panel to the terminal, accounting for the
// panel's own border and padding, with a floor for very narrow terminals.
func (m Model) panelWidth() int {
	w := m.width - panelChrome
	if w < 20 {
		return 20
	}
	return w
}

// chartWidth is the drawable width inside the content panel.
//
// Charts are fixed-size canvases that cannot reflow, so anything wider than the
// panel wraps and corrupts the drawing. lipgloss sizes a box's border and
// padding inside the width given to Style.Width, so the same chrome that
// panelWidth budgets for has to come off again to reach the content area.
func (m Model) chartWidth() int {
	return m.panelWidth() - panelChrome
}
