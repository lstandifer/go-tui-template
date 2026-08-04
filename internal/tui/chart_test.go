package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	lgv1 "github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lesliestandifer/go-template/internal/tui/theme"
)

func TestLegacyProfileMapping(t *testing.T) {
	// The two enums disagree on both names and ordinals, so an accidental cast
	// would map TrueColor onto Ascii. Pin every case.
	cases := []struct {
		in   colorprofile.Profile
		want termenv.Profile
	}{
		{colorprofile.TrueColor, termenv.TrueColor},
		{colorprofile.ANSI256, termenv.ANSI256},
		{colorprofile.ANSI, termenv.ANSI},
		{colorprofile.ASCII, termenv.Ascii},
		{colorprofile.NoTTY, termenv.Ascii},
		{colorprofile.Unknown, termenv.Ascii},
	}

	for _, c := range cases {
		if got := legacyProfile(c.in); got != c.want {
			t.Errorf("legacyProfile(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

// TestColorProfileMsgColoursCharts is the regression test for the seam between
// the two lipgloss generations: lipgloss v1 detects a non-TTY under `go test`
// and drops colour, so without the ColorProfileMsg handler the charts render
// monochrome inside an otherwise colourful UI.
func TestColorProfileMsgColoursCharts(t *testing.T) {
	// lipgloss v1's profile is process-global; restore it so test order can't
	// leak this setting into the other tests.
	t.Cleanup(func() { lgv1.SetColorProfile(termenv.Ascii) })

	// Inspect the sparkline's own output rather than the composite view: the
	// captions around it are rendered by lipgloss v2, which has a separate
	// profile and colours them either way.
	th := theme.New("dark")
	sparkOutput := func(p *chartPanel) string {
		p.view(th)
		return p.spark.View()
	}

	lgv1.SetColorProfile(termenv.Ascii)
	p := newChartPanel(th)

	if got := sparkOutput(&p); strings.Contains(got, "\x1b[") {
		t.Fatalf("sparkline emitted ANSI under the Ascii profile: %q", got)
	}

	m := testModel()
	if _, cmd := m.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor}); cmd != nil {
		_ = cmd()
	}

	if got := sparkOutput(&p); !strings.Contains(got, "\x1b[38;2;") {
		t.Errorf("sparkline did not emit truecolor after a TrueColor ColorProfileMsg: %q", got)
	}
}

func TestChartPanelViewDrawsBothCharts(t *testing.T) {
	th := theme.New("dark")
	p := newChartPanel(th)
	p.resize(60)

	got := p.view(th)

	for _, want := range []string{"throughput", "operations by kind"} {
		if !strings.Contains(got, want) {
			t.Errorf("view() missing caption %q", want)
		}
	}

	// Both widgets draw with block-element runes; their absence means a chart
	// rendered as an empty canvas.
	if !strings.ContainsAny(got, "▁▂▃▄▅▆▇█") {
		t.Error("view() contains no block elements, so neither chart drew data")
	}

	for _, label := range []string{"read", "write", "seek", "sync"} {
		if !strings.Contains(got, label) {
			t.Errorf("view() missing bar label %q", label)
		}
	}
}

// TestChartsFitInsidePanel guards the sizing arithmetic. Charts are fixed-size
// canvases, so a chart even one column too wide wraps inside the panel and
// shears the drawing across two rows instead of overflowing visibly.
func TestChartsFitInsidePanel(t *testing.T) {
	for _, width := range []int{40, 78, 100, 200} {
		m := testModel()
		m.active = tabCharts
		m.width, m.height = width, 40
		m.charts.resize(m.chartWidth())

		panel := m.renderContent()

		for i, line := range strings.Split(panel, "\n") {
			if got := lipgloss.Width(line); got > width {
				t.Errorf("terminal width %d: panel line %d is %d columns wide", width, i, got)
			}
		}

		// Height is fixed regardless of terminal width; a chart that wrapped
		// would push the panel taller. Two charts and their captions, one blank
		// spacer, then the panel's own border and vertical padding.
		want := 2*chartHeight + 3 + 4
		if got := strings.Count(panel, "\n") + 1; got != want {
			t.Errorf("terminal width %d: panel is %d lines, want %d — a chart wrapped", width, got, want)
		}
	}
}

func TestChartPanelResizeFillsNewColumns(t *testing.T) {
	p := newChartPanel(theme.New("dark"))

	if got := p.n; got != minChartWidth {
		t.Fatalf("after construction: %d samples pushed, want %d", got, minChartWidth)
	}

	p.resize(80)
	if got := p.width; got != 80 {
		t.Errorf("width = %d, want 80", got)
	}
	if got := p.n; got != 80 {
		t.Errorf("%d samples pushed after growing to 80, want 80 so every column is filled", got)
	}

	// Shrinking drops columns rather than pushing more data.
	p.resize(40)
	if got := p.n; got != 80 {
		t.Errorf("shrinking pushed samples: n = %d, want 80", got)
	}
}

func TestChartPanelResizeClampsToMinimum(t *testing.T) {
	p := newChartPanel(theme.New("dark"))

	p.resize(2)

	if got := p.width; got != minChartWidth {
		t.Errorf("width = %d, want it clamped to %d", got, minChartWidth)
	}
}

// TestSampleIsBounded guards the pinned sparkline max: a sample above sampleMax
// would clip silently, since auto-scaling is deliberately switched off.
func TestSampleIsBounded(t *testing.T) {
	for i := range 1000 {
		if v := sample(i); v < 0 || v > sampleMax {
			t.Fatalf("sample(%d) = %v, outside [0, %v]", i, v, sampleMax)
		}
	}
}

func TestChartTickAdvancesAndReschedules(t *testing.T) {
	m := testModel()
	before := m.charts.n

	updated, cmd := m.Update(chartTickMsg{})

	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, want tui.Model", updated)
	}
	if got.charts.n != before+1 {
		t.Errorf("samples = %d, want %d", got.charts.n, before+1)
	}
	if cmd == nil {
		t.Fatal("chart tick did not schedule the next tick")
	}
}
