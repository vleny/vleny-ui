package vlenyui

import (
	"github.com/egoist/mygo/ui"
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
// focus, the keys and the menu; the kit only maps its MenuItemProps onto the
// menu and reports the choice.
//
// Known limitation: the arrow's menu is MyGo's in-window menu, because the
// base builds the arrow as the trigger and exposes no handle to attach the
// kit's Menu panel. It reads the kit's compiled theme, so its colors and type
// match; its panel padding and rows are MyGo's. This is the same kind of limit
// as DateField's calendar.
func SplitButton(c *ui.Context, label string, p SplitButtonProps) ui.Element {
	var parts ui.SplitButtonParts
	if p.Primary {
		parts = ui.PrimarySplitButton(c, label)
	} else {
		parts = ui.SplitButton(c, label)
	}
	// MyGo sizes a primary split button's leading segment without its border,
	// so in a window not drawn as active it is a couple of DIPs shorter than
	// a button. The kit's buttons all take their height from the ladder, so
	// pin the group to it and let the stretched segments follow.
	parts.Group.Height(ButtonHeightMiddle)
	if p.MoreLabel != "" {
		parts.Arrow.Label(p.MoreLabel)
	}
	if len(p.Items) > 0 {
		items, onPick := p.Items, p.OnPick
		parts.Arrow.PopoverMenuButton(func(m *ui.Menu) {
			fillMenu(m, items, onPick)
		})
	}
	parts.Group.Disabled(p.Disabled)
	if p.OnClick != nil && parts.Button.Clicked() {
		p.OnClick()
	}
	return parts.Group
}

// fillMenu maps the kit's rows onto one of MyGo's menus. It runs when the menu
// opens and again after a row is chosen, so the chosen row's Action or the
// caller's onPick runs in the second run; a submenu's rows report only through
// their own Action, since one index cannot name a path (L-016).
func fillMenu(m *ui.Menu, items []MenuItemProps, onPick func(i int)) {
	built := make([]*ui.MenuItem, len(items))
	for i, it := range items {
		switch {
		case it.Separator:
			m.Separator()
		case it.Checkbox:
			item := m.Item(it.Label).Checked(it.Checked).Disabled(it.Disabled)
			if it.Danger {
				item.Danger()
			}
			if it.Shortcut != "" {
				item.Trailing(it.Shortcut)
			}
			built[i] = item
		case len(it.Submenu) > 0:
			sub := it.Submenu
			item := m.Submenu(it.Label, func(sm *ui.Menu) {
				fillMenu(sm, sub, nil)
			})
			item.Disabled(it.Disabled)
			if it.Danger {
				item.Danger()
			}
		default:
			item := m.Item(it.Label).Disabled(it.Disabled)
			if it.Danger {
				item.Danger()
			}
			if it.Shortcut != "" {
				item.Trailing(it.Shortcut)
			}
			built[i] = item
		}
	}
	for i, item := range built {
		if item == nil || !item.Chosen() {
			continue
		}
		if action := items[i].Action; action != nil {
			action()
		} else if onPick != nil {
			onPick(i)
		}
	}
}
