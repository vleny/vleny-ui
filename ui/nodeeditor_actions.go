package vlenyui

import (
	"math"
	"slices"
	"sort"

	"github.com/vleny/vleny-ui/ui/graph"
)

// NodeEditorAxis chooses the direction of an alignment or distribution.
type NodeEditorAxis uint8

const (
	// NodeEditorX works left to right.
	NodeEditorX NodeEditorAxis = iota
	// NodeEditorY works top to bottom.
	NodeEditorY
)

// NodeEditorAlignment chooses the edge or centre an alignment uses.
type NodeEditorAlignment uint8

const (
	NodeEditorAlignStart NodeEditorAlignment = iota
	NodeEditorAlignCenter
	NodeEditorAlignEnd
)

// AlignSelection moves the selected nodes to a shared edge or centre. It
// needs at least two nodes and returns whether anything moved.
func (s *NodeEditorState) AlignSelection(axis NodeEditorAxis, align NodeEditorAlignment) bool {
	if s == nil || s.props.Behavior.ReadOnly {
		return false
	}
	g := s.active
	if g == nil {
		return false
	}
	ids := s.Selection.NodeIDs()
	if len(ids) < 2 {
		return false
	}
	var bounds graph.Rect
	for _, id := range ids {
		if n := g.Node(id); n != nil {
			bounds = bounds.Union(g.NodeBounds(n, s.props.Registry))
		}
	}
	if bounds.Empty() {
		return false
	}
	before := map[graph.NodeID]graph.Point{}
	after := map[graph.NodeID]graph.Point{}
	for _, id := range ids {
		n := g.Node(id)
		if n == nil {
			continue
		}
		size := g.NodeSize(n, s.props.Registry)
		next := n.Position
		switch axis {
		case NodeEditorX:
			switch align {
			case NodeEditorAlignStart:
				next.X = bounds.X
			case NodeEditorAlignCenter:
				next.X = bounds.X + (bounds.W-size.W)/2
			case NodeEditorAlignEnd:
				next.X = bounds.Right() - size.W
			}
		case NodeEditorY:
			switch align {
			case NodeEditorAlignStart:
				next.Y = bounds.Y
			case NodeEditorAlignCenter:
				next.Y = bounds.Y + (bounds.H-size.H)/2
			case NodeEditorAlignEnd:
				next.Y = bounds.Bottom() - size.H
			}
		}
		if next != n.Position {
			before[id] = n.Position
			after[id] = next
		}
	}
	if len(after) == 0 {
		return false
	}
	cmd := graph.NewMoveNodes(before, after, "")
	cmd.Name = "Align"
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.updateGeometryFor(ids)
	s.invalidate()
	s.pendingChange(NodeEditorChangeMove, "Align", ids, nil)
	return true
}

// DistributeSelection spaces at least three selected nodes evenly between the
// first and last along the axis, keeping those two where they are.
func (s *NodeEditorState) DistributeSelection(axis NodeEditorAxis) bool {
	if s == nil || s.props.Behavior.ReadOnly {
		return false
	}
	g := s.active
	if g == nil {
		return false
	}
	ids := s.Selection.NodeIDs()
	if len(ids) < 3 {
		return false
	}
	type entry struct {
		id     graph.NodeID
		center float64
		size   graph.Size
	}
	items := make([]entry, 0, len(ids))
	for _, id := range ids {
		n := g.Node(id)
		if n == nil {
			continue
		}
		size := g.NodeSize(n, s.props.Registry)
		c := n.Position.X + size.W/2
		if axis == NodeEditorY {
			c = n.Position.Y + size.H/2
		}
		items = append(items, entry{id: id, center: c, size: size})
	}
	if len(items) < 3 {
		return false
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].center != items[j].center {
			return items[i].center < items[j].center
		}
		return items[i].id < items[j].id
	})
	first, last := items[0].center, items[len(items)-1].center
	step := (last - first) / float64(len(items)-1)
	before := map[graph.NodeID]graph.Point{}
	after := map[graph.NodeID]graph.Point{}
	for i, it := range items {
		n := g.Node(it.id)
		if n == nil {
			continue
		}
		next := n.Position
		if axis == NodeEditorX {
			next.X = first + step*float64(i) - it.size.W/2
		} else {
			next.Y = first + step*float64(i) - it.size.H/2
		}
		if next != n.Position {
			before[it.id] = n.Position
			after[it.id] = next
		}
	}
	if len(after) == 0 {
		return false
	}
	cmd := graph.NewMoveNodes(before, after, "")
	cmd.Name = "Distribute"
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.updateGeometryFor(ids)
	s.invalidate()
	s.pendingChange(NodeEditorChangeMove, "Distribute", ids, nil)
	return true
}

