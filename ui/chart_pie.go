package vlenyui

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"

	"github.com/vleny/vleny-ui/theme"
)

// PieSlice is one sector of a PieChart. Values at or below zero, and NaN,
// take no share of the ring and still appear in the legend at 0%.
type PieSlice struct {
	// Name labels the slice in the legend and in the ring's center readout.
	// Empty omits a name rather than substituting one.
	Name string
	// Value is the slice's magnitude; shares come from positive values.
	Value float64
	// Color paints the sector and its legend swatch; the zero color takes
	// theme.ChartSeries for the slice's position.
	Color s.Color
}

// PieChartProps configures PieChart. The zero value draws a 180 DIP pie with
// a legend on the right, percentage labels and a hover card.
type PieChartProps struct {
	// Slices are drawn clockwise from twelve o'clock in the order given.
	Slices []PieSlice
	// Size is the square edge of the circle in DIPs; zero or negative uses
	// the default diameter.
	Size float32
	// Donut cuts a hole in the middle, where the ring shows the total or the
	// selected slice's value and name instead of a floating card.
	Donut bool
	// Thickness is a donut's ring thickness as a fraction of the outer
	// radius, from 0.1 to 0.9; zero or out-of-range uses 0.3. Ignored unless
	// Donut is set.
	Thickness float32
	// HideLegend draws the circle alone, for cards that supply their own
	// legend.
	HideLegend bool
	// FormatValue formats a slice's value in the center readout and on a
	// pie's hover card. Nil uses the shortest decimal form.
	FormatValue func(v float64) string
	// FormatShare formats a slice's share (0 to 1) in the legend and on a
	// pie's hover card. Nil formats one decimal place as a percentage.
	FormatShare func(share float64) string
	// CenterTitle labels the ring's center while nothing is selected (for
	// example the caller's word for "total"). Empty leaves only the total
	// value. Only Donut rings draw center text.
	CenterTitle string
	// Label names the chart for assistive technology while no slice is chosen.
	Label string
	// Describe returns the assistive-technology description of slice i when
	// keyboard movement chooses it.
	Describe func(i int) string
}

type pieGeometry struct {
	slices    []chart.Slice
	values    []float64
	names     []string
	colors    []s.Color
	shares    []float64
	sum       float64
	hasValues bool
	size      float32
	innerR    float32
	outerR    float32
}

