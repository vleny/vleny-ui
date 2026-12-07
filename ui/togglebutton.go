package vlenyui

import (
	s "github.com/egoist/mygo/style"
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

// ToggleButton is a button that stays pressed while on, as Bold in an
// editor's toolbar: a click, or Space while it has the focus, flips on and
// OnChange reports the change. The caller owns on; the button only edits it
// through the base, as Checkbox does.
func ToggleButton(on *ui.Signal[bool], label string, p ToggleButtonProps) ui.Element {
	if on == nil {
		panic("vlenyui: ToggleButton needs a non-nil on signal")
	}
	tk := theme.Of()
	b := StyleButton(ui.ToggleBase(on), "", ButtonProps{Size: p.Size, Variant: p.Variant})
	b.Style(toggleButtonLook(on, p.On))
	if p.Icon != nil || label != "" {
		m, _ := buttonSize(tk, p.Size)
		b.Children(func() {
			if p.Icon != nil {
				// The glyph follows the label's step, so an icon and its word
				// share one size.
				ui.Icon(p.Icon).Style(s.FontSize(m.fontSize), s.NoShrink(true)).AccessHidden(true)
			}
			if label != "" {
				ui.Text(label).Style(s.SingleLine(true))
			}
		})
	}
	return b
}

// toggleButtonLook is the on face: an accent surface, or the primary ramp when
// On asks for it, stepping with the pointer as buttonColors does. It applies
// while on holds, over the resting look StyleButton gave.
func toggleButtonLook(on *ui.Signal[bool], variant ButtonVariant) s.Attr {
	return themed(func(tk *theme.Tokens) s.Attr {
		restBG, restFG := toggleButtonFace(tk, variant, buttonRest)
		hoverBG, _ := toggleButtonFace(tk, variant, buttonHover)
		activeBG, _ := toggleButtonFace(tk, variant, buttonActive)
		return s.When(on, s.Of(
			s.Background(restBG), s.TextColor(restFG), s.BorderColor(restBG),
			s.BorderWidth(1), s.BorderStyle(s.Solid),
			ui.BorderGradient(edgeGradient(restBG, restBG, 0, 1)),
			s.Hover(s.Background(hoverBG), ui.BorderGradient(edgeGradient(hoverBG, hoverBG, 0, 1))),
			s.Pressed(s.Background(activeBG), ui.BorderGradient(edgeGradient(activeBG, activeBG, 0, 1))),
		))
	})
}

// toggleButtonFace returns the fill and ink a toggle button takes while it is
// on: an accent surface, or the primary ramp when On asks for it. The pointer
// steps the colors as buttonColors does.
func toggleButtonFace(tk *theme.Tokens, on ButtonVariant, state buttonState) (bg, fg s.Color) {
	if on == Primary {
		bg, _, fg = buttonColors(tk, Primary, state)
		return bg, fg
	}
	switch state {
	case buttonActive:
		return tk.AccentActive, tk.AccentForeground
	case buttonHover:
		return tk.AccentHover, tk.AccentForeground
	}
	return tk.Accent, tk.AccentForeground
}
