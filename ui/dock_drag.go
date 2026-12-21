package vlenyui

import (
	"sort"

	"github.com/egoist/mygo/ui"
)

// dockActionKind says which move queued.
type dockActionKind uint8

const (
	dockActDrop dockActionKind = iota
	dockActEmpty
	dockActFloat
	dockActFloatTab
	dockActEdge
	dockActPin
	dockActAdopt
	dockActAdoptRoot
)

// dockAction is one move to apply after the frame: a drop on a host, on the
// empty root, a drag out to a floating panel, a menu's float and edge
// moves, or tabs another window dragged in.
type dockAction struct {
	kind  dockActionKind
	host  dockHost
	drag  dockDrag
	tabs  []DockTab
	zone  dockZone
	at    int
	point ui.Point
	model int
	edge  DockEdge
	pin   bool
}

// queue applies a move from a handler, which no build is reading the model
// in, and asks for the build that shows it.
func (s *dockRenderState) queue(a dockAction) {
	if s.layout == nil {
		return
	}
	if !s.run(a) {
		return
	}
	s.changed = true
	s.bump()
}

func (s *dockRenderState) run(a dockAction) bool {
	switch a.kind {
	case dockActDrop:
		return s.applyDrop(a.host, a.drag, a.zone, a.at)
	case dockActEmpty:
		s.applyDropEmpty(a.drag)
	case dockActFloat:
		s.floatFromDrag(a.host, a.drag.indexes, a.point)
	case dockActFloatTab:
		s.floatHostTab(a.host, a.model)
	case dockActEdge:
		s.moveTabToEdge(a.host, a.model, a.edge)
	case dockActPin:
		setPin(a.host, a.model, a.pin)
	case dockActAdopt:
		s.applyAdopt(a.host, a.tabs, a.zone, a.at)
	case dockActAdoptRoot:
		if s.layout != nil && len(a.tabs) > 0 {
			s.layout.Root = NewDockTabset(a.tabs...)
			s.layout.Root.Selected = 0
		}
	}
	return true
}

// setPin keeps tab model at the leading edge of host, or lets it move again.
func setPin(host dockHost, model int, pin bool) {
	tabs := host.tabs()
	if model < 0 || model >= len(tabs) || tabs[model].Pinned == pin {
		return
	}
	tabs[model].Pinned = pin
}

// applyDrop moves a dragged tab or tabset into dst. at is the insertion
// place in dst's strip, or -1 for a body drop, whose zone says whether the
// tab joins the tabset or splits it. It reports whether the model changed.
func (s *dockRenderState) applyDrop(dst dockHost, d dockDrag, zone dockZone, at int) bool {
	if !s.allowsDrop(d, dockTargetFor(dst, zone, at)) {
		return false
	}
	indexes := d.indexes
	if d.whole {
		indexes = indexRange(len(d.host.tabs()))
	}
	if len(indexes) == 0 {
		return false
	}
	// Dropping a tabset on itself, or into its own tree, has nowhere to go.
	if d.whole {
		if d.host == dst {
			return false
		}
		if dst.kind == dockHostNode && dockContains(d.host.node, dst.node) {
			return false
		}
	}
	// A tab dropped on its own tabset's body stays where it is.
	if !d.whole && d.host == dst && zone == dockZoneCenter && at < 0 {
		return false
	}
	// Dropping a tab on an edge of its own tabset would leave the tabset
	// empty: the tab is the whole of it.
	if !d.whole && d.host == dst && dst.kind == dockHostNode &&
		zone != dockZoneCenter && len(indexes) == len(dst.tabs()) {
		return false
	}

	var target int
	if at >= 0 {
		target = dockModelInsert(dst.tabs(), at)
	} else {
		target = len(dst.tabs())
	}
	if !d.whole && d.host == dst {
		for _, i := range indexes {
			if i < target {
				target--
			}
		}
	}
	ids := d.identities()
	moved := dockDetach(d.host, indexes)
	if len(moved) == 0 {
		return false
	}
	s.noteDropped(ids)
	// The source tabset may have lost its last tab; its node stays until the
	// move is placed, so the destination pointer is still good.
	switch {
	case dst.kind == dockHostNode && zone != dockZoneCenter:
		if len(dst.tabs()) == 0 {
			placeEmpty(dst, moved)
			s.pruneHost(d.host)
			return true
		}
		s.dockSplitNode(dst, zone, moved)
	default:
		dockInsert(dst, target, moved)
	}
	s.pruneHost(d.host)
	return true
}

