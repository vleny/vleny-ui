package vlenyui

import (
	"math"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

func nodeEditorRegistry() *graph.Registry {
	r := graph.NewRegistry()
	r.RegisterType(graph.DataType{ID: "number", Name: "Number"})
	r.RegisterNode(graph.NodeType{
		ID: "source", Name: "Source", Version: 1, Size: graph.Sz(180, 80),
		Outputs: []graph.PortSpec{{Key: "out", Name: "Out", DataType: "number"}},
	})
	r.RegisterNode(graph.NodeType{
		ID: "sink", Name: "Sink", Version: 1, Size: graph.Sz(180, 80),
		Inputs: []graph.PortSpec{{Key: "in", Name: "In", DataType: "number"}},
	})
	return r
}

func nodeEditorSample(t *testing.T) (*graph.Graph, *graph.Registry) {
	t.Helper()
	r := nodeEditorRegistry()
	g := graph.New()
	if _, err := g.NewNode(r, "source", graph.Pt(80, 80)); err != nil {
		t.Fatal(err)
	}
	if _, err := g.NewNode(r, "sink", graph.Pt(360, 80)); err != nil {
		t.Fatal(err)
	}
	return g, r
}

func nodeEditorTester(t *testing.T, g *graph.Graph, r *graph.Registry, st *NodeEditorState) *ui.Tester {
	t.Helper()
	return ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph"})
	}, 600, 400)
}

func TestNodeEditorSelectsAndDrags(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)

	tr.ClickAt(ui.Point{X: 150, Y: 95})
	tr.Frame()
	source := g.Node(1)
	if source == nil {
		t.Fatal("source node missing")
	}
	if !st.Selection.HasNode(source.ID) || st.Selection.Count() != 1 {
		t.Fatalf("click selected %+v, want node 1", st.Selection.NodeIDs())
	}

	tr.Press(ui.Point{X: 150, Y: 95}, 0)
	tr.MoveTo(ui.Point{X: 230, Y: 135})
	tr.Release(ui.Point{X: 230, Y: 135})
	tr.Frame()
	if got := g.Node(1).Position; got != graph.Pt(160, 120) {
		t.Fatalf("drag moved node to %v, want (160,120)", got)
	}

	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := g.Node(1).Position; got != graph.Pt(80, 80) {
		t.Fatalf("undo left node at %v, want (80,80)", got)
	}
}

func TestNodeEditorConnectsPorts(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)

	tr.Press(ui.Point{X: 260, Y: 120}, 0)
	tr.MoveTo(ui.Point{X: 360, Y: 120})
	tr.Release(ui.Point{X: 360, Y: 120})
	tr.Frame()
	if g.EdgeCount() != 1 {
		t.Fatalf("link drag made %d edges, want 1", g.EdgeCount())
	}
	for _, e := range g.Edges() {
		from := g.Port(e.From)
		to := g.Port(e.To)
		if from == nil || to == nil || from.Direction != graph.Out || to.Direction != graph.In {
			t.Fatalf("edge %d connects wrong directions", e.ID)
		}
	}

	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if g.EdgeCount() != 0 {
		t.Fatalf("undo left %d edges", g.EdgeCount())
	}
}

func TestNodeEditorMarqueeAndEscape(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)

	tr.Press(ui.Point{X: 20, Y: 20}, 0)
	tr.MoveTo(ui.Point{X: 580, Y: 220})
	tr.Frame()
	if st.Selection.Count() != g.NodeCount() {
		t.Fatalf("marquee selected %v, want both nodes", st.Selection.NodeIDs())
	}
	tr.Release(ui.Point{X: 580, Y: 220})
	tr.Frame()
	if st.Selection.Count() != 2 {
		t.Fatalf("marquee released with %d selected", st.Selection.Count())
	}

	// Esc clears a selection that is not mid-gesture.
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if !st.Selection.Empty() {
		t.Fatalf("Escape left %d entities selected", st.Selection.Count())
	}

	// Escape mid-drag puts the node back and leaves the gesture.
	tr.Press(ui.Point{X: 150, Y: 95}, 0)
	tr.MoveTo(ui.Point{X: 250, Y: 160})
	tr.Key(0, ui.KeyEscape)
	tr.Release(ui.Point{X: 250, Y: 160})
	tr.Frame()
	if got := g.Node(1).Position; got != graph.Pt(80, 80) {
		t.Fatalf("canceled drag left the node at %v", got)
	}
}

