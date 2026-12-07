package vlenyui

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeEditorMode is the editor's one explicit pointer state. Every transition
// either commits a command or leaves the graph untouched, so Esc and a lost
// press have a single meaning.
type nodeEditorMode uint8

const (
	modeIdle nodeEditorMode = iota
	modePressNode
	modePressGroup
	modePressAnnotation
	modePressBundle
	modePressEdge
	modePressEmpty
	modeNodeDrag
	modeResize
	modeGroupResize
	modeGroupDrag
	modeGroupRegion
	modeAnnotationDrag
	modeBundleDrag
	modeMarquee
	modeLink
	modePan
	modeHost
)

type nodeEditorHitKind uint8

const (
	hitNone nodeEditorHitKind = iota
	hitNode
	hitPort
	hitEdge
	hitGroup
	hitAnnotation
	hitBundle
)

// nodeEditorHit is a world-space target. A port hit also carries its node, so
// selecting a port and selecting its node stay one decision.
type nodeEditorHit struct {
	kind       nodeEditorHitKind
	node       graph.NodeID
	port       graph.PortID
	edge       graph.EdgeID
	group      graph.GroupID
	annotation graph.AnnotationID
	bundle     graph.BundleID
}

func (h nodeEditorHit) empty() bool { return h.kind == hitNone }

type nodeEditorDrag struct {
	start      graph.Point
	localStart graph.Point
	additive   bool
	nodes      []graph.NodeID
	before     map[graph.NodeID]graph.Point
	baseBounds graph.Rect
	group      graph.GroupID
	groupBase  graph.Rect
	bundle     graph.BundleID
	bundleAt   graph.Point
	anns       []graph.AnnotationID
	gesture    string
	applied    bool
	moved      bool
	// drop is the group under the pointer during a node drag. Release moves
	// the dragged nodes into it, or takes them out when it is 0.
	drop graph.GroupID
	// panOnEmpty marks a finger's press on empty canvas, which pans the view
	// once it moves instead of starting a marquee: a phone has no marquee
	// modifier and no wheel, so dragging the background is the only pan.
	panOnEmpty bool
}

type nodeEditorLink struct {
	source     graph.PortID
	sourceNode graph.NodeID
	sourceDir  graph.Direction
	anchor     graph.Point
	edge       graph.EdgeID
	target     graph.PortID
	targetNode graph.NodeID
	pointer    graph.Point
	check      graph.ConnectCheck
	valid      bool
	moved      bool
}

// pointerEvent dispatches one pointer event to the canvas's gesture state.
func (s *NodeEditorState) pointerEvent(ev ui.PointerEvent) {
	s.ensure()
	switch ev.Kind {
	case ui.PointerPress:
		s.pointerDown(ev)
	case ui.PointerMove:
		s.pointerMove(ev)
	case ui.PointerRelease, ui.PointerCancel:
		s.pointerUp(ev)
	}
}

// pointerHover follows the pointer over the canvas when nothing is pressed:
// OnPointer gives a press's moves alone.
func (s *NodeEditorState) pointerHover(x, y float32) {
	s.pointerSeen = true
	s.lastLocal = graph.Point{X: float64(x), Y: float64(y)}
	s.lastWorld = s.View.ScreenToWorld(s.lastLocal)
	if s.active == nil {
		return
	}
	if s.mode == modeIdle {
		s.updateHover(s.lastWorld)
	}
}

func (s *NodeEditorState) localAt(x, y float32) graph.Point {
	return graph.Point{X: float64(x), Y: float64(y)}
}

// startPan enters the pan gesture from the pointer's current place, so the
// first move pans by the movement after the press instead of from a stale or
// zero anchor.
func (s *NodeEditorState) startPan() {
	s.drag = nodeEditorDrag{localStart: s.lastLocal}
	s.mode = modePan
	s.updateCursor()
}