// placeEmpty puts tabs on an empty tree tabset, where no split is possible.
func placeEmpty(dst dockHost, tabs []DockTab) {
	dockInsert(dst, 0, tabs)
}

// applyAdopt adds tabs another window dragged in to dst, joining its tabset
// or splitting a tree tabset at zone. at is the strip place in dst's visual
// order, or -1 for a body drop.
func (s *dockRenderState) applyAdopt(dst dockHost, tabs []DockTab, zone dockZone, at int) {
	if len(tabs) == 0 || s.layout == nil {
		return
	}
	dst = dst.live()
	if dst.kind == dockHostNode && zone != dockZoneCenter {
		if len(dst.tabs()) == 0 {
			placeEmpty(dst, tabs)
			return
		}
		s.dockSplitNode(dst, zone, tabs)
		return
	}
	place := len(dst.tabs())
	if at >= 0 {
		place = dockModelInsert(dst.tabs(), at)
	}
	dockInsert(dst, place, tabs)
}

// applyDropEmpty starts a layout from a tab dropped on empty room.
func (s *dockRenderState) applyDropEmpty(d dockDrag) {
	if !s.allowsDrop(d, DockDropTarget{}) {
		return
	}
	indexes := d.indexes
	if d.whole {
		indexes = indexRange(len(d.host.tabs()))
	}
	ids := d.identities()
	moved := dockDetach(d.host, indexes)
	s.pruneHost(d.host)
	if len(moved) == 0 {
		return
	}
	s.noteDropped(ids)
	s.layout.Root = NewDockTabset(moved...)
	s.layout.Root.Selected = 0
}

// dockSplitNode replaces dst with a split that puts tabs on zone's side of
// it.
func (s *dockRenderState) dockSplitNode(dst dockHost, zone dockZone, tabs []DockTab) {
	n := dst.node
	if n == nil {
		return
	}
	vertical := zone == dockZoneTop || zone == dockZoneBottom
	tabsNode := NewDockTabset(tabs...)
	split := &DockNode{Type: DockSplitNode, Vertical: vertical, Ratio: 50}
	switch zone {
	case dockZoneLeft, dockZoneTop:
		split.First, split.Second = tabsNode, n
	default:
		split.First, split.Second = n, tabsNode
	}
	dockReplace(s.layout, n, split)
}

// dockDetach removes the tabs at indexes from host and returns them, in
// model order. It leaves an empty host in place for the caller to prune.
func dockDetach(host dockHost, indexes []int) []DockTab {
	tabs := host.tabs()
	move := make([]int, 0, len(indexes))
	seen := map[int]bool{}
	for _, i := range indexes {
		if i >= 0 && i < len(tabs) && !seen[i] {
			seen[i] = true
			move = append(move, i)
		}
	}
	if len(move) == 0 {
		return nil
	}
	sort.Ints(move)
	moved := make([]DockTab, 0, len(move))
	keep := make([]DockTab, 0, len(tabs)-len(move))
	// newOf maps an old index to its new one, or -1 when it moved.
	newOf := make([]int, len(tabs))
	for i, t := range tabs {
		if seen[i] {
			moved = append(moved, t)
			newOf[i] = -1
			continue
		}
		newOf[i] = len(keep)
		keep = append(keep, t)
	}
	selected := dockClampIndex(*host.selectedPtr(), len(tabs))
	newSelected := 0
	switch {
	case newOf[selected] >= 0:
		newSelected = newOf[selected]
	default:
		// Take the first tab after the selection, else the last before.
		found := false
		for i := selected + 1; i < len(tabs) && !found; i++ {
			if newOf[i] >= 0 {
				newSelected, found = newOf[i], true
			}
		}
		for i := selected - 1; i >= 0 && !found; i-- {
			if newOf[i] >= 0 {
				newSelected, found = newOf[i], true
			}
		}
	}
	host.setTabs(keep)
	*host.selectedPtr() = dockClampIndex(newSelected, len(keep))
	return moved
}

