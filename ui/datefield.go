package vlenyui

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// DateFieldProps is a date field's name, state and width. The zero value is
// an enabled date field that keeps the base's minimum width.
type DateFieldProps struct {
	// Width sets the field's width in DIPs. Zero keeps the base's minimum
	// width of 130, and the base clamps a narrower Width to it, so a short
	// date never collapses to the pop-up button alone.
	Width float32
	// Disabled blocks the field, its keys and its calendar.
	Disabled bool
	// Label names the field for assistive technology. An empty label leaves
	// the base's name, the date shown.
	Label string
}

// DateField edits *date through MyGo's date input, whose calendar MyGo opens
// on a click, Enter or Space: the arrows move the calendar's cursor, Enter or
// Space picks the day under it, Page Up and Page Down move by months, and
// Escape closes. MyGo owns the calendar, the keys, the focus and the
// accessible pop-up button; the kit gives the field the same box and surface
// as Input, so the two line up in a form. The field is a trigger, like a
// select's: the pointer over it is a hand, and its edge brightens while it is
// hovered or focused. The date is shown in the user's regional format and
// written back keeping its time of day and location.
//
// Known limitation: the calendar's popover keeps MyGo's panel look rather than
// the kit's applyPanel surface. The base builds that popover itself and
// exposes no handle to restyle it, so the kit does not draw a second calendar.
// A nil date pointer is a programming error and panics.
func DateField(c *ui.Context, date *time.Time, p DateFieldProps) ui.Element {
	if date == nil {
		panic("vlenyui: DateField needs a non-nil date pointer")
	}
	tk := theme.Of(c)
	m := inputMetrics(tk)
	f := ui.DateInput(c, date)
	active := f.FocusVisible() || f.Hovered()
	f = controlBox(f, tk, m, triggerFill(tk, f), controlBorder(tk, active), tk.TextPrimary).
		Height(m.height).Cursor(ui.CursorPointer).Disabled(p.Disabled)
	f = fieldEdge(f, tk, f.FocusVisible(), false)
	return withWidth(withLabel(f, p.Label), p.Width)
}
