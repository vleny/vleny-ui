package graph

import (
	"bytes"
	"encoding/json"
	"testing"
)

func testRegistry() *Registry {
	r := NewRegistry()
	r.RegisterType(DataType{ID: "number", Name: "Number"})
	r.RegisterType(DataType{ID: "string", Name: "String"})
	r.RegisterConversion(Conversion{From: "number", To: "string", Explicit: true})
	r.RegisterNode(NodeType{
		ID: "source", Name: "Source", Version: 1, Size: Sz(180, 80),
		Outputs: []PortSpec{{Key: "out", Name: "Out", DataType: "number"}},
	})
	r.RegisterNode(NodeType{
		ID: "add", Name: "Add", Version: 1, Size: Sz(180, 100),
		Inputs: []PortSpec{
			{Key: "a", Name: "A", DataType: "number", Required: true},
			{Key: "b", Name: "B", DataType: "number"},
		},
		Outputs: []PortSpec{{Key: "sum", Name: "Sum", DataType: "number"}},
	})
	r.RegisterNode(NodeType{
		ID: "sink", Name: "Sink", Version: 1, Size: Sz(180, 80),
		Inputs: []PortSpec{{Key: "in", Name: "In", DataType: "number"}},
	})
	r.RegisterNode(NodeType{
		ID: "text", Name: "Text", Version: 1, Size: Sz(180, 80),
		Inputs: []PortSpec{{Key: "in", Name: "In", DataType: "string"}},
	})
	return r
}

func mustNode(t *testing.T, g *Graph, r *Registry, typ NodeTypeID, x, y float64) *Node {
	t.Helper()
	n, err := g.NewNode(r, typ, Pt(x, y))
	if err != nil {
		t.Fatalf("new node %s: %v", typ, err)
	}
	return n
}

func mustPort(t *testing.T, g *Graph, node NodeID, key string) *Port {
	t.Helper()
	p, ok := g.PortByKey(node, key)
	if !ok {
		t.Fatalf("node %d has no port %q", node, key)
	}
	return p
}

func mustEdge(t *testing.T, g *Graph, r *Registry, a, b PortID) *Edge {
	t.Helper()
	e, check := g.AddEdge(r, a, b)
	if !check.Allowed {
		t.Fatalf("add edge: %s", check.Message)
	}
	return e
}

func TestRemoveNodeCascadesPortsAndEdges(t *testing.T) {
	r := testRegistry()
	g := New()
	src := mustNode(t, g, r, "source", 0, 0)
	sink := mustNode(t, g, r, "sink", 300, 0)
	out := mustPort(t, g, src.ID, "out")
	in := mustPort(t, g, sink.ID, "in")
	mustEdge(t, g, r, out.ID, in.ID)
	if g.EdgeCount() != 1 || g.PortCount() != 2 {
		t.Fatalf("setup: %d edges, %d ports", g.EdgeCount(), g.PortCount())
	}
	g.RemoveNodes([]NodeID{src.ID})
	if g.EdgeCount() != 0 {
		t.Fatalf("removing a node left %d edges", g.EdgeCount())
	}
	if g.PortCount() != 1 {
		t.Fatalf("removing a node left %d ports", g.PortCount())
	}
	if g.Node(src.ID) != nil {
		t.Fatal("removed node is still in the graph")
	}
}

