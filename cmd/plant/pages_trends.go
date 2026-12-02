package main

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
	"github.com/vleny/vleny-ui/ui/industrial"
)

type trendSpec struct {
	id       pointID
	label    string
	unit     string
	decimals int
	lo, hi   float64
	sp       pointID
	limits   *industrial.Limits
	color    func(*theme.Tokens) ui.Color
}

var trendSpecs = []trendSpec{
	{pTemp, "反应釜温度", "°C", 1, 0, 200, pTempSP,
		&industrial.Limits{Hi: 120}, func(tk *theme.Tokens) ui.Color { return tk.Primary }},
	{pPress, "反应釜压力", "MPa", 2, 0, 10, "",
		&industrial.Limits{Hi: 6.6, HiHi: 7.6}, func(tk *theme.Tokens) ui.Color { return tk.Warning }},
	{pLevel, "反应釜液位", "%", 0, 0, 100, "",
		&industrial.Limits{Hi: 80, HiHi: 92}, func(tk *theme.Tokens) ui.Color { return tk.Success }},
	{pFeed, "进料流量", "m³/h", 1, 0, 25, pFeedSP,
		&industrial.Limits{Hi: 18}, func(tk *theme.Tokens) ui.Color { return tk.Info }},
	{pOutlet, "出料流量", "m³/h", 1, 0, 25, "",
		nil, func(tk *theme.Tokens) ui.Color { return tk.TextSecondary }},
	{pProduct, "成品罐液位", "%", 0, 0, 100, "",
		&industrial.Limits{Hi: 90}, func(tk *theme.Tokens) ui.Color { return tk.TextTertiary }},
}

var trendWindows = []struct {
	label string
	dur   time.Duration
}{
	{"1 分钟", time.Minute},
	{"5 分钟", 5 * time.Minute},
	{"15 分钟", 15 * time.Minute},
}

func trendSpecOf(id pointID) trendSpec {
	for _, s := range trendSpecs {
		if s.id == id {
			return s
		}
	}
	return trendSpecs[0]
}

func drawTrendsPage(g *app, c *ui.Context) {
	tk := theme.Of(c)
	spec := trendSpecOf(g.trendPoint)

	demoui.Section(c, "采样趋势", "每秒一个采样，窗口最长十五分钟；坏值处断开，不下探成假曲线。", func() {
		ui.Column(c).Gap(14).Children(func() {
			ui.Row(c).FillWidth().Wrap().Gap(14).AlignItems(ui.Center).Children(func() {
				for _, s := range trendSpecs {
					vui.Chip(c, s.label, vui.ChipProps{
						Selected: g.trendPoint == s.id,
						DotColor: s.color(tk),
						OnClick:  func() { g.trendPoint = s.id },
					})
				}
			})
			ui.Row(c).FillWidth().Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
				win := g.trendWindow
				labels := make([]string, len(trendWindows))
				for i, w := range trendWindows {
					labels[i] = w.label
				}
				vui.Segmented(c, &win, labels)
				if win != g.trendWindow {
					g.trendWindow = win
				}
				demoui.InlineLabel(c, fmt.Sprintf("单位 %s · 纵轴自动量程（工程量程 %g – %g）",
					spec.unit, spec.lo, spec.hi))
			})
			trendCard(g, c, spec)
			trendStats(g, c, spec)
		})
	})

	demoui.Section(c, "读图说明", "趋势是应用的视图，不是 bind 契约的一部分。", func() {
		ui.Column(c).MaxWidth(720).Gap(6).Children(func() {
			demoui.NoteList(c,
				"采样由适配器每秒写入应用自己的环形缓冲；bind.Source 只承诺最新快照。",
				"质量不是良好时不再连线，红点标出坏值采样，黄点标出不确定值。",
				"设定值叠加在同一张图上，用于观察回路是否收敛，不参与质量判断。",
				"图表由 MyGo 的 ui/chart 绘制，配色与刻度文字来自本库令牌。",
			)
		})
	})
}

