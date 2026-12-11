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
// input methods, undo, selection and the focus and invalid border states; the
// kit sets the box, its surface, which lifts on hover, and the placeholder
// tone. With Password set, the input hides what it holds. MyGo draws no focus
// ring on a text input: the accent bottom edge is what shows the focus. It
// returns the input element, so the caller can reach MyGo's editing methods.
func Input(value *ui.Signal[string], p InputProps) *ui.TextInputElement {
	if value == nil {
		panic("vlenyui: Input: nil value")
	}
	tk := theme.Snapshot()
	m := inputMetrics(tk)

	in := ui.TextInput(value)
	in.ReadOnly(p.ReadOnly)
	if p.Password {
		in.Password(true)
	}
	if p.Placeholder != "" {
		in.Placeholder(p.Placeholder)
	}
	in.Element = in.Element.Invalid(p.Invalid)
	in.Element = controlBox(in.Element, tk, m, inputSurface(p.ReadOnly)).
		Style(s.Height(m.height), s.PlaceholderColor(placeholderColor), disabledCursor)
	in.Element = fieldEdge(in.Element, tk, p.Invalid)
	return in
}

// controlSurface is the fill a single-line control's box takes. Each kind maps
// to a package role, which resolves as the theme paints.
type controlSurface int

const (
	// controlSurfaceRaised is the shared control fill of a button-like box.
	controlSurfaceRaised controlSurface = iota
	// controlSurfaceInput is a text field's translucent input fill.
	controlSurfaceInput
	// controlSurfaceReadOnly is a read-only text field's flat fill.
	controlSurfaceReadOnly
)

// controlTransition fades a control's border and fill as it goes hovered,
// focused, invalid or open. Colors only: a field must not animate its own
// bounds as the focus arrives. WinUI 3 swaps a field's brushes without a
// transition, so this fade is the kit's own softening, and it keeps the fast
// step rather than the button's faster one.
var controlTransition = &ui.Transition{
	Animation: ui.Animation{Duration: MotionFast, Ease: EaseStandard},
	Colors:    true,
}

// controlShell applies the kit's control surface to e: the corner, fill,
// border, type and text tone, without its inset. A base that reserves padding
// for its own parts, as MyGo's search field does for its magnifier and clear
// button, or lays its content out itself, as its token field does for its
// chips, keeps the padding it set; every other single-line control builds on
// controlBox, which adds the shared inset. The fill lifts on hover, as WinUI's
// text field takes ControlFillColorSecondary as the pointer reaches it, and
// the border fades between states, so a control that MyGo brightens on hover
// or focus does not flash while a button beside it eases.
func controlShell(e ui.Element, tk *theme.Tokens, m inputMetric, kind controlSurface) ui.Element {
	bg, fg := controlLook(kind)
	return e.Style(
		s.Radius(m.radius), s.BorderWidth(1), s.FontSize(theme.BodySize),
		s.Background(bg), s.BorderColor(theme.Border), s.TextColor(fg),
		fieldHoverFill(),
		ui.Animate(controlTransition),
	)
}

// fieldHoverFill is a field's hover fill. WinUI's TextControlBackgroundPointerOver
// is ControlFillColorSecondary, the control fill's hover step, for a text field
// as for a trigger; MyGo leaves a disabled field out of the hover state, so its
// fill stays. The role resolves as the field paints.
func fieldHoverFill() s.Attr {
	return s.Hover(s.Background(theme.ControlFillHover))
}

// controlBox applies controlShell's surface and the shared control inset to e.
// Every single-line control builds on this recipe, so an input, a select's
// trigger and a color field line up. The caller sets the height, or a minimum
// for a field that grows.
func controlBox(e ui.Element, tk *theme.Tokens, m inputMetric, kind controlSurface) ui.Element {
	return controlShell(e, tk, m, kind).Style(s.Padding(m.padY, m.padX))
}

// controlLook is the surface and text of a control of kind. The roles resolve
// as the theme paints.
func controlLook(kind controlSurface) (bg, fg s.Color) {
	switch kind {
	case controlSurfaceInput:
		bg, fg, _ = inputLook(false)
	case controlSurfaceReadOnly:
		bg, fg, _ = inputLook(true)
	default:
		return theme.ControlFill, theme.TextPrimary
	}
	return bg, fg
}

// inputSurface is the fill kind of a text control: editable text sits on the
// input fill, a read-only one on the flatter surface.
func inputSurface(readOnly bool) controlSurface {
	if readOnly {
		return controlSurfaceReadOnly
	}
	return controlSurfaceInput
}

// placeholderColor is a text control's placeholder tone. The role resolves as
// the field paints.
func placeholderColor() s.Color { return theme.TextPlaceholder }

// disabledCursor keeps the arrow over a disabled text field. A disabled
// control takes no pointer input, so the arrow reads as such; MyGo puts the
// text cursor in the input's base style and .Disabled() leaves it in place,
// so the kit overrides it for the disabled state.
var disabledCursor = s.Disabled(s.Cursor(s.CursorDefault))

// inputLook is the surface, text and placeholder tones of a text control: a
// read-only control sits a step back with its text dimmed.
func inputLook(readOnly bool) (bg, fg, placeholder s.Color) {
	if readOnly {
		return theme.Surface, theme.TextSecondary, theme.TextPlaceholder
	}
	return theme.SurfaceInput, theme.TextPrimary, theme.TextPlaceholder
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
// field keeps the base's focus ring. The edge reads the focus as it paints, so
// it follows the focus without a rebuild.
func fieldEdge(e ui.Element, tk *theme.Tokens, invalid bool) ui.Element {
	return fieldEdgeOpen(e, tk, nil, invalid)
}

// fieldEdgeOpen is fieldEdge for a control that may also be open: the accent
// rule shows while open is true, as a select's trigger keeps it while its
// options show. open may be nil for a control that only has the focus.
func fieldEdgeOpen(e ui.Element, tk *theme.Tokens, open *ui.Signal[bool], invalid bool) ui.Element {
	border := theme.ControlStroke
	if invalid {
		border = theme.Error
	}
	e = e.Style(
		s.BorderWidth(1), s.BorderColor(border),
		ui.BorderGradient(edgeGradient(border, border, 0, 1)),
	)
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		bar := ui.Rect{X: r.X, Y: r.Y + r.H - fieldEdgeBottom, W: r.W, H: fieldEdgeBottom}
		// The focus is read while the element paints: a Draw callback does not
		// track it, and an expired element of a leaving ghost reports none.
		focused := live(e) && (e.FocusVisible() || e.Focused())
		if open != nil && open.Peek() {
			focused = true
		}
		p.Clip(r, theme.RadiusSM, func() {
			switch {
			case invalid:
				p.Fill(bar, s.Palette.Danger, 0)
			case focused:
				p.Fill(bar, s.Palette.Accent, 0)
			default:
				p.FillGradient(bar, edgeGradient(s.Palette.Border, s.Palette.BorderStrong, 0, 1), 0)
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

// triggerFillStates lifts a dropdown trigger to the hover and pressed fills as
// the pointer reaches it. The package roles resolve as the theme paints, so the
// states stay constant.
func triggerFillStates() s.Attr {
	return s.Of(
		s.Hover(s.Background(theme.ControlFillHover)),
		s.Pressed(s.Background(theme.ControlFillPressed)),
	)
}

// inputMetrics is the input's box: the inline height, the shared control
// padding and the small corner token.
func inputMetrics(tk *theme.Tokens) inputMetric {
	return inputMetric{InlineHeight, controlPadY, controlPadX, tk.RadiusSM}
}
