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
	// decimal form of the number. Normalized charts pass each series' share
	// (0 to 1) and the sum of shares rather than the raw values.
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
	// TotalLabel labels the sum row in the hover card when Stacked or
	// Normalized is set. Empty leaves the sum row out; the kit never supplies
	// a word for it.
	TotalLabel string
}

// LineChartProps configures LineChart.
type LineChartProps struct {
	ChartProps
	// Series holds the lines drawn over the category positions, in order.
	Series []ChartSeries
	// Stacked piles series on top of each other between their running
	// totals: each series fills down to the one below it instead of to the
	// plot's bottom, and its dots and line sit on its top edge. When Tooltip
	// is on, the card also shows a total row for the category.
	Stacked bool
	// Normalized piles series as shares of each category's absolute sum (0
	// to 1 on the y axis for non-negative data, labeled as percentages unless
	// FormatY is set) and implies Stacked. Negative values stack below zero.
	Normalized bool
}

// BarChartProps configures BarChart.
type BarChartProps struct {
	ChartProps
	// Series holds the bars. Adjacent series share each category's band
	// side by side unless Stacked or Normalized is set.
	Series []ChartSeries
	// Stacked piles series values above (and negative values below) zero
	// using MyGo's standard stacking.
	Stacked bool
	// Normalized piles series as shares of each category's absolute sum
	// from 0 to 1 for non-negative data, labeled as percentages unless
	// FormatY is set, and implies Stacked.
	Normalized bool
	// Horizontal lays categories down the left axis (first at the top) and
	// values along the bottom axis, for long category names or rankings.
	// ArrowUp/ArrowDown move the selection alongside Home/End.
	Horizontal bool
}

// LineChart draws lines (and optional area fills) over category positions
// with kit roles for axes, grid and hover marks, and returns MyGo's plot root
// so the caller can size and style it further. Pointer movement or Tab plus
// the arrow keys choose a point: a crosshair and active dots show it, and
// Tooltip adds a shared cross-series card. Data ink uses theme.ChartSeries
// unless a series sets Color.
func LineChart(p LineChartProps) ui.Element {
	return buildChart(chartKindLine, p.ChartProps, p.Series, stackModeOf(p.Stacked, p.Normalized), false)
}

// BarChart draws grouped, stacked or normalized bars, vertical or
// horizontal, over category positions with kit roles for axes, grid and
// hover marks, and returns MyGo's plot root.
func BarChart(p BarChartProps) ui.Element {
	return buildChart(chartKindBar, p.ChartProps, p.Series, stackModeOf(p.Stacked, p.Normalized), p.Horizontal)
}

// chartStackMode encodes the three pile modes in one value so a vertical and
// a horizontal plot share the same stacking math.
type chartStackMode int

const (
	stackNone chartStackMode = iota
	stackStandard
	stackPercent
)

func stackModeOf(stacked, normalized bool) chartStackMode {
	if normalized {
		return stackPercent
	}
	if stacked {
		return stackStandard
	}
	return stackNone
}

func (s chartStackMode) isStacked() bool { return s != stackNone }

func (s chartStackMode) chartStacking() chart.Stacking {
	if s == stackPercent {
		return chart.StackNormalized
	}
	return chart.StackStandard
}

type chartKind int

const (
	chartKindLine chartKind = iota
	chartKindBar
)

// Scale ratios and the area fill's share of its series color, not palette
// values: a band leaves a fifth of each step between bands and a tenth at the
// ends, and stacked area fills stay more solid than an overlapping fill.
const (
	chartBandInner       float32 = 0.2
	chartBandOuter       float32 = 0.1
	chartAreaFillAlpha   float32 = 0.14
	chartStackFillAlpha  float32 = 0.85
	chartMaxBottomLabels         = 12
)

// chartFrame is the immutable geometry a plot draws and positions with.
// centers[i] is category i's fraction along the category axis (left to right
// normally, top to bottom for a horizontal bar chart); m.band always runs
// left to right, so drawing code flips it with 1-f when m.horiz is set.
type chartFrame struct {
	labels  []string
	names   []string
	band    chart.Band
	xs      []float32
	centers []float32
	yTicks  []chart.Tick
	xTicks  []chart.Tick
	y       chart.Linear
	vals    [][]float64
	ys      [][]float32
	loYs    [][]float32
	segs    [][]chart.Segment
	totals  []float64
	colors  []s.Color
	widths  []float32
	curves  []ChartCurve
	areas   []bool
	base    float32
	stack   chartStackMode
	horiz   bool
}

