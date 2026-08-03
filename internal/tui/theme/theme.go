// Package theme centralises every lipgloss style used by the TUI.
//
// Keeping styles out of the models means a model's View method stays about
// layout, and re-theming the app is a change in exactly one file.
package theme

import (
	"image/color"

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
}

type palette struct {
	fg, subtle, accent, accentFg, border, errColor color.Color
}

var palettes = map[string]palette{
	"dark": {
		fg:       lipgloss.Color("#EDEDED"),
		subtle:   lipgloss.Color("#6C6C6C"),
		accent:   lipgloss.Color("#7D56F4"),
		accentFg: lipgloss.Color("#FFFFFF"),
		border:   lipgloss.Color("#4A4A4A"),
		errColor: lipgloss.Color("#E85D75"),
	},
	"light": {
		fg:       lipgloss.Color("#1A1A1A"),
		subtle:   lipgloss.Color("#8A8A8A"),
		accent:   lipgloss.Color("#5A32C4"),
		accentFg: lipgloss.Color("#FFFFFF"),
		border:   lipgloss.Color("#C4C4C4"),
		errColor: lipgloss.Color("#C4304A"),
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
		Base:   lipgloss.NewStyle().Foreground(p.fg),
		Title:  lipgloss.NewStyle().Foreground(p.accentFg).Background(p.accent).Bold(true).Padding(0, 1),
		Subtle: lipgloss.NewStyle().Foreground(p.subtle),
		Accent: lipgloss.NewStyle().Foreground(p.accent),
		Error:  lipgloss.NewStyle().Foreground(p.errColor).Bold(true),
		Panel: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(p.border).
			Padding(1, 2),
		Tab:       lipgloss.NewStyle().Foreground(p.subtle).Padding(0, 2),
		ActiveTab: lipgloss.NewStyle().Foreground(p.accentFg).Background(p.accent).Bold(true).Padding(0, 2),
		Key:       lipgloss.NewStyle().Foreground(p.subtle),
		Value:     lipgloss.NewStyle().Foreground(p.fg).Bold(true),
	}
}
