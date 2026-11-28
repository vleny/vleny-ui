package uikit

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
		panic("uikit: Slider needs a non-nil value pointer")
	}
	tk := theme.Of(c)
	// The base mirrors the input for right to left but, as the toolkit's
	// coordinate system stays physical, not what Draw paints: read the
	// direction here and place the thumb and the fill from the mirrored
	// fraction.
	rtl := c.Direction() == ui.RightToLeft
	s := ui.SliderBase(c, value, lo, hi).
		Height(SliderThumbSize).MinWidth(SliderMinWidth).
		PaddingX(SliderThumbSize / 2)
	if p.Step > 0 {
		s.Step(p.Step)
	}
	s.Draw(func(pl *ui.Painter, r ui.Rect) {
		sliderPaint(pl, r, tk, *value, lo, hi, rtl)
	})
	return s
}

// sliderPaint draws the track across the padded content box, the filled part
// from the low end to the thumb, and the thumb on top. rightToLeft places lo at
// the right, so the fill runs from the right edge to the thumb.
func sliderPaint(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, value, lo, hi float64, rightToLeft bool) {
	trackW := r.W - SliderThumbSize
	if trackW <= 0 || r.H <= 0 {
		return
	}
	inset := SliderThumbSize / 2
	trackX := r.X + inset
	trackY := r.Y + (r.H-SliderTrackHeight)/2
	radius := SliderTrackHeight / 2

	pl.Fill(ui.Rect{X: trackX, Y: trackY, W: trackW, H: SliderTrackHeight},
		tk.FillTertiary, radius)

	center := sliderThumbX(trackX, trackW, value, lo, hi, rightToLeft)
	if rightToLeft {
		if w := trackX + trackW - center; w > 0 {
			pl.Fill(ui.Rect{X: center, Y: trackY, W: w, H: SliderTrackHeight}, tk.Primary, radius)
		}
	} else if w := center - trackX; w > 0 {
		pl.Fill(ui.Rect{X: trackX, Y: trackY, W: w, H: SliderTrackHeight}, tk.Primary, radius)
	}

	thumb := ui.Rect{
		X: center - inset,
		Y: r.Y + (r.H-SliderThumbSize)/2,
		W: SliderThumbSize,
		H: SliderThumbSize,
	}
	pl.Fill(thumb, tk.BgElevated, SliderThumbSize/2)
	pl.Stroke(thumb, tk.Border, SliderThumbSize/2, 1)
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