func TestNodeEditorMarqueeDirection(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	var sink graph.NodeID
	for id, n := range g.Nodes() {
		if n.Title == "Sink" {
			sink = id
		}
	}

	// Left to right takes only what the box fully encloses; this box just
	// clips the sink node.
	tr.Press(ui.Point{X: 300, Y: 140}, 0)
	tr.MoveTo(ui.Point{X: 400, Y: 220})
	tr.Release(ui.Point{X: 400, Y: 220})
	tr.Frame()
	if st.Selection.Count() != 0 {
		t.Fatalf("left-to-right marquee selected %v, want nothing", st.Selection.NodeIDs())
	}

	// Right to left takes anything the box touches.
	tr.Press(ui.Point{X: 400, Y: 220}, 0)
	tr.MoveTo(ui.Point{X: 300, Y: 140})
	tr.Release(ui.Point{X: 300, Y: 140})
	tr.Frame()
	if !st.Selection.HasNode(sink) || st.Selection.Count() != 1 {
		t.Fatalf("right-to-left marquee selected %v, want node %d", st.Selection.NodeIDs(), sink)
	}
}

func TestNodeEditorMarqueeTakesTouchedEdgeFromBothDirections(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	src, dst := sampleNodes(t, g)
	out, _ := g.PortByKey(src, "out")
	in, _ := g.PortByKey(dst, "in")
	if err := st.History.Do(g, graph.NewConnect(out.ID, in.ID, r)); err != nil {
		t.Fatalf("connect: %v", err)
	}
	e := onlyEdge(t, g)
	tr.Frame()

	// The box clips the wire and encloses neither end, so a window drag
	// would miss it if wires followed the direction rule.
	tr.Press(ui.Point{X: 280, Y: 100}, 0)
	tr.MoveTo(ui.Point{X: 330, Y: 150})
	tr.Release(ui.Point{X: 330, Y: 150})
	tr.Frame()
	if !st.Selection.HasEdge(e.ID) || st.Selection.Count() != 1 {
		t.Fatalf("left-to-right marquee selected %v, want only edge %d", st.Selection.NodeIDs(), e.ID)
	}

	st.ClearSelection()
	tr.Press(ui.Point{X: 330, Y: 150}, 0)
	tr.MoveTo(ui.Point{X: 280, Y: 100})
	tr.Release(ui.Point{X: 280, Y: 100})
	tr.Frame()
	if !st.Selection.HasEdge(e.ID) {
		t.Fatalf("right-to-left marquee selected %v, want edge %d", st.Selection.NodeIDs(), e.ID)
	}
}

func TestNodeEditorZoomAndFit(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()
	tr.ClickAt(ui.Point{X: 300, Y: 300})
	tr.Frame()

	tr.Pinch(ui.Point{X: 300, Y: 200}, 1.25)
	tr.Frame()
	if got := st.View.Normalized().Zoom; got < 1.2 || got > 1.3 {
		t.Fatalf("pinch zoom = %v, want about 1.25", got)
	}

	tr.Key(ui.Cmd, ui.Key0)
	tr.Frame()
	if got := st.View.Normalized().Zoom; got != 1 {
		t.Fatalf("Cmd+0 zoom = %v, want 1", got)
	}

	st.Fit(g, r)
	tr.Frame()
	if st.View.Normalized().Zoom <= 0 {
		t.Fatalf("fit produced zoom %v", st.View.Zoom)
	}

	// Far out, nodes draw as filled pills and edges as straight lines.
	st.ZoomTo(0.2)
	tr.Frame()
	if got := st.View.Normalized().Zoom; got > 0.21 {
		t.Fatalf("zoomed-out view = %v, want 0.2", got)
	}
}

