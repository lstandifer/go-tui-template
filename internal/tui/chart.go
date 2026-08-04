package tui

// ntcharts is built against Bubble Tea v1 and lipgloss v1; the rest of this
// template is on v2. Both generations coexist in one binary because their
// module paths differ, but three seams need care and are handled here:
//
//   - The chart models' own Init/Update/View methods speak v1 messages, so they
//     cannot be driven from this app's Update. Everything below uses their
//     imperative API instead (Push, Resize, Draw, View), which is generation-
//     agnostic and is the supported way to drive a chart you own the loop for.
//   - Chart styles are lipgloss v1 values, built from the theme's hex strings
//     rather than shared with the v2 styles directly.
//   - ntcharts' bubblezone support is v1 too, so charts are not click-mapped
//     the way the tab bar is. Mouse interaction stops at the tab strip.

import (
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/NimbleMarkets/ntcharts/barchart"
	"github.com/NimbleMarkets/ntcharts/sparkline"
	"github.com/charmbracelet/colorprofile"
	lgv1 "github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/lesliestandifer/go-template/internal/tui/theme"
)

const (
	// chartInterval is how often a fresh sample lands on the sparkline.
	chartInterval = 250 * time.Millisecond

	chartHeight   = 8
	minChartWidth = 24
)

// chartTickMsg advances the sparkline's synthetic data feed.
type chartTickMsg time.Time

func chartTick() tea.Cmd {
	return tea.Tick(chartInterval, func(t time.Time) tea.Msg { return chartTickMsg(t) })
}

// syncLegacyColorProfile points lipgloss v1 at the colour profile Bubble Tea v2
// negotiated with the terminal.
//
// The two libraries detect independently: lipgloss v1 probes os.Stdout through
// termenv, which reports no colour support whenever stdout is not the terminal
// Bubble Tea is actually driving — a pipe, a test harness, or any program using
// a custom output. Without this the charts would silently render as monochrome
// runes while the rest of the UI is in full colour.
//
// lipgloss v1's profile is process-global, so this is a process-wide setting
// rather than per-model state.
func syncLegacyColorProfile(p colorprofile.Profile) {
	lgv1.SetColorProfile(legacyProfile(p))
}

// legacyProfile maps a colorprofile.Profile onto its termenv equivalent. The
// two enums cover the same ground but neither their names nor their ordinals
// line up, so the mapping is written out rather than cast.
func legacyProfile(p colorprofile.Profile) termenv.Profile {
	switch p {
	case colorprofile.TrueColor:
		return termenv.TrueColor
	case colorprofile.ANSI256:
		return termenv.ANSI256
	case colorprofile.ANSI:
		return termenv.ANSI
	default: // Unknown, NoTTY, ASCII
		return termenv.Ascii
	}
}

// chartPanel renders the Charts tab: a sparkline fed live from a synthetic
// series, above a static bar chart.
type chartPanel struct {
	spark sparkline.Model
	bars  barchart.Model

	axis  lgv1.Style
	n     int // samples pushed so far; also the x of the next sample
	width int
}

func newChartPanel(th theme.Theme) chartPanel {
	p := chartPanel{
		spark: sparkline.New(minChartWidth, chartHeight,
			sparkline.WithStyle(lgv1.NewStyle().Foreground(lgv1.Color(th.Chart.Accent))),
			// The feed is bounded, so pinning the max keeps the waveform's
			// vertical scale steady instead of rescaling on every new peak.
			sparkline.WithMaxValue(sampleMax),
			sparkline.WithNoAutoMaxValue(),
		),
		bars:  barchart.New(minChartWidth, chartHeight),
		axis:  lgv1.NewStyle().Foreground(lgv1.Color(th.Chart.Axis)),
		width: minChartWidth,
	}

	p.bars.AxisStyle = p.axis
	p.bars.LabelStyle = p.axis
	p.bars.PushAll(barData(th))

	p.fill(minChartWidth)

	return p
}

// Synthetic feed. A pure function of the sample index keeps the demo
// deterministic, which is what makes it testable.
const sampleMax = 100

func sample(i int) float64 {
	x := float64(i)
	return sampleMax/2 + 34*math.Sin(x/6) + 12*math.Sin(x/2.3)
}

// barData builds the demo bar chart, taking one colour per bar from the theme's
// series palette.
func barData(th theme.Theme) []barchart.BarData {
	bars := []struct {
		label string
		value float64
	}{
		{"read", 58},
		{"write", 41},
		{"seek", 22},
		{"sync", 34},
	}

	data := make([]barchart.BarData, 0, len(bars))
	for i, b := range bars {
		hex := th.Chart.Series[i%len(th.Chart.Series)]

		data = append(data, barchart.BarData{
			Label: b.label,
			Values: []barchart.BarValue{{
				Name:  b.label,
				Value: b.value,
				Style: lgv1.NewStyle().Foreground(lgv1.Color(hex)),
			}},
		})
	}

	return data
}

// fill pushes n samples, so the sparkline arrives on screen already full rather
// than creeping in from the right over the first few seconds.
func (p *chartPanel) fill(n int) {
	for range n {
		p.advance()
	}
}

// advance pushes the next sample of the synthetic series.
func (p *chartPanel) advance() {
	p.spark.Push(sample(p.n))
	p.n++
}

// resize refits both charts to the available content width.
//
// ntcharts canvases are fixed-size and both widgets carry their data across a
// resize, so only the samples needed to fill new columns are pushed.
func (p *chartPanel) resize(width int) {
	width = max(width, minChartWidth)
	if width == p.width {
		return
	}

	grew := width - p.width
	p.width = width

	p.spark.Resize(width, chartHeight)
	p.bars.Resize(width, chartHeight)

	if grew > 0 {
		p.fill(grew)
	}
}

// view draws both charts. Draw rasterises the current data onto each canvas and
// has to run after any push or resize; doing it here keeps that ordering
// correct without the caller having to think about it.
func (p *chartPanel) view(th theme.Theme) string {
	p.spark.Draw()
	p.bars.Draw()

	return strings.Join([]string{
		th.Subtle.Render("throughput (synthetic, live)"),
		p.spark.View(),
		"",
		th.Subtle.Render("operations by kind"),
		p.bars.View(),
	}, "\n")
}
