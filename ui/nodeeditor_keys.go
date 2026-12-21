package vlenyui

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

func hasMod(mods, want ui.Modifiers) bool { return mods&want == want }

func (s *NodeEditorState) keyDown(ev ui.KeyEvent) bool {
	// The palette owns the keyboard while it is open, even if a press or a
	// focus change moved focus back to the canvas.
	if s.overlay.addOpen.Peek() {
		if ev.Key == ui.KeyEscape {
			s.closeAdd(true)
			return true
		}
		return false
	}
	mods := ev.Mods
	cmd := hasMod(mods, ui.Cmd)
	shift := hasMod(mods, ui.Shift)
	alt := hasMod(mods, ui.Alt)
	if ev.Key == ui.KeySpace && mods == 0 {
		s.input.space = true
		s.updateCursor()
		return true
	}
	if ev.Key == ui.KeyEscape {
		if s.input.mode != modeIdle {
			s.cancelGesture()
		} else if s.input.gregion.armed {
			s.cancelGroupRegion()
		} else if !s.Selection.Empty() {
			s.Selection.Clear()
			s.selectionChanged()
		}
		return true
	}
	if cmd {
		switch ev.Key {
		case ui.KeyZ:
			if shift {
				s.Redo()
			} else {
				s.Undo()
			}
			return true
		case ui.KeyY:
			s.Redo()
			return true
		case ui.KeyA:
			s.SelectAll(s.active)
			return true
		case ui.KeyC:
			return s.copySelection()
		case ui.KeyX:
			if s.copySelection() {
				return s.deleteSelection()
			}
			return false
		case ui.KeyV:
			return s.paste()
		case ui.KeyS:
			if cb := s.props.Events.OnSave; cb != nil {
				cb()
			}
			return true
		case ui.KeyG:
			if alt {
				if shift {
					return s.ExpandSelection()
				}
				return s.CollapseSelection(s.props.Labels.Subgraph)
			}
			if shift {
				return s.ungroupSelection()
			}
			return s.groupSelection()
		case ui.KeyB:
			if shift {
				return s.UnbundleSelection()
			}
			return s.BundleSelection("")
		case ui.Key0:
			s.ZoomTo(1)
			return true
		case ui.KeyEqual:
			s.zoomAtCenter(float64(nodeZoomStep))
			return true
		case ui.KeyMinus:
			s.zoomAtCenter(1 / float64(nodeZoomStep))
			return true
		}
		return false
	}
	switch ev.Key {
	case ui.KeyDelete, ui.KeyBackspace:
		return s.deleteSelection()
	case ui.KeyHome:
		s.Fit(s.active, s.props.Registry)
		return true
	case ui.KeyEnd:
		s.FitSelection(s.props.Registry)
		return true
	case ui.KeyF:
		if shift {
			s.FitSelection(s.props.Registry)
		} else {
			s.Fit(s.active, s.props.Registry)
		}
		return true
	case ui.KeyEnter:
		for _, id := range s.Selection.NodeIDs() {
			if n := s.active.Node(id); n != nil && n.Subgraph != 0 {
				if s.EnterSubgraph(s.root, id) {
					return true
				}
			}
		}
		return false
	case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown:
		return s.nudge(ev.Key, shift)
	}
	return false
}

func (s *NodeEditorState) keyUp(ev ui.KeyEvent) bool {
	if ev.Key == ui.KeySpace {
		s.input.space = false
		s.updateCursor()
		return true
	}
	return false
}

func (s *NodeEditorState) command(name string) bool {
	if s.overlay.addOpen.Peek() {
		return false
	}
	switch name {
	case "undo":
		s.Undo()
		return true
	case "redo":
		s.Redo()
		return true
	case "selectAll":
		s.SelectAll(s.active)
		return true
	case "copy":
		return s.copySelection()
	case "cut":
		if s.copySelection() {
			return s.deleteSelection()
		}
		return true
	case "paste", "pasteAndMatchStyle":
		return s.paste()
	case "delete":
		return s.deleteSelection()
	}
	return false
}

