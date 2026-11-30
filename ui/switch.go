package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// switchKnobMotion is how the knob crosses the track: a spring that settles in
// about a fast step and overshoots a little, so the travel ends with a small
// nudge rather than a dead stop. switchKnobX clamps the amount, so the overshoot
// never carries the knob out of the track.
var switchKnobMotion = ui.Animation{
	Spring: ui.SpringOptions{Duration: MotionFast, Bounce: 0.12},
}

// Switch is a switch toggling *on. It carries no visible label; name it with
// Label or from the field that surrounds it. The base owns the pointer, Space,
// the focus and the accessible switch state.
func Switch(c *ui.Context, on *bool) ui.Element {
	if on == nil {
		panic("vlenyui: Switch needs a non-nil on pointer")
	}
	tk := theme.Of(c)
	sw := ui.SwitchBase(c, on).Size(SwitchWidth, SwitchHeight).
		Radius(SwitchHeight / 2)
	pos := sw.AnimateTo("knob", onAmount(*on), switchKnobMotion)
	track, knob := switchColors(tk, *on, pos)
	sw.Background(track)

	rtl := c.Direction() == ui.RightToLeft
	sw.Draw(func(p *ui.Painter, r ui.Rect) {
		x := switchKnobX(r.W, SwitchKnobSize, pos, rtl)
		inset := float32(SwitchHeight-SwitchKnobSize) / 2
		p.Fill(ui.Rect{
			X: r.X + x, Y: r.Y + inset,
			W: SwitchKnobSize, H: SwitchKnobSize,
		}, knob, SwitchKnobSize/2)
	})
	return sw
}

// switchColors returns the track color at pos and the knob color of a switch.
// The track follows the knob so the fill and the travel settle together; the
// knob takes the state's color at once.
func switchColors(tk *theme.Tokens, on bool, pos float32) (track, knob ui.Color) {
	track = theme.Mix(tk.SurfaceOverlay, tk.Accent, pos)
	if on {
		return track, tk.AccentForeground
	}
	return track, tk.TextSecondary
}

// switchKnobX places a knob of knob inside a track of width at pos, the
// knob's position from 0 at the off end to 1 at the on end. The knob stays
// inside the track's inset; right to left the travel mirrors.
func switchKnobX(width, knob, pos float32, rtl bool) float32 {
	inset := (SwitchHeight - knob) / 2
	travel := max(float32(0), width-2*inset-knob)
	p := max(float32(0), min(pos, 1))
	if rtl {
		p = 1 - p
	}
	return inset + travel*p
}

// onAmount turns a switch's state into its animation target.
func onAmount(on bool) float32 {
	if on {
		return 1
	}
	return 0
}
