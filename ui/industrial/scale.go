package industrial

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
)

// TankProps is a vertical tank's reading, range and copy. The zero value draws
// an empty 0..100 tank; Source wins over Value when set.
type TankProps struct {
	Value  float64
	Source bind.Source[float64]
	Min    float64
	Max    float64
	Unit   string
	Title  string
	Label  string
	Limits *Limits
	Format func(float64) string
	Width  float32
	Height float32
}

// Tank draws a vertical vessel filled from the bottom. The fill color follows
// Limits: Primary in the normal band, Warning in a warning band, Error past a
// critical threshold. A Bad or Uncertain reading dims the fill and adds a
// status dot.
//
// The body is a progress indicator for assistive technology; the title and
// value line are visible copy from the caller.
func Tank(c *ui.Context, p TankProps) ui.Element {
	tk := theme.Of(c)
	w, h := p.Width, p.Height
	if w <= 0 {
		w = vui.TankWidth
	}
	if h <= 0 {
		h = vui.TankHeight
	}
	lo, hi := scaleRange(p.Min, p.Max)
	reading := resolve(p.Value, p.Source)
	label := p.Label
	if label == "" {
		label = p.Title
	}

	return ui.Column(c).Width(w).Gap(vui.IndustrialCaptionGap).
		AlignItems(ui.Center).Children(func() {
		if p.Title != "" {
			caption(c, p.Title)
		}
		body := ui.Box(c).Width(w).Height(h).Role(ui.RoleProgress).Label(label).
			Range(lo, hi, clampValue(reading.Value, lo, hi)).
			Value(formatOrNumber(p.Format, reading.Value))
		body.Draw(func(pl *ui.Painter, r ui.Rect) {
			drawTank(pl, r, tk, p, lo, hi, reading)
		})
		if text := formatOrNumber(p.Format, reading.Value); text != "" {
			valueLine(c, p.Format, reading.Value, p.Unit, reading.Quality)
		}
	})
}

// ThermometerProps is a vertical thermometer's reading, range and copy. The
// zero value draws an empty 0..100 tube; Source wins over Value when set.
type ThermometerProps struct {
	Value  float64
	Source bind.Source[float64]
	Min    float64
	Max    float64
	Unit   string
	Title  string
	Label  string
	Limits *Limits
	Format func(float64) string
	Width  float32
	Height float32
}

// Thermometer draws a tube ending in a bulb, filled from the bottom. Its color
// follows Limits like Tank's. A Bad or Uncertain reading dims the fill and
// adds a status dot.
func Thermometer(c *ui.Context, p ThermometerProps) ui.Element {
	tk := theme.Of(c)
	w, h := p.Width, p.Height
	if w <= 0 {
		w = vui.ThermometerWidth
	}
	if h <= 0 {
		h = vui.ThermometerHeight
	}
	lo, hi := scaleRange(p.Min, p.Max)
	reading := resolve(p.Value, p.Source)
	label := p.Label
	if label == "" {
		label = p.Title
	}

	return ui.Column(c).Width(w).Gap(vui.IndustrialCaptionGap).
		AlignItems(ui.Center).Children(func() {
		if p.Title != "" {
			caption(c, p.Title)
		}
		body := ui.Box(c).Width(w).Height(h).Role(ui.RoleProgress).Label(label).
			Range(lo, hi, clampValue(reading.Value, lo, hi)).
			Value(formatOrNumber(p.Format, reading.Value))
		body.Draw(func(pl *ui.Painter, r ui.Rect) {
			drawThermometer(pl, r, tk, p, lo, hi, reading)
		})
		if text := formatOrNumber(p.Format, reading.Value); text != "" {
			valueLine(c, p.Format, reading.Value, p.Unit, reading.Quality)
		}
	})
}

// drawTank paints the vessel and its fill inside r.
func drawTank(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, p TankProps,
	lo, hi float64, reading bind.Reading[float64]) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	pad := max(4, min(r.W, r.H)*0.06)
	shell := ui.Rect{X: r.X + pad, Y: r.Y + pad, W: r.W - 2*pad, H: r.H - 2*pad}
	radius := min(shell.W, shell.H) * 0.18
	pl.Fill(shell, tk.SurfaceRaised, radius)
	pl.Stroke(shell, tk.Border, radius, 1)

	frac := scaleFraction(reading.Value, lo, hi)
	if frac > 0 {
		inset := max(2, min(shell.W, shell.H)*0.03)
		inner := ui.Rect{
			X: shell.X + inset, Y: shell.Y + inset,
			W: shell.W - 2*inset, H: shell.H - 2*inset,
		}
		fill := qualityFill(tk, scaleColor(tk, p.Limits, reading.Value), reading.Quality)
		pl.Clip(inner, max(0, radius-inset), func() {
			h := inner.H * frac
			pl.Fill(ui.Rect{X: inner.X, Y: inner.Y + inner.H - h, W: inner.W, H: h},
				fill, 0)
		})
	}

	for _, at := range []float32{0.25, 0.5, 0.75} {
		y := shell.Y + shell.H*(1-at)
		pl.Line(shell.X, y, shell.X+shell.W, y, 1, tk.BorderHairline)
	}
	drawQualityMark(pl, r, reading.Quality, tk)
}

// drawThermometer paints the tube, bulb and fill inside r.
func drawThermometer(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, p ThermometerProps,
	lo, hi float64, reading bind.Reading[float64]) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	pad := max(4, min(r.W, r.H)*0.06)
	bulb := min(r.W*0.30, r.H*0.10)
	bulb = max(6, bulb)
	cx := r.X + r.W/2
	bulbY := r.Y + r.H - pad - bulb
	top := r.Y + pad
	tubeW := max(6, r.W*0.20)
	tube := ui.Rect{X: cx - tubeW/2, Y: top, W: tubeW, H: bulbY - top}
	radius := tubeW / 2

	pl.Fill(tube, tk.SurfaceRaised, radius)
	pl.Stroke(tube, tk.Border, radius, 1)
	pl.Fill(ui.Rect{X: cx - bulb, Y: bulbY - bulb, W: 2 * bulb, H: 2 * bulb},
		tk.SurfaceRaised, bulb)
	pl.Stroke(ui.Rect{X: cx - bulb, Y: bulbY - bulb, W: 2 * bulb, H: 2 * bulb},
		tk.Border, bulb, 1)

	frac := scaleFraction(reading.Value, lo, hi)
	if frac > 0 {
		fill := qualityFill(tk, scaleColor(tk, p.Limits, reading.Value), reading.Quality)
		h := (bulbY - top) * frac
		pl.Clip(tube, radius, func() {
			pl.Fill(ui.Rect{X: tube.X, Y: bulbY - h, W: tube.W, H: h}, fill, 0)
		})
		pl.Fill(ui.Rect{X: cx - bulb, Y: bulbY - bulb, W: 2 * bulb, H: 2 * bulb},
			fill, bulb)
	}

	for _, at := range []float32{0.25, 0.5, 0.75} {
		y := top + (bulbY-top)*(1-at)
		pl.Line(cx+tubeW/2+2, y, cx+tubeW/2+8, y, 1, tk.BorderHairline)
	}
	drawQualityMark(pl, r, reading.Quality, tk)
}
