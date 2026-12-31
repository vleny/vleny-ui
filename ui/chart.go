package vlenyui

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"

	"github.com/vleny/vleny-ui/theme"
)

// ChartCurve is MyGo's line interpolation curve, named under the kit so a
// caller can pick one without importing ui/chart.
type ChartCurve = chart.Curve

// Line interpolation curves accepted by ChartSeries.Curve.
const (
	ChartCurveLinear     ChartCurve = chart.CurveLinear
	ChartCurveMonotone   ChartCurve = chart.CurveMonotone
	ChartCurveStepAfter  ChartCurve = chart.CurveStepAfter
	ChartCurveStepBefore ChartCurve = chart.CurveStepBefore
	ChartCurveStep       ChartCurve = chart.CurveStep
)

// ChartSeries is one series of a LineChart or BarChart, one value per label
// in ChartProps.Labels. Only Values is required; zero fields take the kit's
// defaults.
type ChartSeries struct {
	// Name labels the series beside its swatch in the hover card. Empty
	// leaves the value without a name; the kit never supplies one.
	Name string
	// Values holds the series' numbers in category order. Trailing labels
	// past len(Values) draw nothing for this series; NaN skips that point.
	Values []float64
	// Color paints the line, bars and swatch; the zero color takes
	// theme.ChartSeries for the series' position.
	Color s.Color
	// Width is a line's stroke width in DIPs for LineChart; zero uses the
	// default stroke. Ignored by BarChart.
	Width float32
	// Curve interpolates a line for LineChart; zero joins straight
	// segments. Ignored by BarChart.
	Curve ChartCurve
	// Area fills the region between a line and the bottom of the plot at a
	// quiet alpha for LineChart. Ignored by BarChart.
	Area bool
}

// ChartProps is what LineChart and BarChart share: categories, y domain and
// formatting, hover feedback and accessible naming. The zero value is a
// chart with default height, a nice auto y domain, horizontal hairline grid
// and crosshair with active dots, but no hover card and no product text.
// Slices are read when the constructor runs; rebuild the chart inside
// Dynamic to swap data sets.
type ChartProps struct {
	// Labels names the categories along the bottom axis and sets the band
	// positions shared by points, bars and selection. A series' values past
	// len(Labels) draw nothing.
	Labels []string
	// Height is the plot's height in DIPs; zero or negative uses the kit's
	// default plot height.
	Height float32
	// YMin and YMax bound the y domain when YMax > YMin. Otherwise the domain
	// is derived from the values inside Labels (and zero for bars) and
	// rounded to round ticks. Values outside an explicit domain clamp to the
	// plot edge.
	YMin, YMax float64
	// Ticks is the target y-axis tick count; zero or negative uses the kit's
	// default count.
	Ticks int
	// FormatY formats y-axis tick labels. Nil uses the tick's own step
	// format.
	FormatY func(v float64) string
	// FormatValue formats a value in the hover card. Nil uses the shortest
	// decimal form of the number.
	FormatValue func(v float64) string
	// Tooltip shows a floating card for the selected point listing each
	// series' color, Name and formatted value under the category label.
	Tooltip bool
	// HideGrid drops the horizontal grid hairlines.
	HideGrid bool
	// Label names the plot for assistive technology, or while keyboard
	// selection moves and Describe is nil.
	Label string
	// Describe returns the assistive-technology description of point i, as
	// MyGo's chart selection announces it while arrow keys move. Nil keeps
	// the plot's Label.
	Describe func(i int) string
}

// LineChartProps configures LineChart.
type LineChartProps struct {
	ChartProps
	// Series holds the lines drawn over the category positions, in order.
	Series []ChartSeries
}

// BarChartProps configures BarChart.
type BarChartProps struct {
	ChartProps
	// Series holds the bars. Adjacent series share each category's band
	// side by side unless Stacked is set.
	Series []ChartSeries
	// Stacked piles series values above (and negative values below) zero
	// using MyGo's standard stacking.
	Stacked bool
}

