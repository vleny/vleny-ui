package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeEditorStepSample connects source -> sink and returns the state with the
// step edge style.
func nodeEditorStepSample(t *testing.T) (*graph.Graph, *graph.Registry, *graph.Edge, *NodeEditorState) {
	t.Helper()
	g, r := nodeEditorSample(t)
	src, _ := g.PortByKey(1, "out")
	dst, _ := g.PortByKey(3, "in")
	e, check := g.AddEdge(r, src.ID, dst.ID)
	if !check.Allowed {
		t.Fatalf("setup edge: %s", check.Message)
	}
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: st, AccessibleName: "Graph",
			Behavior: NodeEditorBehavior{EdgeStyle: NodeEditorEdgeStep},
		})
	}, 600, 400)
	tr.Frame()
	return g, r, e, st
}

// TestNodeEditorEdgeStepRoutesRightAngles checks the wire leaves horizontally,
// turns once at the target's X, and enters horizontally.
func TestNodeEditorEdgeStepRoutesRightAngles(t *testing.T) {
	_, _, e, st := nodeEditorStepSample(t)
	// Move the sink off the source's row: aligned ports collapse the step
	// into one straight run, which the next test covers.
	st.active.SetNodePosition(3, graph.Pt(360, 200))
	st.RefreshGeometry()
	path := st.proj.paths[e.ID]
	if len(path) != 2 {
		t.Fatalf("step route has %d segments, want 2", len(path))
	}
	if path[0].P0.Y != path[0].P3.Y {
		t.Fatalf("first segment is not horizontal: %+v", path[0])
	}
	if path[1].P0.X != path[1].P3.X {
		t.Fatalf("second segment is not vertical: %+v", path[1])
	}
	if path[1].P3 != path[0].P0.Add(graph.Point{X: path[1].P3.X - path[0].P0.X, Y: path[1].P3.Y - path[0].P0.Y}) {
		t.Fatal("route does not end at the target port")
	}
}

// TestNodeEditorEdgeStepAlignedIsOneSegment keeps a wire whose ports share a
// row as a single straight run, with no pointless riser.
func TestNodeEditorEdgeStepAlignedIsOneSegment(t *testing.T) {
	_, _, e, st := nodeEditorStepSample(t)
	st.active.SetNodePosition(3, graph.Pt(360, 80))
	st.RefreshGeometry()
	path := st.proj.paths[e.ID]
	for _, c := range path {
		if c.P0.Y != c.P3.Y {
			t.Fatalf("aligned route bent through %+v", c)
		}
	}
}

// TestNodeEditorEdgeStepFollowsWaypoints routes every leg between ports and
// waypoints as right angles.
func TestNodeEditorEdgeStepFollowsWaypoints(t *testing.T) {
	_, _, e, st := nodeEditorStepSample(t)
	e.Points = []graph.Point{graph.Pt(300, 260)}
	st.RefreshGeometry()
	path := st.proj.paths[e.ID]
	if len(path) < 2 {
		t.Fatalf("waypoint edge routed %d segments, want at least 2", len(path))
	}
	for i, c := range path {
		horizontal := c.P0.Y == c.P3.Y
		vertical := c.P0.X == c.P3.X
		if !horizontal && !vertical {
			t.Fatalf("segment %d is not axis-aligned: %+v", i, c)
		}
	}
	last := path[len(path)-1]
	if last.P3 != graph.Pt(360, 120) {
		t.Fatalf("route ends at %v, want the input port", last.P3)
	}
}

// TestStepPathStaysAxisAligned covers the helper directly: a backwards leg
// still leaves horizontally and arrives horizontally.
func TestStepPathStaysAxisAligned(t *testing.T) {
	path := stepPath(graph.Pt(300, 40), graph.Pt(100, 200))
	if len(path) != 2 {
		t.Fatalf("backwards step has %d segments, want 2", len(path))
	}
	if path[0].P0.Y != path[0].P3.Y || path[1].P0.X != path[1].P3.X {
		t.Fatalf("backwards step is not axis-aligned: %+v", path)
	}
	if got := stepPath(graph.Pt(100, 100), graph.Pt(200, 100)); len(got) != 1 {
		t.Fatalf("aligned step has %d segments, want 1", len(got))
	}
}
