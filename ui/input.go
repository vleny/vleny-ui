package vlenyui

import (
	s "github.com/egoist/mygo/style"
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
	// Password hides what the input holds, as a password field does. MyGo
	// hides the text only in a single-line input, so it does nothing to a
	// text area.
	Password bool
}

// inputMetric is the single-line input's box.
type inputMetric struct {
	height, padY, padX, radius float32
}

// Input wraps value in the kit's single-line text input. MyGo owns editing,
// input methods, undo, selection and the hover, focus and invalid border
// states; the kit sets the box, its surface and the placeholder tone. With
// Password set, the input hides what it holds. MyGo draws no focus ring on a
// text input: the accent bottom edge is what shows the focus.
func Input(value *string, p InputProps) ui.Element {
	if value == nil {
		panic("vlenyui: Input: nil value")
	}
	tk := theme.Of()
	bg, fg, placeholder := inputLook(tk, p.ReadOnly)
	m := inputMetrics(tk)

	// TODO(mygo 1.0): .Height(m.height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .PlaceholderColor(placeholder) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PlaceholderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	in := controlBox(ui.TextInput(value), tk, m, bg, tk.Border, fg).
		Style(s.Height(m.height), s.PlaceholderColor(placeholder)).
		ReadOnly(p.ReadOnly).Invalid(p.Invalid)
	if p.Password {
		in = in.Password()
	}
	in = fieldEdge(in, tk, in.Focused(), p.Invalid)
	if p.Placeholder != "" {
		in.Placeholder(p.Placeholder)
	}
	return in
}

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// controlTransition fades a control's border and fill as it goes hovered,
// focused, invalid or open. Colors only: a field must not animate its own
// bounds as the focus arrives. WinUI 3 swaps a field's brushes without a
// transition, so this fade is the kit's own softening, and it keeps the fast
// step rather than the button's faster one.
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
func controlBox(e ui.Element, tk *theme.Tokens, m inputMetric, bg, border, fg s.Color) ui.Element {
	return e.Padding(m.padY, m.padX).Radius(m.radius).Background(bg).
		Border(1, border).FontSize(tk.FontSize).TextColor(fg).
		Transition(controlTransition)
}

// inputLook is the surface, text and placeholder tones of a text control: a
// read-only control sits a step back with its text dimmed.
func inputLook(tk *theme.Tokens, readOnly bool) (bg, fg, placeholder s.Color) {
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
func edgeGradient(from, to s.Color, start, end float32) ui.LinearGradient {
	return ui.LinearGradient{From: from, To: to, Angle: 180, Start: start, End: end}
}

// fieldEdgeBottom is the thickness of a field's bottom edge, in DIPs: the
// accent or error rule of a focused or invalid field, and the span the
// default edge gathers to the stronger stroke over. WinUI's
// TextControlElevationBorderBrush measures that span in absolute DIPs, not as
// a fraction of the field.
const fieldEdgeBottom float32 = 2

// fieldEdge paints WinUI's text-field edge: the default stroke around the
// outline, gathering to the stronger stroke along the bottom, with an accent
// (or error) rule there when the field is focused (or invalid). The bottom is
// drawn over the box rather than as a border gradient, whose span is a
// fraction of the field: on a tall text area the accent would climb far up
// the sides, while WinUI's brush covers a fixed two DIPs. MyGo changes only
// the border color on hover and focus, which the drawn edge replaces; the
// field keeps the base's focus ring.
func fieldEdge(e ui.Element, tk *theme.Tokens, focused, invalid bool) ui.Element {
	border := tk.ControlStroke
	if invalid {
		border = tk.Error
	}
	// A flat gradient keeps MyGo's own focus, hover and invalid border colors
	// off the outline, so the kit's tones hold.
	e = e.Border(1, border).BorderLinearGradient(edgeGradient(border, border, 0, 1))
	return e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		bar := ui.Rect{X: r.X, Y: r.Y + r.H - fieldEdgeBottom, W: r.W, H: fieldEdgeBottom}
		p.Clip(r, tk.RadiusSM, func() {
			switch {
			case invalid:
				p.Fill(bar, tk.Error, 0)
			case focused:
				p.Fill(bar, tk.Accent, 0)
			default:
				p.FillGradient(bar, edgeGradient(tk.ControlStroke, tk.ControlStrokeStrong, 0, 1), 0)
			}
		})
	})
}

// triggerFill is a dropdown trigger's fill. A combo box, a select or a picker
// lifts to the hover fill under the pointer, as WinUI's controls do; a text
// field keeps one fill and answers the pointer with its edge alone.
func triggerFill(tk *theme.Tokens, e ui.Element) s.Color {
	switch {
	case e.Pressed():
		return tk.ControlFillPressed
	case e.Hovered():
		return tk.ControlFillHover
	}
	return tk.ControlFill
}

// triggerFillAt is triggerFill from states a caller read already. A Draw
// callback reads them while its element is live, then passes them here.
func triggerFillAt(tk *theme.Tokens, pressed, hovered bool) s.Color {
	switch {
	case pressed:
		return tk.ControlFillPressed
	case hovered:
		return tk.ControlFillHover
	}
	return tk.ControlFill
}

// inputMetrics is the input's box: the inline height, the shared control
// padding and the small corner token.
func inputMetrics(tk *theme.Tokens) inputMetric {
	return inputMetric{InlineHeight, controlPadY, controlPadX, tk.RadiusSM}
}
