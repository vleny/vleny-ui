package vlenyui

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// Group editing lives here: the compact frame of a collapsed group, the
// screen-space handles on an expanded one, and the membership a node drag
// commits on release. Groups never change edges or ports; they only group
// nodes by membership and give them a frame to move together.

// groupFrame is the rect a group occupies on screen. A collapsed group draws
// and hits only its title bar; Rect keeps the expanded footprint, so expanding
// restores the members' frame and the frame's position after a move.
func groupFrame(gr *graph.Group) graph.Rect {
	if gr == nil || gr.Rect.Empty() {
		return graph.Rect{}
	}
	if !gr.Collapsed {
		return gr.Rect
	}
	return graph.Rect{
		X: gr.Rect.X,
		Y: gr.Rect.Y,
		W: gr.Rect.W,
		H: minF(float64(nodeGroupHeader), gr.Rect.H),
	}
}

// groupRectFor frames member nodes with the title bar and the group padding.
// It returns an empty rect when no listed node exists.
func (s *NodeEditorState) groupRectFor(g *graph.Graph, ids []graph.NodeID) graph.Rect {
	var bounds graph.Rect
	if g == nil {
		return bounds
	}
	for _, id := range ids {
		if n := g.Node(id); n != nil {
			bounds = bounds.Union(g.NodeBounds(n, s.props.Registry))
		}
	}
	if bounds.Empty() {
		return bounds
	}
	bounds = bounds.Inflate(float64(nodeGroupPad))
	bounds.Y -= float64(nodeGroupHeader)
	bounds.H += float64(nodeGroupHeader)
	return bounds
}

// growGroupFrames returns the frame changes that keep the groups around the
// gesture's nodes. final maps each moved node to its group after the gesture.
// A frame only grows to the members' fitted bounds, so hand-placed padding
// survives; tightening stays an explicit FitGroup. Collapsed and empty groups
// are left alone.
func (s *NodeEditorState) growGroupFrames(g *graph.Graph, final map[graph.NodeID]graph.GroupID) (before, after map[graph.GroupID]graph.GroupState) {
	if g == nil || len(final) == 0 {
		return nil, nil
	}
	touched := make(map[graph.GroupID]bool, len(final))
	for _, id := range final {
		if id != 0 {
			touched[id] = true
		}
	}
	if len(touched) == 0 {
		return nil, nil
	}
	before = make(map[graph.GroupID]graph.GroupState, len(touched))
	after = make(map[graph.GroupID]graph.GroupState, len(touched))
	for id := range touched {
		gr := g.Group(id)
		if gr == nil || gr.Collapsed {
			continue
		}
		members := g.Members(id)
		inGroup := make(map[graph.NodeID]bool, len(members))
		ids := make([]graph.NodeID, 0, len(members)+len(final))
		for _, child := range members {
			inGroup[child] = true
			if want, moved := final[child]; moved && want != id {
				continue
			}
			ids = append(ids, child)
		}
		for child, want := range final {
			if want == id && !inGroup[child] {
				ids = append(ids, child)
			}
		}
		rect := s.groupRectFor(g, ids)
		if rect.Empty() {
			continue
		}
		grown := gr.Rect.Union(rect)
		if grown == gr.Rect {
			continue
		}
		state := graph.StateOfGroup(gr)
		before[id] = state
		state.Rect = grown
		after[id] = state
	}
	if len(after) == 0 {
		return nil, nil
	}
	return before, after
}

// nodeEditorGroupActionKey identifies the header action overlay. The frame
// rect makes a group drag or resize move the button with the header.
type nodeEditorGroupActionKey struct {
	group graph.GroupID
	rect  graph.Rect
	view  graph.Viewport
	size  graph.Size
}

func (s *NodeEditorState) groupActionKey() nodeEditorGroupActionKey {
	k := nodeEditorGroupActionKey{view: s.View, size: s.size}
	id := s.groupActionTarget()
	if id == 0 || s.active == nil {
		return k
	}
	if gr := s.active.Group(id); gr != nil {
		k.group, k.rect = id, groupFrame(gr)
	}
	return k
}