// trendCard draws the selected point's history. The chart is built from
// copies of the samples, so the scan loop can keep writing while it paints.
func trendCard(g *app, c *ui.Context, spec trendSpec) {
	tk := theme.Of(c)
	win := trendWindows[g.trendWindow]
	now := time.Now()
	from := now.Add(-win.dur)
	samples := g.m.Samples(spec.id, from)
	var spSamples []sample
	if spec.sp != "" {
		spSamples = g.m.Samples(spec.sp, from)
	}

	x := chart.NewTime(from, now)
	if win.dur <= time.Minute {
		x.Format = func(t time.Time) string { return t.Format(":05") }
	} else {
		x.Format = func(t time.Time) string { return t.Format("15:04") }
	}
	lo, hi := trendRange(samples, spSamples, spec)
	y := chart.NewLinear(lo, hi).Nice(4)
	yTicks := y.Ticks(5)
	xTicks := x.Ticks(5)
	limitHi := spec.limits != nil && spec.limits.Hi > y.Lo && spec.limits.Hi < y.Hi
	limitHiHi := spec.limits != nil && spec.limits.HiHi > spec.limits.Hi &&
		spec.limits.HiHi > y.Lo && spec.limits.HiHi < y.Hi

	xs := make([]float32, len(samples))
	ys := make([]float32, len(samples))
	for i, s := range samples {
		xs[i] = x.At(s.at)
		if s.q == bind.Bad {
			ys[i] = float32(math.NaN())
		} else {
			ys[i] = y.At(s.v)
		}
	}
	var spX, spY []float32
	if len(spSamples) > 0 {
		spX = make([]float32, len(spSamples))
		spY = make([]float32, len(spSamples))
		for i, s := range spSamples {
			spX[i] = x.At(s.at)
			spY[i] = y.At(s.v)
		}
	}

	color := spec.color(tk)
	lineColor := color
	if len(samples) == 0 {
		lineColor = tk.TextTertiary
	}

	ui.Column(c).FillWidth().Padding(16).Radius(tk.RadiusLG).
		Background(tk.SurfaceRaised).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, spec.label).FontSize(vui.BodySize).
				FixedLineHeight(vui.BodyLine).FontWeight(vui.FontWeightSemibold).
				TextColor(tk.TextPrimary)
			ui.Box(c).Grow(1)
			ui.Text(c, fmt.Sprintf("%.4g–%.4g %s · %s", y.Lo, y.Hi, spec.unit, win.label)).
				FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
				TextColor(tk.TextTertiary)
		})
		ui.Box(c).Height(10)
		chart.Plot(c, chart.Axes{
			Left:   yTicks,
			Bottom: xTicks,
			Label: func(_ chart.Side, t chart.Tick) {
				ui.Text(c, t.Label).NoWrap().FontSize(vui.MetaSize).
					TextColor(tk.TextTertiary)
			},
		}, func(area ui.Element) {
			area.Background(tk.Canvas).Radius(tk.RadiusSM)
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				for _, t := range yTicks {
					y := chart.Y(r, t.At)
					p.Line(r.X, y, r.X+r.W, y, 1, tk.BorderHairline)
				}
				for _, t := range xTicks {
					x := chart.X(r, t.At)
					p.Line(x, r.Y, x, r.Y+r.H, 1, tk.BorderHairline.Alpha(0.6))
				}
				if limitHi {
					ly := chart.Y(r, y.At(spec.limits.Hi))
					p.Line(r.X, ly, r.X+r.W, ly, 1, tk.Warning.Alpha(0.7))
				}
				if limitHiHi {
					ly := chart.Y(r, y.At(spec.limits.HiHi))
					p.Line(r.X, ly, r.X+r.W, ly, 1, tk.Error.Alpha(0.8))
				}
				if len(spX) > 1 {
					p.StrokePath(chart.Line(r, spX, spY, chart.CurveLinear), 1.5,
						tk.TextSecondary.Alpha(0.9))
				}
				if len(samples) > 1 {
					p.FillPath(chart.Area(r, xs, nil, ys, chart.CurveLinear),
						lineColor.Alpha(0.08))
					p.StrokePath(chart.Line(r, xs, ys, chart.CurveLinear), 2, lineColor)
				}
				for i, s := range samples {
					if s.q == bind.Good {
						continue
					}
					dot := tk.Warning
					if s.q == bind.Bad {
						dot = tk.Error
					}
					px := chart.X(r, xs[i])
					py := chart.Y(r, y.At(s.v))
					p.Fill(ui.Rect{X: px - 2, Y: py - 2, W: 4, H: 4}, dot, 2)
				}
				if n := len(samples); n > 0 {
					px := chart.X(r, xs[n-1])
					py := chart.Y(r, ys[n-1])
					if !math.IsNaN(float64(ys[n-1])) {
						p.Fill(ui.Rect{X: px - 3, Y: py - 3, W: 6, H: 6}, lineColor, 3)
					}
				}
			})
		}).Height(280).Gap(8).Label(spec.label + "趋势")
		ui.Box(c).Height(4)
		ui.Row(c).FillWidth().Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Width(18).Height(2).Background(color)
				demoui.InlineLabel(c, "测量值")
			})
			if spec.sp != "" {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Width(18).Height(1).Background(tk.TextTertiary)
					demoui.InlineLabel(c, "设定值 "+string(spec.sp))
				})
			}
			if limitHi {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Width(18).Height(1).Background(tk.Warning)
					demoui.InlineLabel(c, fmt.Sprintf("报警限 %g %s", spec.limits.Hi, spec.unit))
				})
			}
		})
	})
}

