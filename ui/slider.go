package vlenyui

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// SliderProps is a slider's step and ticks. The zero value moves in hundredths
// of the range, as the base's default does, and draws no ticks.
type SliderProps struct {
	// Step makes the values lo and multiples of Step from it, which the
	// arrows move between. Zero leaves the value continuous and steps it by a
	// hundredth of the range.
	Step float64
	// Ticks draws a tick mark under the track at lo and at each multiple of
	// Step from lo up to hi. It needs Step; with a zero Step there is nothing
	// to mark and nothing is drawn. Ticks are only drawn while there are at
	// most sliderTickMax of them; past that they would stand closer than a
	// DIP apart and read as a bar, so they are left out.
	Ticks bool
}

// Slider sets value between lo and hi. MyGo owns the drag, the arrows, Home
// and End, the focus, the accessible slider range and its direction; the kit
// draws the track, the filled part and the thumb, and pads half a thumb at
// each end so the thumb stays inside. A nil signal is a programming error; a
// value outside [lo, hi] draws at that end. Name it with Label.
func Slider(value *ui.Signal[float64], lo, hi float64, p SliderProps) ui.Element {
	if value == nil {
		panic("vlenyui: Slider needs a non-nil value signal")
	}
	// The base mirrors the input for right to left but, as the toolkit's
	// coordinate system stays physical, not what Draw paints: read the
	// direction in the draw callback and place the thumb and the fill from the
	// mirrored fraction, so a window that switches direction repaints right.
	var opts []ui.SliderOptions
	if p.Step > 0 {
		opts = append(opts, ui.SliderOptions{Step: p.Step})
	}
	s := ui.SliderBase(value, lo, hi, opts...).
		Style(style.Height(sliderThumbSize), style.MinWidth(sliderMinWidth), style.Padding(0, sliderThumbSize/2, 0, sliderThumbSize/2))
	// WinUI 3's thumb is a neutral disc around an accent dot: the dot grows as
	// the pointer arrives, shrinks while pressed, and a drag holds the press,
	// so a held thumb reads as held. Only the dot and the colors move: the
	// element is one thumb high, so a bigger disc would overflow and be cut.
	hover, press := choicePointerSignals(s)
	state := sliderPointerState(hover, press)
	s.Draw(func(pl *ui.Painter, r ui.Rect) {
		tk := theme.OfPainter(pl)
		rtl := ui.Current().Direction() == ui.RightToLeft
		// The painter gates the pointer state: MyGo still tells the slider's
		// OnHover of the pointer while it is disabled, so the animated state can
		// be hot, but a disabled slider keeps its rest thumb.
		sliderPaint(pl, r, tk, value.Peek(), lo, hi, p.Step, rtl, choicePointerPaint(pl, state.Peek()), p.Ticks)
	})
	// Draw does not follow the signals it reads, so the value and the pointer
	// state each ask for a repaint as they move.
	ui.Effect(func() {
		value.Get()
		s.Repaint()
	})
	ui.Effect(func() {
		state.Get()
		s.Repaint()
	})
	return s
}

// sliderPointerState follows a slider's pointer look as an amount from 0 at
// rest through 1 under the pointer to 2 pressed. The thumb's dot and the
// track's fill both read it. WinUI 3 plays the moves between the states on its
// normal step and the return to rest on the fast one, so the way in and the way
// out differ.
func sliderPointerState(hover, press *ui.Signal[bool]) *ui.Animated {
	state := ui.NewAnimated(0, ui.Animation{Duration: MotionFast, Ease: EaseEnter})
	ui.Watch(func() float32 { return choicePointerTarget(hover, press) }, func(to, _ float32) {
		a := ui.Animation{Duration: MotionNormal, Ease: EaseEnter}
		if to == 0 {
			a.Duration = MotionFast
		}
		state.Animate(to, a)
	})
	return state
}

// sliderPaint draws the track across the padded content box, the filled part
// from the low end to the thumb, the ticks under the track when ticks is set,
// and the thumb on top. rightToLeft places lo at the right, so the fill runs
// from the right edge to the thumb. state is the pointer's, from 0 at rest
// through 1 under the pointer to 2 pressed, and step is the spacing the ticks
// follow.
func sliderPaint(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, value, lo, hi, step float64, rightToLeft bool, state float32, ticks bool) {
	trackW := r.W - sliderThumbSize
	if trackW <= 0 || r.H <= 0 {
		return
	}
	inset := sliderThumbSize / 2
	trackX := r.X + inset
	trackY := r.Y + (r.H-sliderTrackHeight)/2
	radius := sliderTrackHeight / 2

	pl.Fill(ui.Rect{X: trackX, Y: trackY, W: trackW, H: sliderTrackHeight},
		tk.FillSubtle, radius)

	hot, pressed := choicePointerAmounts(state)
	fill := pointerStep(tk.Accent, tk.AccentHover, tk.AccentActive, hot, pressed)
	center := sliderThumbX(trackX, trackW, value, lo, hi, rightToLeft)
	if rightToLeft {
		if w := trackX + trackW - center; w > 0 {
			pl.Fill(ui.Rect{X: center, Y: trackY, W: w, H: sliderTrackHeight}, fill, radius)
		}
	} else if w := center - trackX; w > 0 {
		pl.Fill(ui.Rect{X: trackX, Y: trackY, W: w, H: sliderTrackHeight}, fill, radius)
	}

	if ticks {
		sliderTicks(pl, trackX, trackY, trackW, value, lo, hi, step, rightToLeft, tk)
	}

	thumb := ui.Rect{
		X: center - inset,
		Y: r.Y + (r.H-sliderThumbSize)/2,
		W: sliderThumbSize,
		H: sliderThumbSize,
	}
	sliderThumbPaint(pl, tk, thumb, state)
}