func TestConnectRules(t *testing.T) {
	r := testRegistry()
	g := New()
	a := mustNode(t, g, r, "source", 0, 0)
	b := mustNode(t, g, r, "sink", 200, 0)
	c := mustNode(t, g, r, "source", 0, 200)
	outA := mustPort(t, g, a.ID, "out")
	inB := mustPort(t, g, b.ID, "in")
	outC := mustPort(t, g, c.ID, "out")

	if check := g.CheckConnect(r, inB.ID, outA.ID); check.Allowed || check.Issue != ConnectWrongDirection {
		t.Fatalf("input to output = %+v, want wrong direction", check)
	}
	if check := g.CheckConnect(r, outA.ID, outA.ID); check.Allowed || check.Issue != ConnectWrongDirection {
		t.Fatalf("output to itself = %+v, want wrong direction", check)
	}
	first := mustEdge(t, g, r, outA.ID, inB.ID)
	if check := g.CheckConnect(r, outA.ID, inB.ID); check.Allowed || check.Issue != ConnectDuplicate {
		t.Fatalf("duplicate = %+v, want duplicate", check)
	}
	if check := g.CheckConnect(r, outC.ID, inB.ID); check.Allowed || check.Issue != ConnectPortFull {
		t.Fatalf("second edge into a single input = %+v, want full", check)
	}
	_ = first

	g.UpdateRules(func(r *Rules) { r.AllowSelfLoops = true })
	self := mustNode(t, g, r, "add", 500, 0)
	if check := g.CheckConnect(r, mustPort(t, g, self.ID, "sum").ID, mustPort(t, g, self.ID, "b").ID); !check.Allowed {
		t.Fatalf("self loop with AllowSelfLoops = %+v, want allowed", check)
	}

	g2 := New()
	g2.UpdateRules(func(r *Rules) { r.Acyclic = true })
	s1 := mustNode(t, g2, r, "add", 0, 0)
	s2 := mustNode(t, g2, r, "add", 300, 0)
	mustEdge(t, g2, r, mustPort(t, g2, s1.ID, "sum").ID, mustPort(t, g2, s2.ID, "a").ID)
	back := g2.CheckConnect(r, mustPort(t, g2, s2.ID, "sum").ID, mustPort(t, g2, s1.ID, "b").ID)
	if back.Allowed || back.Issue != ConnectCycle {
		t.Fatalf("cycle = %+v, want rejected", back)
	}
	// Control case: the same edge is allowed when the policy permits cycles.
	g2.UpdateRules(func(r *Rules) { r.Acyclic = false })
	if check := g2.CheckConnect(r, mustPort(t, g2, s2.ID, "sum").ID, mustPort(t, g2, s1.ID, "b").ID); !check.Allowed {
		t.Fatalf("cycle with policy off = %+v, want allowed", check)
	}
	mustEdge(t, g2, r, mustPort(t, g2, s2.ID, "sum").ID, mustPort(t, g2, s1.ID, "b").ID)
	if !g2.HasCycle() {
		t.Fatal("a graph with a cycle reports none")
	}
}

func TestTypeConversionAndGraphRules(t *testing.T) {
	r := testRegistry()
	g := New()
	n := mustNode(t, g, r, "source", 0, 0)
	txt := mustNode(t, g, r, "text", 0, 100)
	out := mustPort(t, g, n.ID, "out")
	in := mustPort(t, g, txt.ID, "in")
	check := g.CheckConnect(r, out.ID, in.ID)
	if !check.Allowed || check.Conversion != ExplicitConversion {
		t.Fatalf("number to string = %+v, want explicit conversion", check)
	}
	g.UpdateRules(func(r *Rules) { r.RejectConversions = true })
	if check := g.CheckConnect(r, out.ID, in.ID); check.Allowed {
		t.Fatalf("conversion with RejectConversions = %+v, want rejected", check)
	}
	g.UpdateRules(func(r *Rules) { r.RejectConversions = false })
	g.UpdateRules(func(r *Rules) { r.SkipTypeCheck = true })
	if check := g.CheckConnect(r, out.ID, in.ID); !check.Allowed || check.Conversion != NoConversion {
		t.Fatalf("skip type check = %+v, want allowed", check)
	}
}

func TestHistoryUndoRedoAndMerge(t *testing.T) {
	r := testRegistry()
	g := New()
	n := mustNode(t, g, r, "source", 0, 0)
	var h History
	before := map[NodeID]Point{n.ID: n.Position}
	first := map[NodeID]Point{n.ID: Pt(10, 0)}
	second := map[NodeID]Point{n.ID: Pt(80, 40)}
	if err := h.Do(g, NewMoveNodes(before, first, "drag-1")); err != nil {
		t.Fatal(err)
	}
	if err := h.Do(g, NewMoveNodes(before, second, "drag-1")); err != nil {
		t.Fatal(err)
	}
	if undo, _ := h.Depth(); undo != 1 {
		t.Fatalf("two moves in one gesture made %d undo steps, want 1", undo)
	}
	if g.Node(n.ID).Position != second[n.ID] {
		t.Fatalf("position = %v, want %v", g.Node(n.ID).Position, second[n.ID])
	}
	if !h.Undo(g) {
		t.Fatal("undo ran nothing")
	}
	if g.Node(n.ID).Position != before[n.ID] {
		t.Fatalf("undo position = %v, want %v", g.Node(n.ID).Position, before[n.ID])
	}
	if !h.Redo(g) {
		t.Fatal("redo ran nothing")
	}
	if g.Node(n.ID).Position != second[n.ID] {
		t.Fatalf("redo position = %v, want %v", g.Node(n.ID).Position, second[n.ID])
	}

	// A different gesture is a second step.
	if err := h.Do(g, NewMoveNodes(second, map[NodeID]Point{n.ID: Pt(120, 40)}, "drag-2")); err != nil {
		t.Fatal(err)
	}
	if undo, _ := h.Depth(); undo != 2 {
		t.Fatalf("a new gesture made %d undo steps, want 2", undo)
	}
}