func TestNodeEditorReadOnlyRefusesEdits(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Behavior: NodeEditorBehavior{ReadOnly: true}})
	}, 600, 400)
	tr.ClickAt(ui.Point{X: 150, Y: 95})
	tr.Press(ui.Point{X: 150, Y: 95}, 0)
	tr.MoveTo(ui.Point{X: 250, Y: 150})
	tr.Release(ui.Point{X: 250, Y: 150})
	tr.Frame()
	if got := g.Node(1).Position; got != graph.Pt(80, 80) {
		t.Fatalf("read-only editor moved a node to %v", got)
	}
	if !st.Selection.HasNode(1) {
		t.Fatal("read-only editor did not allow selection")
	}
}

func TestNodeEditorReadOnlyDoesNotAdvertiseEdit(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Behavior: NodeEditorBehavior{ReadOnly: true}})
	}, 600, 400)
	tr.Frame()

	tr.MoveTo(ui.Point{X: 150, Y: 95})
	if got := tr.Cursor(); got != style.CursorDefault {
		t.Fatalf("read-only node hover cursor = %v, want default", got)
	}
	tr.MoveTo(ui.Point{X: 260, Y: 120})
	if got := tr.Cursor(); got != style.CursorDefault {
		t.Fatalf("read-only port hover cursor = %v, want default", got)
	}
}

func TestNodeEditorZoomOnWheel(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Behavior: NodeEditorBehavior{ZoomOnWheel: true}})
	}, 600, 400)
	tr.Frame()

	at := ui.Point{X: 300, Y: 260}
	before := st.View.Normalized()
	anchor := graph.Pt(300, 260)
	anchorWorld := before.ScreenToWorld(anchor)
	tr.Wheel(at, 0, -40, false, 0)
	after := st.View.Normalized()
	if after.Zoom <= before.Zoom {
		t.Fatalf("mouse wheel zoom = %v, want more than %v", after.Zoom, before.Zoom)
	}
	if got := after.ScreenToWorld(anchor); got.Distance(anchorWorld) > 1e-6 {
		t.Fatalf("zoom moved the world point under the pointer from %v to %v", anchorWorld, got)
	}

	// A precise scroll is a touchpad's two-finger move: it still pans.
	st.View = before
	st.Invalidate()
	tr.Wheel(at, 0, 40, true, 0)
	if got := st.View.Normalized(); got.Zoom != before.Zoom || got.Pan == before.Pan {
		t.Fatalf("precise scroll = %+v, want the same zoom and a new pan", got)
	}

	// Shift and a horizontal wheel pan a notched wheel.
	st.View = before
	st.Invalidate()
	tr.Wheel(at, 0, 40, false, ui.Shift)
	if got := st.View.Normalized(); got.Zoom != before.Zoom || got.Pan == before.Pan {
		t.Fatalf("Shift wheel = %+v, want the same zoom and a new pan", got)
	}
	st.View = before
	st.Invalidate()
	tr.Wheel(at, 40, 0, false, 0)
	if got := st.View.Normalized(); got.Zoom != before.Zoom || got.Pan == before.Pan {
		t.Fatalf("horizontal wheel = %+v, want the same zoom and a new pan", got)
	}
}

func TestNodeEditorRightDragPans(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)

	tr.ClickAt(ui.Point{X: 150, Y: 95})
	if !st.Selection.HasNode(1) {
		t.Fatal("click did not select the source")
	}
	before := st.View
	tr.PressButton(ui.Point{X: 500, Y: 300}, 1, 1)
	tr.MoveTo(ui.Point{X: 520, Y: 320})
	tr.MoveTo(ui.Point{X: 560, Y: 340})
	tr.ReleaseButton(ui.Point{X: 560, Y: 340}, 1)
	tr.Frame()
	if st.View.Pan == before.Pan {
		t.Fatal("right drag did not pan the canvas")
	}
	if !st.Selection.HasNode(1) {
		t.Fatal("right drag changed the selection")
	}

	// A left drag on empty canvas still marquees instead of panning.
	st.View = before
	st.Invalidate()
	tr.Frame()
	tr.Press(ui.Point{X: 60, Y: 60}, 0)
	tr.MoveTo(ui.Point{X: 300, Y: 180})
	tr.Release(ui.Point{X: 300, Y: 180})
	tr.Frame()
	if st.View.Pan != before.Pan {
		t.Fatal("left drag panned the canvas")
	}
	if !st.Selection.HasNode(1) {
		t.Fatal("left drag did not marquee the source node")
	}
}

