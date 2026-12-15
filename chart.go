package kumo

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
)

// ChartType chooses the marks for a TimeseriesChart.
type ChartType int

const (
	ChartLine ChartType = iota
	ChartArea
	ChartBar
)

// TimeseriesPoint is a sample. A non-finite Value breaks a line.
type TimeseriesPoint struct {
	Time  time.Time
	Value float64
}

// TimeseriesData names one series. At duplicate times the last sample wins.
// A zero Color picks the next color from the active theme.
type TimeseriesData struct {
	Name  string
	Data  []TimeseriesPoint
	Color style.Color
}

// TimeseriesThreshold places a horizontal reference line on the value axis.
type TimeseriesThreshold struct {
	Name  string
	Value float64
	Color style.Color
}

// TimeseriesChartOptions configures a native chart, not an ECharts option object.
type TimeseriesChartOptions struct {
	Label                          string
	Type                           ChartType
	Height                         float32 // plot height in DIPs, default 200
	HideLegend                     bool
	XAxisTickCount, YAxisTickCount int
	XAxisTickFormat                func(time.Time) string
	YAxisTickFormat                func(float64) string
	TooltipTimestampFormat         func(time.Time) string
	TooltipValueFormat             func(float64) string
	Thresholds                     []TimeseriesThreshold
}

type chartSeries struct {
	name   string
	color  style.Color
	values map[time.Time]float64
	times  []time.Time
	xs, ys []float32
}
type chartModel struct {
	times      []time.Time
	xs         []float32
	series     []chartSeries
	x          chart.Time
	y          chart.Linear
	barWidth   float32
	thresholds []TimeseriesThreshold
}

func chartFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func newChartModel(data []TimeseriesData, o TimeseriesChartOptions) chartModel {
	k := tok()
	palette := []style.Color{k.Brand, k.BadgeTeal, k.BadgePurple, k.BadgeOrange, k.BadgeRed, k.BadgeGreen}
	var m chartModel
	var location *time.Location
	seen := make(map[time.Time]bool)
	lo, hi := math.Inf(1), math.Inf(-1)
	for i, d := range data {
		s := chartSeries{name: d.Name, color: d.Color, values: make(map[time.Time]float64)}
		if s.name == "" {
			s.name = fmt.Sprintf("Series %d", i+1)
		}
		if s.color.A == 0 {
			s.color = palette[i%len(palette)]
		}
		for _, p := range d.Data {
			if location == nil {
				location = p.Time.Location()
			}
			t := p.Time.Round(0).In(location)
			if _, ok := s.values[t]; !ok {
				s.times = append(s.times, t)
			}
			s.values[t] = p.Value
		}
		slices.SortFunc(s.times, time.Time.Compare)
		for _, t := range s.times {
			v := s.values[t]
			if !chartFinite(v) {
				continue
			}
			lo, hi = min(lo, v), max(hi, v)
			if !seen[t] {
				seen[t] = true
				m.times = append(m.times, t)
			}
		}
		m.series = append(m.series, s)
	}
	if len(m.times) == 0 {
		return m
	}
	slices.SortFunc(m.times, time.Time.Compare)
	from, to := m.times[0], m.times[len(m.times)-1]
	gap := time.Hour
	if len(m.times) > 1 {
		gap = to.Sub(from)
		for i, t := range m.times[1:] {
			gap = min(gap, t.Sub(m.times[i]))
		}
	}
	pad := to.Sub(from) / 20
	if o.Type == ChartBar || len(m.times) == 1 {
		pad = gap / 2
	}
	m.x = chart.NewTime(from.Add(-pad), to.Add(pad))
	m.x.Format = o.XAxisTickFormat
	for _, t := range m.times {
		m.xs = append(m.xs, m.x.At(t))
	}
	m.barWidth = 0.8 * float32(float64(gap)/float64(m.x.To.Sub(m.x.From))) / float32(len(data))
	for _, th := range o.Thresholds {
		if !chartFinite(th.Value) {
			continue
		}
		if th.Color.A == 0 {
			th.Color = k.Danger
		}
		lo, hi = min(lo, th.Value), max(hi, th.Value)
		m.thresholds = append(m.thresholds, th)
	}
	if o.Type != ChartLine || lo == hi {
		lo, hi = min(lo, 0), max(hi, 0)
	}
	if lo == hi {
		hi = 1
	}
	m.y = chart.NewLinear(lo, hi).Nice(o.YAxisTickCount)
	m.y.Format = o.YAxisTickFormat
	for i := range m.series {
		s := &m.series[i]
		for _, t := range s.times {
			v := s.values[t]
			if !chartFinite(v) {
				v = math.NaN()
			}
			s.xs = append(s.xs, m.x.At(t))
			s.ys = append(s.ys, m.y.At(v))
		}
	}
	return m
}

