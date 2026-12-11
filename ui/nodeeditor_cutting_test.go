package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeEditorCutSample builds source -> sink and returns the tester with the
// cut gesture enabled.
func nodeEditorCutSample(t *testing.T, cut bool) (*graph.Graph, *graph.Registry, *NodeEditorState, *ui.Tester) {
	t.Helper()
	g, r := nodeEditorSample(t)
	src, _ := g.PortByKey(1, "out")
	dst, _ := g.PortByKey(3, "in")
	if _, check := g.AddEdge(r, src.ID, dst.ID); !check.Allowed {
		t.Fatalf("setup edge: %s", check.Message)
	}
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: st, AccessibleName: "Graph",
			Behavior: NodeEditorBehavior{CutWires: cut},
		})
	}, 600, 400)
	tr.Frame()
	return g, r, st, tr
}

// TestNodeEditorCutWires removes the wire a Shift+Alt drag crosses, and one
// undo brings it back.
func TestNodeEditorCutWires(t *testing.T) {
	g, _, _, tr := nodeEditorCutSample(t, true)
	if g.EdgeCount() != 1 {
		t.Fatalf("setup made %d edges, want 1", g.EdgeCount())
	}
	tr.Press(ui.Point{X: 310, Y: 40}, ui.Shift|ui.Alt)
	tr.MoveTo(ui.Point{X: 310, Y: 220})
	tr.Release(ui.Point{X: 310, Y: 220})
	tr.Frame()
	if g.EdgeCount() != 0 {
		t.Fatalf("cut left %d edges, want 0", g.EdgeCount())
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if g.EdgeCount() != 1 {
		t.Fatalf("undo left %d edges, want 1", g.EdgeCount())
	}
}

// TestNodeEditorCutWiresMissesNothing confirms a line that crosses no wire
// removes nothing, and does not enter the history.
func TestNodeEditorCutWiresMissesNothing(t *testing.T) {
	g, _, st, tr := nodeEditorCutSample(t, true)
	tr.Press(ui.Point{X: 20, Y: 20}, 0)
	tr.MoveTo(ui.Point{X: 20, Y: 380})
	tr.Release(ui.Point{X: 20, Y: 380})
	tr.Frame()
	if g.EdgeCount() != 1 {
		t.Fatalf("missed cut left %d edges, want 1", g.EdgeCount())
	}
	if st.CanUndo() {
		t.Fatalf("a cut that hit nothing entered the history")
	}
}

// TestNodeEditorCutWiresOnlyCutsEdges confirms nodes survive a cut that runs
// straight through them.
func TestNodeEditorCutWiresOnlyCutsEdges(t *testing.T) {
	g, _, _, tr := nodeEditorCutSample(t, true)
	tr.Press(ui.Point{X: 150, Y: 20}, 0)
	tr.MoveTo(ui.Point{X: 150, Y: 300})
	tr.Release(ui.Point{X: 150, Y: 300})
	tr.Frame()
	if g.NodeCount() != 2 {
		t.Fatalf("cut removed nodes: %d left, want 2", g.NodeCount())
	}
}

// TestNodeEditorCutWiresDisabled confirms the gesture is off unless the host
// opts in: Shift+Alt then starts an additive marquee instead.
func TestNodeEditorCutWiresDisabled(t *testing.T) {
	g, _, _, tr := nodeEditorCutSample(t, false)
	tr.Press(ui.Point{X: 310, Y: 40}, ui.Shift|ui.Alt)
	tr.MoveTo(ui.Point{X: 310, Y: 220})
	tr.Release(ui.Point{X: 310, Y: 220})
	tr.Frame()
	if g.EdgeCount() != 1 {
		t.Fatalf("disabled cut removed the wire: %d edges left", g.EdgeCount())
	}
}

// TestNodeEditorCutWiresEscape leaves the graph untouched when the gesture is
// cancelled mid-drag.
func TestNodeEditorCutWiresEscape(t *testing.T) {
	g, _, _, tr := nodeEditorCutSample(t, true)
	tr.Press(ui.Point{X: 310, Y: 40}, ui.Shift|ui.Alt)
	tr.MoveTo(ui.Point{X: 310, Y: 220})
	tr.Key(0, ui.KeyEscape)
	tr.Release(ui.Point{X: 310, Y: 220})
	tr.Frame()
	if g.EdgeCount() != 1 {
		t.Fatalf("Escape still cut the wire: %d edges left", g.EdgeCount())
	}
}

// TestNodeEditorCutWiresReadOnly refuses the gesture on a read-only canvas.
func TestNodeEditorCutWiresReadOnly(t *testing.T) {
	g, r := nodeEditorSample(t)
	src, _ := g.PortByKey(1, "out")
	dst, _ := g.PortByKey(3, "in")
	if _, check := g.AddEdge(r, src.ID, dst.ID); !check.Allowed {
		t.Fatalf("setup edge: %s", check.Message)
	}
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: st, AccessibleName: "Graph",
			Behavior: NodeEditorBehavior{CutWires: true, ReadOnly: true},
		})
	}, 600, 400)
	tr.Frame()
	tr.Press(ui.Point{X: 310, Y: 40}, ui.Shift|ui.Alt)
	tr.MoveTo(ui.Point{X: 310, Y: 220})
	tr.Release(ui.Point{X: 310, Y: 220})
	tr.Frame()
	if g.EdgeCount() != 1 {
		t.Fatalf("read-only cut removed the wire: %d edges left", g.EdgeCount())
	}
}

// TestPathCrossesLine covers the geometry behind the gesture: a line through
// the middle of the wire cuts it, a line beside it does not.
func TestPathCrossesLine(t *testing.T) {
	p := graph.Path{graph.CubicBetween(graph.Pt(100, 100), graph.Pt(300, 100))}
	if !pathCrossesLine(p, graph.Pt(200, 0), graph.Pt(200, 200)) {
		t.Fatal("line through the wire did not cross")
	}
	if pathCrossesLine(p, graph.Pt(200, 300), graph.Pt(200, 400)) {
		t.Fatal("line below the wire crossed it")
	}
	// A nearly vertical wire and a horizontal cut: the shapes of a dense graph
	// rather than the demo's left-to-right curve.
	q := graph.Path{graph.CubicBetween(graph.Pt(100, 50), graph.Pt(100, 350))}
	if !pathCrossesLine(q, graph.Pt(0, 200), graph.Pt(200, 200)) {
		t.Fatal("horizontal line did not cross the vertical wire")
	}
}
