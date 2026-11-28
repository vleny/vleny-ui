package uikit

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// switchKnobMove is how long the knob takes to cross the track.
const switchKnobMove = 140 * time.Millisecond

// Switch is a switch toggling *on. It carries no visible label; name it with
// Label or from the field that surrounds it. The base owns the pointer, Space,
// the focus and the accessible switch state.
func Switch(c *ui.Context, on *bool) ui.Element {
	if on == nil {
		panic("uikit: Switch needs a non-nil on pointer")
	}
	tk := theme.Of(c)
	sw := ui.SwitchBase(c, on).Size(SwitchWidth, SwitchHeight).
		Radius(SwitchHeight / 2)
	track, knob := switchColors(tk, *on)
	sw.Background(track)

	pos := sw.Animate("knob", onAmount(*on), switchKnobMove)
	rtl := c.Direction() == ui.RightToLeft
	sw.Draw(func(p *ui.Painter, r ui.Rect) {
		// progress counts toward the state the switch is heading to, so the
		// helper reads on and progress the same way whichever way it moves.
		progress := pos
		if !*on {
			progress = 1 - pos
		}
		x := switchKnobX(r.W, SwitchKnobSize, *on, progress, rtl)
		inset := float32(SwitchHeight-SwitchKnobSize) / 2
		p.Fill(ui.Rect{
			X: r.X + x, Y: r.Y + inset,
			W: SwitchKnobSize, H: SwitchKnobSize,
		}, knob, SwitchKnobSize/2)
	})
	return sw
}

// switchColors returns the track and knob colors of a switch.
func switchColors(tk *theme.Tokens, on bool) (track, knob ui.Color) {
	if on {
		return tk.Primary, tk.PrimaryForeground
	}
	return tk.BgSpotlight, tk.TextSecondary
}

// switchKnobX places a knob of knob inside a track of width, on the way from
// the end opposite on to on: progress runs 0 at the start and 1 at on, so a
// knob at rest takes progress 1. The knob stays inside the track's inset;
// right to left the travel mirrors.
func switchKnobX(width, knob float32, on bool, progress float32, rtl bool) float32 {
	inset := (SwitchHeight - knob) / 2
	travel := max(float32(0), width-2*inset-knob)
	p := max(float32(0), min(progress, 1))
	if !on {
		p = 1 - p
	}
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