func (s *NodeEditorState) scroll(ev ui.ScrollEvent) bool {
	return s.scrollAt(s.localAt(ev.X, ev.Y), ev.Mods, ev.DX, ev.DY, ev.Precise)
}

// scrollAt pans the view or zooms around a local point, as a wheel over the
// canvas or a widget forwarding it would. precise marks a touchpad's move:
// it keeps panning even with ZoomOnWheel, so two fingers still scroll the
// canvas, while a mouse notch zooms.
func (s *NodeEditorState) scrollAt(local graph.Point, mods ui.Modifiers, dx, dy float32, precise bool) bool {
	if s.active == nil {
		return false
	}
	if hasMod(mods, ui.Ctrl) || hasMod(mods, ui.Cmd) || hasMod(mods, ui.Alt) {
		if dy == 0 {
			return false
		}
		s.zoomByScroll(local, dy)
		return true
	}
	if s.props.Behavior.ZoomOnWheel && !precise && !hasMod(mods, ui.Shift) && dx == 0 && dy != 0 {
		s.zoomByScroll(local, dy)
		return true
	}
	s.View = s.View.PanBy(graph.Point{X: -float64(dx), Y: -float64(dy)})
	s.notifyView()
	return true
}

// zoomByScroll applies a wheel's vertical travel as a zoom around local.
func (s *NodeEditorState) zoomByScroll(local graph.Point, dy float32) {
	factor := math.Pow(float64(nodeZoomStep), -float64(dy)/120)
	s.View = s.View.ZoomAt(local, factor, s.minZoom(), s.maxZoom())
	s.notifyView()
}

func (s *NodeEditorState) zoom(ev ui.Pinch) {
	s.zoomAtPoint(s.localAt(ev.X, ev.Y), float64(ev.Scale))
}

// zoomAtPoint scales the view around a local point.
func (s *NodeEditorState) zoomAtPoint(local graph.Point, factor float64) {
	if s.active == nil {
		return
	}
	if factor <= 0 || math.IsNaN(factor) || math.IsInf(factor, 0) {
		return
	}
	s.View = s.View.ZoomAt(local, factor, s.minZoom(), s.maxZoom())
	s.notifyView()
}

func (s *NodeEditorState) zoomAtCenter(factor float64) {
	size := s.size
	if size.W <= 0 || size.H <= 0 {
		size = graph.Sz(800, 600)
	}
	anchor := graph.Point{X: size.W / 2, Y: size.H / 2}
	s.View = s.View.ZoomAt(anchor, factor, s.minZoom(), s.maxZoom())
	s.notifyView()
}

