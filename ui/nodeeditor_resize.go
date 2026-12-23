package vlenyui

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeEditorResizeHandle names one grab target around a node. Corners carry
// both axes; the top and bottom midpoints carry one. The left and right edges
// are left to the ports, whose rows they hold.
type nodeEditorResizeHandle uint8

const (
	nodeResizeNone nodeEditorResizeHandle = 0
	nodeResizeN    nodeEditorResizeHandle = 1 << 0
	nodeResizeS    nodeEditorResizeHandle = 1 << 1
	nodeResizeE    nodeEditorResizeHandle = 1 << 2
	nodeResizeW    nodeEditorResizeHandle = 1 << 3

	nodeResizeNE = nodeResizeN | nodeResizeE
	nodeResizeNW = nodeResizeN | nodeResizeW
	nodeResizeSE = nodeResizeS | nodeResizeE
	nodeResizeSW = nodeResizeS | nodeResizeW
)

func (h nodeEditorResizeHandle) north() bool    { return h&nodeResizeN != 0 }
func (h nodeEditorResizeHandle) west() bool     { return h&nodeResizeW != 0 }
func (h nodeEditorResizeHandle) changesX() bool { return h&(nodeResizeE|nodeResizeW) != 0 }
func (h nodeEditorResizeHandle) changesY() bool { return h&(nodeResizeN|nodeResizeS) != 0 }

// nodeEditorResize is one drag on a resize handle. before and sizes hold the
// state at the press, so every move derives from the gesture's start; a move
// that returns to it leaves the graph where it began.
type nodeEditorResize struct {
	active     bool
	handle     nodeEditorResizeHandle
	node       graph.NodeID
	nodes      []graph.NodeID
	start      graph.Point
	localStart graph.Point
	additive   bool
	before     map[graph.NodeID]graph.NodeState
	sizes      map[graph.NodeID]graph.Size
	gesture    string
	applied    bool
}

type nodeResizePoint struct {
	handle nodeEditorResizeHandle
	at     graph.Point
}

// nodeResizeHandlePoints places the six handles in world space: four corners
// and the midpoints of the top and bottom edges.
func nodeResizeHandlePoints(r graph.Rect) [6]nodeResizePoint {
	c := r.Center()
	return [6]nodeResizePoint{
		{nodeResizeNW, graph.Point{X: r.X, Y: r.Y}},
		{nodeResizeN, graph.Point{X: c.X, Y: r.Y}},
		{nodeResizeNE, graph.Point{X: r.Right(), Y: r.Y}},
		{nodeResizeSW, graph.Point{X: r.X, Y: r.Bottom()}},
		{nodeResizeS, graph.Point{X: c.X, Y: r.Bottom()}},
		{nodeResizeSE, graph.Point{X: r.Right(), Y: r.Bottom()}},
	}
}

func (s *NodeEditorState) resizeHandleSize() float32 {
	if s.touchSized() {
		return nodeTouchResizeHandleSize
	}
	return nodeResizeHandleSize
}

func (s *NodeEditorState) resizeHandleRadius() float32 {
	if s.touchSized() {
		return nodeTouchResizeHandleRadius
	}
	return nodeResizeHandleRadius
}

// canResizeNode reports whether the node may show and use resize handles. A
// collapsed node draws no body, so it has no handle either.
func (s *NodeEditorState) canResizeNode(node graph.NodeID) bool {
	if s.props.Behavior.DisableResizable || s.props.Behavior.ReadOnly {
		return false
	}
	if s.active == nil {
		return false
	}
	n := s.active.Node(node)
	gm := s.proj.geom[node]
	return n != nil && gm != nil && !gm.hidden && !n.Collapsed
}

