package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// colorDot is the small swatch a chip or a tag shows before its text, tying
// the mark to a color used elsewhere. The dot is visual only, hidden from
// assistive technology.
func colorDot(tk *theme.Tokens, col s.Color) ui.Element {
	// TODO(mygo 1.0): .Border(tk.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Size(chipDotSize, chipDotSize).Style(s.Radius(chipDotSize/2), s.NoShrink(true), s.Background(col), s.BorderWidth(1), s.BorderColor(tk.Border)).AccessHidden(true)
}

// leadingGlyph is the icon a chip or a tag shows before its text, sized by the
// family's token and hidden from assistive technology.
func leadingGlyph(svg *ui.SVG, size float32, col s.Color) ui.Element {
	return ui.Icon(svg).Style(s.FontSize(size), s.TextColor(col), s.NoShrink(true)).AccessHidden(true)
}
