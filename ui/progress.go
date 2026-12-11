package vlenyui

import (
	"math"
	"reflect"

	s "github.com/egoist/mygo/style"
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
// parent gives, so grow or fill it in a row of its own. value may be a number,
// a function or a signal of one; the fill follows it.
//
// MyGo owns the role and the range: assistive technology sees a progress
// indicator whose value runs from 0 to 1. The kit replaces only the track and
// fill colors, which MyGo exposes through Background and TextColor.
func Progress[V ui.FloatValue](value V, p ProgressProps) ui.Element {
	_, fg := toneColorsOf(p.Tone)
	return ui.ProgressBar(func() float64 { return clampProgress(progressValue(value)) }).Style(
		s.Height(progressHeight),
		s.Radius(progressHeight/2),
		s.Background(theme.FillSubtle), s.TextColor(fg),
	)
}

// progressValue reads one value of v: a number, or what a function, signal,
// memo or async gives. Read inside a binding, it follows the source.
func progressValue[V ui.FloatValue](v V) float64 {
	switch x := any(v).(type) {
	case func() float64:
		return x()
	case *ui.Signal[float64]:
		return x.Get()
	case *ui.Memo[float64]:
		return x.Get()
	case *ui.Async[float64]:
		return x.Get()
	}
	// A number, possibly a named type: the constraint admits ~float32,
	// ~float64 and ~int.
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Float32, reflect.Float64:
		return rv.Float()
	case reflect.Int:
		return float64(rv.Int())
	}
	return 0
}

// progressFollows reports whether v is one of the forms that move: a
// function, signal, memo or async. A plain number is fixed as the element is
// made, so a repaint effect on it would depend on nothing.
func progressFollows[V ui.FloatValue](v V) bool {
	switch any(v).(type) {
	case func() float64, *ui.Signal[float64], *ui.Memo[float64], *ui.Async[float64]:
		return true
	}
	return false
}

// clampProgress keeps value in [0,1]. NaN and infinities fall to an end of the
// bar instead of reaching MyGo's negative, indeterminate mode.
func clampProgress(value float64) float64 {
	switch {
	case math.IsNaN(value), value < 0:
		return 0
	case value > 1:
		return 1
	}
	return value
}