// LineChart draws lines (and optional area fills) over category positions
// with kit roles for axes, grid and hover marks, and returns MyGo's plot root
// so the caller can size and style it further. Pointer movement or Tab plus
// the arrow keys choose a point: a crosshair and active dots show it, and
// Tooltip adds a shared cross-series card. Data ink uses theme.ChartSeries
// unless a series sets Color.
func LineChart(p LineChartProps) ui.Element {
	return buildChart(chartKindLine, p.ChartProps, p.Series, false)
}

// BarChart draws grouped or stacked bars over category positions with kit
// roles for axes, grid and hover marks, and returns MyGo's plot root.
func BarChart(p BarChartProps) ui.Element {
	return buildChart(chartKindBar, p.ChartProps, p.Series, p.Stacked)
}

type chartKind int

const (
	chartKindLine chartKind = iota
	chartKindBar
)

// Scale ratios and the area fill's share of its series color, not palette
// values: a band leaves a fifth of each step between bands and a tenth at the
// ends, and an area fill stays well behind its line.
const (
	chartBandInner       float32 = 0.2
	chartBandOuter       float32 = 0.1
	chartAreaFillAlpha   float32 = 0.14
	chartMaxBottomLabels         = 12
)

// chartFrame is the immutable geometry a plot draws and positions with.
type chartFrame struct {
	labels  []string
	names   []string
	band    chart.Band
	xs      []float32
	yTicks  []chart.Tick
	xTicks  []chart.Tick
	y       chart.Linear
	vals    [][]float64
	ys      [][]float32
	segs    [][]chart.Segment
	colors  []s.Color
	widths  []float32
	curves  []ChartCurve
	areas   []bool
	base    float32
	stacked bool
}

func buildChart(kind chartKind, p ChartProps, series []ChartSeries, stacked bool) ui.Element {
	m := makeChartFrame(kind, stacked, p, series)
	selected := ui.NewSignal(-1)
	formatVal := p.FormatValue
	if formatVal == nil {
		formatVal = func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	}

	axes := chart.Axes{
		Ticks: func(side chart.Side) []chart.Tick {
			switch side {
			case chart.Left:
				return m.yTicks
			case chart.Bottom:
				return m.xTicks
			default:
				return nil
			}
		},
		Label: func(_ chart.Side, t chart.Tick) {
			// Bottom and top tick slots are zero wide and rely on NoWrap to
			// overflow centered on the tick; SingleLine would fit to zero.
			ui.Text(t.Label).Style(
				s.FontSize(theme.MetaSize), s.FixedLineHeight(theme.MetaLine),
				s.TextColor(theme.TextSecondary), s.NoWrap(true),
			)
		},
		Gap: chartAxisGap,
	}

	return chart.Plot(axes, func(area ui.Element) {
		area.Draw(func(pl *ui.Painter, r ui.Rect) {
			paintChartArea(pl, r, theme.OfPainter(pl), m, kind, p.HideGrid)
		})

		// Select owns pointer and keyboard movement over the plot; position
		// marks read the same xs so pointer and keys land on one point.
		chart.Select(area, chart.Selection{
			Index:    selected,
			Xs:       func() []float32 { return m.xs },
			Describe: p.Describe,
		})
		area.Label(func() string {
			if i := selected.Get(); i >= 0 && i < len(m.labels) && p.Describe != nil {
				return p.Describe(i)
			}
			return p.Label
		})

		// Crosshair: one hairline element whose offset follows xs[i]. It
		// never catches the pointer that moves the selection.
		ui.Box().PassThrough(true).Style(
			s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(chartCrosshairW),
			s.Background(theme.BorderStrong), s.NoShrink(true),
			s.Left(func() s.Length {
				if i := selected.Get(); i >= 0 && i < len(m.xs) {
					return s.Percent(100 * m.xs[i])
				}
				return s.Percent(0)
			}),
			s.Opacity(func() float32 {
				if i := selected.Get(); i >= 0 && i < len(m.xs) {
					return 1
				}
				return 0
			}),
		)

		// Active point dots, one per series, positioned by bindings rather
		// than rebuilt as the selection moves.
		for si, item := range series {
			ui.Box().Key(si).PassThrough(true).Style(
				s.Position(s.Absolute), s.Width(chartDotSize), s.Height(chartDotSize),
				s.MarginLeft(-chartDotSize/2), s.MarginBottom(-chartDotSize/2),
				s.Radius(chartDotSize/2), s.Background(chartSeriesColor(item.Color, si)),
				s.BorderWidth(chartDotRingWidth), s.BorderColor(theme.SurfaceRaised),
				s.Left(func() s.Length {
					if i := selected.Get(); i >= 0 && i < len(m.xs) {
						return s.Percent(100 * m.xs[i])
					}
					return s.Percent(0)
				}),
				s.Bottom(func() s.Length {
					if y, ok := m.pointY(si, selected.Get()); ok {
						return s.Percent(100 * y)
					}
					return s.Percent(0)
				}),
				s.Opacity(func() float32 {
					if _, ok := m.pointY(si, selected.Get()); ok {
						return 1
					}
					return 0
				}),
			)
		}

		if p.Tooltip {
			ui.Show(func() bool {
				i := selected.Get()
				return i >= 0 && i < len(m.labels)
			}, func() {
				buildChartTooltip(formatVal, m, selected)
			})
		}
	}).Style(s.Height(chartHeight(p.Height)))
}

