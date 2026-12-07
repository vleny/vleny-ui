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
func TimeField(tm *time.Time, p TimeFieldProps) ui.Element {
	c := ui.Current()
	if tm == nil {
		panic("vlenyui: TimeField needs a non-nil time pointer")
	}
	tk := theme.Of()
	m := inputMetrics(tk)
	if c.Preferences().Pointer == ui.PointerCoarse {
		return timeFieldTouch(tm, p, tk, m)
	}

	// The row keeps the base's box and surface, and grows to the box around
	// it, which takes the width and the height. Each is the other's label, as
	// a Field's caption is its control's: a click on the box, or on the row's
	// padding where no segment sits, focuses the first focusable inside, the
	// hours where the region shows them first. The row keeps the label so its
	// segments keep their names; the box is presentational and takes no place
	// in the accessible tree.
	var in ui.Element
	// TODO(mygo 1.0): .Height(m.height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Row().Style(s.NoShrink(true), s.Height(m.height)).Role(ui.RoleNone)
	box.Children(func() {
		in = ui.TimeInput(tm)
		// TODO(mygo 1.0): .Height(m.height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in = controlBox(in, tk, m, triggerFill(tk, in), tk.Border, tk.TextPrimary).
			Style(s.Height(m.height), s.Grow(1)).Disabled(p.Disabled)
		in = fieldEdge(in, tk, in.FocusVisible(), false)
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
func timeFieldTouch(tm *time.Time, p TimeFieldProps, tk *theme.Tokens, m inputMetric) ui.Element {
	open := detachedState(timeFieldOpenKey{}, func() bool { return false })
	if p.Disabled {
		*open = false
	}
	shown := timeFieldClock(*tm)
	// TODO(mygo 1.0): .Height(m.height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	trig := ui.ButtonBase().Style(s.Height(m.height), s.Gap(selectGap), s.Align(s.Center), s.Cursor(s.CursorPointer)).Disabled(p.Disabled).
		HasPopup(ui.PopupDialog).Expanded(*open)
	name := p.Label
	if name == "" {
		name = shown
	}
	trig.Label(name).Value(shown)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	active := *open || trig.FocusVisible() || trig.Hovered()
	controlBox(trig, tk, m, triggerFill(tk, trig), controlBorder(tk, active), tk.TextPrimary)
	fieldEdge(trig, tk, *open || trig.FocusVisible(), false)
	withWidth(trig, p.Width)
	trig.Children(func() {
		ui.Text(shown).Style(s.SingleLine(true), s.Grow(1))
		selectChevron(tk, selectGlyphSize)
	})
	// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	trig.OnClick(func() {
		*open = !*open
	})
	Popover(trig, open, PopoverProps{Label: p.Label}, func() {
		body := ui.Column().Style(s.Width(popoverMinWidth - 2*popoverPadding))
		body.Children(func() { mobile.TimePicker(tm) })
	})
	return trig
}

// timeFieldClock writes t as the field shows it: the user's hour cycle, the
// language's day periods and digits, as the base's segments do.
func timeFieldClock(t time.Time) string {
	c := ui.Current()
	// TODO(mygo 1.0): c.Region() returns a ui.Reader[i18n.Region] in 1.0: read it with Get in a binding to follow it
	r := c.Region()
	return i18n.FormatDate(r.FormatLocale(c.Locale()), t, i18n.DateOptions{Skeleton: "jm", HourCycle: r.HourCycle})
}
