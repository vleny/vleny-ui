package vlenyui

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeEditorPushAxis is the axis a push gesture settled on. It stays none
// until the pointer travels past the drag threshold, because the direction of
// a press is not known before it moves.
type nodeEditorPushAxis uint8

const (
	pushAxisNone nodeEditorPushAxis = iota
	pushAxisHorizontal
	pushAxisVertical
)

// nodeEditorPush is one push gesture: a boundary line at the press and every
// node whose leading edge sits at or past it on the chosen axis, sliding by the
// drag distance. The positions at the press are kept, so every frame derives
// from them and a drag back to the boundary restores the layout.
type nodeEditorPush struct {
	axis    nodeEditorPushAxis
	start   graph.Point
	nodes   []graph.NodeID
	before  map[graph.NodeID]graph.Point
	offset  graph.Point
	gesture string
	applied bool
}

// startPush arms the gesture at a press. The axis and the nodes it carries are
// decided by the first move, since the drag direction is not known yet.
func (s *NodeEditorState) startPush() {
	s.input.drag = nodeEditorDrag{localStart: s.input.lastLocal}
	s.input.push = nodeEditorPush{start: s.input.lastWorld}
	s.input.mode = modePush
	s.updateCursor()
}

// pushAxisAt picks the axis from the pointer's travel since the press. The
// larger component wins, so a mostly horizontal drag never nudges rows apart.
func (s *NodeEditorState) pushAxisAt(world graph.Point) nodeEditorPushAxis {
	d := world.Sub(s.input.push.start)
	if math.Abs(d.X) >= math.Abs(d.Y) {
		return pushAxisHorizontal
	}
	return pushAxisVertical
}

// pushCapture collects the nodes a push carries: every node whose leading edge
// on the axis is at or past the boundary. Hidden nodes stay put, because their
// collapsed group is one frame on screen and does not take part.
func (s *NodeEditorState) pushCapture(axis nodeEditorPushAxis) {
	p := &s.input.push
	p.nodes = p.nodes[:0]
	p.before = nil
	g := s.active
	if g == nil {
		return
	}
	p.before = make(map[graph.NodeID]graph.Point)
	line := p.start.X
	if axis == pushAxisVertical {
		line = p.start.Y
	}
	for id, n := range g.Nodes() {
		gm := s.proj.geom[id]
		if n == nil || gm == nil || gm.hidden {
			continue
		}
		lead := gm.rect.X
		if axis == pushAxisVertical {
			lead = gm.rect.Y
		}
		if lead < line {
			continue
		}
		p.before[id] = n.Position
		p.nodes = append(p.nodes, id)
	}
}

// applyPush slides the captured nodes along the chosen axis from their
// positions at the press. A gesture keeps one name, so every frame merges into
// the press's undo step.
func (s *NodeEditorState) applyPush(world graph.Point) {
	p := &s.input.push
	g := s.active
	if g == nil || p.axis == pushAxisNone || p.gesture == "" {
		return
	}
	delta := world.Sub(p.start)
	var offset graph.Point
	if p.axis == pushAxisHorizontal {
		offset.X = delta.X
	} else {
		offset.Y = delta.Y
	}
	if s.props.Behavior.SnapToGrid {
		if step := s.gridSize(); step > 0 {
			if p.axis == pushAxisHorizontal {
				offset.X = math.Round(offset.X/step) * step
			} else {
				offset.Y = math.Round(offset.Y/step) * step
			}
		}
	}
	if offset == p.offset {
		return
	}
	p.offset = offset
	if len(p.nodes) == 0 {
		// Nothing past the line: the band still follows the pointer, but an
		// empty move never enters the history.
		s.invalidate()
		return
	}
	cmd := graph.NewMoveSelection(p.before, nil, nil, nil, offset, p.gesture)
	cmd.Name = "Push"
	if err := s.History.Do(g, cmd); err != nil {
		return
	}
	p.applied = true
	s.updateGeometryFor(p.nodes)
	s.invalidate()
}

// commitPush closes a push gesture. Frames around pushed nodes grow to keep
// their members, like a node drag, and fold into the same undo step.
func (s *NodeEditorState) commitPush() {
	p := &s.input.push
	g := s.active
	if g == nil || p.axis == pushAxisNone || !p.applied {
		return
	}
	after := make(map[graph.NodeID]graph.Point, len(p.nodes))
	final := make(map[graph.NodeID]graph.GroupID, len(p.nodes))
	for _, id := range p.nodes {
		if n := g.Node(id); n != nil {
			after[id] = n.Position
			final[id] = n.Group
		}
	}
	var groupsBefore, groupsAfter map[graph.GroupID]graph.GroupState
	if !s.props.Behavior.DisableAutoFitGroups {
		groupsBefore, groupsAfter = s.growGroupFrames(g, final)
	}
	cmd := &graph.MoveSelectionCommand{
		Name:         "Push",
		Gesture:      p.gesture,
		NodesBefore:  p.before,
		NodesAfter:   after,
		GroupsBefore: groupsBefore,
		GroupsAfter:  groupsAfter,
	}
	if err := s.History.Do(g, cmd); err != nil {
		return
	}
	// A grown frame does not change ports or wires.
	s.proj.rev = g.Revision()
	s.pendingChange(NodeEditorChangeMove, cmd.Label(), p.nodes, nil)
}

// drawPush paints the band a push gesture opens: the gap between the boundary
// at the press and the boundary under the pointer, across the visible canvas.
func (s *NodeEditorState) drawPush(p *ui.Painter, area ui.Rect) {
	st := &s.input.push
	tk := s.tk
	if tk == nil || s.input.mode != modePush || st.axis == pushAxisNone {
		return
	}
	vis := s.View.Visible(graph.Size{W: float64(area.W), H: float64(area.H)})
	var band graph.Rect
	var lineA, lineB graph.Point
	if st.axis == pushAxisHorizontal {
		band = graph.Rect{
			X: math.Min(st.start.X, st.start.X+st.offset.X),
			Y: vis.Y,
			W: math.Abs(st.offset.X),
			H: vis.H,
		}
		lineA = graph.Point{X: st.start.X, Y: vis.Y}
		lineB = graph.Point{X: st.start.X, Y: vis.Y + vis.H}
	} else {
		band = graph.Rect{
			X: vis.X,
			Y: math.Min(st.start.Y, st.start.Y+st.offset.Y),
			W: vis.W,
			H: math.Abs(st.offset.Y),
		}
		lineA = graph.Point{X: vis.X, Y: st.start.Y}
		lineB = graph.Point{X: vis.X + vis.W, Y: st.start.Y}
	}
	if band.W > 0 && band.H > 0 {
		r := s.worldRectToScreen(band, area.X, area.Y)
		p.Fill(r, tk.AccentSubtle, 0)
		p.Border(r, tk.AccentBorder, 1, 0)
	}
	a := s.worldToScreen(lineA, area.X, area.Y)
	b := s.worldToScreen(lineB, area.X, area.Y)
	p.Line(float32(a.X), float32(a.Y), float32(b.X), float32(b.Y), 1, tk.Accent)
}