// nodeResizeHandleNear returns the handle of one node under a world point and
// its distance, or none. The radius is screen-constant, and a node too small
// on screen for separate handles offers none.
func (s *NodeEditorState) nodeResizeHandleNear(node graph.NodeID, world graph.Point) (nodeEditorResizeHandle, float64) {
	if !s.canResizeNode(node) {
		return nodeResizeNone, 0
	}
	gm := s.proj.geom[node]
	if gm == nil {
		return nodeResizeNone, 0
	}
	zoom := s.View.Normalized().Zoom
	side := float64(s.resizeHandleSize())
	if gm.rect.W*zoom < side*2 || gm.rect.H*zoom < side*2 {
		return nodeResizeNone, 0
	}
	best := float64(s.resizeHandleRadius()) / zoom
	hit := nodeResizeNone
	for _, p := range nodeResizeHandlePoints(gm.rect) {
		if d := p.at.Distance(world); d <= best {
			best = d
			hit = p.handle
		}
	}
	return hit, best
}

func (s *NodeEditorState) nodeResizeHandleAt(node graph.NodeID, world graph.Point) nodeEditorResizeHandle {
	h, _ := s.nodeResizeHandleNear(node, world)
	return h
}

// nodeResizeHandleUnder finds which node's handle a press grabs. It runs
// before the body and port hit tests: a corner handle spills a few world units
// outside the rect, and at low zoom a bottom corner can sit inside the bottom
// port's hit radius, where the handle is the more deliberate target.
func (s *NodeEditorState) nodeResizeHandleUnder(world graph.Point) (graph.NodeID, nodeEditorResizeHandle) {
	if s.props.Behavior.DisableResizable || s.props.Behavior.ReadOnly || s.active == nil {
		return 0, nodeResizeNone
	}
	radius := float64(s.resizeHandleRadius()) / s.View.Normalized().Zoom
	best := radius
	var node graph.NodeID
	hit := nodeResizeNone
	q := graph.RectXY(world.X-radius, world.Y-radius, 2*radius, 2*radius)
	for _, id := range s.nodeQuery(q) {
		h, d := s.nodeResizeHandleNear(id, world)
		if h == nodeResizeNone {
			continue
		}
		if d < best || d == best && id > node {
			best = d
			node = id
			hit = h
		}
	}
	return node, hit
}

// resizeHandleUnder returns the resize handle under a world point, in the
// order a press takes one: a node's, then a group's, then a note's. It lets
// the pointer show the resize shape over every frame that offers handles.
func (s *NodeEditorState) resizeHandleUnder(world graph.Point) nodeEditorResizeHandle {
	if _, h := s.nodeResizeHandleUnder(world); h != nodeResizeNone {
		return h
	}
	if _, h := s.groupResizeHandleUnder(world); h != nodeResizeNone {
		return h
	}
	if _, h := s.annotationResizeHandleUnder(world); h != nodeResizeNone {
		return h
	}
	return nodeResizeNone
}

// prepareNodeResize captures the gesture's start. A selection of several nodes
// resizes together by the same delta, so their relative sizes stay put; the
// pressed node anchors the math.
func (s *NodeEditorState) prepareNodeResize(node graph.NodeID, handle nodeEditorResizeHandle, additive bool) bool {
	g := s.active
	if g == nil || handle == nodeResizeNone || !s.canResizeNode(node) {
		return false
	}
	ids := s.Selection.NodeIDs()
	if !s.Selection.HasNode(node) || len(ids) == 0 {
		ids = []graph.NodeID{node}
	}
	rz := nodeEditorResize{
		active:     true,
		handle:     handle,
		node:       node,
		start:      s.input.lastWorld,
		localStart: s.input.lastLocal,
		additive:   additive,
		before:     make(map[graph.NodeID]graph.NodeState, len(ids)),
		sizes:      make(map[graph.NodeID]graph.Size, len(ids)),
		gesture:    s.nextGesture("resize", uint64(node)),
	}
	for _, id := range ids {
		n := g.Node(id)
		gm := s.proj.geom[id]
		if n == nil || gm == nil || gm.hidden || n.Collapsed {
			continue
		}
		rz.nodes = append(rz.nodes, id)
		rz.before[id] = graph.StateOf(n)
		rz.sizes[id] = graph.Size{W: gm.rect.W, H: gm.rect.H}
	}
	if len(rz.nodes) == 0 {
		return false
	}
	s.input.resize = rz
	return true
}

