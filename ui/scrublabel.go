package vlenyui

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ScrubLabelProps is a scrub label's text, format and state. The zero value is
// an enabled label that shows the value alone, formatted as a plain number.
type ScrubLabelProps struct {
	// Caption is the visible word before the value, as "Opacity". An empty
	// caption draws the value alone.
	Caption string
	// Label names the control for assistive technology. An empty label leaves
	// the caption and the value as its name.
	Label string
	// Format renders a value as the text shown, for units the caller owns. Nil
	// renders a plain number with as many decimals as Step asks for.
	Format func(float64) string
	// Width sets the row in DIPs. Zero sizes it to its content.
	Width float32
	// Disabled blocks the pointer and the keys. Explain it with DisabledTip.
	Disabled bool
	// OnCommit reports the value once the user is done changing it: the
	// pointer let go, or a key stepped it. Nil is fine.
	OnCommit func(float64)
}

// scrubState is what a label keeps across a press: the value the press began
// with, how far the pointer has traveled since, where it was last seen, and
// whether a press is being followed, so the release can commit or undo it.
type scrubState struct {
	active bool
	base   float64
	travel float32
	lastX  float32
}

// ScrubLabel edits *value between lo and hi as design tools do: the label
// reads a caption and the value, and the pointer pressed on it and moved
// sideways raises or lowers the value, one full range over ScrubTravel DIPs.
// Shift divides that travel by ten for fine adjustment. The arrows step by
// step, Page Up and Page Down by ten steps, and Home and End jump to the ends
// while the label has the focus; assistive technology reads it as a slider of
// that range. MyGo owns the focus, the press, the drag deltas and the
// accessible range; the kit draws the row, formats the value and writes it.
//
// A press that the system cancels puts the value back where the press found
// it. A value outside [lo, hi] is kept until the user changes it, then
// clamped. A zero Step keeps the value continuous, kept to three decimals;
// step is the spacing of the values, measured from lo.
//
// A nil value pointer is a programming error and panics.
func ScrubLabel(value *ui.Signal[float64], lo, hi, step float64, p ScrubLabelProps) ui.Element {
	if value == nil {
		panic("vlenyui: ScrubLabel needs a non-nil value pointer")
	}
	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)

	row := ui.ButtonBase().Style(s.Height(InlineHeight), s.Padding(0, controlPadX, 0, controlPadX), s.Gap(scrubGap), s.Align(s.Center), s.NoShrink(true), s.Radius(theme.RadiusSM)).
		Role(ui.RoleSlider).Style(RowTransition).Disabled(p.Disabled)
	if !p.Disabled {
		row = row.Style(s.Cursor(s.CursorResizeEW))
	}

	scrubDrag(row, value, lo, hi, step, p)
	row.Range(lo, hi, value).Value(func() string { return scrubText(value.Get(), step, p.Format) })
	if step > 0 {
		row.Step(step)
	}
	row = withLabel(row, p.Label)

	row.OnHover(func(in bool) { hovered.Set(in) })
	row.OnPress(func(down bool) {
		if !p.Disabled {
			pressed.Set(down)
		}
	})
	// The fill and the two tones follow the pointer and the press without a
	// rebuild, on the row transition's colors.
	row.Style(s.Dynamic(func() s.Attr {
		bg, _, _ := scrubColors(pressed.Get(), hovered.Get(), p.Disabled)
		return s.Background(bg)
	}))
	row.Children(func() {
		if p.Caption != "" {
			ui.Text(p.Caption).Style(
				s.FontSize(ControlTextSize), s.FixedLineHeight(ControlTextLine), s.SingleLine(true),
				s.TextColor(func() s.Color {
					_, _, caption := scrubColors(pressed.Get(), hovered.Get(), p.Disabled)
					return caption
				}),
			)
		}
		ui.Text(func() string { return scrubText(value.Get(), step, p.Format) }).Style(
			s.FontSize(ControlTextSize), s.FixedLineHeight(ControlTextLine), s.FontFeatures("tnum"), s.SingleLine(true),
			s.TextColor(func() s.Color {
				_, fg, _ := scrubColors(pressed.Get(), hovered.Get(), p.Disabled)
				return fg
			}),
		)
	})

	scrubKeys(row, value, lo, hi, step, p)
	return withWidth(row, p.Width)
}

// scrubColors is the row's fill, the value's tone and the caption's tone: the
// label lifts under the pointer, and the value turns to the accent while a
// press changes it, so the row reads as active without moving.
func scrubColors(pressed, hovered, disabled bool) (bg, value, caption s.Color) {
	if disabled {
		return s.Transparent, theme.TextDisabled, theme.TextDisabled
	}
	switch {
	case pressed:
		return theme.Fill, theme.Accent, theme.TextSecondary
	case hovered:
		return theme.FillSubtle, theme.TextPrimary, theme.TextSecondary
	}
	return s.Transparent, theme.TextPrimary, theme.TextSecondary
}

