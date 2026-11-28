package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// PageColumn is the single 720 wide column every project page shares. Each page
// draws its own head, so the column starts with the body. The column is centered
// in the content area and carries a band of empty space under its last row, so
// the final action never sits on the fold.
func PageColumn(c *ui.Context, body func()) {
	ui.Scroll(c).Fill().Children(func() {
		ui.Row(c).FillWidth().Justify(ui.Center).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Padding(PageSidePadding, PageSidePadding,
				PageSidePadding+PageColumnBottomSpace, PageSidePadding).
				Gap(32).Width(PageColumnWidth).MaxWidthPercent(100).Children(body)
		})
	})
}

// RowAction is a quiet button for a section or a settings row.
func RowAction(c *ui.Context, label string) ui.Element {
	return action.Button(c, label, action.ButtonProps{
		Variant: action.Default,
		Size:    theme.Middle,
	}).MinWidth(72)
}

// RowPrimary is the single focus action of a page.
func RowPrimary(c *ui.Context, label string) ui.Element {
	return action.Button(c, label, action.ButtonProps{
		Variant: action.Primary,
		Size:    theme.Middle,
	}).MinWidth(96)
}

// NoteLine is secondary copy: 12/19 muted, wrapping.
func NoteLine(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(ControlTextSize).FixedLineHeight(ControlTextLine).
		TextColor(c.Theme().TextMuted).Wrap()
}

// NoteList is NoteLine split into one rule per item, so several rules read as a
// list instead of a paragraph.
func NoteList(c *ui.Context, lines ...string) ui.Element {
	return NoteListStyled(c, ControlTextSize, ControlTextLine,
		c.Theme().TextMuted, lines...)
}

// NoteListStyled is NoteList at another type step and color. A zero line takes
// one and a half times the size, the height a bare Text would use.
func NoteListStyled(c *ui.Context, size, line float32, col ui.Color, lines ...string) ui.Element {
	tk := c.Theme()
	if line == 0 {
		line = size * 1.5
	}
	dot := float32(4)
	if size >= BodySize {
		dot = 6
	}
	return ui.Column(c).FillWidth().Gap(2).Children(func() {
		for _, text := range lines {
			ui.Row(c).Gap(8).AlignItems(ui.Start).Children(func() {
				ui.Box(c).Size(dot, dot).Radius(dot/2).Background(tk.Border).
					Margin((line-dot)/2, 0, 0, 0)
				ui.Text(c, text).FontSize(size).FixedLineHeight(line).
					TextColor(col).Grow(1).Wrap()
			})
		}
	})
}

// ReasonLine explains, next to a disabled button, what is missing.
func ReasonLine(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(MetaSize).FixedLineHeight(MetaLine).
		TextColor(c.Theme().TextMuted).Wrap()
}