func TestSetNodeDataMergesGestureAndUndoes(t *testing.T) {
	r := testRegistry()
	g := New()
	n := mustNode(t, g, r, "source", 0, 0)
	var h History
	if err := h.Do(g, NewSetNodeData(g, n.ID, map[string]any{"radius": 2.0}, "radius", "Set radius")); err != nil {
		t.Fatal(err)
	}
	if err := h.Do(g, NewSetNodeData(g, n.ID, map[string]any{"radius": 6.0}, "radius", "Set radius")); err != nil {
		t.Fatal(err)
	}
	if undo, _ := h.Depth(); undo != 1 {
		t.Fatalf("two edits in one gesture made %d undo steps, want 1", undo)
	}
	if got := g.Node(n.ID).Data["radius"]; got != 6.0 {
		t.Fatalf("radius = %v, want 6", got)
	}
	if !h.Undo(g) {
		t.Fatal("undo ran nothing")
	}
	if got := g.Node(n.ID).Data["radius"]; got != nil {
		t.Fatalf("undo left radius = %v, want nil", got)
	}
	if !h.Redo(g) {
		t.Fatal("redo ran nothing")
	}
	if got := g.Node(n.ID).Data["radius"]; got != 6.0 {
		t.Fatalf("redo radius = %v, want 6", got)
	}
}

func TestRemoveNodesUndoRestoresEdges(t *testing.T) {
	r := testRegistry()
	g := New()
	a := mustNode(t, g, r, "source", 0, 0)
	b := mustNode(t, g, r, "sink", 200, 0)
	e := mustEdge(t, g, r, mustPort(t, g, a.ID, "out").ID, mustPort(t, g, b.ID, "in").ID)
	var h History
	if err := h.Do(g, NewRemoveNodes(g, []NodeID{a.ID})); err != nil {
		t.Fatal(err)
	}
	if g.EdgeCount() != 0 {
		t.Fatal("delete left an edge")
	}
	if !h.Undo(g) {
		t.Fatal("undo ran nothing")
	}
	if g.Node(a.ID) == nil || g.Edge(e.ID) == nil {
		t.Fatal("undo did not restore the node and its edge")
	}
}

func TestSerializeRoundTrip(t *testing.T) {
	r := testRegistry()
	g := New()
	g.UpdateRules(func(r *Rules) { r.Acyclic = true })
	a := mustNode(t, g, r, "source", 10, 20)
	b := mustNode(t, g, r, "add", 320, 20)
	c := mustNode(t, g, r, "sink", 640, 20)
	e1 := mustEdge(t, g, r, mustPort(t, g, a.ID, "out").ID, mustPort(t, g, b.ID, "a").ID)
	mustEdge(t, g, r, mustPort(t, g, b.ID, "sum").ID, mustPort(t, g, c.ID, "in").ID)
	a.Title = "Input"
	a.Data = map[string]any{"label": "value", "n": 3.0}
	g.AddAnnotation(&Annotation{Text: "note", Rect: RectXY(0, 200, 120, 40)})
	gr := g.GroupNodes([]NodeID{a.ID, b.ID}, "Math", r)
	if gr == nil {
		t.Fatal("group was not created")
	}
	_ = e1

	data, err := Encode(g)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := DecodeWith(data, DecodeOptions{Registry: r})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.NodeCount() != 3 || loaded.EdgeCount() != 2 {
		t.Fatalf("round trip = %d nodes, %d edges", loaded.NodeCount(), loaded.EdgeCount())
	}
	if loaded.Node(a.ID).Title != "Input" || loaded.Node(a.ID).Data["label"] != "value" {
		t.Fatalf("node data lost: %+v", loaded.Node(a.ID))
	}
	if loaded.Node(a.ID).Group != gr.ID {
		t.Fatalf("group link lost: %d != %d", loaded.Node(a.ID).Group, gr.ID)
	}
	again, err := Encode(loaded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, again) {
		t.Fatal("encoding is not deterministic across a round trip")
	}
}