func trendStats(g *app, c *ui.Context, spec trendSpec) {
	tk := theme.Of(c)
	win := trendWindows[g.trendWindow]
	samples := g.m.Samples(spec.id, time.Now().Add(-win.dur))
	minV, maxV, sum := math.Inf(1), math.Inf(-1), 0.0
	good, bad, uncertain := 0, 0, 0
	for _, s := range samples {
		switch s.q {
		case bind.Bad:
			bad++
			continue
		case bind.Uncertain:
			uncertain++
		}
		good++
		minV = math.Min(minV, s.v)
		maxV = math.Max(maxV, s.v)
		sum += s.v
	}
	avg := 0.0
	if good > 0 {
		avg = sum / float64(good)
	}
	now := g.m.Reading(spec.id)
	stat := func(label, value string, color ui.Color) {
		ui.Column(c).Gap(2).MinWidth(96).Children(func() {
			demoui.InlineLabel(c, label)
			ui.Text(c, value).FontSize(vui.TitleSize).FixedLineHeight(vui.TitleLine).
				FontWeight(vui.FontWeightSemibold).TextColor(color).SingleLine()
		})
	}
	ui.Row(c).FillWidth().Wrap().Gap(30).AlignItems(ui.Start).Children(func() {
		stat("当前", fmt.Sprintf("%.*f %s", spec.decimals, now.Value, spec.unit),
			qualityInk(tk, now.Quality))
		stat("最小", numberOrDash(minV, spec.decimals, spec.unit), tk.TextSecondary)
		stat("最大", numberOrDash(maxV, spec.decimals, spec.unit), tk.TextSecondary)
		stat("平均", numberOrDash(avg, spec.decimals, spec.unit), tk.TextSecondary)
		stat("采样", fmt.Sprint(len(samples)), tk.TextSecondary)
	})
	if bad > 0 || uncertain > 0 {
		ui.Box(c).Height(6)
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			if bad > 0 {
				vui.Badge(c, fmt.Sprintf("%d 个坏值", bad), vui.BadgeProps{Tone: vui.ToneError})
			}
			if uncertain > 0 {
				vui.Badge(c, fmt.Sprintf("%d 个不确定", uncertain), vui.BadgeProps{Tone: vui.ToneWarning})
			}
			demoui.InlineLabel(c, "坏值采样不参与统计，也不连线。")
		})
	}
}

// trendRange picks the vertical domain: the data and its setpoint, a minimum
// span so a steady signal still reads against a scale, and padding for the
// line. The engineering range is only an outer limit.
func trendRange(samples, sp []sample, spec trendSpec) (float64, float64) {
	lo, hi := math.Inf(1), math.Inf(-1)
	take := func(v float64, q bind.Quality) {
		if q == bind.Bad || math.IsNaN(v) || math.IsInf(v, 0) {
			return
		}
		lo = min(lo, v)
		hi = max(hi, v)
	}
	for _, s := range samples {
		take(s.v, s.q)
	}
	for _, s := range sp {
		take(s.v, s.q)
	}
	if math.IsInf(lo, 1) {
		lo, hi = spec.lo, spec.hi
	}
	span := hi - lo
	minSpan := (spec.hi - spec.lo) * 0.04
	if span < minSpan {
		pad := (minSpan - span) / 2
		lo, hi = lo-pad, hi+pad
		span = minSpan
	}
	pad := span * 0.15
	lo = max(spec.lo, lo-pad)
	hi = min(spec.hi, hi+pad)
	if hi <= lo {
		return spec.lo, spec.hi
	}
	return lo, hi
}

func numberOrDash(v float64, decimals int, unit string) string {
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return "—"
	}
	return fmt.Sprintf("%.*f %s", decimals, v, unit)
}