// groupActionTarget picks the expanded group whose header shows the tighten
// button: the hovered one, else the only selected one. Touch and non-idle
// gestures keep it hidden so it never competes with a drag or a resize handle.
func (s *NodeEditorState) groupActionTarget() graph.GroupID {
	if s == nil || s.active == nil || s.props.Behavior.ReadOnly || s.props.Labels.FitGroup == "" ||
		s.touchSized() || s.input.mode != modeIdle {
		return 0
	}
	pick := func(id graph.GroupID) graph.GroupID {
		gr := s.active.Group(id)
		if gr == nil || gr.Collapsed || len(s.active.Members(id)) == 0 {
			return 0
		}
		return id
	}
	if s.input.hover.kind == hitGroup {
		if id := pick(s.input.hover.group); id != 0 {
			return id
		}
	}
	if ids := s.Selection.GroupIDs(); len(ids) == 1 {
		return pick(ids[0])
	}
	return 0
}

// groupActionRect places the header button in canvas screen coordinates. It
// reports false when the header is too small on screen to hold it.
func (s *NodeEditorState) groupActionRect(gr *graph.Group) (ui.Rect, bool) {
	if gr == nil {
		return ui.Rect{}, false
	}
	view := s.View.Normalized()
	zoom := view.Zoom
	frame := groupFrame(gr)
	headerH := minF(float64(nodeGroupHeader), frame.H)
	if frame.Empty() || headerH <= 0 || float64(headerH)*zoom < float64(nodeGroupActionMinHeader) {
		return ui.Rect{}, false
	}
	size := float32(nodeGroupActionSize)
	if frame.W*zoom < float64(size+2*nodeGroupActionInset) {
		return ui.Rect{}, false
	}
	center := view.WorldToScreen(graph.Point{X: frame.Right(), Y: frame.Y + headerH/2})
	return ui.Rect{
		X: float32(center.X) - size - nodeGroupActionInset,
		Y: float32(center.Y) - size/2,
		W: size, H: size,
	}, true
}

// groupActionShown reports whether the frame reserves room for the header
// button. The draw pass uses it to keep the title clear of the real control.
func (s *NodeEditorState) groupActionShown(gr *graph.Group) bool {
	if gr == nil || s.groupActionTarget() != gr.ID {
		return false
	}
	_, ok := s.groupActionRect(gr)
	return ok
}

// buildGroupAction places the header's tighten button as a real control over
// the canvas. The canvas stays its ancestor, so hovering the button keeps the
// header hovered and the button does not flicker away under the pointer.
func (s *NodeEditorState) buildGroupAction(k nodeEditorGroupActionKey) {
	if k.group == 0 || s.active == nil || s.props.Behavior.ReadOnly || s.props.Labels.FitGroup == "" ||
		s.groupActionTarget() != k.group {
		return
	}
	gr := s.active.Group(k.group)
	if gr == nil {
		return
	}
	r, ok := s.groupActionRect(gr)
	if !ok {
		return
	}
	btn := StyleActionIcon(ui.ButtonBase(), Icon("minimize"), ActionIconProps{
		BlockSize: nodeGroupActionSize,
		GlyphSize: nodeGroupActionGlyph,
		Title:     s.props.Labels.FitGroup,
	}).Style(style.Position(style.Absolute), style.Left(r.X), style.Top(r.Y))
	btn.OnClick(func() {
		if s.FitGroup(k.group) {
			// The frame moved; recompute the header under the pointer so the
			// button follows its new edge or disappears.
			s.updateHover(s.input.lastWorld)
		}
		if s.area.Valid() {
			s.area.Focus()
		}
	})
}

// groupAt returns the smallest expanded group under a world point, so
// overlapping frames resolve to the tightest one. Collapsed groups are not
// drop targets.
func (s *NodeEditorState) groupAt(p graph.Point) graph.GroupID {
	if s == nil || s.active == nil {
		return 0
	}
	var best graph.GroupID
	var bestArea float64
	for id, gr := range s.active.Groups() {
		if gr == nil || gr.Collapsed || gr.Rect.Empty() || !gr.Rect.Contains(p) {
			continue
		}
		area := gr.Rect.W * gr.Rect.H
		if best == 0 || area < bestArea || area == bestArea && id > best {
			best, bestArea = id, area
		}
	}
	return best
}

