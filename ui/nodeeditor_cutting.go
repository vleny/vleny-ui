package vlenyui

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeEditorCutting is the state of a wire-cutting gesture: a line drawn
// across the canvas that deletes every edge it crosses on release.
type nodeEditorCutting struct {
	start graph.Point
	end   graph.Point
	edges []graph.EdgeID
}

// cuttingStarts records the world point where the gesture began.
func (s *NodeEditorState) cuttingStart(world graph.Point) {
	s.input.cut = nodeEditorCutting{start: world, end: world}
	s.input.mode = modeCutting
	s.updateCursor()
	s.invalidate()
}

// cuttingMove updates the line's end and recomputes which edges it crosses.
func (s *NodeEditorState) cuttingMove(world graph.Point) {
	if s.input.mode != modeCutting {
		return
	}
	s.input.cut.end = world
	s.input.cut.edges = s.cuttingEdges()
	s.invalidate()
}

// cuttingEdges returns every edge the line from start to end crosses.
func (s *NodeEditorState) cuttingEdges() []graph.EdgeID {
	if s.active == nil {
		return nil
	}
	a := s.input.cut.start
	b := s.input.cut.end
	// A perfectly vertical or horizontal cut has an empty bounding rect,
	// which the spatial index refuses to query; pad it to a band the width
	// the wire hit test already uses.
	r := graph.RectBetween(a, b)
	if r.Empty() {
		pad := float64(nodeEdgeHitWidth)
		r = graph.Rect{X: r.X - pad, Y: r.Y - pad, W: r.W + 2*pad, H: r.H + 2*pad}
	}
	var out []graph.EdgeID
	for _, id := range s.edgeQuery(r) {
		e := s.active.Edge(id)
		if e == nil || !s.edgeShown(e) {
			continue
		}
		p, ok := s.proj.paths[id]
		if !ok {
			continue
		}
		if pathCrossesLine(p, a, b) {
			out = append(out, id)
		}
	}
	return out
}

// pathCrossesLine reports whether the wire passes through the cut segment.
// The curves are sampled the same way hit testing samples them; a cut is an
// approximate gesture, so a few world units of error are invisible.
func pathCrossesLine(p graph.Path, a, b graph.Point) bool {
	for _, c := range p {
		prev := c.P0
		for i := 1; i <= 24; i++ {
			cur := c.At(float64(i) / 24)
			if segmentsCross(prev, cur, a, b) {
				return true
			}
			prev = cur
		}
	}
	return false
}

// segmentsCross reports whether the open segments ab and cd intersect.
func segmentsCross(a, b, c, d graph.Point) bool {
	side := func(p, q, r graph.Point) float64 {
		return (q.X-p.X)*(r.Y-p.Y) - (q.Y-p.Y)*(r.X-p.X)
	}
	d1 := side(c, d, a)
	d2 := side(c, d, b)
	d3 := side(a, b, c)
	d4 := side(a, b, d)
	if ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) &&
		((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0)) {
		return true
	}
	// A wire that touches the cut line only at an endpoint still counts, so a
	// cut that grazes the start or end of a wire removes it.
	onSegment := func(p, q, r graph.Point) bool {
		return math.Min(p.X, r.X) <= q.X && q.X <= math.Max(p.X, r.X) &&
			math.Min(p.Y, r.Y) <= q.Y && q.Y <= math.Max(p.Y, r.Y)
	}
	if d1 == 0 && onSegment(c, a, d) {
		return true
	}
	if d2 == 0 && onSegment(c, b, d) {
		return true
	}
	if d3 == 0 && onSegment(a, c, b) {
		return true
	}
	if d4 == 0 && onSegment(a, d, b) {
		return true
	}
	return false
}

// cuttingFinish deletes the edges the line crossed, in one history step.
func (s *NodeEditorState) cuttingFinish() {
	if s.input.mode != modeCutting {
		return
	}
	edges := s.input.cut.edges
	s.input.cut = nodeEditorCutting{}
	s.input.mode = modeIdle
	s.updateCursor()
	if len(edges) == 0 {
		s.invalidate()
		return
	}
	remove := graph.NewRemoveEdges(s.active, edges)
	if remove == nil {
		s.invalidate()
		return
	}
	var cmd graph.Command = remove
	// A tie needs two wires: a cut that leaves one (or none) releases the
	// tie in the same history step, as deleting a member wire does.
	gone := make(map[graph.EdgeID]bool, len(edges))
	for _, id := range edges {
		gone[id] = true
	}
	var unbundle []graph.BundleID
	for _, b := range s.active.SortedBundles() {
		if b == nil {
			continue
		}
		left := 0
		for _, id := range b.Edges {
			if !gone[id] {
				left++
			}
		}
		if left < 2 {
			unbundle = append(unbundle, b.ID)
		}
	}
	if len(unbundle) > 0 {
		if u := graph.NewUnbundle(s.active, unbundle, ""); u != nil {
			cmd = &graph.CompositeCommand{Name: cmd.Label(), Commands: []graph.Command{cmd, u}}
		}
	}
	if err := s.History.Do(s.active, cmd); err != nil {
		s.invalidate()
		return
	}
	// A cut wire cannot stay selected: its ID now names nothing, and a later
	// delete or bundle would act on a dead edge.
	for _, id := range edges {
		s.Selection.RemoveEdge(id)
	}
	s.selectionChanged()
	s.fullGeometry()
	s.proj.diagRev = 0
	s.invalidate()
	s.pendingChange(NodeEditorChangeDisconnect, cmd.Label(), nil, edges)
}

// cuttingCancel drops the gesture without deleting anything.
func (s *NodeEditorState) cuttingCancel() {
	s.input.cut = nodeEditorCutting{}
	s.input.mode = modeIdle
	s.updateCursor()
	s.invalidate()
}

// drawCutting paints the cutting line and highlights the edges it will cut.
func (s *NodeEditorState) drawCutting(p *ui.Painter, ox, oy float32) {
	if s.input.mode != modeCutting {
		return
	}
	tk := s.tk
	if tk == nil {
		return
	}
	a := s.worldToScreen(s.input.cut.start, ox, oy)
	b := s.worldToScreen(s.input.cut.end, ox, oy)
	p.Line(float32(a.X), float32(a.Y), float32(b.X), float32(b.Y), 2, tk.Accent)
	for _, id := range s.input.cut.edges {
		if path, ok := s.proj.paths[id]; ok {
			s.strokePathScreen(p, path, ox, oy, tk.AccentHover, 3, true)
		}
	}
}
