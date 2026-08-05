package tui

// The chart widgets are driven through their imperative API (Push, Resize,
// Draw, View) rather than as nested Bubble Tea models: this panel owns the
// data feed and the sizing, so there is nothing left for their Update to
// decide. Handing them messages would only add ntcharts' own mouse zoom and
// scroll handling, which this panel does not use.

import (
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/NimbleMarkets/ntcharts/v2/barchart"
	"github.com/NimbleMarkets/ntcharts/v2/sparkline"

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

// chartPanel renders the Charts tab: a sparkline fed live from a synthetic
// series, above a static bar chart.
type chartPanel struct {
	spark sparkline.Model
	bars  barchart.Model

	n     int // samples pushed so far; also the x of the next sample
	width int
}

func newChartPanel(th theme.Theme) chartPanel {
	p := chartPanel{
		spark: sparkline.New(minChartWidth, chartHeight,
			sparkline.WithStyle(th.Chart.Accent),
			// The feed is bounded, so pinning the max keeps the waveform's
			// vertical scale steady instead of rescaling on every new peak.
			sparkline.WithMaxValue(sampleMax),
			sparkline.WithNoAutoMaxValue(),
		),
		bars: barchart.New(minChartWidth, chartHeight,
			// Axis and label styles; the bars themselves are styled per value
			// in barData.
			barchart.WithStyles(th.Chart.Axis, th.Chart.Axis),
		),
		width: minChartWidth,
	}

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
		data = append(data, barchart.BarData{
			Label: b.label,
			Values: []barchart.BarValue{{
				Name:  b.label,
				Value: b.value,
				Style: th.Chart.Series[i%len(th.Chart.Series)],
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
