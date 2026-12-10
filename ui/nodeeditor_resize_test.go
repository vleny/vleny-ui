package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

func nodeEditorResizeTester(t *testing.T, g *graph.Graph, r *graph.Registry, st *NodeEditorState, p NodeEditorProps) *ui.Tester {
	t.Helper()
	p.Graph, p.Registry, p.State, p.AccessibleName = g, r, st, "Graph"
	return ui.NewTester(func() {
		NodeEditor(p)
	}, 600, 400)
}

func TestNodeEditorResizeCorner(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	var changes []NodeEditorChange
	tr := nodeEditorResizeTester(t, g, r, st, NodeEditorProps{Events: NodeEditorEvents{OnChange: func(ch NodeEditorChange) { changes = append(changes, ch) }}})

	// The source node spans (80,80)-(260,160); its bottom-right corner grows it.
	tr.Press(ui.Point{X: 260, Y: 160}, 0)
	tr.MoveTo(ui.Point{X: 300, Y: 190})
	tr.Release(ui.Point{X: 300, Y: 190})
	tr.Frame()

	n := g.Node(1)
	if got := g.NodeSize(n, r); got != graph.Sz(220, 110) {
		t.Fatalf("corner resize made %v, want (220,110)", got)
	}
	if got := n.Position; got != graph.Pt(80, 80) {
		t.Fatalf("south-east resize moved the node to %v", got)
	}
	if gm := st.proj.geom[n.ID]; gm == nil {
		t.Fatalf("node geometry missing after resize")
	} else if got := (graph.Size{W: gm.rect.W, H: gm.rect.H}); got != graph.Sz(220, 110) {
		t.Fatalf("geometry did not follow the resize: %v", got)
	}
	if len(changes) != 1 || changes[0].Kind != NodeEditorChangeResize {
		t.Fatalf("OnChange saw %+v, want one Resize change", changes)
	}
	if len(changes[0].Nodes) != 1 || changes[0].Nodes[0] != n.ID {
		t.Fatalf("change reported nodes %v, want %d", changes[0].Nodes, n.ID)
	}

	// The whole drag is one history step.
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := g.Node(1).Size; got != graph.Sz(180, 80) {
		t.Fatalf("undo left size %v, want the press size (180,80)", got)
	}
}

func TestNodeEditorResizeEdgeHandle(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorResizeTester(t, g, r, st, NodeEditorProps{})

	// The top edge's midpoint pulls the top upward; the bottom edge stays.
	tr.Press(ui.Point{X: 170, Y: 80}, 0)
	tr.MoveTo(ui.Point{X: 170, Y: 50})
	tr.Release(ui.Point{X: 170, Y: 50})
	tr.Frame()

	n := g.Node(1)
	if got := g.NodeSize(n, r); got != graph.Sz(180, 110) {
		t.Fatalf("top handle made %v, want (180,110)", got)
	}
	if got := n.Position; got != graph.Pt(80, 50) {
		t.Fatalf("top handle moved the node to %v, want (80,50)", got)
	}
	if bottom := n.Position.Y + g.NodeSize(n, r).H; bottom != 160 {
		t.Fatalf("top handle left the bottom at %v, want 160", bottom)
	}
}

func TestNodeEditorResizeMinimumAndAnchor(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorResizeTester(t, g, r, st, NodeEditorProps{})

	// Pull the top-left handle past the minimum: the node floors at the
	// default minimum and keeps its bottom-right corner in place.
	tr.Press(ui.Point{X: 80, Y: 80}, 0)
	tr.MoveTo(ui.Point{X: 240, Y: 160})
	tr.Release(ui.Point{X: 240, Y: 160})
	tr.Frame()

	n := g.Node(1)
	size := g.NodeSize(n, r)
	if size != graph.Sz(96, 60) {
		t.Fatalf("resize past the minimum made %v, want (96,60)", size)
	}
	if got := graph.Pt(n.Position.X+size.W, n.Position.Y+size.H); got != graph.Pt(260, 160) {
		t.Fatalf("minimum resize left the far corner at %v, want (260,160)", got)
	}
}

