package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// FieldProps is a field's visible text. The zero value is a field whose
// control has no caption and no helper line.
type FieldProps struct {
	// Label is the caption above the control. It also names the control for
	// assistive technology; an empty label draws no caption.
	Label string
	// Description is the hint below the control. An empty description draws
	// no line.
	Description string
	// Error adds the error line below the control and marks the control
	// invalid. An empty error leaves the control as it is.
	Error string
}

// Field wraps body in the kit's field: a label above the control, then the
// description and error lines below it. MyGo owns the label's activation,
// the typography of both lines and the control's invalid state; the kit only
// adds colors.
//
// The color cascades to text in body that sets no color of its own. That is
// intended: every kit control sets its own surface and text colors, so the
// cascade reaches only a caller's plain text.
func Field(p FieldProps, body func()) ui.Element {
	if body == nil {
		body = func() {}
	}
	// TODO(mygo 1.0): .TextColor(theme.Of().TextLabel) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Field(p.Label, body).
		Description(p.Description).
		Error(p.Error).
		Style(s.TextColor(theme.Of().TextLabel))
}
