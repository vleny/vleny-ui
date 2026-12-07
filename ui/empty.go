package vlenyui

import (
	s "github.com/egoist/mygo/style"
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
func Empty(p EmptyProps) ui.Element {
	if p.Icon == "" && p.Title == "" && p.Description == "" && p.Action == nil {
		return ui.Box()
	}
	return ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Gap(emptyGap), s.Align(s.Center), s.MaxWidth(EmptyMaxWidth)).Children(func() {
			// The icon name may come from a saved model, so an unknown one
			// drops the glyph instead of panicking.
			if glyph := iconNamed(p.Icon); glyph != nil {
				// The icon restates the text, so assistive technology skips it.
				ui.Icon(glyph).Style(
					s.Width(emptyIconSize),
					s.Height(emptyIconSize),
					s.TextColor(func() s.Color { return theme.Of().Icon }),
				).AccessHidden(true)
			}
			if p.Title != "" {
				ui.Text(p.Title).Style(
					s.FontSize(func() float32 { return theme.Of().FontSize }),
					s.FixedLineHeight(BodyLine),
					s.TextColor(func() s.Color { return theme.Of().TextLabel }),
					s.TextAlign(s.Center),
				)
			}
			if p.Description != "" {
				ui.Text(p.Description).Style(
					s.FontSize(func() float32 { return theme.Of().FontSizeSM }),
					s.FixedLineHeight(MetaLine),
					s.TextColor(func() s.Color { return theme.Of().TextDescription }),
					s.TextAlign(s.Center),
				)
			}
			if p.Action != nil {
				ui.Row().Style(s.Gap(emptyGap)).Children(p.Action)
			}
		})
	})
}
