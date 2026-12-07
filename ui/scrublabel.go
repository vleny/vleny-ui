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
// with, how far the pointer has traveled since, and whether a press is being
// followed, so the release can commit or undo it.
type scrubState struct {
	active bool
	base   float64
	travel float32
}

type scrubStateKey struct{}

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
func ScrubLabel(value *float64, lo, hi, step float64, p ScrubLabelProps) ui.Element {
	if value == nil {
		panic("vlenyui: ScrubLabel needs a non-nil value pointer")
	}
	tk := theme.Of()

	// TODO(mygo 1.0): .Radius(tk.RadiusSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	row := ui.ButtonBase().Style(s.Height(InlineHeight), s.Padding(0, controlPadX, 0, controlPadX), s.Gap(scrubGap), s.Align(s.Center), s.NoShrink(true), s.Radius(tk.RadiusSM)).Unselectable().
		Role(ui.RoleSlider).Transition(RowTransition).Disabled(p.Disabled)
	if !p.Disabled {
		// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
		row.Cursor(s.CursorResizeEW)
	}

	// Follow the pointer before the row is read, so the text, the tones and
	// the accessible value all describe the value the drag just wrote.
	scrubbing := scrubDrag(row, value, lo, hi, step, p)
	text := scrubText(*value, step, p.Format)
	row.Range(lo, hi, *value).Value(text)
	if step > 0 {
		row.Step(step)
	}
	row = withLabel(row, p.Label)

	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	bg, valueFg, captionFg := scrubColors(tk, scrubbing, row.Hovered(), p.Disabled)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	row.Background(bg)
	row.Children(func() {
		if p.Caption != "" {
			// TODO(mygo 1.0): .TextColor(captionFg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(p.Caption).Style(s.FontSize(ControlTextSize), s.FixedLineHeight(ControlTextLine), s.TextColor(captionFg), s.SingleLine(true))
		}
		// TODO(mygo 1.0): .TextColor(valueFg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(ControlTextSize), s.FixedLineHeight(ControlTextLine), s.FontFeatures("tnum"), s.TextColor(valueFg), s.SingleLine(true))
	})

	scrubKeys(row, value, lo, hi, step, p)
	return withWidth(row, p.Width)
}

// scrubColors is the row's fill, the value's tone and the caption's tone: the
// label lifts under the pointer, and the value turns to the accent while a
// press changes it, so the row reads as active without moving.
func scrubColors(tk *theme.Tokens, pressed, hovered, disabled bool) (bg, value, caption s.Color) {
	if disabled {
		return s.Transparent, tk.TextDisabled, tk.TextDisabled
	}
	switch {
	case pressed:
		return tk.Fill, tk.Accent, tk.TextSecondary
	case hovered:
		return tk.FillSubtle, tk.TextPrimary, tk.TextSecondary
	}
	return s.Transparent, tk.TextPrimary, tk.TextSecondary
}

// scrubDrag follows the pointer pressing row and reports whether a press is
// changing the value: each DIP of travel moves it by the range over
// ScrubTravel, Shift scaled down to a tenth, and the travel is taken from the
// value the press began with, so stepping the pointer back returns to it. Only
// the value clamps, never the travel, so past an end the pointer can come back
// and the value turns with it. The gesture stays physical in a right-to-left
// window, as a color area's does: the row shows no axis to mirror.
func scrubDrag(row ui.Element, value *float64, lo, hi, step float64, p ScrubLabelProps) bool {
	c := ui.Current()
	if p.Disabled {
		return false
	}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	st := ui.Local(row, scrubStateKey{}, func() scrubState { return scrubState{} })
	dx, _, held := row.Dragged()
	if held {
		if !st.active {
			st.active, st.base, st.travel = true, *value, 0
		}
		st.travel += dx * scrubScale(c.Modifiers())
		if u := scrubUnit(lo, hi); u > 0 {
			// The travel keeps counting past an end, so stepping back turns the
			// value back exactly where the pointer does, without the pointer
			// having to retrace the overshoot first.
			if next := snapScrub(st.base+float64(st.travel)*u, lo, hi, step); next != *value {
				*value = next
			}
		}
		return true
	}
	if !st.active {
		return false
	}
	dirty := *value != st.base
	st.active = false
	switch {
	case row.PressCanceled():
		// The system took the press away: undo what it began.
		if dirty {
			*value = st.base
		}
	case dirty && p.OnCommit != nil:
		p.OnCommit(*value)
	}
	return false
}

// scrubKeys steps the value from the keyboard, as a slider does: the arrows by
// one step on the side they point to, Page Up and Page Down by ten, and Home
// and End to the ends. A range with no step moves in hundredths of itself. The
// arrows follow the reading direction, so Left lowers the value in a
// right-to-left window.
func scrubKeys(row ui.Element, value *float64, lo, hi, step float64, p ScrubLabelProps) {
	c := ui.Current()
	if p.Disabled {
		return
	}
	keyStep := step
	if keyStep <= 0 {
		keyStep = (hi - lo) / 100
	}
	stepTo := func(v float64) {
		next := snapScrub(v, lo, hi, step)
		if next == *value {
			return
		}
		*value = next
		if p.OnCommit != nil {
			p.OnCommit(next)
		}
	}
	back, forth := ui.KeyLeft, ui.KeyRight
	if c.Direction() == ui.RightToLeft {
		back, forth = forth, back
	}
	row.OnShortcut(0, back, func() { stepTo(*value - keyStep) })
	row.OnShortcut(0, forth, func() { stepTo(*value + keyStep) })
	row.OnShortcut(0, ui.KeyPageDown, func() { stepTo(*value - keyStep*scrubPageSteps) })
	row.OnShortcut(0, ui.KeyPageUp, func() { stepTo(*value + keyStep*scrubPageSteps) })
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