// minNodeSize floors a resize. An explicit MinNodeSize wins; otherwise the
// default keeps the header and every port row visible.
func (s *NodeEditorState) minNodeSize(n *graph.Node) graph.Size {
	w := float64(nodeResizeMinWidth)
	h := float64(nodeResizeMinHeight)
	if s.props.Behavior.MinNodeSize.W > 0 {
		w = s.props.Behavior.MinNodeSize.W
	}
	if s.props.Behavior.MinNodeSize.H > 0 {
		h = s.props.Behavior.MinNodeSize.H
	} else if n != nil && s.active != nil {
		ins, outs := 0, 0
		for _, pid := range n.Ports {
			p := s.active.Port(pid)
			if p == nil {
				continue
			}
			if p.Direction == graph.In {
				ins++
			} else {
				outs++
			}
		}
		want := float64(nodeHeaderHeight) + float64(max(ins, outs))*float64(nodePortRowHeight) + float64(nodeBodyPadding)
		if want > h {
			h = want
		}
	}
	if h < float64(nodeHeaderHeight) {
		h = float64(nodeHeaderHeight)
	}
	if w < 1 {
		w = 1
	}
	return graph.Size{W: w, H: h}
}

// applyNodeResize turns the pointer's world position into a new size for every
// node of the gesture and writes it through the shared history. The command
// keeps one gesture, so the whole drag undoes in a single step.
func (s *NodeEditorState) applyNodeResize(world graph.Point, aspect bool) {
	g := s.active
	rz := &s.input.resize
	if g == nil || !rz.active || len(rz.nodes) == 0 {
		return
	}
	if s.input.lastLocal.Distance(rz.localStart) < s.dragThreshold() {
		return
	}
	dx := world.X - rz.start.X
	dy := world.Y - rz.start.Y
	if s.props.Behavior.SnapToGrid {
		dx, dy = s.snapResizeDelta(rz, dx, dy)
	}
	primary := rz.sizes[rz.node]
	var dw, dh float64
	if rz.handle.changesX() {
		minW := s.minNodeSize(g.Node(rz.node)).W
		want := primary.W + dx
		if rz.handle.west() {
			want = primary.W - dx
		}
		dw = max(want, minW) - primary.W
	}
	if rz.handle.changesY() {
		minH := s.minNodeSize(g.Node(rz.node)).H
		want := primary.H + dy
		if rz.handle.north() {
			want = primary.H - dy
		}
		dh = max(want, minH) - primary.H
	}
	// Shift on a corner keeps the starting ratio. The axis the pointer moved
	// more, relative to its side, leads; the other follows it.
	if aspect && len(rz.nodes) == 1 && rz.handle.changesX() && rz.handle.changesY() {
		ratio := primary.W / primary.H
		if absf(dw) >= absf(dh)*ratio {
			dh = dw / ratio
		} else {
			dw = dh * ratio
		}
		minSize := s.minNodeSize(g.Node(rz.node))
		if primary.W+dw < minSize.W || primary.H+dh < minSize.H {
			scale := max(minSize.W/primary.W, minSize.H/primary.H)
			dw = primary.W*scale - primary.W
			dh = primary.H*scale - primary.H
		}
	}
	before := make(map[graph.NodeID]graph.NodeState, len(rz.nodes))
	after := make(map[graph.NodeID]graph.NodeState, len(rz.nodes))
	for _, id := range rz.nodes {
		b := rz.before[id]
		a := b
		size := rz.sizes[id]
		minSize := s.minNodeSize(g.Node(id))
		if rz.handle.changesX() {
			a.Size.W = max(size.W+dw, minSize.W)
			// A west handle moves the left edge with the width, so the right
			// edge stays put even for a node that stopped at its minimum.
			if rz.handle.west() {
				a.Position.X = b.Position.X + (size.W - a.Size.W)
			}
		}
		if rz.handle.changesY() {
			a.Size.H = max(size.H+dh, minSize.H)
			if rz.handle.north() {
				a.Position.Y = b.Position.Y + (size.H - a.Size.H)
			}
		}
		// Every node stays in both maps even when a frame matches the press:
		// the gesture merges only commands with the same keys, and dragging
		// back to the start still has to restore the starting size.
		before[id] = b
		after[id] = a
	}
	cmd := graph.NewSetNodeStates(before, after, rz.gesture, "Resize")
	if err := s.History.Do(g, cmd); err != nil {
		return
	}
	rz.applied = true
	s.updateGeometryFor(rz.nodes)
	s.invalidate()
}

