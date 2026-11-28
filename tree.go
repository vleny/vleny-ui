package uikit

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// TreeItem is one node of a Tree. Label is what the row shows and names it for
// assistive technology. ID is the row's key: it must be unique among the items
// of one tree. Icon is an embedded icon name, empty for none; a missing name is
// a programming error and panics. Badge is a badge shown at the row's end,
// empty for none.
//
// Open makes the item a branch: its Children show while *open is true, and the
// keys and the chevron set it. A nil Open makes a leaf and leaves Children
// unbuilt, so the same slice can describe a leaf and grow into a branch.
type TreeItem struct {
	ID       string
	Label    string
	Icon     string
	Open     *bool
	Children []TreeItem
	Badge    string
}

// Tree is a tree of items, showing item ID selected where *selected holds it.
// MyGo owns the tree's focus, Tab, the arrows, Home and End, the first-letter
// jump, opening and closing a branch, and the accessible tree with its levels
// and states; the kit owns the rows' box and colors and the chevron. selected
// is read, not written: onPick receives the ID of the row clicked, or chosen
// with Enter or Space, and the caller updates selected. A nil selected and a
// nil onPick are both safe, and an empty items list draws an empty tree.
//
// Every item needs an ID of its own: the ID is the row's key, so two items
// sharing one is a programming error. A Tester panics on it, and an app logs
// it, as MyGo reports a duplicate key. An item is a branch only when its Open
// pointer is non-nil; the chevron and the Right and Left keys open and close
// it, and Children are built only while it is open.
func Tree(c *ui.Context, selected *string, items []TreeItem, onPick func(id string)) ui.Element {
	tk := theme.Of(c)
	tree := ui.TreeBase(c)
	tree.Root.Gap(HoverRowGap).Children(func() {
		for _, it := range items {
			treeItem(c, tk, tree, selected, it, onPick)
		}
	})
	return tree.Root
}

// treeItem builds one item and, when it is a branch, the items inside it. The
// row indents its start by one TreeIndent step per level, keeping the same
// inset at every depth; PaddingStart flips that edge itself right to left, so
// the row never mirrors the indent twice.
func treeItem(c *ui.Context, tk *theme.Tokens, tree ui.TreeParts, selected *string, it TreeItem, onPick func(string)) {
	c.Key(it.ID)
	item := tree.Item(it.Open)
	row := item.Row
	branch := it.Open != nil
	chosen := selected != nil && *selected == it.ID

	fg := tk.TextSecondary
	if chosen {
		fg = tk.Text
	}
	bg := ui.Transparent
	switch {
	case chosen:
		// The chosen row keeps the stronger fill, so it never reads as a
		// hover when the pointer passes over it.
		bg = tk.FillSecondary
	case row.Hovered():
		bg = tk.FillTertiary
	}
	row.Gap(TreeGap).AlignItems(ui.Center).
		Padding(TreeRowPadY, TreeRowPadX).
		PaddingStart(TreeRowPadX + TreeIndent*float32(item.Depth())).
		Radius(tk.BorderRadiusSM).FontSize(tk.FontSize).
		Background(bg).TextColor(fg).Cursor(ui.CursorPointer).
		AccessSelected(chosen)

	progress := float32(0)
	if branch {
		target := float32(0)
		if *it.Open {
			target = 1
		}
		// TreeItemParts reports no expansion progress, so the row animates
		// its own from the open state and the chevron turns with it.
		progress = row.Animate(treeOpen{}, target, treeChevronTurn)
	}
	row.Children(func() {
		if it.Icon != "" {
			ui.Icon(c, Icon(it.Icon)).Size(SelectGlyphSize, SelectGlyphSize).
				TextColor(fg).Shrink(0).AccessHidden(true)
		}
		ui.Text(c, it.Label).SingleLine().Grow(1)
		if it.Badge != "" {
			// The row centers its parts; the badge aligns to the leading edge
			// on its own, so it asks for the row's center here.
			Badge(c, it.Badge, BadgeProps{}).AlignSelf(ui.Center)
		}
		if branch {
			treeChevron(c, fg, it.Open, progress)
		}
	})
	if row.Clicked() && onPick != nil {
		onPick(it.ID)
	}
	item.Group(func() {
		for _, child := range it.Children {
			treeItem(c, tk, tree, selected, child, onPick)
		}
	})
}

// treeOpen is the key of a row's chevron animation.
type treeOpen struct{}

// treeChevronTurn is how long a branch's chevron takes to turn as the item
// opens or closes.
const treeChevronTurn = 150 * time.Millisecond

// treeChevron draws a branch's chevron at the row's end: a click on it opens
// or closes the item. Icons are not mirrored, so the one chevron starts turned
// round right to left, pointing the way the item unfolds there; progress turns
// it from either way to down.
func treeChevron(c *ui.Context, fg ui.Color, open *bool, progress float32) {
	turn := 90 * progress
	if c.Direction() == ui.RightToLeft {
		turn = 180 - turn
	}
	arrow := ui.Icon(c, Icon("chevron-right")).Size(SelectGlyphSize, SelectGlyphSize).
		TextColor(fg).Shrink(0).AccessHidden(true).Cursor(ui.CursorPointer).
		Rotate(turn)
	if arrow.Clicked() {
		*open = !*open
	}
}
