package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ContextMenu gives target a right-click menu over items and returns target.
// MyGo owns the trigger: the menu opens where the secondary button is
// pressed, or Control-clicked on macOS, and below target when the menu key or
// Shift+F10 is pressed while target or something inside it has the focus. It
// also owns the keys, Escape, the press outside and the accessible menu and
// items. The kit owns the panel's raised surface and the rows' look, the same
// as Menu; onPick receives the index in items of the row chosen, or nothing
// when it is nil. An empty items list draws an empty panel. A row with a
// Submenu opens it as in Menu, with the same prediction cone for the pointer.
//
// The open state is held on target, so target must already be built in this
// frame; a zero ui.Element is a programming error.
//
//	row := ui.Box(c).Focusable().Children(func() { ui.Text(c, note.title) })
//	ContextMenu(c, row, items, app.pickNote)
func ContextMenu(target ui.Element, items []MenuItemProps, onPick func(int)) ui.Element {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(target, contextMenuOpenState{}, func() bool { return false })
	if open == nil {
		panic("vlenyui: ContextMenu needs a target built in the current frame")
	}
	tk := theme.Of()
	m := ui.ContextMenuBase(target, open)
	m.Popup(func(panel ui.Element) {
		// No top margin here: a context menu opens at the pointer, so the
		// popover's gap would push the rows off where it was asked for.
		// MyGo keys the menu's panel on the target, and refuses another key on
		// a panel it initialized as a menu.
		applyPanel(panel, nil, tk, popupMetrics(tk))
		menuRows(tk, m, items, onPick)
	})
	return target
}

// contextMenuOpenState keys a context menu's open state on its target.
type contextMenuOpenState struct{}
