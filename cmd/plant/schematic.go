package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
	"github.com/vleny/vleny-ui/ui/industrial"
)

// schematicValues is one frame of live values for the flow picture. Drawing
// reads these values, never a tag or a device, while the painter runs.
type schematicValues struct {
	feed, temp, press, level, outlet, product bind.Reading[float64]
	pump, agitator                            bind.Reading[bool]
}

func schematicOf(m *model) schematicValues {
	return schematicValues{
		feed:     m.Reading(pFeed),
		temp:     m.Reading(pTemp),
		press:    m.Reading(pPress),
		level:    m.Reading(pLevel),
		outlet:   m.Reading(pOutlet),
		product:  m.Reading(pProduct),
		pump:     m.BoolReading(pOutlet),
		agitator: m.BoolReading(pRPM),
	}
}

// processSchematic draws the unit as a miniature P&ID: feed, reactor, outlet
// pump and product tank, with the live readings on the equipment. It is an
// illustration of how the values relate, so it takes a fixed 220 DIP height
// and scales each part by the available width.
func processSchematic(c *ui.Context, m *model) ui.Element {
	v := schematicOf(m)
	box := ui.Box(c).FillWidth().Height(220).Role(ui.RoleImage).
		Label(fmt.Sprintf("工艺流程：进料 %.1f 立方米每小时，反应釜液位 %.0f%%，出料泵%s，成品罐液位 %.0f%%。",
			v.feed.Value, v.level.Value, runText(v.pump.Value), v.product.Value))
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		drawSchematic(p, r, theme.Of(c), v)
	})
	return box
}