func (s *NodeEditorState) pointerDown(ev ui.PointerEvent) bool {
	// A press on the canvas is outside the palette, which is a sibling and
	// takes its own presses: dismiss it before the canvas gesture starts.
	if s.addOpen.Peek() {
		s.closeAdd(false)
	}
	s.pointerSeen = true
	s.lastLocal = s.localAt(ev.X, ev.Y)
	s.lastWorld = s.View.ScreenToWorld(s.lastLocal)
	if s.active == nil {
		return false
	}
	s.touch = ev.Pointer == ui.PointerTouch
	if ev.Button == 0 && s.touch {
		s.armLongPress(s.lastWorld, s.lastLocal)
	}
	switch ev.Button {
	case 0:
	case 1:
		s.contextMenu(ev)
		return true
	case 2:
		s.startPan()
		return true
	default:
		return false
	}
	if s.space {
		s.startPan()
		return true
	}

	hit := s.hitTest(s.lastWorld)
	s.press = hit
	s.pressAt = s.lastWorld
	s.pressScr = s.lastLocal
	s.selBefore = *s.Selection.Clone()
	s.drag = nodeEditorDrag{}
	s.link = nodeEditorLink{}
	s.guides = nil
	s.marquee = graph.Rect{}

	if ev.Clicks >= 2 {
		// Defer to the release: a second press that turns into a drag is a
		// drag, not a double click.
		s.double = true
		s.doubleHit = hit
	}

	if hit.kind == hitNode || hit.kind == hitPort {
		if cb := s.props.Events.OnNodePointer; cb != nil && !s.props.ReadOnly {
			node := hit.node
			if node == 0 {
				if p := s.active.Ports[hit.port]; p != nil {
					node = p.Node
				}
			}
			if cb(NodeEditorPointer{
				Node: node, Port: hit.port, Phase: NodeEditorPointerDown,
				Button: ev.Button, Clicks: ev.Clicks, Mods: ev.Mods,
				World: s.lastWorld, Local: s.lastLocal,
			}) {
				s.mode = modeHost
				s.updateCursor()
				return true
			}
		}
	}

	// The armed region tool only takes an empty press. Pressing an entity
	// disarms it and lets the press behave as usual.
	if s.gregion.armed {
		if hit.kind != hitNone {
			s.cancelGroupRegion()
		} else {
			s.gregion = nodeEditorGroupRegion{armed: true, start: s.lastWorld, local: s.lastLocal}
			s.mode = modeGroupRegion
			s.updateCursor()
			return true
		}
	}

	additive := ev.Mods&(ui.Shift|ui.Cmd|ui.Ctrl) != 0
	// A resize handle sits on the node's rim and takes the press before the
	// body, a port or an edge. OnNodePointer above still had the first refusal.
	if node, handle := s.nodeResizeHandleUnder(s.lastWorld); handle != nodeResizeNone {
		// Pressing a handle of an already selected node keeps the selection:
		// a multi-selection resizes together. Any other press selects first.
		if !s.Selection.HasNode(node) {
			s.selectNode(node, additive)
		}
		if s.prepareNodeResize(node, handle, additive) {
			s.disarmLongPress()
			s.mode = modeResize
			s.updateCursor()
			return true
		}
	}
	// A group's frame handle sits on the frame rim. A node, port or edge under
	// the pointer keeps the press: groups never block the core gestures.
	if hit.kind != hitNode && hit.kind != hitPort && hit.kind != hitEdge {
		if group, handle := s.groupResizeHandleUnder(s.lastWorld); handle != nodeResizeNone {
			s.selectGroup(group, additive)
			if s.prepareGroupResize(group, handle) {
				s.disarmLongPress()
				s.mode = modeGroupResize
				s.updateCursor()
				return true
			}
		}
	}
	switch hit.kind {
	case hitPort:
		if !s.Selection.HasNode(hit.node) {
			if !additive {
				s.Selection.Clear()
			}
			s.Selection.AddNode(hit.node)
			s.selectionChanged()
		}
		if s.props.ReadOnly {
			s.mode = modePressNode
			return true
		}
		s.startLink(hit.port)
		s.mode = modeLink
		s.updateCursor()
		return true
	case hitNode:
		s.selectNode(hit.node, additive)
		s.prepareNodeDrag(hit.node, additive)
		s.mode = modePressNode
		s.updateCursor()
		return true
	case hitGroup:
		s.selectGroup(hit.group, additive)
		s.drag.group = hit.group
		s.drag.additive = additive
		s.drag.localStart = s.lastLocal
		s.drag.start = s.lastWorld
		if gr := s.active.Groups[hit.group]; gr != nil {
			s.drag.groupBase = gr.Rect
			s.drag.gesture = s.nextGesture("group", uint64(hit.group))
		}
		s.mode = modePressGroup
		s.updateCursor()
		return true
	case hitAnnotation:
		s.selectAnnotation(hit.annotation, additive)
		s.drag.localStart = s.lastLocal
		s.drag.start = s.lastWorld
		s.drag.anns = s.Selection.AnnotationIDs()
		s.drag.additive = additive
		s.drag.gesture = s.nextGesture("note", uint64(hit.annotation))
		s.mode = modePressAnnotation
		s.updateCursor()
		return true
	case hitBundle:
		s.selectBundle(hit.bundle, additive)
		s.drag.localStart = s.lastLocal
		s.drag.start = s.lastWorld
		s.drag.bundle = hit.bundle
		if b := s.active.Bundles[hit.bundle]; b != nil {
			s.drag.bundleAt = b.At
			s.drag.gesture = s.nextGesture("bundle", uint64(hit.bundle))
		}
		s.mode = modePressBundle
		s.updateCursor()
		return true
	case hitEdge:
		s.selectEdge(hit.edge, additive)
		s.drag.localStart = s.lastLocal
		s.drag.start = s.lastWorld
		s.mode = modePressEdge
		s.updateCursor()
		return true
	}
	if !additive {
		s.Selection.Clear()
		s.selectionChanged()
	}
	s.drag.localStart = s.lastLocal
	s.drag.start = s.lastWorld
	s.drag.additive = additive
	s.drag.panOnEmpty = s.touch
	s.mode = modePressEmpty
	s.updateCursor()
	return true
}

func (s *NodeEditorState) selectNode(id graph.NodeID, additive bool) {
	if additive {
		if !s.Selection.HasNode(id) {
			s.Selection.AddNode(id)
			s.selectionChanged()
		}
		return
	}
	if !s.Selection.HasNode(id) || s.Selection.Count() != 1 {
		s.Selection.Clear()
		s.Selection.AddNode(id)
		s.selectionChanged()
	}
}

func (s *NodeEditorState) selectEdge(id graph.EdgeID, additive bool) {
	if additive {
		s.Selection.ToggleEdge(id)
	} else if !s.Selection.HasEdge(id) || s.Selection.Count() != 1 {
		s.Selection.Clear()
		s.Selection.AddEdge(id)
	}
	s.selectionChanged()
}

func (s *NodeEditorState) selectGroup(id graph.GroupID, additive bool) {
	if additive {
		if !s.Selection.HasGroup(id) {
			s.Selection.AddGroup(id)
			s.selectionChanged()
		}
		return
	}
	if !s.Selection.HasGroup(id) || s.Selection.Count() != 1 {
		s.Selection.Clear()
		s.Selection.AddGroup(id)
		s.selectionChanged()
	}
}

