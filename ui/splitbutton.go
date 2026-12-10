package vlenyui

import (
	"sync"

	"github.com/egoist/mygo"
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

// drawnMenuOptions is how the kit styles a menu MyGo draws in the window:
// the kit's floating surface, and the row and separator metrics of the kit's
// own Menu. The rows themselves stay MyGo's, because the base builds them
// inside its drawn menu and exposes no handle to replace them.
func drawnMenuOptions(open *ui.Signal[bool]) ui.PopoverMenuButtonOptions {
	return ui.PopoverMenuButtonOptions{
		Open:      open,
		Panel:     menuPanelSurface(),
		Item:      menuRowSurface(),
		Separator: menuSeparatorSurface(),
	}
}

// menuPanelSurface is the surface a drawn menu panel takes from the kit: the
// raised fill, the hairline edge, the overlay corner, the standard inset and
// the overlay shadow, over the base's own theme look. The base applies the
// Panel option as a constant style; the roles below are paint-time LightDark
// pairs, so they follow the theme without a binding.
func menuPanelSurface() s.Attr {
	return s.Of(
		s.Padding(selectPopupPadding),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceRaised),
		s.BorderWidth(1), s.BorderColor(theme.BorderHairline),
		s.TextColor(s.Palette.Text),
		theme.Shadow(theme.ElevationOverlay),
	)
}

// menuRowSurface aligns a drawn menu's rows with the kit's own menu rows: the
// shared inset, corner, gap and type step. The resting fill and text color are
// named too: MyGo's highlight swaps in the accent fill and the inverted text,
// and a transition animates whatever colors its styled rows do not name to
// nothing, so a row leaving the highlight would fade its label to transparent
// and flash it back. MyGo still draws the highlight, the marks and the submenu
// indicator.
func menuRowSurface() s.Attr {
	return s.Of(
		s.Padding(SelectItemPadY, SelectItemPadX),
		s.Radius(theme.RadiusSM),
		s.Gap(menuItemGap),
		s.FontSize(theme.BodySize),
		s.Background(s.Transparent), s.TextColor(s.Palette.Text),
		RowTransition,
	)
}

// menuSeparatorSurface aligns a drawn menu's separators with the kit's own:
// the same color and the same inset from the panel's edges.
func menuSeparatorSurface() s.Attr {
	return s.Of(
		s.Background(theme.Border),
		s.Margin(menuSeparatorGap, menuSeparatorGap),
	)
}

// fillMenu maps the kit's rows onto one of MyGo's menus. Its rows run their
// Action or the caller's onPick as they are chosen, after the menu closed, and
// carry the same icon the kit's own Menu draws. A submenu's rows report only
// through their own Action, since one index cannot name a path (L-016). A
// check box or radio row wins over a submenu, as in Menu.
func fillMenu(m *ui.Menu, items []MenuItemProps, onPick func(i int)) {
	for i, it := range items {
		choose := func() {
			if it.Action != nil {
				it.Action()
			} else if onPick != nil {
				onPick(i)
			}
		}
		icon := menuIcon(it.Icon)
		switch {
		case it.Separator:
			m.Separator()
		case it.Checkbox:
			item := m.Item(it.Label).Checked(it.Checked).Disabled(it.Disabled).OnClick(choose)
			if icon != nil {
				item.Icon(icon)
			}
			if it.Danger {
				item.Danger()
			}
			if it.Shortcut != "" {
				item.Trailing(it.Shortcut)
			}
		case it.Radio:
			item := m.Item(it.Label).Radio(it.Checked).Disabled(it.Disabled).OnClick(choose)
			if icon != nil {
				item.Icon(icon)
			}
			if it.Danger {
				item.Danger()
			}
			if it.Shortcut != "" {
				item.Trailing(it.Shortcut)
			}
		case len(it.Submenu) > 0:
			sub := it.Submenu
			item := m.Submenu(it.Label, func(sm *ui.Menu) {
				fillMenu(sm, sub, nil)
			})
			item.Disabled(it.Disabled)
			if icon != nil {
				item.Icon(icon)
			}
			if it.Danger {
				item.Danger()
			}
		default:
			item := m.Item(it.Label).Disabled(it.Disabled).OnClick(choose)
			if icon != nil {
				item.Icon(icon)
			}
			if it.Danger {
				item.Danger()
			}
			if it.Shortcut != "" {
				item.Trailing(it.Shortcut)
			}
		}
	}
}

// menuIcon maps the kit's SVG glyph onto the image a menu drawn by MyGo shows.
// The base rasterizes the glyph once per SVG, so reopening a menu reuses it
// rather than redrawing every row. A nil glyph, or one the base cannot draw,
// shows no icon.
func menuIcon(svg *ui.SVG) ui.MenuIcon {
	if svg == nil {
		return nil
	}
	menuIconMu.Lock()
	defer menuIconMu.Unlock()
	if ic, ok := menuIconCache[svg]; ok {
		if ic == nil {
			return nil
		}
		return ic
	}
	ic, err := mygo.NewMenuIconSVG(svg, true)
	if err != nil {
		ic = nil
	}
	if menuIconCache == nil {
		menuIconCache = make(map[*ui.SVG]*mygo.MenuIcon)
	}
	menuIconCache[svg] = ic
	if ic == nil {
		return nil
	}
	return ic
}

var (
	menuIconMu    sync.Mutex
	menuIconCache map[*ui.SVG]*mygo.MenuIcon
)