func drawSchematic(p *ui.Painter, r ui.Rect, tk *theme.Tokens, v schematicValues) {
	if r.W < 120 || r.H < 80 {
		return
	}
	p.Fill(r, tk.SurfaceRaised, tk.RadiusLG)

	pad := max(14, r.W*0.018)
	x0 := r.X + pad
	x1 := r.X + r.W - pad
	midY := r.Y + r.H*0.46

	// Geometry: reactor on the left, pump in the middle, product tank right.
	rw := min(r.W*0.24, 190)
	rh := min(r.H*0.56, 118)
	rx := x0 + (x1-x0)*0.22
	ry := midY - rh*0.36

	pw := max(28, min(r.W*0.055, 52))
	pcx := x0 + (x1-x0)*0.58
	pcy := midY

	tw := min(r.W*0.17, 128)
	th := min(r.H*0.48, 100)
	tx := x1 - tw - (x1-x0)*0.04
	ty := midY - th*0.30

	pipeOff := v.pump.Value
	pipeColor := tk.Border
	if pipeOff {
		pipeColor = theme.Mix(tk.Primary, tk.SurfaceRaised, 0.35)
	}

	// Feed pipe.
	feedY := midY - rh*0.20
	drawFlow(p, x0, rx-4, feedY, pipeColor, 2)
	drawNote(p, fmt.Sprintf("进料 %.1f m³/h", v.feed.Value),
		x0, feedY-26, 190, tk.TextSecondary)

	// Reactor to pump, pump to tank.
	drawFlow(p, rx+rw, pcx-pw/2-4, pcy+rh*0.18, pipeColor, 2)
	drawFlow(p, pcx+pw/2+4, tx-4, pcy+rh*0.18, pipeColor, 2)

	// Reactor shell.
	drawVessel(p, tk, ui.Rect{X: rx, Y: ry, W: rw, H: rh}, v.level,
		reactorLimit, true)
	drawCenteredText(p, rx+rw/2, ry+rh*0.20, ui.Span{
		Text: "R-101", Size: vui.ControlTextSize, Weight: vui.FontWeightSemibold,
		Color: qualityInk(tk, v.temp.Quality),
	})
	drawCenteredText(p, rx+rw/2, ry+rh*0.42, ui.Span{
		Text: fmt.Sprintf("%.1f °C", v.temp.Value), Size: vui.TitleSize,
		Weight: vui.FontWeightSemibold, Color: qualityInk(tk, v.temp.Quality),
	})
	drawCenteredText(p, rx+rw/2, ry+rh*0.60, ui.Span{
		Text: fmt.Sprintf("%.2f MPa", v.press.Value), Size: vui.MetaSize,
		Color: qualityInk(tk, v.press.Quality),
	})
	drawQualityDot(p, ui.Rect{X: rx, Y: ry, W: rw, H: rh}, v.press.Quality, tk)
	drawNote(p, "反应釜", rx, ry+rh+8, rw, tk.TextTertiary)

	// Outlet pump.
	pumpInk := tk.TextTertiary
	ring := tk.Border
	if v.pump.Value {
		pumpInk = tk.Primary
		ring = tk.Primary
	}
	if v.pump.Quality != bind.Good {
		ring = qualityColor(tk, v.pump.Quality)
	}
	p.Fill(ui.Rect{X: pcx - pw/2, Y: pcy - pw/2 + rh*0.18, W: pw, H: pw}, tk.SurfaceRaised, pw/2)
	p.Stroke(ui.Rect{X: pcx - pw/2, Y: pcy - pw/2 + rh*0.18, W: pw, H: pw}, ring, pw/2, 2)
	if v.pump.Value {
		tip := pw * 0.20
		cy := pcy + rh*0.18
		p.Fill(ui.Rect{X: pcx - tip/2, Y: cy - tip/2, W: tip, H: tip}, pumpInk, tip/2)
	}
	drawNote(p, "P-102 出料泵", pcx-70, pcy+rh*0.18+pw/2+8, 140, tk.TextTertiary)

	// Product tank.
	drawVessel(p, tk, ui.Rect{X: tx, Y: ty, W: tw, H: th}, v.product,
		productLimit, false)
	drawCenteredText(p, tx+tw/2, ty+th*0.40, ui.Span{
		Text: fmt.Sprintf("%.0f%%", v.product.Value), Size: vui.TitleSize,
		Weight: vui.FontWeightSemibold, Color: qualityInk(tk, v.product.Quality),
	})
	drawQualityDot(p, ui.Rect{X: tx, Y: ty, W: tw, H: th}, v.product.Quality, tk)
	drawNote(p, "T-103 成品罐", tx, ty+th+8, tw, tk.TextTertiary)

	// Outlet arrow past the tank.
	drawFlow(p, tx+tw+4, x1, ty+th*0.65, pipeColor, 2)

	// Agitator marker inside the reactor.
	if v.agitator.Value {
		ax := rx + rw/2
		ay := ry + rh*0.73
		p.Line(ax, ry+rh*0.30, ax, ay-5, 2, tk.TextTertiary)
		strokeSegment(p, ax-7, ay-9, ax+7, ay-1, 2, tk.TextTertiary)
	}
}

// vesselLimit and productLimit color the fills of the two vessels.
var (
	reactorLimit = &industrial.Limits{Hi: 80, HiHi: 92}
	productLimit = &industrial.Limits{Hi: 90}
)

