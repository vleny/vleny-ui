package vlenyui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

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
// A finger on a touch screen gets the number keyboard MyGo shows for the
// segment it focuses, so its digits reach the segment as a hardware keyboard's
// do; a tap on the half of the day switches it, a touch screen having no keys
// to.
//
// The focused segment takes the kit's quiet fill and primary text, the same
// recipe as the kit's focused popup rows, instead of the base's accent fill,
// and the separator between the segments takes the tertiary text tone. MyGo
// keeps both styles across format and language changes.
//
// A nil time pointer is a programming error and panics.
func TimeField(tm *ui.Signal[time.Time], p TimeFieldProps) ui.Element {
	if tm == nil {
		panic("vlenyui: TimeField needs a non-nil time pointer")
	}
	tk := theme.Snapshot()
	return timeFieldSegmented(tm, p, tk, inputMetrics(tk))
}

// timeFieldLook is the time field's own tones over the base's look: the
// focused segment takes the kit's quiet fill and primary text, as the kit's
// focused popup rows do, rather than the base's accent fill; the separator
// sits a step back in the tertiary text tone. The roles resolve as the frame
// paints, so both states follow light and dark without a binding.
func timeFieldLook() (focusedBg, focusedFg, separator s.Color) {
	return theme.FillSubtle, theme.TextPrimary, theme.TextTertiary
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
		ti := ui.TimeInput(tm)
		focusedBg, focusedFg, separator := timeFieldLook()
		// MyGo keeps segment and separator styles across the regional format
		// and language rebuilds that remake the segments.
		ti.SegmentStyle(s.Focused(s.Background(focusedBg), s.TextColor(focusedFg)))
		ti.SeparatorStyle(s.TextColor(separator))
		in = ti.Element
		in = controlBox(in, tk, m, controlSurfaceInput).
			Style(s.Height(m.height), s.Grow(1))
		in = in.Style(triggerFillStates()).Disabled(p.Disabled)
		in = fieldEdge(in, tk, false)
		in = withLabel(in, p.Label)
	})
	in.LabelledBy(box)
	box.LabelledBy(in)
	return withWidth(box, p.Width)
}
