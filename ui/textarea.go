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
// what shows the focus. It returns the text area element, so the caller can
// reach MyGo's editing methods.
func TextArea(value *ui.Signal[string], p TextAreaProps) *ui.TextAreaElement {
	if value == nil {
		panic("vlenyui: TextArea: nil value")
	}
	tk := theme.Snapshot()
	m := textAreaMetrics(tk)
	box := inputMetric{padY: m.padY, padX: m.padX, radius: m.radius}

	ta := ui.TextArea(value)
	ta.ReadOnly(p.ReadOnly)
	if p.Placeholder != "" {
		ta.Placeholder(p.Placeholder)
	}
	ta.Element = ta.Element.Invalid(p.Invalid)
	ta.Element = controlBox(ta.Element, tk, box, inputSurface(p.ReadOnly)).
		Style(s.MinHeight(m.minHeight), s.PlaceholderColor(placeholderColor), disabledCursor)
	ta.Element = fieldEdge(ta.Element, tk, p.Invalid)
	return ta
}

// textAreaMetrics is the text area's box: 80 at the least, 6 by 10 of padding
// and the small corner token.
func textAreaMetrics(tk *theme.Tokens) textAreaMetric {
	return textAreaMetric{textAreaMinHeight, textAreaPadY, controlPadX, tk.RadiusSM}
}
