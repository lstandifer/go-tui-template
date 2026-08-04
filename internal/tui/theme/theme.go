// Package theme centralises every lipgloss style used by the TUI.
//
// Keeping styles out of the models means a model's View method stays about
// layout, and re-theming the app is a change in exactly one file.
//
// Colours are declared as hex strings rather than color.Color values because
// two different lipgloss generations consume them: the app renders with
// lipgloss v2, while the ntcharts widgets on the Charts tab render with
// lipgloss v1. A string is the one form both accept.
package theme

import (
	"charm.land/lipgloss/v2"
)

// Theme is a resolved set of styles for one colour scheme.
type Theme struct {
	Base      lipgloss.Style
	Title     lipgloss.Style
	Subtle    lipgloss.Style
	Accent    lipgloss.Style
	Error     lipgloss.Style
	Panel     lipgloss.Style
	Tab       lipgloss.Style
	ActiveTab lipgloss.Style
	Key       lipgloss.Style
	Value     lipgloss.Style

	Chart Chart
}

// Chart holds the colours the ntcharts widgets draw with. They stay as hex
// strings because ntcharts builds its styles with lipgloss v1, whose Color
// constructor is string-based and unrelated to the v2 color.Color values in the
// styles above.
type Chart struct {
	Accent string
	Axis   string
	Series []string
}

type palette struct {
	fg, subtle, accent, accentFg, border, errColor string
	series                                         []string
}

var palettes = map[string]palette{
	"dark": {
		fg:       "#EDEDED",
		subtle:   "#6C6C6C",
		accent:   "#7D56F4",
		accentFg: "#FFFFFF",
		border:   "#4A4A4A",
		errColor: "#E85D75",
		series:   []string{"#7D56F4", "#43BF9C", "#E8A33D", "#E85D75"},
	},
	"light": {
		fg:       "#1A1A1A",
		subtle:   "#8A8A8A",
		accent:   "#5A32C4",
		accentFg: "#FFFFFF",
		border:   "#C4C4C4",
		errColor: "#C4304A",
		series:   []string{"#5A32C4", "#1F8A6B", "#B4740F", "#C4304A"},
	},
}

// New builds the theme for the named colour scheme, falling back to dark for
// any name it doesn't recognise.
func New(name string) Theme {
	p, ok := palettes[name]
	if !ok {
		p = palettes["dark"]
	}

	return Theme{
		Base:   lipgloss.NewStyle().Foreground(lipgloss.Color(p.fg)),
		Title:  lipgloss.NewStyle().Foreground(lipgloss.Color(p.accentFg)).Background(lipgloss.Color(p.accent)).Bold(true).Padding(0, 1),
		Subtle: lipgloss.NewStyle().Foreground(lipgloss.Color(p.subtle)),
		Accent: lipgloss.NewStyle().Foreground(lipgloss.Color(p.accent)),
		Error:  lipgloss.NewStyle().Foreground(lipgloss.Color(p.errColor)).Bold(true),
		Panel: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(p.border)).
			Padding(1, 2),
		Tab:       lipgloss.NewStyle().Foreground(lipgloss.Color(p.subtle)).Padding(0, 2),
		ActiveTab: lipgloss.NewStyle().Foreground(lipgloss.Color(p.accentFg)).Background(lipgloss.Color(p.accent)).Bold(true).Padding(0, 2),
		Key:       lipgloss.NewStyle().Foreground(lipgloss.Color(p.subtle)),
		Value:     lipgloss.NewStyle().Foreground(lipgloss.Color(p.fg)).Bold(true),

		Chart: Chart{
			Accent: p.accent,
			Axis:   p.subtle,
			Series: p.series,
		},
	}
}
