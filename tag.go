package uikit

import (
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
	DotColor ui.Color
	// Icon draws a glyph before the text, after the dot. A nil icon draws
	// none.
	Icon *ui.SVG
	// OnRemove runs when the remove button is clicked. The button is drawn
	// only when both OnRemove and RemoveLabel are set: the kit supplies no
	// word of its own (L-008).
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
func Tag(c *ui.Context, text string, p TagProps) ui.Element {
	tk := theme.Of(c)
	bg, border, fg := tagColors(tk, p.Variant, p.Tone)
	tag := ui.Row(c).Height(TagHeight).PaddingX(TagPadX).Gap(TagGap).
		Radius(tk.BorderRadiusSM).AlignItems(ui.Center).Shrink(0).
		Background(bg).Border(1, border)
	tag.Children(func() {
		if p.DotColor.A > 0 {
			ui.Box(c).Size(ChipDotSize, ChipDotSize).Radius(ChipDotSize/2).
				Shrink(0).Background(p.DotColor).Border(1, tk.Border).
				AccessHidden(true)
		}
		if p.Icon != nil {
			ui.Icon(c, p.Icon).FontSize(TagGlyphSize).TextColor(fg).
				Shrink(0).AccessHidden(true)
		}
		ui.Text(c, text).FontSize(BadgeSize).FixedLineHeight(BadgeLine).
			TextColor(fg).SingleLine()
		if tagShowsRemove(p.OnRemove, p.RemoveLabel) {
			remove := StyleActionIcon(c, ui.ButtonBase(c), Icon("x"), ActionIconProps{
				Size:      Small,
				BlockSize: TagRemoveSize,
				GlyphSize: TagRemoveGlyph,
				Title:     p.RemoveLabel,
			})
			remove.Shrink(0)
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
func tagColors(tk *theme.Tokens, variant TagVariant, tone Tone) (bg, border, fg ui.Color) {
	if variant == TagFilled {
		bg, fg = toneColorsOf(tk, tone)
		return bg, ui.Transparent, fg
	}
	if tone == ToneNeutral {
		return ui.Transparent, tk.Border, tk.Text
	}
	_, fg = toneColorsOf(tk, tone)
	return ui.Transparent, tk.Border, fg
}