func TestNodeEditorWidgetScrollKeepsScreenSpeed(t *testing.T) {
	g, r, id := nodeWidgetSample(t)
	st := NewNodeEditorState()
	hits := 0
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Style: NodeEditorStyle{Widgets: knobWidgets(&hits)}})
	}, 600, 400)
	tr.Frame()

	st.View = graph.Viewport{Zoom: 2, Pan: graph.Pt(40, 40)}
	st.Invalidate()
	tr.Frame()

	// The knob's button is at body-local (10,10) to (110,42), so its centre
	// is 60 by 56 worlds from the node's top-left.
	node := g.Node(id)
	at := st.View.WorldToScreen(node.Position.Add(graph.Pt(60, 56)))
	before := st.View.Normalized()
	tr.Wheel(ui.Point{X: float32(at.X), Y: float32(at.Y)}, 0, 40, false, 0)
	after := st.View.Normalized()
	if after.Zoom != before.Zoom {
		t.Fatalf("wheel over a widget zoomed to %v, want %v", after.Zoom, before.Zoom)
	}
	if got := (after.Pan.Y - before.Pan.Y) * before.Zoom; math.Abs(got-40) > 1e-6 {
		t.Fatalf("wheel over a widget moved the view by %v screen DIPs, want 40", got)
	}
}

