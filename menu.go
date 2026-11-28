package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// MenuItemProps is one row of a Menu. Label is what the row shows and the name
// assistive technology reads; Shortcut is the key text shown at its end, for a
// shortcut the caller handles itself. The zero value is an enabled, unchecked
// row without a shortcut.
type MenuItemProps struct {
	Label    string
	Shortcut string
	// Danger draws the row in the error color, for an action that deletes or
	// discards. State what it does in Label too: the color alone tells no one
	// using assistive technology.
	Danger bool
	// Disabled leaves the row out of the keys' way and the pointer's, and the
	// base dims it.
	Disabled bool
	// Checked shows the row as a checked check box item, with a mark. An
	// unchecked item is a plain row: the struct cannot tell a check box that
	// is off from an action.
	Checked bool
	// Separator draws a rule in place of the row; the other fields are
	// ignored. The rows after it keep their places in the slice, so onPick
	// reports the index the item was passed with.
	Separator bool
}

// Menu is a menu over items, showing while *open is true. MyGo owns the
// trigger's focus, the keys, Escape, the press outside and the accessible menu
// button and items; the kit owns the panel's raised surface and the rows'
// look. onPick receives the index in items of the row chosen, and MyGo closes
// the menu; a nil onPick reports nothing. An empty items list draws an empty
// panel.
//
// The returned element is the trigger without a look or content: give it its
// label or icon, as with StyleButton or StyleActionIcon.
//
//	trig := Menu(c, &app.menuOpen, items, app.pick)
//	StyleButton(c, trig, "Actions", ButtonProps{})
//
// MenuButton is the same for a labelled button that holds its own open state.
func Menu(c *ui.Context, open *bool, items []MenuItemProps, onPick func(i int)) ui.Element {
	if open == nil {
		panic("uikit: Menu needs a non-nil open pointer")
	}
	tk := theme.Of(c)
	m := ui.MenuBase(c, open)
	m.Popup(func(panel ui.Element) {
		// The base attaches the panel flush to the trigger; the same gap as
		// the popover and the select popup keeps it apart. The layout reads
		// the margin as the gap on the side the panel flips to.
		panel.Margin(PopoverGap, 0, 0, 0)
		applyPanel(panel, tk, popupMetrics(tk))
		menuRows(c, tk, m, items, onPick)
	})
	return m.Trigger
}

// menuRows builds the rows of a menu. When a row is checked, the others reserve
// the mark's room so that every label starts at the same edge.
func menuRows(c *ui.Context, tk *theme.Tokens, m ui.MenuParts, items []MenuItemProps, onPick func(int)) {
	marked := false
	for _, it := range items {
		if it.Checked {
			marked = true
			break
		}
	}
	for i, it := range items {
		if it.Separator {
			menuSeparator(c)
			continue
		}
		menuRow(c, tk, m, it, i, marked, onPick)
	}
}

// menuRow builds one row. The row the pointer or the keys are on takes the
// tertiary fill; a checked one keeps a mark at its start, and a shortcut sits
// at its end.
func menuRow(c *ui.Context, tk *theme.Tokens, m ui.MenuParts, p MenuItemProps, i int, marked bool, onPick func(int)) {
	var row ui.Element
	if p.Checked {
		row = m.CheckItem(true)
	} else {
		row = m.Item()
	}
	fg := menuItemColor(tk, p)
	row.Padding(MenuItemPadY, MenuItemPadX).Radius(tk.BorderRadiusSM).
		Gap(MenuItemGap).AlignItems(ui.Center).FontSize(tk.FontSize).
		Background(menuItemFill(tk, p, row.Highlighted())).
		TextColor(fg).Label(p.Label).Disabled(p.Disabled)
	row.Children(func() {
		switch {
		case p.Checked:
			ui.Icon(c, Icon("check")).Size(MenuGlyphSize, MenuGlyphSize).
				TextColor(fg).Shrink(0).AccessHidden(true)
		case marked:
			ui.Box(c).Size(MenuGlyphSize, MenuGlyphSize).Shrink(0).AccessHidden(true)
		}
		ui.Text(c, p.Label).SingleLine().Grow(1)
		if p.Shortcut != "" {
			// The shortcut is a hint, not the row's name: keep it out of what
			// assistive technology reads for the row.
			ui.Text(c, p.Shortcut).SingleLine().FontSize(tk.FontSizeSM).
				TextColor(tk.TextTertiary).Shrink(0).AccessHidden(true)
		}
	})
	if row.Clicked() && !p.Disabled && onPick != nil {
		onPick(i)
	}
}

// menuSeparator draws the rule between two rows, with air above and below it.
func menuSeparator(c *ui.Context) {
	ui.Box(c).Height(1).FillWidth().Shrink(0).
		Margin(MenuSeparatorGap, 0).Background(c.Theme().Border)
}

// menuItemColor is a row's text: the error color for a danger row, else the
// body color. A disabled row keeps it, and the base dims the whole row.
func menuItemColor(tk *theme.Tokens, p MenuItemProps) ui.Color {
	if p.Danger {
		return tk.Error
	}
	return tk.Text
}

// menuItemFill is a row's background: the tertiary fill while the pointer or
// the keys are on it, and none otherwise. A disabled row is never highlighted.
func menuItemFill(tk *theme.Tokens, p MenuItemProps, highlighted bool) ui.Color {
	if highlighted && !p.Disabled {
		return tk.FillTertiary
	}
	return ui.Transparent
}

// menuOpenState keys a menu button's own open state.
type menuOpenState struct{}

// MenuButton is a button labelled label opening a menu over items, which it
// opens and closes itself. It is Menu with a styled trigger and a chevron, for
// a caller that does not hold the open state; a caller that does, or wants
// another trigger, uses Menu.
func MenuButton(c *ui.Context, label string, items []MenuItemProps, onPick func(i int)) ui.Element {
	tk := theme.Of(c)
	// The open state lives on a zero-size box built before the trigger:
	// MenuBase needs its pointer before the trigger exists.
	state := ui.Box(c).Size(0, 0).Shrink(0)
	open := ui.Local(state, menuOpenState{}, func() bool { return false })
	trig := StyleButton(c, Menu(c, open, items, onPick), "", ButtonProps{})
	trig.Gap(SelectGap).Children(func() {
		ui.Text(c, label).SingleLine().Grow(1)
		ui.Icon(c, Icon("chevron-down")).Size(MenuGlyphSize, MenuGlyphSize).
			TextColor(tk.Icon).Shrink(0).AccessHidden(true)
	})
	return trig
}