func nodeEditorNodeOfType(t *testing.T, g *graph.Graph, typeID graph.NodeTypeID) *graph.Node {
	t.Helper()
	for _, n := range g.Nodes() {
		if n.Type == typeID {
			return n
		}
	}
	t.Fatalf("no node of type %q", typeID)
	return nil
}

func TestNodeEditorResizeMultiSelect(t *testing.T) {
	g, r := nodeEditorSample(t)
	source := nodeEditorNodeOfType(t, g, "source")
	sink := nodeEditorNodeOfType(t, g, "sink")
	st := NewNodeEditorState()
	tr := nodeEditorResizeTester(t, g, r, st, NodeEditorProps{})

	tr.ClickAt(ui.Point{X: 150, Y: 95})
	tr.HoldModifiers(ui.Shift)
	tr.ClickAt(ui.Point{X: 450, Y: 95})
	tr.HoldModifiers(0)
	tr.Frame()
	if st.Selection.Count() != 2 {
		t.Fatalf("selection has %d nodes, want 2", st.Selection.Count())
	}

	// The drag's start is the source's bottom-right corner; the sink grows by
	// the same delta and stays where it is.
	tr.Press(ui.Point{X: 260, Y: 160}, 0)
	tr.MoveTo(ui.Point{X: 280, Y: 180})
	tr.Release(ui.Point{X: 280, Y: 180})
	tr.Frame()

	for _, n := range []*graph.Node{source, sink} {
		if got := g.NodeSize(n, r); got != graph.Sz(200, 100) {
			t.Fatalf("node %d resized to %v, want (200,100)", n.ID, got)
		}
	}
	if got := sink.Position; got != graph.Pt(360, 80) {
		t.Fatalf("multi resize moved the far node to %v", got)
	}
	if st.Selection.Count() != 2 {
		t.Fatalf("resize left %d selected, want 2", st.Selection.Count())
	}
}

func TestNodeEditorResizeSnapsToGrid(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorResizeTester(t, g, r, st, NodeEditorProps{Behavior: NodeEditorBehavior{SnapToGrid: true}})

	// The right edge lands at 297, which snaps to the 20 unit grid at 300.
	tr.Press(ui.Point{X: 260, Y: 160}, 0)
	tr.MoveTo(ui.Point{X: 297, Y: 160})
	tr.Release(ui.Point{X: 297, Y: 160})
	tr.Frame()

	if got := g.NodeSize(g.Node(1), r); got != graph.Sz(220, 80) {
		t.Fatalf("snapped resize made %v, want (220,80)", got)
	}
}

func TestNodeEditorResizeAspect(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorResizeTester(t, g, r, st, NodeEditorProps{})

	// Shift on a corner keeps 180:80 = 9:4 while the wider axis leads.
	tr.HoldModifiers(ui.Shift)
	tr.Press(ui.Point{X: 260, Y: 160}, 0)
	tr.MoveTo(ui.Point{X: 300, Y: 160})
	tr.Release(ui.Point{X: 300, Y: 160})
	tr.HoldModifiers(0)
	tr.Frame()

	got := g.NodeSize(g.Node(1), r)
	if absf(got.W-220) > 0.001 || absf(got.H-220*80.0/180.0) > 0.001 {
		t.Fatalf("aspect resize made %v, want width 220 at the starting ratio", got)
	}
	if got := g.Node(1).Position; got != graph.Pt(80, 80) {
		t.Fatalf("aspect resize moved the node to %v", got)
	}
}