// RaiseSelection puts the selected nodes above every other node, keeping their
// relative order. Unlike RaiseOnSelect, it is one undoable edit.
func (s *NodeEditorState) RaiseSelection() bool {
	if s == nil || s.props.Behavior.ReadOnly {
		return false
	}
	g := s.active
	if g == nil {
		return false
	}
	ids := s.Selection.NodeIDs()
	if len(ids) == 0 {
		return false
	}
	selected := make(map[graph.NodeID]bool, len(ids))
	for _, id := range ids {
		if g.Node(id) != nil {
			selected[id] = true
		}
	}
	if len(selected) == 0 {
		return false
	}
	top := 0
	haveOther := false
	for _, n := range g.Nodes() {
		if n != nil && !selected[n.ID] {
			if !haveOther || n.Z > top {
				top = n.Z
			}
			haveOther = true
		}
	}
	if !haveOther {
		return false
	}
	nodes := make([]*graph.Node, 0, len(selected))
	for id := range selected {
		nodes = append(nodes, g.Node(id))
	}
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].Z != nodes[j].Z {
			return nodes[i].Z < nodes[j].Z
		}
		return nodes[i].ID < nodes[j].ID
	})
	before := make(map[graph.NodeID]graph.NodeState, len(nodes))
	after := make(map[graph.NodeID]graph.NodeState, len(nodes))
	next := top + 1
	for _, n := range nodes {
		b := graph.StateOf(n)
		a := b
		if a.Z < next {
			a.Z = next
		}
		if a.Z+1 > next {
			next = a.Z + 1
		}
		if a.Z == b.Z {
			continue
		}
		before[n.ID] = b
		after[n.ID] = a
	}
	if len(after) == 0 {
		return false
	}
	cmd := graph.NewSetNodeStates(before, after, "", "Raise")
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.fullGeometry()
	s.proj.diagRev = 0
	s.invalidate()
	s.pendingChange(NodeEditorChangeProperty, "Raise", ids, nil)
	return true
}

// BundleSelection cinches the selected edges. With ties also selected, it
// adds the edges to each of those ties instead of making a new one, leaving
// their anchors, titles and colors alone; title names a new tie only. A new
// tie needs at least two wires: one wire has nothing to bundle, so it would
// only draw a strap around nothing. It returns whether the graph changed.
func (s *NodeEditorState) BundleSelection(title string) bool {
	if s == nil || s.props.Behavior.ReadOnly {
		return false
	}
	g := s.active
	if g == nil {
		return false
	}
	edges := s.Selection.EdgeIDs()
	if len(edges) == 0 {
		return false
	}
	if ties := s.Selection.BundleIDs(); len(ties) > 0 {
		return s.addEdgesToTies(ties, edges)
	}
	if len(edges) < 2 {
		return false
	}
	at, ok := s.bundleAnchor(edges)
	if !ok {
		return false
	}
	// The same wires at the same place would hide a second tie under the
	// first, and the next delete would look broken. Select the existing one.
	if b := s.bundleCoversAt(edges, at); b != nil {
		s.Selection.Clear()
		s.Selection.AddBundle(b.ID)
		s.selectionChanged()
		s.invalidate()
		return false
	}
	cmd := graph.NewBundleEdges(g, edges, at, title, "")
	if cmd == nil {
		return false
	}
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.Selection.Clear()
	if cmd.Created.Valid() {
		s.Selection.AddBundle(cmd.Created)
	}
	s.selectionChanged()
	s.fullGeometry()
	s.proj.diagRev = 0
	s.pendingChange(NodeEditorChangeBundle, cmd.Label(), nil, edges, bundleRefs([]graph.BundleID{cmd.Created})...)
	s.invalidate()
	return true
}

