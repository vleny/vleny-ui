package vlenyui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// TreeItem is one node of a Tree. Label is what the row shows and names it for
// assistive technology. ID is the row's key: it must be unique among the items
// of one tree. Icon is an embedded icon name, empty for none; a missing name is
// dropped, as a tree may come from a saved model. Badge is a visual hint drawn
// at the row's end, empty for none; it is hidden from assistive technology and
// never joins the row's name, so a count that matters belongs in Label.
//
// Children are the item's children, nil for a leaf. An item whose Children is
// nil draws no disclosure arrow; one whose Children is an empty slice is an
// empty branch and still opens. Which branches are open is a set of keys the
// caller owns, through Expanded.
type TreeItem struct {
	ID    string
	Label string
	// Icon is an embedded icon name shown before the label. An empty name
	// draws no icon, and so does a name the set does not have.
	Icon     string
	Children []TreeItem
	Badge    string
}

// Equal reports whether t and o show the same item: the same ID, label, icon
// and badge, and children that are equal in order. A nil Children (a leaf)
// and an empty slice (an empty branch) are not equal.
func (t TreeItem) Equal(o TreeItem) bool {
	if t.ID != o.ID || t.Label != o.Label || t.Icon != o.Icon || t.Badge != o.Badge {
		return false
	}
	if (t.Children == nil) != (o.Children == nil) {
		return false
	}
	return slices.EqualFunc(t.Children, o.Children, func(a, b TreeItem) bool { return a.Equal(b) })
}

// Tree shows a tree of items with the kit's row: a leading icon, the label and
// an optional badge, under MyGo's indentation and disclosure arrow. MyGo owns
// the tree's focus, Tab, the arrows, Home and End, the first-letter jump,
// opening and closing a branch, and the accessible tree with its levels and
// states.
//
// Rows follow WinUI 3's tree: the pointer's hover and press fill the row, the
// chosen row keeps a quiet fill with the accent bar at its leading edge, and
// neither state draws a focus ring, so a row chosen with the pointer does not
// wear a stroke it did not earn.
//
// roots, key and children describe the data; a nil key uses TreeItem.ID and a
// nil children uses TreeItem.Children. row builds one item's content after the
// arrow; a nil row draws the kit's icon, label and badge. The caller owns the
// choice and the open branches: chain Select with a *ui.Signal[string] and
// Expanded with a *ui.Set[string] of item IDs.
//
//	Tree(items, nil, nil, nil).Select(selected).Expanded(open).Label("Files")
//
// Every item needs an ID of its own: the ID is the row's key, so two items
// sharing one is a programming error. A finger panning the tree clears the
// focus and dismisses the software keyboard.
func Tree(roots []TreeItem, key func(TreeItem) string, children func(TreeItem) []TreeItem, row func(item TreeItem, r ui.TreeRow)) *ui.TreeElement[TreeItem, string] {
	if key == nil {
		key = func(it TreeItem) string { return it.ID }
	}
	if children == nil {
		children = func(it TreeItem) []TreeItem { return it.Children }
	}
	if row == nil {
		row = treeRow
	}
	tree := ui.Tree(roots, key, children, func(item TreeItem, r ui.TreeRow) {
		treeSelectionBar(r)
		row(item, r)
	})
	// A chosen row keeps one quiet fill whether or not the tree has the focus;
	// the accent bar, not a focus ring, says which row it is.
	tree.SelectionColor(theme.FillSubtle)
	// The tree's list lays every row out with the kit's geometry: one treeIndent
	// step per level, the tree family's inset and content gap, and a floor as
	// high as a badged row so a badge cannot make its row taller than a plain
	// neighbour. The gap is the list's own, read between its rows, so a root's
	// siblings and a branch's get one pitch and the flat 1.0 list never stacks
	// the spacing twice.
	tree.Indent(treeIndent)
	tree.Style(s.Gap(hoverRowGap))
	tree.RowStyle(s.Of(
		s.Gap(treeGap),
		s.Padding(treeRowPadY, treeRowPadX),
		s.MinHeight(treeRowMinHeight),
		s.Hover(s.Background(theme.FillSubtle)),
		s.Pressed(s.Background(theme.Fill)),
	))
	tree.RowLabel(func(it TreeItem) string { return it.Label })
	tree.KeyboardDismiss()
	return tree
}

// treeSelectionBar draws the chosen row's accent bar: Fluent 2's selection
// indicator, at the row's leading edge and inset so the row's rounded fill
// shows around it. It is painted above the row because a row's fill, hovered
// or not, would cover a child drawn inside it. The choice is read while the
// row paints, and a new choice repaints the rows whose styles change, so the
// bar needs no binding of its own.
func treeSelectionBar(r ui.TreeRow) {
	el := r.Element()
	el.DrawOver(func(p *ui.Painter, rect ui.Rect) {
		if !r.Selected() || rect.W <= 2*treeBarInset+rowIndicatorWidth || rect.H <= 0 {
			return
		}
		tk := theme.OfPainter(p)
		h := min(float32(rowIndicatorHeight), rect.H)
		x := rect.X + treeBarInset
		if ui.Current().Direction() == ui.RightToLeft {
			x = rect.X + rect.W - treeBarInset - rowIndicatorWidth
		}
		p.Fill(ui.Rect{X: x, Y: rect.Y + (rect.H-h)/2, W: rowIndicatorWidth, H: h}, tk.Accent, tk.RadiusXS)
	})
}

// treeRow is the kit's row content: an icon when named, the label and an
// optional badge. The badge is a visual hint, hidden so it never joins the
// row's accessible name.
func treeRow(it TreeItem, _ ui.TreeRow) {
	// A tree may be built from a saved model, so an icon name the set does not
	// have drops the glyph instead of panicking.
	if glyph := iconNamed(it.Icon); glyph != nil {
		ui.Icon(glyph).Style(s.Width(selectGlyphSize), s.Height(selectGlyphSize), s.NoShrink(true)).AccessHidden(true)
	}
	ui.Text(it.Label).Style(s.SingleLine(true), s.Grow(1))
	if it.Badge != "" {
		rowBadge(it.Badge)
	}
}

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
