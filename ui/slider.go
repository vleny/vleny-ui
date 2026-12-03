package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// SliderProps is a slider's step. The zero value moves in hundredths of the
// range, as the base's default does.
type SliderProps struct {
	// Step makes the values lo and multiples of Step from it, which the
	// arrows move between. Zero leaves the value continuous and steps it by a
	// hundredth of the range.
	Step float64
}

// Slider sets *value between lo and hi. MyGo owns the drag, the arrows, Home
// and End, the focus, the accessible slider range and its direction; the kit
// draws the track, the filled part and the thumb, and pads half a thumb at
// each end so the thumb stays inside. A nil pointer is a programming error; a
// value outside [lo, hi] draws at that end. Name it with Label.
func Slider(c *ui.Context, value *float64, lo, hi float64, p SliderProps) ui.Element {
	if value == nil {
		panic("vlenyui: Slider needs a non-nil value pointer")
	}
	tk := theme.Of(c)
	// The base mirrors the input for right to left but, as the toolkit's
	// coordinate system stays physical, not what Draw paints: read the
	// direction here and place the thumb and the fill from the mirrored
	// fraction.
	rtl := c.Direction() == ui.RightToLeft
	s := ui.SliderBase(c, value, lo, hi).
		Height(sliderThumbSize).MinWidth(sliderMinWidth).
		PaddingX(sliderThumbSize / 2)
	if p.Step > 0 {
		s.Step(p.Step)
	}
	// The thumb brightens while the row is hot, easing in and out instead of
	// snapping as the pointer crosses the track. Only the colors move: the
	// element is one thumb high, so a bigger thumb would overflow and be cut.
	// WinUI 3 grows its thumb on the normal step under the pointer and settles
	// it back on the fast one, so the way in and the way out differ.
	target := float32(0)
	anim := ui.Animation{Duration: MotionFast, Ease: EaseEnter}
	if s.Hovered() || s.Pressed() {
		target, anim.Duration = 1, MotionNormal
	}
	hot := s.AnimateTo("thumb", target, anim)
	s.Draw(func(pl *ui.Painter, r ui.Rect) {
		sliderPaint(pl, r, tk, *value, lo, hi, rtl, hot)
	})
	return s
}

// sliderPaint draws the track across the padded content box, the filled part
// from the low end to the thumb, and the thumb on top. rightToLeft places lo at
// the right, so the fill runs from the right edge to the thumb. hot is how far
// the thumb is toward its hover look.
func sliderPaint(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, value, lo, hi float64, rightToLeft bool, hot float32) {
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

	center := sliderThumbX(trackX, trackW, value, lo, hi, rightToLeft)
	if rightToLeft {
		if w := trackX + trackW - center; w > 0 {
			pl.Fill(ui.Rect{X: center, Y: trackY, W: w, H: sliderTrackHeight}, tk.Accent, radius)
		}
	} else if w := center - trackX; w > 0 {
		pl.Fill(ui.Rect{X: trackX, Y: trackY, W: w, H: sliderTrackHeight}, tk.Accent, radius)
	}

	thumb := ui.Rect{
		X: center - inset,
		Y: r.Y + (r.H-sliderThumbSize)/2,
		W: sliderThumbSize,
		H: sliderThumbSize,
	}
	fill, edge := sliderThumbLook(tk, hot)
	pl.Fill(thumb, fill, sliderThumbSize/2)
	pl.Stroke(thumb, edge, sliderThumbSize/2, 1)
}

// sliderThumbLook returns the thumb's fill and outline at hot, how far it is
// toward its hover look: the neutral elevated disc at 0, the accent disc at 1.
func sliderThumbLook(tk *theme.Tokens, hot float32) (fill, edge ui.Color) {
	return theme.Mix(tk.SurfaceRaised, tk.SurfaceOverlay, hot),
		theme.Mix(tk.Border, tk.Accent, hot)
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