// addEdgesToTies adds edges to every selected tie through one command. A tie
// keeps its anchor, title and color; members already present are left alone.
func (s *NodeEditorState) addEdgesToTies(ties []graph.BundleID, edges []graph.EdgeID) bool {
	g := s.active
	if g == nil {
		return false
	}
	before := bundleSnapshot(g)
	after := bundleSnapshot(g)
	var added []graph.EdgeID
	seen := make(map[graph.EdgeID]bool, len(edges))
	changed := false
	for _, id := range ties {
		b := after[id]
		if b == nil {
			continue
		}
		for _, e := range edges {
			if g.Edge(e) == nil || slices.Contains(b.Edges, e) {
				continue
			}
			b.Edges = append(b.Edges, e)
			changed = true
			if !seen[e] {
				seen[e] = true
				added = append(added, e)
			}
		}
		slices.Sort(b.Edges)
	}
	if !changed {
		return false
	}
	cmd := &graph.BundlesCommand{Name: "Tie", Before: before, After: after}
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.selectSurvivingBundles(g, ties)
	s.fullGeometry()
	s.proj.diagRev = 0
	s.pendingChange(NodeEditorChangeBundle, cmd.Label(), nil, added, bundleRefs(ties)...)
	s.invalidate()
	return true
}

// removeEdgesFromTies pulls edges out of every selected tie through one
// command. The ties keep their anchors and remaining members; a tie left with
// fewer than two wires goes away with the command, since a strap around one
// wire has nothing to bundle.
func (s *NodeEditorState) removeEdgesFromTies(ties []graph.BundleID, edges []graph.EdgeID) bool {
	g := s.active
	if g == nil {
		return false
	}
	drop := make(map[graph.EdgeID]bool, len(edges))
	for _, id := range edges {
		drop[id] = true
	}
	before := bundleSnapshot(g)
	after := bundleSnapshot(g)
	var removed []graph.EdgeID
	seen := make(map[graph.EdgeID]bool, len(edges))
	changed := false
	for _, id := range ties {
		b := after[id]
		if b == nil {
			continue
		}
		kept := b.Edges[:0]
		pulled := false
		for _, e := range b.Edges {
			if !drop[e] {
				kept = append(kept, e)
				continue
			}
			changed, pulled = true, true
			if !seen[e] {
				seen[e] = true
				removed = append(removed, e)
			}
		}
		b.Edges = kept
		if pulled && len(b.Edges) < 2 {
			delete(after, id)
		}
	}
	if !changed {
		return false
	}
	cmd := &graph.BundlesCommand{Name: "Untie", Before: before, After: after}
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.selectSurvivingBundles(g, ties)
	s.fullGeometry()
	s.proj.diagRev = 0
	s.pendingChange(NodeEditorChangeBundle, cmd.Label(), nil, removed, bundleRefs(ties)...)
	s.invalidate()
	return true
}

// bundleSnapshot clones every tie into the shape a BundlesCommand keeps, so
// the before and after sets never share an edges slice.
func bundleSnapshot(g *graph.Graph) map[graph.BundleID]*graph.Bundle {
	out := make(map[graph.BundleID]*graph.Bundle, g.BundleCount())
	for id, b := range g.Bundles() {
		cp := *b
		cp.Edges = slices.Clone(b.Edges)
		out[id] = &cp
	}
	return out
}

