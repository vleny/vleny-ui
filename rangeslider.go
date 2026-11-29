package vlenyui

import (
	"github.com/egoist/mygo/ui"
)

// RangeSliderProps is a range slider's step, name and state. The zero value
// moves continuously by a hundredth of the range.
type RangeSliderProps struct {
	// Step makes the values lo and multiples of Step from it and draws tick
	// marks. Zero leaves the values continuous.
	Step float64
	// Label names the slider for assistive technology; the base appends each
	// knob's role, as in "Price minimum" and "Price maximum".
	Label string
	// Disabled blocks the drag and the keys.
	Disabled bool
}

// RangeSlider sets *low and *high between lo and hi, as a price or confidence
// range. Each knob takes the focus, Tab moves between them, and the arrows,
// Home and End move the focused one; a press on the track moves the nearest
// knob. MyGo owns the two knobs, the drag, the keys, the focus and the
// accessible sliders; the base draws its track and knobs with the compiled
// theme, whose accent is the kit's primary and whose border is the kit's, so
// the kit does not paint a second track.
//
// A nil pointer is a programming error and panics; a pair outside [lo, hi] or
// crossed over is put in order by the base.
func RangeSlider(c *ui.Context, low, high *float64, lo, hi float64, p RangeSliderProps) ui.Element {
	if low == nil || high == nil {
		panic("vlenyui: RangeSlider needs non-nil low and high pointers")
	}
	s := ui.RangeSlider(c, low, high, lo, hi, p.Step).Disabled(p.Disabled)
	if p.Label != "" {
		s.Label(p.Label)
	}
	return s
}
