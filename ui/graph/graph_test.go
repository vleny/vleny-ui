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
	if len(g.Edges) != 1 || len(g.Ports) != 2 {
		t.Fatalf("setup: %d edges, %d ports", len(g.Edges), len(g.Ports))
	}
	g.RemoveNodes([]NodeID{src.ID})
	if len(g.Edges) != 0 {
		t.Fatalf("removing a node left %d edges", len(g.Edges))
	}
	if len(g.Ports) != 1 {
		t.Fatalf("removing a node left %d ports", len(g.Ports))
	}
	if _, ok := g.Nodes[src.ID]; ok {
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

	g.Rules.AllowSelfLoops = true
	self := mustNode(t, g, r, "add", 500, 0)
	if check := g.CheckConnect(r, mustPort(t, g, self.ID, "sum").ID, mustPort(t, g, self.ID, "b").ID); !check.Allowed {
		t.Fatalf("self loop with AllowSelfLoops = %+v, want allowed", check)
	}

	g2 := New()
	g2.Rules.Acyclic = true
	s1 := mustNode(t, g2, r, "add", 0, 0)
	s2 := mustNode(t, g2, r, "add", 300, 0)
	mustEdge(t, g2, r, mustPort(t, g2, s1.ID, "sum").ID, mustPort(t, g2, s2.ID, "a").ID)
	back := g2.CheckConnect(r, mustPort(t, g2, s2.ID, "sum").ID, mustPort(t, g2, s1.ID, "b").ID)
	if back.Allowed || back.Issue != ConnectCycle {
		t.Fatalf("cycle = %+v, want rejected", back)
	}
	// Control case: the same edge is allowed when the policy permits cycles.
	g2.Rules.Acyclic = false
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
	g.Rules.RejectConversions = true
	if check := g.CheckConnect(r, out.ID, in.ID); check.Allowed {
		t.Fatalf("conversion with RejectConversions = %+v, want rejected", check)
	}
	g.Rules.RejectConversions = false
	g.Rules.SkipTypeCheck = true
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
	if g.Nodes[n.ID].Position != second[n.ID] {
		t.Fatalf("position = %v, want %v", g.Nodes[n.ID].Position, second[n.ID])
	}
	if !h.Undo(g) {
		t.Fatal("undo ran nothing")
	}
	if g.Nodes[n.ID].Position != before[n.ID] {
		t.Fatalf("undo position = %v, want %v", g.Nodes[n.ID].Position, before[n.ID])
	}
	if !h.Redo(g) {
		t.Fatal("redo ran nothing")
	}
	if g.Nodes[n.ID].Position != second[n.ID] {
		t.Fatalf("redo position = %v, want %v", g.Nodes[n.ID].Position, second[n.ID])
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
	if got := g.Nodes[n.ID].Data["radius"]; got != 6.0 {
		t.Fatalf("radius = %v, want 6", got)
	}
	if !h.Undo(g) {
		t.Fatal("undo ran nothing")
	}
	if got := g.Nodes[n.ID].Data["radius"]; got != nil {
		t.Fatalf("undo left radius = %v, want nil", got)
	}
	if !h.Redo(g) {
		t.Fatal("redo ran nothing")
	}
	if got := g.Nodes[n.ID].Data["radius"]; got != 6.0 {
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
	if len(g.Edges) != 0 {
		t.Fatal("delete left an edge")
	}
	if !h.Undo(g) {
		t.Fatal("undo ran nothing")
	}
	if g.Nodes[a.ID] == nil || g.Edges[e.ID] == nil {
		t.Fatal("undo did not restore the node and its edge")
	}
}

func TestSerializeRoundTrip(t *testing.T) {
	r := testRegistry()
	g := New()
	g.Rules.Acyclic = true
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
	if len(loaded.Nodes) != 3 || len(loaded.Edges) != 2 {
		t.Fatalf("round trip = %d nodes, %d edges", len(loaded.Nodes), len(loaded.Edges))
	}
	if loaded.Nodes[a.ID].Title != "Input" || loaded.Nodes[a.ID].Data["label"] != "value" {
		t.Fatalf("node data lost: %+v", loaded.Nodes[a.ID])
	}
	if loaded.Nodes[a.ID].Group != gr.ID {
		t.Fatalf("group link lost: %d != %d", loaded.Nodes[a.ID].Group, gr.ID)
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
	n := loaded.Nodes[1]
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
	n := loaded.Nodes[1]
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
	res, err := g.Paste(cb, Pt(1000, 0), r)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Nodes) != 2 || len(res.Edges) != 1 {
		t.Fatalf("paste mapped %d nodes, %d edges", len(res.Nodes), len(res.Edges))
	}
	newA := g.Nodes[res.Nodes[a.ID]]
	if newA == nil || newA.ID == a.ID || newA.Position.X != 1000 {
		t.Fatalf("pasted node = %+v", newA)
	}
	if len(g.Edges) != 3 {
		t.Fatalf("graph after paste has %d edges, want 3", len(g.Edges))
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
	if len(g.Nodes) != 3 {
		t.Fatalf("after collapse: %d nodes, want host + 2", len(g.Nodes))
	}
	var host *Node
	for _, n := range g.Nodes {
		if n.Type == SubgraphNodeType {
			host = n
		}
	}
	if host == nil || g.Subgraphs[host.Subgraph] == nil {
		t.Fatalf("collapse made no subgraph host: %+v", host)
	}
	if len(g.Edges) != 2 {
		t.Fatalf("collapse kept %d external edges, want 2", len(g.Edges))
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
	if len(g.Nodes) != 3 || len(g.Edges) != 2 {
		t.Fatalf("after expand: %d nodes, %d edges", len(g.Nodes), len(g.Edges))
	}
	restored := false
	for _, n := range g.Nodes {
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
	for _, n := range g.Nodes {
		if n.Type == "add" {
			restoredAdd = n
		}
	}
	if restoredAdd == nil {
		t.Fatal("restored add node is missing")
	}
	connected := false
	for _, e := range g.Edges {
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
	g.Rules.Acyclic = true
	mustEdge(t, g, r, mustPort(t, g, a.ID, "sum").ID, mustPort(t, g, b.ID, "a").ID)
	g.Rules.AllowSelfLoops = true
	g.Rules.Acyclic = false
	mustEdge(t, g, r, mustPort(t, g, b.ID, "sum").ID, mustPort(t, g, a.ID, "b").ID)
	g.Rules.Acyclic = true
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