// selectSurvivingBundles replaces the selection with the ties that still
// exist after an edit.
func (s *NodeEditorState) selectSurvivingBundles(g *graph.Graph, ids []graph.BundleID) {
	s.Selection.Clear()
	for _, id := range ids {
		if g.Bundle(id) != nil {
			s.Selection.AddBundle(id)
		}
	}
	s.selectionChanged()
}

// bundleAnchor is where a tie over ids would sit. It starts from the average
// port-to-port midpoint, then samples the members' untied routes for a spot
// where they run closest together, near the middle of the run and clear of
// node bodies, group frames and notes. Routes are read untied on purpose:
// ports and waypoints do not move when a tie bends a wire, so repeating the
// action lands where the tie already is instead of drifting to a second one.
func (s *NodeEditorState) bundleAnchor(ids []graph.EdgeID) (graph.Point, bool) {
	g := s.active
	if g == nil {
		return graph.Point{}, false
	}
	var mid graph.Point
	paths := make([]graph.Path, 0, len(ids))
	count := 0
	for _, id := range ids {
		e := g.Edge(id)
		if e == nil {
			continue
		}
		from, to, ok := s.edgePortPoints(e)
		if !ok {
			continue
		}
		mid = mid.Add(from.Add(to).Mul(0.5))
		count++
		if path, ok := s.edgeBasePath(e); ok && len(path) > 0 {
			paths = append(paths, path)
		}
	}
	if count == 0 {
		return graph.Point{}, false
	}
	mid = mid.Mul(1 / float64(count))
	if len(paths) == 0 {
		return mid, true
	}
	return s.tieAnchor(paths, mid), true
}

// tieAnchor picks the best tie spot from points along the member routes. A
// good spot sits close to every member, near the middle of the run they cover,
// and clear of what the canvas draws there; the cost sums those pulls, so a tie
// leaves a node or group when a wire offers a spot nearby that fits as well.
func (s *NodeEditorState) tieAnchor(paths []graph.Path, mid graph.Point) graph.Point {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, p := range paths {
		r := p.Bounds()
		minX, minY = math.Min(minX, r.X), math.Min(minY, r.Y)
		maxX, maxY = math.Max(maxX, r.Right()), math.Max(maxY, r.Bottom())
	}
	bounds := graph.Rect{X: minX, Y: minY, W: maxX - minX, H: maxY - minY}
	field := s.tieAnchorField(paths, bounds)
	best := mid
	bestCost := field.cost(best)
	consider := func(at graph.Point) {
		if cost := field.cost(at); cost < bestCost-1e-9 {
			best, bestCost = at, cost
		}
	}
	for _, p := range paths {
		for _, c := range p {
			for i := 1; i < tieAnchorSteps; i++ {
				consider(c.At(float64(i) / tieAnchorSteps))
			}
		}
	}
	return best
}

// tieAnchorSteps is how many points a tie samples along each segment of a
// member route. Interior points only: a port or waypoint is where wires meet,
// not where a tie has room.
const tieAnchorSteps = 6

// tieAnchorField is the scored layout a tie chooses from: the member routes,
// the centre and span of the run they cover, and the boxes a tie should not
// cover.
type tieAnchorField struct {
	paths     []graph.Path
	center    graph.Point
	span      float64
	obstacles []tieObstacle
}

// tieObstacle is a box the canvas draws that a tie should give room to.
// border boxes only matter near their outline, which is where a group's title
// and frame sit; a tie deep inside a group covers only its faint background.
type tieObstacle struct {
	rect   graph.Rect
	weight float64
	border bool
}

// tieAnchorField gathers the members' routes and the boxes near them that a
// tie should clear.
func (s *NodeEditorState) tieAnchorField(paths []graph.Path, bounds graph.Rect) tieAnchorField {
	field := tieAnchorField{
		paths:  paths,
		center: bounds.Center(),
		span:   math.Max(1, math.Max(bounds.W, bounds.H)),
	}
	for _, id := range s.proj.nodeGrid.Query(bounds.Inflate(float64(nodeBundleClear))) {
		gm := s.proj.geom[id]
		if gm == nil || gm.hidden {
			continue
		}
		field.obstacles = append(field.obstacles, tieObstacle{rect: gm.rect, weight: 6})
	}
	for _, gr := range s.proj.groups {
		if gr == nil {
			continue
		}
		if frame := groupFrame(gr); !frame.Empty() {
			field.obstacles = append(field.obstacles, tieObstacle{rect: frame, weight: 2.5, border: true})
		}
	}
	for _, an := range s.proj.annotations {
		if an == nil || an.Rect.Empty() {
			continue
		}
		field.obstacles = append(field.obstacles, tieObstacle{rect: an.Rect, weight: 3})
	}
	return field
}

