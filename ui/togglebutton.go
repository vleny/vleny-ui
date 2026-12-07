package vlenyui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ToggleButtonProps is a toggle button's look. The zero value is a default
// surface at the middle size.
type ToggleButtonProps struct {
	// Size is the step on the kit's button ladder.
	Size Size
	// Variant picks the surface the button rests on. On is the variant the
	// button takes while *on is true: Default, Filled and Text rest on
	// Accent while on; Primary rests on the primary ramp. Dashed and Link
	// take the Default on look, since they have no surface of their own to
	// press in.
	Variant ButtonVariant
	// On is the look while the button is on; the zero value Default is the
	// WinUI look, an accent fill.
	On ButtonVariant
	// Icon draws a glyph before the label; nil draws none.
	Icon *ui.SVG
}

// ToggleButton is a button that stays pressed while *on, as Bold in an
// editor's toolbar: a click, or Space while it has the focus, flips *on and
// Changed reports the change in the pass it landed. The caller owns *on; the
// button only edits it through the base, as Checkbox does.
func ToggleButton(on *bool, label string, p ToggleButtonProps) ui.Element {
	if on == nil {
		panic("vlenyui: ToggleButton needs a non-nil on pointer")
	}
	tk := theme.Of()
	b := StyleButton(ui.ToggleBase(on), "", ButtonProps{Size: p.Size, Variant: p.Variant})
	if *on {
		bg, fg := toggleButtonFace(tk, p.On, stateOf(b))
		// TODO(mygo 1.0): a border's gradient is an attribute in 1.0 (ui.BorderGradient(ui.LinearGradient{…}))
		// TODO(mygo 1.0): .BorderStyle is an attribute now: put s.BorderStyle(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(bg).TextColor(fg).Border(1, bg).
			BorderStyle(style.Solid).
			BorderLinearGradient(edgeGradient(bg, bg, 0, 1))
	}
	if p.Icon != nil || label != "" {
		m, _ := buttonSize(tk, p.Size)
		b.Children(func() {
			if p.Icon != nil {
				// The glyph follows the label's step, so an icon and its word
				// share one size.
				// TODO(mygo 1.0): .FontSize(m.fontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Icon(p.Icon).Style(style.FontSize(m.fontSize), style.NoShrink(true)).AccessHidden(true)
			}
			if label != "" {
				ui.Text(label).Style(style.SingleLine(true))
			}
		})
	}
	return b
}

// toggleButtonFace returns the fill and ink a toggle button takes while it is
// on: an accent surface, or the primary ramp when On asks for it. The pointer
// steps the colors as buttonColors does.
func toggleButtonFace(tk *theme.Tokens, on ButtonVariant, s buttonState) (bg, fg style.Color) {
	if on == Primary {
		bg, _, fg = buttonColors(tk, Primary, s)
		return bg, fg
	}
	switch s {
	case buttonActive:
		return tk.AccentActive, tk.AccentForeground
	case buttonHover:
		return tk.AccentHover, tk.AccentForeground
	}
	return tk.Accent, tk.AccentForeground
}
