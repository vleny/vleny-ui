package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

func nodeEditorConnect(t *testing.T, g *graph.Graph, r *graph.Registry, from, to *graph.Port, label string) *graph.Edge {
	t.Helper()
	if from == nil || to == nil {
		t.Fatal("edge endpoints missing")
	}
	e, check := g.AddEdge(r, from.ID, to.ID)
	if !check.Allowed {
		t.Fatalf("add edge: %s", check.Message)
	}
	e.Label = label
	return e
}

// nodeEditorEdgeSample adds two source-to-sink pairs so a test can tell an
// edge visited once per pass from one skipped or duplicated.
func nodeEditorEdgeSample(t *testing.T) (*graph.Graph, *graph.Registry, *graph.Edge, *graph.Edge) {
	t.Helper()
	g, r := nodeEditorSample(t)
	src1, _ := g.PortByKey(1, "out")
	dst1, _ := g.PortByKey(3, "in")
	e1 := nodeEditorConnect(t, g, r, src1, dst1, "first")

	src2, err := g.NewNode(r, "source", graph.Pt(80, 260))
	if err != nil {
		t.Fatal(err)
	}
	dst2, err := g.NewNode(r, "sink", graph.Pt(360, 260))
	if err != nil {
		t.Fatal(err)
	}
	srcPort, _ := g.PortByKey(src2.ID, "out")
	dstPort, _ := g.PortByKey(dst2.ID, "in")
	e2 := nodeEditorConnect(t, g, r, srcPort, dstPort, "second")
	return g, r, e1, e2
}

func TestNodeEditorEdgeHookPerEdge(t *testing.T) {
	g, r, e1, e2 := nodeEditorEdgeSample(t)

	var views []EdgeView
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: NewNodeEditorState(), AccessibleName: "Graph", Style: NodeEditorStyle{EdgeRenderer: func(_ *ui.Painter, v EdgeView) { views = append(views, v) }}})
	}, 600, 400)
	tr.Frame()

	per := map[graph.EdgeID]int{}
	labels := map[graph.EdgeID]string{}
	for _, v := range views {
		if v.Edge == nil {
			t.Fatal("edge view has no edge")
		}
		per[v.Edge.ID]++
		labels[v.Edge.ID] = v.Label
	}
	if per[e1.ID] == 0 || per[e2.ID] == 0 {
		t.Fatalf("visible edges visited unevenly: %v", per)
	}
	if per[e1.ID] != per[e2.ID] {
		t.Fatalf("edges visited different times per pass: %v", per)
	}
	if labels[e1.ID] != "first" || labels[e2.ID] != "second" {
		t.Fatalf("edge labels = %v, want the graph's own labels", labels)
	}
}

func TestNodeEditorEdgeViewFields(t *testing.T) {
	g, r, e1, _ := nodeEditorEdgeSample(t)

	var views []EdgeView
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: NewNodeEditorState(), AccessibleName: "Graph", Style: NodeEditorStyle{EdgeRenderer: func(_ *ui.Painter, v EdgeView) {
			if v.Edge == e1 {
				views = append(views, v)
			}
		}}})
	}, 600, 400)
	tr.Frame()

	if len(views) == 0 {
		t.Fatal("edge renderer never saw the edge")
	}
	v := views[0]
	if v.From == nil || v.To == nil || v.FromNode == nil || v.ToNode == nil {
		t.Fatalf("edge view is missing endpoints: %+v", v)
	}
	if v.Zoom != 1 {
		t.Fatalf("zoom = %v, want 1", v.Zoom)
	}
	if v.Width != float32(nodeEdgeWidth) {
		t.Fatalf("width = %v, want %v", v.Width, float32(nodeEdgeWidth))
	}
	if v.Selected || v.Hovered || v.Active || v.Disabled {
		t.Fatalf("fresh edge view has state set: %+v", v)
	}
}