func (s *NodeEditorState) selectAnnotation(id graph.AnnotationID, additive bool) {
	if additive {
		if !s.Selection.HasAnnotation(id) {
			s.Selection.AddAnnotation(id)
			s.selectionChanged()
		}
		return
	}
	if !s.Selection.HasAnnotation(id) || s.Selection.Count() != 1 {
		s.Selection.Clear()
		s.Selection.AddAnnotation(id)
		s.selectionChanged()
	}
}

func (s *NodeEditorState) selectBundle(id graph.BundleID, additive bool) {
	if additive {
		if !s.Selection.HasBundle(id) {
			s.Selection.AddBundle(id)
			s.selectionChanged()
		}
		return
	}
	if !s.Selection.HasBundle(id) || s.Selection.Count() != 1 {
		s.Selection.Clear()
		s.Selection.AddBundle(id)
		s.selectionChanged()
	}
}

func (s *NodeEditorState) prepareNodeDrag(id graph.NodeID, additive bool) {
	ids := s.Selection.NodeIDs()
	if !s.Selection.HasNode(id) || len(ids) == 0 {
		ids = []graph.NodeID{id}
	}
	s.drag.nodes = ids
	s.drag.localStart = s.lastLocal
	s.drag.start = s.lastWorld
	s.drag.before = make(map[graph.NodeID]graph.Point, len(ids))
	var bounds graph.Rect
	for _, nid := range ids {
		if n := s.active.Nodes[nid]; n != nil {
			s.drag.before[nid] = n.Position
			if gm := s.geom[nid]; gm != nil && !gm.hidden {
				bounds = bounds.Union(gm.rect)
			}
		}
	}
	s.drag.baseBounds = bounds
	s.drag.additive = additive
	s.drag.gesture = s.nextGesture("nodes", uint64(id))
}

func (s *NodeEditorState) startLink(port graph.PortID) {
	p := s.active.Ports[port]
	if p == nil {
		return
	}
	gm := s.geom[p.Node]
	anchor := s.lastWorld
	if gm != nil {
		if at, ok := gm.ports[port]; ok {
			anchor = at
		}
	}
	s.link = nodeEditorLink{
		source: port, sourceNode: p.Node, sourceDir: p.Direction,
		anchor: anchor, pointer: s.lastWorld,
	}
}

func (s *NodeEditorState) pointerMove(ev ui.PointerEvent) bool {
	s.pointerSeen = true
	s.lastLocal = s.localAt(ev.X, ev.Y)
	world := s.View.ScreenToWorld(s.lastLocal)
	s.lastWorld = world
	if s.active == nil {
		return false
	}
	if s.pinch.active {
		// The two-finger gesture owns the view; the first finger's movement is
		// no longer a drag of what it started on.
		return true
	}
	if s.longPress.armed && s.lastLocal.Distance(s.longPress.from) > s.dragThreshold() {
		s.disarmLongPress()
	}
	switch s.mode {
	case modeIdle, modePressNode, modePressGroup, modePressAnnotation, modePressBundle, modePressEdge, modePressEmpty:
		if s.mode == modeIdle {
			s.updateHover(world)
		}
	}
	switch s.mode {
	case modePan:
		d := s.lastLocal.Sub(s.drag.localStart)
		s.drag.localStart = s.lastLocal
		s.View = s.View.PanBy(d)
		s.notifyView()
		return true
	case modePressNode:
		if s.props.ReadOnly || s.dragDistance() < s.dragThreshold() {
			return true
		}
		s.mode = modeNodeDrag
		s.drag.moved = true
		s.updateCursor()
		s.applyNodeDrag(world)
		return true
	case modeNodeDrag:
		s.applyNodeDrag(world)
		return true
	case modeResize:
		s.applyNodeResize(world, ev.Mods&ui.Shift != 0)
		return true
	case modeGroupResize:
		s.applyGroupResize(world)
		return true
	case modeGroupRegion:
		s.gregion.rect = graph.RectBetween(s.gregion.start, world)
		s.invalidate()
		return true
	case modePressGroup:
		if s.props.ReadOnly || s.dragDistance() < s.dragThreshold() {
			return true
		}
		s.mode = modeGroupDrag
		s.drag.moved = true
		s.updateCursor()
		s.applyGroupDrag(world)
		return true
	case modeGroupDrag:
		s.applyGroupDrag(world)
		return true
	case modePressAnnotation:
		if s.props.ReadOnly || s.dragDistance() < s.dragThreshold() {
			return true
		}
		s.mode = modeAnnotationDrag
		s.drag.moved = true
		s.updateCursor()
		s.applyAnnotationDrag(world)
		return true
	case modeAnnotationDrag:
		s.applyAnnotationDrag(world)
		return true
	case modePressBundle:
		if s.props.ReadOnly || s.dragDistance() < s.dragThreshold() {
			return true
		}
		s.mode = modeBundleDrag
		s.drag.moved = true
		s.updateCursor()
		s.applyBundleDrag(world)
		return true
	case modeBundleDrag:
		s.applyBundleDrag(world)
		return true
	case modePressEdge:
		if s.props.ReadOnly || s.dragDistance() < s.dragThreshold() {
			return true
		}
		s.startReconnect()
		s.link.moved = true
		s.mode = modeLink
		s.updateLink(world)
		return true
	case modePressEmpty:
		if s.dragDistance() < s.dragThreshold() {
			return true
		}
		if s.drag.panOnEmpty {
			// Start the pan where the finger crossed the threshold, so the
			// view does not jump by the slop the press kept still.
			s.mode = modePan
			s.drag.localStart = s.lastLocal
			s.drag.moved = true
			s.updateCursor()
			return true
		}
		s.mode = modeMarquee
		s.drag.moved = true
		s.updateMarquee(world)
		return true
	case modeMarquee:
		s.updateMarquee(world)
		return true
	case modeLink:
		if !s.link.moved {
			s.link.moved = true
		}
		s.updateLink(world)
		return true
	case modeHost:
		if cb := s.props.Events.OnNodePointer; cb != nil {
			hit := s.press
			cb(NodeEditorPointer{
				Node: hit.node, Port: hit.port, Phase: NodeEditorPointerMove,
				Button: ev.Button, Mods: ev.Mods, World: world, Local: s.lastLocal,
			})
		}
		return true
	}
	return false
}