func TestNodeEditorCopyPasteAndNudge(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.ClickAt(ui.Point{X: 150, Y: 95})
	tr.Frame()
	start := g.Node(1).Position

	tr.Key(0, ui.KeyRight)
	tr.Frame()
	if got := g.Node(1).Position; got != start.Add(graph.Pt(1, 0)) {
		t.Fatalf("nudge moved node to %v, want %v", got, start.Add(graph.Pt(1, 0)))
	}

	tr.Key(ui.Cmd, ui.KeyC)
	tr.Key(ui.Cmd, ui.KeyV)
	tr.Frame()
	if g.NodeCount() != 3 {
		t.Fatalf("paste left %d nodes, want 4", g.NodeCount())
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if g.NodeCount() != 2 {
		t.Fatalf("undo paste left %d nodes, want 2", g.NodeCount())
	}
}

func TestNodeEditorGroupsAndCollapses(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Press(ui.Point{X: 20, Y: 20}, 0)
	tr.MoveTo(ui.Point{X: 580, Y: 220})
	tr.Release(ui.Point{X: 580, Y: 220})
	tr.Frame()
	if !st.groupSelection() {
		t.Fatal("grouping selected nodes failed")
	}
	tr.Frame()
	if g.GroupCount() != 1 {
		t.Fatalf("groups = %d, want 1", g.GroupCount())
	}
	var gr *graph.Group
	for _, x := range g.Groups() {
		gr = x
	}
	if len(g.Members(gr.ID)) != 2 {
		t.Fatalf("group has %d members, want 2", len(g.Members(gr.ID)))
	}

	// A drag on the group header moves the group and its members.
	px, py := gr.Rect.X+30, gr.Rect.Y+10
	tr.Press(ui.Point{X: float32(px), Y: float32(py)}, 0)
	tr.MoveTo(ui.Point{X: float32(px + 40), Y: float32(py + 20)})
	tr.Release(ui.Point{X: float32(px + 40), Y: float32(py + 20)})
	tr.Frame()
	if got := g.Node(1).Position; got != graph.Pt(120, 100) {
		t.Fatalf("group drag left node at %v, want (120,100)", got)
	}

	// Collapsing the selection into a subgraph keeps the two nodes inside.
	st.Selection.Clear()
	for _, n := range g.Nodes() {
		st.Selection.AddNode(n.ID)
	}
	if !st.CollapseSelection("Block") {
		t.Fatal("collapse failed")
	}
	var host *graph.Node
	for _, n := range g.Nodes() {
		if n.Type == graph.SubgraphNodeType {
			host = n
		}
	}
	if host == nil {
		t.Fatal("collapse produced no host node")
	}
	if !st.EnterSubgraph(g, host.ID) {
		t.Fatal("enter subgraph failed")
	}
	tr.Frame()
	if got := st.ActiveGraph(g).NodeCount(); got != 2 {
		t.Fatalf("inside subgraph: %d nodes, want 2", got)
	}
	if !st.ExitSubgraph() {
		t.Fatal("exit subgraph failed")
	}
	tr.Frame()
	if st.ActiveGraph(g) != g {
		t.Fatal("exit did not return to the root graph")
	}
	st.Selection.Clear()
	st.Selection.AddNode(host.ID)
	if !st.ExpandSelection() {
		t.Fatal("expand failed")
	}
	tr.Frame()
	if g.NodeCount() != 2 {
		t.Fatalf("after expand: %d nodes, want 2", g.NodeCount())
	}
}

func TestNodeEditorReconnectEdge(t *testing.T) {
	g, r := nodeEditorSample(t)
	// A third node gives the dragged edge somewhere new to land.
	if _, err := g.NewNode(r, "sink", graph.Pt(360, 240)); err != nil {
		t.Fatal(err)
	}
	src, _ := g.PortByKey(1, "out")
	dst, _ := g.PortByKey(3, "in")
	if _, check := g.AddEdge(r, src.ID, dst.ID); !check.Allowed {
		t.Fatalf("setup edge: %s", check.Message)
	}
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	// Press the edge at its midpoint, drop it on the third node's input.
	tr.Press(ui.Point{X: 310, Y: 120}, 0)
	tr.MoveTo(ui.Point{X: 360, Y: 280})
	tr.Release(ui.Point{X: 360, Y: 280})
	tr.Frame()
	if g.EdgeCount() != 1 {
		t.Fatalf("reconnect left %d edges, want 1", g.EdgeCount())
	}
	for _, e := range g.Edges() {
		if p := g.Port(e.To); p == nil || p.Node != 5 {
			t.Fatalf("edge landed on node %v, want node 5", p)
		}
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	for _, e := range g.Edges() {
		if p := g.Port(e.To); p == nil || p.Node != 3 {
			t.Fatalf("undo reconnect landed on node %v, want node 3", p)
		}
	}
}

func TestNodeEditorAlignDistributeAndStates(t *testing.T) {
	g, r := nodeEditorSample(t)
	third, err := g.NewNode(r, "sink", graph.Pt(120, 260))
	if err != nil {
		t.Fatal(err)
	}
	g.SetNodePosition(3, graph.Pt(360, 200))
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	for _, n := range g.Nodes() {
		st.Selection.AddNode(n.ID)
	}
	if !st.AlignSelection(NodeEditorY, NodeEditorAlignStart) {
		t.Fatal("align failed")
	}
	if g.Node(1).Position.Y != 80 || g.Node(3).Position.Y != 80 || third.Position.Y != 80 {
		t.Fatalf("align Y = %v %v %v", g.Node(1).Position.Y, g.Node(3).Position.Y, third.Position.Y)
	}
	if !st.DistributeSelection(NodeEditorX) {
		t.Fatal("distribute failed")
	}
	if !st.SetSelectionDisabled(true) {
		t.Fatal("disable failed")
	}
	if !g.Node(1).Disabled {
		t.Fatal("node was not disabled")
	}
	if !st.ToggleSelectionCollapsed() {
		t.Fatal("collapse nodes failed")
	}
	if !g.Node(1).Collapsed {
		t.Fatal("node was not collapsed")
	}
}

func TestNodeEditorDiagnosticsCallback(t *testing.T) {
	r := nodeEditorRegistry()
	r.RegisterNode(graph.NodeType{
		ID: "needs", Name: "Needs", Version: 1, Size: graph.Sz(180, 100),
		Inputs: []graph.PortSpec{{Key: "a", Name: "A", DataType: "number", Required: true}},
	})
	g := graph.New()
	if _, err := g.NewNode(r, "needs", graph.Pt(80, 80)); err != nil {
		t.Fatal(err)
	}
	var got []graph.Diagnostic
	st := NewNodeEditorState()
	ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Events: NodeEditorEvents{OnDiagnostics: func(ds []graph.Diagnostic) { got = ds }}})
	}, 400, 300)
	if len(got) == 0 {
		t.Fatal("no diagnostics were reported")
	}
	found := false
	for _, d := range got {
		if d.Code == "required-input" {
			found = true
		}
	}
	if !found {
		t.Fatalf("required-input missing from %+v", got)
	}
}