// scrubDrag follows the pointer pressing row: each DIP of travel moves the
// value by the range over ScrubTravel, Shift scaled down to a tenth, and the
// travel is taken from the value the press began with, so stepping the pointer
// back returns to it. Only the value clamps, never the travel, so past an end
// the pointer can come back and the value turns with it. The gesture stays
// physical in a right-to-left window, as a color area's does: the row shows no
// axis to mirror.
func scrubDrag(row ui.Element, value *ui.Signal[float64], lo, hi, step float64, p ScrubLabelProps) {
	if p.Disabled {
		return
	}
	st := detachedState(func() scrubState { return scrubState{} })
	// A finger dragging the row sideways scrubs the value, as a Slider does;
	// one dragging it across scrolls what is around it.
	row.DragAxis(s.Horizontal).OnPointer(func(ev ui.PointerEvent) {
		s := st.Peek()
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			s.active, s.base, s.travel, s.lastX = true, value.Peek(), 0, ev.X
			st.Set(s)
		case ui.PointerMove:
			if !s.active {
				return
			}
			s.travel += (ev.X - s.lastX) * scrubScale(ev.Mods)
			s.lastX = ev.X
			st.Set(s)
			if u := scrubUnit(lo, hi); u > 0 {
				// The travel keeps counting past an end, so stepping back
				// turns the value back exactly where the pointer does, without
				// the pointer having to retrace the overshoot first.
				if next := snapScrub(s.base+float64(s.travel)*u, lo, hi, step); next != value.Peek() {
					value.Set(next)
				}
			}
		case ui.PointerRelease:
			if !s.active {
				return
			}
			s.active = false
			st.Set(s)
			if dirty := value.Peek() != s.base; dirty && p.OnCommit != nil {
				p.OnCommit(value.Peek())
			}
		case ui.PointerCancel:
			if !s.active {
				return
			}
			s.active = false
			st.Set(s)
			// The system took the press away: undo what it began.
			if value.Peek() != s.base {
				value.Set(s.base)
			}
		}
	})
}

// scrubKeys steps the value from the keyboard, as a slider does: the arrows by
// one step on the side they point to, Page Up and Page Down by ten, and Home
// and End to the ends. A range with no step moves in hundredths of itself. The
// arrows follow the reading direction, so Left lowers the value in a
// right-to-left window.
func scrubKeys(row ui.Element, value *ui.Signal[float64], lo, hi, step float64, p ScrubLabelProps) {
	if p.Disabled {
		return
	}
	keyStep := step
	if keyStep <= 0 {
		keyStep = (hi - lo) / 100
	}
	stepTo := func(v float64) {
		next := snapScrub(v, lo, hi, step)
		if next == value.Peek() {
			return
		}
		value.Set(next)
		if p.OnCommit != nil {
			p.OnCommit(next)
		}
	}
	// The arrows follow the reading direction, resolved as the key is
	// pressed: Left lowers the value left to right, and raises it right to
	// left.
	stepBy := func(sign float64) {
		if ui.Current().Direction() == ui.RightToLeft {
			sign = -sign
		}
		stepTo(value.Peek() + sign*keyStep)
	}
	row.OnShortcut(0, ui.KeyLeft, func() { stepBy(-1) })
	row.OnShortcut(0, ui.KeyRight, func() { stepBy(1) })
	row.OnShortcut(0, ui.KeyPageDown, func() { stepTo(value.Peek() - keyStep*scrubPageSteps) })
	row.OnShortcut(0, ui.KeyPageUp, func() { stepTo(value.Peek() + keyStep*scrubPageSteps) })
	row.OnShortcut(0, ui.KeyHome, func() { stepTo(lo) })
	row.OnShortcut(0, ui.KeyEnd, func() { stepTo(hi) })
}

// scrubScale is what the pointer's travel counts for with mods held: a tenth
// with Shift, so a fine adjustment needs the same hand at a tenth of the pace.
// The Tester and the desktop report the keys held on a move, so the scale
// follows a Shift pressed or let go in the middle of a drag.
func scrubScale(mods ui.Modifiers) float32 {
	if mods&ui.Shift != 0 {
		return scrubFineFactor
	}
	return 1
}

// scrubUnit is how much value one DIP of pointer travel changes: the range
// spread over ScrubTravel, so ranges of every width feel alike. An empty or
// inverted range has no unit and takes no drag.
func scrubUnit(lo, hi float64) float64 {
	if hi <= lo {
		return 0
	}
	return (hi - lo) / float64(ScrubTravel)
}

// snapScrub keeps v inside [lo, hi] and, with a step, on a multiple of it from
// lo. The snapped value is rounded to the step's own decimals, so a tenth of a
// unit does not carry the noise of a binary fraction. A zero step keeps v
// continuous, to a thousandth.
func snapScrub(v, lo, hi, step float64) float64 {
	v = clampRange(v, lo, hi)
	if step <= 0 {
		return math.Round(v*1000) / 1000
	}
	dec := stepDecimals(step)
	v = lo + math.Round((v-lo)/step)*step
	if dec < 9 {
		p := math.Pow(10, float64(dec))
		v = math.Round(v*p) / p
	}
	return clampRange(v, lo, hi)
}

// scrubText renders v: the caller's format, or a plain number with as many
// decimals as step asks for, none of them carried by a binary fraction.
func scrubText(v, step float64, format func(float64) string) string {
	if format != nil {
		return format(v)
	}
	if step <= 0 {
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return strconv.FormatFloat(v, 'f', stepDecimals(step), 64)
}

// stepDecimals is how many decimals a step needs to be written exactly, up to
// nine. A step written finer than that keeps all nine.
func stepDecimals(step float64) int {
	for d := range 9 {
		p := math.Pow(10, float64(d))
		if math.Abs(step*p-math.Round(step*p)) < 1e-9 {
			return d
		}
	}
	return 9
}