// snapResizeDelta rounds the edge the pointer moves to the grid, on each axis
// the handle controls.
func (s *NodeEditorState) snapResizeDelta(rz *nodeEditorResize, dx, dy float64) (float64, float64) {
	step := s.gridSize()
	if step <= 0 {
		return dx, dy
	}
	b := rz.before[rz.node]
	size := rz.sizes[rz.node]
	if rz.handle.changesX() {
		if rz.handle.west() {
			left := b.Position.X + dx
			dx = math.Round(left/step)*step - b.Position.X
		} else {
			right := b.Position.X + size.W + dx
			dx = math.Round(right/step)*step - (b.Position.X + size.W)
		}
	}
	if rz.handle.changesY() {
		if rz.handle.north() {
			top := b.Position.Y + dy
			dy = math.Round(top/step)*step - b.Position.Y
		} else {
			bottom := b.Position.Y + size.H + dy
			dy = math.Round(bottom/step)*step - (b.Position.Y + size.H)
		}
	}
	return dx, dy
}

func (s *NodeEditorState) commitNodeResize() {
	rz := &s.input.resize
	if !rz.active || !rz.applied {
		return
	}
	if g := s.active; g != nil && !s.props.Behavior.DisableAutoFitGroups {
		after := make(map[graph.NodeID]graph.NodeState, len(rz.nodes))
		finalGroups := make(map[graph.NodeID]graph.GroupID, len(rz.nodes))
		for _, id := range rz.nodes {
			if n := g.Node(id); n != nil {
				after[id] = graph.StateOf(n)
				finalGroups[id] = n.Group
			}
		}
		framesBefore, framesAfter := s.growGroupFrames(g, finalGroups)
		if len(after) > 0 && len(framesAfter) > 0 {
			// The release frame carries the grown frames, so the whole resize
			// stays one undo step.
			cmd := graph.NewSetNodeStates(rz.before, after, rz.gesture, "Resize")
			cmd.FramesBefore, cmd.FramesAfter = framesBefore, framesAfter
			if err := s.History.Do(g, cmd); err != nil {
				return
			}
			s.proj.rev = g.Revision()
		}
	}
	s.pendingChange(NodeEditorChangeResize, "Resize", rz.nodes, nil)
	s.invalidate()
}

func nodeResizeCursor(h nodeEditorResizeHandle) style.CursorShape {
	switch h {
	case nodeResizeN, nodeResizeS:
		return style.CursorResizeNS
	case nodeResizeNE, nodeResizeSW:
		return style.CursorResizeNESW
	case nodeResizeNW, nodeResizeSE:
		return style.CursorResizeNWSE
	}
	return style.CursorDefault
}

// resizeHandleNodes picks whose handles a frame draws: the node being resized,
// the hovered node, or a lone selected node. A large selection does not paint
// hundreds of handles.
func (s *NodeEditorState) resizeHandleNodes() []graph.NodeID {
	if s.props.Behavior.DisableResizable || s.props.Behavior.ReadOnly || s.active == nil {
		return nil
	}
	if s.input.mode == modeResize && s.input.resize.active {
		return []graph.NodeID{s.input.resize.node}
	}
	if s.input.hover.kind == hitNode {
		return []graph.NodeID{s.input.hover.node}
	}
	ids := s.Selection.NodeIDs()
	if len(ids) == 1 {
		return ids
	}
	return nil
}

// drawResizeHandle paints one resize handle centered at sp in screen space.
// At rest it is a small ringed dot that lifts off the edge; the handle under
// the pointer fills with the accent and gains a soft halo, as a hovered port
// does.
func (s *NodeEditorState) drawResizeHandle(p *ui.Painter, sp graph.Point, side float32, active bool) {
	radius := side / 2
	cx, cy := float32(sp.X), float32(sp.Y)
	box := ui.Rect{X: cx - radius, Y: cy - radius, W: side, H: side}
	if active {
		const halo float32 = 3
		p.Fill(ui.Rect{X: box.X - halo, Y: box.Y - halo, W: box.W + 2*halo, H: box.H + 2*halo}, s.tk.AccentBorder, radius+halo)
		p.Fill(box, s.tk.Accent, radius)
		p.Border(box, s.tk.Accent, 1, radius)
		return
	}
	p.Fill(box, s.tk.SurfaceOverlay, radius)
	p.Border(box, s.tk.AccentBorder, 1, radius)
}