func TestDecodeMigrationAndUnknownType(t *testing.T) {
	doc := `{
		"nodes": [
			{"id":1,"type":"mystery","typeVersion":4,"position":{"x":0,"y":0},"size":{"w":100,"h":60},"ports":[1],"data":{"kept":true}}
		],
		"ports": [
			{"id":1,"node":1,"key":"out","direction":2,"dataType":"number"}
		]
	}`
	loaded, err := DecodeWith([]byte(doc), DecodeOptions{Registry: testRegistry()})
	if err != nil {
		t.Fatal(err)
	}
	n := loaded.Node(1)
	if n == nil {
		t.Fatal("node was dropped")
	}
	if !n.Placeholder {
		t.Fatal("unknown node type was not marked as a placeholder")
	}
	if n.Data["kept"] != true || len(n.Ports) != 1 {
		t.Fatalf("placeholder lost data: %+v", n)
	}
	ds := loaded.Validate(testRegistry())
	found := false
	for _, d := range ds {
		if d.Code == "unknown-node-type" || d.Code == "placeholder-node" {
			found = true
		}
	}
	if !found {
		t.Fatalf("validation did not report the placeholder: %+v", ds)
	}
}

func TestNodeTypeMigration(t *testing.T) {
	r := testRegistry()
	r.RegisterNode(NodeType{ID: "legacy", Name: "Legacy", Version: 2,
		Outputs: []PortSpec{{Key: "out", DataType: "number"}},
	})
	r.RegisterMigration(NodeTypeMigration{
		Type: "legacy", From: 1, To: 2,
		Apply: func(g *Graph, n *Node) error {
			if n.Data == nil {
				n.Data = map[string]any{}
			}
			n.Data["migrated"] = true
			return nil
		},
	})
	doc := `{"schemaVersion":1,"nodes":[{"id":1,"type":"legacy","typeVersion":1,"position":{"x":0,"y":0},"ports":[1]}],"ports":[{"id":1,"node":1,"key":"out","direction":2,"dataType":"number"}]}`
	loaded, err := DecodeWith([]byte(doc), DecodeOptions{Registry: r})
	if err != nil {
		t.Fatal(err)
	}
	n := loaded.Node(1)
	if n.TypeVersion != 2 || n.Data["migrated"] != true || n.Placeholder {
		t.Fatalf("migration did not run: %+v", n)
	}
}

func TestClipboardRemapAndDangling(t *testing.T) {
	r := testRegistry()
	g := New()
	a := mustNode(t, g, r, "source", 0, 0)
	b := mustNode(t, g, r, "sink", 200, 0)
	c := mustNode(t, g, r, "sink", 400, 0)
	mustEdge(t, g, r, mustPort(t, g, a.ID, "out").ID, mustPort(t, g, b.ID, "in").ID)
	mustEdge(t, g, r, mustPort(t, g, a.ID, "out").ID, mustPort(t, g, c.ID, "in").ID)

	sel := &Selection{}
	sel.AddNode(a.ID)
	sel.AddNode(b.ID)
	cb := CopySelection(g, sel)
	if len(cb.Nodes) != 2 || len(cb.Edges) != 1 || len(cb.Dangling) != 1 {
		t.Fatalf("clipboard = %d nodes, %d edges, %d dangling", len(cb.Nodes), len(cb.Edges), len(cb.Dangling))
	}
	res, err := g.Paste(cb, Pt(1000, 0))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Nodes) != 2 || len(res.Edges) != 1 {
		t.Fatalf("paste mapped %d nodes, %d edges", len(res.Nodes), len(res.Edges))
	}
	newA := g.Node(res.Nodes[a.ID])
	if newA == nil || newA.ID == a.ID || newA.Position.X != 1000 {
		t.Fatalf("pasted node = %+v", newA)
	}
	if g.EdgeCount() != 3 {
		t.Fatalf("graph after paste has %d edges, want 3", g.EdgeCount())
	}

	raw, err := EncodeClipboard(cb)
	if err != nil {
		t.Fatal(err)
	}
	back, err := DecodeClipboard(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(back.Nodes) != 2 || len(back.Dangling) != 1 {
		t.Fatalf("clipboard round trip = %d nodes, %d dangling", len(back.Nodes), len(back.Dangling))
	}
}

