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
	tag := ui.Row().Style(
		s.Height(tagHeight),
		s.Padding(0, tagPadX, 0, tagPadX),
		s.Gap(tagGap),
		s.Align(s.Center),
		s.NoShrink(true),
		s.BorderWidth(1),
		themed(func(tk *theme.Tokens) s.Attr {
			bg, border, _ := tagColors(tk, p.Variant, p.Tone)
			return s.Of(s.Radius(tk.RadiusSM), s.Background(bg), s.BorderColor(border))
		}),
	)
	tag.Children(func() {
		if p.DotColor.A > 0 {
			colorDot(p.DotColor)
		}
		if p.Icon != nil {
			leadingGlyph(p.Icon, tagGlyphSize, func() s.Color {
				_, _, c := tagColors(theme.Of(), p.Variant, p.Tone)
				return c
			})
		}
		ui.Text(text).Style(
			s.FontSize(badgeSize),
			s.FixedLineHeight(badgeLine),
			s.TextColor(func() s.Color {
				_, _, c := tagColors(theme.Of(), p.Variant, p.Tone)
				return c
			}),
			s.SingleLine(true),
		)
		if tagShowsRemove(p.OnRemove, p.RemoveLabel) {
			remove := StyleActionIcon(ui.ButtonBase(), Icon("x"), ActionIconProps{
				Size:      Small,
				BlockSize: tagRemoveSize,
				GlyphSize: tagRemoveGlyph,
				Title:     p.RemoveLabel,
			}).Style(s.NoShrink(true))
			remove.OnClick(p.OnRemove)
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
