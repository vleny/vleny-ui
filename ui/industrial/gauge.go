package industrial

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
)

// gaugeStartDeg and gaugeSweepDeg make a 270 degree dial: the low end sits at
// the lower left, the high end at the lower right, and the bottom stays open
// for the numeric value.
const (
	gaugeStartDeg = 135.0
	gaugeSweepDeg = 270.0
)

// GaugeProps is a gauge's reading, range and copy. The zero value draws a
// 0..100 dial at zero; Source wins over Value when set.
type GaugeProps struct {
	// Value is the number used when Source is nil.
	Value float64
	// Source supplies the value, quality and time while set.
	Source bind.Source[float64]
	// Min and Max are the scale ends. An empty or inverted range falls back
	// to 0..100.
	Min, Max float64
	// Unit follows the value, such as "°C". Empty draws no unit.
	Unit string
	// Title is the visible caption inside the dial. Empty draws none.
	Title string
	// Label names the gauge for assistive technology. Empty falls back to
	// Title.
	Label string
	// Limits colors the warning and critical bands. Nil draws no bands.
	Limits *Limits
	// Format writes the value and its accessible text. Nil uses the shortest
	// decimal form; returning "" hides the visible number.
	Format func(float64) string
	// Size is the square dial in DIPs. Zero takes GaugeSize.
	Size float32
}

// Gauge draws a read-only analog dial. The arc, needle and numeric value show
// the reading; a Bad or Uncertain snapshot dims them and adds a small status
// dot. The control renders the latest cached value and never reads a device.
//
// Assistive technology sees a progress indicator with the range and value; the
// visible title, unit and number come from the caller.
func Gauge(c *ui.Context, p GaugeProps) ui.Element {
	tk := theme.Of(c)
	size := p.Size
	if size <= 0 {
		size = vui.GaugeSize
	}
	min, max := scaleRange(p.Min, p.Max)
	reading := resolve(p.Value, p.Source)
	label := p.Label
	if label == "" {
		label = p.Title
	}

	return ui.Column(c).Width(size).Gap(vui.IndustrialCaptionGap).
		AlignItems(ui.Center).Children(func() {
		if p.Title != "" {
			caption(c, p.Title)
		}
		dial := ui.Box(c).Size(size, size).Role(ui.RoleProgress).Label(label).
			Range(min, max, clampValue(reading.Value, min, max)).
			Value(formatOrNumber(p.Format, reading.Value))

		target := scaleFraction(reading.Value, min, max)
		motion := ui.Local(dial, "gauge-motion", func() gaugeMotion { return gaugeMotion{} })
		if !motion.seeded {
			dial.Jump("gauge-value", target)
			motion.seeded = true
		}
		frac := dial.AnimateTo("gauge-value", target,
			ui.Animation{Duration: vui.MotionNormal, Ease: vui.EaseOut})
		dial.Draw(func(pl *ui.Painter, r ui.Rect) {
			drawGauge(pl, r, tk, p, min, max, reading, frac)
		})
	})
}

// gaugeMotion records whether the needle has been placed once, so the first
// frame shows the reading instead of swinging in from the low end.
type gaugeMotion struct {
	seeded bool
}

// gaugeZone is one colored arc band.
type gaugeZone struct {
	from, to float64
	color    ui.Color
}

// gaugeZones turns limits into non-empty bands inside [min,max]. A pair that
// does not climb, or a zero pair, draws no band, which lets a caller set only
// high or only low limits.
func gaugeZones(l *Limits, tk *theme.Tokens, lo, hi float64) []gaugeZone {
	if l == nil {
		return nil
	}
	var zones []gaugeZone
	add := func(from, to float64, color ui.Color) {
		from = max(from, lo)
		to = min(to, hi)
		if to > from {
			zones = append(zones, gaugeZone{from: from, to: to, color: color})
		}
	}
	if l.LoLo > lo && l.LoLo < l.Lo {
		add(lo, l.LoLo, tk.Error)
	}
	if l.Lo > l.LoLo && l.Lo < hi {
		add(l.LoLo, l.Lo, tk.Warning)
	}
	if l.HiHi > l.Hi && l.Hi > lo {
		add(l.Hi, l.HiHi, tk.Warning)
	}
	if l.HiHi > l.Hi && l.HiHi < hi {
		add(l.HiHi, hi, tk.Error)
	}
	return zones
}