func TestCollapseExpandRoundTrip(t *testing.T) {
	r := testRegistry()
	g := New()
	a := mustNode(t, g, r, "source", 0, 0)
	b := mustNode(t, g, r, "add", 300, 0)
	c := mustNode(t, g, r, "sink", 600, 0)
	e1 := mustEdge(t, g, r, mustPort(t, g, a.ID, "out").ID, mustPort(t, g, b.ID, "a").ID)
	e2 := mustEdge(t, g, r, mustPort(t, g, b.ID, "sum").ID, mustPort(t, g, c.ID, "in").ID)

	cmd, err := NewCollapseCommand(g, []NodeID{b.ID}, "Math", r)
	if err != nil {
		t.Fatal(err)
	}
	var h History
	if err := h.Do(g, cmd); err != nil {
		t.Fatal(err)
	}
	if g.NodeCount() != 3 {
		t.Fatalf("after collapse: %d nodes, want host + 2", g.NodeCount())
	}
	var host *Node
	for _, n := range g.Nodes() {
		if n.Type == SubgraphNodeType {
			host = n
		}
	}
	if host == nil || g.Subgraph(host.Subgraph) == nil {
		t.Fatalf("collapse made no subgraph host: %+v", host)
	}
	if g.EdgeCount() != 2 {
		t.Fatalf("collapse kept %d external edges, want 2", g.EdgeCount())
	}
	expand, dangling, err := NewExpandCommand(g, host.ID, r)
	if err != nil {
		t.Fatal(err)
	}
	if len(dangling) != 0 {
		t.Fatalf("expand reported dangling: %+v", dangling)
	}
	if err := h.Do(g, expand); err != nil {
		t.Fatal(err)
	}
	if g.NodeCount() != 3 || g.EdgeCount() != 2 {
		t.Fatalf("after expand: %d nodes, %d edges", g.NodeCount(), g.EdgeCount())
	}
	restored := false
	for _, n := range g.Nodes() {
		if n.Type == "add" {
			restored = true
		}
	}
	if !restored {
		t.Fatal("expand did not restore the inner add node")
	}
	// The restored topology must still run the same way.
	out := mustPort(t, g, a.ID, "out")
	var restoredAdd *Node
	for _, n := range g.Nodes() {
		if n.Type == "add" {
			restoredAdd = n
		}
	}
	if restoredAdd == nil {
		t.Fatal("restored add node is missing")
	}
	connected := false
	for _, e := range g.Edges() {
		if e.From == out.ID && portNode(g, e.To) == restoredAdd.ID {
			connected = true
		}
	}
	if !connected {
		t.Fatal("expand did not rewire the external edge to the inner input")
	}
	_ = e1
	_ = e2
}

func TestSpatialGrid(t *testing.T) {
	var g Grid[NodeID]
	if g.Cell() != 0 {
		t.Fatalf("zero grid cell = %v", g.Cell())
	}
	g = *NewGrid[NodeID](100)
	g.Insert(1, RectXY(0, 0, 50, 50))
	g.Insert(2, RectXY(400, 400, 50, 50))
	g.Insert(3, RectXY(5000, 5000, 100, 100))
	if got := len(g.Query(RectXY(0, 0, 120, 120))); got != 1 {
		t.Fatalf("query near = %d, want 1", got)
	}
	if got := len(g.Query(RectXY(0, 0, 600, 600))); got != 2 {
		t.Fatalf("query wide = %d, want 2", got)
	}
	if got := len(g.At(Pt(5050, 5050))); got != 1 {
		t.Fatalf("at far = %d, want 1", got)
	}
	g.Update(1, RectXY(1000, 0, 50, 50))
	if got := len(g.Query(RectXY(0, 0, 120, 120))); got != 0 {
		t.Fatalf("query after move = %d, want 0", got)
	}
	g.Remove(2)
	if got := len(g.Query(RectXY(0, 0, 600, 600))); got != 0 {
		t.Fatalf("query after remove = %d, want 0", got)
	}
}

