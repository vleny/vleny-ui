package vlenyui

import (
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"github.com/vleny/vleny-ui/theme"
)

// TimeFieldProps is a time field's name, state and width. The zero value is
// an enabled time field that keeps the base's content width.
type TimeFieldProps struct {
	// Width sets the field's width in DIPs. Zero leaves it sized to its
	// content: the base draws a row of hour, minute and half-day segments.
	Width float32
	// Disabled blocks the field, its keys and its segments.
	Disabled bool
	// Label names the field for assistive technology; the base appends each
	// segment's name, as in "Alarm hours".
	Label string
}

// TimeField edits the time of day of *tm through MyGo's time input, which
// shows the time in the user's hour cycle: its hours, minutes and half of the
// day each take the focus, Up and Down step the one focused round the clock,
// typed digits set it, and Left and Right move between the segments. MyGo
// owns the segments, the keys, the focus and the accessible spin buttons; the
// kit gives the field the same box and surface as Input, so the two line up in
// a form. The date and location of *tm are kept.
//
// A click anywhere in the field's box focuses its first segment, the one Tab
// reaches first: the hours where the region shows them first, else the half of
// the day. MyGo makes only the segments take the focus, so a press on the box's
// padding or between the segments would otherwise clear it; the kit gives the
// box the click, as a Field's caption focuses the control it names.
//
// A touch-first screen gets a trigger showing the time that opens MyGo's wheel
// picker, as a date field opens its calendar. MyGo's time input takes hardware
// keys alone: its segments are no text input, so a tap raises no on-screen
// keyboard and its digits never reach the segments. Until the base takes text
// there, the kit keeps the field usable with fingers.
//
// Known limitation: the base paints the focused segment with its accent fill,
// a light background under dark text, and exposes no handle to the segments,
// so the kit cannot restyle them.
//
// A nil time pointer is a programming error and panics.
func TimeField(tm *ui.Signal[time.Time], p TimeFieldProps) ui.Element {
	if tm == nil {
		panic("vlenyui: TimeField needs a non-nil time pointer")
	}
	c := ui.Current()
	tk := theme.Of()
	m := inputMetrics(tk)
	// The touch-first field and the segmented field are different controls;
	// the pointer preference picks one, and a change of it (the desktop
	// setting, or a test) rebuilds the choice. The field Dynamic builds dies
	// with its pass, so the element handed back wraps it: the wrapper outlives
	// those passes, and the control inside keeps the focus, the open picker and
	// its interaction as before.
	wrap := ui.Box().Style(
		s.NoShrink(true),
		s.Height(m.height),
	)
	wrap = withWidth(wrap, p.Width)
	wrap.Children(func() {
		ui.Dynamic(func() {
			if c.Preferences().Pointer == ui.PointerCoarse {
				timeFieldTouch(c, tm, p, tk, m)
				return
			}
			timeFieldSegmented(tm, p, tk, m)
		})
	})
	return wrap
}

// timeFieldSegmented is the pointer-first field: MyGo's segmented time input,
// in the kit's control box. The row keeps the base's box and surface, and
// grows to the box around it, which takes the width and the height. Each is
// the other's label, as a Field's caption is its control's: a click on the
// box, or on the row's padding where no segment sits, focuses the first
// focusable inside, the hours where the region shows them first. The row
// keeps the label so its segments keep their names; the box is presentational
// and takes no place in the accessible tree.
func timeFieldSegmented(tm *ui.Signal[time.Time], p TimeFieldProps, tk *theme.Tokens, m inputMetric) ui.Element {
	var in ui.Element
	box := ui.Row().Style(s.NoShrink(true), s.Height(m.height)).Role(ui.RoleNone)
	box.Children(func() {
		in = ui.TimeInput(tm)
		in = controlBox(in, tk, m, controlSurfaceRaised).
			Style(s.Height(m.height), s.Grow(1))
		in = in.Style(triggerFillStates()).Disabled(p.Disabled)
		in = fieldEdge(in, tk, false)
		in = withLabel(in, p.Label)
	})
	in.LabelledBy(box)
	box.LabelledBy(in)
	return withWidth(box, p.Width)
}

// timeFieldOpenKey keys the touch field's open state.
type timeFieldOpenKey struct{}

// timeFieldTouch is the touch-first field: a trigger showing the time, opening
// MyGo's wheel picker. The trigger takes the field's box, width and name, so it
// lines up with the segmented field a mouse gets.
func timeFieldTouch(c *ui.Context, tm *ui.Signal[time.Time], p TimeFieldProps, tk *theme.Tokens, m inputMetric) ui.Element {
	open := detachedState(timeFieldOpenKey{}, func() bool { return false })
	shown := timeFieldClock(c, tm)
	trig := ui.ButtonBase().Style(s.Height(m.height), s.Gap(selectGap), s.Align(s.Center), s.Cursor(s.CursorPointer)).Disabled(p.Disabled).
		HasPopup(ui.PopupDialog).Expanded(open)
	name := func() string {
		if p.Label != "" {
			return p.Label
		}
		return shown()
	}
	trig.Label(name).Value(shown)
	controlBox(trig, tk, m, controlSurfaceRaised)
	trig.Style(triggerFillStates())
	fieldEdgeOpen(trig, tk, open, false)
	withWidth(trig, p.Width)
	trig.Children(func() {
		ui.Text(shown).Style(s.SingleLine(true), s.Grow(1))
		selectChevron(selectGlyphSize)
	})
	trig.OnClick(func() {
		open.Set(!open.Peek())
	})
	if !p.Disabled {
		ui.PopoverBase(trig, open, func(panel ui.Element) {
			applyPanel(panel, open, popoverMetrics(tk))
			panel.Style(s.Margin(popoverGap, 0, 0, 0))
			if p.Label != "" {
				panel.Label(p.Label)
			}
			panel.Children(func() {
				body := ui.Column().Style(s.Width(popoverMinWidth - 2*popoverPadding))
				body.Children(func() { mobile.TimePicker(tm) })
			})
		})
	}
	return trig
}

// timeFieldClock writes the time as the field shows it: the user's hour cycle,
// the language's day periods and digits, as the base's segments do. The result
// is a binding, so the text follows the time and the region.
func timeFieldClock(c *ui.Context, tm *ui.Signal[time.Time]) func() string {
	return func() string {
		r := c.Region().Get()
		return i18n.FormatDate(r.FormatLocale(c.Locale()), tm.Get(), i18n.DateOptions{Skeleton: "jm", HourCycle: r.HourCycle})
	}
}