func buildChart(kind chartKind, p ChartProps, series []ChartSeries, stack chartStackMode, horizontal bool) ui.Element {
	m := makeChartFrame(kind, stack, p, series)
	m.horiz = horizontal && kind == chartKindBar
	if m.horiz {
		// Categories go down the left axis (first at the top, where MyGo's
		// left axis puts fraction 1), values along the bottom axis.
		leftTicks := make([]chart.Tick, 0, len(m.labels))
		for k := range m.labels {
			frac := m.band.At(k)
			m.centers[k] = frac
			leftTicks = append(leftTicks, chart.Tick{At: 1 - frac, Value: float64(k), Label: m.labels[k]})
		}
		m.xTicks, m.yTicks = m.yTicks, leftTicks
	}
	selected := ui.NewSignal(-1)
	formatVal := chartValueFormat(p.FormatValue, stack)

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
		Label: func(side chart.Side, t chart.Tick) {
			ui.Text(t.Label).Style(chartTickLabelStyle(side == chart.Left)...)
		},
		Gap: chartAxisGap,
	}

	return chart.Plot(axes, func(area ui.Element) {
		area.Draw(func(pl *ui.Painter, r ui.Rect) {
			paintChartArea(pl, r, theme.OfPainter(pl), m, kind, p.HideGrid)
		})

		if m.horiz {
			selectHorizontalRows(area, m, selected, p.Describe)
			area.Label(func() string {
				if i := selected.Get(); i >= 0 && i < len(m.labels) && p.Describe != nil {
					return p.Describe(i)
				}
				return p.Label
			})
		} else {
			chart.Select(area, chart.Selection{
				Index:    selected,
				Xs:       func() []float32 { return m.centers },
				Label:    p.Label,
				Describe: p.Describe,
			})
		}

		if m.horiz {
			// A faint band wash marks the selected row without adding a
			// second crosshair to the vertical bars.
			ui.Box().PassThrough(true).Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0),
				s.Height(func() s.Length { return s.Percent(100 * m.band.Width()) }),
				s.Background(theme.FillSubtle), s.NoShrink(true),
				s.Top(func() s.Length {
					if i := selected.Get(); i >= 0 && i < len(m.centers) {
						return s.Percent(100 * (m.centers[i] - m.band.Width()/2))
					}
					return s.Percent(0)
				}),
				s.Opacity(func() float32 { return opacityIfValid(m.centers, selected.Get()) }),
			)
		} else {
			// Crosshair: one hairline element whose offset follows xs[i]. It
			// never catches the pointer that moves the selection.
			ui.Box().PassThrough(true).Style(
				s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(chartCrosshairW),
				s.Background(theme.BorderStrong), s.NoShrink(true),
				s.Left(func() s.Length { return percentOrZero(m.centers, selected.Get()) }),
				s.Opacity(func() float32 { return opacityIfValid(m.centers, selected.Get()) }),
			)
		}

		if kind == chartKindLine {
			// Active point dots, one per series, positioned by bindings rather
			// than rebuilt as the selection moves.
			for si, item := range series {
				ui.Box().Key(si).PassThrough(true).Style(
					s.Position(s.Absolute), s.Width(chartDotSize), s.Height(chartDotSize),
					s.MarginLeft(-chartDotSize/2), s.MarginBottom(-chartDotSize/2),
					s.Radius(chartDotSize/2), s.Background(chartSeriesColor(item.Color, si)),
					s.BorderWidth(chartDotRingWidth), s.BorderColor(theme.SurfaceRaised),
					s.Left(func() s.Length { return percentOrZero(m.centers, selected.Get()) }),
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
		}

		if p.Tooltip {
			ui.Show(func() bool {
				i := selected.Get()
				return i >= 0 && i < len(m.labels)
			}, func() {
				buildChartTooltip(formatVal, m, p.TotalLabel, selected)
			})
		}
	}).Style(s.Height(chartHeight(p.Height)))
}