// dockInsert inserts tabs at at in host and chooses the first of them.
func dockInsert(host dockHost, at int, tabs []DockTab) {
	if len(tabs) == 0 {
		return
	}
	cur := host.tabs()
	at = max(0, min(at, len(cur)))
	next := make([]DockTab, 0, len(cur)+len(tabs))
	next = append(next, cur[:at]...)
	next = append(next, tabs...)
	next = append(next, cur[at:]...)
	host.setTabs(next)
	*host.selectedPtr() = at
}

// dockModelInsert turns a strip insertion place into a model index.
func dockModelInsert(tabs []DockTab, at int) int {
	if at < 0 {
		return len(tabs)
	}
	order := dockVisualOrder(tabs)
	if at >= len(order) {
		return len(tabs)
	}
	return order[at]
}

func indexRange(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// pruneHost takes an empty tabset out of the tree after its tabs moved
// away. An empty floating panel is dropped by the next normalization, so
// pointers into the slice stay good for the rest of this frame; an empty
// border stays, invisible, for the caller to fill again.
func (s *dockRenderState) pruneHost(host dockHost) {
	if host.kind == dockHostNode && len(host.node.Tabs) == 0 {
		s.removeNode(host.node)
	}
}

// removeNode takes an empty tabset out of the tree, its parent split giving
// the room to the other child.
func (s *dockRenderState) removeNode(n *DockNode) {
	if n == nil {
		return
	}
	if n.ID != "" && s.layout.Maximized == n.ID {
		s.layout.Maximized = ""
	}
	dockRemoveLeaf(s.layout, n)
}

// dockRemoveLeaf removes n from the tree, or does nothing when it is not a
// leaf.
func dockRemoveLeaf(l *DockLayout, n *DockNode) {
	if l.Root == n {
		l.Root = nil
		return
	}
	parent := dockFindParent(l.Root, n)
	if parent == nil {
		return
	}
	sibling := parent.First
	if sibling == n {
		sibling = parent.Second
	}
	dockReplace(l, parent, sibling)
}

// dockFindParent returns the split whose child n is, or nil.
func dockFindParent(root, n *DockNode) *DockNode {
	if root == nil || n == nil || root == n {
		return nil
	}
	if root.Type == DockSplitNode {
		if root.First == n || root.Second == n {
			return root
		}
		if p := dockFindParent(root.First, n); p != nil {
			return p
		}
		return dockFindParent(root.Second, n)
	}
	return nil
}

// dockReplace puts repl where target was, or leaves the tree alone when
// target is not in it.
func dockReplace(l *DockLayout, target, repl *DockNode) {
	if target == nil {
		return
	}
	if l.Root == target {
		l.Root = repl
		return
	}
	parent := dockFindParent(l.Root, target)
	if parent == nil {
		return
	}
	if parent.First == target {
		parent.First = repl
	} else {
		parent.Second = repl
	}
}

// dockContains reports whether root is n or holds it.
func dockContains(root, n *DockNode) bool {
	if root == nil || n == nil {
		return false
	}
	if root == n {
		return true
	}
	if root.Type != DockSplitNode {
		return false
	}
	return dockContains(root.First, n) || dockContains(root.Second, n)
}

// dockFloatPoint reports where a drag let go, when it let go outside the
// dock. A miss inside the dock found no drop target and is cancelled, so a
// strip's empty end or a divider does not float a tab.
func (s *dockRenderState) dockFloatPoint(at ui.Point) (ui.Point, bool) {
	db := s.dock.LayoutBounds()
	if db.W <= 0 || db.H <= 0 {
		return at, true
	}
	x, y, ok := s.dock.WindowToLocal(at.X, at.Y)
	if !ok {
		return at, true
	}
	if x >= 0 && y >= 0 && x <= db.W && y <= db.H {
		return at, false
	}
	return at, true
}

// floatFromDrag floats the tabs dragged out of the dock, where the pointer
// let them go.
func (s *dockRenderState) floatFromDrag(host dockHost, indexes []int, at ui.Point) {
	d := dockDrag{host: host, indexes: indexes, whole: indexes == nil}
	if !s.allowsDrop(d, dockNewFloatTarget()) {
		return
	}
	ids := d.identities()
	if indexes == nil {
		indexes = indexRange(len(host.tabs()))
	}
	moved := dockDetach(host, indexes)
	s.pruneHost(host)
	if len(moved) == 0 {
		return
	}
	s.noteDropped(ids)
	if x, y, ok := s.dock.WindowToLocal(at.X, at.Y); ok {
		s.addFloat(moved, x-dockFloatWidth/3, y-dockFloatHeight/3)
		return
	}
	// Without a local point the window's would place the panel wrongly; the
	// next free cascade slot is a sure place.
	n := float32(len(s.layout.Floating))
	off := dockFloatCascadeStart + dockFloatCascade*n
	s.addFloat(moved, off, off)
}

// floatHostTab moves one tab of host into a new floating panel.
func (s *dockRenderState) floatHostTab(host dockHost, model int) {
	if !s.allowsDrop(dockDrag{host: host, indexes: []int{model}}, dockNewFloatTarget()) {
		return
	}
	moved := dockDetach(host, []int{model})
	s.pruneHost(host)
	if len(moved) == 0 {
		return
	}
	n := float32(len(s.layout.Floating))
	off := dockFloatCascadeStart + dockFloatCascade*n
	s.addFloat(moved, off, off)
}

// moveTabToEdge docks one tab of host along an edge of the whole layout,
// the keyboard's way to the move a drag makes.
func (s *dockRenderState) moveTabToEdge(host dockHost, model int, edge DockEdge) {
	d := dockDrag{host: host, indexes: []int{model}}
	if !s.allowsDrop(d, DockDropTarget{Node: s.layout.Root, Edge: edge, Split: true}) {
		return
	}
	moved := dockDetach(host, []int{model})
	s.pruneHost(host)
	if len(moved) == 0 {
		return
	}
	node := NewDockTabset(moved...)
	if s.layout.Root == nil {
		s.layout.Root = node
		return
	}
	vertical := edge == DockTop || edge == DockBottom
	split := &DockNode{Type: DockSplitNode, Vertical: vertical, Ratio: 50}
	if edge == DockLeft || edge == DockTop {
		split.First, split.Second = node, s.layout.Root
	} else {
		split.First, split.Second = s.layout.Root, node
	}
	s.layout.Root = split
}

// addFloat appends a floating panel of tabs near x, y, within the dock.
func (s *dockRenderState) addFloat(tabs []DockTab, x, y float32) {
	if len(tabs) == 0 {
		return
	}
	db := s.dock.LayoutBounds()
	w, h := dockFloatWidth, dockFloatHeight
	if db.W > 0 && db.W < w {
		w = db.W
	}
	if db.H > 0 && db.H < h {
		h = db.H
	}
	if db.W > 0 {
		x = max(0, min(x, db.W-w))
	} else {
		x = max(0, x)
	}
	if db.H > 0 {
		y = max(0, min(y, db.H-h))
	} else {
		y = max(0, y)
	}
	s.layout.Floating = append(s.layout.Floating, DockFloat{
		ID:   dockNextID(s.layout, "dock-float-"),
		X:    x,
		Y:    y,
		W:    w,
		H:    h,
		Tabs: tabs,
	})
}