func (s *NodeEditorState) dragDistance() float64 {
	return s.lastLocal.Distance(s.drag.localStart)
}

func (s *NodeEditorState) pointerUp(ev ui.PointerEvent) bool {
	s.lastLocal = s.localAt(ev.X, ev.Y)
	s.lastWorld = s.View.ScreenToWorld(s.lastLocal)
	if s.active == nil {
		s.resetInteraction()
		return false
	}
	if s.pinch.active {
		// A pinch never also clicks or commits the first finger's press.
		s.resetInteraction()
		return true
	}
	canceled := ev.Kind == ui.PointerCancel
	was := s.mode
	switch was {
	case modeHost:
		if cb := s.props.Events.OnNodePointer; cb != nil {
			hit := s.press
			cb(NodeEditorPointer{
				Node: hit.node, Port: hit.port, Phase: NodeEditorPointerUp,
				Button: ev.Button, Clicks: ev.Clicks, Mods: ev.Mods,
				World: s.lastWorld, Local: s.lastLocal,
			})
		}
		s.resetInteraction()
		return true
	case modePan:
		s.resetInteraction()
		return true
	}
	if canceled {
		s.cancelGesture()
		return true
	}
	switch was {
	case modePressNode:
		if s.drag.additive && s.selBefore.HasNode(s.press.node) {
			s.Selection.ToggleNode(s.press.node)
			s.selectionChanged()
		}
	case modePressGroup:
		if s.drag.additive && s.selBefore.HasGroup(s.press.group) {
			s.Selection.ToggleGroup(s.press.group)
			s.selectionChanged()
		}
	case modePressAnnotation:
		if s.drag.additive && s.selBefore.HasAnnotation(s.press.annotation) {
			s.Selection.ToggleAnnotation(s.press.annotation)
			s.selectionChanged()
		}
	case modePressBundle:
		if s.drag.additive && s.selBefore.HasBundle(s.press.bundle) {
			s.Selection.ToggleBundle(s.press.bundle)
			s.selectionChanged()
		}
	case modeNodeDrag:
		s.commitNodeDrag()
	case modeResize:
		// A click that never resized toggles, as a click on the body does; a
		// drag keeps the selection it resized.
		if !s.resize.applied && s.resize.additive && s.selBefore.HasNode(s.resize.node) {
			s.Selection.ToggleNode(s.resize.node)
			s.selectionChanged()
		}
		s.commitNodeResize()
	case modeGroupResize:
		s.commitGroupResize()
	case modeGroupRegion:
		s.finishGroupRegion()
	case modeGroupDrag:
		s.commitGroupDrag()
	case modeAnnotationDrag:
		s.commitAnnotationDrag()
	case modeBundleDrag:
		s.commitBundleDrag()
	case modeMarquee:
		s.updateMarquee(s.lastWorld)
	case modeLink:
		s.finishLink()
	case modePressEdge:
		// A click on an edge only selects it.
	case modePressEmpty:
		// A click on empty canvas cleared the selection on press; a double
		// click opens the add-node palette when the editor opted in.
		if s.double {
			s.openAdd(s.pressAt, s.pressScr)
		}
	}
	switch was {
	case modePressNode, modePressGroup, modePressAnnotation, modePressEdge, modeLink:
		if s.double {
			s.doubleClick(s.doubleHit)
		}
	}
	s.resetInteraction()
	return true
}

func (s *NodeEditorState) resetInteraction() {
	s.mode = modeIdle
	s.double = false
	s.doubleHit = nodeEditorHit{}
	s.drag = nodeEditorDrag{}
	s.resize = nodeEditorResize{}
	s.gresize = nodeEditorGroupResize{}
	s.gregion = nodeEditorGroupRegion{}
	s.link = nodeEditorLink{}
	s.guides = nil
	s.marquee = graph.Rect{}
	s.press = nodeEditorHit{}
	s.disarmLongPress()
	s.updateCursor()
	s.invalidate()
}

func (s *NodeEditorState) cancelGesture() {
	if s.drag.applied || s.resize.applied || s.gresize.applied {
		s.History.Undo(s.active)
		s.fullGeometry()
		s.diagRev = 0
	}
	if s.mode == modeMarquee || s.mode == modeLink || s.mode == modePressNode ||
		s.mode == modePressGroup || s.mode == modePressAnnotation ||
		s.mode == modePressBundle || s.mode == modePressEdge ||
		s.mode == modePressEmpty || s.mode == modeResize ||
		s.mode == modeGroupResize {
		s.Selection = *s.selBefore.Clone()
		s.selectionChanged()
	}
	s.resetInteraction()
}

func (s *NodeEditorState) applyNodeDrag(world graph.Point) {
	g := s.active
	if g == nil || len(s.drag.nodes) == 0 {
		return
	}
	delta := world.Sub(s.drag.start)
	delta, guides := s.snapDrag(delta, s.drag.baseBounds, s.drag.nodes)
	s.guides = guides
	after := make(map[graph.NodeID]graph.Point, len(s.drag.before))
	for id, start := range s.drag.before {
		after[id] = start.Add(delta)
	}
	cmd := graph.NewMoveNodes(s.drag.before, after, s.drag.gesture)
	if err := s.History.Do(g, cmd); err != nil {
		return
	}
	s.drag.applied = true
	s.updateGeometryFor(s.drag.nodes)
	s.updateDropGroup()
	s.invalidate()
}