// selectHorizontalRows gives a horizontal bar plot the same pointer and
// keyboard choice as chart.Select, choosing by vertical distance to each
// category row and moving with ArrowUp/ArrowDown.
func selectHorizontalRows(area ui.Element, m chartFrame, index *ui.Signal[int], describe func(int) string) {
	c := ui.Current()
	move := func(i int) {
		n := len(m.centers)
		if n == 0 {
			return
		}
		i = max(0, min(n-1, i))
		if i != index.Peek() && describe != nil {
			c.Announce(describe(i))
		}
		index.Set(i)
	}
	keys := false
	area.Focusable().OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || len(m.centers) == 0 {
			return false
		}
		i := index.Peek()
		switch k.Key {
		case ui.KeyDown, ui.KeyRight:
			if i < 0 {
				move(0)
			} else {
				move(i + 1)
			}
		case ui.KeyUp, ui.KeyLeft:
			if i < 0 {
				move(len(m.centers) - 1)
			} else {
				move(i - 1)
			}
		case ui.KeyHome:
			move(0)
		case ui.KeyEnd:
			move(len(m.centers) - 1)
		case ui.KeyEscape:
			if i < 0 {
				return false
			}
			index.Set(-1)
		default:
			return false
		}
		keys = true
		return true
	})
	area.OnPointerMove(func(_, y float32) {
		keys = false
		if h := area.Bounds().H; h > 0 {
			index.Set(chart.Nearest(m.centers, y/h))
		}
	})
	area.OnHover(func(in bool) {
		if !in && !keys {
			index.Set(-1)
		}
	})
}

func chartTickLabelStyle(left bool) []s.Attr {
	attrs := []s.Attr{
		s.FontSize(theme.MetaSize), s.FixedLineHeight(theme.MetaLine),
		s.TextColor(theme.TextSecondary), s.NoWrap(true),
	}
	if left {
		// Left tick slots are zero tall and align items to center vertically.
		attrs = append(attrs, s.Align(s.Center))
	}
	// Bottom and top tick slots are zero wide and rely on NoWrap to overflow
	// centered on the tick; SingleLine would fit to zero.
	return attrs
}

func percentOrZero(xs []float32, i int) s.Length {
	if i >= 0 && i < len(xs) {
		return s.Percent(100 * xs[i])
	}
	return s.Percent(0)
}

func opacityIfValid(xs []float32, i int) float32 {
	if i >= 0 && i < len(xs) {
		return 1
	}
	return 0
}