func TestNodeEditorResizeEscape(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	var changes int
	tr := nodeEditorResizeTester(t, g, r, st, NodeEditorProps{Events: NodeEditorEvents{OnChange: func(NodeEditorChange) { changes++ }}})

	tr.Press(ui.Point{X: 260, Y: 160}, 0)
	tr.MoveTo(ui.Point{X: 300, Y: 190})
	tr.Key(0, ui.KeyEscape)
	tr.Release(ui.Point{X: 300, Y: 190})
	tr.Frame()

	if got := g.NodeSize(g.Node(1), r); got != graph.Sz(180, 80) {
		t.Fatalf("Escape left the node at %v, want (180,80)", got)
	}
	if got := g.Node(1).Size; got != graph.Sz(180, 80) {
		t.Fatalf("Escape left size %v, want (180,80)", got)
	}
	if changes != 0 {
		t.Fatalf("Escape reported %d changes, want 0", changes)
	}

	// A canceled gesture pushes nothing, so undo has nothing of the resize
	// left to apply.
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := g.NodeSize(g.Node(1), r); got != graph.Sz(180, 80) {
		t.Fatalf("undo after a canceled resize made %v", got)
	}
}

func TestNodeEditorResizeRefusals(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorResizeTester(t, g, r, st, NodeEditorProps{Behavior: NodeEditorBehavior{ReadOnly: true}})

	tr.Press(ui.Point{X: 260, Y: 160}, 0)
	tr.MoveTo(ui.Point{X: 300, Y: 190})
	tr.Release(ui.Point{X: 300, Y: 190})
	tr.Frame()
	if got := g.NodeSize(g.Node(1), r); got != graph.Sz(180, 80) {
		t.Fatalf("ReadOnly resized the node to %v", got)
	}

	// A collapsed node has no body to resize.
	relaxed := NewNodeEditorState()
	g2, r2 := nodeEditorSample(t)
	g2.SetNodeCollapsed(1, true)
	tr2 := nodeEditorResizeTester(t, g2, r2, relaxed, NodeEditorProps{})
	tr2.Press(ui.Point{X: 255, Y: 105}, 0)
	tr2.MoveTo(ui.Point{X: 295, Y: 135})
	tr2.Release(ui.Point{X: 295, Y: 135})
	tr2.Frame()
	if got := g2.NodeSize(g2.Node(1), r2); got != graph.Sz(180, 30) {
		t.Fatalf("collapsed node resized to %v, want (180,30)", got)
	}

	// With resizing disabled, the corner is ordinary body: a drag moves, never
	// resizes, so a host can keep fixed geometry.
	st3 := NewNodeEditorState()
	g3, r3 := nodeEditorSample(t)
	tr3 := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g3, Registry: r3, State: st3, AccessibleName: "Graph",
			Behavior: NodeEditorBehavior{DisableResizable: true},
		})
	}, 600, 400)
	tr3.Press(ui.Point{X: 250, Y: 150}, 0)
	tr3.MoveTo(ui.Point{X: 290, Y: 180})
	tr3.Release(ui.Point{X: 290, Y: 180})
	tr3.Frame()
	if got := g3.NodeSize(g3.Node(1), r3); got != graph.Sz(180, 80) {
		t.Fatalf("non-resizable editor changed the size to %v", got)
	}
	if got := g3.Node(1).Position; got != graph.Pt(120, 110) {
		t.Fatalf("non-resizable corner drag moved the node to %v, want (120,110)", got)
	}
}

func TestNodeEditorResizeMovesPorts(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorResizeTester(t, g, r, st, NodeEditorProps{})

	tr.Frame()

	port := g.Node(1).Ports[0]
	before := st.proj.geom[1].ports[port]
	tr.Press(ui.Point{X: 260, Y: 160}, 0)
	tr.MoveTo(ui.Point{X: 310, Y: 160})
	tr.Release(ui.Point{X: 310, Y: 160})
	tr.Frame()

	after := st.proj.geom[1].ports[port]
	if after.X <= before.X {
		t.Fatalf("port stayed at x=%v after widening to 230", after.X)
	}
	if got := g.NodeSize(g.Node(1), r); got != graph.Sz(230, 80) {
		t.Fatalf("resize made %v, want (230,80)", got)
	}
}
