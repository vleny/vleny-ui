package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// EmptyProps is the content of an empty state. Every string and the icon name
// come from the caller: the kit carries no default copy.
type EmptyProps struct {
	// Icon is an embedded icon name drawn above the title. An empty name draws
	// no icon, and so does a name the set does not have: the props may come
	// from a saved view.
	Icon string
	// Title is the heading. An empty title draws no heading line.
	Title string
	// Description is the line below the title. An empty description draws no
	// line.
	Description string
	// Action builds the bottom content, such as one button. A nil Action
	// draws nothing.
	Action func()
}

// Empty is the state of a region with nothing to show yet: an optional icon, a
// title, a description and an action, stacked and centred. The stack fills the
// width its parent gives it and its content stops at EmptyMaxWidth, so a line
// of guidance does not run across a wide window. It fills its parent, so it
// centres vertically as the only content of a fixed-height or filled region.
// An all-empty Props draws nothing.
func Empty(c *ui.Context, p EmptyProps) ui.Element {
	if p.Icon == "" && p.Title == "" && p.Description == "" && p.Action == nil {
		return ui.Box(c)
	}
	tk := theme.Of(c)
	return ui.Column(c).Fill().Justify(ui.Center).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Gap(EmptyGap).AlignItems(ui.Center).
			MaxWidth(EmptyMaxWidth).Children(func() {
			// The icon name may come from a saved model, so an unknown one
			// drops the glyph instead of panicking.
			if glyph := iconNamed(p.Icon); glyph != nil {
				// The icon restates the text, so assistive technology skips it.
				ui.Icon(c, glyph).Size(EmptyIconSize, EmptyIconSize).
					TextColor(tk.Icon).AccessHidden(true)
			}
			if p.Title != "" {
				ui.Text(c, p.Title).FontSize(tk.FontSize).FixedLineHeight(BodyLine).
					TextColor(tk.TextLabel).TextAlign(ui.Center).Wrap()
			}
			if p.Description != "" {
				ui.Text(c, p.Description).FontSize(tk.FontSizeSM).FixedLineHeight(MetaLine).
					TextColor(tk.TextDescription).TextAlign(ui.Center).Wrap()
			}
			if p.Action != nil {
				ui.Row(c).Gap(EmptyGap).Children(p.Action)
			}
		})
	})
}
