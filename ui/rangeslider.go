package vlenyui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// RangeSliderProps is a range slider's step, name and state. The zero value
// moves continuously by a hundredth of the range.
type RangeSliderProps struct {
	// Step makes the values lo and multiples of Step from it and draws tick
	// marks. Zero leaves the values continuous.
	Step float64
	// Label names the slider for assistive technology; the kit appends each
	// knob's role, as in "Price minimum" and "Price maximum".
	Label string
	// Disabled blocks the drag and the keys.
	Disabled bool
}

// RangeSlider sets low and high between lo and hi, as a price or confidence
// range. Each knob takes the focus, Tab moves between them, the arrows, Home
// and End move the focused one, and a press on the track moves the nearest
// knob. MyGo owns the press, the focus and the accessible sliders; the kit
// draws the track, the range, the ticks and both thumbs as Slider draws its
// own, and follows the pointer and the keys itself, so the kit's two sliders
// read as one control.
//
// A nil signal is a programming error and panics; a pair outside [lo, hi] or
// crossed over is put in order as the knobs move.
func RangeSlider(low, high *ui.Signal[float64], lo, hi float64, p RangeSliderProps) ui.Element {
	if low == nil || high == nil {
		panic("vlenyui: RangeSlider needs non-nil low and high signals")
	}
	el := ui.Box().
		Style(s.Height(sliderThumbSize), s.MinWidth(sliderMinWidth)).
		Role(ui.RoleGroup).
		Disabled(p.Disabled)
	if p.Label != "" {
		el.Label(p.Label)
	}
	keyStep := p.Step
	if keyStep <= 0 {
		keyStep = (hi - lo) / 100
	}
	vals := [2]*ui.Signal[float64]{low, high}
	// set moves knob k to v, snapped to the step and held within the other
	// knob, which a step may pass, as the base's own range slider does.
	set := func(k int, v float64) {
		from, to := lo, high.Peek()
		if k == 1 {
			from, to = low.Peek(), hi
		}
		if p.Step > 0 {
			v = snapScrub(v, lo, hi, p.Step)
		} else {
			v = clampRange(v, lo, hi)
		}
		v = max(from, min(v, to))
		if v != vals[k].Peek() {
			vals[k].Set(v)
		}
	}
	// locate returns the value under the pointer at window x, across the
	// track from its start, and from its end right to left, as the box shows
	// under the poses of its ancestors.
	locate := func(wx float32) float64 {
		r := el.Bounds()
		f := (wx - r.X - sliderThumbSize/2) / max(r.W-sliderThumbSize, 1)
		f = max(0, min(f, 1))
		if ui.Current().Direction() == ui.RightToLeft {
			f = 1 - f
		}
		return lo + float64(f)*(hi-lo)
	}
	// The knobs take the track in halves, the low one up to the middle of the
	// two values and the high one from there, so a press anywhere takes the
	// knob nearest to it and Tab moves between the two.
	var knobs [2]ui.Element
	el.Children(func() {
		rail := ui.Box().Style(
			s.Position(s.Absolute),
			s.InsetStart(sliderThumbSize/2), s.InsetEnd(sliderThumbSize/2),
			s.Top(0), s.Height(sliderThumbSize),
		)
		rail.Children(func() {
			for k, role := range [2]string{"minimum", "maximum"} {
				knob := ui.Box().
					Style(s.Position(s.Absolute), s.Top(0), s.Height(sliderThumbSize)).
					Focusable().FocusRing(false).Role(ui.RoleSlider).
					Range(lo, hi, vals[k]).Step(keyStep)
				if p.Label != "" {
					knob.Label(p.Label + " " + role)
				} else {
					knob.Label(role)
				}
				knob.Style(s.Dynamic(func() s.Attr {
					mid := (sliderFraction(low.Get(), lo, hi) + sliderFraction(high.Get(), lo, hi)) / 2
					if k == 0 {
						return s.Of(s.InsetStart(0), s.InsetEnd(s.Percent((1-mid)*100)))
					}
					return s.Of(s.InsetStart(s.Percent(mid*100)), s.InsetEnd(0))
				}))
				// A finger moving a knob sideways moves it, as a Slider does;
				// one moving across the track scrolls what is around it.
				knob.DragAxis(s.Horizontal).OnPointer(func(ev ui.PointerEvent) {
					if ev.Button != 0 && (ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove) {
						return
					}
					if ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove {
						set(k, locate(ev.Window.X))
					}
				})
				knob.OnKey(func(ke ui.KeyEvent) bool {
					if ke.Mods != 0 {
						return false
					}
					from, to := lo, high.Peek()
					if k == 1 {
						from, to = low.Peek(), hi
					}
					rtl := ui.Current().Direction() == ui.RightToLeft
					switch ke.Key {
					case ui.KeyLeft:
						d := -keyStep
						if rtl {
							d = keyStep
						}
						set(k, vals[k].Peek()+d)
					case ui.KeyRight:
						d := keyStep
						if rtl {
							d = -keyStep
						}
						set(k, vals[k].Peek()+d)
					case ui.KeyDown:
						set(k, vals[k].Peek()-keyStep)
					case ui.KeyUp:
						set(k, vals[k].Peek()+keyStep)
					case ui.KeyHome:
						set(k, from)
					case ui.KeyEnd:
						set(k, to)
					default:
						return false
					}
					return true
				})
				knobs[k] = knob
			}
		})
	})
	// The ends the rail leaves: a press there moves the nearer knob, as one
	// on the track does, without taking the focus a knob takes.
	edge := -1
	el.DragAxis(s.Horizontal).OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 && (ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove) {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			v := locate(ev.Window.X)
			edge = 0
			if math.Abs(v-high.Peek()) < math.Abs(v-low.Peek()) {
				edge = 1
			}
			set(edge, v)
		case ui.PointerMove:
			if edge >= 0 {
				set(edge, locate(ev.Window.X))
			}
		case ui.PointerRelease, ui.PointerCancel:
			edge = -1
		}
	})
	stateLow := rangeSliderState(knobs[0])
	stateHigh := rangeSliderState(knobs[1])
	// ringed reports the focus the keyboard gave either knob, which rings the
	// whole track as it rings Slider's.
	ringed := ui.NewMemo(func() bool { return knobs[0].FocusVisible() || knobs[1].FocusVisible() })
	el.Draw(func(pl *ui.Painter, r ui.Rect) {
		rtl := ui.Current().Direction() == ui.RightToLeft
		rangeSliderPaint(pl, r, theme.OfPainter(pl), low.Peek(), high.Peek(), lo, hi, p.Step, rtl,
			choicePointerPaint(pl, stateLow.Peek()), choicePointerPaint(pl, stateHigh.Peek()))
		if ringed.Peek() {
			focusVisual(pl, r, 0)
		}
	})
	// Draw reads the values and the pointer states as it paints, so each
	// asks for a repaint as it moves; the ring follows either knob's focus.
	ui.Effect(func() {
		low.Get()
		high.Get()
		stateLow.Get()
		stateHigh.Get()
		el.Repaint()
	})
	ui.Effect(func() {
		ringed.Get()
		el.Repaint()
	})
	return el
}