// groupHoldsNode reports whether a node's centre sits inside the group, used
// to decide that a drag really left the frame.
func (s *NodeEditorState) groupHoldsNode(gr *graph.Group, id graph.NodeID) bool {
	if gr == nil {
		return false
	}
	if gm := s.proj.geom[id]; gm != nil {
		return gr.Rect.Contains(gm.rect.Center())
	}
	return false
}

// updateDropGroup records the group a node drag currently targets. The target
// comes from the pointer, so the highlight appears as soon as the drag enters
// the frame, not only when the node's body does.
func (s *NodeEditorState) updateDropGroup() {
	s.input.drag.drop = s.groupAt(s.input.lastWorld)
}

// dropChangesMembership reports whether releasing now would move at least one
// dragged node into the highlighted group.
func (s *NodeEditorState) dropChangesMembership() bool {
	if s.input.drag.drop == 0 || s.active == nil {
		return false
	}
	for _, id := range s.input.drag.nodes {
		if n := s.active.Node(id); n != nil && n.Group != s.input.drag.drop {
			return true
		}
	}
	return false
}

// dropMembership returns the drag's membership changes. A pointer inside a
// group puts every dragged node in it; a pointer outside only takes a node out
// when its centre actually left its own frame. The caller folds the maps into
// the move command so the drag remains one history step.
func (s *NodeEditorState) dropMembership() (before, after map[graph.NodeID]graph.GroupID) {
	g := s.active
	if g == nil || len(s.input.drag.nodes) == 0 {
		return nil, nil
	}
	before = make(map[graph.NodeID]graph.GroupID)
	after = make(map[graph.NodeID]graph.GroupID)
	for _, id := range s.input.drag.nodes {
		n := g.Node(id)
		if n == nil {
			continue
		}
		want := n.Group
		if s.input.drag.drop != 0 {
			want = s.input.drag.drop
		} else if n.Group != 0 {
			gr := g.Group(n.Group)
			if gr == nil || !s.groupHoldsNode(gr, id) {
				want = 0
			}
		}
		if want != n.Group {
			before[id], after[id] = n.Group, want
		}
	}
	if len(after) == 0 {
		return nil, nil
	}
	return before, after
}

// nodeEditorGroupRegion is the one-shot tool that draws a new group's frame on
// empty canvas. A host arms it before the drag; a press on an entity disarms
// it so the entity keeps the gesture.
type nodeEditorGroupRegion struct {
	armed bool
	start graph.Point
	local graph.Point
	rect  graph.Rect
}

// BeginGroupRegion arms the next empty-canvas drag to draw a new group frame.
// The tool is one-shot: releasing creates the group and disarms it; Escape or a
// press on an entity cancels it. It returns false in ReadOnly or with no graph.
func (s *NodeEditorState) BeginGroupRegion() bool {
	if s == nil || s.props.Behavior.ReadOnly {
		return false
	}
	g := s.active
	if g == nil {
		g = s.ActiveGraph(s.root)
	}
	if g == nil {
		return false
	}
	s.input.gregion = nodeEditorGroupRegion{armed: true}
	s.invalidate()
	return true
}

// GroupRegionArmed reports whether the next empty drag would create a group.
func (s *NodeEditorState) GroupRegionArmed() bool {
	return s != nil && s.input.gregion.armed
}

// CancelGroupRegion disarms the region tool without creating anything.
func (s *NodeEditorState) CancelGroupRegion() {
	if s == nil || !s.input.gregion.armed {
		return
	}
	s.cancelGroupRegion()
}

func (s *NodeEditorState) cancelGroupRegion() {
	s.input.gregion = nodeEditorGroupRegion{}
	s.updateCursor()
	s.invalidate()
}

// finishGroupRegion creates the group for the dragged rect. A drag shorter
// than the press threshold is a click and creates nothing.
func (s *NodeEditorState) finishGroupRegion() {
	r := s.input.gregion.rect
	zoom := s.View.Normalized().Zoom
	least := float64(s.dragThreshold())
	if r.W*zoom < least || r.H*zoom < least {
		return
	}
	s.CreateGroup(r, "")
}