func TestValidationReportsRequiredAndCycle(t *testing.T) {
	r := testRegistry()
	g := New()
	a := mustNode(t, g, r, "add", 0, 0)
	b := mustNode(t, g, r, "add", 300, 0)
	// A required input is unconnected.
	ds := g.Validate(r)
	count := 0
	for _, d := range ds {
		if d.Target.Kind == EntityPort && d.Code == "required-input" {
			count++
		}
	}
	if count < 2 {
		t.Fatalf("required-input diagnostics = %d, want at least 2", count)
	}
	// A cycle when the rule says acyclic.
	g.UpdateRules(func(r *Rules) { r.Acyclic = true })
	mustEdge(t, g, r, mustPort(t, g, a.ID, "sum").ID, mustPort(t, g, b.ID, "a").ID)
	g.UpdateRules(func(r *Rules) { r.AllowSelfLoops = true })
	g.UpdateRules(func(r *Rules) { r.Acyclic = false })
	mustEdge(t, g, r, mustPort(t, g, b.ID, "sum").ID, mustPort(t, g, a.ID, "b").ID)
	g.UpdateRules(func(r *Rules) { r.Acyclic = true })
	ds = g.Validate(r)
	found := false
	for _, d := range ds {
		if d.Code == "cycle" {
			found = true
		}
	}
	if !found {
		t.Fatalf("validation missed a cycle: %+v", ds)
	}
}

func TestEncodeRejectsBadJSON(t *testing.T) {
	if _, err := Decode([]byte(`{"schemaVersion":99}`)); err == nil {
		t.Fatal("a newer schema version was accepted")
	}
	if _, err := Decode([]byte(`not json`)); err == nil {
		t.Fatal("invalid JSON was accepted")
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(`{"schemaVersion":1}`), &raw); err != nil {
		t.Fatal(err)
	}
}

func TestDerivedIndexesStayConsistent(t *testing.T) {
	r := testRegistry()
	g := New()
	g.UpdateRules(func(r *Rules) { r.AllowSelfLoops = true })
	n := mustNode(t, g, r, "add", 0, 0)
	sum := mustPort(t, g, n.ID, "sum")
	b := mustPort(t, g, n.ID, "b")
	mustEdge(t, g, r, sum.ID, b.ID)
	if got := len(g.EdgesOfNode(n.ID)); got != 1 {
		t.Fatalf("self-loop edges = %d, want 1", got)
	}
	if got := len(g.EdgesOfPort(sum.ID)); got != 1 {
		t.Fatalf("port edges = %d, want 1", got)
	}

	other := mustNode(t, g, r, "sink", 300, 0)
	gr := g.GroupNodes([]NodeID{n.ID, other.ID}, "both", r)
	if gr == nil || len(g.Members(gr.ID)) != 2 {
		t.Fatalf("group members = %v, want both nodes", g.Members(gr.ID))
	}
	g.RemoveNodes([]NodeID{n.ID})
	if got := len(g.Members(gr.ID)); got != 1 {
		t.Fatalf("group members after removal = %d, want 1", got)
	}
	if got := len(g.EdgesOfPort(sum.ID)); got != 0 {
		t.Fatalf("removed node left %d edges on its port", got)
	}
}

func TestSetRulesAdvancesRevision(t *testing.T) {
	g := New()
	before := g.Revision()
	g.SetRules(Rules{Acyclic: true})
	if g.Revision() <= before {
		t.Fatal("SetRules did not advance the revision")
	}
	if !g.Rules().Acyclic {
		t.Fatal("SetRules lost the policy")
	}
}

func TestSelectionSet(t *testing.T) {
	var sel Selection
	sel.AddNode(2)
	sel.AddNode(1)
	sel.AddEdge(7)
	if got := sel.NodeIDs(); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("node IDs = %v, want [1 2]", got)
	}
	sel.Nodes.Toggle(2)
	if sel.HasNode(2) || sel.Nodes.Len() != 1 {
		t.Fatalf("toggle left %v", sel.NodeIDs())
	}
	clone := sel.Clone()
	clone.Clear()
	if !sel.HasNode(1) || clone.Count() != 0 {
		t.Fatal("Clone shared state with the original")
	}
}

func TestDecodeKeepsLargeIDs(t *testing.T) {
	g := New()
	const big = NodeID(1 << 60)
	if err := g.InsertNode(&Node{ID: big, Type: "x"}); err != nil {
		t.Fatal(err)
	}
	data, err := Encode(g)
	if err != nil {
		t.Fatal(err)
	}
	back, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if back.Node(big) == nil {
		t.Fatalf("large node ID %d was lost in the round trip", big)
	}
}

