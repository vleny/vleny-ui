package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// InputProps is a text input's placeholder and state. The zero value is an
// editable, valid input with no placeholder.
type InputProps struct {
	// Placeholder shows in the input while its value is empty.
	Placeholder string
	// ReadOnly keeps the text selectable and copyable but not editable.
	ReadOnly bool
	// Invalid draws the border in the error color and marks the value
	// invalid for assistive technology.
	Invalid bool
}

const (
	// 32 high less the 22 line height leaves 5 above and below, which centers
	// the text vertically. This is not an omission from the 4px grid; do not
	// round it to 6.
	inputPadY float32 = 5
	inputPadX float32 = 10
)

// inputMetric is the single-line input's box.
type inputMetric struct {
	height, padY, padX, radius float32
}

// Input wraps value in the kit's single-line text input. MyGo owns editing,
// input methods, undo, selection and the hover, focus and invalid border
// states; the kit sets the box, its surface and the placeholder tone. The
// focus ring is MyGo's theme ring: two DIPs of Info.
func Input(c *ui.Context, value *string, p InputProps) ui.Element {
	if value == nil {
		panic("uikit: Input: nil value")
	}
	tk := theme.Of(c)
	bg, fg, placeholder := inputLook(tk, p.ReadOnly)
	m := inputMetrics(tk)

	in := ui.TextInput(c, value).Height(m.height).Padding(m.padY, m.padX).
		Radius(m.radius).Background(bg).Border(1, tk.Border).
		FontSize(tk.FontSize).TextColor(fg).PlaceholderColor(placeholder).
		ReadOnly(p.ReadOnly).Invalid(p.Invalid)
	if p.Placeholder != "" {
		in.Placeholder(p.Placeholder)
	}
	return in
}

// inputLook is the surface, text and placeholder tones of a text control: a
// read-only control sits a step back with its text dimmed.
func inputLook(tk *theme.Tokens, readOnly bool) (bg, fg, placeholder ui.Color) {
	if readOnly {
		return tk.BgContainerSecondary, tk.TextSecondary, tk.TextPlaceholder
	}
	return tk.BgContainer, tk.Text, tk.TextPlaceholder
}

// inputMetrics is the input's box: the inline height, 5 by 10 of padding and
// the small corner token.
func inputMetrics(tk *theme.Tokens) inputMetric {
	return inputMetric{InlineHeight, inputPadY, inputPadX, tk.BorderRadiusSM}
}
