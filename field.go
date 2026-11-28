package uikit

import (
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
// sets the label color.
func Field(c *ui.Context, p FieldProps, body func()) ui.Element {
	if body == nil {
		body = func() {}
	}
	f := ui.Field(c, p.Label, body)
	if len(fieldMessages(p)) > 0 {
		f.Description(p.Description).Error(p.Error)
	}
	return f.TextColor(theme.Of(c).TextLabel)
}

// fieldMessages returns the helper lines a field shows below its control,
// dropping the empty ones.
func fieldMessages(p FieldProps) []string {
	var msgs []string
	if p.Description != "" {
		msgs = append(msgs, p.Description)
	}
	if p.Error != "" {
		msgs = append(msgs, p.Error)
	}
	return msgs
}