func chartValueFormat(format func(float64) string, stack chartStackMode) func(float64) string {
	if format != nil {
		return format
	}
	if stack == stackPercent {
		return func(v float64) string {
			return strconv.FormatFloat(v*100, 'f', 1, 64) + "%"
		}
	}
	return func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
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
func makeChartFrame(kind chartKind, stack chartStackMode, p ChartProps, series []ChartSeries) chartFrame {
	labels := append([]string(nil), p.Labels...)
	band := chart.NewBand(labels...).Padding(chartBandInner, chartBandOuter)
	m := chartFrame{
		labels:  labels,
		band:    band,
		names:   make([]string, len(series)),
		colors:  make([]s.Color, len(series)),
		widths:  make([]float32, len(series)),
		curves:  make([]ChartCurve, len(series)),
		areas:   make([]bool, len(series)),
		vals:    make([][]float64, len(series)),
		ys:      make([][]float32, len(series)),
		loYs:    make([][]float32, len(series)),
		stack:   stack,
		centers: centersCopy(band, len(labels)),
		xs:      make([]float32, len(labels)),
	}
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
		m.areas[si] = s.Area || stack.isStacked()
		vals := append([]float64(nil), s.Values[:min(len(s.Values), len(labels))]...)
		m.vals[si] = vals
		extVals = append(extVals, vals...)
		m.ys[si] = make([]float32, len(vals))
		m.loYs[si] = make([]float32, len(vals))
		for k, v := range vals {
			if math.IsNaN(v) {
				m.ys[si][k] = float32(math.NaN())
				m.loYs[si][k] = float32(math.NaN())
			}
		}
	}

	if stack.isStacked() {
		clean := make([][]float64, len(m.vals))
		for si, row := range m.vals {
			clean[si] = append([]float64(nil), row...)
		}
		m.segs = chart.Stack(clean, stack.chartStacking())
		if stack == stackPercent {
			// The hover card formats shares: normalize each series to its
			// slice of the category's absolute sum, matching the stack.
			for k := range labels {
				total := 0.0
				for _, row := range m.vals {
					if k < len(row) && !math.IsNaN(row[k]) {
						total += math.Abs(row[k])
					}
				}
				for _, row := range m.vals {
					if k >= len(row) || math.IsNaN(row[k]) {
						continue
					}
					if total > 0 {
						row[k] /= total
					} else {
						row[k] = 0
					}
				}
			}
		}
		m.totals = stackTotals(m.vals, len(labels))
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
	} else if stack == stackPercent {
		lo, hi := 0.0, 1.0
		for _, v := range extVals {
			lo, hi = math.Min(lo, v), math.Max(hi, v)
		}
		y = chart.NewLinear(lo, hi)
	} else {
		lo, hi := chart.Extent(extVals...)
		if kind == chartKindBar || stack.isStacked() {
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
	} else if stack == stackPercent {
		y.Format = func(v float64) string { return strconv.Itoa(int(math.Round(v*100))) + "%" }
	}
	m.y = y
	m.yTicks = y.Ticks(nTicksOrDefault(p.Ticks))
	if stack == stackPercent && p.YMax <= p.YMin {
		m.yTicks = []chart.Tick{
			{At: 0, Value: 0, Label: "0%"},
			{At: 0.25, Value: 0.25, Label: "25%"},
			{At: 0.5, Value: 0.5, Label: "50%"},
			{At: 0.75, Value: 0.75, Label: "75%"},
			{At: 1, Value: 1, Label: "100%"},
		}
		if p.FormatY != nil {
			for i := range m.yTicks {
				m.yTicks[i].Label = p.FormatY(m.yTicks[i].Value)
			}
		}
	}

	baseVal := min(max(0, y.Lo), y.Hi)
	m.base = y.At(baseVal)
	for si, vals := range m.vals {
		for k, v := range vals {
			if math.IsNaN(v) {
				continue
			}
			if stack.isStacked() {
				seg := m.segs[si][k]
				m.ys[si][k] = y.At(seg.Hi)
				m.loYs[si][k] = y.At(seg.Lo)
				continue
			}
			m.ys[si][k] = y.At(v)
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

// stackTotals sums the non-NaN values of each category for the optional
// total row in a stacked hover card.
func stackTotals(vals [][]float64, n int) []float64 {
	totals := make([]float64, n)
	for k := range n {
		sum := 0.0
		for _, row := range vals {
			if k < len(row) && !math.IsNaN(row[k]) {
				sum += row[k]
			}
		}
		totals[k] = sum
	}
	return totals
}

func nTicksOrDefault(n int) int {
	if n > 0 {
		return n
	}
	return chartDefaultTicks
}

// paintChartArea draws grid hairlines and the series marks, and nothing else:
// selection marks live in overlay elements so they stay style-driven.
// Colors resolve against the painter's theme so custom accents and Themed
// subtrees reach the canvas too.
func paintChartArea(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, m chartFrame, kind chartKind, hideGrid bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	horizontal := m.horiz
	if !hideGrid {
		if horizontal {
			for _, t := range m.xTicks {
				if t.At < 0 || t.At > 1 {
					continue
				}
				xx := chart.X(r, t.At)
				pl.Line(xx, r.Y, xx, r.Y+r.H, ruleHeight, tk.BorderHairline)
			}
		} else {
			for _, t := range m.yTicks {
				if t.At < 0 || t.At > 1 {
					continue
				}
				yy := chart.Y(r, t.At)
				pl.Line(r.X, yy, r.X+r.W, yy, ruleHeight, tk.BorderHairline)
			}
		}
	}
	resolve := func(c s.Color) s.Color { return pl.Theme().Resolve(c) }

	if kind == chartKindBar {
		count := len(m.vals)
		if count == 0 {
			return
		}
		slots := count
		if m.stack.isStacked() {
			// Stacked bars share the whole band width instead of slicing it
			// into per-series slots.
			slots = 1
		}
		for si := range count {
			col := resolve(m.colors[si])
			for k := range m.labels {
				slotIndex := si
				if m.stack.isStacked() {
					slotIndex = 0
				}
				if horizontal {
					y0, y1 := barSlotY(m.band.Band(k), slots, slotIndex, r)
					bx, vx := m.base, float32(0)
					if m.stack.isStacked() {
						if k >= len(m.vals[si]) || k >= len(m.segs[si]) || math.IsNaN(m.vals[si][k]) {
							continue
						}
						seg := m.segs[si][k]
						bx, vx = m.y.At(seg.Lo), m.y.At(seg.Hi)
					} else {
						if k >= len(m.vals[si]) || math.IsNaN(m.vals[si][k]) {
							continue
						}
						vx = m.y.At(m.vals[si][k])
					}
					drawHBarRect(pl, chart.X(r, bx), chart.X(r, vx), y0, y1, r, col)
					continue
				}
				x0, x1 := barSlotX(r, m.band.Band(k), slots, slotIndex)
				yBase, yVal := m.base, float32(0)
				if m.stack.isStacked() {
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

	// Lines: area fills first so every stroke sits above every fill. Stacked
	// areas fill between their own bottom and top edge so bands do not cover
	// the series underneath.
	stacked := m.stack.isStacked()
	alpha := float32(chartAreaFillAlpha)
	if stacked {
		alpha = chartStackFillAlpha
	}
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
				var lo []float32
				if stacked {
					lo = m.loYs[si][:n]
				}
				pl.FillPath(chart.Area(r, m.xs[:n], lo, m.ys[si][:n], m.curves[si]), col.Alpha(alpha))
			} else {
				pl.StrokePath(chart.Line(r, m.xs[:n], m.ys[si][:n], m.curves[si]), m.widths[si], col)
			}
		}
	}
}

// barSlotY returns the top and bottom pixel edges of bar slot si in band for
// a horizontal bar chart, whose band fractions measure down from the top.
func barSlotY(band chart.Span, count, si int, r ui.Rect) (float32, float32) {
	sub := (band.Hi - band.Lo) / float32(count)
	lo := band.Lo + float32(si)*sub
	hi := lo + sub
	return r.Y + lo*r.H, r.Y + hi*r.H
}

func centersCopy(band chart.Band, n int) []float32 {
	out := make([]float32, n)
	for i := range out {
		out[i] = band.At(i)
	}
	return out
}

func drawHBarRect(pl *ui.Painter, xBase, xVal, top, bottom float32, box ui.Rect, col s.Color) {
	l := max(min(xBase, xVal), box.X)
	rr := min(max(xBase, xVal), box.X+box.W)
	gap := min(chartBarGap/2, (bottom-top)*0.2)
	t, b := top+gap, bottom-gap
	if rr-l < 0.5 || b-t <= 0 {
		return
	}
	radius := min(theme.RadiusSM, (rr-l)/2, (b-t)/2)
	radii := [4]float32{0, radius, radius, 0}
	if xVal < xBase {
		radii = [4]float32{radius, 0, 0, radius}
	}
	pl.FillRadii(ui.Rect{X: l, Y: t, W: rr - l, H: b - t}, radii, col)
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
// width to the crosshair's left side; horizontal bars pin it to the corner.
func buildChartTooltip(formatVal func(float64) string, m chartFrame, totalLabel string, selected *ui.Signal[int]) {
	card := ui.Column().PassThrough(true).Style(
		s.Padding(chartTooltipPadY, chartTooltipPadX), s.Gap(chartTooltipRowGap),
		s.Background(theme.SurfaceRaised), s.BorderColor(theme.BorderHairline),
		s.BorderWidth(1), s.Radius(theme.RadiusSM), s.MaxWidth(popoverMaxWidth),
		s.Position(s.Absolute), s.ZIndex(2), s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			f := selectedFraction(m, selected.Get())
			flip := f > chartTooltipFlipRatio
			if m.horiz {
				return s.Of(s.Top(chartTooltipTop), s.Right(chartTooltipOffset), s.TranslatePercent(0, 0))
			}
			if flip {
				return s.Of(s.Top(chartTooltipTop), s.Left(s.Percent(100*f)), s.TranslatePercent(-100, 0), s.MarginLeft(-chartTooltipOffset))
			}
			return s.Of(s.Top(chartTooltipTop), s.Left(s.Percent(100*f)), s.TranslatePercent(0, 0), s.MarginLeft(chartTooltipOffset))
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

		if totalLabel != "" && len(m.totals) == len(m.labels) {
			ui.Box().Style(s.Height(ruleHeight), s.Background(theme.BorderHairline))
			ui.Row().Style(
				s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(chartTooltipGroupGap),
			).Children(func() {
				ui.Text(totalLabel).Style(
					s.FontSize(theme.MetaSize), s.FixedLineHeight(theme.MetaLine), s.TextColor(theme.TextSecondary), s.SingleLine(true),
				)
				ui.Text(func() string {
					i := selected.Get()
					if i < 0 || i >= len(m.totals) {
						return ""
					}
					return formatVal(m.totals[i])
				}).Style(
					s.FontSize(theme.MetaSize), s.FixedLineHeight(theme.MetaLine),
					s.FontWeight(s.Weight(fontWeightMedium)), s.TextColor(theme.TextPrimary), s.SingleLine(true),
				)
			})
		}
	})
}

func selectedFraction(m chartFrame, i int) float32 {
	if i >= 0 && i < len(m.centers) {
		return m.centers[i]
	}
	return 0
}