func (s *NodeEditorState) applyGroupDrag(world graph.Point) {
	g := s.active
	if g == nil || s.drag.group == 0 {
		return
	}
	gr := g.Groups[s.drag.group]
	if gr == nil {
		return
	}
	delta := world.Sub(s.drag.start)
	after := s.drag.groupBase.Translate(delta)
	cmd := graph.NewMoveGroup(g, s.drag.group, after, s.drag.gesture)
	if cmd == nil {
		return
	}
	if err := s.History.Do(g, cmd); err != nil {
		return
	}
	s.drag.applied = true
	members := g.Members(s.drag.group)
	s.updateGeometryFor(members)
	s.invalidate()
}

func (s *NodeEditorState) applyAnnotationDrag(world graph.Point) {
	g := s.active
	if g == nil || len(s.drag.anns) == 0 {
		return
	}
	delta := world.Sub(s.drag.start)
	cmd := graph.NewMoveAnnotations(g, s.drag.anns, delta, s.drag.gesture)
	if cmd == nil || len(cmd.Before) == 0 {
		return
	}
	if err := s.History.Do(g, cmd); err != nil {
		return
	}
	s.drag.applied = true
	s.invalidate()
}

func (s *NodeEditorState) applyBundleDrag(world graph.Point) {
	g := s.active
	if g == nil || s.drag.bundle == 0 {
		return
	}
	at := s.drag.bundleAt.Add(world.Sub(s.drag.start))
	cmd := graph.NewMoveBundle(g, s.drag.bundle, at, s.drag.gesture)
	if cmd == nil {
		return
	}
	if err := s.History.Do(g, cmd); err != nil {
		return
	}
	s.drag.applied = true
	s.updateBundleGeometry(g.Bundles[s.drag.bundle])
	s.invalidate()
}

func (s *NodeEditorState) commitNodeDrag() {
	if !s.drag.moved || !s.drag.applied {
		return
	}
	s.commitDropMembership()
	s.Selection.Clear()
	for _, id := range s.drag.nodes {
		if s.active.Nodes[id] != nil {
			s.Selection.AddNode(id)
		}
	}
	s.selectionChanged()
	s.pendingChange(NodeEditorChangeMove, "Move", s.drag.nodes, nil)
}

func (s *NodeEditorState) commitBundleDrag() {
	if !s.drag.moved || !s.drag.applied {
		return
	}
	s.pendingChange(NodeEditorChangeBundle, "Move tie", nil, nil)
}

func (s *NodeEditorState) commitGroupDrag() {
	if !s.drag.moved || !s.drag.applied {
		return
	}
	s.pendingChange(NodeEditorChangeGroup, "Move group", nil, nil)
}

func (s *NodeEditorState) commitAnnotationDrag() {
	if !s.drag.moved || !s.drag.applied {
		return
	}
	s.pendingChange(NodeEditorChangeMove, "Move note", nil, nil)
}

func (s *NodeEditorState) startReconnect() {
	g := s.active
	if g == nil || s.press.kind != hitEdge {
		return
	}
	e := g.Edges[s.press.edge]
	if e == nil {
		return
	}
	s.link = nodeEditorLink{
		source: e.From, edge: e.ID, sourceDir: graph.Out,
		anchor: s.lastWorld, pointer: s.lastWorld,
	}
	if p := g.Ports[e.From]; p != nil {
		s.link.sourceNode = p.Node
		s.link.sourceDir = p.Direction
		if gm := s.geom[p.Node]; gm != nil {
			if at, ok := gm.ports[e.From]; ok {
				s.link.anchor = at
			}
		}
	}
}

func (s *NodeEditorState) updateLink(world graph.Point) {
	s.link.pointer = world
	s.link.target = 0
	s.link.targetNode = 0
	radius := s.portSnapRadius() / s.View.Normalized().Zoom
	if port, node, at, ok := s.nearestPort(world, radius, s.link.source); ok {
		s.link.target = port
		s.link.targetNode = node
		s.link.check = s.checkLink(port)
		_ = at
	} else {
		s.link.check = graph.ConnectCheck{}
	}
	s.link.valid = s.link.target != 0 && s.link.check.Allowed
	s.updateCursor()
	s.invalidate()
}

func (s *NodeEditorState) checkLink(target graph.PortID) graph.ConnectCheck {
	g := s.active
	reg := s.props.Registry
	if g == nil || target == 0 {
		return graph.ConnectCheck{}
	}
	if s.link.sourceDir == graph.Out {
		return g.CheckConnect(reg, s.link.source, target)
	}
	return g.CheckConnect(reg, target, s.link.source)
}

