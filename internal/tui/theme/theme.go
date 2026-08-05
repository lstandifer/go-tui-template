// Package theme centralises every lipgloss style used by the TUI.
//
// Keeping styles out of the models means a model's View method stays about
// layout, and re-theming the app is a change in exactly one file.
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

// Chart holds the styles the ntcharts widgets draw with. ntcharts is on
// lipgloss v2 as well, so these are ordinary Styles handed straight to the
// widgets rather than colours the chart code has to rebuild.
//
// Only the foreground is set: ntcharts applies a style per cell as it
// rasterises, so anything geometric — padding, borders, width — would be
// applied to every rune of the drawing.
type Chart struct {
	Accent lipgloss.Style
	Axis   lipgloss.Style
	Series []lipgloss.Style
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
			Accent: fg(p.accent),
			Axis:   fg(p.subtle),
			Series: series(p.series),
		},
	}
}

// fg is a style that only colours the foreground.
func fg(hex string) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(hex))
}

func series(hexes []string) []lipgloss.Style {
	styles := make([]lipgloss.Style, 0, len(hexes))
	for _, hex := range hexes {
		styles = append(styles, fg(hex))
	}
	return styles
}