// drawGauge paints the dial inside r. frac is the animated position in [0,1].
func drawGauge(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, p GaugeProps,
	lo, hi float64, reading bind.Reading[float64], frac float32) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	pad := max(8, min(r.W, r.H)*0.06)
	cx := r.X + r.W/2
	cy := r.Y + r.H*0.55
	radius := min(r.W, r.H)/2 - pad
	if radius <= 0 {
		return
	}

	strokeArc(pl, cx, cy, radius, gaugeStartDeg, gaugeSweepDeg,
		vui.GaugeArcWidth, tk.FillSubtle)

	for i := 0; i <= 10; i++ {
		angle := gaugeAngle(float32(i) / 10)
		inner := radius - vui.GaugeArcWidth
		if i%5 == 0 {
			inner = radius - 2*vui.GaugeArcWidth
		}
		x0, y0 := gaugePoint(cx, cy, inner, angle)
		x1, y1 := gaugePoint(cx, cy, radius, angle)
		color := tk.Border
		if i%5 == 0 {
			color = tk.TextTertiary
		}
		strokeSegment(pl, x0, y0, x1, y1, 1, color)
	}

	frac = max(0, min(frac, 1))
	if frac > 0 {
		strokeArc(pl, cx, cy, radius, gaugeStartDeg,
			gaugeSweepDeg*float64(frac), vui.GaugeArcWidth,
			qualityFill(tk, tk.Primary, reading.Quality))
	}

	// The limit bands sit just outside the live arc, so the value arc never
	// paints over the warning or critical color at the current reading.
	bandRadius := radius + vui.GaugeArcWidth*0.8
	bandWidth := max(2, vui.GaugeArcWidth*0.5)
	for _, z := range gaugeZones(p.Limits, tk, lo, hi) {
		start := gaugeAngle(scaleFraction(z.from, lo, hi))
		sweep := gaugeAngle(scaleFraction(z.to, lo, hi)) - start
		strokeArc(pl, cx, cy, bandRadius, start, sweep, bandWidth, z.color)
	}

	angle := gaugeAngle(frac)
	nx, ny := gaugePoint(cx, cy, radius*0.78, angle)
	strokeSegment(pl, cx, cy, nx, ny, vui.GaugeNeedleWidth,
		qualityText(tk, reading.Quality))
	hub := max(3, radius*0.06)
	pl.Fill(ui.Rect{X: cx - hub, Y: cy - hub, W: 2 * hub, H: 2 * hub},
		tk.SurfaceRaised, hub)
	pl.Stroke(ui.Rect{X: cx - hub, Y: cy - hub, W: 2 * hub, H: 2 * hub},
		tk.Border, hub, 1)

	text := formatOrNumber(p.Format, reading.Value)
	if text != "" {
		drawCenteredText(pl, cx, cy+radius*0.34, 0, ui.Span{
			Text: text, Size: vui.PageTitleSize, Weight: vui.FontWeightSemibold,
			Color: qualityText(tk, reading.Quality),
		})
	}
	if p.Unit != "" {
		drawCenteredText(pl, cx, cy+radius*0.34+vui.PageTitleLine, 0, ui.Span{
			Text: p.Unit, Size: vui.MetaSize, Color: tk.TextDescription,
		})
	}
	drawQualityMark(pl, r, reading.Quality, tk)
}

// gaugeAngle maps a fraction to the dial's angle in degrees.
func gaugeAngle(frac float32) float64 {
	return gaugeStartDeg + gaugeSweepDeg*float64(max(0, min(frac, 1)))
}

// gaugePoint returns the point at angle on a circle centered at cx,cy.
func gaugePoint(cx, cy, radius float32, angle float64) (float32, float32) {
	rad := angle * math.Pi / 180
	return cx + radius*float32(math.Cos(rad)), cy + radius*float32(math.Sin(rad))
}

// strokeSegment draws one round-capped line between two points. Painter.Line
// only draws axis-aligned lines, so radial ticks and needles need a polyline.
func strokeSegment(pl *ui.Painter, x0, y0, x1, y1, width float32, color ui.Color) {
	pl.StrokePolyline([][2]float32{{x0, y0}, {x1, y1}}, width, color)
}

// strokeArc draws a round arc as a polyline. The step keeps a 270 degree dial
// smooth without allocating a point per degree.
func strokeArc(pl *ui.Painter, cx, cy, radius float32, start, sweep float64,
	width float32, color ui.Color) {
	if radius <= 0 || sweep == 0 {
		return
	}
	steps := max(2, int(math.Ceil(math.Abs(sweep)/4)))
	points := make([][2]float32, steps+1)
	for i := 0; i <= steps; i++ {
		angle := start + sweep*float64(i)/float64(steps)
		x, y := gaugePoint(cx, cy, radius, angle)
		points[i] = [2]float32{x, y}
	}
	pl.StrokePolyline(points, width, color)
}
