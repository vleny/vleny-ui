package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// colorDot is the small swatch a chip or a tag shows before its text, tying
// the mark to a color used elsewhere. The dot is visual only, hidden from
// assistive technology.
func colorDot(c *ui.Context, tk *theme.Tokens, col ui.Color) ui.Element {
	return ui.Box(c).Size(ChipDotSize, ChipDotSize).Radius(ChipDotSize/2).
		Shrink(0).Background(col).Border(1, tk.Border).AccessHidden(true)
}

// leadingGlyph is the icon a chip or a tag shows before its text, sized by the
// family's token and hidden from assistive technology.
func leadingGlyph(c *ui.Context, svg *ui.SVG, size float32, col ui.Color) ui.Element {
	return ui.Icon(c, svg).FontSize(size).TextColor(col).Shrink(0).AccessHidden(true)
}