func (s *NodeEditorState) finishLink() {
	g := s.active
	if g == nil {
		return
	}
	if !s.link.moved {
		return
	}
	if s.link.target == 0 || !s.link.check.Allowed {
		if s.link.target != 0 {
			if cb := s.props.Events.OnConnectRejected; cb != nil {
				from, to := s.link.source, s.link.target
				if s.link.sourceDir != graph.Out {
					from, to = to, from
				}
				cb(from, to, s.link.check)
			}
		}
		return
	}
	from, to := s.link.source, s.link.target
	if s.link.sourceDir != graph.Out {
		from, to = to, from
	}
	if s.link.edge != 0 {
		if e := g.Edges[s.link.edge]; e != nil && e.From == from && e.To == to {
			return
		}
		connect := graph.NewConnect(from, to, s.props.Registry)
		cmd := &graph.CompositeCommand{Name: "Reconnect", Commands: []graph.Command{
			graph.NewRemoveEdges(g, []graph.EdgeID{s.link.edge}),
			connect,
		}}
		if err := s.History.Do(g, cmd); err != nil {
			s.rejectConnect(from, to, err)
			return
		}
		if connect.Edge != nil {
			s.link.edge = connect.Edge.ID
		}
	} else {
		cmd := graph.NewConnect(from, to, s.props.Registry)
		if err := s.History.Do(g, cmd); err != nil {
			s.rejectConnect(from, to, err)
			return
		}
		if cmd.Edge != nil {
			s.link.edge = cmd.Edge.ID
		}
	}
	s.fullGeometry()
	s.diagRev = 0
	s.Selection.Clear()
	if s.link.edge != 0 {
		s.Selection.AddEdge(s.link.edge)
	}
	s.selectionChanged()
	s.pendingChange(NodeEditorChangeConnect, "Connect", nil, s.Selection.EdgeIDs())
	s.invalidate()
}

func (s *NodeEditorState) rejectConnect(from, to graph.PortID, err error) {
	if ce, ok := err.(*graph.ConnectError); ok {
		if cb := s.props.Events.OnConnectRejected; cb != nil {
			cb(from, to, ce.Check)
		}
	}
}

func (s *NodeEditorState) updateMarquee(world graph.Point) {
	g := s.active
	if g == nil {
		return
	}
	a := s.View.ScreenToWorld(s.drag.localStart)
	r := graph.RectBetween(a, world)
	s.marquee = r
	sel := *s.selBefore.Clone()
	if !s.drag.additive {
		sel.Clear()
	}
	for _, id := range s.nodeGrid.Query(r) {
		gm := s.geom[id]
		if gm == nil || gm.hidden {
			continue
		}
		if gm.rect.Intersects(r) {
			sel.AddNode(id)
		}
	}
	for _, id := range s.edgeGrid.Query(r) {
		if p, ok := s.paths[id]; ok && p.IntersectsRect(r) {
			sel.AddEdge(id)
		}
	}
	for _, gr := range g.Groups {
		if gr != nil && r.ContainsRect(groupFrame(gr)) {
			sel.AddGroup(gr.ID)
		}
	}
	for _, an := range g.Annotations {
		if an != nil && r.Intersects(an.Rect) {
			sel.AddAnnotation(an.ID)
		}
	}
	for _, b := range g.Bundles {
		if b != nil && r.Contains(b.At) {
			sel.AddBundle(b.ID)
		}
	}
	s.Selection = sel
	s.selectionChanged()
}

func (s *NodeEditorState) updateHover(world graph.Point) {
	h := s.hitTest(world)
	if h != s.hover {
		s.hover = h
		s.invalidate()
	}
	s.updateCursor()
}

func (s *NodeEditorState) updateCursor() {
	cur := style.CursorDefault
	switch s.mode {
	case modePan:
		cur = style.CursorGrabbing
	case modeLink:
		cur = style.CursorCrosshair
		if s.link.target != 0 && !s.link.valid {
			cur = style.CursorNotAllowed
		}
	case modeNodeDrag, modeGroupDrag, modeBundleDrag:
		cur = style.CursorGrabbing
	case modeResize:
		cur = nodeResizeCursor(s.resize.handle)
	case modeGroupRegion:
		cur = style.CursorCrosshair
	case modePressNode, modePressGroup, modePressAnnotation, modePressBundle:
		cur = style.CursorDefault
	case modeMarquee:
		cur = style.CursorCrosshair
	}
	if cur == style.CursorDefault {
		if s.space {
			cur = style.CursorGrab
		} else if s.gregion.armed && s.hover.kind == hitNone {
			cur = style.CursorCrosshair
		} else if _, handle := s.nodeResizeHandleUnder(s.lastWorld); handle != nodeResizeNone {
			cur = nodeResizeCursor(handle)
		} else {
			switch s.hover.kind {
			case hitPort:
				cur = style.CursorCrosshair
			case hitNode:
				cur = style.CursorMove
			case hitGroup, hitBundle:
				cur = style.CursorMove
			case hitEdge, hitAnnotation:
				cur = style.CursorDefault
			}
		}
	}
	if s.cursorSig != nil {
		s.cursorSig.Set(cur)
	}
}

