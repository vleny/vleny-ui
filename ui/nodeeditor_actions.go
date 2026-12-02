package vlenyui

import (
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
	g := s.active
	if s == nil || s.props.ReadOnly || g == nil {
		return false
	}
	ids := s.Selection.NodeIDs()
	if len(ids) < 2 {
		return false
	}
	var bounds graph.Rect
	for _, id := range ids {
		if n := g.Nodes[id]; n != nil {
			bounds = bounds.Union(g.NodeBounds(n, s.props.Registry))
		}
	}
	if bounds.Empty() {
		return false
	}
	before := map[graph.NodeID]graph.Point{}
	after := map[graph.NodeID]graph.Point{}
	for _, id := range ids {
		n := g.Nodes[id]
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
	g := s.active
	if s == nil || s.props.ReadOnly || g == nil {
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
		n := g.Nodes[id]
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
		n := g.Nodes[it.id]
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
	if s == nil || s.props.ReadOnly || g == nil {
		return false
	}
	ids := s.Selection.NodeIDs()
	if len(ids) == 0 {
		return false
	}
	before := map[graph.NodeID]graph.NodeState{}
	after := map[graph.NodeID]graph.NodeState{}
	for _, id := range ids {
		n := g.Nodes[id]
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
	s.diagRev = 0
	s.invalidate()
	s.pendingChange(NodeEditorChangeProperty, label, ids, nil)
	return true
}
