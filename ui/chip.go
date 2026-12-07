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
	tk := theme.Of()
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	b := ui.ButtonBase().Style(s.Height(chipHeight), s.Padding(0, chipPadX, 0, chipPadX), s.Gap(chipGap), s.Radius(chipHeight/2), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer)).Unselectable().
		Transition(RowTransition).Checked(p.Selected).Disabled(p.Disabled)
	if text != "" {
		b.Label(text)
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	bg, border, fg := chipColors(tk, p.Selected, b.Hovered(), b.Pressed(), p.Disabled)
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	b.Background(bg).Border(1, border).TextColor(fg)
	b.Children(func() {
		if p.DotColor.A > 0 {
			colorDot(tk, p.DotColor)
		}
		if p.Icon != nil {
			leadingGlyph(p.Icon, chipGlyphSize, fg)
		}
		if text != "" {
			ui.Text(text).Style(s.FontSize(ControlTextSize), s.FixedLineHeight(ControlTextLine), s.SingleLine(true))
		}
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if p.OnClick != nil && b.Clicked() {
		p.OnClick()
	}
	return b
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