// PieChart draws a pie or a donut beside an optional legend with the kit's
// categorical palette. Hovering the circle or a legend row highlights a
// sector and shows its details; clicking a sector or legend row pins it
// until clicked again or Escape. Tab focuses the circle, where arrow keys
// step through slices, Home and End jump to the ends, Enter or Space pins
// the selected slice, and Escape clears. Labels, formatting and descriptions
// come from the caller; slices past 8 reuse theme.ChartSeries in order.
func PieChart(p PieChartProps) ui.Element {
	g := makePieGeometry(p)
	formatValue := p.FormatValue
	if formatValue == nil {
		formatValue = func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	}
	formatShare := p.FormatShare
	if formatShare == nil {
		formatShare = func(share float64) string { return strconv.FormatFloat(share*100, 'f', 1, 64) + "%" }
	}

	hover := ui.NewSignal(-1)
	pinned := ui.NewSignal(-1)
	// Effective index with and without tracking: Draw peeks and repaints from
	// an Effect; text and style bindings subscribe directly.
	effectivePeek := func() int {
		if h := hover.Peek(); h >= 0 {
			return h
		}
		return pinned.Peek()
	}
	effectiveGet := func() int {
		if h := hover.Get(); h >= 0 {
			return h
		}
		return pinned.Get()
	}
	togglePin := func(i int) {
		if i < 0 || i >= len(g.slices) {
			return
		}
		if pinned.Peek() == i {
			pinned.Set(-1)
		} else {
			pinned.Set(i)
		}
	}

	return ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Wrap(true), s.Gap(chartPieLegendGap)).Children(func() {
		ui.Box().Style(s.Position(s.Relative), s.Width(g.size), s.Height(g.size), s.NoShrink(true)).Children(func() {
			ring := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(g.size/2)).Focusable()
			if g.hasValues {
				ring.OnPointerMove(func(x, y float32) {
					cx, cy := g.size/2, g.size/2
					if i, ok := chart.SliceAt(g.slices, x-cx, y-cy, g.innerR, g.outerR+chartPieGrow); ok {
						hover.Set(i)
					} else {
						hover.Set(-1)
					}
				})
				ring.OnHover(func(in bool) {
					if !in {
						hover.Set(-1)
					}
				})
			}
			ring.OnKey(func(k ui.KeyEvent) bool {
				if k.Mods != 0 || len(g.slices) == 0 {
					return false
				}
				i := effectivePeek()
				n := len(g.slices)
				switch k.Key {
				case ui.KeyRight, ui.KeyDown:
					hover.Set(-1)
					if i < 0 {
						pinned.Set(0)
					} else {
						pinned.Set((i + 1) % n)
					}
				case ui.KeyLeft, ui.KeyUp:
					hover.Set(-1)
					if i < 0 {
						pinned.Set(n - 1)
					} else {
						pinned.Set((i - 1 + n) % n)
					}
				case ui.KeyHome:
					hover.Set(-1)
					pinned.Set(0)
				case ui.KeyEnd:
					hover.Set(-1)
					pinned.Set(n - 1)
				case ui.KeyEscape:
					if i < 0 {
						return false
					}
					hover.Set(-1)
					pinned.Set(-1)
					return true
				case ui.KeyEnter, ui.KeySpace:
					hover.Set(-1)
					if i < 0 {
						pinned.Set(0)
					} else {
						togglePin(i)
					}
					if j := pinned.Peek(); j >= 0 && p.Describe != nil {
						ui.Current().Announce(p.Describe(j))
					}
					return true
				default:
					return false
				}
				if p.Describe != nil {
					ui.Current().Announce(p.Describe(pinned.Peek()))
				}
				return true
			})
			ring.Label(func() string {
				i := effectiveGet()
				if i < 0 || i >= len(g.names) {
					return p.Label
				}
				if p.Describe != nil {
					return p.Describe(i)
				}
				return g.names[i]
			})
			ring.OnClick(func() {
				if h := hover.Peek(); h >= 0 {
					togglePin(h)
				}
			})
			ring.Draw(func(pl *ui.Painter, r ui.Rect) {
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				sel := effectivePeek()
				resolve := func(c s.Color) s.Color { return pl.Theme().Resolve(c) }
				if !g.hasValues {
					// An empty ring track keeps a donut's footprint readable
					// without implying a share that does not exist.
					track := chart.Sector(cx, cy, g.innerR, g.outerR, chart.Slice{Start: 0, End: 2*math.Pi - 1e-4})
					pl.FillPath(track, resolve(theme.FillSubtle))
					return
				}
				// Selected sector draws last and slightly proud of its neighbors,
				// like a donut emphasis in Fluent, while others keep full color.
				for pass := range 2 {
					for i, sl := range g.slices {
						if (pass == 0 && i == sel) || (pass == 1 && i != sel) {
							continue
						}
						outer := g.outerR
						if pass == 1 {
							outer += chartPieGrow
						}
						inner := g.innerR
						pl.FillPath(chart.Sector(cx, cy, inner, outer, sl), resolve(g.colors[i]))
					}
				}
			})
			ui.Effect(func() {
				hover.Get()
				pinned.Get()
				ring.Repaint()
			})

			if p.Donut {
				buildPieCenter(g, formatValue, effectiveGet, p.CenterTitle)
			} else if g.hasValues {
				ui.Show(func() bool {
					i := effectiveGet()
					return i >= 0 && i < len(g.values) && g.values[i] > 0
				}, func() {
					buildPieTooltip(g, formatValue, formatShare, effectiveGet)
				})
			}
		})

		if !p.HideLegend {
			ui.Column().Style(s.Gap(chartPieLegendRowGap), s.MinWidth(0)).Children(func() {
				for i := range g.slices {
					g := g
					i := i
					name := g.names[i]
					row := ui.ButtonBase().Style(
						s.Height(chartPieLegendRowHeight), s.Padding(0, chartPieLegendRowPadX),
						s.Radius(theme.RadiusSM), s.Align(s.Center), s.Justify(s.SpaceBetween),
						s.Gap(chartPieLegendGap/2), s.MinWidth(0), s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							if effectiveGet() == i {
								return s.Background(theme.Fill)
							}
							return s.Background(s.Transparent)
						}),
					).Checked(func() bool { return effectiveGet() == i })
					row.OnHover(func(in bool) {
						if in {
							hover.Set(i)
						} else if hover.Peek() == i {
							hover.Set(-1)
						}
					})
					row.OnClick(func() { togglePin(i) })
					row.Label(func() string {
						if name != "" {
							return name
						}
						return formatShare(g.shares[i])
					})
					row.Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(chartPieLegendInnerGap), s.MinWidth(0)).Children(func() {
							ui.Box().Style(
								s.Width(chartSwatchSize), s.Height(chartSwatchSize),
								s.Radius(theme.RadiusXS), s.Background(g.colors[i]), s.NoShrink(true),
							)
							if name != "" {
								ui.Text(name).Style(
									s.FontSize(theme.MetaSize), s.FixedLineHeight(theme.MetaLine),
									s.TextColor(theme.TextSecondary), s.NoWrap(true),
								)
							}
						})
						ui.Text(formatShare(g.shares[i])).Style(
							s.FontSize(theme.MetaSize), s.FixedLineHeight(theme.MetaLine),
							s.FontWeight(s.Weight(fontWeightMedium)), s.TextColor(theme.TextPrimary), s.NoWrap(true),
						)
					})
				}
			})
		}
	})
}

