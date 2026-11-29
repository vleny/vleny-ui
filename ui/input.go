package vlenyui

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
		panic("vlenyui: Input: nil value")
	}
	tk := theme.Of(c)
	bg, fg, placeholder := inputLook(tk, p.ReadOnly)
	m := inputMetrics(tk)

	in := controlBox(ui.TextInput(c, value), tk, m, bg, tk.Border, fg).
		Height(m.height).PlaceholderColor(placeholder).
		ReadOnly(p.ReadOnly).Invalid(p.Invalid)
	if p.Placeholder != "" {
		in.Placeholder(p.Placeholder)
	}
	return in
}

// controlTransition fades a control's border and fill as it goes hovered,
// focused, invalid or open, on the button's tempo and curve. Colors only: a
// field must not animate its own bounds as the focus arrives.
var controlTransition = ui.ElementTransition{
	Duration: MotionFast,
	Ease:     EaseStandard,
	Colors:   true,
}

// controlBox applies the kit's control surface to e: the inset, corner, fill,
// border, type and text tone. Every single-line control builds on this recipe,
// so an input, a select's trigger and a color field line up. The caller sets
// the height, or a minimum for a field that grows. The border fades between
// states, so a control that MyGo brightens on hover or focus does not flash
// while a button beside it eases.
func controlBox(e ui.Element, tk *theme.Tokens, m inputMetric, bg, border, fg ui.Color) ui.Element {
	return e.Padding(m.padY, m.padX).Radius(m.radius).Background(bg).
		Border(1, border).FontSize(tk.FontSize).TextColor(fg).
		Transition(controlTransition)
}

// inputLook is the surface, text and placeholder tones of a text control: a
// read-only control sits a step back with its text dimmed.
func inputLook(tk *theme.Tokens, readOnly bool) (bg, fg, placeholder ui.Color) {
	if readOnly {
		return tk.BgContainerSecondary, tk.TextSecondary, tk.TextPlaceholder
	}
	return tk.BgContainer, tk.Text, tk.TextPlaceholder
}

// inputMetrics is the input's box: the inline height, the shared control
// padding and the small corner token.
func inputMetrics(tk *theme.Tokens) inputMetric {
	return inputMetric{InlineHeight, ControlPadY, ControlPadX, tk.BorderRadiusSM}
}