func TestRemoveFanOutNodeDropsEveryEdge(t *testing.T) {
	r := testRegistry()
	g := New()
	src := mustNode(t, g, r, "add", 0, 0)
	sum := mustPort(t, g, src.ID, "sum")
	var sinks []*Node
	for i := 0; i < 4; i++ {
		n := mustNode(t, g, r, "sink", 300, float64(i)*120)
		sinks = append(sinks, n)
		mustEdge(t, g, r, sum.ID, mustPort(t, g, n.ID, "in").ID)
	}
	if got := g.EdgeCount(); got != 4 {
		t.Fatalf("setup edges = %d, want 4", got)
	}
	g.RemoveNodes([]NodeID{src.ID})
	if got := g.EdgeCount(); got != 0 {
		t.Fatalf("fan-out removal left %d edges", got)
	}
	if got := len(g.EdgeIDsOfPort(sum.ID)); got != 0 {
		t.Fatalf("port index still lists %d edges", got)
	}
	_ = sinks
}

func TestUndoRestoresGroupMembershipIndex(t *testing.T) {
	r := testRegistry()
	g := New()
	a := mustNode(t, g, r, "source", 0, 0)
	b := mustNode(t, g, r, "sink", 300, 0)
	gr := g.GroupNodes([]NodeID{a.ID, b.ID}, "both", r)
	if gr == nil {
		t.Fatal("group not created")
	}
	cmd := NewRemoveNodes(g, []NodeID{a.ID})
	if err := cmd.Apply(g); err != nil {
		t.Fatal(err)
	}
	if got := len(g.Members(gr.ID)); got != 1 {
		t.Fatalf("members after delete = %d, want 1", got)
	}
	cmd.Revert(g)
	if got := len(g.Members(gr.ID)); got != 2 {
		t.Fatalf("members after undo = %d, want 2", got)
	}
}

func TestUndoRestoresBundleMembership(t *testing.T) {
	r := testRegistry()
	g := New()
	a := mustNode(t, g, r, "source", 0, 0)
	b := mustNode(t, g, r, "sink", 300, 0)
	c := mustNode(t, g, r, "sink", 300, 200)
	e1 := mustEdge(t, g, r, mustPort(t, g, a.ID, "out").ID, mustPort(t, g, b.ID, "in").ID)
	e2 := mustEdge(t, g, r, mustPort(t, g, a.ID, "out").ID, mustPort(t, g, c.ID, "in").ID)
	tie := g.BundleEdges(Pt(120, 60), []EdgeID{e1.ID, e2.ID}, "bus")
	if tie == nil {
		t.Fatal("tie not created")
	}
	cmd := NewRemoveEdges(g, []EdgeID{e1.ID})
	if err := cmd.Apply(g); err != nil {
		t.Fatal(err)
	}
	if got := g.Bundle(tie.ID); got == nil || len(got.Edges) != 1 || got.Edges[0] != e2.ID {
		t.Fatalf("tie after removing one edge = %+v", got)
	}
	cmd.Revert(g)
	if got := g.Bundle(tie.ID); got == nil || len(got.Edges) != 2 {
		t.Fatalf("tie after undo = %+v", got)
	}
}

func TestUndoRestoresSingleMemberBundle(t *testing.T) {
	r := testRegistry()
	g := New()
	a := mustNode(t, g, r, "source", 0, 0)
	b := mustNode(t, g, r, "sink", 300, 0)
	e := mustEdge(t, g, r, mustPort(t, g, a.ID, "out").ID, mustPort(t, g, b.ID, "in").ID)
	tie := g.BundleEdges(Pt(120, 60), []EdgeID{e.ID}, "only")
	cmd := NewRemoveEdges(g, []EdgeID{e.ID})
	if err := cmd.Apply(g); err != nil {
		t.Fatal(err)
	}
	if g.Bundle(tie.ID) != nil {
		t.Fatal("single-member tie survived its edge removal")
	}
	cmd.Revert(g)
	if got := g.Bundle(tie.ID); got == nil || len(got.Edges) != 1 {
		t.Fatalf("tie after undo = %+v", got)
	}
}