func (s *NodeEditorState) nudge(key ui.Key, shift bool) bool {
	g := s.active
	if g == nil || s.props.Behavior.ReadOnly {
		return false
	}
	step := 1.0
	if s.props.Behavior.SnapToGrid {
		step = s.gridSize()
	}
	if shift {
		step *= 10
	}
	var d graph.Point
	switch key {
	case ui.KeyLeft:
		d.X = -step
	case ui.KeyRight:
		d.X = step
	case ui.KeyUp:
		d.Y = -step
	case ui.KeyDown:
		d.Y = step
	}
	nodes := s.Selection.NodeIDs()
	if len(nodes) > 0 {
		before := make(map[graph.NodeID]graph.Point, len(nodes))
		after := make(map[graph.NodeID]graph.Point, len(nodes))
		for _, id := range nodes {
			if n := g.Node(id); n != nil {
				before[id] = n.Position
				after[id] = n.Position.Add(d)
			}
		}
		if len(after) == 0 {
			return false
		}
		if err := s.History.Do(g, graph.NewMoveNodes(before, after, s.nextGesture("nudge", uint64(nodes[0])))); err != nil {
			return false
		}
		s.updateGeometryFor(nodes)
		s.invalidate()
		s.pendingChange(NodeEditorChangeMove, "Nudge", nodes, nil)
		return true
	}
	groups := s.Selection.GroupIDs()
	if len(groups) > 0 {
		var cmds []graph.Command
		var members []graph.NodeID
		for _, id := range groups {
			gr := g.Group(id)
			if gr == nil {
				continue
			}
			cmd := graph.NewMoveGroup(g, id, gr.Rect.Translate(d), s.nextGesture("nudge-group", uint64(id)))
			if cmd != nil {
				cmds = append(cmds, cmd)
				members = append(members, g.Members(id)...)
			}
		}
		if len(cmds) == 0 {
			return false
		}
		var cmd graph.Command = cmds[0]
		if len(cmds) > 1 {
			cmd = &graph.CompositeCommand{Name: "Nudge group", Commands: cmds}
		}
		if err := s.History.Do(g, cmd); err != nil {
			return false
		}
		s.updateGeometryFor(members)
		s.invalidate()
		s.pendingChange(NodeEditorChangeGroup, "Nudge group", nil, nil, groupRefs(groups)...)
		return true
	}
	anns := s.Selection.AnnotationIDs()
	if len(anns) > 0 {
		cmd := graph.NewMoveAnnotations(g, anns, d, s.nextGesture("nudge-note", uint64(anns[0])))
		if cmd == nil || len(cmd.Before) == 0 {
			return false
		}
		if err := s.History.Do(g, cmd); err != nil {
			return false
		}
		s.proj.rev = g.Revision()
		s.invalidate()
		s.pendingChange(NodeEditorChangeMove, "Nudge note", nil, nil, annotationRefs(anns)...)
		return true
	}
	return false
}

func (s *NodeEditorState) copySelection() bool {
	g := s.active
	if g == nil || s.Selection.Empty() {
		return false
	}
	cb := graph.CopySelection(g, &s.Selection)
	if cb.Empty() {
		return false
	}
	s.Clipboard = cb
	if s.ctx != nil {
		if raw, err := graph.EncodeClipboard(cb); err == nil {
			s.ctx.WriteClipboard(string(raw))
		}
	}
	s.pendingChange(NodeEditorChangeClipboard, "Copy", nil, nil)
	return true
}

func (s *NodeEditorState) paste() bool {
	g := s.active
	if g == nil || s.props.Behavior.ReadOnly {
		return false
	}
	cb := s.Clipboard
	if s.ctx != nil {
		if text := s.ctx.Clipboard().Text(); text != "" {
			if parsed, err := graph.DecodeClipboard([]byte(text)); err == nil {
				cb = parsed
			}
		}
	}
	if cb == nil || cb.Empty() {
		return false
	}
	size := s.size
	if size.W <= 0 || size.H <= 0 {
		size = graph.Sz(800, 600)
	}
	target := graph.Point{X: size.W / 2, Y: size.H / 2}
	if s.input.pointerSeen && s.input.lastLocal.X >= 0 && s.input.lastLocal.Y >= 0 && s.input.lastLocal.X < size.W && s.input.lastLocal.Y < size.H {
		target = s.input.lastWorld
	} else {
		target = s.View.ScreenToWorld(target)
	}
	bounds := cb.Bounds(s.props.Registry)
	offset := target
	if !bounds.Empty() {
		offset = target.Sub(graph.Point{X: bounds.X, Y: bounds.Y})
	}
	before := g.Clone()
	res, err := g.Paste(cb, offset)
	if err != nil || res == nil {
		return false
	}
	after := g.Clone()
	cmd := &graph.SnapshotCommand{Name: "Paste", Before: before, After: after}
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.Selection.Clear()
	var nodes []graph.NodeID
	for _, id := range res.Nodes {
		s.Selection.AddNode(id)
		nodes = append(nodes, id)
	}
	s.selectionChanged()
	s.fullGeometry()
	s.proj.diagRev = 0
	s.pendingChange(NodeEditorChangePaste, "Paste", nodes, nil)
	if len(res.Dangling) > 0 {
		if fn := s.props.Events.OnDanglingLinks; fn != nil {
			fn(res.Dangling)
		}
	}
	s.invalidate()
	return true
}

