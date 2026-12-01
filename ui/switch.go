package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// switchKnobMotion is how the knob crosses the track: a spring that settles in
// about a fast step and overshoots a little, so the travel ends with a small
// nudge rather than a dead stop. switchKnobRect clamps the amount, so the
// overshoot never carries the knob out of the track.
var switchKnobMotion = ui.Animation{
	Spring: ui.SpringOptions{Duration: MotionFast, Bounce: 0.12},
}

// switchStateMotion is the tempo of the pointer states: WinUI's toggle switch
// steps its track fill and resizes its handle over the control-faster step.
var switchStateMotion = ui.Animation{Duration: MotionFaster, Ease: EaseEnter}

// Switch is a switch toggling *on. It carries no visible label; name it with
// Label or from the field that surrounds it. The base owns the pointer, Space,
// the focus and the accessible switch state. The track steps its fill and the
// handle grows and stretches as the pointer arrives and the press lands, so
// the control answers before the toggle starts moving.
func Switch(c *ui.Context, on *bool) ui.Element {
	if on == nil {
		panic("vlenyui: Switch needs a non-nil on pointer")
	}
	tk := theme.Of(c)
	sw := ui.SwitchBase(c, on).Size(SwitchWidth, SwitchHeight).
		Radius(SwitchHeight / 2)
	pos := sw.AnimateTo("knob", onAmount(*on), switchKnobMotion)
	state := sw.AnimateTo("state", switchStateOf(sw), switchStateMotion)
	track, knob := switchFaceAt(tk, *on, pos, state)
	sw.Background(track)

	rtl := c.Direction() == ui.RightToLeft
	sw.Draw(func(p *ui.Painter, r ui.Rect) {
		handle := switchKnobRect(r, pos, state, rtl)
		p.Fill(handle, knob, handle.H/2)
	})
	return sw
}

// switchStateOf reads how far the pointer has taken a switch from its rest
// look: 0 at rest, 1 under the pointer, 2 while pressed. The base reports no
// hover and no press while disabled, so a disabled switch keeps the rest look.
func switchStateOf(e ui.Element) float32 {
	if e.Pressed() {
		return 2
	}
	if e.Hovered() {
		return 1
	}
	return 0
}

// switchColors returns the track color at pos and the knob color of a switch
// at rest. The track follows the knob so the fill and the travel settle
// together; the knob takes the state's color at once.
func switchColors(tk *theme.Tokens, on bool, pos float32) (track, knob ui.Color) {
	return switchFaceAt(tk, on, pos, 0)
}

// switchFaceAt returns the track color at pos and the knob color at pointer
// state state, which runs from 0 at rest through 1 under the pointer to 2
// pressed. Each end of the track steps one fill as the pointer comes in, as
// WinUI's toggle switch does; the knob keeps the on or off ink, so the two
// ends still read apart at every state.
func switchFaceAt(tk *theme.Tokens, on bool, pos, state float32) (track, knob ui.Color) {
	hot := max(float32(0), min(state, 1))
	press := max(float32(0), min(state-1, 1))
	off := switchStep(tk.SurfaceOverlay,
		layer(tk.SurfaceOverlay, tk.FillSubtle),
		layer(tk.SurfaceOverlay, tk.Fill), hot, press)
	lit := switchStep(tk.Accent, tk.AccentHover, tk.AccentActive, hot, press)
	track = theme.Mix(off, lit, pos)
	if on {
		return track, tk.AccentForeground
	}
	return track, tk.TextSecondary
}

// switchStep walks a three-step state ramp far enough for hot and press, each
// from 0 to 1.
func switchStep(rest, hover, press ui.Color, hot, pressed float32) ui.Color {
	return theme.Mix(theme.Mix(rest, hover, hot), press, pressed)
}

// switchKnobRect places the handle inside track r at pos and sizes it by
// state. At rest the handle travels between the track's insets. Under the
// pointer it grows two DIPs around its center; a press keeps the hover
// handle's outer edge and stretches three more toward the track's middle, so
// the handle leans the way a toggle would carry it and the off and on ends
// both stay inside the track.
func switchKnobRect(r ui.Rect, pos, state float32, rtl bool) ui.Rect {
	hot := max(float32(0), min(state, 1))
	press := max(float32(0), min(state-1, 1))
	size := float32(SwitchKnobSize) +
		(SwitchKnobHoverSize-SwitchKnobSize)*hot
	width := size + (SwitchKnobPressWidth-size)*press

	center := switchKnobX(r.W, SwitchKnobSize, pos, rtl) + SwitchKnobSize/2
	p := max(float32(0), min(pos, 1))
	if rtl {
		p = 1 - p
	}
	if p > 0.5 {
		center -= (width - size) / 2
	} else {
		center += (width - size) / 2
	}
	return ui.Rect{
		X: r.X + center - width/2,
		Y: r.Y + (r.H-size)/2,
		W: width,
		H: size,
	}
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