func TestNodeEditorEdgeLabelHook(t *testing.T) {
	g, r := nodeEditorSample(t)
	src, _ := g.PortByKey(1, "out")
	dst, _ := g.PortByKey(3, "in")
	nodeEditorConnect(t, g, r, src, dst, "amount")

	var views []EdgeView
	labelCalls := 0
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: NewNodeEditorState(), AccessibleName: "Graph", Style: NodeEditorStyle{EdgeRenderer: func(_ *ui.Painter, v EdgeView) { views = append(views, v) }, EdgeLabel: func(v EdgeView) string {
			labelCalls++
			return "value " + v.Label
		}}})
	}, 600, 400)
	tr.Frame()

	if len(views) == 0 {
		t.Fatal("edge renderer never ran")
	}
	if labelCalls != len(views) {
		t.Fatalf("label hook ran %d times for %d renderer calls", labelCalls, len(views))
	}
	for _, v := range views {
		if v.Label != "value amount" {
			t.Fatalf("renderer label = %q, want the hook's result", v.Label)
		}
	}
}

func TestNodeEditorEdgeLabelEmpty(t *testing.T) {
	g, r := nodeEditorSample(t)
	src, _ := g.PortByKey(1, "out")
	dst, _ := g.PortByKey(3, "in")
	nodeEditorConnect(t, g, r, src, dst, "")

	var views []EdgeView
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: NewNodeEditorState(), AccessibleName: "Graph", Style: NodeEditorStyle{EdgeRenderer: func(_ *ui.Painter, v EdgeView) { views = append(views, v) }}})
	}, 600, 400)
	tr.Frame()
	if len(views) == 0 || views[0].Label != "" {
		t.Fatalf("renderer views = %+v, want one with an empty label", views)
	}

	// A label hook that resolves to "" is allowed and draws nothing.
	views = views[:0]
	hookCalls := 0
	tr = ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: NewNodeEditorState(), AccessibleName: "Graph", Style: NodeEditorStyle{EdgeRenderer: func(_ *ui.Painter, v EdgeView) { views = append(views, v) }, EdgeLabel: func(EdgeView) string { hookCalls++; return "" }}})
	}, 600, 400)
	tr.Frame()
	if hookCalls == 0 {
		t.Fatal("empty label hook was never called")
	}
	for _, v := range views {
		if v.Label != "" {
			t.Fatalf("renderer label = %q, want empty", v.Label)
		}
	}
}

func TestNodeEditorEdgeLabelLOD(t *testing.T) {
	g, r := nodeEditorSample(t)
	src, _ := g.PortByKey(1, "out")
	dst, _ := g.PortByKey(3, "in")
	nodeEditorConnect(t, g, r, src, dst, "amount")
	st := NewNodeEditorState()

	calls := 0
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Style: NodeEditorStyle{EdgeLabel: func(EdgeView) string { calls++; return "amount" }}})
	}, 600, 400)
	tr.Frame()
	if calls == 0 {
		t.Fatal("label hook was not called at full zoom")
	}

	calls = 0
	st.ZoomTo(0.2)
	tr.Frame()
	if zoom := st.View.Normalized().Zoom; zoom > 0.21 {
		t.Fatalf("zoom = %v, want 0.2", zoom)
	}
	if calls != 0 {
		t.Fatalf("label hook ran %d times below the edge LOD", calls)
	}
	// The edge stays in view; only the LOD skips its label.
	if ids := st.proj.edgeGrid.Query(st.View.Visible(st.size)); len(ids) == 0 {
		t.Fatal("edge was culled, so the LOD check proved nothing")
	}
}

func TestNodeEditorEdgeViewSelectionSemantics(t *testing.T) {
	g, r := nodeEditorSample(t)
	src, _ := g.PortByKey(1, "out")
	dst, _ := g.PortByKey(3, "in")
	e := nodeEditorConnect(t, g, r, src, dst, "amount")
	st := NewNodeEditorState()

	var views []EdgeView
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Style: NodeEditorStyle{EdgeRenderer: func(_ *ui.Painter, v EdgeView) { views = append(views, v) }}})
	}, 600, 400)
	// The first frame binds the graph and clears any selection made before it.
	tr.Frame()
	st.Selection.AddEdge(e.ID)
	// The selection changed behind the editor's back, so ask it to repaint:
	// MyGo 1.0 paints only what changed, not every frame.
	st.Invalidate()
	views = views[:0]
	tr.Frame()

	if len(views) == 0 {
		t.Fatal("edge renderer never ran")
	}
	for _, v := range views {
		if !v.Selected {
			t.Fatal("selected edge view did not report Selected")
		}
		if v.Color != st.tk.Accent {
			t.Fatal("selected edge view did not carry the accent color")
		}
		if v.Width != 2.6 {
			t.Fatalf("selected edge width = %v, want 2.6", v.Width)
		}
	}
}