// drawResizeHandles paints the handles in screen space so their size does not
// change with zoom. The one under the pointer fills with the accent.
func (s *NodeEditorState) drawResizeHandles(p *ui.Painter, ox, oy float32) {
	ids := s.resizeHandleNodes()
	if len(ids) == 0 || s.tk == nil {
		return
	}
	side := s.resizeHandleSize()
	zoom := s.View.Normalized().Zoom
	for _, id := range ids {
		if !s.canResizeNode(id) {
			continue
		}
		gm := s.proj.geom[id]
		if gm == nil || gm.rect.W*zoom < float64(side)*2 || gm.rect.H*zoom < float64(side)*2 {
			continue
		}
		active := nodeResizeNone
		if s.input.mode == modeResize && s.input.resize.active {
			active = s.input.resize.handle
		} else if s.input.hover.kind == hitNode && s.input.hover.node == id {
			active = s.nodeResizeHandleAt(id, s.input.lastWorld)
		}
		for _, hp := range nodeResizeHandlePoints(gm.rect) {
			sp := s.worldToScreen(hp.at, ox, oy)
			s.drawResizeHandle(p, sp, side, hp.handle == active)
		}
	}
}

// canResizeAnnotation reports whether a note may show and use frame handles.
func (s *NodeEditorState) canResizeAnnotation(id graph.AnnotationID) bool {
	if s.props.Behavior.DisableResizableAnnotations || s.props.Behavior.ReadOnly || s.active == nil {
		return false
	}
	a := s.active.Annotation(id)
	return a != nil && !a.Rect.Empty()
}

// annotationResizeHandleNear returns the handle of one note under a world
// point and its distance, or none. The radius is screen-constant.
func (s *NodeEditorState) annotationResizeHandleNear(id graph.AnnotationID, world graph.Point) (nodeEditorResizeHandle, float64) {
	if !s.canResizeAnnotation(id) {
		return nodeResizeNone, 0
	}
	a := s.active.Annotation(id)
	zoom := s.View.Normalized().Zoom
	side := float64(s.resizeHandleSize())
	if a.Rect.W*zoom < side*2 || a.Rect.H*zoom < side*2 {
		return nodeResizeNone, 0
	}
	best := float64(s.resizeHandleRadius()) / zoom
	hit := nodeResizeNone
	for _, p := range nodeResizeHandlePoints(a.Rect) {
		if d := p.at.Distance(world); d <= best {
			best = d
			hit = p.handle
		}
	}
	return hit, best
}

// annotationResizeHandleUnder finds the handle of the lone selected note.
func (s *NodeEditorState) annotationResizeHandleUnder(world graph.Point) (graph.AnnotationID, nodeEditorResizeHandle) {
	if s.props.Behavior.DisableResizableAnnotations || s.props.Behavior.ReadOnly || s.active == nil {
		return 0, nodeResizeNone
	}
	ids := s.Selection.AnnotationIDs()
	if len(ids) != 1 {
		return 0, nodeResizeNone
	}
	h, _ := s.annotationResizeHandleNear(ids[0], world)
	return ids[0], h
}

func (s *NodeEditorState) prepareAnnotationResize(id graph.AnnotationID, handle nodeEditorResizeHandle) bool {
	if !s.canResizeAnnotation(id) || handle == nodeResizeNone {
		return false
	}
	a := s.active.Annotation(id)
	s.input.aresize = nodeEditorAnnotationResize{
		active: true, handle: handle, annotation: id,
		start: s.input.lastWorld, localStart: s.input.lastLocal,
		before: graph.StateOfAnnotation(a), gesture: s.nextGesture("note-resize", uint64(id)),
	}
	return true
}