func (s *NodeEditorState) deleteSelection() bool {
	g := s.active
	if g == nil || s.props.Behavior.ReadOnly || s.Selection.Empty() {
		return false
	}
	nodes := s.Selection.NodeIDs()
	edges := s.Selection.EdgeIDs()
	groups := s.Selection.GroupIDs()
	anns := s.Selection.AnnotationIDs()
	bundles := s.Selection.BundleIDs()
	if len(nodes) == 0 && len(edges) == 0 && len(groups) == 0 && len(anns) == 0 && len(bundles) == 0 {
		return false
	}
	// Edges attached to a removed node come back with that node. Restoring
	// them separately would try to insert them before their ports exist.
	removedNodes := make(map[graph.NodeID]bool, len(nodes))
	for _, id := range nodes {
		removedNodes[id] = true
	}
	var keepEdges []graph.EdgeID
	for _, id := range edges {
		e := g.Edge(id)
		if e == nil {
			continue
		}
		a, b := g.Port(e.From), g.Port(e.To)
		if a != nil && b != nil && (removedNodes[a.Node] || removedNodes[b.Node]) {
			continue
		}
		keepEdges = append(keepEdges, id)
	}
	// A tie needs two wires. Removing one of a pair leaves a strap around a
	// lone wire, so those ties go in the same step as the wires they lose.
	goneEdges := make(map[graph.EdgeID]bool, len(keepEdges))
	for _, id := range keepEdges {
		goneEdges[id] = true
	}
	for _, e := range g.Edges() {
		if e == nil {
			continue
		}
		a, b := g.Port(e.From), g.Port(e.To)
		if a != nil && b != nil && (removedNodes[a.Node] || removedNodes[b.Node]) {
			goneEdges[e.ID] = true
		}
	}
	unbundle := append([]graph.BundleID(nil), bundles...)
	seenTie := make(map[graph.BundleID]bool, len(bundles))
	for _, id := range bundles {
		seenTie[id] = true
	}
	if len(goneEdges) > 0 {
		for _, b := range g.SortedBundles() {
			if seenTie[b.ID] {
				continue
			}
			left := 0
			for _, id := range b.Edges {
				if !goneEdges[id] {
					left++
				}
			}
			if left < 2 {
				seenTie[b.ID] = true
				unbundle = append(unbundle, b.ID)
			}
		}
	}
	var cmds []graph.Command
	if len(nodes) > 0 {
		cmds = append(cmds, graph.NewRemoveNodes(g, nodes))
	}
	if len(keepEdges) > 0 {
		cmds = append(cmds, graph.NewRemoveEdges(g, keepEdges))
	}
	for _, id := range groups {
		if cmd := graph.NewUngroup(g, id); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	if len(anns) > 0 {
		cmds = append(cmds, graph.NewRemoveAnnotations(g, anns))
	}
	if len(unbundle) > 0 {
		if cmd := graph.NewUnbundle(g, unbundle, ""); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	if len(cmds) == 0 {
		return false
	}
	var cmd graph.Command = cmds[0]
	if len(cmds) > 1 {
		cmd = &graph.CompositeCommand{Name: "Delete", Commands: cmds}
	}
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.Selection.Clear()
	s.selectionChanged()
	s.fullGeometry()
	s.proj.diagRev = 0
	s.pendingChange(NodeEditorChangeRemove, "Delete", nodes, edges, append(append(groupRefs(groups), annotationRefs(anns)...), bundleRefs(unbundle)...)...)
	s.invalidate()
	return true
}

func (s *NodeEditorState) groupSelection() bool {
	g := s.active
	if g == nil || s.props.Behavior.ReadOnly {
		return false
	}
	nodes := s.Selection.NodeIDs()
	if len(nodes) == 0 {
		return false
	}
	cmd, ok := graph.NewGroupNodes(g, nodes, "", s.props.Registry)
	if !ok {
		return false
	}
	// The command pads the members evenly; the editor also reserves the title
	// bar above them so the header never covers a node.
	cmd.Group.Rect.Y -= float64(nodeGroupHeader)
	cmd.Group.Rect.H += float64(nodeGroupHeader)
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
	s.pendingChange(NodeEditorChangeGroup, cmd.Label(), nodes, nil)
	s.invalidate()
	return true
}

func (s *NodeEditorState) ungroupSelection() bool {
	g := s.active
	if g == nil || s.props.Behavior.ReadOnly {
		return false
	}
	groups := s.Selection.GroupIDs()
	if len(groups) == 0 {
		return false
	}
	var cmds []graph.Command
	for _, id := range groups {
		if cmd := graph.NewUngroup(g, id); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	if len(cmds) == 0 {
		return false
	}
	var cmd graph.Command = cmds[0]
	if len(cmds) > 1 {
		cmd = &graph.CompositeCommand{Name: "Ungroup", Commands: cmds}
	}
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.Selection.Clear()
	s.selectionChanged()
	s.fullGeometry()
	s.proj.diagRev = 0
	s.pendingChange(NodeEditorChangeGroup, "Ungroup", nil, nil, groupRefs(groups)...)
	s.invalidate()
	return true
}

// CollapseSelection replaces the selected nodes with one subgraph node. Name
// becomes the host node's title; empty leaves it blank.
func (s *NodeEditorState) CollapseSelection(name string) bool {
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
	ids := s.Selection.NodeIDs()
	if len(ids) == 0 {
		return false
	}
	cmd, err := graph.NewCollapseCommand(g, ids, name, s.props.Registry)
	if err != nil {
		return false
	}
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.Selection.Clear()
	s.selectionChanged()
	s.fullGeometry()
	s.proj.diagRev = 0
	s.pendingChange(NodeEditorChangeCollapse, "Collapse", nil, nil)
	s.invalidate()
	return true
}

// ExpandSelection replaces each selected subgraph node with its definition.
// Connections the graph's rules reject come back through OnDanglingLinks.
func (s *NodeEditorState) ExpandSelection() bool {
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
	var hosts []graph.NodeID
	for _, id := range s.Selection.NodeIDs() {
		if n := g.Node(id); n != nil && n.Subgraph != 0 {
			hosts = append(hosts, id)
		}
	}
	if len(hosts) == 0 {
		return false
	}
	before := g.Clone()
	var dangling []graph.Dangling
	for _, id := range hosts {
		cmd, d, err := graph.NewExpandCommand(g, id, s.props.Registry)
		if err != nil {
			restore := &graph.SnapshotCommand{Name: "Expand", Before: before}
			restore.Revert(g)
			return false
		}
		dangling = append(dangling, d...)
		if err := cmd.Apply(g); err != nil {
			restore := &graph.SnapshotCommand{Name: "Expand", Before: before}
			restore.Revert(g)
			return false
		}
	}
	after := g.Clone()
	cmd := &graph.SnapshotCommand{Name: "Expand", Before: before, After: after}
	if err := s.History.Do(g, cmd); err != nil {
		return false
	}
	s.Selection.Clear()
	s.selectionChanged()
	s.fullGeometry()
	s.proj.diagRev = 0
	s.pendingChange(NodeEditorChangeCollapse, "Expand", nil, nil)
	if len(dangling) > 0 {
		if fn := s.props.Events.OnDanglingLinks; fn != nil {
			fn(dangling)
		}
	}
	s.invalidate()
	return true
}
