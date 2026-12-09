package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

func nodeEditorBenchGraph(b *testing.B, nodes, edges int) (*graph.Graph, *graph.Registry) {
	b.Helper()
	r := graph.NewRegistry()
	r.RegisterType(graph.DataType{ID: "number", Name: "Number"})
	r.RegisterNode(graph.NodeType{
		ID: "bench", Name: "Bench", Version: 1,
		Inputs:  []graph.PortSpec{{Key: "in", Name: "In", DataType: "number"}},
		Outputs: []graph.PortSpec{{Key: "out", Name: "Out", DataType: "number"}},
	})
	g := graph.New()
	for i := 0; i < nodes; i++ {
		pos := graph.Pt(float64(i%40)*200, float64(i/40)*120)
		if _, err := g.NewNode(r, "bench", pos); err != nil {
			b.Fatal(err)
		}
	}
	ids := make([]graph.NodeID, 0, g.NodeCount())
	for id := range g.Nodes() {
		ids = append(ids, id)
	}
	for i := 0; i < edges && i+1 < len(ids); i++ {
		from, ok := g.PortByKey(ids[i], "out")
		if !ok {
			continue
		}
		to, ok := g.PortByKey(ids[i+1], "in")
		if !ok {
			continue
		}
		if _, check := g.AddEdge(r, from.ID, to.ID); !check.Allowed {
			b.Fatalf("edge %d: %s", i, check.Message)
		}
	}
	return g, r
}

func benchmarkNodeEditorPan(b *testing.B, nodes, edges int) {
	g, r := nodeEditorBenchGraph(b, nodes, edges)
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph"})
	}, 1280, 800)
	tr.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		delta := float64(i%2*2 - 1)
		st.View = st.View.PanBy(graph.Pt(delta, delta))
		st.Invalidate()
		tr.Frame()
	}
}

func BenchmarkNodeEditorPan500(b *testing.B)  { benchmarkNodeEditorPan(b, 500, 500) }
func BenchmarkNodeEditorPan5000(b *testing.B) { benchmarkNodeEditorPan(b, 5000, 1000) }
func BenchmarkNodeEditorZoom5000(b *testing.B) {
	g, r := nodeEditorBenchGraph(b, 5000, 1000)
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph"})
	}, 1280, 800)
	tr.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		z := 1 + 0.01*float64(i%20)
		st.View = st.View.ZoomAt(graph.Pt(400, 300), z/st.View.Normalized().Zoom, float64(nodeZoomMin), float64(nodeZoomMax))
		st.Invalidate()
		tr.Frame()
	}
}
