package graph

import "testing"

func bundleSample(t *testing.T) (*Graph, *Registry, *Edge, *Edge) {
	t.Helper()
	r := NewRegistry()
	r.RegisterType(DataType{ID: "number", Name: "Number"})
	r.RegisterNode(NodeType{
		ID: "source", Name: "Source", Version: 1, Size: Sz(180, 80),
		Outputs: []PortSpec{{Key: "out", Name: "Out", DataType: "number", MaxConnections: MultiConnection}},
	})
	r.RegisterNode(NodeType{
		ID: "sink", Name: "Sink", Version: 1, Size: Sz(180, 80),
		Inputs: []PortSpec{{Key: "in", Name: "In", DataType: "number"}},
	})
	g := New()
	src, err := g.NewNode(r, "source", Pt(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	var edges []*Edge
	for i := 0; i < 2; i++ {
		sink, err := g.NewNode(r, "sink", Pt(320, float64(i)*120))
		if err != nil {
			t.Fatal(err)
		}
		from, _ := g.PortByKey(src.ID, "out")
		to, _ := g.PortByKey(sink.ID, "in")
		e, check := g.AddEdge(r, from.ID, to.ID)
		if !check.Allowed {
			t.Fatalf("add edge: %s", check.Message)
		}
		edges = append(edges, e)
	}
	return g, r, edges[0], edges[1]
}

func TestCubicJoinFollowsTangents(t *testing.T) {
	a, b := Pt(0, 0), Pt(200, 100)
	c := CubicJoin(a, b, Pt(1, 0), Pt(0, 1))
	if c.P0 != a || c.P3 != b {
		t.Fatalf("curve endpoints = %v %v, want %v %v", c.P0, c.P3, a, b)
	}
	if d := c.P1.Sub(a); d.Y != 0 || d.X <= 0 {
		t.Fatalf("start handle %v does not run along +x from %v", c.P1, a)
	}
	if d := b.Sub(c.P2); d.X != 0 || d.Y <= 0 {
		t.Fatalf("end handle %v does not arrive along +y at %v", c.P2, b)
	}
}

func TestPathSplitsAtSegments(t *testing.T) {
	first := CubicBetween(Pt(0, 0), Pt(100, 0))
	second := CubicBetween(Pt(100, 0), Pt(100, 100))
	p := Path{first, second}
	if got := p.At(0); got != Pt(0, 0) {
		t.Fatalf("path start = %v", got)
	}
	if got := p.At(0.25); got.Distance(first.At(0.5)) > 1e-9 {
		t.Fatalf("first quarter = %v, want %v", got, first.At(0.5))
	}
	if got := p.At(0.5); got != Pt(100, 0) {
		t.Fatalf("path joint = %v, want (100,0)", got)
	}
	if got := p.At(1); got != Pt(100, 100) {
		t.Fatalf("path end = %v", got)
	}
	r := p.Bounds()
	if r.X > 0 || r.Y > 0 || r.W < 100 || r.H < 100 {
		t.Fatalf("path bounds = %+v", r)
	}
}

func TestBundlesShareMembers(t *testing.T) {
	g, _, e1, e2 := bundleSample(t)
	first := g.BundleEdges(Pt(10, 10), []EdgeID{e1.ID}, "first")
	if first == nil {
		t.Fatal("first tie was not created")
	}
	second := g.BundleEdges(Pt(80, 40), []EdgeID{e1.ID, e2.ID, e2.ID}, "second")
	if second == nil {
		t.Fatal("second tie was not created")
	}
	if len(second.Edges) != 2 {
		t.Fatalf("second tie holds %v, want both edges once", second.Edges)
	}
	// A wire can run through several ties, so the first one keeps its member.
	if got := g.Bundle(first.ID); got == nil || len(got.Edges) != 1 || got.Edges[0] != e1.ID {
		t.Fatalf("first tie after the second = %+v, want edge %d", got, e1.ID)
	}
	g.RemoveBundle(second.ID)
	if g.Bundle(second.ID) != nil {
		t.Fatal("removed tie survived")
	}
	if len(g.Bundle(first.ID).Edges) != 1 {
		t.Fatal("removing a tie changed another tie's members")
	}
}

func TestEdgeRemovalPrunesBundles(t *testing.T) {
	g, _, e1, e2 := bundleSample(t)
	b := g.BundleEdges(Pt(10, 10), []EdgeID{e1.ID, e2.ID}, "")
	if b == nil {
		t.Fatal("tie was not created")
	}
	g.RemoveEdge(e1.ID)
	if got := g.Bundle(b.ID); got == nil || len(got.Edges) != 1 || got.Edges[0] != e2.ID {
		t.Fatalf("tie after removing one edge = %+v, want only the other edge", got)
	}
	g.RemoveEdge(e2.ID)
	if g.Bundle(b.ID) != nil {
		t.Fatal("tie on no edges survived")
	}
}

func TestBundleRoundTrip(t *testing.T) {
	g, _, e1, e2 := bundleSample(t)
	b := g.BundleEdges(Pt(120, 60), []EdgeID{e1.ID, e2.ID}, "bus")
	g.BundleEdges(Pt(220, 60), []EdgeID{e1.ID}, "pin")
	data, err := Encode(g)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if restored.BundleCount() != 2 {
		t.Fatalf("decoded %d ties, want 2", restored.BundleCount())
	}
	got := restored.Bundle(b.ID)
	if got == nil {
		t.Fatal("decoded tie is missing")
	}
	if got.At != Pt(120, 60) || got.Title != "bus" || len(got.Edges) != 2 {
		t.Fatalf("decoded tie = %+v", got)
	}
}

func TestClipboardCarriesBundles(t *testing.T) {
	g, _, e1, e2 := bundleSample(t)
	b := g.BundleEdges(Pt(120, 60), []EdgeID{e1.ID, e2.ID}, "bus")
	sel := &Selection{}
	for _, n := range g.SortedNodes() {
		sel.AddNode(n.ID)
	}
	cb := CopySelection(g, sel)
	if len(cb.Bundles) != 1 {
		t.Fatalf("clipboard holds %d ties, want 1", len(cb.Bundles))
	}
	res, err := g.Paste(cb, Pt(1000, 0))
	if err != nil {
		t.Fatal(err)
	}
	mapped, ok := res.Bundles[b.ID]
	if !ok {
		t.Fatal("paste did not remap the tie")
	}
	got := g.Bundle(mapped)
	if got == nil || got.At != Pt(1120, 60) || got.Title != "bus" || len(got.Edges) != 2 {
		t.Fatalf("pasted tie = %+v, want both wires at the offset anchor", got)
	}
	for _, id := range got.Edges {
		if g.Edge(id) == nil {
			t.Fatalf("pasted tie holds missing edge %d", id)
		}
	}

	raw, err := EncodeClipboard(cb)
	if err != nil {
		t.Fatal(err)
	}
	back, err := DecodeClipboard(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(back.Bundles) != 1 {
		t.Fatalf("clipboard round trip holds %d ties, want 1", len(back.Bundles))
	}

	// Copying only one endpoint leaves the wires dangling, so the tie must
	// not come along with a member it cannot carry.
	partial := &Selection{}
	for _, n := range g.SortedNodes() {
		partial.AddNode(n.ID)
		break
	}
	if got := CopySelection(g, partial).Bundles; len(got) != 0 {
		t.Fatalf("partial copy carried %d ties", len(got))
	}
}

func TestEmptyBundleRoundTrip(t *testing.T) {
	g := New()
	b := g.AddBundle(&Bundle{At: Pt(10, 20), Title: "empty"})
	if b == nil {
		t.Fatal("empty bundle was refused")
	}
	data, err := Encode(g)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := back.Bundle(b.ID); got == nil || got.Title != "empty" || len(got.Edges) != 0 {
		t.Fatalf("empty bundle round trip = %+v", got)
	}
}
