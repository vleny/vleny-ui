package vlenyui

import (
	"math"
	"slices"
	"sort"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeGeom is one node's projection into world space: its box, its header and
// the centres of its ports. The map is reused between rebuilds so a drag does
// not allocate a map per node per frame.
type nodeGeom struct {
	rect   graph.Rect
	header graph.Rect
	ports  map[graph.PortID]graph.Point
	ins    int
	outs   int
	hidden bool
}

// nodeEditorGuide is one alignment line shown while dragging: vertical lines
// carry an X and a Y range, horizontal ones the reverse.
type nodeEditorGuide struct {
	vertical bool
	pos      float64
	from, to float64
}

func (s *NodeEditorState) rebuildGeometry() {
	g := s.active
	if g == nil {
		return
	}
	s.ensure()
	s.proj.geomGen++
	reg := s.props.Registry
	s.proj.graph = g
	s.proj.nodes = g.SortedNodes()
	s.proj.groups = g.SortedGroups()
	s.proj.annotations = g.SortedAnnotations()
	s.proj.bundles = g.SortedBundles()

	s.proj.hidden = make(map[graph.GroupID]bool, g.GroupCount())
	for id, gr := range g.Groups() {
		if gr != nil && gr.Collapsed {
			s.proj.hidden[id] = true
		}
	}

	seen := make(map[graph.NodeID]bool, g.NodeCount())
	for _, n := range s.proj.nodes {
		if n == nil {
			continue
		}
		seen[n.ID] = true
		geom := s.proj.geom[n.ID]
		if geom == nil {
			geom = &nodeGeom{ports: map[graph.PortID]graph.Point{}}
			s.proj.geom[n.ID] = geom
		}
		size := g.NodeSize(n, reg)
		geom.rect = graph.Rect{X: n.Position.X, Y: n.Position.Y, W: size.W, H: size.H}
		geom.header = graph.Rect{X: geom.rect.X, Y: geom.rect.Y, W: size.W, H: float64(nodeHeaderHeight)}
		if geom.header.H > geom.rect.H {
			geom.header.H = geom.rect.H
		}
		geom.hidden = n.Group != 0 && s.proj.hidden[n.Group]
		layoutNodePorts(g, n, geom)
		if geom.hidden {
			s.proj.nodeGrid.Remove(n.ID)
		} else {
			s.proj.nodeGrid.Insert(n.ID, geom.rect)
		}
	}
	for id := range s.proj.geom {
		if !seen[id] {
			delete(s.proj.geom, id)
			s.proj.nodeGrid.Remove(id)
		}
	}

	seenEdges := make(map[graph.EdgeID]bool, g.EdgeCount())
	s.proj.connected = make(map[graph.PortID]bool, g.PortCount())
	s.proj.bundleDir = make(map[graph.BundleID]graph.Point)
	s.proj.bundleLanes = make(map[graph.EdgeID][]nodeLane)
	s.proj.nodeEdgeIDs = make(map[graph.NodeID][]graph.EdgeID, len(s.proj.nodes))
	for _, b := range s.proj.bundles {
		s.layoutBundle(g, b)
	}
	for _, e := range g.Edges() {
		if e == nil {
			continue
		}
		if from, to := g.Port(e.From), g.Port(e.To); from != nil && to != nil {
			s.proj.nodeEdgeIDs[from.Node] = append(s.proj.nodeEdgeIDs[from.Node], e.ID)
			if to.Node != from.Node {
				s.proj.nodeEdgeIDs[to.Node] = append(s.proj.nodeEdgeIDs[to.Node], e.ID)
			}
		}
		p, ok := s.edgePath(e)
		if !ok {
			continue
		}
		seenEdges[e.ID] = true
		s.proj.connected[e.From] = true
		s.proj.connected[e.To] = true
		s.proj.paths[e.ID] = p
		s.proj.edgeGrid.Insert(e.ID, edgeIndexRect(p.Bounds()))
	}
	for id := range s.proj.paths {
		if !seenEdges[id] {
			delete(s.proj.paths, id)
			s.proj.edgeGrid.Remove(id)
		}
	}
}

// edgeIndexRect pads a route's bounds so the grid keeps it even when the
// route is a straight horizontal or vertical line with zero thickness.
func edgeIndexRect(r graph.Rect) graph.Rect {
	pad := float64(nodeEdgeHitWidth)
	return graph.Rect{X: r.X - pad, Y: r.Y - pad, W: r.W + 2*pad, H: r.H + 2*pad}
}

// bundleFlow is the direction a tie's band crosses at at: the run of its
// member wires through the point, taken from the ties on either side of it
// along each wire. A harness is a straight run between two ties, so both read
// the same chord and stay parallel instead of following each wire's own bend;
// a lone tie falls back to edgeFlow and still sits square to a bent wire.
// extra joins the lookup without being in the graph, which lets a preview lay
// out the ties a tie that does not exist yet would change.
func (s *NodeEditorState) bundleFlow(g *graph.Graph, ids []graph.EdgeID, at graph.Point, skip graph.BundleID, extra *graph.Bundle) graph.Point {
	var sum graph.Point
	tied := false
	for _, id := range ids {
		e := g.Edge(id)
		if e == nil {
			continue
		}
		from, to, ok := s.edgePortPoints(e)
		if !ok {
			continue
		}
		dir, ok := s.tieRun(g, e, from, to, at, skip, extra)
		if !ok {
			continue
		}
		sum = sum.Add(dir)
		tied = true
	}
	if l := sum.Length(); tied && l > 0.001 {
		return sum.Mul(1 / l)
	}
	return s.edgeFlow(ids, at)
}

// tieRun is the direction e runs through at, read from the ties it already
// crosses: the chord from the tie before at to the tie after it, or the run
// into at when only one side has a tie. It reports false when at has no other
// tie on this wire, so a wire with no harness keeps its own direction.
func (s *NodeEditorState) tieRun(g *graph.Graph, e *graph.Edge, from, to, at graph.Point, skip graph.BundleID, extra *graph.Bundle) (graph.Point, bool) {
	travel := to.Sub(from)
	sq := travel.Dot(travel)
	if sq < 1 {
		return graph.Point{}, false
	}
	progress := func(p graph.Point) float64 { return p.Sub(from).Dot(travel) / sq }
	here := progress(at)
	before, after := graph.Point{}, graph.Point{}
	hasBefore, hasAfter := false, false
	best, nextBest := math.Inf(-1), math.Inf(1)
	consider := func(b *graph.Bundle) {
		if b == nil || b.ID == skip {
			return
		}
		p := progress(b.At)
		switch {
		case p < here && p > best:
			best, before, hasBefore = p, b.At, true
		case p > here && p < nextBest:
			nextBest, after, hasAfter = p, b.At, true
		}
	}
	for _, b := range g.BundlesOfEdge(e.ID) {
		consider(b)
	}
	if extra != nil && slices.Contains(extra.Edges, e.ID) {
		consider(extra)
	}
	var run graph.Point
	switch {
	case hasBefore && hasAfter:
		run = after.Sub(before)
	case hasBefore:
		run = at.Sub(before)
	case hasAfter:
		run = after.Sub(at)
	default:
		return graph.Point{}, false
	}
	if l := run.Length(); l > 0.001 {
		return run.Mul(1 / l), true
	}
	return graph.Point{}, false
}

// edgeFlow is the average direction the given edges run at at, where a lone
// tie cinches them. The direction is the wire's own travel there, not the
// chord between its ports, so a band sits square to a bent wire instead of
// tilted by the angle across the canvas.
func (s *NodeEditorState) edgeFlow(ids []graph.EdgeID, at graph.Point) graph.Point {
	var sum graph.Point
	for _, id := range ids {
		e := s.active.Edge(id)
		if e == nil {
			continue
		}
		if dir, ok := s.edgeDirAt(e, at); ok {
			sum = sum.Add(dir)
		}
	}
	if l := sum.Length(); l > 0.001 {
		return sum.Mul(1 / l)
	}
	return graph.Point{X: 1}
}

// edgeDirAt returns the unit direction e's route travels where it passes
// nearest at. The route is the untied one: a tie's own lanes would depend on
// the answer. Sampling each segment is enough to orient a band, and it lets a
// route with waypoints answer as readily as a single curve.
func (s *NodeEditorState) edgeDirAt(e *graph.Edge, at graph.Point) (graph.Point, bool) {
	path, ok := s.edgeBasePath(e)
	if !ok {
		return graph.Point{}, false
	}
	best := math.Inf(1)
	var dir graph.Point
	for _, c := range path {
		prev := c.P0
		for i := 1; i <= 24; i++ {
			next := c.At(float64(i) / 24)
			if seg := next.Sub(prev); seg.Length() > 0.001 {
				if d := pointSegmentDist(at, prev, next); d < best {
					best = d
					dir = seg.Mul(1 / seg.Length())
				}
			}
			prev = next
		}
	}
	if dir.Length() < 0.001 {
		return graph.Point{}, false
	}
	return dir, true
}

// pointSegmentDist is how far p sits from the segment a-b.
func pointSegmentDist(p, a, b graph.Point) float64 {
	ab := b.Sub(a)
	sq := ab.Dot(ab)
	if sq < 1e-9 {
		return p.Distance(a)
	}
	t := p.Sub(a).Dot(ab) / sq
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return p.Distance(a.Add(ab.Mul(t)))
}

// nodeLane is where one edge crosses one tie: the point on the band and the
// tie's flow direction there.
type nodeLane struct {
	bundle graph.BundleID
	at     graph.Point
	dir    graph.Point
}

// layoutBundle records how a tie routes its members: the flow direction its
// band crosses, and one lane per member across the band. Members are ordered
// by where they enter and leave the tie, so the wires keep their order through
// it and only cross away from the cinch. A member keeps lanes from its other
// ties.
func (s *NodeEditorState) layoutBundle(g *graph.Graph, b *graph.Bundle) {
	s.layoutTie(g, b, nil, s.proj.bundleDir, s.proj.bundleLanes)
}

// layoutTie lays one tie out into dirs and lanes. Lanes of the other ties are
// kept, so a moved tie only replaces its own; extra joins the flow lookup as a
// tie that is not in the graph yet.
func (s *NodeEditorState) layoutTie(
	g *graph.Graph, b *graph.Bundle, extra *graph.Bundle,
	dirs map[graph.BundleID]graph.Point, lanes map[graph.EdgeID][]nodeLane,
) {
	if g == nil || b == nil || len(b.Edges) == 0 {
		return
	}
	type member struct {
		id   graph.EdgeID
		key  float64
		from graph.Point
		to   graph.Point
	}
	members := make([]member, 0, len(b.Edges))
	for _, id := range b.Edges {
		e := g.Edge(id)
		if e == nil {
			continue
		}
		from, to, ok := s.edgePortPoints(e)
		if !ok {
			continue
		}
		members = append(members, member{id: id, from: from, to: to})
	}
	if len(members) == 0 {
		return
	}
	dir := s.bundleFlow(g, b.Edges, b.At, b.ID, extra)
	// The band runs across the flow, so the lanes spread along its normal.
	across := graph.Point{X: -dir.Y, Y: dir.X}
	for i := range members {
		a := members[i].from.Sub(b.At).Dot(across)
		z := members[i].to.Sub(b.At).Dot(across)
		members[i].key = (a + z) / 2
	}
	sort.SliceStable(members, func(i, j int) bool {
		if members[i].key != members[j].key {
			return members[i].key < members[j].key
		}
		return members[i].id < members[j].id
	})
	for _, m := range members {
		kept := lanes[m.id][:0]
		for _, lane := range lanes[m.id] {
			if lane.bundle != b.ID {
				kept = append(kept, lane)
			}
		}
		lanes[m.id] = kept
	}
	for i, m := range members {
		offset := (float64(i) - float64(len(members)-1)/2) * float64(nodeBundleLane)
		at := b.At.Add(across.Mul(offset))
		lanes[m.id] = append(lanes[m.id], nodeLane{bundle: b.ID, at: at, dir: dir})
	}
	for _, m := range members {
		orderLanes(lanes, m.id, m.from, m.to)
	}
	dirs[b.ID] = dir
}

// orderLanes sorts an edge's ties along its travel, so the route visits them
// from its port to the other in the order the wire meets them.
func orderLanes(lanes map[graph.EdgeID][]nodeLane, id graph.EdgeID, from, to graph.Point) {
	list := lanes[id]
	if len(list) < 2 {
		return
	}
	d := to.Sub(from)
	sq := d.Dot(d)
	progress := func(l nodeLane) float64 {
		if sq < 1 {
			return 0
		}
		return l.at.Sub(from).Dot(d) / sq
	}
	sort.SliceStable(list, func(i, j int) bool {
		pi, pj := progress(list[i]), progress(list[j])
		if pi != pj {
			return pi < pj
		}
		return list[i].bundle < list[j].bundle
	})
}

// layoutNodePorts places every port of a node, reusing the geometry's map.
func layoutNodePorts(g *graph.Graph, n *graph.Node, geom *nodeGeom) {
	ports := g.PortsOf(n.ID)
	sort.SliceStable(ports, func(i, j int) bool {
		if ports[i].Direction != ports[j].Direction {
			return ports[i].Direction > ports[j].Direction
		}
		if ports[i].Index != ports[j].Index {
			return ports[i].Index < ports[j].Index
		}
		return ports[i].Key < ports[j].Key
	})
	ins, outs := 0, 0
	for _, p := range ports {
		if p == nil {
			continue
		}
		if p.Direction == graph.In {
			ins++
		} else {
			outs++
		}
	}
	geom.ins, geom.outs = ins, outs
	// Drop ports that left the node since the last layout; the map is reused,
	// so a removed port would otherwise keep its old hit target.
	for pid := range geom.ports {
		delete(geom.ports, pid)
	}
	in, out := 0, 0
	for _, p := range ports {
		if p == nil {
			continue
		}
		var i int
		if p.Direction == graph.In {
			i = in
			in++
		} else {
			i = out
			out++
		}
		geom.ports[p.ID] = geomStatePortCenter(geom, n, p, i)
	}
}

// portCenter is where a port's dot sits on a node's edge. A collapsed node
// stacks its ports within the header so they stay clickable.
func geomStatePortCenter(geom *nodeGeom, n *graph.Node, p *graph.Port, i int) graph.Point {
	if n.Collapsed || geom.rect.H <= geom.header.H+1 {
		count := geom.ins
		if p.Direction == graph.Out {
			count = geom.outs
		}
		spread := float64(nodePortRowHeight) * 0.55
		if count > 1 {
			spread = minF(spread, (geom.header.H-2*float64(nodePortRadius))/float64(count-1))
		}
		y := geom.header.Center().Y + (float64(i)-float64(count-1)/2)*spread
		x := geom.rect.X
		if p.Direction == graph.Out {
			x = geom.rect.Right()
		}
		return graph.Point{X: x, Y: y}
	}
	y := geom.rect.Y + geom.header.H + float64(nodePortRowHeight)/2 + float64(i)*float64(nodePortRowHeight)
	y = minF(y, geom.rect.Bottom()-3)
	x := geom.rect.X
	if p.Direction == graph.Out {
		x = geom.rect.Right()
	}
	return graph.Point{X: x, Y: y}
}

// edgePortPoints returns the world points an edge runs between.
func (s *NodeEditorState) edgePortPoints(e *graph.Edge) (from, to graph.Point, ok bool) {
	from, to, _, _, ok = s.edgeEnds(e)
	return
}

// edgeEnds returns the two world points an edge runs between. A visible end
// keeps its port; a folded end moves to the frame side facing the other end,
// so a cross-boundary wire stays readable while the graph data still points at
// the original ports. The directions are the outward handle signs of a folded
// end, zero otherwise. An edge internal to one folded frame has no route.
func (s *NodeEditorState) edgeEnds(e *graph.Edge) (from, to graph.Point, fromDir, toDir int, ok bool) {
	g := s.active
	if g == nil || e == nil {
		return graph.Point{}, graph.Point{}, 0, 0, false
	}
	a, b := g.Port(e.From), g.Port(e.To)
	if a == nil || b == nil {
		return graph.Point{}, graph.Point{}, 0, 0, false
	}
	ga, gb := s.proj.geom[a.Node], s.proj.geom[b.Node]
	if ga == nil || gb == nil {
		return graph.Point{}, graph.Point{}, 0, 0, false
	}
	from, okFrom := ga.ports[a.ID]
	to, okTo := gb.ports[b.ID]
	if !okFrom || !okTo {
		return graph.Point{}, graph.Point{}, 0, 0, false
	}
	if ga.hidden && gb.hidden && nodeGroupOf(g, a.Node) == nodeGroupOf(g, b.Node) {
		// Both ends sit in one folded frame: the wire is internal and hides
		// with it.
		return graph.Point{}, graph.Point{}, 0, 0, false
	}
	if ga.hidden {
		p, dir, ok := s.collapsedAnchor(a.Node, to)
		if !ok {
			return graph.Point{}, graph.Point{}, 0, 0, false
		}
		from, fromDir = p, dir
	}
	if gb.hidden {
		p, dir, ok := s.collapsedAnchor(b.Node, from)
		if !ok {
			return graph.Point{}, graph.Point{}, 0, 0, false
		}
		to, toDir = p, dir
	}
	return from, to, fromDir, toDir, true
}

// edgeBasePath routes an untied edge. A folded end leaves its frame on the
// side it sits on, so its handle turns outward. Waypoints split the route into
// one segment per hop.
func (s *NodeEditorState) edgeBasePath(e *graph.Edge) (graph.Path, bool) {
	from, to, fromDir, toDir, ok := s.edgeEnds(e)
	if !ok {
		return nil, false
	}
	if len(e.Points) == 0 {
		if s.props.Behavior.EdgeStyle == NodeEditorEdgeStep {
			return stepPathDirs(from, to, fromDir, toDir), true
		}
		return graph.Path{s.baseCurve(from, to, fromDir, toDir)}, true
	}
	points := make([]graph.Point, 0, len(e.Points)+2)
	points = append(points, from)
	points = append(points, e.Points...)
	points = append(points, to)
	path := make(graph.Path, 0, len(points)-1)
	for i := 0; i+1 < len(points); i++ {
		switch s.props.Behavior.EdgeStyle {
		case NodeEditorEdgeStep:
			// The first and last legs carry the folded-end stubs; middle
			// legs are plain right-angle runs.
			aDir := 0
			if i == 0 {
				aDir = fromDir
			}
			bDir := 0
			if i+2 == len(points) {
				bDir = toDir
			}
			path = append(path, stepPathDirs(points[i], points[i+1], aDir, bDir)...)
			continue
		case NodeEditorEdgeStraight:
			path = append(path, linearCurve(points[i], points[i+1]))
			continue
		}
		c := graph.CubicBetween(points[i], points[i+1])
		if i == 0 {
			c = s.anchorCurveStart(c, from, fromDir)
		}
		if i+2 == len(points) {
			c = s.anchorCurveEnd(c, to, toDir)
		}
		path = append(path, c)
	}
	return path, true
}

// baseCurve is the single-segment route of an untied edge.
func (s *NodeEditorState) baseCurve(from, to graph.Point, fromDir, toDir int) graph.Curve {
	if s.props.Behavior.EdgeStyle == NodeEditorEdgeStraight {
		return linearCurve(from, to)
	}
	c := graph.CubicBetween(from, to)
	c = s.anchorCurveStart(c, from, fromDir)
	c = s.anchorCurveEnd(c, to, toDir)
	return c
}

// stepPath routes one leg as a right-angle run: horizontal from a to b's X,
// then vertical to b. The result is one segment when the leg is already
// axis-aligned, and two when it bends. A backwards leg (b left of a, the way
// a folded end or a dense layout can face) keeps the same rule, so the run
// still leaves a horizontally.
func stepPath(a, b graph.Point) graph.Path {
	return stepPathDirs(a, b, 0, 0)
}

// stepPathDirs is stepPath for a leg with folded ends. aDir and bDir are the
// outward handle signs of a folded end (zero otherwise): the wire leaves on
// that side and enters the other on its own side, so each such end gets a
// horizontal stub outward before the right-angle run. Without this a folded
// frame's wire would leave through the frame instead of clearing it.
func stepPathDirs(a, b graph.Point, aDir, bDir int) graph.Path {
	if aDir == 0 && bDir == 0 {
		return stepBetween(a, b)
	}
	stub := float64(nodeStepStub)
	start, end := a, b
	if aDir != 0 {
		start = graph.Point{X: a.X + stub*float64(aDir), Y: a.Y}
	}
	if bDir != 0 {
		end = graph.Point{X: b.X + stub*float64(bDir), Y: b.Y}
	}
	var path graph.Path
	if start != a {
		path = append(path, linearCurve(a, start))
	}
	path = append(path, stepBetween(start, end)...)
	if end != b {
		path = append(path, linearCurve(end, b))
	}
	return path
}

// stepBetween is the plain right-angle run between two points.
func stepBetween(a, b graph.Point) graph.Path {
	if a.Y == b.Y || a.X == b.X {
		return graph.Path{linearCurve(a, b)}
	}
	mid := graph.Point{X: b.X, Y: a.Y}
	return graph.Path{linearCurve(a, mid), linearCurve(mid, b)}
}

// anchorCurveStart turns a folded end's outgoing handle to its outward side.
func (s *NodeEditorState) anchorCurveStart(c graph.Curve, from graph.Point, dir int) graph.Curve {
	if dir != 0 {
		reach := c.P1.X - from.X
		c.P1 = graph.Point{X: from.X + reach*float64(dir), Y: from.Y}
	}
	return c
}

// anchorCurveEnd turns a folded end's incoming handle to its outward side.
func (s *NodeEditorState) anchorCurveEnd(c graph.Curve, to graph.Point, dir int) graph.Curve {
	if dir != 0 {
		reach := to.X - c.P2.X
		c.P2 = graph.Point{X: to.X + reach*float64(dir), Y: to.Y}
	}
	return c
}

// linkPreviewCurve shapes the wire a link drag draws. Each handle leaves
// along its port's own facing, so a drag off an input opens leftward instead
// of looping through its node, and a hovered output is met from its right,
// matching the tangent the finished edge will keep. A free pointer turns its
// handle toward the anchor, so the dangling tip meets the wire head on.
func (s *NodeEditorState) linkPreviewCurve(from, to graph.Point, target graph.PortID) graph.Curve {
	c := graph.CubicBetween(from, to)
	fromDir := 1
	if s.input.link.sourceDir != graph.Out {
		fromDir = -1
	}
	c = s.anchorCurveStart(c, from, fromDir)
	toDir := 0
	if target != 0 && s.active != nil {
		if p := s.active.Port(target); p != nil {
			if p.Direction == graph.Out {
				toDir = 1
			} else {
				toDir = -1
			}
		}
	}
	if toDir == 0 {
		if to.X < from.X {
			toDir = 1
		} else {
			toDir = -1
		}
	}
	return s.anchorCurveEnd(c, to, toDir)
}

// collapsedAnchor is where a port of a folded group meets its title bar. The
// side faces the other end; the height follows that end, clamped inside the
// bar. The sign is the outward direction a bezier handle should take.
func (s *NodeEditorState) collapsedAnchor(node graph.NodeID, toward graph.Point) (graph.Point, int, bool) {
	g := s.active
	if g == nil {
		return graph.Point{}, 0, false
	}
	n := g.Node(node)
	if n == nil || n.Group == 0 {
		return graph.Point{}, 0, false
	}
	gr := g.Group(n.Group)
	if gr == nil || !gr.Collapsed {
		return graph.Point{}, 0, false
	}
	r := groupFrame(gr)
	if r.Empty() {
		return graph.Point{}, 0, false
	}
	pad := minF(float64(nodeGroupHeader)*0.25, 6)
	y := clampf(toward.Y, r.Y+pad, r.Bottom()-pad)
	if toward.X < r.Center().X {
		return graph.Point{X: r.X, Y: y}, -1, true
	}
	return graph.Point{X: r.Right(), Y: y}, 1, true
}

func nodeGroupOf(g *graph.Graph, id graph.NodeID) graph.GroupID {
	if g == nil {
		return 0
	}
	if n := g.Node(id); n != nil {
		return n.Group
	}
	return 0
}

// edgePath routes one edge, then lets the host reshape the route.
func (s *NodeEditorState) edgePath(e *graph.Edge) (graph.Path, bool) {
	path, ok := s.defaultEdgePath(e)
	if !ok {
		return nil, false
	}
	return s.routeEdge(e, path), true
}

// routeEdge applies the host's EdgeRoute hook. The hook sees the route the
// default wire would take, so a host can bend one segment while keeping ties,
// folded ends and waypoints.
func (s *NodeEditorState) routeEdge(e *graph.Edge, path graph.Path) graph.Path {
	hook := s.props.Style.EdgeRoute
	if hook == nil || s.active == nil || s.tk == nil {
		return path
	}
	if len(s.proj.bundleLanes[e.ID]) > 0 {
		// A tie owns its members' routes: its lanes only line up while every
		// wire passes through the band, so a reshaped member would slip out
		// of it. The editor's tie routing wins over the host's shape.
		return path
	}
	g := s.active
	view := s.edgeView(e, path, g.Port(e.From), g.Port(e.To), float32(s.View.Normalized().Zoom))
	if routed := hook(view); len(routed) > 0 {
		return routed
	}
	return path
}

// defaultEdgePath routes one edge. An untied edge is the usual single cubic. A tied
// edge is a chain through its lanes, ordered along its travel, and meets each
// band along that tie's flow: the strands run parallel through every tie
// instead of all bending through one point, and the run between two ties
// stays a neat bundle.
func (s *NodeEditorState) defaultEdgePath(e *graph.Edge) (graph.Path, bool) {
	from, to, fromDir, toDir, ok := s.edgeEnds(e)
	if !ok {
		return nil, false
	}
	lanes := s.proj.bundleLanes[e.ID]
	if len(lanes) == 0 {
		path, ok := s.edgeBasePath(e)
		if !ok {
			return nil, false
		}
		return path, true
	}
	straight := s.props.Behavior.EdgeStyle == NodeEditorEdgeStraight
	step := s.props.Behavior.EdgeStyle == NodeEditorEdgeStep
	side := 1.0
	if to.X < from.X {
		side = -1
	}
	if fromDir != 0 {
		side = float64(fromDir)
	}
	along := graph.Point{X: side}
	endAlong := along
	if toDir != 0 {
		endAlong = graph.Point{X: float64(toDir)}
	}
	travel := to.Sub(from)
	if len(e.Points) > 0 {
		return s.edgePathThrough(from, to, along, endAlong, travel, lanes, e.Points, straight), true
	}
	points := make([]graph.Point, 0, len(lanes)+2)
	tangents := make([]graph.Point, 0, len(lanes)+2)
	points = append(points, from)
	tangents = append(tangents, along)
	for _, lane := range lanes {
		dir := lane.dir
		if dir.Length() < 0.001 {
			dir = along
		}
		// Follow the edge's own travel so a wire running against the
		// bundle average still leaves its port forward.
		if travel.Dot(dir) < 0 {
			dir = dir.Mul(-1)
		}
		points = append(points, lane.at)
		tangents = append(tangents, dir)
	}
	points = append(points, to)
	tangents = append(tangents, endAlong)
	if step {
		path := make(graph.Path, 0, 2*len(points))
		for i := 0; i+1 < len(points); i++ {
			aDir, bDir := 0, 0
			if i == 0 {
				aDir = fromDir
			}
			if i+2 == len(points) {
				bDir = toDir
			}
			path = append(path, stepPathDirs(points[i], points[i+1], aDir, bDir)...)
		}
		return path, true
	}
	path := make(graph.Path, 0, len(points)-1)
	for i := 0; i+1 < len(points); i++ {
		if straight {
			path = append(path, linearCurve(points[i], points[i+1]))
			continue
		}
		path = append(path, graph.CubicJoin(points[i], points[i+1], tangents[i], tangents[i+1]))
	}
	return path, true
}

// edgePathThrough merges a tied edge's lanes with its waypoints. Both are
// ordered by how far they sit along the port-to-port travel, so a wire meets
// its ties and its waypoints in the order the user drew them.
func (s *NodeEditorState) edgePathThrough(
	from, to, along, endAlong, travel graph.Point,
	lanes []nodeLane, points []graph.Point, straight bool,
) graph.Path {
	type stop struct {
		at       graph.Point
		dir      graph.Point
		progress float64
		order    int
	}
	sq := travel.Dot(travel)
	progress := func(p graph.Point) float64 {
		if sq < 1 {
			return 0
		}
		return p.Sub(from).Dot(travel) / sq
	}
	stops := make([]stop, 0, len(lanes)+len(points))
	for i, lane := range lanes {
		dir := lane.dir
		if dir.Length() < 0.001 {
			dir = along
		}
		if travel.Dot(dir) < 0 {
			dir = dir.Mul(-1)
		}
		stops = append(stops, stop{at: lane.at, dir: dir, progress: progress(lane.at), order: i})
	}
	for i, p := range points {
		stops = append(stops, stop{at: p, dir: along, progress: progress(p), order: len(lanes) + i})
	}
	sort.SliceStable(stops, func(i, j int) bool {
		if stops[i].progress != stops[j].progress {
			return stops[i].progress < stops[j].progress
		}
		return stops[i].order < stops[j].order
	})
	route := make([]graph.Point, 0, len(stops)+2)
	tangents := make([]graph.Point, 0, len(stops)+2)
	route = append(route, from)
	tangents = append(tangents, along)
	for _, st := range stops {
		route = append(route, st.at)
		tangents = append(tangents, st.dir)
	}
	route = append(route, to)
	tangents = append(tangents, endAlong)
	if s.props.Behavior.EdgeStyle == NodeEditorEdgeStep {
		path := make(graph.Path, 0, 2*len(route))
		for i := 0; i+1 < len(route); i++ {
			path = append(path, stepPath(route[i], route[i+1])...)
		}
		return path
	}
	path := make(graph.Path, 0, len(route)-1)
	for i := 0; i+1 < len(route); i++ {
		if straight {
			path = append(path, linearCurve(route[i], route[i+1]))
			continue
		}
		path = append(path, graph.CubicJoin(route[i], route[i+1], tangents[i], tangents[i+1]))
	}
	return path
}

// linearCurve is the cubic that draws the straight segment from a to b.
func linearCurve(a, b graph.Point) graph.Curve {
	return graph.Curve{
		P0: a,
		P1: a.Add(b.Sub(a).Mul(1.0 / 3)),
		P2: a.Add(b.Sub(a).Mul(2.0 / 3)),
		P3: b,
	}
}

// nodeQuery returns the node-index hits for a world rect, reusing the
// projection buffer.
func (s *NodeEditorState) nodeQuery(r graph.Rect) []graph.NodeID {
	s.proj.nodeIDs = s.proj.nodeGrid.QueryInto(s.proj.nodeIDs[:0], r)
	return s.proj.nodeIDs
}

// nodeQueryAt returns the node-index hits containing a world point.
func (s *NodeEditorState) nodeQueryAt(p graph.Point) []graph.NodeID {
	s.proj.nodeIDs = s.proj.nodeGrid.AtInto(s.proj.nodeIDs[:0], p)
	return s.proj.nodeIDs
}

// edgeQuery returns the edge-index hits for a world rect, reusing the
// projection buffer.
func (s *NodeEditorState) edgeQuery(r graph.Rect) []graph.EdgeID {
	s.proj.edgeIDs = s.proj.edgeGrid.QueryInto(s.proj.edgeIDs[:0], r)
	return s.proj.edgeIDs
}

// visibleNodes returns the projected nodes intersecting vis in stacking
// order. The result reuses the projection's buffer and is valid until the next
// call on the same state.
func (s *NodeEditorState) visibleNodes(vis graph.Rect) []*graph.Node {
	s.proj.nodeIDs = s.proj.nodeGrid.QueryInto(s.proj.nodeIDs[:0], vis)
	nodes := s.proj.visibleNodes[:0]
	for _, id := range s.proj.nodeIDs {
		gm := s.proj.geom[id]
		if gm == nil || gm.hidden {
			continue
		}
		if n := s.active.Node(id); n != nil {
			nodes = append(nodes, n)
		}
	}
	slices.SortFunc(nodes, nodeStackOrder)
	s.proj.visibleNodes = nodes
	return nodes
}

// visibleEdgeIDs returns the edge-index hits intersecting vis in ID order.
func (s *NodeEditorState) visibleEdgeIDs(vis graph.Rect) []graph.EdgeID {
	ids := s.proj.edgeGrid.QueryInto(s.proj.edgeIDs[:0], vis)
	slices.Sort(ids)
	s.proj.edgeIDs = ids
	return ids
}

func nodeStackOrder(a, b *graph.Node) int {
	if a.Z != b.Z {
		if a.Z < b.Z {
			return -1
		}
		return 1
	}
	if a.ID < b.ID {
		return -1
	}
	if a.ID > b.ID {
		return 1
	}
	return 0
}

// updateGeometryFor refreshes only the given nodes and their edges after a drag
// applied a command. It keeps a 5,000-node drag from rebuilding the graph each
// frame, and it leaves the geometry revision matching the graph so sync does
// not rebuild either.
func (s *NodeEditorState) updateGeometryFor(nodes []graph.NodeID) {
	g := s.active
	if g == nil {
		return
	}
	reg := s.props.Registry
	s.proj.geomGen++
	touched := make(map[graph.NodeID]bool, len(nodes))
	for _, id := range nodes {
		n := g.Node(id)
		geom := s.proj.geom[id]
		if n == nil || geom == nil {
			continue
		}
		touched[id] = true
		size := g.NodeSize(n, reg)
		geom.rect = graph.Rect{X: n.Position.X, Y: n.Position.Y, W: size.W, H: size.H}
		geom.header = graph.Rect{X: geom.rect.X, Y: geom.rect.Y, W: size.W, H: minF(float64(nodeHeaderHeight), size.H)}
		layoutNodePorts(g, n, geom)
		if geom.hidden {
			s.proj.nodeGrid.Remove(id)
		} else {
			s.proj.nodeGrid.Update(id, geom.rect)
		}
	}
	s.proj.beginEdgePass()
	for id := range touched {
		for _, eid := range s.proj.nodeEdgeIDs[id] {
			if !s.proj.visitEdge(eid) {
				continue
			}
			if e := g.Edge(eid); e != nil {
				s.updateEdgePath(e)
			}
		}
	}
	// A moved node also changes the flow direction and lane order of every
	// tie it feeds, so re-layout those ties and their remaining members.
	if g.BundleCount() > 0 {
		for _, b := range g.SortedBundles() {
			affects := false
			for _, id := range b.Edges {
				if e := g.Edge(id); e != nil {
					if a, z := g.Port(e.From), g.Port(e.To); a != nil && z != nil && (touched[a.Node] || touched[z.Node]) {
						affects = true
						break
					}
				}
			}
			if !affects {
				continue
			}
			s.layoutBundle(g, b)
			for _, id := range b.Edges {
				if e := g.Edge(id); e != nil {
					s.updateEdgePath(e)
				}
			}
		}
	}
	s.proj.rev = g.Revision()
}

func (p *nodeEditorProjection) beginEdgePass() {
	if p.edgeSeen == nil {
		p.edgeSeen = map[graph.EdgeID]uint32{}
	}
	p.edgeStamp++
	if p.edgeStamp == 0 {
		clear(p.edgeSeen)
		p.edgeStamp = 1
	}
}

func (p *nodeEditorProjection) visitEdge(id graph.EdgeID) bool {
	if p.edgeSeen[id] == p.edgeStamp {
		return false
	}
	p.edgeSeen[id] = p.edgeStamp
	return true
}

// updateEdgePath re-routes one edge and moves it in the spatial index.
func (s *NodeEditorState) updateEdgePath(e *graph.Edge) {
	if p, ok := s.edgePath(e); ok {
		s.proj.paths[e.ID] = p
		s.proj.edgeGrid.Update(e.ID, edgeIndexRect(p.Bounds()))
	} else {
		delete(s.proj.paths, e.ID)
		s.proj.edgeGrid.Remove(e.ID)
	}
}

// updateBundleGeometry re-routes the edges of one bundle after its cinch point
// moved. Its neighbours read their run from its anchor, so they are re-laid
// too, along with every wire those ties hold. Membership is unchanged, so the
// edge index keeps every other edge.
func (s *NodeEditorState) updateBundleGeometry(b *graph.Bundle) {
	g := s.active
	if g == nil || b == nil {
		return
	}
	touched := map[graph.BundleID]bool{b.ID: true}
	for _, id := range b.Edges {
		for _, other := range g.BundlesOfEdge(id) {
			if other != nil {
				touched[other.ID] = true
			}
		}
	}
	for id := range touched {
		tie := g.Bundle(id)
		if tie == nil {
			continue
		}
		s.layoutBundle(g, tie)
		for _, eid := range tie.Edges {
			if e := g.Edge(eid); e != nil {
				s.updateEdgePath(e)
			} else {
				delete(s.proj.paths, eid)
				s.proj.edgeGrid.Remove(eid)
			}
		}
	}
	s.proj.rev = g.Revision()
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxF(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
