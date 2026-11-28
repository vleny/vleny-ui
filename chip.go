package uikit

import (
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
	DotColor ui.Color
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
func Chip(c *ui.Context, text string, p ChipProps) ui.Element {
	tk := theme.Of(c)
	b := ui.ButtonBase(c).Height(ChipHeight).PaddingX(ChipPadX).Gap(ChipGap).
		Radius(ChipHeight / 2).AlignItems(ui.Center).Justify(ui.Center).
		Shrink(0).Cursor(ui.CursorPointer).Unselectable().
		Transition(RowTransition).Checked(p.Selected).Disabled(p.Disabled)
	if text != "" {
		b.Label(text)
	}
	bg, border, fg := chipColors(tk, p.Selected, b.Hovered(), b.Pressed(), p.Disabled)
	b.Background(bg).Border(1, border).TextColor(fg)
	b.Children(func() {
		if p.DotColor.A > 0 {
			ui.Box(c).Size(ChipDotSize, ChipDotSize).Radius(ChipDotSize/2).
				Shrink(0).Background(p.DotColor).Border(1, tk.Border).
				AccessHidden(true)
		}
		if p.Icon != nil {
			ui.Icon(c, p.Icon).FontSize(ChipGlyphSize).TextColor(fg).
				Shrink(0).AccessHidden(true)
		}
		if text != "" {
			ui.Text(c, text).FontSize(ControlTextSize).
				FixedLineHeight(ControlTextLine).SingleLine()
		}
	})
	if p.OnClick != nil && b.Clicked() {
		p.OnClick()
	}
	return b
}

// chipColors picks the pill's fill, border and text. Selected keeps the
// spotlight fill under the pointer; a disabled chip drops its outline and text
// instead of keeping a bright state the pointer cannot reach.
func chipColors(tk *theme.Tokens, selected, hovered, pressed, disabled bool) (bg, border, fg ui.Color) {
	if disabled {
		return ui.Transparent, tk.BorderSecondary, tk.TextDisabled
	}
	switch {
	case selected && pressed:
		return tk.Fill, tk.Border, tk.Text
	case selected && hovered:
		return tk.FillSecondary, tk.Border, tk.Text
	case selected:
		return tk.BgSpotlight, tk.Border, tk.Text
	case pressed:
		return tk.Fill, tk.Border, tk.Text
	case hovered:
		return tk.FillSecondary, tk.Border, tk.Text
	}
	return ui.Transparent, tk.Border, tk.TextSecondary
}