// cost ranks one candidate anchor, lower being a better tie. Wires score by
// how far they run from the point, the run's middle by its distance from the
// centre, and obstacles by how far into the tie's clearance they sit.
func (f tieAnchorField) cost(at graph.Point) float64 {
	crowd := float64(nodeBundleCrowd)
	var spread float64
	for _, p := range f.paths {
		spread += p.Distance(at) / crowd
	}
	cost := spread / float64(len(f.paths))
	cost += at.Distance(f.center) / f.span * 5
	clear := float64(nodeBundleClear)
	for _, o := range f.obstacles {
		d := rectDistance(o.rect, at)
		if o.border {
			// Inside the outline counts as distance to its nearest side,
			// negative, so only the rim and title bar pull on the tie.
			dx := math.Min(at.X-o.rect.X, o.rect.Right()-at.X)
			dy := math.Min(at.Y-o.rect.Y, o.rect.Bottom()-at.Y)
			if inner := math.Min(dx, dy); inner >= 0 {
				d = -inner
			}
		}
		cost += tieClearanceCost(d, clear, o.weight)
	}
	return cost
}

// tieClearanceCost rises to weight at a box and fades to zero at the edge of
// the tie's clearance.
func tieClearanceCost(d, clear, weight float64) float64 {
	d = math.Abs(d)
	if d >= clear {
		return 0
	}
	return weight * (clear - d) / clear
}

// rectDistance is how far p sits outside r, zero when p is inside.
func rectDistance(r graph.Rect, p graph.Point) float64 {
	dx := math.Max(math.Max(r.X-p.X, p.X-r.Right()), 0)
	dy := math.Max(math.Max(r.Y-p.Y, p.Y-r.Bottom()), 0)
	return math.Hypot(dx, dy)
}

// bundleCoversAt returns the existing tie that already cinches exactly edges
// at at. Cinching there again is a no-op, so the shortcut selects that tie
// instead of hiding a second one under it; the preview uses the same answer to
// stay in step with the action.
func (s *NodeEditorState) bundleCoversAt(edges []graph.EdgeID, at graph.Point) *graph.Bundle {
	if s.active == nil {
		return nil
	}
	for _, b := range s.active.Bundles() {
		if len(b.Edges) == len(edges) && sameEdgeSet(b.Edges, edges) && b.At.Distance(at) <= 1e-6 {
			return b
		}
	}
	return nil
}

// sameEdgeSet reports whether two edge lists hold the same IDs.
func sameEdgeSet(a, b []graph.EdgeID) bool {
	if len(a) != len(b) {
		return false
	}
	seen := make(map[graph.EdgeID]bool, len(a))
	for _, id := range a {
		seen[id] = true
	}
	for _, id := range b {
		if !seen[id] {
			return false
		}
	}
	return true
}