// sliderThumbPaint draws a slider's thumb in r: the neutral disc WinUI 3 puts
// around an accent dot, its outline, and the dot. state is the pointer's, from
// 0 at rest through 1 under the pointer to 2 pressed; the dot's fill steps
// through the accent's pointer tones and its size follows the pointer, so a
// held thumb reads as held.
func sliderThumbPaint(pl *ui.Painter, tk *theme.Tokens, r ui.Rect, state float32) {
	disc, edge, dot := sliderThumbLook(tk, state)
	pl.Fill(r, disc, r.H/2)
	pl.Border(r, edge, 1, r.H/2)
	hot, press := choicePointerAmounts(state)
	d := sliderThumbDot(hot, press)
	pl.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, dot, d/2)
}

// sliderThumbLook returns the thumb's disc fill, its outline and its accent
// dot's fill at pointer state state. The disc and its outline hold still, as
// WinUI 3's do: the dot carries the state. The disc's fill sits within a few
// levels of the track, so the outline takes the strong step; the plain border
// would leave the resting thumb almost invisible against the track.
func sliderThumbLook(tk *theme.Tokens, state float32) (disc, edge, dot style.Color) {
	hot, press := choicePointerAmounts(state)
	return tk.SurfaceRaised,
		tk.BorderHover(sliderThumbEdgeLift),
		pointerStep(tk.Accent, tk.AccentHover, tk.AccentActive, hot, press)
}

// sliderThumbDot returns the accent dot's diameter at hot and press, each from
// 0 to 1. WinUI 3 grows its inner thumb from 12 to 14 under the pointer and
// shrinks it to 10 while pressed; the kit's smaller thumb takes the same three
// scales.
func sliderThumbDot(hot, press float32) float32 {
	scale := sliderThumbDotRest +
		(sliderThumbDotHot-sliderThumbDotRest)*hot +
		(sliderThumbDotPress-sliderThumbDotHot)*press
	return sliderThumbDotSize * scale
}

// sliderThumbX returns the physical center x of the thumb on a track starting
// at trackX and trackW wide: lo at the left, or at the right when rightToLeft.
func sliderThumbX(trackX, trackW float32, value, lo, hi float64, rightToLeft bool) float32 {
	pos := sliderFraction(value, lo, hi)
	if rightToLeft {
		pos = 1 - pos
	}
	return trackX + trackW*pos
}

// sliderTicks draws a tick under the track at lo and at each multiple of step
// from it in range. A tick the fill reaches takes the accent; one past the
// thumb takes the neutral border tone.
func sliderTicks(pl *ui.Painter, trackX, trackY, trackW float32, value, lo, hi, step float64, rightToLeft bool, tk *theme.Tokens) {
	n := sliderTickCount(lo, hi, step)
	if n == 0 {
		return
	}
	center := sliderThumbX(trackX, trackW, value, lo, hi, rightToLeft)
	y := trackY + sliderTrackHeight + sliderTickGap
	for k := range n {
		x := sliderTickX(trackX, trackW, k, step, lo, hi, rightToLeft)
		filled := x <= center
		if rightToLeft {
			filled = x >= center
		}
		col := tk.Border
		if filled {
			col = tk.Accent
		}
		pl.Fill(ui.Rect{
			X: x - sliderTickWidth/2,
			Y: y,
			W: sliderTickWidth,
			H: sliderTickHeight,
		}, col, 0)
	}
}

// sliderTickX returns the physical center x of tick k on a track starting at
// trackX and trackW wide: tick 0 at lo's end, and each later tick a step
// closer to hi, which sits at the right, or at the left when rightToLeft.
func sliderTickX(trackX, trackW float32, k int, step, lo, hi float64, rightToLeft bool) float32 {
	f := float64(k) * step / (hi - lo)
	if rightToLeft {
		f = 1 - f
	}
	return trackX + trackW*float32(f)
}

// sliderTickCount returns how many ticks a slider from lo to hi in steps of
// step draws: at lo and at each multiple of step from it up to hi. It is 0
// without a step or a real range, and past sliderTickMax, where the ticks
// would stand closer than a DIP apart and read as a bar.
func sliderTickCount(lo, hi, step float64) int {
	if !(step > 0) || !(hi > lo) {
		return 0
	}
	n := math.Floor((hi-lo)/step+1e-9) + 1
	if !(n >= 1 && n <= sliderTickMax) {
		return 0
	}
	return int(n)
}

// sliderFraction returns where value sits from lo to hi, from 0 to 1. An empty
// or inverted range, and a NaN value, sit at the low end.
func sliderFraction(value, lo, hi float64) float32 {
	if hi <= lo {
		return 0
	}
	f := (value - lo) / (hi - lo)
	switch {
	case !(f > 0): // zero, negative, or NaN
		return 0
	case f > 1:
		return 1
	}
	return float32(f)
}