func (m chartFrame) pointY(si, i int) (float32, bool) {
	if si < 0 || si >= len(m.ys) || i < 0 || i >= len(m.ys[si]) {
		return 0, false
	}
	y := m.ys[si][i]
	if math.IsNaN(float64(y)) {
		return 0, false
	}
	return y, true
}

func chartHeight(h float32) float32 {
	if h > 0 {
		return h
	}
	return chartDefaultHeight
}

func chartSeriesColor(c s.Color, i int) s.Color {
	if c.IsSet() {
		return c
	}
	return theme.ChartSeries(i)
}

// makeChartFrame maps labels and raw series values into plot fractions and
// tick slices. Values past len(labels) are ignored everywhere so axes, marks
// and selection share one extent.
func makeChartFrame(kind chartKind, stacked bool, p ChartProps, series []ChartSeries) chartFrame {
	labels := append([]string(nil), p.Labels...)
	band := chart.NewBand(labels...).Padding(chartBandInner, chartBandOuter)
	m := chartFrame{
		labels: labels,
		band:   band,
		names:  make([]string, len(series)),
		colors: make([]s.Color, len(series)),
		widths: make([]float32, len(series)),
		curves: make([]ChartCurve, len(series)),
		areas:  make([]bool, len(series)),
		vals:   make([][]float64, len(series)),
		ys:     make([][]float32, len(series)),
	}
	m.stacked = kind == chartKindBar && stacked
	m.xs = make([]float32, len(labels))
	for i := range labels {
		m.xs[i] = band.At(i)
	}

	extVals := make([]float64, 0)
	for si, s := range series {
		m.names[si] = s.Name
		m.colors[si] = chartSeriesColor(s.Color, si)
		m.widths[si] = s.Width
		if m.widths[si] <= 0 {
			m.widths[si] = chartLineWidth
		}
		m.curves[si] = s.Curve
		m.areas[si] = s.Area
		vals := append([]float64(nil), s.Values[:min(len(s.Values), len(labels))]...)
		m.vals[si] = vals
		extVals = append(extVals, vals...)
		m.ys[si] = make([]float32, len(vals))
		for k, v := range vals {
			if math.IsNaN(v) {
				m.ys[si][k] = float32(math.NaN())
			}
		}
	}

	if m.stacked {
		m.segs = chart.Stack(seriesValues(m.vals, len(labels)), chart.StackStandard)
		extVals = extVals[:0]
		for _, row := range m.segs {
			for _, seg := range row {
				extVals = append(extVals, seg.Lo, seg.Hi)
			}
		}
	}

	var y chart.Linear
	if p.YMax > p.YMin {
		y = chart.NewLinear(p.YMin, p.YMax)
	} else {
		lo, hi := chart.Extent(extVals...)
		if kind == chartKindBar {
			lo = min(lo, 0)
			hi = max(hi, 0)
		}
		if lo == hi {
			pad := max(1, math.Abs(lo)*0.1)
			lo, hi = lo-pad, hi+pad
		}
		y = chart.NewLinear(lo, hi).Nice(nTicksOrDefault(p.Ticks))
	}
	y.Clamp = true
	if p.FormatY != nil {
		y.Format = p.FormatY
	}
	m.y = y
	m.yTicks = y.Ticks(nTicksOrDefault(p.Ticks))

	baseVal := min(max(0, y.Lo), y.Hi)
	m.base = y.At(baseVal)
	for si, vals := range m.vals {
		for k, v := range vals {
			if !math.IsNaN(v) {
				m.ys[si][k] = y.At(v)
			}
		}
	}

	xTicks := band.Ticks()
	if len(xTicks) > chartMaxBottomLabels {
		step := (len(xTicks) + chartMaxBottomLabels - 1) / chartMaxBottomLabels
		thin := make([]chart.Tick, 0, (len(xTicks)+step-1)/step)
		for i, t := range xTicks {
			if i%step == 0 {
				thin = append(thin, t)
			}
		}
		xTicks = thin
	}
	m.xTicks = xTicks
	return m
}

