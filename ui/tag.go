package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// TagVariant picks a tag's surface. The zero value is an outline, which reads
// as a label on a dense row; a filled tag carries more weight for a status.
type TagVariant int

const (
	TagOutlined TagVariant = iota
	TagFilled
)

// TagProps is a tag's look and content beyond its text. The zero value is an
// outlined neutral tag with no dot, no icon and no remove button.
type TagProps struct {
	Variant TagVariant
	Tone    Tone
	// DotColor draws a small dot before the text. The zero color draws none.
	DotColor s.Color
	// Icon draws a glyph before the text, after the dot. A nil icon draws
	// none.
	Icon *ui.SVG
	// OnRemove runs when the remove button is clicked. The button is drawn
	// only when both OnRemove and RemoveLabel are set: the kit supplies no
	// word of its own.
	OnRemove func()
	// RemoveLabel names the remove button for assistive technology and shows
	// as its tooltip, as "Remove Red". An empty label leaves the button out.
	RemoveLabel string
}

// Tag is a static label: a tone, an optional color dot or icon, and an
// optional remove button. It is not a toggle; use Chip for a pressed state.
//
// MyGo has no tag base, so the kit composes the surface. The remove button is
// a real button, which keeps Space, Enter and the focus; the tag itself adds no
// behavior to the text.
func Tag(text string, p TagProps) ui.Element {
	tk := theme.Of()
	bg, border, fg := tagColors(tk, p.Variant, p.Tone)
	// TODO(mygo 1.0): .Radius(tk.RadiusSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	tag := ui.Row().Style(s.Height(tagHeight), s.Padding(0, tagPadX, 0, tagPadX), s.Gap(tagGap), s.Radius(tk.RadiusSM), s.Align(s.Center), s.NoShrink(true), s.Background(bg), s.BorderWidth(1), s.BorderColor(border))
	tag.Children(func() {
		if p.DotColor.A > 0 {
			colorDot(tk, p.DotColor)
		}
		if p.Icon != nil {
			leadingGlyph(p.Icon, tagGlyphSize, fg)
		}
		// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(badgeSize), s.FixedLineHeight(badgeLine), s.TextColor(fg), s.SingleLine(true))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if tagShowsRemove(p.OnRemove, p.RemoveLabel) {
			remove := StyleActionIcon(ui.ButtonBase(), Icon("x"), ActionIconProps{
				Size:      Small,
				BlockSize: tagRemoveSize,
				GlyphSize: tagRemoveGlyph,
				Title:     p.RemoveLabel,
			})
			// TODO(mygo 1.0): .Shrink is an attribute now: put s.Shrink(…) in the element's Style, given a signal or a function of the state
			remove.Shrink(0)
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if p.OnRemove != nil && remove.Clicked() {
				p.OnRemove()
			}
		}
	})
	return tag
}

// tagShowsRemove reports whether a tag draws its remove button: only a named
// button is drawn, so the kit never adds an unnamed control (L-008).
func tagShowsRemove(onRemove func(), label string) bool {
	return onRemove != nil && label != ""
}

// tagColors picks a tag's fill, border and text. An outline keeps the tone in
// the text and the dot while the surface stays flat; a filled tag borrows the
// message bar's tone pair, as a badge does.
func tagColors(tk *theme.Tokens, variant TagVariant, tone Tone) (bg, border, fg s.Color) {
	if variant == TagFilled {
		bg, fg = toneColorsOf(tk, tone)
		return bg, s.Transparent, fg
	}
	if tone == ToneNeutral {
		return s.Transparent, tk.Border, tk.TextPrimary
	}
	_, fg = toneColorsOf(tk, tone)
	return s.Transparent, tk.Border, fg
}