// rangeSliderState follows a knob's pointer look as Slider's thumb does: the
// dot grows under the pointer and shrinks while pressed or dragged.
func rangeSliderState(knob ui.Element) *ui.Animated {
	hover, press := choicePointerSignals(knob)
	return sliderPointerState(hover, press)
}

// rangeSliderPaint draws a range slider's track, the range between the two
// knobs in the accent, the ticks under the track, and both thumbs, as
// sliderPaint draws a single slider's, so the two read as one control.
// rightToLeft places lo at the right; stateLow and stateHigh are each thumb's
// pointer state, from 0 at rest through 1 hot to 2 pressed.
func rangeSliderPaint(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, low, high, lo, hi, step float64, rightToLeft bool, stateLow, stateHigh float32) {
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

	x0 := sliderThumbX(trackX, trackW, low, lo, hi, rightToLeft)
	x1 := sliderThumbX(trackX, trackW, high, lo, hi, rightToLeft)
	if from := min(x0, x1); x1 != x0 {
		pl.Fill(ui.Rect{X: from, Y: trackY, W: max(x0, x1) - from, H: sliderTrackHeight}, tk.Accent, radius)
	}
	rangeSliderTicks(pl, trackX, trackW, trackY, x0, x1, lo, hi, step, rightToLeft, tk)

	for _, k := range [2]struct {
		x     float32
		state float32
	}{{x0, stateLow}, {x1, stateHigh}} {
		thumb := ui.Rect{
			X: k.x - inset,
			Y: r.Y + (r.H-sliderThumbSize)/2,
			W: sliderThumbSize,
			H: sliderThumbSize,
		}
		sliderThumbPaint(pl, tk, thumb, k.state)
	}
}

// rangeSliderTicks draws a tick under the track at lo and each later step, as
// sliderTicks does. A tick between the two thumbs, which the range reaches,
// takes the accent; one past them the neutral border tone.
func rangeSliderTicks(pl *ui.Painter, trackX, trackW, trackY, x0, x1 float32, lo, hi, step float64, rightToLeft bool, tk *theme.Tokens) {
	n := sliderTickCount(lo, hi, step)
	if n == 0 {
		return
	}
	from, to := min(x0, x1), max(x0, x1)
	y := trackY + sliderTrackHeight + sliderTickGap
	for k := range n {
		x := sliderTickX(trackX, trackW, k, step, lo, hi, rightToLeft)
		col := tk.Border
		if x >= from && x <= to {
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
