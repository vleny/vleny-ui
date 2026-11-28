package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// TextAreaProps is a text area's placeholder and state. It is InputProps, so
// both controls take the same placeholder and the same read-only and invalid
// flags.
type TextAreaProps = InputProps

const (
	textAreaMinHeight float32 = 80
	// textAreaPadY is 6, one more than the inline control's ControlPadY: a
	// multi-line field starts its text a step further from the top edge.
	// Only the horizontal padding matches the inline control.
	textAreaPadY float32 = 6
)

// textAreaMetric is the multi-line input's box.
type textAreaMetric struct {
	minHeight, padY, padX, radius float32
}

// TextArea wraps value in the kit's multi-line text input. MyGo owns editing,
// scrolling, input methods, undo and the hover, focus and invalid border
// states; the kit sets the box, its surface and the placeholder tone. The
// focus ring is MyGo's theme ring: two DIPs of Info.
func TextArea(c *ui.Context, value *string, p TextAreaProps) ui.Element {
	if value == nil {
		panic("uikit: TextArea: nil value")
	}
	tk := theme.Of(c)
	bg, fg, placeholder := inputLook(tk, p.ReadOnly)
	m := textAreaMetrics(tk)

	ta := ui.TextArea(c, value).MinHeight(m.minHeight).Padding(m.padY, m.padX).
		Radius(m.radius).Background(bg).Border(1, tk.Border).
		FontSize(tk.FontSize).TextColor(fg).PlaceholderColor(placeholder).
		ReadOnly(p.ReadOnly).Invalid(p.Invalid)
	if p.Placeholder != "" {
		ta.Placeholder(p.Placeholder)
	}
	return ta
}

// textAreaMetrics is the text area's box: 80 at the least, 6 by 10 of padding
// and the small corner token.
func textAreaMetrics(tk *theme.Tokens) textAreaMetric {
	return textAreaMetric{textAreaMinHeight, textAreaPadY, ControlPadX, tk.BorderRadiusSM}
}
