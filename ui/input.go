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
func Input(value *ui.Signal[string], p InputProps) ui.Element {
	if value == nil {
		panic("vlenyui: Input: nil value")
	}
	tk := theme.Of()
	bg, fg, placeholder := inputLook(tk, p.ReadOnly)
	m := inputMetrics(tk)

	in := ui.TextInput(value)
	in.ReadOnly(p.ReadOnly)
	if p.Password {
		in.Password(true)
	}
	if p.Placeholder != "" {
		in.Placeholder(p.Placeholder)
	}
	el := in.Element.Invalid(p.Invalid)
	el = controlBox(el, tk, m, bg, tk.Border, fg).
		Style(s.Height(m.height), s.PlaceholderColor(placeholder))
	return fieldEdge(el, tk, false, p.Invalid)
}

// controlTransition fades a control's border and fill as it goes hovered,
// focused, invalid or open. Colors only: a field must not animate its own
// bounds as the focus arrives. WinUI 3 swaps a field's brushes without a
// transition, so this fade is the kit's own softening, and it keeps the fast
// step rather than the button's faster one.
var controlTransition = &ui.Transition{
	Animation: ui.Animation{Duration: MotionFast, Ease: EaseStandard},
	Colors:    true,
}

// controlBox applies the kit's control surface to e: the inset, corner, fill,
// border, type and text tone. Every single-line control builds on this recipe,
// so an input, a select's trigger and a color field line up. The caller sets
// the height, or a minimum for a field that grows. The border fades between
// states, so a control that MyGo brightens on hover or focus does not flash
// while a button beside it eases.
func controlBox(e ui.Element, tk *theme.Tokens, m inputMetric, bg, border, fg s.Color) ui.Element {
	return e.Style(
		s.Padding(m.padY, m.padX), s.Radius(m.radius), s.Background(bg),
		s.BorderWidth(1), s.BorderColor(border), s.FontSize(tk.FontSize), s.TextColor(fg),
		ui.Animate(controlTransition),
	)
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
// field keeps the base's focus ring. The focused argument is kept for callers
// that read it in the old view loop; the edge reads the focus as it paints, so
// it follows the focus without a rebuild.
func fieldEdge(e ui.Element, tk *theme.Tokens, focused, invalid bool) ui.Element {
	return fieldEdgeOpen(e, tk, nil, invalid)
}

// fieldEdgeOpen is fieldEdge for a control that may also be open: the accent
// rule shows while open is true, as a select's trigger keeps it while its
// options show. open may be nil for a control that only has the focus.
func fieldEdgeOpen(e ui.Element, tk *theme.Tokens, open *ui.Signal[bool], invalid bool) ui.Element {
	e = e.Style(s.Dynamic(func() s.Attr {
		tk := theme.Of()
		border := tk.ControlStroke
		if invalid {
			border = tk.Error
		}
		// A flat gradient keeps MyGo's own focus, hover and invalid border
		// colors off the outline, so the kit's tones hold.
		return s.Of(
			s.BorderWidth(1), s.BorderColor(border),
			ui.BorderGradient(edgeGradient(border, border, 0, 1)),
		)
	}))
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tk := theme.Of()
		bar := ui.Rect{X: r.X, Y: r.Y + r.H - fieldEdgeBottom, W: r.W, H: fieldEdgeBottom}
		// The focus is read while the element paints: a Draw callback does not
		// track it, and an expired element of a leaving ghost reports none.
		focused := live(e) && (e.FocusVisible() || e.Focused())
		if open != nil && open.Peek() {
			focused = true
		}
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
	if open != nil {
		ui.Effect(func() {
			open.Get()
			e.Repaint()
		})
	}
	return e
}

// triggerFill is a dropdown trigger's resting fill. A combo box, a select or a
// picker lifts to the hover and pressed fills under the pointer through
// triggerFillStates; the resting draw is the same for all of them.
func triggerFill(tk *theme.Tokens, _ ui.Element) s.Color {
	return tk.ControlFill
}

// triggerFillStates lifts a dropdown trigger to the hover and pressed fills as
// the pointer reaches it. The states carry constants, so they live outside any
// Dynamic.
func triggerFillStates(tk *theme.Tokens) s.Attr {
	return s.Of(
		s.Hover(s.Background(tk.ControlFillHover)),
		s.Pressed(s.Background(tk.ControlFillPressed)),
	)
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
