package industrial

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
)

// knobWriteGrace is how long a local draft survives without a newer reading.
// It keeps a slow PLC from snapping the knob back while its write is in
// flight, and still lets the source win if a readback never arrives.
const knobWriteGrace = 2 * time.Second

// KnobProps is a setpoint's binding, range and copy. Bind is required for
// input: a nil, read-only or disabled binding draws a disabled knob.
type KnobProps struct {
	// Bind reads the current value and writes a committed one. Its Snapshot
	// is the source of truth; while the user drags, a local draft fills the
	// gap until the next reading.
	Bind bind.Binding[float64]
	// Min and Max are the scale ends. An empty or inverted range falls back
	// to 0..100.
	Min, Max float64
	// Step is the keyboard and drag step. Zero uses a hundredth of the range.
	Step float64
	// Unit follows the value. Empty draws no unit.
	Unit string
	// Title is the visible caption above the knob.
	Title string
	// Label names the knob for assistive technology. Empty falls back to
	// Title.
	Label string
	// Format writes the value and its accessible text. Nil uses the shortest
	// decimal form; returning "" hides the visible value.
	Format func(float64) string
	// Size is the square knob in DIPs. Zero takes KnobSize.
	Size float32
	// Disabled blocks dragging and keys without requiring a nil binding.
	Disabled bool
}

// Knob draws an interactive setpoint. Dragging vertically (or horizontally)
// changes a local draft; releasing writes once through Bind. A slow readback
// does not snap the knob back until either a newer reading arrives or the
// write grace expires. Arrow keys and Home/End step and write immediately.
//
// The control is a slider to assistive technology, with the caller's range and
// value text. A nil or read-only binding draws a disabled knob rather than
// panicking.
func Knob(c *ui.Context, p KnobProps) ui.Element {
	tk := theme.Of(c)
	size := p.Size
	if size <= 0 {
		size = vui.KnobSize
	}
	lo, hi := scaleRange(p.Min, p.Max)
	step := p.Step
	if step <= 0 {
		step = (hi - lo) / 100
	}
	label := p.Label
	if label == "" {
		label = p.Title
	}
	readOnly := p.Bind == nil || !p.Bind.Writable() || p.Disabled

	return ui.Column(c).Width(size).Gap(vui.IndustrialCaptionGap).
		AlignItems(ui.Center).Children(func() {
		if p.Title != "" {
			caption(c, p.Title)
		}

		knob := ui.ButtonBase(c).Size(size, size).FocusRing(false)
		state := ui.Local(knob, "knob-state", func() knobState { return knobState{} })
		reading := bind.Reading[float64]{Value: lo, Quality: bind.Good}
		if p.Bind != nil {
			reading = p.Bind.Snapshot()
		}
		now := time.Now()
		if state.pending && (reading.At.After(state.pendingAt) ||
			now.Sub(state.pendingAt) > knobWriteGrace) {
			state.pending = false
		}
		if !state.pending {
			state.value = clampValue(reading.Value, lo, hi)
		}

		knob.Role(ui.RoleSlider).Label(label).Range(lo, hi, state.value).
			Value(formatOrNumber(p.Format, state.value)).Step(step)
		if readOnly {
			knob.Disabled(true)
		}

		apply := func(v float64) {
			state.value = quantize(clampValue(v, lo, hi), lo, step)
			state.pending = true
			state.pendingAt = time.Now()
		}
		commit := func() {
			if p.Bind == nil || !p.Bind.Writable() || p.Disabled {
				return
			}
			if err := p.Bind.Write(state.value); err != nil {
				state.pending = false
			}
		}

		if !readOnly {
			if dx, dy, ok := knob.Dragged(); ok {
				delta := dx
				if math.Abs(float64(dy)) > math.Abs(float64(dx)) {
					delta = -dy
				}
				span := (hi - lo) / math.Max(float64(size), 1)
				apply(state.value + float64(delta)*span)
			}
			if _, _, ok := knob.DragEnded(); ok {
				commit()
			}
			knob.OnShortcut(0, ui.KeyUp, func() { apply(state.value + step); commit() })
			knob.OnShortcut(0, ui.KeyRight, func() { apply(state.value + step); commit() })
			knob.OnShortcut(0, ui.KeyDown, func() { apply(state.value - step); commit() })
			knob.OnShortcut(0, ui.KeyLeft, func() { apply(state.value - step); commit() })
			knob.OnShortcut(0, ui.KeyHome, func() { apply(lo); commit() })
			knob.OnShortcut(0, ui.KeyEnd, func() { apply(hi); commit() })
		}

		knob.Draw(func(pl *ui.Painter, r ui.Rect) {
			drawKnob(pl, r, tk, state.value, lo, hi, reading.Quality,
				knob.Focused() && !readOnly)
		})
		valueLine(c, p.Format, state.value, p.Unit, reading.Quality)
	})
}

// knobState is the draft between frames. pending means the user has moved the
// knob and the source has not confirmed it yet.
type knobState struct {
	value     float64
	pending   bool
	pendingAt time.Time
}

func clampValue(v, lo, hi float64) float64 {
	if math.IsNaN(v) || v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func quantize(v, lo, step float64) float64 {
	if step <= 0 {
		return v
	}
	return lo + math.Round((v-lo)/step)*step
}

// drawKnob paints the knob inside r at value.
func drawKnob(pl *ui.Painter, r ui.Rect, tk *theme.Tokens,
	value, lo, hi float64, q bind.Quality, focused bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	pad := max(4, min(r.W, r.H)*0.06)
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	radius := min(r.W, r.H)/2 - pad
	if radius <= 0 {
		return
	}
	frac := scaleFraction(value, lo, hi)

	strokeArc(pl, cx, cy, radius, gaugeStartDeg, gaugeSweepDeg,
		vui.KnobArcWidth, tk.FillSubtle)
	if frac > 0 {
		strokeArc(pl, cx, cy, radius, gaugeStartDeg,
			gaugeSweepDeg*float64(frac), vui.KnobArcWidth,
			qualityFill(tk, tk.Primary, q))
	}

	// Ticks at the ends and the middle give the eye a scale without labels.
	for _, at := range []float32{0, 0.5, 1} {
		angle := gaugeAngle(at)
		x0, y0 := gaugePoint(cx, cy, radius-vui.KnobArcWidth*1.5, angle)
		x1, y1 := gaugePoint(cx, cy, radius-vui.KnobArcWidth*0.5, angle)
		strokeSegment(pl, x0, y0, x1, y1, 1, tk.Border)
	}

	disc := radius * 0.70
	rect := ui.Rect{X: cx - disc, Y: cy - disc, W: 2 * disc, H: 2 * disc}
	pl.Fill(rect, tk.SurfaceRaised, disc)
	pl.Stroke(rect, tk.Border, disc, 1)

	angle := gaugeAngle(frac)
	px, py := gaugePoint(cx, cy, disc*0.72, angle)
	strokeSegment(pl, cx, cy, px, py, 2, qualityText(tk, q))
	pl.Fill(ui.Rect{X: cx - 2, Y: cy - 2, W: 4, H: 4}, tk.TextSecondary, 2)

	if focused {
		pl.FocusRing(r, [4]float32{radius, radius, radius, radius})
	}
	drawQualityMark(pl, r, q, tk)
}
