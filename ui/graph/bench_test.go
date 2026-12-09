package graph_test

import (
	"fmt"
	"testing"

	"github.com/vleny/vleny-ui/ui/graph"
)

func benchGraph(b *testing.B, nodes, edges int) (*graph.Graph, *graph.Registry) {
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
		pos := graph.Pt(float64(i%50)*220, float64(i/50)*140)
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

func BenchmarkGraphEncode5000(b *testing.B) {
	g, _ := benchGraph(b, 5000, 1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := graph.Encode(g); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGraphDecode5000(b *testing.B) {
	g, _ := benchGraph(b, 5000, 1000)
	data, err := graph.Encode(g)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := graph.Decode(data); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGraphMoveAndUndo5000(b *testing.B) {
	g, _ := benchGraph(b, 5000, 1000)
	ids := make([]graph.NodeID, 0, g.NodeCount())
	for id := range g.Nodes() {
		ids = append(ids, id)
	}
	h := &graph.History{}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		batch := fmt.Sprintf("batch-%d", i)
		for step := 0; step < 10; step++ {
			before := make(map[graph.NodeID]graph.Point, len(ids))
			after := make(map[graph.NodeID]graph.Point, len(ids))
			for _, id := range ids {
				n := g.Node(id)
				before[id] = n.Position
				after[id] = n.Position.Add(graph.Pt(1, 1))
			}
			gesture := fmt.Sprintf("%s-%d", batch, step)
			if err := h.Do(g, graph.NewMoveNodes(before, after, gesture)); err != nil {
				b.Fatal(err)
			}
		}
		for step := 0; step < 10; step++ {
			if !h.Undo(g) {
				b.Fatal("undo stack empty")
			}
		}
	}
}

func BenchmarkGraphValidate5000(b *testing.B) {
	g, r := benchGraph(b, 5000, 1000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = g.Validate(r)
	}
}