// nodeEditorGroupResize is one drag on an expanded group's frame handle.
type nodeEditorGroupResize struct {
	active     bool
	handle     nodeEditorResizeHandle
	group      graph.GroupID
	start      graph.Point
	localStart graph.Point
	before     graph.GroupState
	gesture    string
	applied    bool
}

// canResizeGroup reports whether a group may show and use frame handles.
func (s *NodeEditorState) canResizeGroup(id graph.GroupID) bool {
	if s.props.Behavior.DisableResizable || s.props.Behavior.ReadOnly || s.active == nil {
		return false
	}
	gr := s.active.Group(id)
	return gr != nil && !gr.Collapsed && !gr.Rect.Empty()
}

// groupResizeHandleNear returns the frame handle of one group under a world
// point and its distance, or none. The radius is screen-constant; a frame too
// small on screen offers no separate handles.
func (s *NodeEditorState) groupResizeHandleNear(id graph.GroupID, world graph.Point) (nodeEditorResizeHandle, float64) {
	if !s.canResizeGroup(id) {
		return nodeResizeNone, 0
	}
	r := groupFrame(s.active.Group(id))
	zoom := s.View.Normalized().Zoom
	side := float64(s.resizeHandleSize())
	if r.W*zoom < side*2 || r.H*zoom < side*2 {
		return nodeResizeNone, 0
	}
	best := float64(s.resizeHandleRadius()) / zoom
	hit := nodeResizeNone
	for _, p := range nodeResizeHandlePoints(r) {
		if d := p.at.Distance(world); d <= best {
			best = d
			hit = p.handle
		}
	}
	return hit, best
}

// groupResizeHandleUnder finds which group's frame handle a press grabs. It
// runs after node handles, so a node's rim keeps priority over a group frame
// the node sits on.
func (s *NodeEditorState) groupResizeHandleUnder(world graph.Point) (graph.GroupID, nodeEditorResizeHandle) {
	id := s.resizeHandleGroup()
	if id == 0 {
		return 0, nodeResizeNone
	}
	hit, _ := s.groupResizeHandleNear(id, world)
	return id, hit
}

// prepareGroupResize captures the gesture's start so every move derives from
// it and dragging back to the start restores the frame.
func (s *NodeEditorState) prepareGroupResize(id graph.GroupID, handle nodeEditorResizeHandle) bool {
	g := s.active
	if g == nil || handle == nodeResizeNone || !s.canResizeGroup(id) {
		return false
	}
	gr := g.Group(id)
	if gr == nil {
		return false
	}
	s.input.gresize = nodeEditorGroupResize{
		active:     true,
		handle:     handle,
		group:      id,
		start:      s.input.lastWorld,
		localStart: s.input.lastLocal,
		before:     graph.StateOfGroup(gr),
		gesture:    s.nextGesture("group-resize", uint64(id)),
	}
	return true
}

// minGroupSize floors a group frame at its members' fitted frame: their outer
// bounds plus the title bar and padding. A resize therefore never crowds the
// header or hides a member. An empty group keeps the editor's default minimum.
func (s *NodeEditorState) minGroupSize(id graph.GroupID) graph.Size {
	w := float64(nodeGroupMinWidth)
	h := float64(nodeGroupMinHeight)
	if s.active != nil {
		if rect := s.groupRectFor(s.active, s.active.Members(id)); !rect.Empty() {
			w = math.Max(w, rect.W)
			h = math.Max(h, rect.H)
		}
	}
	return graph.Size{W: w, H: h}
}