func nTicksOrDefault(n int) int {
	if n > 0 {
		return n
	}
	return chartDefaultTicks
}

func seriesValues(vals [][]float64, n int) [][]float64 {
	out := make([][]float64, len(vals))
	for i, row := range vals {
		out[i] = row[:min(len(row), n)]
	}
	return out
}

// paintChartArea draws grid hairlines and the series marks, and nothing else:
// selection marks live in overlay elements so they stay style-driven.
// Colors resolve against the painter's theme so custom accents and Themed
// subtrees reach the canvas too.
func paintChartArea(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, m chartFrame, kind chartKind, hideGrid bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	if !hideGrid {
		for _, t := range m.yTicks {
			if t.At < 0 || t.At > 1 {
				continue
			}
			yy := chart.Y(r, t.At)
			pl.Line(r.X, yy, r.X+r.W, yy, ruleHeight, tk.BorderHairline)
		}
	}
	resolve := func(c s.Color) s.Color { return pl.Theme().Resolve(c) }

	if kind == chartKindBar {
		count := len(m.vals)
		if count == 0 {
			return
		}
		slots := count
		if m.stacked {
			// Stacked bars share the whole band width instead of slicing it
			// into per-series slots.
			slots = 1
		}
		for si := range count {
			col := resolve(m.colors[si])
			for k := range m.labels {
				slotIndex := si
				if m.stacked {
					slotIndex = 0
				}
				x0, x1 := barSlotX(r, m.band.Band(k), slots, slotIndex)
				yBase, yVal := m.base, float32(0)
				if m.stacked {
					if k >= len(m.vals[si]) || k >= len(m.segs[si]) || math.IsNaN(m.vals[si][k]) {
						continue
					}
					seg := m.segs[si][k]
					yBase, yVal = m.y.At(seg.Lo), m.y.At(seg.Hi)
				} else {
					if k >= len(m.vals[si]) || math.IsNaN(m.vals[si][k]) {
						continue
					}
					yVal = m.y.At(m.vals[si][k])
				}
				drawBarRect(pl, x0, x1, chart.Y(r, yBase), chart.Y(r, yVal), r, col)
			}
		}
		return
	}

	// Lines: area fills first so every stroke sits above every fill.
	for pass := range 2 {
		for si := range m.ys {
			if pass == 0 && !m.areas[si] {
				continue
			}
			n := min(len(m.ys[si]), len(m.xs))
			if n == 0 {
				continue
			}
			col := resolve(m.colors[si])
			if pass == 0 {
				pl.FillPath(chart.Area(r, m.xs[:n], nil, m.ys[si][:n], m.curves[si]), col.Alpha(chartAreaFillAlpha))
			} else {
				pl.StrokePath(chart.Line(r, m.xs[:n], m.ys[si][:n], m.curves[si]), m.widths[si], col)
			}
		}
	}
}

