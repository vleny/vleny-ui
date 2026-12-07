package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// colorDot is the small swatch a chip or a tag shows before its text, tying
// the mark to a color used elsewhere. The dot is visual only, hidden from
// assistive technology. Its hairline reads the theme as it paints.
func colorDot(col s.Color) ui.Element {
	return ui.Box().Style(
		s.Width(chipDotSize), s.Height(chipDotSize), s.Radius(chipDotSize/2),
		s.NoShrink(true), s.Background(col), s.BorderWidth(1),
		s.BorderColor(func() s.Color { return theme.Of().Border }),
	).AccessHidden(true)
}

// leadingGlyph is the icon a chip or a tag shows before its text, sized by the
// family's token and hidden from assistive technology. col may be a token or a
// function, so a tone read from the theme follows it.
func leadingGlyph[V s.ColorValue](svg *ui.SVG, size float32, col V) ui.Element {
	return ui.Icon(svg).Style(s.FontSize(size), s.TextColor(col), s.NoShrink(true)).AccessHidden(true)
}
