package vlenyui

import (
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
func ToggleButton(c *ui.Context, on *bool, label string, p ToggleButtonProps) ui.Element {
	if on == nil {
		panic("vlenyui: ToggleButton needs a non-nil on pointer")
	}
	tk := theme.Of(c)
	b := StyleButton(c, ui.ToggleBase(c, on), "", ButtonProps{Size: p.Size, Variant: p.Variant})
	if *on {
		bg, fg := toggleButtonFace(tk, p.On, stateOf(b))
		b.Background(bg).TextColor(fg).Border(1, bg).
			BorderStyle(ui.BorderSolid).
			BorderLinearGradient(edgeGradient(bg, bg, 0, 1))
	}
	if p.Icon != nil || label != "" {
		m, _ := buttonSize(tk, p.Size)
		b.Children(func() {
			if p.Icon != nil {
				// The glyph follows the label's step, so an icon and its word
				// share one size.
				ui.Icon(c, p.Icon).FontSize(m.fontSize).Shrink(0).AccessHidden(true)
			}
			if label != "" {
				ui.Text(c, label).SingleLine()
			}
		})
	}
	return b
}

// toggleButtonFace returns the fill and ink a toggle button takes while it is
// on: an accent surface, or the primary ramp when On asks for it. The pointer
// steps the colors as buttonColors does.
func toggleButtonFace(tk *theme.Tokens, on ButtonVariant, s buttonState) (bg, fg ui.Color) {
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