func barSlotX(r ui.Rect, band chart.Span, count, si int) (float32, float32) {
	sub := (band.Hi - band.Lo) / float32(count)
	x0 := chart.X(r, band.Lo+float32(si)*sub)
	x1 := chart.X(r, band.Lo+float32(si+1)*sub)
	gap := min(chartBarGap, (x1-x0)*0.2)
	return x0 + gap/2, x1 - gap/2
}

func drawBarRect(pl *ui.Painter, x0, x1, yBase, yVal float32, box ui.Rect, col s.Color) {
	top := max(min(yBase, yVal), box.Y)
	bottom := min(max(yBase, yVal), box.Y+box.H)
	if bottom-top < 0.5 || x1-x0 <= 0 {
		return
	}
	radius := min(theme.RadiusSM, (x1-x0)/2, bottom-top)
	radii := [4]float32{radius, radius, 0, 0}
	if yVal > yBase {
		radii = [4]float32{0, 0, radius, radius}
	}
	pl.FillRadii(ui.Rect{X: x0, Y: top, W: x1 - x0, H: bottom - top}, radii, col)
}

// buildChartTooltip mounts one raised card per selection episode; its
// position, header and row values are bindings, so moving between points
// never rebuilds the card's elements. Past the flip ratio it shifts its own
// width to the crosshair's left side instead.
func buildChartTooltip(formatVal func(float64) string, m chartFrame, selected *ui.Signal[int]) {
	card := ui.Column().PassThrough(true).Style(
		s.Padding(chartTooltipPadY, chartTooltipPadX), s.Gap(chartTooltipRowGap),
		s.Background(theme.SurfaceRaised), s.BorderColor(theme.BorderHairline),
		s.BorderWidth(1), s.Radius(theme.RadiusSM), s.MaxWidth(popoverMaxWidth),
		s.Position(s.Absolute), s.Top(chartTooltipTop), s.ZIndex(2), s.NoShrink(true),
		s.Left(func() s.Length {
			return s.Percent(100 * selectedFraction(m, selected.Get()))
		}),
		s.Dynamic(func() s.Attr {
			if selectedFraction(m, selected.Get()) > chartTooltipFlipRatio {
				return s.Of(s.TranslatePercent(-100, 0), s.MarginLeft(-chartTooltipOffset))
			}
			return s.Of(s.TranslatePercent(0, 0), s.MarginLeft(chartTooltipOffset))
		}),
	)
	theme.Elevate(card, theme.ElevationTooltip)
	card.Children(func() {
		ui.Text(func() string {
			if i := selected.Get(); i >= 0 && i < len(m.labels) {
				return m.labels[i]
			}
			return ""
		}).Style(
			s.FontSize(theme.MetaSize), s.FixedLineHeight(theme.MetaLine),
			s.FontWeight(s.Weight(FontWeightSemibold)), s.TextColor(theme.TextPrimary),
			s.SingleLine(true),
		)

		for si := range m.vals {
			name := m.names[si]
			valueText := func() string {
				i := selected.Get()
				if i < 0 || i >= len(m.vals[si]) || math.IsNaN(m.vals[si][i]) {
					return ""
				}
				return formatVal(m.vals[si][i])
			}
			ui.Row().Key(si).Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(chartTooltipGroupGap)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(chartTooltipRowGap)).Children(func() {
					ui.Box().Style(
						s.Width(chartSwatchSize), s.Height(chartSwatchSize),
						s.Radius(theme.RadiusXS), s.Background(m.colors[si]),
						s.NoShrink(true),
					)
					if name != "" {
						ui.Text(name).Style(
							s.FontSize(theme.MetaSize), s.FixedLineHeight(theme.MetaLine),
							s.TextColor(theme.TextSecondary), s.SingleLine(true),
						)
					}
				})
				ui.Text(valueText).Style(
					s.FontSize(theme.MetaSize), s.FixedLineHeight(theme.MetaLine),
					s.FontWeight(s.Weight(fontWeightMedium)), s.TextColor(theme.TextPrimary),
					s.SingleLine(true),
				)
			})
		}
	})
}

func selectedFraction(m chartFrame, i int) float32 {
	if i >= 0 && i < len(m.xs) {
		return m.xs[i]
	}
	return 0
}