func (s *NodeEditorState) applyAnnotationResize(world graph.Point) {
	g := s.active
	rz := &s.input.aresize
	if g == nil || !rz.active {
		return
	}
	a := g.Annotation(rz.annotation)
	if a == nil {
		return
	}
	if s.input.lastLocal.Distance(rz.localStart) < s.dragThreshold() {
		return
	}
	dx := world.X - rz.start.X
	dy := world.Y - rz.start.Y
	step := 0.0
	if s.props.Behavior.SnapToGrid {
		step = s.gridSize()
	}
	b := rz.before.Rect
	left, top, right, bottom := b.X, b.Y, b.Right(), b.Bottom()
	if rz.handle.changesX() {
		if rz.handle.west() {
			left = b.X + dx
			if step > 0 {
				left = math.Round(left/step) * step
			}
		} else {
			right = b.Right() + dx
			if step > 0 {
				right = math.Round(right/step) * step
			}
		}
	}
	if rz.handle.changesY() {
		if rz.handle.north() {
			top = b.Y + dy
			if step > 0 {
				top = math.Round(top/step) * step
			}
		} else {
			bottom = b.Bottom() + dy
			if step > 0 {
				bottom = math.Round(bottom/step) * step
			}
		}
	}
	minW := float64(nodeAnnotationMinWidth)
	minH := float64(nodeAnnotationMinHeight)
	if right-left < minW {
		if rz.handle.west() {
			left = right - minW
		} else {
			right = left + minW
		}
	}
	if bottom-top < minH {
		if rz.handle.north() {
			top = bottom - minH
		} else {
			bottom = top + minH
		}
	}
	after := rz.before
	after.Rect = graph.Rect{X: left, Y: top, W: right - left, H: bottom - top}
	cmd := graph.NewSetAnnotationStates(
		map[graph.AnnotationID]graph.AnnotationState{rz.annotation: rz.before},
		map[graph.AnnotationID]graph.AnnotationState{rz.annotation: after},
		rz.gesture, "Resize note",
	)
	if err := s.History.Do(g, cmd); err != nil {
		return
	}
	rz.applied = true
	// Notes are drawn from their own rect; the projection did not change.
	s.proj.rev = g.Revision()
	s.invalidate()
}

func (s *NodeEditorState) commitAnnotationResize() {
	if !s.input.aresize.active || !s.input.aresize.applied {
		return
	}
	s.pendingChange(NodeEditorChangeResize, "Resize note", nil, nil, graph.AnnotationRef(s.input.aresize.annotation))
	s.invalidate()
}

// resizeHandleAnnotation picks the note whose frame handles to draw: the one
// being resized or the lone selected one.
func (s *NodeEditorState) resizeHandleAnnotation() graph.AnnotationID {
	if s.props.Behavior.DisableResizableAnnotations || s.props.Behavior.ReadOnly || s.active == nil {
		return 0
	}
	if s.input.mode == modeAnnotationResize && s.input.aresize.active {
		return s.input.aresize.annotation
	}
	if ids := s.Selection.AnnotationIDs(); len(ids) == 1 {
		return ids[0]
	}
	return 0
}

// drawAnnotationResizeHandles paints note handles in screen space, matching
// node and group handles.
func (s *NodeEditorState) drawAnnotationResizeHandles(p *ui.Painter, ox, oy float32) {
	id := s.resizeHandleAnnotation()
	if id == 0 || s.tk == nil || !s.canResizeAnnotation(id) {
		return
	}
	a := s.active.Annotation(id)
	if a == nil {
		return
	}
	side := s.resizeHandleSize()
	zoom := s.View.Normalized().Zoom
	if a.Rect.W*zoom < float64(side)*2 || a.Rect.H*zoom < float64(side)*2 {
		return
	}
	active := nodeResizeNone
	if s.input.mode == modeAnnotationResize && s.input.aresize.active {
		active = s.input.aresize.handle
	} else if s.Selection.HasAnnotation(id) {
		active, _ = s.annotationResizeHandleNear(id, s.input.lastWorld)
	}
	for _, hp := range nodeResizeHandlePoints(a.Rect) {
		sp := s.worldToScreen(hp.at, ox, oy)
		s.drawResizeHandle(p, sp, side, hp.handle == active)
	}
}
