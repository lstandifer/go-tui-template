package tui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/lesliestandifer/go-template/internal/tui/theme"
)

// TestChartsDrawInThemeColours pins the theme-to-widget wiring. The styles are
// passed to ntcharts at construction and never referenced again, so dropping
// one leaves the chart drawing perfectly well — just monochrome inside an
// otherwise colourful UI, which no other test would notice.
//
// lipgloss v2 always emits the style's own colour; downsampling to what the
// terminal supports happens in Bubble Tea's writer, not here. So the expected
// sequence is truecolor regardless of the environment the test runs in.
func TestChartsDrawInThemeColours(t *testing.T) {
	th := theme.New("dark")
	p := newChartPanel(th)
	p.view(th)

	for _, c := range []struct {
		name string
		got  string
	}{
		{"sparkline", p.spark.View()},
		{"bar chart", p.bars.View()},
	} {
		if !strings.Contains(c.got, "\x1b[38;2;") {
			t.Errorf("%s drew without a foreground colour: %q", c.name, c.got)
		}
	}
}

func TestChartPanelViewDrawsBothCharts(t *testing.T) {
	th := theme.New("dark")
	p := newChartPanel(th)
	p.resize(60)

	// ntcharts styles the canvas one cell at a time, so a bar label arrives as
	// four separately-escaped runes rather than a contiguous "read". Strip the
	// escapes before matching on text.
	got := ansi.Strip(p.view(th))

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