func buildPieCenter(g pieGeometry, formatValue func(float64) string, active func() int, centerTitle string) {
	ui.Column().PassThrough(true).Style(
		s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(0), s.Right(0),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(chartPieCenterGap), s.Padding(0, g.innerR*0.16),
	).Children(func() {
		ui.Text(func() string {
			i := active()
			if i >= 0 && i < len(g.values) {
				return formatValue(g.values[i])
			}
			return formatValue(g.sum)
		}).Style(
			s.FontSize(theme.TitleSize), s.FixedLineHeight(theme.TitleLine),
			s.FontWeight(s.Weight(FontWeightSemibold)), s.TextColor(theme.TextPrimary), s.SingleLine(true),
		)
		ui.Text(func() string {
			i := active()
			if i >= 0 && i < len(g.names) {
				return g.names[i]
			}
			return centerTitle
		}).Style(
			s.FontSize(theme.MetaSize), s.FixedLineHeight(theme.MetaLine),
			s.TextColor(theme.TextSecondary), s.SingleLine(true),
		)
	})
}

func buildPieTooltip(g pieGeometry, formatValue, formatShare func(float64) string, active func() int) {
	card := ui.Column().PassThrough(true).Style(
		s.Padding(chartTooltipPadY, chartTooltipPadX), s.Gap(chartTooltipRowGap),
		s.Background(theme.SurfaceRaised), s.BorderColor(theme.BorderHairline),
		s.BorderWidth(1), s.Radius(theme.RadiusSM), s.MaxWidth(popoverMaxWidth),
		s.Position(s.Absolute), s.ZIndex(2), s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			i := active()
			xFrac, yFrac := float32(0.5), float32(0.5)
			if i >= 0 && i < len(g.slices) {
				midR := (g.innerR + g.outerR) / 2
				px, py := chart.Polar(g.size/2, g.size/2, midR, g.slices[i].Mid())
				xFrac, yFrac = px/g.size, py/g.size
			}
			if xFrac >= chartTooltipFlipRatio {
				return s.Of(s.Top(s.Percent(100*yFrac)), s.Left(s.Percent(100*xFrac)), s.TranslatePercent(-100, -50), s.MarginLeft(-chartTooltipOffset))
			}
			return s.Of(s.Top(s.Percent(100*yFrac)), s.Left(s.Percent(100*xFrac)), s.TranslatePercent(0, -50), s.MarginLeft(chartTooltipOffset))
		}),
	)
	theme.Elevate(card, theme.ElevationTooltip)
	card.Children(func() {
		ui.Text(func() string {
			i := active()
			if i >= 0 && i < len(g.names) {
				return g.names[i]
			}
			return ""
		}).Style(
			s.FontSize(theme.MetaSize), s.FixedLineHeight(theme.MetaLine),
			s.FontWeight(s.Weight(FontWeightSemibold)), s.TextColor(theme.TextPrimary), s.SingleLine(true),
		)
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(chartTooltipGroupGap)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(chartTooltipRowGap)).Children(func() {
				ui.Box().Style(
					s.Width(chartSwatchSize), s.Height(chartSwatchSize), s.Radius(theme.RadiusXS), s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						c := theme.ChartSeries(0)
						if i := active(); i >= 0 && i < len(g.colors) {
							c = g.colors[i]
						}
						return s.Background(c)
					}),
				)
				ui.Text(func() string {
					if i := active(); i >= 0 && i < len(g.values) {
						return formatValue(g.values[i])
					}
					return ""
				}).Style(
					s.FontSize(theme.MetaSize), s.FixedLineHeight(theme.MetaLine),
					s.FontWeight(s.Weight(fontWeightMedium)), s.TextColor(theme.TextPrimary), s.SingleLine(true),
				)
			})
			ui.Text(func() string {
				if i := active(); i >= 0 && i < len(g.shares) {
					return formatShare(g.shares[i])
				}
				return ""
			}).Style(
				s.FontSize(theme.MetaSize), s.FixedLineHeight(theme.MetaLine),
				s.TextColor(theme.TextSecondary), s.SingleLine(true),
			)
		})
	})
}

func makePieGeometry(p PieChartProps) pieGeometry {
	size := p.Size
	if size <= 0 {
		size = chartPieDefaultSize
	}
	vals := make([]float64, len(p.Slices))
	names := make([]string, len(p.Slices))
	colors := make([]s.Color, len(p.Slices))
	for i, s := range p.Slices {
		names[i] = s.Name
		colors[i] = chartSeriesColor(s.Color, i)
		if s.Value > 0 && !math.IsNaN(s.Value) && !math.IsInf(s.Value, 0) {
			vals[i] = s.Value
		}
	}
	slices := chart.Pie(vals, chartPiePadAngle)
	shares := make([]float64, len(vals))
	sum := 0.0
	for _, v := range vals {
		sum += v
	}
	for i, v := range vals {
		if sum > 0 {
			shares[i] = v / sum
		}
	}
	outerR := size/2 - chartPieGrow - chartPieEdgeMargin
	innerR := float32(0)
	if p.Donut {
		thickness := p.Thickness
		if thickness < 0.1 || thickness > 0.9 {
			thickness = chartPieDefaultThickness
		}
		innerR = outerR * (1 - thickness)
	}
	return pieGeometry{
		slices: slices, values: vals, names: names, colors: colors, shares: shares,
		sum: sum, hasValues: sum > 0, size: size, innerR: innerR, outerR: outerR,
	}
}