// drawVessel paints a tank shell and its fill. Reactor labels sit inside, so
// its shell is drawn with a quiet fill; the product tank reads as a container.
func drawVessel(p *ui.Painter, tk *theme.Tokens, rect ui.Rect, level bind.Reading[float64],
	limits *industrial.Limits, reactor bool) {
	if rect.W <= 0 || rect.H <= 0 {
		return
	}
	radius := min(rect.W, rect.H) * 0.14
	p.Fill(rect, tk.Canvas, radius)
	edge := tk.Border
	if level.Quality == bind.Bad {
		edge = tk.Error
	} else if level.Quality == bind.Uncertain {
		edge = tk.Warning
	}
	p.Stroke(rect, edge, radius, 1)

	frac := float32(level.Value / 100)
	frac = max(0, min(frac, 1))
	if frac > 0 {
		inset := max(2, min(rect.W, rect.H)*0.04)
		inner := ui.Rect{X: rect.X + inset, Y: rect.Y + inset,
			W: rect.W - 2*inset, H: rect.H - 2*inset}
		fill := scaleColor(tk, limits, level.Value)
		if level.Quality == bind.Uncertain {
			fill = theme.Mix(fill, tk.Canvas, 0.35)
		} else if level.Quality == bind.Bad {
			fill = theme.Mix(fill, tk.Canvas, 0.7)
		}
		p.Clip(inner, max(0, radius-inset), func() {
			h := inner.H * frac
			p.Fill(ui.Rect{X: inner.X, Y: inner.Y + inner.H - h, W: inner.W, H: h},
				fill.Alpha(0.32), 0)
		})
	}
	if reactor {
		// A stirrer shaft: the vessel reads as a reactor, not a silo.
		p.Line(rect.X+rect.W/2, rect.Y+rect.H*0.04, rect.X+rect.W/2,
			rect.Y+rect.H*0.96, 1, tk.BorderHairline)
	}
}

// scaleColor is the fill color for a level against its warning bands.
func scaleColor(tk *theme.Tokens, limits *industrial.Limits, v float64) ui.Color {
	if limits == nil {
		return tk.Primary
	}
	switch {
	case limits.HiHi > limits.Hi && v >= limits.HiHi:
		return tk.Error
	case limits.Hi > 0 && v >= limits.Hi:
		return tk.Warning
	}
	return tk.Primary
}

// drawFlow paints a pipe with two chevrons pointing right.
func drawFlow(p *ui.Painter, x0, x1, y float32, color ui.Color, width float32) {
	if x1 <= x0 {
		return
	}
	p.Line(x0, y, x1, y, width, color)
	mid := (x0 + x1) / 2
	for _, x := range []float32{mid - 6, mid + 4} {
		if x+5 > x1 || x-5 < x0 {
			continue
		}
		strokeSegment(p, x-5, y-4, x, y, width, color)
		strokeSegment(p, x, y, x-5, y+4, width, color)
	}
}

// strokeSegment draws one round-capped line between two points. Painter.Line
// only draws axis-aligned lines, so chevrons and slanted parts need a
// polyline.
func strokeSegment(p *ui.Painter, x0, y0, x1, y1, width float32, color ui.Color) {
	p.StrokePolyline([][2]float32{{x0, y0}, {x1, y1}}, width, color)
}

// drawNote draws a left-aligned caption at x, clipped to width.
func drawNote(p *ui.Painter, text string, x, y, width float32, color ui.Color) {
	if width <= 0 {
		return
	}
	p.RichText(x, y, width, ui.Span{Text: text, Size: vui.MetaSize, Color: color})
}

// drawCenteredText centers one span on cx.
func drawCenteredText(p *ui.Painter, cx, y float32, span ui.Span) {
	if span.Text == "" {
		return
	}
	w, _ := p.MeasureText(0, span)
	p.RichText(cx-w/2, y, 0, span)
}

// drawQualityDot marks a bad or uncertain reading in a vessel's corner.
func drawQualityDot(p *ui.Painter, r ui.Rect, q bind.Quality, tk *theme.Tokens) {
	if q == bind.Good {
		return
	}
	d := float32(6)
	p.Fill(ui.Rect{X: r.X + r.W - d - 4, Y: r.Y + 4, W: d, H: d},
		qualityColor(tk, q), d/2)
}

// qualityInk is the text color for a reading: bad values stay visible but
// plainly quieter than good ones.
func qualityInk(tk *theme.Tokens, q bind.Quality) ui.Color {
	switch q {
	case bind.Bad:
		return tk.TextDisabled
	case bind.Uncertain:
		return tk.TextSecondary
	}
	return tk.TextPrimary
}

func runText(on bool) string {
	if on {
		return "运行"
	}
	return "停止"
}
