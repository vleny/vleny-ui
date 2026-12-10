package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// SplitButtonProps is a split button's variant, menu and callbacks. The zero
// value is a default-toned split button with no menu.
type SplitButtonProps struct {
	// Primary fills the button with the primary color, for the main action.
	Primary bool
	// Items are the arrow's menu, in the kit's MenuItemProps shape. An empty
	// list leaves the arrow without a menu.
	Items []MenuItemProps
	// OnPick receives the index in Items of the row chosen; a row with Action
	// reports through its own Action instead. A nil callback reports nothing.
	OnPick func(i int)
	// OnClick runs when the leading segment is clicked.
	OnClick func()
	// Disabled blocks both segments and the menu.
	Disabled bool
	// MoreLabel names the arrow for assistive technology. An empty label
	// leaves MyGo's own word, which the base localizes.
	MoreLabel string
}

// SplitButton is a button joined to an arrow that opens a menu of related
// actions, as Save beside Save As…: the leading segment does label's action,
// and the arrow opens Items. MyGo owns the shared face, the divider, the
// focus and the keys; the kit builds the menu's panel and rows as it does for
// Menu, and reports the choice.
func SplitButton(label string, p SplitButtonProps) ui.Element {
	var parts ui.SplitButtonParts
	if p.Primary {
		parts = ui.PrimarySplitButton(label)
	} else {
		parts = ui.SplitButton(label)
	}
	// MyGo sizes a primary split button's leading segment without its border,
	// so in a window not drawn as active it is a couple of DIPs shorter than
	// a button. The kit's buttons all take their height from the ladder, so
	// pin the group to it and let the stretched segments follow.
	parts.Group.Style(s.Height(buttonHeightMiddle))
	if p.MoreLabel != "" {
		parts.Arrow.Label(p.MoreLabel)
	}
	if len(p.Items) > 0 {
		tk := theme.Snapshot()
		// A menu opened inside a zoomed canvas takes the canvas's scale, its
		// submenus too.
		scale := popupScale(ui.Current())
		open := detachedState(func() bool { return false })
		m := parts.Arrow.MenuBase(open)
		m.Popup(func(panel ui.Element) {
			scalePopup(panel, scale)
			// The base attaches the panel flush to the arrow; the same gap as
			// the popover and the select popup keeps it apart. The layout reads
			// the margin as the gap on the side the panel flips to.
			panel.Style(s.Margin(popoverGap, 0, 0, 0))
			applyPanel(panel, popupMetrics(tk))
			menuRows(tk, m, p.Items, p.OnPick, scale)
		})
	}
	parts.Group.Disabled(p.Disabled)
	if p.OnClick != nil {
		parts.Button.OnClick(p.OnClick)
	}
	return parts.Group
}