// UnbundleSelection removes ties, or edges from ties. With a tie and edges
// selected it pulls those edges out of the tie and keeps the rest; with only
// ties selected it removes them; with only edges selected it removes every tie
// they run through. Edges always stay connected.
func (s *NodeEditorState) UnbundleSelection() bool {
	if s == nil || s.props.Behavior.ReadOnly {
		return false
	}
	g := s.active
	if g == nil {
		return false
	}
	ids := s.Selection.BundleIDs()
	if len(ids) == 0 {
		// Untying by wires is the convenient mirror of tying them: with no
		// tie selected, undo every tie the selected edges run through. The
		// graph is the source of truth here, so a tie whose wires are hidden
		// in a collapsed group still comes off.
		in := make(map[graph.EdgeID]bool)
		for _, id := range s.Selection.EdgeIDs() {
			in[id] = true
		}
		for _, b := range g.SortedBundles() {
			for _, id := range b.Edges {
				if in[id] {
					ids = append(ids, b.ID)
					break
				}
			}
		}
	} else if edges := s.Selection.EdgeIDs(); len(edges) > 0 {
		return s.removeEdgesFromTies(ids, edges)
	}
	if len(ids) == 0 {
		return false
	}
	cmd := graph.NewUnbundle(g, ids, "")
	if cmd == nil {
		return false
	}
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.Selection.Clear()
	s.selectionChanged()
	s.fullGeometry()
	s.proj.diagRev = 0
	s.pendingChange(NodeEditorChangeBundle, cmd.Label(), nil, nil, bundleRefs(ids)...)
	s.invalidate()
	return true
}

// SetSelectionDisabled disables or enables every selected node.
func (s *NodeEditorState) SetSelectionDisabled(disabled bool) bool {
	return s.setSelectionStates("Disable", func(n *graph.Node) {
		n.Disabled = disabled
	})
}

// SetSelectionBypassed bypasses or restores every selected node.
func (s *NodeEditorState) SetSelectionBypassed(bypassed bool) bool {
	return s.setSelectionStates("Bypass", func(n *graph.Node) {
		n.Bypassed = bypassed
	})
}

// SetSelectionCollapsed folds or unfolds every selected node.
func (s *NodeEditorState) SetSelectionCollapsed(collapsed bool) bool {
	return s.setSelectionStates("Collapse", func(n *graph.Node) {
		n.Collapsed = collapsed
	})
}

// ToggleSelectionCollapsed flips each selected node's folded state.
func (s *NodeEditorState) ToggleSelectionCollapsed() bool {
	return s.setSelectionStates("Collapse", func(n *graph.Node) {
		n.Collapsed = !n.Collapsed
	})
}

// ToggleSelectionBreakpoints sets or clears a breakpoint on every selected
// node through the runtime overlay. It does nothing without a Runtime.
func (s *NodeEditorState) ToggleSelectionBreakpoints(on bool) bool {
	if s == nil || s.props.Runtime == nil {
		return false
	}
	ids := s.Selection.NodeIDs()
	if len(ids) == 0 {
		return false
	}
	for _, id := range ids {
		s.props.Runtime.SetBreakpoint(id, on)
	}
	s.invalidate()
	return true
}

func (s *NodeEditorState) setSelectionStates(label string, edit func(*graph.Node)) bool {
	g := s.active
	if s == nil || s.props.Behavior.ReadOnly || g == nil {
		return false
	}
	ids := s.Selection.NodeIDs()
	if len(ids) == 0 {
		return false
	}
	before := map[graph.NodeID]graph.NodeState{}
	after := map[graph.NodeID]graph.NodeState{}
	for _, id := range ids {
		n := g.Node(id)
		if n == nil {
			continue
		}
		prev := graph.StateOf(n)
		cp := *n
		cp.Data = nil
		edit(&cp)
		if cp.Collapsed == prev.Collapsed && cp.Disabled == prev.Disabled && cp.Bypassed == prev.Bypassed {
			continue
		}
		before[id] = prev
		after[id] = graph.NodeState{
			Title: cp.Title, Position: cp.Position, Size: cp.Size, Z: cp.Z,
			Collapsed: cp.Collapsed, Disabled: cp.Disabled, Bypassed: cp.Bypassed,
			Group: cp.Group, Data: prev.Data,
		}
	}
	if len(after) == 0 {
		return false
	}
	cmd := graph.NewSetNodeStates(before, after, "", label)
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.fullGeometry()
	s.proj.diagRev = 0
	s.invalidate()
	s.pendingChange(NodeEditorChangeProperty, label, ids, nil)
	return true
}