// applyGroupResize turns the pointer's world position into a new frame. The
// command keeps one gesture, so the whole drag undoes in a single step.
func (s *NodeEditorState) applyGroupResize(world graph.Point) {
	g := s.active
	rz := &s.input.gresize
	if g == nil || !rz.active {
		return
	}
	if s.input.lastLocal.Distance(rz.localStart) < s.dragThreshold() {
		return
	}
	b := rz.before.Rect
	dx := world.X - rz.start.X
	dy := world.Y - rz.start.Y
	left, right, top, bottom := b.X, b.Right(), b.Y, b.Bottom()
	step := 0.0
	if s.props.Behavior.SnapToGrid {
		step = s.gridSize()
	}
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
	minSize := s.minGroupSize(rz.group)
	if right-left < minSize.W {
		if rz.handle.west() {
			left = right - minSize.W
		} else {
			right = left + minSize.W
		}
	}
	if bottom-top < minSize.H {
		if rz.handle.north() {
			top = bottom - minSize.H
		} else {
			bottom = top + minSize.H
		}
	}
	after := rz.before
	after.Rect = graph.Rect{X: left, Y: top, W: right - left, H: bottom - top}
	cmd := graph.NewSetGroupStates(
		map[graph.GroupID]graph.GroupState{rz.group: rz.before},
		map[graph.GroupID]graph.GroupState{rz.group: after},
		rz.gesture, "Resize group",
	)
	if err := s.History.Do(g, cmd); err != nil {
		return
	}
	rz.applied = true
	// Only the frame moved: ports and wires still project the same. Keeping
	// the revision current stops a big graph rebuilding on every drag frame.
	s.proj.rev = g.Revision()
	s.invalidate()
}

func (s *NodeEditorState) commitGroupResize() {
	if !s.input.gresize.active || !s.input.gresize.applied {
		return
	}
	s.pendingChange(NodeEditorChangeGroup, "Resize group", nil, nil, graph.GroupRef(s.input.gresize.group))
	s.invalidate()
}

// resizeHandleGroup picks whose frame handles to draw: the group being
// resized, the hovered group, or a lone selected one.
func (s *NodeEditorState) resizeHandleGroup() graph.GroupID {
	if s.props.Behavior.DisableResizable || s.props.Behavior.ReadOnly || s.active == nil {
		return 0
	}
	if s.input.mode == modeGroupResize && s.input.gresize.active {
		return s.input.gresize.group
	}
	// A group's header is its drag target; hovering it must not also sprout
	// frame handles that vanish as the pointer moves to a corner. One
	// selected frame at a time is the resize affordance.
	if ids := s.Selection.GroupIDs(); len(ids) == 1 {
		return ids[0]
	}
	return 0
}

// drawGroupResizeHandles paints frame handles in screen space, matching node
// handles. The one under the pointer fills with the accent.
func (s *NodeEditorState) drawGroupResizeHandles(p *ui.Painter, ox, oy float32) {
	id := s.resizeHandleGroup()
	if id == 0 || s.tk == nil || !s.canResizeGroup(id) {
		return
	}
	r := groupFrame(s.active.Group(id))
	side := s.resizeHandleSize()
	zoom := s.View.Normalized().Zoom
	if r.W*zoom < float64(side)*2 || r.H*zoom < float64(side)*2 {
		return
	}
	half := side / 2
	radius := float32(2)
	active := nodeResizeNone
	if s.input.mode == modeGroupResize && s.input.gresize.active {
		active = s.input.gresize.handle
	} else if s.Selection.HasGroup(id) {
		active, _ = s.groupResizeHandleNear(id, s.input.lastWorld)
	}
	for _, hp := range nodeResizeHandlePoints(r) {
		sp := s.worldToScreen(hp.at, ox, oy)
		box := ui.Rect{X: float32(sp.X) - half, Y: float32(sp.Y) - half, W: side, H: side}
		fill := s.tk.SurfaceRaised
		border := s.tk.AccentBorder
		if hp.handle == active {
			fill = s.tk.Accent
			border = s.tk.Accent
		}
		p.Fill(box, fill, radius)
		p.Border(box, border, 1, radius)
	}
}

// GroupSelection puts the selected nodes in a new group and selects it. The
// group only frames them; ports and edges stay where they are.
func (s *NodeEditorState) GroupSelection() bool {
	if s == nil {
		return false
	}
	return s.groupSelection()
}

// UngroupSelection removes the selected groups and keeps every node and edge.
func (s *NodeEditorState) UngroupSelection() bool {
	if s == nil {
		return false
	}
	return s.ungroupSelection()
}

