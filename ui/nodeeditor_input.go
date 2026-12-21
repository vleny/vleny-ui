package vlenyui

import (
	"math"
	"time"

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
	modePressReroute
	modeRerouteDrag
	modePressEmpty
	modePressContext
	// modeDrag moves every selected entity as one set. The press modes that
	// precede it remember which entity took the press, for a click that
	// collapses the selection on release.
	modeDrag
	modeResize
	modeGroupResize
	modeAnnotationResize
	modeGroupRegion
	modeMarquee
	modeCutting
	modePush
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
	hitReroute
	hitAddAnchor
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
	point      int
	group      graph.GroupID
	annotation graph.AnnotationID
	bundle     graph.BundleID
}

func (h nodeEditorHit) empty() bool { return h.kind == hitNone }

// nodeEditorAnnotationResize is one drag on a note's frame handle. before is
// the state at the press, so the whole drag undoes in one step.
type nodeEditorAnnotationResize struct {
	active     bool
	handle     nodeEditorResizeHandle
	annotation graph.AnnotationID
	start      graph.Point
	localStart graph.Point
	before     graph.AnnotationState
	gesture    string
	applied    bool
}

type nodeEditorDrag struct {
	start      graph.Point
	localStart graph.Point
	additive   bool
	// nodes, groups, anns and bundles are the selection's movable entities,
	// captured once at the press. A group brings its members: nodes the group
	// moves but the user did not select are appended to nodes, with the same
	// before position every frame translates.
	nodes       []graph.NodeID
	before      map[graph.NodeID]graph.Point
	groups      []graph.GroupID
	groupsBase  map[graph.GroupID]graph.GroupState
	anns        []graph.AnnotationID
	annsBase    map[graph.AnnotationID]graph.Rect
	bundles     []graph.BundleID
	bundlesBase map[graph.BundleID]graph.Point
	baseBounds  graph.Rect
	gesture     string
	applied     bool
	moved       bool
	// edge and point name a link waypoint being dragged; pointsBefore is the
	// full route at the press, so every move derives from it.
	edge         graph.EdgeID
	point        int
	pointsBefore []graph.Point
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
		// After the move has been applied, so a press that just became a drag
		// is already in a scrolling mode. A gesture that can scroll arms or
		// disarms the edge scroll as the pointer enters or leaves a margin;
		// the step replays the gesture from where the pointer is, so the
		// canvas follows without a further move event.
		s.syncAutoPan()
	case ui.PointerRelease, ui.PointerCancel:
		s.pointerUp(ev)
	}
}

// pointerHover follows the pointer over the canvas when nothing is pressed:
// OnPointer gives a press's moves alone.
func (s *NodeEditorState) pointerHover(x, y float32) {
	s.input.pointerSeen = true
	s.input.lastLocal = graph.Point{X: float64(x), Y: float64(y)}
	s.input.lastWorld = s.View.ScreenToWorld(s.input.lastLocal)
	if s.active == nil {
		return
	}
	if s.input.mode == modeIdle {
		s.updateHover(s.input.lastWorld)
	}
}

func (s *NodeEditorState) localAt(x, y float32) graph.Point {
	return graph.Point{X: float64(x), Y: float64(y)}
}

// startPan enters the pan gesture from the pointer's current place, so the
// first move pans by the movement after the press instead of from a stale or
// zero anchor.
func (s *NodeEditorState) startPan() {
	s.input.drag = nodeEditorDrag{localStart: s.input.lastLocal}
	s.input.mode = modePan
	s.updateCursor()
}

