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
	in = fieldEdge(in, tk, in.Focused(), p.Invalid)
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
		return tk.Surface, tk.TextSecondary, tk.TextPlaceholder
	}
	return tk.SurfaceInput, tk.TextPrimary, tk.TextPlaceholder
}

// edgeGradient is a control's edge gradient, running down the control: from
// nearer its top to nearer its bottom. MyGo reads ui.LinearGradient's zero
// Angle as pointing up, so an edge that leaves the angle out paints From at
// the bottom and To at the top, which is the wrong way round for every control
// in the kit. Set the direction here instead of relying on the zero value.
func edgeGradient(from, to ui.Color, start, end float32) ui.LinearGradient {
	return ui.LinearGradient{From: from, To: to, Angle: 180, Start: start, End: end}
}

// fieldEdgeStart is where a field's edge begins to gather toward its bottom:
// below this fraction the stroke is the default one. WinUI's
// TextControlElevationBorderBrush paints the last two DIPs.
const fieldEdgeStart float32 = 0.72

// fieldEdge paints WinUI's text-field edge: the default stroke over most of the
// outline, gathering to the stronger stroke at the bottom. A focused field puts
// the accent there instead, and an invalid one the error color, as WinUI's
// focused elevation brush does. MyGo changes only the border color on hover and
// focus, which a gradient overrides; the field therefore sets its own edge and
// keeps the base's focus ring.
func fieldEdge(e ui.Element, tk *theme.Tokens, focused, invalid bool) ui.Element {
	from, to := tk.ControlStroke, tk.ControlStrokeStrong
	switch {
	case invalid:
		from, to = tk.Error, tk.Error
	case focused:
		to = tk.Accent
	}
	return e.BorderLinearGradient(edgeGradient(from, to, fieldEdgeStart, 1))
}

// triggerFill is a dropdown trigger's fill. A combo box, a select or a picker
// lifts to the hover fill under the pointer, as WinUI's controls do; a text
// field keeps one fill and answers the pointer with its edge alone.
func triggerFill(tk *theme.Tokens, e ui.Element) ui.Color {
	switch {
	case e.Pressed():
		return tk.ControlFillPressed
	case e.Hovered():
		return tk.ControlFillHover
	}
	return tk.ControlFill
}

// inputMetrics is the input's box: the inline height, the shared control
// padding and the small corner token.
func inputMetrics(tk *theme.Tokens) inputMetric {
	return inputMetric{InlineHeight, ControlPadY, ControlPadX, tk.RadiusSM}
}
