package uikit

import (
	"time"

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
// Known limitation: the base paints the focused segment with its accent fill,
// a light background under dark text, and exposes no handle to the segments,
// so the kit cannot restyle them.
//
// A nil time pointer is a programming error and panics.
func TimeField(c *ui.Context, tm *time.Time, p TimeFieldProps) ui.Element {
	if tm == nil {
		panic("uikit: TimeField needs a non-nil time pointer")
	}
	tk := theme.Of(c)
	m := inputMetrics(tk)
	f := ui.TimeInput(c, tm).
		Height(m.height).Padding(m.padY, m.padX).Radius(m.radius).
		Background(tk.BgContainer).Border(1, tk.Border).
		FontSize(tk.FontSize).TextColor(tk.Text).
		Disabled(p.Disabled)
	if p.Label != "" {
		f.Label(p.Label)
	}
	if p.Width > 0 {
		f.Width(p.Width)
	}
	return f
}
