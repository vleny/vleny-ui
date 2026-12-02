package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// TreeItem is one node of a Tree. Label is what the row shows and names it for
// assistive technology. ID is the row's key: it must be unique among the items
// of one tree. Icon is an embedded icon name, empty for none; a missing name is
// a programming error and panics. Badge is a visual hint drawn at the row's
// end, empty for none; it is hidden from assistive technology and never joins
// the row's name, so a count that matters belongs in Label.
//
// Open makes the item a branch: its Children show while *open is true, and the
// keys set it, as does the chevron when the item has children. A nil Open makes
// a leaf and leaves Children unbuilt, so the same slice can describe a leaf and
// grow into a branch.
type TreeItem struct {
	ID    string
	Label string
	// Icon is an embedded icon name shown before the label. An empty name
	// draws no icon, and so does a name the set does not have: the tree may
	// come from a saved model.
	Icon     string
	Open     *bool
	Children []TreeItem
	Badge    string
}

// Tree is a tree of items, showing item ID selected where *selected holds it.
// MyGo owns the tree's focus, Tab, the arrows, Home and End, the first-letter
// jump, opening and closing a branch, and the accessible tree with its levels
// and states; the kit owns the rows' box and colors and the chevron. A click on
// a row, or Enter or Space on it, writes that row's ID into *selected and then
// calls onPick with it. A nil selected draws no chosen row and stays unwritten,
// while the tree is still navigable and onPick still reports; a nil onPick is
// safe too, and an empty items list draws an empty tree.
//
// The returned root takes the caller's Label for the tree's accessible name, as
// with Tabs and Segmented:
//
//	Tree(c, &sel, items, pick).Label("Files")
//
// Every item needs an ID of its own: the ID is the row's key, so two items
// sharing one is a programming error. A Tester panics on it, and an app logs
// it, as MyGo reports a duplicate key. An item is a branch only when its Open
// pointer is non-nil; the Right and Left keys open and close it, and Children
// are built only while it is open. A branch with no children shows no chevron:
// it has nothing to unfold, and the row stays a plain-looking row.
func Tree(c *ui.Context, selected *string, items []TreeItem, onPick func(id string)) ui.Element {
	tk := theme.Of(c)
	tree := ui.TreeBase(c)
	tree.Root.Gap(hoverRowGap).Children(func() {
		for _, it := range items {
			treeItem(c, tk, tree, selected, it, onPick)
		}
	})
	return tree.Root
}

// treeItem builds one item and, when it is a branch, the items inside it. The
// row indents its start by one treeIndent step per level, keeping the same
// inset at every depth; PaddingStart flips that edge itself right to left, so
// the row never mirrors the indent twice.
func treeItem(c *ui.Context, tk *theme.Tokens, tree ui.TreeParts, selected *string, it TreeItem, onPick func(string)) {
	c.Key(it.ID)
	item := tree.Item(it.Open)
	row := item.Row
	branch := it.Open != nil
	// A branch with nothing inside has nothing to disclose, so it shows no
	// chevron and draws no turn; its Open pointer still makes it a branch for
	// the keys and lets Children grow later.
	disclosure := branch && len(it.Children) > 0
	chosen := selected != nil && *selected == it.ID

	fg := tk.TextSecondary
	if chosen {
		fg = tk.TextPrimary
	}
	// The chosen row keeps the stronger fill, so it never reads as a hover
	// when the pointer passes over it.
	bg := rowTone(tk, chosen, row.Hovered())
	row.Gap(treeGap).AlignItems(ui.Center).
		Padding(treeRowPadY, treeRowPadX).
		PaddingStart(treeRowPadX + treeIndent*float32(item.Depth())).
		Radius(tk.RadiusSM).FontSize(tk.FontSize).
		MinHeight(treeRowMinHeight).
		Background(bg).TextColor(fg).Cursor(ui.CursorPointer).
		Transition(RowTransition).AccessSelected(chosen)
	// A badge would otherwise join the row's name, so a badged row takes its
	// Label explicitly; without a badge the text child already names it alone.
	if it.Badge != "" {
		row.Label(it.Label)
	}

	progress := float32(0)
	if disclosure {
		target := float32(0)
		if *it.Open {
			target = 1
		}
		// The chevron turns over the turn tempo, while the group below shows
		// and hides with the open state in one frame, so opening never keeps
		// the rows from being laid out while a transition runs. The row's fill
		// fades on the kit's row transition, which is colors only and does not
		// hold the layout up. The trade-off is a chevron that turns while its
		// children appear at once.
		progress = row.Animate(treeOpen{}, target, treeChevronTurn)
	}
	row.Children(func() {
		// A tree may be built from a saved model, so an icon name the set does
		// not have drops the glyph instead of panicking.
		if glyph := iconNamed(it.Icon); glyph != nil {
			ui.Icon(c, glyph).Size(selectGlyphSize, selectGlyphSize).
				TextColor(fg).Shrink(0).AccessHidden(true)
		}
		ui.Text(c, it.Label).SingleLine().Grow(1)
		if it.Badge != "" {
			// The row centers its parts; the badge aligns to the leading edge
			// on its own, so it asks for the row's center here. The badge is a
			// visual hint, hidden so it never joins the row's accessible name.
			rowBadge(c, it.Badge)
		}
		if disclosure {
			treeChevron(c, fg, it.Open, progress)
		}
	})
	if row.Clicked() {
		if selected != nil {
			*selected = it.ID
		}
		if onPick != nil {
			onPick(it.ID)
		}
	}
	// The group is a sibling column of the row, not inside it, so it takes the
	// same gap from the row family as the root; a discarded return would leave
	// every nested level's rows touching.
	item.Group(func() {
		for _, child := range it.Children {
			treeItem(c, tk, tree, selected, child, onPick)
		}
	}).Gap(hoverRowGap)
}

// treeOpen is the key of a row's chevron animation.
type treeOpen struct{}

// treeChevronTurn is how long a branch's chevron takes to turn as the item
// opens or closes: one state change, so the fast tempo.
const treeChevronTurn = MotionFast

// chevronTurn is the chevron's rotation in degrees: a left-to-right tree points
// it right while closed and turns it down while open; a right-to-left tree
// points it left while closed and turns it down while open. Icons are not
// mirrored, so the right-to-left start is 180, not 0.
func chevronTurn(progress float32, rtl bool) float32 {
	turn := 90 * progress
	if rtl {
		turn = 180 - turn
	}
	return turn
}

// treeChevron draws a branch's chevron at the row's trailing edge, and a click
// on it opens or closes the item. The trailing edge matches Collapsible's
// disclosure mark, and it keeps the leading edge free for the level's icon and
// label, so the labels keep one column as a branch opens. Progress turns the
// chevron from its closed direction down as the item unfolds; right to left it
// starts at 180, pointing the way the item unfolds there.
func treeChevron(c *ui.Context, fg ui.Color, open *bool, progress float32) {
	arrow := ui.Icon(c, Icon("chevron-right")).Size(selectGlyphSize, selectGlyphSize).
		TextColor(fg).Shrink(0).AccessHidden(true).Cursor(ui.CursorPointer).
		Rotate(chevronTurn(progress, c.Direction() == ui.RightToLeft))
	if arrow.Clicked() {
		*open = !*open
	}
}
