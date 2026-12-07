package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ChipProps is a chip's state and content beyond its text. The zero value is
// an unpressed phone-shaped toggle with no dot and no icon.
type ChipProps struct {
	// Selected keeps the pressed fill and reports the state to assistive
	// technology.
	Selected bool
	// Disabled blocks the pointer and the keys. Explain it with DisabledTip.
	Disabled bool
	// DotColor draws a small dot before the text, tying the chip to a color
	// used elsewhere, as a class color on a card. The zero color draws none.
	DotColor s.Color
	// Icon draws a glyph before the text, after the dot. A nil icon draws
	// none.
	Icon *ui.SVG
	// OnClick runs when the chip is clicked. A nil callback leaves the chip
	// inert but still focusable and labeled.
	OnClick func()
}

// Chip is a toggle drawn as a pill: the class filter above a picture wall, a
// tag picker, a set of quick filters. The base owns the button role, Space and
// Enter, the focus and the checked state; the kit owns the pill, its dot and
// its colors. The caller owns Selected and toggles it in OnClick, so a set of
// chips can be driven from one slice.
//
// A selected chip takes the spotlight fill, a resting one only an outline, and
// the pointer steps it up. Empty text draws no text but still leaves the dot
// and icon, so an icon-only chip needs its accessible name from somewhere
// else: pass it through the caller's own label or wrap the chip.
func Chip(text string, p ChipProps) ui.Element {
	b := ui.ButtonBase().Style(
		s.Height(chipHeight),
		s.Padding(0, chipPadX, 0, chipPadX),
		s.Gap(chipGap),
		s.Radius(chipHeight/2),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Cursor(s.CursorPointer),
		RowTransition,
		themed(func(tk *theme.Tokens) s.Attr {
			return chipStyle(tk, p.Selected, p.Disabled)
		}),
	).Unselectable().Checked(p.Selected).Disabled(p.Disabled)
	if text != "" {
		b.Label(text)
	}
	b.Children(func() {
		if p.DotColor.A > 0 {
			colorDot(theme.Of(), p.DotColor)
		}
		if p.Icon != nil {
			// The glyph takes its color from the pill, so it steps with the
			// pointer and the choice as the text does.
			ui.Icon(p.Icon).Style(s.FontSize(chipGlyphSize), s.NoShrink(true)).AccessHidden(true)
		}
		if text != "" {
			ui.Text(text).Style(s.FontSize(ControlTextSize), s.FixedLineHeight(ControlTextLine), s.SingleLine(true))
		}
	})
	if p.OnClick != nil {
		b.OnClick(p.OnClick)
	}
	return b
}

// chipStyle is the pill's fills, border and text in the resting, hovered and
// pressed states. The tokens outside the palette need the theme's values, so
// the whole bundle, states included, is rebuilt in a dynamic binding.
func chipStyle(tk *theme.Tokens, selected, disabled bool) s.Attr {
	restBG, restBorder, restFG := chipColors(tk, selected, false, false, disabled)
	hoverBG, hoverBorder, hoverFG := chipColors(tk, selected, true, false, disabled)
	pressBG, pressBorder, pressFG := chipColors(tk, selected, false, true, disabled)
	return s.Of(
		s.Background(restBG),
		s.BorderWidth(1),
		s.BorderColor(restBorder),
		s.TextColor(restFG),
		s.Hover(s.Background(hoverBG), s.BorderColor(hoverBorder), s.TextColor(hoverFG)),
		s.Pressed(s.Background(pressBG), s.BorderColor(pressBorder), s.TextColor(pressFG)),
	)
}

// chipColors picks the pill's fill, border and text. Selected keeps the
// spotlight fill under the pointer; a disabled chip drops its outline and text
// instead of keeping a bright state the pointer cannot reach.
func chipColors(tk *theme.Tokens, selected, hovered, pressed, disabled bool) (bg, border, fg s.Color) {
	if disabled {
		return s.Transparent, tk.BorderHairline, tk.TextDisabled
	}
	switch {
	case selected && pressed:
		return tk.FillStrong, tk.Border, tk.TextPrimary
	case selected && hovered:
		return tk.FillStrong, tk.Border, tk.TextPrimary
	case selected:
		return tk.SurfaceOverlay, tk.Border, tk.TextPrimary
	case pressed:
		return tk.FillStrong, tk.Border, tk.TextPrimary
	case hovered:
		return tk.FillStrong, tk.Border, tk.TextPrimary
	}
	return s.Transparent, tk.Border, tk.TextSecondary
}
