package vlenyui

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ProgressProps is a progress bar's look. The zero value is the neutral tone.
type ProgressProps struct {
	Tone Tone
}

// Progress draws a determinate bar filled to value: the tone's foreground over
// the tertiary fill, half as round as it is high. The value is clamped to
// [0,1]; a negative or NaN value draws an empty bar rather than the kit's
// indeterminate animation. Name it with Label. The bar takes the width its
// parent gives, so grow or fill it in a row of its own.
//
// MyGo owns the role and the range: assistive technology sees a progress
// indicator whose value runs from 0 to 1. The kit replaces only the track and
// fill colors, which MyGo exposes through Background and TextColor.
func Progress(c *ui.Context, value float32, p ProgressProps) ui.Element {
	tk := theme.Of(c)
	_, fg := toneColorsOf(tk, p.Tone)
	return ui.Progress(c, clampProgress(value)).
		Height(ProgressHeight).Radius(ProgressHeight / 2).
		Background(tk.FillTertiary).TextColor(fg)
}

// clampProgress keeps value in [0,1]. NaN and infinities fall to an end of the
// bar instead of reaching MyGo's negative, indeterminate mode.
func clampProgress(value float32) float64 {
	switch {
	case math.IsNaN(float64(value)), value < 0:
		return 0
	case value > 1:
		return 1
	}
	return float64(value)
}