func (m chartModel) draw(p *ui.Painter, r ui.Rect, kind ChartType) {
	for i, s := range m.series {
		if kind == ChartBar {
			baseline := chart.Y(r, m.y.At(0))
			for j, x := range s.xs {
				if !chartFinite(float64(s.ys[j])) {
					continue
				}
				y := chart.Y(r, s.ys[j])
				left := x + (float32(i)-float32(len(m.series))/2)*m.barWidth
				p.Fill(ui.Rect{X: chart.X(r, left), Y: min(y, baseline), W: r.W * m.barWidth, H: max(y, baseline) - min(y, baseline)}, s.color, 0)
			}
			continue
		}
		if kind == ChartArea {
			base := make([]float32, len(s.xs))
			for j := range base {
				base[j] = m.y.At(0)
			}
			p.FillPath(chart.Area(r, s.xs, base, s.ys, chart.CurveLinear), s.color.Alpha(.16))
		}
		p.StrokePath(chart.Line(r, s.xs, s.ys, chart.CurveLinear), 2, s.color)
		// Lines need two vertices. Still show isolated samples between gaps.
		valid := func(j int) bool { return j >= 0 && j < len(s.ys) && chartFinite(float64(s.ys[j])) }
		for j, x := range s.xs {
			if valid(j) && !valid(j-1) && !valid(j+1) {
				p.Fill(ui.Rect{X: chart.X(r, x) - 2, Y: chart.Y(r, s.ys[j]) - 2, W: 4, H: 4}, s.color, 2)
			}
		}
	}
	for _, th := range m.thresholds {
		y := chart.Y(r, m.y.At(th.Value))
		p.Line(r.X, y, r.X+r.W, y, 1.5, th.Color)
	}
}

// TimeseriesChart draws time-proportional lines, areas or grouped bars. Hover
// or Tab and use the arrow keys to inspect exact values at each sample time.
// Rebuild in ui.Dynamic when replacing the data.
func TimeseriesChart(data []TimeseriesData, opts ...TimeseriesChartOptions) ui.Element {
	o, k := first(opts), tok()
	if o.Height <= 0 {
		o.Height = 200
	}
	if o.XAxisTickCount <= 0 {
		o.XAxisTickCount = 4
	}
	if o.YAxisTickCount <= 0 {
		o.YAxisTickCount = 4
	}
	if o.TooltipTimestampFormat == nil {
		o.TooltipTimestampFormat = func(t time.Time) string { return t.Format("2006-01-02 15:04:05.999") }
	}
	if o.TooltipValueFormat == nil {
		o.TooltipValueFormat = func(v float64) string { return fmt.Sprint(v) }
	}
	m := newChartModel(data, o)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(8))
	root.Children(func() {
		if o.Label != "" {
			ui.Text(o.Label).Style(style.TextColor(k.TextDefault), style.FontWeight(500))
		}
		if len(m.times) == 0 {
			ui.Text(Strings.NoResults).Style(style.TextColor(k.TextSubtle))
			return
		}
		caption := func(s string) {
			ui.Text(s).Style(style.FontSize(k.TextXS), style.TextColor(k.TextSubtle), style.NoWrap(true))
		}
		if !o.HideLegend {
			ui.Row().Style(style.Wrap(true), style.Gap(12)).Children(func() {
				item := func(name string, c style.Color) {
					ui.Row().Style(style.Gap(5), style.Align(style.Center)).Children(func() {
						ui.Box().Style(style.Width(8), style.Height(8), style.Radius(4), style.Background(c))
						caption(name)
					})
				}
				for _, s := range m.series {
					item(s.name, s.color)
				}
				for _, th := range m.thresholds {
					item(strings.TrimSpace(th.Name+" "+o.TooltipValueFormat(th.Value)), th.Color)
				}
			})
		}
		sel := ui.NewSignal(-1)
		describe := func(i int) string {
			if i < 0 || i >= len(m.times) {
				return ""
			}
			t := m.times[i]
			parts := []string{o.TooltipTimestampFormat(t)}
			for _, s := range m.series {
				if v, ok := s.values[t]; ok && chartFinite(v) {
					parts = append(parts, s.name+": "+o.TooltipValueFormat(v))
				}
			}
			return strings.Join(parts, "  ·  ")
		}
		ticks := m.y.Ticks(o.YAxisTickCount)
		axes := chart.Axes{Left: ticks, Bottom: m.x.Ticks(o.XAxisTickCount), Gap: 6, Label: func(_ chart.Side, t chart.Tick) { caption(t.Label) }}
		chart.Plot(axes, func(area ui.Element) {
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				for _, tick := range ticks {
					y := chart.Y(r, tick.At)
					p.Line(r.X, y, r.X+r.W, y, 1, k.Hairline)
				}
				m.draw(p, r, o.Type)
			})
			chart.Select(area, chart.Selection{Index: sel, Xs: func() []float32 { return m.xs }, Label: o.Label, Describe: describe})
			ui.Dynamic(func() {
				i := sel.Get()
				if i < 0 {
					return
				}
				chart.RuleX(m.xs[i], 1).Style(style.Background(k.Focus))
				if o.Type != ChartBar {
					for _, s := range m.series {
						if v, ok := s.values[m.times[i]]; ok && chartFinite(v) {
							chart.Point(m.xs[i], m.y.At(v), 8, 8).Style(style.Radius(4), style.Background(s.color))
						}
					}
				}
			})
		}).Style(style.Height(o.Height), style.Width(style.Fill), style.Padding(4, 18))
		ui.Text(func() string { return describe(sel.Get()) }).Style(style.FontSize(k.TextXS), style.TextColor(k.TextDefault), style.FontFeatures("tnum"), style.MinHeight(18))
	})
	return root
}