func TestValidateNilRegistrySkipsTypeSystem(t *testing.T) {
	r := testRegistry()
	g := New()
	a := mustNode(t, g, r, "source", 0, 0)
	b := mustNode(t, g, r, "text", 300, 0)
	if e, check := g.AddEdge(nil, mustPort(t, g, a.ID, "out").ID, mustPort(t, g, b.ID, "in").ID); !check.Allowed {
		t.Fatalf("nil registry rejected a connection: %s", check.Message)
	} else if e == nil {
		t.Fatal("nil registry returned no edge")
	}
	for _, d := range g.Validate(nil) {
		if d.Code == "unknown-node-type" || d.Code == "type-mismatch" {
			t.Fatalf("nil registry produced %s: %s", d.Code, d.Message)
		}
	}
}

func TestDecodeRejectsNull(t *testing.T) {
	for _, data := range [][]byte{nil, []byte("null")} {
		if _, err := Decode(data); err == nil {
			t.Fatalf("Decode(%q) accepted a null document", data)
		}
	}
}

func TestCollapseFanOutSharesOneProxy(t *testing.T) {
	r := testRegistry()
	g := New()
	src := mustNode(t, g, r, "source", 0, 0)
	out := mustPort(t, g, src.ID, "out")
	for i := 0; i < 3; i++ {
		n := mustNode(t, g, r, "sink", 300, float64(i)*120)
		mustEdge(t, g, r, out.ID, mustPort(t, g, n.ID, "in").ID)
	}
	cmd, err := NewCollapseCommand(g, []NodeID{src.ID}, "fan", r)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Apply(g); err != nil {
		t.Fatal(err)
	}
	var host *Node
	for _, n := range g.Nodes() {
		if n.Type == SubgraphNodeType {
			host = n
		}
	}
	if host == nil {
		t.Fatal("collapse made no host node")
	}
	proxies := g.BoundaryPorts(host.ID)
	if len(proxies) != 1 {
		t.Fatalf("fan-out collapse made %d proxy ports, want 1", len(proxies))
	}
	if got := len(g.EdgesOfPort(proxies[0].ID)); got != 3 {
		t.Fatalf("proxy carries %d edges, want 3", got)
	}
	expand, _, err := NewExpandCommand(g, host.ID, r)
	if err != nil {
		t.Fatal(err)
	}
	if err := expand.Apply(g); err != nil {
		t.Fatal(err)
	}
	if got := g.EdgeCount(); got != 3 {
		t.Fatalf("expand left %d edges, want 3", got)
	}
}

func TestCollapsePreservesHostedSubgraph(t *testing.T) {
	r := testRegistry()
	g := New()
	host := mustNode(t, g, r, "source", 0, 0)
	inner := New()
	sub := g.AddSubgraph(&Subgraph{Name: "inner", Graph: inner})
	host.Subgraph = sub.ID

	cmd, err := NewCollapseCommand(g, []NodeID{host.ID}, "outer", r)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Apply(g); err != nil {
		t.Fatal(err)
	}
	var outer *Node
	for _, n := range g.Nodes() {
		if n.Type == SubgraphNodeType {
			outer = n
		}
	}
	if outer == nil {
		t.Fatal("collapse made no host")
	}
	expand, _, err := NewExpandCommand(g, outer.ID, r)
	if err != nil {
		t.Fatal(err)
	}
	if err := expand.Apply(g); err != nil {
		t.Fatal(err)
	}
	var restored *Node
	for _, n := range g.Nodes() {
		if n.Type == "source" {
			restored = n
		}
	}
	if restored == nil {
		t.Fatal("expanded graph lost the original node")
	}
	if restored.Subgraph == 0 || g.Subgraph(restored.Subgraph) == nil {
		t.Fatalf("hosted subgraph was not restored: node=%+v", restored)
	}
}

func TestDecodeMigratesNestedSubgraph(t *testing.T) {
	data := []byte(`{"schemaVersion":1,"subgraphs":[{"id":1,"name":"inner","graph":{"schemaVersion":0,"nodes":[]}}]}`)
	migrations := []Migration{{
		From: 0, To: 1,
		Apply: func(doc map[string]any) error {
			doc["schemaVersion"] = 1
			doc["rules"] = map[string]any{"acyclic": true}
			return nil
		},
	}}
	g, err := DecodeWith(data, DecodeOptions{Migrations: migrations})
	if err != nil {
		t.Fatal(err)
	}
	sub := g.Subgraph(1)
	if sub == nil || sub.Graph == nil {
		t.Fatal("nested subgraph was not decoded")
	}
	if !sub.Graph.Rules().Acyclic {
		t.Fatal("migration did not run on the nested subgraph")
	}
}
