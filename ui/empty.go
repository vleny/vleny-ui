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
	tk := theme.Of()
	return ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Gap(emptyGap), s.Align(s.Center), s.MaxWidth(EmptyMaxWidth)).Children(func() {
			// The icon name may come from a saved model, so an unknown one
			// drops the glyph instead of panicking.
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if glyph := iconNamed(p.Icon); glyph != nil {
				// The icon restates the text, so assistive technology skips it.
				// TODO(mygo 1.0): .TextColor(tk.Icon) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Icon(glyph).Size(emptyIconSize, emptyIconSize).
					Style(s.TextColor(tk.Icon)).AccessHidden(true)
			}
			if p.Title != "" {
				// TODO(mygo 1.0): .FontSize(tk.FontSize) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(tk.TextLabel) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(p.Title).Style(s.FontSize(tk.FontSize), s.FixedLineHeight(BodyLine), s.TextColor(tk.TextLabel), s.TextAlign(s.Center))
			}
			if p.Description != "" {
				// TODO(mygo 1.0): .FontSize(tk.FontSizeSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(tk.TextDescription) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(p.Description).Style(s.FontSize(tk.FontSizeSM), s.FixedLineHeight(MetaLine), s.TextColor(tk.TextDescription), s.TextAlign(s.Center))
			}
			if p.Action != nil {
				ui.Row().Style(s.Gap(emptyGap)).Children(p.Action)
			}
		})
	})
}
