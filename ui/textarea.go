package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// TextAreaProps is a text area's placeholder and state. It is InputProps, so
// both controls take the same placeholder and the same read-only and invalid
// flags.
type TextAreaProps = InputProps

// textAreaMetric is the multi-line input's box.
type textAreaMetric struct {
	minHeight, padY, padX, radius float32
}

// TextArea wraps value in the kit's multi-line text input. MyGo owns editing,
// scrolling, input methods, undo and the hover, focus and invalid border
// states; the kit sets the box, its surface and the placeholder tone. Password
// has no effect on a text area: MyGo hides the text of a single-line input
// only. MyGo draws no focus ring on a text input: the accent bottom edge is
// what shows the focus.
func TextArea(value *string, p TextAreaProps) ui.Element {
	if value == nil {
		panic("vlenyui: TextArea: nil value")
	}
	tk := theme.Of()
	bg, fg, placeholder := inputLook(tk, p.ReadOnly)
	m := textAreaMetrics(tk)
	box := inputMetric{padY: m.padY, padX: m.padX, radius: m.radius}

	// TODO(mygo 1.0): .MinHeight(m.minHeight) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .PlaceholderColor(placeholder) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PlaceholderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ta := controlBox(ui.TextArea(value), tk, box, bg, tk.Border, fg).
		Style(s.MinHeight(m.minHeight), s.PlaceholderColor(placeholder)).
		ReadOnly(p.ReadOnly).Invalid(p.Invalid)
	ta = fieldEdge(ta, tk, ta.Focused(), p.Invalid)
	if p.Placeholder != "" {
		ta.Placeholder(p.Placeholder)
	}
	return ta
}

// textAreaMetrics is the text area's box: 80 at the least, 6 by 10 of padding
// and the small corner token.
func textAreaMetrics(tk *theme.Tokens) textAreaMetric {
	return textAreaMetric{textAreaMinHeight, textAreaPadY, controlPadX, tk.RadiusSM}
}
