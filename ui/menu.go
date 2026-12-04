package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// MenuItemProps is one row of a Menu. Label is what the row shows and the name
// assistive technology reads; Shortcut is the key text shown at its end, for a
// shortcut the caller handles itself. The zero value is an enabled plain row
// without a shortcut or an icon.
type MenuItemProps struct {
	Label string
	// Icon draws a glyph before the label; nil draws none. When any row has an
	// icon, every row reserves its room so the labels stay on one edge.
	Icon     *ui.SVG
	Shortcut string
	// Danger draws the row in the error color, for an action that deletes or
	// discards. State what it does in Label too: the color alone tells no one
	// using assistive technology.
	Danger bool
	// Disabled leaves the row out of the keys' way and the pointer's, and the
	// base dims it.
	Disabled bool
	// Checkbox makes the row a check box item; Checked shows it checked and is
	// ignored unless Checkbox or Radio is set. The base does not toggle it:
	// flip the caller's state in onPick.
	Checkbox bool
	// Radio makes the row a radio item, one of a group choosing a single
	// setting; Checked shows it as the chosen one. A radio row wins over a
	// submenu, as a check box does. The base does not choose it: set the
	// caller's state in onPick.
	Radio   bool
	Checked bool
	// Separator draws a rule in place of the row; the other fields are
	// ignored. The rows after it keep their places in the slice, so onPick
	// reports the index the item was passed with.
	Separator bool
	// Submenu builds the rows of a panel beside this one, which opens as the
	// pointer moves onto the row, for Right, or a click. The row is then a
	// parent, not a choice, and its Action does not run. An empty list leaves
	// a plain row; Checkbox wins over Submenu.
	Submenu []MenuItemProps
	// Action runs when the row is chosen. The menu's onPick names the rows of
	// the menu itself by index; a row inside a submenu, which one index cannot
	// name, reports through its own Action. A row with Action ignores onPick.
	Action func()
}

// Menu is a menu over items, showing while *open is true. MyGo owns the
// trigger's focus, the keys, Escape, the press outside and the accessible menu
// button and items; the kit owns the panel's raised surface and the rows'
// look. onPick receives the index in items of the row chosen, and MyGo closes
// the menu; a nil onPick reports nothing. An empty items list draws an empty
// panel.
//
// A row with a Submenu opens it beside the row. MyGo keeps that
// submenu open while the pointer heads for it across the rows in between,
// within the triangle from where the pointer was to the submenu's near edge,
// for 300 ms after its last move that way; crossing a row outside that
// triangle switches at once, as the keys and touch always do. Rows the pointer
// only crosses keep no highlight, so the way to the submenu stays open.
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
		panic("vlenyui: Menu needs a non-nil open pointer")
	}
	tk := theme.Of(c)
	m := ui.MenuBase(c, open)
	m.Popup(func(panel ui.Element) {
		// The base attaches the panel flush to the trigger; the same gap as
		// the popover and the select popup keeps it apart. The layout reads
		// the margin as the gap on the side the panel flips to.
		panel.Margin(popoverGap, 0, 0, 0)
		// MyGo keys the menu's panel on the trigger itself, and refuses
		// another key on a panel it initialized as a menu.
		applyPanel(c, panel, nil, tk, popupMetrics(tk))
		menuRows(c, tk, m, items, onPick)
	})
	return m.Trigger
}

// menuRows builds the rows of a menu. When a row carries a mark, the others
// reserve its room so that every label starts at the same edge; an icon
// reserves its room the same way.
func menuRows(c *ui.Context, tk *theme.Tokens, m ui.MenuParts, items []MenuItemProps, onPick func(int)) {
	marked, iconed := false, false
	for _, it := range items {
		marked = marked || it.Checkbox || it.Radio
		iconed = iconed || it.Icon != nil
	}
	for i, it := range items {
		if it.Separator {
			menuSeparator(c, tk)
			continue
		}
		menuRow(c, tk, m, it, i, marked, iconed, onPick)
	}
}

