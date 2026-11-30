package industrial

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
)

// LEDProps is a lamp's state and name. The zero value is an off, unlabeled
// lamp at LEDSize; Source wins over On when set.
type LEDProps struct {
	// On is the lamp state used when Source is nil.
	On bool
	// Source supplies the state, quality and time while set.
	Source bind.Source[bool]
	// Label names the lamp for assistive technology. Empty leaves it
	// unnamed.
	Label string
	// Size is the diameter in DIPs. Zero takes LEDSize.
	Size float32
}

// LED draws a round lamp: Success when on, a quiet fill when off. A Bad or
// Uncertain reading dims the glow and colors the ring with the warning or
// error tone. The control is an indicator, not a button; use Switch for input.
//
// Assistive technology sees a switch with its checked state, so the lamp's
// meaning reaches a screen reader through the caller's Label.
func LED(c *ui.Context, p LEDProps) ui.Element {
	tk := theme.Of(c)
	size := p.Size
	if size <= 0 {
		size = vui.LEDSize
	}
	reading := resolve(p.On, p.Source)

	lamp := ui.Box(c).Size(size, size).Role(ui.RoleSwitch).Label(p.Label).
		Checked(reading.Value)
	lamp.Draw(func(pl *ui.Painter, r ui.Rect) {
		drawLED(pl, r, tk, reading)
	})
	return lamp
}

// drawLED paints the lamp inside r. The glow is a larger translucent disc, so
// the on state reads at a glance without a shadow or an animation.
func drawLED(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, reading bind.Reading[bool]) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	d := min(r.W, r.H)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	edge := tk.Border
	inner := tk.FillSubtle
	if reading.Value {
		inner = tk.Success
		edge = tk.SuccessBorder
	}
	inner = qualityFill(tk, inner, reading.Quality)
	switch reading.Quality {
	case bind.Uncertain:
		edge = tk.Warning
	case bind.Bad:
		edge = tk.Error
	}
	if reading.Value {
		glow := d * 0.5
		pl.Fill(ui.Rect{X: cx - glow, Y: cy - glow, W: 2 * glow, H: 2 * glow},
			inner.Alpha(0.14), glow)
	}
	outer := ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}
	pl.Fill(outer, tk.SurfaceRaised, d/2)
	pl.Stroke(outer, edge, d/2, 1)
	core := d * 0.58
	pl.Fill(ui.Rect{X: cx - core/2, Y: cy - core/2, W: core, H: core},
		inner, core/2)
}
