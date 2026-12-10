package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// switchKnobMotion is how the knob crosses the track: a timed move over the
// fast step, as WinUI 3 repositions its knob. It does not overshoot: the knob
// lands on the new end instead of springing past it.
var switchKnobMotion = ui.Animation{Duration: MotionFast, Ease: EaseEnter}

// switchFillMotion is how the track crosses from the off fill to the on one:
// WinUI 3 crossfades its track over the faster step, linearly, so the track
// answers before the knob arrives.
var switchFillMotion = ui.Animation{Duration: MotionFaster, Ease: ui.Linear}

// switchStateMotion is the tempo of the pointer states: WinUI's toggle switch
// resizes its handle over the control-faster step.
var switchStateMotion = ui.Animation{Duration: MotionFaster, Ease: EaseEnter}

// Switch is a switch toggling on. It carries no visible label; name it with
// Label or from the field that surrounds it. The base owns the pointer, Space,
// the focus and the accessible switch state. The track steps its fill and the
// handle grows and stretches as the pointer arrives and the press lands, so
// the control answers before the toggle starts moving.
func Switch(on *ui.Signal[bool]) ui.Element {
	if on == nil {
		panic("vlenyui: Switch needs a non-nil on signal")
	}
	sw := ui.SwitchBase(on).Style(
		s.Width(switchWidth), s.Height(switchHeight), s.Radius(switchHeight/2),
	)
	hover, press := choicePointerSignals(sw)
	pos := ui.AnimateTo(func() float32 { return onAmount(on.Get()) }, switchKnobMotion)
	fill := ui.AnimateTo(func() float32 { return onAmount(on.Get()) }, switchFillMotion)
	state := choicePointerState(hover, press, switchStateMotion)
	sw.Draw(func(p *ui.Painter, r ui.Rect) {
		tk := theme.OfPainter(p)
		rtl := ui.Current().Direction() == ui.RightToLeft
		// The painter gates the pointer state: MyGo still tells the switch's
		// OnHover of the pointer while it is disabled, so the animated state can
		// be hot, but a disabled switch keeps its rest track and knob.
		pointer := choicePointerPaint(p, state.Peek())
		tr, knob := switchFaceAt(tk, on.Peek(), fill.Peek(), pointer)
		p.Fill(r, tr, r.H/2)
		handle := switchKnobRect(r, pos.Peek(), pointer, rtl)
		p.Fill(handle, knob, handle.H/2)
	})
	// Draw reads the values without following them, so the toggle and the
	// pointer each ask for a repaint as they move.
	ui.Effect(func() {
		on.Get()
		pos.Get()
		fill.Get()
		state.Get()
		sw.Repaint()
	})
	return hitRounded(sw, switchHeight/2)
}

// switchFaceAt returns the track color at fill and the knob color at pointer
// state state, which runs from 0 at rest through 1 under the pointer to 2
// pressed. fill runs from 0 at the off end to 1 at the on one on its own
// amount, so the track crosses before the knob arrives. Each end steps one
// fill as the pointer comes in, as WinUI's toggle switch does; the knob keeps
// the on or off ink, so the two ends still read apart at every state.
func switchFaceAt(tk *theme.Tokens, on bool, fill, state float32) (track, knob s.Color) {
	hot, press := choicePointerAmounts(state)
	off := pointerStep(tk.SurfaceOverlay,
		theme.Layer(tk.SurfaceOverlay, tk.FillSubtle),
		theme.Layer(tk.SurfaceOverlay, tk.Fill), hot, press)
	lit := pointerStep(tk.Accent, tk.AccentHover, tk.AccentActive, hot, press)
	track = theme.Mix(off, lit, fill)
	if on {
		return track, tk.AccentForeground
	}
	return track, tk.TextSecondary
}

// switchKnobRect places the handle inside track r at pos and sizes it by
// state. At rest the handle travels between the track's insets. Under the
// pointer it grows two DIPs around its center; a press keeps the hover
// handle's outer edge and stretches three more toward the track's middle, so
// the handle leans the way a toggle would carry it and the off and on ends
// both stay inside the track.
func switchKnobRect(r ui.Rect, pos, state float32, rtl bool) ui.Rect {
	hot, press := choicePointerAmounts(state)
	size := float32(switchKnobSize) +
		(switchKnobHoverSize-switchKnobSize)*hot
	width := size + (switchKnobPressWidth-size)*press

	center := switchKnobX(r.W, switchKnobSize, pos, rtl) + switchKnobSize/2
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
	inset := (switchHeight - knob) / 2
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