// menuRow builds one row. The row the pointer or the keys are on takes the
// tertiary fill; a check box or radio row keeps a mark at its start, an icon
// follows it, and a shortcut sits at its end.
func menuRow(c *ui.Context, tk *theme.Tokens, m ui.MenuParts, p MenuItemProps, i int, marked, iconed bool, onPick func(int)) {
	// Item, CheckItem, RadioItem and SubmenuItem all register a row with the
	// base, so only the one the caller asked for is built: building two would
	// leave an unnamed row the keys land on. A check box or a radio wins over a
	// submenu.
	var row ui.Element
	switch {
	case p.Checkbox:
		row = m.CheckItem(p.Checked)
	case p.Radio:
		row = m.RadioItem(p.Checked)
	case len(p.Submenu) > 0:
		row = m.SubmenuItem()
	default:
		row = m.Item()
	}
	// A row that carries a mark is never a parent, whatever Submenu holds.
	parent := len(p.Submenu) > 0 && !p.Checkbox && !p.Radio
	fg := menuItemColor(tk, p)
	// The row shares the select option's inset and glyph size: the menu and the
	// select popup are one surface family, and the two must not drift apart.
	stylePopupRow(row, tk, popupRowProps{
		gap:         menuItemGap,
		fg:          fg,
		highlighted: row.Highlighted() && !p.Disabled,
	}).Label(p.Label).Disabled(p.Disabled)
	row.Children(func() {
		if marked {
			menuMark(c, fg, p)
		}
		switch {
		case p.Icon != nil:
			ui.Icon(c, p.Icon).Size(selectGlyphSize, selectGlyphSize).
				TextColor(fg).Shrink(0).AccessHidden(true)
		case iconed:
			// Keep the labels in line with the rows that carry an icon.
			ui.Box(c).Size(selectGlyphSize, selectGlyphSize).Shrink(0).AccessHidden(true)
		}
		ui.Text(c, p.Label).SingleLine().Grow(1)
		if p.Shortcut != "" {
			// The shortcut is a hint, not the row's name: keep it out of what
			// assistive technology reads for the row.
			ui.Text(c, p.Shortcut).SingleLine().FontSize(tk.FontSizeSM).
				TextColor(tk.TextTertiary).Shrink(0).AccessHidden(true)
		}
		if parent {
			// The base already tells assistive technology the row expands; the
			// chevron is only its mark, pointing where the panel opens.
			ui.Icon(c, Icon("chevron-right")).Size(selectGlyphSize, selectGlyphSize).
				TextColor(tk.Icon).Shrink(0).AccessHidden(true).
				Rotate(submenuChevronTurn(c.Direction() == ui.RightToLeft))
		}
	})
	if parent {
		m.Submenu(row, func(panel ui.Element) {
			// The base attaches the submenu flush to its row; the floating
			// panels' gap keeps it apart on the side it opens to.
			panel.MarginStart(popoverGap)
			applyPanel(c, panel, nil, tk, popupMetrics(tk))
			// A submenu's rows are named by path, which onPick's one index
			// cannot give: they report through their own Action.
			menuRows(c, tk, m, p.Submenu, nil)
		})
	} else if row.Clicked() && !p.Disabled {
		switch {
		case p.Action != nil:
			p.Action()
		case onPick != nil:
			onPick(i)
		}
	}
}

// menuMark draws a row's leading mark in the glyph box every row reserves: a
// check for a checked check box row, a dot for the chosen radio row, and
// nothing for any other row, so the labels stay on one edge.
func menuMark(c *ui.Context, fg ui.Color, p MenuItemProps) ui.Element {
	switch {
	case !p.Checked:
		return ui.Box(c).Size(selectGlyphSize, selectGlyphSize).Shrink(0).AccessHidden(true)
	case p.Radio:
		// A radio's mark is the chosen radio's dot, in the row's own color: the
		// dot the choice controls use, at the menu glyph's size.
		return ui.Box(c).Size(selectGlyphSize, selectGlyphSize).Shrink(0).
			AccessHidden(true).Draw(func(pl *ui.Painter, r ui.Rect) {
			d := radioDotRect(selectGlyphSize)
			pl.Fill(ui.Rect{X: r.X + d.X, Y: r.Y + d.Y, W: d.W, H: d.H}, fg, d.W/2)
		})
	default:
		return ui.Icon(c, Icon("check")).Size(selectGlyphSize, selectGlyphSize).
			TextColor(fg).Shrink(0).AccessHidden(true)
	}
}

// submenuChevronTurn is the chevron's angle: right where a submenu opens after
// its row, and left right to left, where it opens before the row.
func submenuChevronTurn(rtl bool) float32 {
	if rtl {
		return 180
	}
	return 0
}

// menuSeparator draws the rule between two rows. The panel pads 4 and the rule
// insets another 4, as MyGo's drawn menu insets its separator rather than
// running it to the panel's edge.
func menuSeparator(c *ui.Context, tk *theme.Tokens) {
	ui.Box(c).Height(ruleHeight).FillWidth().Shrink(0).
		Margin(menuSeparatorGap, menuSeparatorGap).Background(tk.Border)
}

// menuItemColor is a row's text: the error color for a danger row, else the
// body color. A disabled row keeps it, and the base dims the whole row.
func menuItemColor(tk *theme.Tokens, p MenuItemProps) ui.Color {
	if p.Danger {
		return tk.Error
	}
	return tk.TextPrimary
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
	open := detachedState(c, menuOpenState{}, func() bool { return false })
	trig := StyleButton(c, Menu(c, open, items, onPick), "", ButtonProps{})
	trig.Gap(selectGap).Children(func() {
		ui.Text(c, label).SingleLine().Grow(1)
		selectChevron(c, tk, selectGlyphSize)
	})
	return trig
}