func (s *NodeEditorState) pointerDown(ev ui.PointerEvent) bool {
	// A press on the canvas is outside the palette, which is a sibling and
	// takes its own presses: dismiss it before the canvas gesture starts.
	if s.overlay.addOpen.Peek() {
		s.closeAdd(false)
	}
	s.input.pointerSeen = true
	s.input.lastMods = ev.Mods
	s.input.lastLocal = s.localAt(ev.X, ev.Y)
	s.input.lastWorld = s.View.ScreenToWorld(s.input.lastLocal)
	if s.active == nil {
		return false
	}
	s.input.touch = ev.Pointer == ui.PointerTouch
	if ev.Button == 0 && s.input.touch {
		s.armLongPress(s.input.lastWorld, s.input.lastLocal)
	}
	switch ev.Button {
	case 0:
	case 1:
		// A right press arms the menu and the pan together: a click that does
		// not move opens the menu where the button comes up, while a drag
		// pans the view.
		s.input.drag = nodeEditorDrag{localStart: s.input.lastLocal}
		s.input.mode = modePressContext
		return true
	case 2:
		s.startPan()
		return true
	default:
		return false
	}
	if s.input.space {
		s.startPan()
		return true
	}
	// Shift+Alt is free of every other gesture: Shift alone adds to the
	// selection and Alt alone never takes a press. The cut starts over
	// anything, since the line is aimed past nodes as often as at wires.
	if s.props.Behavior.CutWires && !s.props.Behavior.ReadOnly &&
		ev.Button == 0 && hasMod(ev.Mods, ui.Shift) && hasMod(ev.Mods, ui.Alt) {
		s.cuttingStart(s.input.lastWorld)
		return true
	}

	hit := s.hitTest(s.input.lastWorld)
	s.input.press = hit
	s.input.pressAt = s.input.lastWorld
	s.input.pressScr = s.input.lastLocal
	s.input.selBefore = s.Selection.Clone()
	s.input.drag = nodeEditorDrag{}
	s.input.link = nodeEditorLink{}
	s.input.guides = nil
	s.input.marquee = graph.Rect{}
	if hit.kind != hitAddAnchor {
		// A press anywhere else ends the hover rest; the button must not
		// reappear on release without a fresh dwell.
		s.resetAnchor()
	}

	if ev.Clicks >= 2 {
		// Defer to the release: a second press that turns into a drag is a
		// drag, not a double click.
		s.input.double = true
		s.input.doubleHit = hit
	}

	if hit.kind == hitNode || hit.kind == hitPort {
		if cb := s.props.Events.OnNodePointer; cb != nil && !s.props.Behavior.ReadOnly {
			node := hit.node
			if node == 0 {
				if p := s.active.Port(hit.port); p != nil {
					node = p.Node
				}
			}
			if cb(NodeEditorPointer{
				Node: node, Port: hit.port, Phase: NodeEditorPointerDown,
				Button: ev.Button, Clicks: ev.Clicks, Mods: ev.Mods,
				World: s.input.lastWorld, Local: s.input.lastLocal,
			}) {
				s.input.mode = modeHost
				s.updateCursor()
				return true
			}
		}
	}

	// The armed region tool only takes an empty press. Pressing an entity
	// disarms it and lets the press behave as usual.
	if s.input.gregion.armed {
		if hit.kind != hitNone {
			s.cancelGroupRegion()
		} else {
			s.input.gregion = nodeEditorGroupRegion{armed: true, start: s.input.lastWorld, local: s.input.lastLocal}
			s.input.mode = modeGroupRegion
			s.updateCursor()
			return true
		}
	}

	additive := ev.Mods&(ui.Shift|ui.Cmd|ui.Ctrl) != 0
	// Ctrl/Cmd+Shift on empty canvas pushes every node past the press along
	// the drag axis, opening room without taking the selection. Additive
	// selection still works: the gesture only answers an empty canvas press.
	if s.props.Behavior.PushItems && !s.props.Behavior.ReadOnly && hit.kind == hitNone &&
		ev.Button == 0 && hasMod(ev.Mods, ui.Cmd) && hasMod(ev.Mods, ui.Shift) {
		s.startPush()
		return true
	}
	// A resize handle sits on the node's rim and takes the press before the
	// body, a port or an edge. OnNodePointer above still had the first refusal.
	if node, handle := s.nodeResizeHandleUnder(s.input.lastWorld); handle != nodeResizeNone {
		// Pressing a handle of an already selected node keeps the selection:
		// a multi-selection resizes together. Any other press selects first.
		if !s.Selection.HasNode(node) {
			s.selectNode(node, additive)
		}
		if s.prepareNodeResize(node, handle, additive) {
			s.disarmLongPress()
			s.input.mode = modeResize
			s.updateCursor()
			return true
		}
	}
	// A group's frame handle sits on the frame rim. A node, port or edge under
	// the pointer keeps the press: groups never block the core gestures.
	if hit.kind != hitNode && hit.kind != hitPort && hit.kind != hitEdge && hit.kind != hitAddAnchor {
		if group, handle := s.groupResizeHandleUnder(s.input.lastWorld); handle != nodeResizeNone {
			s.selectGroup(group, additive)
			if s.prepareGroupResize(group, handle) {
				s.disarmLongPress()
				s.input.mode = modeGroupResize
				s.updateCursor()
				return true
			}
		}
	}
	// A note's frame handle sits on its rim, inside the same rule: nodes, ports
	// and wires keep the press.
	if hit.kind != hitNode && hit.kind != hitPort && hit.kind != hitEdge && hit.kind != hitAddAnchor {
		if id, handle := s.annotationResizeHandleUnder(s.input.lastWorld); handle != nodeResizeNone {
			s.selectAnnotation(id, additive)
			if s.prepareAnnotationResize(id, handle) {
				s.disarmLongPress()
				s.input.mode = modeAnnotationResize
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
		if s.props.Behavior.ReadOnly {
			s.input.mode = modePressNode
			return true
		}
		s.raiseOnSelect(hit.node)
		edge := s.inputEdgeForDrag(hit.port)
		if edge == 0 || !s.startReconnectEdge(edge, graph.In) {
			s.startLink(hit.port)
		}
		s.input.drag.localStart = s.input.lastLocal
		s.input.mode = modeLink
		s.updateCursor()
		return true
	case hitNode:
		s.selectNode(hit.node, additive)
		s.raiseOnSelect(hit.node)
		s.prepareSelectionDrag(uint64(hit.node), additive)
		s.input.mode = modePressNode
		s.updateCursor()
		return true
	case hitGroup:
		s.selectGroup(hit.group, additive)
		s.prepareSelectionDrag(uint64(hit.group), additive)
		s.input.mode = modePressGroup
		s.updateCursor()
		return true
	case hitAnnotation:
		s.selectAnnotation(hit.annotation, additive)
		s.prepareSelectionDrag(uint64(hit.annotation), additive)
		s.input.mode = modePressAnnotation
		s.updateCursor()
		return true
	case hitBundle:
		s.selectBundle(hit.bundle, additive)
		s.prepareSelectionDrag(uint64(hit.bundle), additive)
		s.input.mode = modePressBundle
		s.updateCursor()
		return true
	case hitReroute:
		s.selectEdge(hit.edge, additive)
		s.input.drag.localStart = s.input.lastLocal
		s.input.drag.start = s.input.lastWorld
		s.input.drag.edge = hit.edge
		s.input.drag.point = hit.point
		s.input.drag.pointsBefore = append([]graph.Point(nil), s.active.Edge(hit.edge).Points...)
		s.input.drag.gesture = s.nextGesture("point", uint64(hit.edge))
		s.input.mode = modePressReroute
		s.updateCursor()
		return true
	case hitEdge:
		s.selectEdge(hit.edge, additive)
		s.input.drag.localStart = s.input.lastLocal
		s.input.drag.start = s.input.lastWorld
		s.input.mode = modePressEdge
		s.updateCursor()
		return true
	case hitAddAnchor:
		at, ok := s.anchorButtonAt()
		s.resetAnchor()
		if ok {
			s.insertPoint(hit.edge, at)
		}
		s.updateCursor()
		return true
	}
	if !additive {
		s.Selection.Clear()
		s.selectionChanged()
	}
	s.input.drag.localStart = s.input.lastLocal
	s.input.drag.start = s.input.lastWorld
	s.input.drag.additive = additive
	s.input.drag.panOnEmpty = s.input.touch
	s.input.mode = modePressEmpty
	s.updateCursor()
	return true
}

// raiseOnSelect puts a pressed node above the others when the host opted in.
// It is a presentation-order change, so it does not enter the history.
func (s *NodeEditorState) raiseOnSelect(id graph.NodeID) {
	if !s.props.Behavior.RaiseOnSelect || s.props.Behavior.ReadOnly || s.active == nil {
		return
	}
	if s.active.RaiseNodes([]graph.NodeID{id}) {
		s.invalidate()
	}
}

// selectNode and its siblings keep a multi-selection when the press lands on
// a member: the drag that follows moves the whole set. A press that never
// moves collapses to the pressed entity on release, which is where a plain
// click picks one item out of several.
func (s *NodeEditorState) selectNode(id graph.NodeID, additive bool) {
	if additive {
		if !s.Selection.HasNode(id) {
			s.Selection.AddNode(id)
			s.selectionChanged()
		}
		return
	}
	if !s.Selection.HasNode(id) {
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
	if !s.Selection.HasGroup(id) {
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
	if !s.Selection.HasAnnotation(id) {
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
	if !s.Selection.HasBundle(id) {
		s.Selection.Clear()
		s.Selection.AddBundle(id)
		s.selectionChanged()
	}
}

// prepareSelectionDrag captures every movable entity in the selection and the
// frame a group contributes. Nodes the selection does not name but a selected
// group moves join the same before map, so they translate with the frame.
func (s *NodeEditorState) prepareSelectionDrag(anchor uint64, additive bool) {
	g := s.active
	d := &s.input.drag
	d.localStart = s.input.lastLocal
	d.start = s.input.lastWorld
	d.additive = additive
	d.gesture = s.nextGesture("move", anchor)
	d.before = map[graph.NodeID]graph.Point{}
	d.groupsBase = map[graph.GroupID]graph.GroupState{}
	d.annsBase = map[graph.AnnotationID]graph.Rect{}
	d.bundlesBase = map[graph.BundleID]graph.Point{}
	if g == nil {
		return
	}
	var bounds graph.Rect
	addNode := func(id graph.NodeID) {
		n := g.Node(id)
		if n == nil {
			return
		}
		if _, ok := d.before[id]; ok {
			return
		}
		d.before[id] = n.Position
		d.nodes = append(d.nodes, id)
		if gm := s.proj.geom[id]; gm != nil && !gm.hidden {
			bounds = bounds.Union(gm.rect)
		}
	}
	for _, id := range s.Selection.NodeIDs() {
		addNode(id)
	}
	for _, id := range s.Selection.GroupIDs() {
		gr := g.Group(id)
		if gr == nil {
			continue
		}
		d.groups = append(d.groups, id)
		d.groupsBase[id] = graph.StateOfGroup(gr)
		bounds = bounds.Union(groupFrame(gr))
		for _, nid := range g.Members(id) {
			addNode(nid)
		}
	}
	for _, id := range s.Selection.AnnotationIDs() {
		if a := g.Annotation(id); a != nil {
			d.anns = append(d.anns, id)
			d.annsBase[id] = a.Rect
			bounds = bounds.Union(a.Rect)
		}
	}
	for _, id := range s.Selection.BundleIDs() {
		if b := g.Bundle(id); b != nil {
			d.bundles = append(d.bundles, id)
			d.bundlesBase[id] = b.At
			bounds = bounds.Union(graph.Rect{X: b.At.X, Y: b.At.Y})
		}
	}
	d.baseBounds = bounds
	if len(d.groups) > 0 {
		// Dragging a frame is not a node drop: the pointer is inside the
		// frame it moves, so membership must stay as it is.
		d.drop = 0
	}
}

func (s *NodeEditorState) startLink(port graph.PortID) {
	p := s.active.Port(port)
	if p == nil {
		return
	}
	gm := s.proj.geom[p.Node]
	anchor := s.input.lastWorld
	if gm != nil {
		if at, ok := gm.ports[port]; ok {
			anchor = at
		}
	}
	s.input.link = nodeEditorLink{
		source: port, sourceNode: p.Node, sourceDir: p.Direction,
		anchor: anchor, pointer: s.input.lastWorld,
	}
}

// inputEdgeForDrag returns the edge a press on a connected input takes over.
// A multi-connection input with several wires keeps the old behavior and
// starts a new link instead of guessing which one the user meant.
func (s *NodeEditorState) inputEdgeForDrag(port graph.PortID) graph.EdgeID {
	if s == nil || s.active == nil || !s.props.Behavior.Links.DragFromInput {
		return 0
	}
	p := s.active.Port(port)
	if p == nil || p.Direction != graph.In {
		return 0
	}
	var found graph.EdgeID
	count := 0
	for _, e := range s.active.EdgesOfPort(port) {
		if e == nil || e.To != port {
			continue
		}
		count++
		if found == 0 || e.ID < found {
			found = e.ID
		}
	}
	if count != 1 {
		return 0
	}
	return found
}

func (s *NodeEditorState) pointerMove(ev ui.PointerEvent) bool {
	s.input.pointerSeen = true
	s.input.lastLocal = s.localAt(ev.X, ev.Y)
	s.input.lastMods = ev.Mods
	world := s.View.ScreenToWorld(s.input.lastLocal)
	s.input.lastWorld = world
	if s.active == nil {
		return false
	}
	if s.input.pinch.active {
		// The two-finger gesture owns the view; the first finger's movement is
		// no longer a drag of what it started on.
		return true
	}
	if s.input.longPress.armed && s.input.lastLocal.Distance(s.input.longPress.from) > s.dragThreshold() {
		s.disarmLongPress()
	}
	switch s.input.mode {
	case modeIdle, modePressNode, modePressGroup, modePressAnnotation, modePressBundle, modePressEdge, modePressEmpty:
		if s.input.mode == modeIdle {
			s.updateHover(world)
		}
	}
	switch s.input.mode {
	case modePan:
		d := s.input.lastLocal.Sub(s.input.drag.localStart)
		s.input.drag.localStart = s.input.lastLocal
		s.View = s.View.PanBy(d)
		s.notifyView()
		return true
	case modePressNode, modePressGroup, modePressAnnotation, modePressBundle:
		if s.props.Behavior.ReadOnly || s.dragDistance() < s.dragThreshold() {
			return true
		}
		s.input.mode = modeDrag
		s.input.drag.moved = true
		s.updateCursor()
		s.applySelectionDrag(world)
		return true
	case modeDrag:
		s.applySelectionDrag(world)
		return true
	case modeResize:
		s.applyNodeResize(world, ev.Mods&ui.Shift != 0)
		return true
	case modeGroupResize:
		s.applyGroupResize(world)
		return true
	case modeAnnotationResize:
		s.applyAnnotationResize(world)
		return true
	case modeGroupRegion:
		s.input.gregion.rect = graph.RectBetween(s.input.gregion.start, world)
		s.invalidate()
		return true
	case modeCutting:
		s.cuttingMove(world)
		return true
	case modePush:
		if s.input.push.axis == pushAxisNone {
			if s.dragDistance() < s.dragThreshold() {
				return true
			}
			s.input.push.axis = s.pushAxisAt(world)
			s.input.push.gesture = s.nextGesture("push", 0)
			s.pushCapture(s.input.push.axis)
			s.updateCursor()
			s.invalidate()
		}
		s.applyPush(world)
		return true
	case modePressReroute:
		if s.props.Behavior.ReadOnly || s.dragDistance() < s.dragThreshold() {
			return true
		}
		s.input.mode = modeRerouteDrag
		s.input.drag.moved = true
		s.applyPointDrag(world)
		return true
	case modeRerouteDrag:
		s.applyPointDrag(world)
		return true
	case modePressEdge:
		if s.props.Behavior.ReadOnly || s.dragDistance() < s.dragThreshold() {
			return true
		}
		s.startReconnect()
		s.input.link.moved = true
		s.input.mode = modeLink
		s.updateLink(world)
		return true
	case modePressContext:
		if s.dragDistance() < s.dragThreshold() {
			// A right click stays armed until release, and the menu opens
			// where the button comes up.
			return true
		}
		// A right drag pans instead of opening the menu. Start where the
		// pointer crossed the threshold, so the view does not jump by the
		// slop the press kept still.
		s.input.mode = modePan
		s.input.drag.localStart = s.input.lastLocal
		s.updateCursor()
		return true
	case modePressEmpty:
		if s.dragDistance() < s.dragThreshold() {
			return true
		}
		if s.input.drag.panOnEmpty {
			// Start the pan where the finger crossed the threshold, so the
			// view does not jump by the slop the press kept still.
			s.input.mode = modePan
			s.input.drag.localStart = s.input.lastLocal
			s.input.drag.moved = true
			s.updateCursor()
			return true
		}
		s.input.mode = modeMarquee
		s.input.drag.moved = true
		s.updateMarquee(world)
		return true
	case modeMarquee:
		s.updateMarquee(world)
		return true
	case modeLink:
		if !s.input.link.moved {
			if s.dragDistance() < s.dragThreshold() {
				return true
			}
			s.input.link.moved = true
		}
		s.updateLink(world)
		return true
	case modeHost:
		if cb := s.props.Events.OnNodePointer; cb != nil {
			hit := s.input.press
			cb(NodeEditorPointer{
				Node: hit.node, Port: hit.port, Phase: NodeEditorPointerMove,
				Button: ev.Button, Mods: ev.Mods, World: world, Local: s.input.lastLocal,
			})
		}
		return true
	}
	return false
}

func (s *NodeEditorState) dragDistance() float64 {
	return s.input.lastLocal.Distance(s.input.drag.localStart)
}

func (s *NodeEditorState) pointerUp(ev ui.PointerEvent) bool {
	s.input.lastLocal = s.localAt(ev.X, ev.Y)
	s.input.lastWorld = s.View.ScreenToWorld(s.input.lastLocal)
	if s.active == nil {
		s.resetInteraction()
		return false
	}
	if s.input.pinch.active {
		// A pinch never also clicks or commits the first finger's press.
		s.resetInteraction()
		return true
	}
	canceled := ev.Kind == ui.PointerCancel
	was := s.input.mode
	switch was {
	case modeHost:
		if cb := s.props.Events.OnNodePointer; cb != nil {
			hit := s.input.press
			cb(NodeEditorPointer{
				Node: hit.node, Port: hit.port, Phase: NodeEditorPointerUp,
				Button: ev.Button, Clicks: ev.Clicks, Mods: ev.Mods,
				World: s.input.lastWorld, Local: s.input.lastLocal,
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
		s.finishPressNode()
	case modePressGroup:
		s.finishPressGroup()
	case modePressAnnotation:
		s.finishPressAnnotation()
	case modePressBundle:
		s.finishPressBundle()
	case modeDrag:
		s.commitSelectionDrag()
	case modeResize:
		// A click that never resized toggles, as a click on the body does; a
		// drag keeps the selection it resized.
		if !s.input.resize.applied && s.input.resize.additive && s.input.selBefore.HasNode(s.input.resize.node) {
			s.Selection.ToggleNode(s.input.resize.node)
			s.selectionChanged()
		}
		s.commitNodeResize()
	case modeGroupResize:
		s.commitGroupResize()
	case modeAnnotationResize:
		s.commitAnnotationResize()
	case modeGroupRegion:
		s.finishGroupRegion()
	case modeCutting:
		s.cuttingFinish()
	case modePush:
		s.commitPush()
	case modeRerouteDrag:
		s.commitPointDrag()
	case modeMarquee:
		s.updateMarquee(s.input.lastWorld)
	case modeLink:
		s.finishLink()
	case modePressReroute:
		// A click on a waypoint only selects its edge.
	case modePressEdge:
		// A click on an edge only selects it.
	case modePressContext:
		// The complete right click opens the menu. A canceled press that never
		// lifts its button opens nothing.
		s.contextMenuAt(s.input.lastWorld, s.input.lastLocal)
	case modePressEmpty:
		// A click on empty canvas cleared the selection on press; a double
		// click opens the add-node palette when the editor opted in.
		if s.input.double {
			s.openAdd(s.input.pressAt, s.input.pressScr)
		}
	}
	switch was {
	case modePressNode, modePressGroup, modePressAnnotation, modePressEdge, modePressReroute, modeLink:
		if s.input.double {
			s.doubleClick(s.input.doubleHit)
		}
	}
	s.resetInteraction()
	return true
}

func (s *NodeEditorState) resetInteraction() {
	s.stopAutoPan()
	s.input.mode = modeIdle
	s.input.double = false
	s.input.doubleHit = nodeEditorHit{}
	s.input.drag = nodeEditorDrag{}
	s.input.resize = nodeEditorResize{}
	s.input.gresize = nodeEditorGroupResize{}
	s.input.aresize = nodeEditorAnnotationResize{}
	s.input.gregion = nodeEditorGroupRegion{}
	s.input.link = nodeEditorLink{}
	s.input.cut = nodeEditorCutting{}
	s.input.push = nodeEditorPush{}
	s.input.guides = nil
	s.input.marquee = graph.Rect{}
	s.input.press = nodeEditorHit{}
	s.disarmLongPress()
	s.updateCursor()
	s.invalidate()
}

// A press that never became a drag is a click. The press kept a multi-
// selection so a drag could move it; the click now narrows to the pressed
// entity, or toggles it when the press was additive.
func (s *NodeEditorState) finishPressNode() {
	id := s.input.press.node
	if s.input.drag.additive {
		if s.input.selBefore.HasNode(id) {
			s.Selection.ToggleNode(id)
			s.selectionChanged()
		}
		return
	}
	if s.input.selBefore.HasNode(id) && s.input.selBefore.Count() > 1 {
		s.Selection.Clear()
		s.Selection.AddNode(id)
		s.selectionChanged()
	}
}

func (s *NodeEditorState) finishPressGroup() {
	id := s.input.press.group
	if gr := s.active.Group(id); gr != nil && s.groupChevronAt(gr, s.input.pressAt) {
		// A click on the chevron is the group's disclosure: it folds or
		// unfolds instead of narrowing the selection. The press already made
		// the group selected, so a drag off the chevron still moves it.
		if s.SetGroupCollapsed(id, !gr.Collapsed) {
			return
		}
	}
	if s.input.drag.additive {
		if s.input.selBefore.HasGroup(id) {
			s.Selection.ToggleGroup(id)
			s.selectionChanged()
		}
		return
	}
	if s.input.selBefore.HasGroup(id) && s.input.selBefore.Count() > 1 {
		s.Selection.Clear()
		s.Selection.AddGroup(id)
		s.selectionChanged()
	}
}

func (s *NodeEditorState) finishPressAnnotation() {
	id := s.input.press.annotation
	if s.input.drag.additive {
		if s.input.selBefore.HasAnnotation(id) {
			s.Selection.ToggleAnnotation(id)
			s.selectionChanged()
		}
		return
	}
	if s.input.selBefore.HasAnnotation(id) && s.input.selBefore.Count() > 1 {
		s.Selection.Clear()
		s.Selection.AddAnnotation(id)
		s.selectionChanged()
	}
}

func (s *NodeEditorState) finishPressBundle() {
	id := s.input.press.bundle
	if s.input.drag.additive {
		if s.input.selBefore.HasBundle(id) {
			s.Selection.ToggleBundle(id)
			s.selectionChanged()
		}
		return
	}
	if s.input.selBefore.HasBundle(id) && s.input.selBefore.Count() > 1 {
		s.Selection.Clear()
		s.Selection.AddBundle(id)
		s.selectionChanged()
	}
}

func (s *NodeEditorState) cancelGesture() {
	if s.input.drag.applied || s.input.resize.applied || s.input.gresize.applied ||
		s.input.aresize.applied || s.input.push.applied {
		s.History.Undo(s.active)
		s.fullGeometry()
		s.proj.diagRev = 0
	}
	if s.input.mode == modeMarquee || s.input.mode == modeLink || s.input.mode == modePressNode ||
		s.input.mode == modePressGroup || s.input.mode == modePressAnnotation ||
		s.input.mode == modePressBundle || s.input.mode == modePressEdge ||
		s.input.mode == modePressReroute || s.input.mode == modeRerouteDrag ||
		s.input.mode == modePressEmpty || s.input.mode == modeResize ||
		s.input.mode == modeGroupResize || s.input.mode == modeAnnotationResize ||
		s.input.mode == modeDrag {
		s.Selection = s.input.selBefore.Clone()
		s.selectionChanged()
	}
	s.resetInteraction()
}

// applySelectionDrag translates every movable entity in the gesture from its
// state at the press. A group frame and its members share the delta, so the
// frame never drifts from the nodes it holds. The guide snap uses the union of
// the moving entities as one bounds.
func (s *NodeEditorState) applySelectionDrag(world graph.Point) {
	d := &s.input.drag
	g := s.active
	if g == nil || d.gesture == "" {
		return
	}
	delta := world.Sub(d.start)
	delta, guides := s.snapDrag(delta, d.baseBounds, d.nodes)
	s.input.guides = guides
	cmd := graph.NewMoveSelection(d.before, d.groupsBase, d.annsBase, d.bundlesBase, delta, d.gesture)
	cmd.Name = s.selectionDragLabel()
	if err := s.History.Do(g, cmd); err != nil {
		return
	}
	d.applied = true
	if len(d.nodes) > 0 {
		s.updateGeometryFor(d.nodes)
	}
	for _, id := range d.bundles {
		s.updateBundleGeometry(g.Bundle(id))
	}
	if len(d.nodes) == 0 && len(d.bundles) == 0 {
		// Only frames and notes moved; they are drawn from the graph, so the
		// projection stays valid and no rebuild is needed.
		s.proj.rev = g.Revision()
	}
	if len(d.groups) == 0 && len(d.nodes) > 0 {
		// A frame drag is not a node drop: its pointer is inside the frame it
		// moves, which would otherwise swallow every dragged node.
		s.updateDropGroup()
	}
	s.invalidate()
}

// applyPointDrag moves one link waypoint. Every frame derives the route from
// the points at the press, so a drag back to the start leaves it where it was.
func (s *NodeEditorState) applyPointDrag(world graph.Point) {
	g := s.active
	if g == nil || s.input.drag.edge == 0 || s.input.drag.point < 0 || s.input.drag.point >= len(s.input.drag.pointsBefore) {
		return
	}
	after := append([]graph.Point(nil), s.input.drag.pointsBefore...)
	point := world
	if s.props.Behavior.SnapToGrid {
		step := s.gridSize()
		if step > 0 {
			point.X = math.Round(point.X/step) * step
			point.Y = math.Round(point.Y/step) * step
		}
	}
	after[s.input.drag.point] = point
	cmd := graph.NewSetEdgePoints(g, s.input.drag.edge, after, s.input.drag.gesture, "Move link point")
	if cmd == nil {
		return
	}
	if err := s.History.Do(g, cmd); err != nil {
		return
	}
	s.input.drag.applied = true
	if e := g.Edge(s.input.drag.edge); e != nil {
		s.updateEdgePath(e)
	}
	s.proj.rev = g.Revision()
	s.invalidate()
}

func (s *NodeEditorState) commitPointDrag() {
	if !s.input.drag.applied {
		return
	}
	s.pendingChange(NodeEditorChangeReroute, "Move link point", nil, []graph.EdgeID{s.input.drag.edge})
	s.invalidate()
}

// commitSelectionDrag closes a move gesture. It adds the side effects that
// need the release state: drop membership for a node drag and the group frames
// that grow to keep their members. They ride on the same gesture, so undo
// restores the whole selection in one step.
func (s *NodeEditorState) commitSelectionDrag() {
	d := &s.input.drag
	g := s.active
	if g == nil || !d.moved || !d.applied || s.props.Behavior.ReadOnly {
		return
	}
	var membershipBefore, membershipAfter map[graph.NodeID]graph.GroupID
	if len(d.groups) == 0 && len(d.nodes) > 0 {
		membershipBefore, membershipAfter = s.dropMembership()
	}
	nodesAfter := make(map[graph.NodeID]graph.Point, len(d.nodes))
	finalGroups := make(map[graph.NodeID]graph.GroupID, len(d.nodes))
	for _, id := range d.nodes {
		if n := g.Node(id); n != nil {
			nodesAfter[id] = n.Position
			finalGroups[id] = n.Group
		}
	}
	for id, group := range membershipAfter {
		finalGroups[id] = group
	}
	groupsBefore := make(map[graph.GroupID]graph.GroupState, len(d.groupsBase))
	for id, state := range d.groupsBase {
		groupsBefore[id] = state
	}
	groupsAfter := make(map[graph.GroupID]graph.GroupState, len(d.groupsBase))
	for id := range d.groupsBase {
		if gr := g.Group(id); gr != nil {
			groupsAfter[id] = graph.StateOfGroup(gr)
		}
	}
	if !s.props.Behavior.DisableAutoFitGroups {
		grownBefore, grownAfter := s.growGroupFrames(g, finalGroups)
		for id, state := range grownAfter {
			if _, ok := groupsAfter[id]; !ok {
				// This frame did not travel with the gesture, so its state at
				// release is the state the gesture started from.
				if before, ok := grownBefore[id]; ok {
					groupsBefore[id] = before
				}
			}
			groupsAfter[id] = state
		}
	}
	notesAfter := make(map[graph.AnnotationID]graph.Rect, len(d.anns))
	for _, id := range d.anns {
		if a := g.Annotation(id); a != nil {
			notesAfter[id] = a.Rect
		}
	}
	bundlesAfter := make(map[graph.BundleID]graph.Point, len(d.bundles))
	for _, id := range d.bundles {
		if b := g.Bundle(id); b != nil {
			bundlesAfter[id] = b.At
		}
	}
	cmd := &graph.MoveSelectionCommand{
		Name:             s.selectionDragLabel(),
		Gesture:          d.gesture,
		NodesBefore:      d.before,
		NodesAfter:       nodesAfter,
		GroupsBefore:     groupsBefore,
		GroupsAfter:      groupsAfter,
		NotesBefore:      d.annsBase,
		NotesAfter:       notesAfter,
		BundlesBefore:    d.bundlesBase,
		BundlesAfter:     bundlesAfter,
		MembershipBefore: membershipBefore,
		MembershipAfter:  membershipAfter,
	}
	if err := s.History.Do(g, cmd); err != nil {
		return
	}
	// Membership and a grown frame do not change ports or wires.
	s.proj.rev = g.Revision()
	if len(membershipAfter) > 0 {
		s.pendingChange(NodeEditorChangeGroup, "Move to group", d.nodes, nil, groupRefs([]graph.GroupID{d.drop})...)
	}
	// The selection stays as it was: a drag moves the set the press deferred.
	// It also names what the host hears about, so a moved group reports a
	// group rather than the members the frame carried along.
	selectedNodes := s.Selection.NodeIDs()
	refs := make([]graph.EntityRef, 0, len(d.groups)+len(d.anns)+len(d.bundles))
	for _, id := range d.groups {
		refs = append(refs, graph.GroupRef(id))
	}
	for _, id := range d.anns {
		refs = append(refs, graph.AnnotationRef(id))
	}
	for _, id := range d.bundles {
		refs = append(refs, graph.BundleRef(id))
	}
	switch {
	case len(selectedNodes) > 0:
		s.pendingChange(NodeEditorChangeMove, cmd.Label(), selectedNodes, nil, refs...)
	case len(d.groups) > 0:
		s.pendingChange(NodeEditorChangeGroup, cmd.Label(), nil, nil, refs...)
	case len(d.anns) > 0:
		s.pendingChange(NodeEditorChangeMove, cmd.Label(), nil, nil, refs...)
	case len(d.bundles) > 0:
		s.pendingChange(NodeEditorChangeBundle, cmd.Label(), nil, nil, refs...)
	}
}

// selectionDragLabel names the undo step after what the gesture moved. The
// selected nodes count excludes the members a selected group carries, so a
// lone frame keeps the Move group label.
func (s *NodeEditorState) selectionDragLabel() string {
	d := &s.input.drag
	switch {
	case len(s.Selection.NodeIDs()) == 0 && len(d.groups) > 0 && len(d.anns) == 0 && len(d.bundles) == 0:
		return "Move group"
	case len(s.Selection.NodeIDs()) == 0 && len(d.groups) == 0 && len(d.anns) > 0 && len(d.bundles) == 0:
		return "Move note"
	case len(s.Selection.NodeIDs()) == 0 && len(d.groups) == 0 && len(d.anns) == 0 && len(d.bundles) > 0:
		return "Move tie"
	}
	return "Move"
}

func (s *NodeEditorState) startReconnect() {
	if s.input.press.kind == hitEdge {
		s.startReconnectEdge(s.input.press.edge, graph.Out)
	}
}

// startReconnectEdge takes over an existing edge and keeps the end named by
// anchor fixed while the drag retargets the other one. A wire drag keeps its
// source output and offers another input; a press on a connected input keeps
// the input and offers another source output.
func (s *NodeEditorState) startReconnectEdge(id graph.EdgeID, anchor graph.Direction) bool {
	g := s.active
	if g == nil || g.Edge(id) == nil {
		return false
	}
	e := g.Edge(id)
	port := e.From
	if anchor == graph.In {
		port = e.To
	}
	s.input.link = nodeEditorLink{
		source: port, edge: e.ID, sourceDir: anchor,
		anchor: s.input.lastWorld, pointer: s.input.lastWorld,
	}
	if p := g.Port(port); p != nil {
		s.input.link.sourceNode = p.Node
		s.input.link.sourceDir = p.Direction
		if gm := s.proj.geom[p.Node]; gm != nil {
			if at, ok := gm.ports[port]; ok {
				s.input.link.anchor = at
			}
		}
	}
	return true
}

func (s *NodeEditorState) updateLink(world graph.Point) {
	s.input.link.pointer = world
	s.input.link.target = 0
	s.input.link.targetNode = 0
	radius := s.portSnapRadius() / s.View.Normalized().Zoom
	if port, node, at, ok := s.nearestPort(world, radius, s.input.link.source); ok {
		s.input.link.target = port
		s.input.link.targetNode = node
		s.input.link.check = s.checkLink(port)
		_ = at
	} else {
		s.input.link.check = graph.ConnectCheck{}
	}
	s.input.link.valid = s.input.link.target != 0 && s.input.link.check.Allowed
	s.updateCursor()
	s.invalidate()
}

func (s *NodeEditorState) checkLink(target graph.PortID) graph.ConnectCheck {
	g := s.active
	reg := s.props.Registry
	if g == nil || target == 0 {
		return graph.ConnectCheck{}
	}
	var from, to graph.PortID
	if s.input.link.sourceDir == graph.Out {
		from, to = s.input.link.source, target
	} else {
		from, to = target, s.input.link.source
	}
	if s.input.link.edge != 0 {
		return g.CheckConnectExcluding(reg, from, to, s.input.link.edge)
	}
	return g.CheckConnect(reg, from, to)
}

func (s *NodeEditorState) finishLink() {
	g := s.active
	if g == nil {
		return
	}
	if !s.input.link.moved {
		return
	}
	if s.input.link.target == 0 {
		s.finishLinkOnEmpty()
		return
	}
	if !s.input.link.check.Allowed {
		if cb := s.props.Events.OnConnectRejected; cb != nil {
			from, to := s.input.link.source, s.input.link.target
			if s.input.link.sourceDir != graph.Out {
				from, to = to, from
			}
			cb(from, to, s.input.link.check)
		}
		return
	}
	from, to := s.input.link.source, s.input.link.target
	if s.input.link.sourceDir != graph.Out {
		from, to = to, from
	}
	if s.input.link.edge != 0 {
		if e := g.Edge(s.input.link.edge); e != nil && e.From == from && e.To == to {
			return
		}
		connect := graph.NewConnect(from, to, s.props.Registry)
		cmd := &graph.CompositeCommand{Name: "Reconnect", Commands: []graph.Command{
			graph.NewRemoveEdges(g, []graph.EdgeID{s.input.link.edge}),
			connect,
		}}
		if err := s.History.Do(g, cmd); err != nil {
			s.rejectConnect(from, to, err)
			return
		}
		if connect.Edge != nil {
			s.input.link.edge = connect.Edge.ID
		}
	} else {
		cmd := graph.NewConnect(from, to, s.props.Registry)
		if err := s.History.Do(g, cmd); err != nil {
			s.rejectConnect(from, to, err)
			return
		}
		if cmd.Edge != nil {
			s.input.link.edge = cmd.Edge.ID
		}
	}
	s.fullGeometry()
	s.proj.diagRev = 0
	s.Selection.Clear()
	if s.input.link.edge != 0 {
		s.Selection.AddEdge(s.input.link.edge)
	}
	s.selectionChanged()
	s.pendingChange(NodeEditorChangeConnect, "Connect", nil, s.Selection.EdgeIDs())
	s.invalidate()
}

// finishLinkOnEmpty handles a link released on empty canvas: it may ask the
// host to create a node, open the built-in palette, detach a reconnected edge,
// or do nothing. The options decide, and the zero value keeps the old no-op.
func (s *NodeEditorState) finishLinkOnEmpty() {
	world := s.input.link.pointer
	screen := s.View.WorldToScreen(world)
	if s.props.Behavior.Links.CreateOnEmpty {
		if cb := s.props.Events.OnCreateNodeMenu; cb != nil {
			cb(NodeEditorCreate{
				World: world, Screen: screen,
				SourceNode: s.input.link.sourceNode, SourcePort: s.input.link.source, Direction: s.input.link.sourceDir,
				Edge: s.input.link.edge,
			})
			return
		}
	}
	if s.props.Behavior.Links.PaletteOnEmpty && s.openAddFromLink(world, screen, s.input.link.source, s.input.link.edge) {
		return
	}
	if s.props.Behavior.Links.DetachOnEmpty && s.input.link.edge != 0 {
		s.detachLinkEdge(s.input.link.edge)
	}
}

// detachLinkEdge removes an edge through the history, for a reconnect that
// ends on empty canvas.
func (s *NodeEditorState) detachLinkEdge(id graph.EdgeID) bool {
	g := s.active
	if g == nil || g.Edge(id) == nil {
		return false
	}
	cmd := graph.NewRemoveEdges(g, []graph.EdgeID{id})
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.Selection.Clear()
	s.selectionChanged()
	s.fullGeometry()
	s.proj.diagRev = 0
	s.pendingChange(NodeEditorChangeDisconnect, "Disconnect", nil, []graph.EdgeID{id})
	s.invalidate()
	return true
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
	a := s.View.ScreenToWorld(s.input.drag.localStart)
	r := graph.RectBetween(a, world)
	s.input.marquee = r
	// Dragging left to right is a window selection: only what the box
	// encloses is taken. Right to left is a crossing selection: anything the
	// box touches is taken. Both directions read from the drag start.
	// Wires ignore the direction: they run long and cross each other, so
	// enclosing one whole is impractical and a touch always takes it.
	// A box with no width or height encloses nothing; it takes what the line
	// touches so an axis-aligned drag still selects.
	enclosed := world.X >= a.X && r.W > 0 && r.H > 0
	hits := func(target graph.Rect) bool {
		if enclosed {
			return r.ContainsRect(target)
		}
		return r.Intersects(target)
	}
	// The spatial index treats an empty rectangle as no query. A line has
	// one empty dimension, so widen only the query copy by a hair; the hits
	// above still test the exact marquee.
	qr := r
	const queryPad = 1e-4
	if qr.W == 0 {
		qr.X -= queryPad
		qr.W = 2 * queryPad
	}
	if qr.H == 0 {
		qr.Y -= queryPad
		qr.H = 2 * queryPad
	}
	sel := s.input.selBefore.Clone()
	if !s.input.drag.additive {
		sel.Clear()
	}
	for _, id := range s.nodeQuery(qr) {
		gm := s.proj.geom[id]
		if gm == nil || gm.hidden {
			continue
		}
		if hits(gm.rect) {
			sel.AddNode(id)
		}
	}
	for _, id := range s.edgeQuery(qr) {
		if e := g.Edge(id); e == nil || !s.edgeShown(e) {
			continue
		}
		p, ok := s.proj.paths[id]
		if !ok {
			continue
		}
		if p.IntersectsRect(r) {
			sel.AddEdge(id)
		}
	}
	for _, gr := range g.Groups() {
		// Window selection (left to right) still needs the box to enclose
		// the frame: a crossing touch would drag every member when one was
		// aimed at. Crossing selection (right to left) takes a group as
		// soon as the marquee intersects its frame, the same rule as nodes.
		if gr != nil && hits(groupFrame(gr)) {
			sel.AddGroup(gr.ID)
		}
	}
	for _, an := range g.Annotations() {
		if an != nil && hits(an.Rect) {
			sel.AddAnnotation(an.ID)
		}
	}
	for _, b := range g.Bundles() {
		if b != nil && r.Contains(b.At) {
			sel.AddBundle(b.ID)
		}
	}
	s.Selection = sel
	s.selectionChanged()
}

func (s *NodeEditorState) updateHover(world graph.Point) {
	h := s.hitTest(world)
	s.syncAnchor(h)
	if h != s.input.hover {
		// The tip follows the button, not the wire: reaching it starts a new
		// wait even when the wire under it stays the same.
		s.input.anchorTipArmed = time.Time{}
		s.input.hover = h
		if cb := s.props.Events.OnHover; cb != nil {
			cb(NodeEditorHover{
				Target: h.ref(), World: world,
				Screen: s.View.WorldToScreen(world),
			})
		}
		s.invalidate()
	}
	s.updateCursor()
}

// clearHover drops the pointer target when it leaves the canvas, so a host
// tooltip does not stay behind.
func (s *NodeEditorState) clearHover() {
	if s == nil || s.input.hover.kind == hitNone {
		return
	}
	s.input.hover = nodeEditorHit{}
	s.resetAnchor()
	if cb := s.props.Events.OnHover; cb != nil {
		cb(NodeEditorHover{})
	}
	s.updateCursor()
	s.invalidate()
}

// ref names the entity a hit points at; an empty hit is EntityNone.
func (h nodeEditorHit) ref() graph.EntityRef {
	switch h.kind {
	case hitNode:
		return graph.NodeRef(h.node)
	case hitPort:
		return graph.PortRef(h.port)
	case hitEdge:
		return graph.EdgeRef(h.edge)
	case hitReroute:
		return graph.EdgeRef(h.edge)
	case hitAddAnchor:
		return graph.EdgeRef(h.edge)
	case hitGroup:
		return graph.GroupRef(h.group)
	case hitAnnotation:
		return graph.AnnotationRef(h.annotation)
	case hitBundle:
		return graph.BundleRef(h.bundle)
	}
	return graph.EntityRef{}
}

// edgeShown reports whether a wire is painted and takes the pointer under the
// current LinkVisibility. Selection and run state always stay visible, so a
// hidden view never strands an entity the host can still act on.
func (s *NodeEditorState) edgeShown(e *graph.Edge) bool {
	if e == nil {
		return false
	}
	switch s.props.Behavior.LinkVisibility {
	case NodeEditorLinkHidden:
		return s.edgeAlwaysShown(e)
	case NodeEditorLinkOnHover:
		if s.edgeAlwaysShown(e) {
			return true
		}
		if s.input.hover.kind == hitEdge && s.input.hover.edge == e.ID {
			return true
		}
		if s.input.hover.kind == hitAddAnchor && s.input.hover.edge == e.ID {
			return true
		}
		if s.input.hover.kind == hitReroute && s.input.hover.edge == e.ID {
			return true
		}
		return s.hoveredNode() != 0 && s.edgeTouchesNode(e, s.hoveredNode())
	default:
		return true
	}
}

func (s *NodeEditorState) edgeAlwaysShown(e *graph.Edge) bool {
	if s.Selection.HasEdge(e.ID) {
		return true
	}
	return s.props.Runtime != nil && s.props.Runtime.ActiveEdges[e.ID]
}

func (s *NodeEditorState) hoveredNode() graph.NodeID {
	switch s.input.hover.kind {
	case hitNode:
		return s.input.hover.node
	case hitPort:
		if s.active != nil {
			if p := s.active.Port(s.input.hover.port); p != nil {
				return p.Node
			}
		}
		return s.input.hover.node
	}
	return 0
}

func (s *NodeEditorState) edgeTouchesNode(e *graph.Edge, node graph.NodeID) bool {
	if s.active == nil || e == nil {
		return false
	}
	a, b := s.active.Port(e.From), s.active.Port(e.To)
	return a != nil && a.Node == node || b != nil && b.Node == node
}

// bundleShown reports whether a tie is painted. It follows its members: a tie
// with every wire hidden goes with them.
func (s *NodeEditorState) bundleShown(b *graph.Bundle) bool {
	if b == nil || s.active == nil {
		return false
	}
	if s.props.Behavior.LinkVisibility == NodeEditorLinkAlways {
		return true
	}
	for _, id := range b.Edges {
		if s.edgeShown(s.active.Edge(id)) {
			return true
		}
	}
	return false
}

func (s *NodeEditorState) updateCursor() {
	cur := style.CursorDefault
	switch s.input.mode {
	case modePan:
		cur = style.CursorGrabbing
	case modeLink:
		cur = style.CursorCrosshair
		if s.input.link.target != 0 && !s.input.link.valid {
			cur = style.CursorNotAllowed
		}
	case modeDrag:
		cur = style.CursorGrabbing
	case modeResize:
		cur = nodeResizeCursor(s.input.resize.handle)
	case modeAnnotationResize:
		cur = nodeResizeCursor(s.input.aresize.handle)
	case modeGroupRegion:
		cur = style.CursorCrosshair
	case modeCutting:
		cur = style.CursorCrosshair
	case modePush:
		switch s.input.push.axis {
		case pushAxisHorizontal:
			cur = style.CursorResizeEW
		case pushAxisVertical:
			cur = style.CursorResizeNS
		default:
			cur = style.CursorCrosshair
		}
	case modePressNode, modePressGroup, modePressAnnotation, modePressBundle:
		cur = style.CursorDefault
	case modeMarquee:
		cur = style.CursorCrosshair
	}
	if cur == style.CursorDefault {
		if s.input.space {
			cur = style.CursorGrab
		} else if s.input.gregion.armed && s.input.hover.kind == hitNone {
			cur = style.CursorCrosshair
		} else if handle := s.resizeHandleUnder(s.input.lastWorld); handle != nodeResizeNone {
			cur = nodeResizeCursor(handle)
		} else {
			// A read-only canvas still selects, but it must not advertise
			// moving or wiring what it refuses to change.
			readOnly := s.props.Behavior.ReadOnly
			switch s.input.hover.kind {
			case hitPort:
				if !readOnly {
					cur = style.CursorCrosshair
				}
			case hitNode, hitBundle, hitReroute:
				if !readOnly {
					cur = style.CursorMove
				}
			case hitGroup:
				if !readOnly {
					// The chevron is a control, not a grip: an arrow over it,
					// as over any button, and the move cursor on the rest of
					// the frame.
					if gr := s.active.Group(s.input.hover.group); gr != nil && s.groupChevronAt(gr, s.input.lastWorld) {
						cur = style.CursorDefault
					} else {
						cur = style.CursorMove
					}
				}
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
	for _, id := range s.nodeQuery(query) {
		gm := s.proj.geom[id]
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
		bodies = s.nodeQuery(graph.RectXY(world.X-slop, world.Y-slop, 2*slop, 2*slop))
	} else {
		bodies = s.nodeQueryAt(world)
	}
	for _, id := range bodies {
		n := g.Node(id)
		gm := s.proj.geom[id]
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
	if !s.props.Behavior.Links.DisableReroute {
		pointR := s.rerouteHitRadius() / zoom
		best = pointR
		var pointHit nodeEditorHit
		for _, id := range s.edgeQuery(graph.RectXY(world.X-pointR, world.Y-pointR, 2*pointR, 2*pointR)) {
			e := g.Edge(id)
			if e == nil || !s.edgeShown(e) {
				continue
			}
			path, routed := s.proj.paths[id]
			for i, at := range e.Points {
				// Match the handle the paint pass shows: a stored point the
				// route misses is not a target.
				if routed && !pathPasses(path, at, float64(nodeRerouteHalf)/zoom) {
					continue
				}
				if d := at.Distance(world); d <= best {
					best = d
					pointHit = nodeEditorHit{kind: hitReroute, edge: id, point: i}
				}
			}
		}
		if pointHit.kind == hitReroute {
			return pointHit
		}
	}
	if at, ok := s.anchorButtonAt(); ok {
		if at.Distance(world) <= float64(nodeAnchorHitRadius)/zoom {
			return nodeEditorHit{kind: hitAddAnchor, edge: s.input.anchorEdge}
		}
	}
	edgeR := s.edgeHitWidth() / zoom
	best = edgeR
	for _, id := range s.edgeQuery(graph.RectXY(world.X-edgeR, world.Y-edgeR, 2*edgeR, 2*edgeR)) {
		if e := g.Edge(id); e == nil || !s.edgeShown(e) {
			continue
		}
		p, ok := s.proj.paths[id]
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
	for _, gr := range g.Groups() {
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
	for _, b := range g.Bundles() {
		if b == nil || !s.bundleVisible(b) || !s.bundleShown(b) {
			continue
		}
		dir := s.proj.bundleDir[b.ID]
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
	for _, id := range s.nodeQuery(q) {
		gm := s.proj.geom[id]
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

// contextMenuAt opens the host's menu at a world point and the screen anchor to
// place it. A finger reaches it by resting on the canvas, as a mouse does with
// the right button. With no host menu, every entity opens the editor's built-in
// menu (when its labels are set), and empty canvas opens the add palette when
// the editor has one: a phone has no right button to find it with.
func (s *NodeEditorState) contextMenuAt(world, screen graph.Point) {
	if s.active == nil {
		return
	}
	s.resetAnchor()
	hit := s.hitTest(world)
	var ref graph.EntityRef
	// A right-click acts on what it hits. If the target is already part of the
	// selection, the rest of it stays so the menu can act on the whole set.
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
		if !s.Selection.HasNode(hit.node) {
			s.Selection.Clear()
			s.Selection.AddNode(hit.node)
			s.selectionChanged()
		}
	case hitEdge, hitReroute, hitAddAnchor:
		ref = graph.EdgeRef(hit.edge)
		if !s.Selection.HasEdge(hit.edge) {
			s.Selection.Clear()
			s.Selection.AddEdge(hit.edge)
			s.selectionChanged()
		}
	case hitGroup:
		ref = graph.GroupRef(hit.group)
		if !s.Selection.HasGroup(hit.group) {
			s.Selection.Clear()
			s.Selection.AddGroup(hit.group)
			s.selectionChanged()
		}
	case hitAnnotation:
		ref = graph.AnnotationRef(hit.annotation)
		if !s.Selection.HasAnnotation(hit.annotation) {
			s.Selection.Clear()
			s.Selection.AddAnnotation(hit.annotation)
			s.selectionChanged()
		}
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
	if !s.props.Behavior.ReadOnly && ref.Kind != 0 {
		if s.openContextMenu(s.contextMenuItems(ref, hit, world), screen) {
			return
		}
	}
	if ref.Kind == 0 && s.props.Behavior.AddSearch {
		if s.openAdd(world, screen) {
			return
		}
	}
	// A host that offers its own palette still gets every right-click the
	// editor did not take, as it did before the built-in menu existed.
	if cb := s.props.Events.OnCreateNodeMenu; cb != nil {
		cb(NodeEditorCreate{World: world, Screen: screen})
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
		if s.props.Behavior.DoubleClickEntersSubgraph {
			s.EnterSubgraph(s.root, node)
		}
	case hitReroute:
		if !s.props.Behavior.Links.DisableReroute {
			s.removePoint(hit.edge, hit.point)
		}
	case hitEdge:
		if !s.props.Behavior.Links.DisableReroute {
			s.insertPoint(hit.edge, s.input.pressAt)
		}
	case hitGroup:
		// SetGroupCollapsed keeps the gesture on the history and respects
		// ReadOnly, which a bare double click must not bypass. A host that
		// edits the title takes the title-bar click instead. The chevron is
		// a control: its clicks already fold or unfold the group on release,
		// so a second press there must not also rename or toggle it.
		if gr := s.active.Group(hit.group); gr != nil && s.groupChevronAt(gr, s.input.pressAt) {
			return
		}
		if gr := s.active.Group(hit.group); gr != nil {
			if s.props.Behavior.InlineTextEditing && s.groupTitleAt(gr, s.input.pressAt) && s.openGroupTitleEditor(gr.ID) {
				return
			}
			if cb := s.props.Events.OnGroupTitleDoubleClick; cb != nil && s.groupTitleAt(gr, s.input.pressAt) {
				cb(gr.ID)
			} else {
				s.SetGroupCollapsed(gr.ID, !gr.Collapsed)
			}
		}
	case hitAnnotation:
		if s.props.Behavior.InlineTextEditing && s.openAnnotationEditor(hit.annotation) {
			return
		}
		if cb := s.props.Events.OnAnnotationDoubleClick; cb != nil {
			cb(hit.annotation)
		}
	}
}

// groupChevronAt reports whether a world point lies on a group header's
// disclosure chevron. The mark occupies the header's leading square, which
// ends where the title begins; a click there folds or unfolds the group and
// the rest of the header keeps its drag and double-click gestures.
func (s *NodeEditorState) groupChevronAt(gr *graph.Group, world graph.Point) bool {
	if gr == nil {
		return false
	}
	r := groupFrame(gr)
	if r.Empty() {
		return false
	}
	h := float64(nodeGroupHeader)
	if gr.Collapsed || h > r.H {
		h = r.H
	}
	size := float64(nodeGroupHeader)
	return world.X >= r.X && world.X < r.X+size &&
		world.Y >= r.Y && world.Y < r.Y+h
}

// groupTitleAt reports whether a world point lies on a group's title bar.
func (s *NodeEditorState) groupTitleAt(gr *graph.Group, world graph.Point) bool {
	if gr == nil {
		return false
	}
	r := groupFrame(gr)
	if r.Empty() {
		return false
	}
	h := float64(nodeGroupHeader)
	if gr.Collapsed || h > r.H {
		h = r.H
	}
	return world.X >= r.X && world.X < r.Right() && world.Y >= r.Y && world.Y < r.Y+h
}

// insertPoint adds a waypoint at world. Its index follows the route's travel
// so a point added in the middle of existing ones keeps that order.
func (s *NodeEditorState) insertPoint(id graph.EdgeID, world graph.Point) bool {
	g := s.active
	if g == nil || g.Edge(id) == nil || s.props.Behavior.ReadOnly {
		return false
	}
	e := g.Edge(id)
	after := append([]graph.Point(nil), e.Points...)
	idx := s.pointIndex(e, world)
	after = append(after, graph.Point{})
	copy(after[idx+1:], after[idx:])
	after[idx] = world
	return s.setEdgePoints(id, after, "Add link point")
}

func (s *NodeEditorState) removePoint(id graph.EdgeID, idx int) bool {
	g := s.active
	if g == nil || g.Edge(id) == nil || s.props.Behavior.ReadOnly {
		return false
	}
	points := g.Edge(id).Points
	if idx < 0 || idx >= len(points) {
		return false
	}
	after := make([]graph.Point, 0, len(points)-1)
	after = append(after, points[:idx]...)
	after = append(after, points[idx+1:]...)
	return s.setEdgePoints(id, after, "Remove link point")
}

// pointIndex orders a new waypoint among the existing ones by its projection
// onto the port-to-port travel.
func (s *NodeEditorState) pointIndex(e *graph.Edge, world graph.Point) int {
	from, to, _, _, ok := s.edgeEnds(e)
	if !ok {
		return len(e.Points)
	}
	d := to.Sub(from)
	sq := d.Dot(d)
	if sq < 1 {
		return len(e.Points)
	}
	at := world.Sub(from).Dot(d) / sq
	idx := 0
	for _, p := range e.Points {
		if p.Sub(from).Dot(d)/sq <= at {
			idx++
		}
	}
	return idx
}

// setEdgePoints writes a route through the history and selects its edge.
func (s *NodeEditorState) setEdgePoints(id graph.EdgeID, points []graph.Point, name string) bool {
	g := s.active
	if g == nil || g.Edge(id) == nil || s.props.Behavior.ReadOnly {
		return false
	}
	cmd := graph.NewSetEdgePoints(g, id, points, "", name)
	if cmd == nil {
		return false
	}
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.updateEdgePath(g.Edge(id))
	s.proj.rev = g.Revision()
	s.Selection.Clear()
	s.Selection.AddEdge(id)
	s.selectionChanged()
	s.pendingChange(NodeEditorChangeReroute, name, nil, []graph.EdgeID{id})
	s.invalidate()
	return true
}

// snapDrag adjusts a drag delta to the grid or to another node's edges. It
// returns the guides to paint while the drag continues.
func (s *NodeEditorState) snapDrag(delta graph.Point, base graph.Rect, moving []graph.NodeID) (graph.Point, []nodeEditorGuide) {
	if base.Empty() || s.active == nil {
		return delta, nil
	}
	target := base.Translate(delta)
	if s.props.Behavior.SnapToGrid {
		step := s.gridSize()
		if step > 0 {
			snappedX := math.Round(target.X/step) * step
			snappedY := math.Round(target.Y/step) * step
			delta.X += snappedX - target.X
			delta.Y += snappedY - target.Y
		}
		return delta, nil
	}
	if s.props.Behavior.DisableSnapAlign {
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
	for _, id := range s.nodeQuery(query) {
		if skip[id] {
			continue
		}
		gm := s.proj.geom[id]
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
	s.input.gestureSeq++
	return prefix + "-" + itoa64(id) + "-" + itoa64(s.input.gestureSeq)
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