func TestNodeEditorRendererAndRuntimeOverlay(t *testing.T) {
	g, r := nodeEditorSample(t)
	out, _ := g.PortByKey(1, "out")
	rt := &graph.Runtime{}
	rt.SetPortValue(out.ID, 42)
	rt.SetActiveNode(1, true)

	var views []NodeView
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Runtime: rt, Style: NodeEditorStyle{Renderers: map[graph.NodeTypeID]NodeRenderer{
			"source": func(_ *ui.Painter, v NodeView) { views = append(views, v) },
		}}})
	}, 600, 400)
	tr.Frame()
	if len(views) == 0 {
		t.Fatal("custom renderer was never called")
	}
	v := views[0]
	if v.Type == nil || v.Type.ID != "source" {
		t.Fatalf("renderer got type %+v, want source", v.Type)
	}
	if got := v.PortValues[out.ID]; got != 42 {
		t.Fatalf("port value = %v, want 42", got)
	}

	var selected int
	tr = ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Events: NodeEditorEvents{OnSelectionChange: func(sel graph.Selection) {
			selected = sel.Count()
		}}})
	}, 600, 400)
	tr.ClickAt(ui.Point{X: 150, Y: 95})
	tr.Frame()
	if selected != 1 {
		t.Fatalf("OnSelectionChange reported %d selected, want 1", selected)
	}
}

func TestNodeEditorRendererExtra(t *testing.T) {
	g, r := nodeEditorSample(t)
	type engine struct{ Step int }
	want := &engine{Step: 3}

	var got []any
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: NewNodeEditorState(), AccessibleName: "Graph", Extra: want, Style: NodeEditorStyle{Renderers: map[graph.NodeTypeID]NodeRenderer{
			"source": func(_ *ui.Painter, v NodeView) { got = append(got, v.Extra) },
		}}})
	}, 600, 400)
	tr.Frame()
	if len(got) == 0 {
		t.Fatal("custom renderer was never called")
	}
	if got[0] != want {
		t.Fatalf("renderer Extra = %v, want the host payload", got[0])
	}

	var without []any
	tr = ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: NewNodeEditorState(), AccessibleName: "Graph", Style: NodeEditorStyle{Renderers: map[graph.NodeTypeID]NodeRenderer{
			"source": func(_ *ui.Painter, v NodeView) { without = append(without, v.Extra) },
		}}})
	}, 600, 400)
	tr.Frame()
	if len(without) == 0 {
		t.Fatal("custom renderer was never called without Extra")
	}
	if without[0] != nil {
		t.Fatalf("renderer Extra = %v, want nil", without[0])
	}
}

func TestNodeEditorRevealSubgraphHost(t *testing.T) {
	g, r := nodeEditorSample(t)
	host := g.SortedNodes()[0]
	sub := g.AddSubgraph(&graph.Subgraph{Graph: graph.New()})
	host.Subgraph = sub.ID

	st := NewNodeEditorState()
	st.Reveal(g, r, graph.SubgraphRef(sub.ID))
	center := g.NodeBounds(host, r).Center()
	screen := st.View.WorldToScreen(center)
	if screen != graph.Pt(400, 300) {
		t.Fatalf("revealed host at %v, want the canvas centre", screen)
	}
}