// hitTest picks the topmost thing under a world point. Ports win over node
// bodies, annotations over edges, and edge, node and port hits all win over a
// group's frame, so groups never block the core gestures.
func (s *NodeEditorState) hitTest(world graph.Point) nodeEditorHit {
	g := s.active
	if g == nil {
		return nodeEditorHit{}
	}
	zoom := s.View.Normalized().Zoom
	portR := s.portHitRadius() / zoom
	best := float64(math.Inf(1))
	var hit nodeEditorHit
	query := graph.RectXY(world.X-portR, world.Y-portR, 2*portR, 2*portR)
	for _, id := range s.nodeGrid.Query(query) {
		gm := s.geom[id]
		if gm == nil || gm.hidden {
			continue
		}
		for pid, at := range gm.ports {
			d := at.Distance(world)
			if d <= portR && d < best {
				best = d
				hit = nodeEditorHit{kind: hitPort, node: id, port: pid}
			}
		}
	}
	if hit.kind == hitPort {
		return hit
	}
	// Ties draw above nodes and wires, so they are hit before both: grabbing
	// one must not start a node drag or a reconnect.
	if b, ok := s.bundleAt(world, zoom); ok {
		return nodeEditorHit{kind: hitBundle, bundle: b}
	}
	slop := s.bodySlop() / zoom
	var top *graph.Node
	var topID graph.NodeID
	var bodies []graph.NodeID
	if slop > 0 {
		// A finger beside a node still means the node: the index takes the
		// padded box and the exact rect check keeps neighbours apart.
		bodies = s.nodeGrid.Query(graph.RectXY(world.X-slop, world.Y-slop, 2*slop, 2*slop))
	} else {
		bodies = s.nodeGrid.At(world)
	}
	for _, id := range bodies {
		n := g.Nodes[id]
		gm := s.geom[id]
		if n == nil || gm == nil || gm.hidden {
			continue
		}
		if slop > 0 && !gm.rect.Inflate(slop).Contains(world) {
			continue
		}
		if top == nil || n.Z > top.Z || n.Z == top.Z && id > topID {
			top, topID = n, id
		}
	}
	if top != nil {
		return nodeEditorHit{kind: hitNode, node: top.ID}
	}
	for _, an := range g.SortedAnnotations() {
		if an != nil && an.Rect.Inflate(slop).Contains(world) {
			return nodeEditorHit{kind: hitAnnotation, annotation: an.ID}
		}
	}
	edgeR := s.edgeHitWidth() / zoom
	best = edgeR
	for _, id := range s.edgeGrid.Query(graph.RectXY(world.X-edgeR, world.Y-edgeR, 2*edgeR, 2*edgeR)) {
		p, ok := s.paths[id]
		if !ok {
			continue
		}
		if d := p.Distance(world); d <= best {
			best = d
			hit = nodeEditorHit{kind: hitEdge, edge: id}
		}
	}
	if hit.kind == hitEdge {
		return hit
	}
	rim := float64(nodeGroupBorderSlop) / zoom
	var bestGroup *graph.Group
	for _, gr := range g.Groups {
		frame := groupFrame(gr)
		if frame.Empty() {
			continue
		}
		bottom := frame.Y + minF(float64(nodeGroupHeader), frame.H)
		if gr.Collapsed {
			bottom = frame.Bottom()
		}
		onHeader := world.X >= frame.X && world.X < frame.Right() &&
			world.Y >= frame.Y-slop && world.Y < bottom+slop
		// An expanded frame also catches its rim, so dragging the outline
		// moves the group; the interior stays canvas for marquee and pan.
		onRim := !gr.Collapsed &&
			world.X >= frame.X-rim && world.X < frame.Right()+rim &&
			world.Y >= frame.Y-rim && world.Y < frame.Bottom()+rim &&
			(world.X < frame.X+rim || world.X >= frame.Right()-rim || world.Y >= frame.Bottom()-rim)
		if onHeader || onRim {
			if bestGroup == nil || gr.ID > bestGroup.ID {
				bestGroup = gr
			}
		}
	}
	if bestGroup != nil {
		return nodeEditorHit{kind: hitGroup, group: bestGroup.ID}
	}
	return hit
}

// bundleAt finds the tie under a world point. It tests the band, head and tail
// as one capsule in the tie's own frame, so the whole drawn mark stays
// grabbable at any zoom instead of only a fixed circle at its anchor.
func (s *NodeEditorState) bundleAt(world graph.Point, zoom float64) (graph.BundleID, bool) {
	g := s.active
	if g == nil {
		return 0, false
	}
	hitR := s.bundleHitRadius() / zoom
	var best graph.BundleID
	bestD := math.Inf(1)
	for _, b := range g.Bundles {
		if b == nil || !s.bundleVisible(b) {
			continue
		}
		dir := s.bundleDir[b.ID]
		if dir.Length() < 0.001 {
			dir = graph.Point{X: 1}
		}
		angle := math.Atan2(dir.Y, dir.X) + math.Pi/2
		dx, dy := world.X-b.At.X, world.Y-b.At.Y
		c, sn := math.Cos(-angle), math.Sin(-angle)
		lx := dx*c - dy*sn
		ly := dx*sn + dy*c
		half := bundleHalfWorld(len(b.Edges), zoom)
		thick := bundleThickWorld(zoom) / 2
		tail := bundleTailWorld(zoom)
		if lx < -half-hitR || lx > half+tail+hitR {
			continue
		}
		reach := max(thick, tail*0.65)
		if math.Abs(ly) > reach+hitR {
			continue
		}
		if d := math.Abs(ly) + max(0, lx-half); d < bestD {
			bestD, best = d, b.ID
		}
	}
	return best, best != 0
}

// nearestPort returns the closest port to a world point within radius. The
// source port itself is skipped when asked.
func (s *NodeEditorState) nearestPort(world graph.Point, radius float64, skip graph.PortID) (graph.PortID, graph.NodeID, graph.Point, bool) {
	best := radius
	var port graph.PortID
	var node graph.NodeID
	var at graph.Point
	q := graph.RectXY(world.X-radius, world.Y-radius, 2*radius, 2*radius)
	for _, id := range s.nodeGrid.Query(q) {
		gm := s.geom[id]
		if gm == nil || gm.hidden {
			continue
		}
		for pid, pos := range gm.ports {
			if pid == skip {
				continue
			}
			if d := pos.Distance(world); d <= best {
				best = d
				port, node, at = pid, id, pos
			}
		}
	}
	return port, node, at, port != 0
}

func (s *NodeEditorState) contextMenu(ev ui.PointerEvent) {
	local := s.localAt(ev.X, ev.Y)
	s.contextMenuAt(s.View.ScreenToWorld(local), local)
}