// CreateGroup adds an empty group at a world rect through the history. A host
// that draws its own region calls this; nodes join it by dragging.
func (s *NodeEditorState) CreateGroup(rect graph.Rect, title string) bool {
	if s == nil || s.props.Behavior.ReadOnly || rect.Empty() {
		return false
	}
	g := s.active
	if g == nil {
		g = s.ActiveGraph(s.root)
	}
	if g == nil {
		return false
	}
	cmd := graph.NewEmptyGroupCommand(g, rect, title)
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.Selection.Clear()
	if cmd.Group != nil {
		s.Selection.AddGroup(cmd.Group.ID)
	}
	s.selectionChanged()
	s.fullGeometry()
	s.proj.diagRev = 0
	s.pendingChange(NodeEditorChangeGroup, cmd.Label(), nil, nil, graph.GroupRef(cmd.Group.ID))
	s.invalidate()
	return true
}

// FitGroup resizes a group to its members plus the title bar and padding. A
// group with no members is left alone.
func (s *NodeEditorState) FitGroup(id graph.GroupID) bool {
	if s == nil || s.props.Behavior.ReadOnly {
		return false
	}
	g := s.active
	if g == nil {
		g = s.ActiveGraph(s.root)
	}
	if g == nil {
		return false
	}
	gr := g.Group(id)
	if gr == nil {
		return false
	}
	rect := s.groupRectFor(g, g.Members(id))
	if rect.Empty() || rect == gr.Rect {
		return false
	}
	after := graph.StateOfGroup(gr)
	after.Rect = rect
	cmd := graph.NewSetGroupStates(
		map[graph.GroupID]graph.GroupState{id: graph.StateOfGroup(gr)},
		map[graph.GroupID]graph.GroupState{id: after},
		"", "Fit group",
	)
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.pendingChange(NodeEditorChangeGroup, cmd.Label(), nil, nil, graph.GroupRef(id))
	s.invalidate()
	return true
}

// SetGroupTitle renames a group through the history.
func (s *NodeEditorState) SetGroupTitle(id graph.GroupID, title string) bool {
	return s.setGroupState(id, "Rename group", func(st *graph.GroupState) { st.Title = title })
}

// SetGroupColor sets a group's palette key through the history. GroupColors on
// the props maps the key to a color; an unmapped key draws default chrome.
func (s *NodeEditorState) SetGroupColor(id graph.GroupID, color string) bool {
	return s.setGroupState(id, "Group color", func(st *graph.GroupState) { st.Color = color })
}

// SetGroupCollapsed folds or unfolds a group through the history. Folding
// hides its members and the wires that touch them; the graph keeps both.
func (s *NodeEditorState) SetGroupCollapsed(id graph.GroupID, collapsed bool) bool {
	if s == nil || s.props.Behavior.ReadOnly {
		return false
	}
	g := s.active
	if g == nil {
		g = s.ActiveGraph(s.root)
	}
	if g == nil {
		return false
	}
	gr := g.Group(id)
	if gr == nil || gr.Collapsed == collapsed {
		return false
	}
	cmd := graph.NewSetGroupCollapsed(g, id, collapsed)
	if cmd == nil {
		return false
	}
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.fullGeometry()
	s.proj.diagRev = 0
	s.pendingChange(NodeEditorChangeGroup, cmd.Label(), nil, nil, graph.GroupRef(id))
	s.invalidate()
	return true
}

func (s *NodeEditorState) setGroupState(id graph.GroupID, label string, edit func(*graph.GroupState)) bool {
	if s == nil || s.props.Behavior.ReadOnly {
		return false
	}
	g := s.active
	if g == nil {
		g = s.ActiveGraph(s.root)
	}
	if g == nil {
		return false
	}
	gr := g.Group(id)
	if gr == nil {
		return false
	}
	before := graph.StateOfGroup(gr)
	after := before
	edit(&after)
	if after == before {
		return false
	}
	cmd := graph.NewSetGroupStates(
		map[graph.GroupID]graph.GroupState{id: before},
		map[graph.GroupID]graph.GroupState{id: after},
		"", label,
	)
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.pendingChange(NodeEditorChangeGroup, cmd.Label(), nil, nil)
	s.invalidate()
	return true
}