// contextMenuAt opens the host's menu at a world point and the screen anchor to
// place it. A finger reaches it by resting on the canvas, as a mouse does with
// the right button. With no host menu, resting on empty canvas opens the add
// palette when the editor has one: a phone has no right button to find it with.
func (s *NodeEditorState) contextMenuAt(world, screen graph.Point) {
	if s.active == nil {
		return
	}
	hit := s.hitTest(world)
	var ref graph.EntityRef
	switch hit.kind {
	case hitNode:
		ref = graph.NodeRef(hit.node)
		if !s.Selection.HasNode(hit.node) {
			s.Selection.Clear()
			s.Selection.AddNode(hit.node)
			s.selectionChanged()
		}
	case hitPort:
		ref = graph.PortRef(hit.port)
	case hitEdge:
		ref = graph.EdgeRef(hit.edge)
		if !s.Selection.HasEdge(hit.edge) {
			s.Selection.Clear()
			s.Selection.AddEdge(hit.edge)
			s.selectionChanged()
		}
	case hitGroup:
		ref = graph.GroupRef(hit.group)
	case hitAnnotation:
		ref = graph.AnnotationRef(hit.annotation)
	case hitBundle:
		ref = graph.BundleRef(hit.bundle)
		if !s.Selection.HasBundle(hit.bundle) {
			s.Selection.Clear()
			s.Selection.AddBundle(hit.bundle)
			s.selectionChanged()
		}
	}
	if ref.Kind == 0 && s.props.Events.OnCreateNodeMenu != nil {
		s.props.Events.OnCreateNodeMenu(NodeEditorCreate{World: world, Screen: screen})
		return
	}
	if cb := s.props.Events.OnContextMenu; cb != nil {
		cb(NodeEditorMenu{Target: ref, World: world, Screen: screen})
		return
	}
	if ref.Kind == 0 && s.props.Events.OnCreateNodeMenu == nil && s.props.AddSearch {
		if s.openAdd(world, screen) {
			return
		}
	}
	if s.props.Events.OnCreateNodeMenu != nil {
		s.props.Events.OnCreateNodeMenu(NodeEditorCreate{World: world, Screen: screen})
	}
}

func (s *NodeEditorState) doubleClick(hit nodeEditorHit) {
	if s.active == nil {
		return
	}
	switch hit.kind {
	case hitNode, hitPort:
		node := hit.node
		if cb := s.props.Events.OnNodeDoubleClick; cb != nil {
			cb(node)
		}
		if s.props.DoubleClickEntersSubgraph {
			s.EnterSubgraph(s.root, node)
		}
	case hitGroup:
		// SetGroupCollapsed keeps the gesture on the history and respects
		// ReadOnly, which a bare double click must not bypass.
		if gr := s.active.Groups[hit.group]; gr != nil {
			s.SetGroupCollapsed(gr.ID, !gr.Collapsed)
		}
	case hitAnnotation:
		// Double-click on a note is left to the host's menu or editor.
	}
}

// snapDrag adjusts a drag delta to the grid or to another node's edges. It
// returns the guides to paint while the drag continues.
func (s *NodeEditorState) snapDrag(delta graph.Point, base graph.Rect, moving []graph.NodeID) (graph.Point, []nodeEditorGuide) {
	if base.Empty() || s.active == nil {
		return delta, nil
	}
	target := base.Translate(delta)
	if s.props.SnapToGrid {
		step := s.gridSize()
		if step > 0 {
			snappedX := math.Round(target.X/step) * step
			snappedY := math.Round(target.Y/step) * step
			delta.X += snappedX - target.X
			delta.Y += snappedY - target.Y
		}
		return delta, nil
	}
	if s.props.DisableSnapAlign {
		return delta, nil
	}
	zoom := s.View.Normalized().Zoom
	threshold := float64(nodeSnapThreshold) / zoom
	skip := make(map[graph.NodeID]bool, len(moving))
	for _, id := range moving {
		skip[id] = true
	}
	target = base.Translate(delta)
	query := target.Inflate(threshold + 1)
	var bestDX, bestDY float64
	var guideX, guideY *nodeEditorGuide
	bestX, bestY := threshold, threshold
	targetCX, targetCY := target.Center().X, target.Center().Y
	for _, id := range s.nodeGrid.Query(query) {
		if skip[id] {
			continue
		}
		gm := s.geom[id]
		if gm == nil || gm.hidden {
			continue
		}
		o := gm.rect
		oX := []float64{o.X, o.Center().X, o.Right()}
		oY := []float64{o.Y, o.Center().Y, o.Bottom()}
		tX := []float64{target.X, targetCX, target.Right()}
		tY := []float64{target.Y, targetCY, target.Bottom()}
		for i := range tX {
			if d := oX[i] - tX[i]; absf(d) <= bestX {
				bestX = absf(d)
				bestDX = d
				pos := oX[i]
				from := math.Min(o.Y, target.Y)
				to := math.Max(o.Bottom(), target.Bottom())
				g := nodeEditorGuide{vertical: true, pos: pos, from: from, to: to}
				guideX = &g
			}
			if d := oY[i] - tY[i]; absf(d) <= bestY {
				bestY = absf(d)
				bestDY = d
				pos := oY[i]
				from := math.Min(o.X, target.X)
				to := math.Max(o.Right(), target.Right())
				g := nodeEditorGuide{vertical: false, pos: pos, from: from, to: to}
				guideY = &g
			}
		}
	}
	delta.X += bestDX
	delta.Y += bestDY
	var guides []nodeEditorGuide
	if guideX != nil {
		guides = append(guides, *guideX)
	}
	if guideY != nil {
		guides = append(guides, *guideY)
	}
	return delta, guides
}

func (s *NodeEditorState) nextGesture(prefix string, id uint64) string {
	// Frames of one drag share a gesture so they merge into one undo step;
	// the sequence keeps the next drag, even of the same entity, separate.
	s.gestureSeq++
	return prefix + "-" + itoa64(id) + "-" + itoa64(s.gestureSeq)
}

func itoa64(v uint64) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}
