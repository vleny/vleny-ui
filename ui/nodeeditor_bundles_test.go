package vlenyui

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeEditorBundleSample makes a source wired to two sinks: two edges whose
// curves a test can tell apart.
func nodeEditorBundleSample(t *testing.T) (*graph.Graph, *graph.Registry, *graph.Edge, *graph.Edge) {
	t.Helper()
	g, r := nodeEditorSample(t)
	second, err := g.NewNode(r, "sink", graph.Pt(360, 240))
	if err != nil {
		t.Fatal(err)
	}
	src, _ := g.PortByKey(1, "out")
	dst1, _ := g.PortByKey(3, "in")
	dst2, _ := g.PortByKey(second.ID, "in")
	e1 := nodeEditorConnect(t, g, r, src, dst1, "")
	e2 := nodeEditorConnect(t, g, r, src, dst2, "")
	return g, r, e1, e2
}

// nodeEditorThirdWire adds one more sink to the bundle sample's source.
func nodeEditorThirdWire(t *testing.T, g *graph.Graph, r *graph.Registry) *graph.Edge {
	t.Helper()
	third, err := g.NewNode(r, "sink", graph.Pt(360, 400))
	if err != nil {
		t.Fatal(err)
	}
	src, _ := g.PortByKey(1, "out")
	dst, _ := g.PortByKey(third.ID, "in")
	return nodeEditorConnect(t, g, r, src, dst, "")
}

func TestNodeEditorBundlesSelectedEdges(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	if !st.BundleSelection("bus") {
		t.Fatal("bundling the selected edges failed")
	}
	tr.Frame()
	if g.BundleCount() != 1 {
		t.Fatalf("graph has %d ties, want 1", g.BundleCount())
	}
	var b *graph.Bundle
	for _, x := range g.Bundles() {
		b = x
	}
	if len(b.Edges) != 2 {
		t.Fatalf("tie holds %v, want both edges", b.Edges)
	}
	if !st.Selection.HasBundle(b.ID) {
		t.Fatal("the new tie is not selected")
	}
	for _, id := range []graph.EdgeID{e1.ID, e2.ID} {
		path, ok := st.proj.paths[id]
		if !ok {
			t.Fatalf("edge %d has no route", id)
		}
		if len(path) != 2 {
			t.Fatalf("tied edge %d has %d segments, want 2", id, len(path))
		}
		if got := path.At(0.5); got.Distance(b.At) > float64(nodeBundleLane) {
			t.Fatalf("edge %d crosses the band at %v, want a lane near %v", id, got, b.At)
		}
	}
}

func TestNodeEditorRepeatedTieSelectsExisting(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	if !st.BundleSelection("") {
		t.Fatal("bundling failed")
	}
	tr.Frame()
	tie := st.Selection.BundleIDs()
	if len(tie) != 1 {
		t.Fatalf("bundling selected %v, want one tie", tie)
	}

	// The same wires at the same anchor are a no-op: the existing tie is
	// selected, so the missing preview and the shortcut agree.
	st.Selection.Clear()
	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	if st.BundleSelection("") {
		t.Fatal("repeating the tie changed the graph")
	}
	tr.Frame()
	if g.BundleCount() != 1 {
		t.Fatalf("graph has %d ties, want 1", g.BundleCount())
	}
	if !st.Selection.HasBundle(tie[0]) {
		t.Fatal("repeating the tie did not select the existing one")
	}
}

func TestNodeEditorDraggedTieLetsSameWiresTieAgain(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	if !st.BundleSelection("") {
		t.Fatal("bundling failed")
	}
	tr.Frame()
	var first *graph.Bundle
	for _, b := range g.Bundles() {
		first = b
	}
	start := first.At
	tr.Press(ui.Point{X: float32(start.X), Y: float32(start.Y)}, 0)
	tr.MoveTo(ui.Point{X: float32(start.X + 40), Y: float32(start.Y + 20)})
	tr.Release(ui.Point{X: float32(start.X + 40), Y: float32(start.Y + 20)})
	tr.Frame()

	// Away from the default anchor the shortcut makes a second tie, so the
	// preview must show it there instead of disappearing.
	anchor, ok := st.bundleAnchor([]graph.EdgeID{e1.ID, e2.ID})
	if !ok {
		t.Fatal("the tie anchor is unknown")
	}
	st.Selection.Clear()
	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	if !st.BundleSelection("") {
		t.Fatal("tying the same wires away from the dragged tie failed")
	}
	tr.Frame()
	if g.BundleCount() != 2 {
		t.Fatalf("graph has %d ties, want 2", g.BundleCount())
	}
	var second *graph.Bundle
	for _, b := range g.Bundles() {
		if b.ID != first.ID {
			second = b
		}
	}
	if second == nil || second.At != anchor {
		t.Fatalf("second tie at %+v, want the default anchor %v", second, anchor)
	}
	if second.At == start.Add(graph.Pt(40, 20)) {
		t.Fatalf("second tie stayed on the dragged anchor %v", second.At)
	}
}

func TestNodeEditorDragsTie(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	if !st.BundleSelection("") {
		t.Fatal("bundling failed")
	}
	tr.Frame()
	var b *graph.Bundle
	for _, x := range g.Bundles() {
		b = x
	}
	start := b.At

	// Drag the tie itself; the bundle is on top of its wires, so this must not
	// start an edge reconnect.
	tr.Press(ui.Point{X: float32(start.X), Y: float32(start.Y)}, 0)
	tr.MoveTo(ui.Point{X: float32(start.X + 40), Y: float32(start.Y + 20)})
	tr.Release(ui.Point{X: float32(start.X + 40), Y: float32(start.Y + 20)})
	tr.Frame()
	want := start.Add(graph.Pt(40, 20))
	moved := g.Bundle(b.ID)
	if moved == nil {
		t.Fatal("dragging deleted the tie")
	}
	if moved.At != want {
		t.Fatalf("tie moved to %v, want %v", moved.At, want)
	}
	if g.EdgeCount() != 2 {
		t.Fatalf("dragging the tie changed the edge count to %d", g.EdgeCount())
	}
	for _, id := range []graph.EdgeID{e1.ID, e2.ID} {
		if got := st.proj.paths[id].At(0.5); got.Distance(want) > float64(nodeBundleLane) {
			t.Fatalf("edge %d did not follow the tie: %v vs %v", id, got, want)
		}
	}

	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := g.Bundle(b.ID); got == nil || got.At != start {
		t.Fatalf("undo left the tie at %v, want %v", got, start)
	}
}

func TestNodeEditorUnbundleKeepsEdges(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	if !st.BundleSelection("") {
		t.Fatal("bundling failed")
	}
	tr.Frame()
	tieID := st.Selection.BundleIDs()
	if len(tieID) != 1 {
		t.Fatalf("bundling selected %v, want one tie", tieID)
	}
	if !st.UnbundleSelection() {
		t.Fatal("unbundling the selected tie failed")
	}
	tr.Frame()
	if g.BundleCount() != 0 {
		t.Fatalf("graph kept %d ties", g.BundleCount())
	}
	if g.EdgeCount() != 2 {
		t.Fatalf("unbundling left %d edges, want 2", g.EdgeCount())
	}
	// The wires go back to their own curves, no longer through a point.
	for _, id := range []graph.EdgeID{e1.ID, e2.ID} {
		e := g.Edge(id)
		from := g.Port(e.From)
		to := g.Port(e.To)
		want := graph.CubicBetween(st.proj.geom[from.Node].ports[from.ID], st.proj.geom[to.Node].ports[to.ID])
		if got := st.proj.paths[id]; len(got) != 1 || got[0] != want {
			t.Fatalf("edge %d route after untie = %+v, want %+v", id, got, want)
		}
	}

	if !st.Undo() {
		t.Fatal("undo of unbundle failed")
	}
	tr.Frame()
	if g.BundleCount() != 1 {
		t.Fatalf("undo left %d ties, want 1", g.BundleCount())
	}
}

func TestNodeEditorTwoTiesRouteThroughBoth(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	if g.BundleEdges(graph.Pt(240, 200), []graph.EdgeID{e1.ID, e2.ID}, "") == nil {
		t.Fatal("first tie setup failed")
	}
	if g.BundleEdges(graph.Pt(330, 200), []graph.EdgeID{e1.ID, e2.ID}, "") == nil {
		t.Fatal("second tie setup failed")
	}
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	// Each wire visits both bands, so its route is three cubics: port to the
	// first lane, between the lanes, and the second lane to the port.
	for _, id := range []graph.EdgeID{e1.ID, e2.ID} {
		path := st.proj.paths[id]
		if len(path) != 3 {
			t.Fatalf("wire %d has %d segments, want 3", id, len(path))
		}
		if got := path.At(1.0 / 3.0); got.Distance(graph.Pt(240, 200)) > float64(nodeBundleLane) {
			t.Fatalf("wire %d meets the first tie at %v", id, got)
		}
		if got := path.At(2.0 / 3.0); got.Distance(graph.Pt(330, 200)) > float64(nodeBundleLane) {
			t.Fatalf("wire %d meets the second tie at %v", id, got)
		}
	}
}

func TestNodeEditorBundleViewAndDelete(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	st := NewNodeEditorState()
	b := g.BundleEdges(graph.Pt(0, 0), []graph.EdgeID{e1.ID, e2.ID}, "")
	if b == nil {
		t.Fatal("tie setup failed")
	}
	b.At = graph.Pt(280, 180)

	var sawBundle bool
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Style: NodeEditorStyle{EdgeRenderer: func(_ *ui.Painter, v EdgeView) {
			if v.Bundle != nil && v.Bundle.ID == b.ID {
				sawBundle = true
				if got := v.Path.At(0.5); got.Distance(b.At) > float64(nodeBundleLane) {
					t.Fatalf("edge view crosses the band at %v, want a lane near %v", got, b.At)
				}
			}
		}}})
	}, 600, 400)
	tr.Frame()
	if !sawBundle {
		t.Fatal("edge views did not report the tie")
	}

	tr.ClickAt(ui.Point{X: 280, Y: 180})
	tr.Frame()
	if !st.Selection.HasBundle(b.ID) {
		t.Fatal("clicking the tie did not select it")
	}
	tr.Key(0, ui.KeyDelete)
	tr.Frame()
	if g.BundleCount() != 0 {
		t.Fatalf("delete left %d ties", g.BundleCount())
	}
	if g.EdgeCount() != 2 {
		t.Fatalf("delete took edges with the tie: %d left", g.EdgeCount())
	}
}

func TestNodeEditorAddsSelectedEdgesToTie(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	tie := g.BundleEdges(graph.Pt(240, 160), []graph.EdgeID{e1.ID}, "bus")
	tie.Color = "accent"
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	// Click the tie so the canvas owns the keyboard, then add the second
	// wire to the selection and merge it into the tie.
	tr.ClickAt(ui.Point{X: 240, Y: 160})
	tr.Frame()
	if !st.Selection.HasBundle(tie.ID) {
		t.Fatal("clicking the tie did not select it")
	}
	st.Selection.AddEdge(e2.ID)
	tr.Key(ui.Cmd, ui.KeyB)
	tr.Frame()

	if g.BundleCount() != 1 {
		t.Fatalf("graph has %d ties, want the original one", g.BundleCount())
	}
	got := g.Bundle(tie.ID)
	if got == nil || !sameEdgeSet(got.Edges, []graph.EdgeID{e1.ID, e2.ID}) {
		t.Fatalf("tie holds %v, want both wires", got.Edges)
	}
	if got.At != tie.At || got.Title != "bus" || got.Color != "accent" {
		t.Fatalf("merge changed the tie: %+v", got)
	}
	if !st.Selection.HasBundle(tie.ID) {
		t.Fatal("the merged tie is not selected")
	}
	if path := st.proj.paths[e2.ID]; len(path) != 2 {
		t.Fatalf("added wire has %d segments, want 2", len(path))
	}

	if !st.Undo() {
		t.Fatal("undo of the merge failed")
	}
	tr.Frame()
	if got := g.Bundle(tie.ID); got == nil || !sameEdgeSet(got.Edges, []graph.EdgeID{e1.ID}) {
		t.Fatalf("undo left %+v, want the original member", got)
	}
}

func TestNodeEditorRemovesSelectedEdgesFromTie(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	e3 := nodeEditorThirdWire(t, g, r)
	tie := g.BundleEdges(graph.Pt(240, 160), []graph.EdgeID{e1.ID, e2.ID, e3.ID}, "bus")
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	tr.ClickAt(ui.Point{X: 240, Y: 160})
	tr.Frame()
	st.Selection.AddEdge(e1.ID)
	tr.Key(ui.Cmd|ui.Shift, ui.KeyB)
	tr.Frame()

	if g.BundleCount() != 1 {
		t.Fatalf("graph has %d ties, want 1", g.BundleCount())
	}
	got := g.Bundle(tie.ID)
	if got == nil || !sameEdgeSet(got.Edges, []graph.EdgeID{e2.ID, e3.ID}) {
		t.Fatalf("tie holds %v, want the other two wires", got.Edges)
	}
	if got.At != tie.At || got.Title != "bus" {
		t.Fatalf("pull changed the tie: %+v", got)
	}
	if g.Edge(e1.ID) == nil || g.Edge(e2.ID) == nil || g.Edge(e3.ID) == nil {
		t.Fatal("pulling a wire out removed a connection")
	}
	if path := st.proj.paths[e1.ID]; len(path) != 1 {
		t.Fatalf("pulled wire has %d segments, want its own curve", len(path))
	}
	for _, id := range []graph.EdgeID{e2.ID, e3.ID} {
		if path := st.proj.paths[id]; len(path) != 2 {
			t.Fatalf("remaining wire %d has %d segments, want 2", id, len(path))
		}
	}

	if !st.Undo() {
		t.Fatal("undo of the pull failed")
	}
	tr.Frame()
	if got := g.Bundle(tie.ID); got == nil || !sameEdgeSet(got.Edges, []graph.EdgeID{e1.ID, e2.ID, e3.ID}) {
		t.Fatalf("undo left %+v, want all three members", got)
	}
}

func TestNodeEditorPullingLastWireRemovesTie(t *testing.T) {
	g, r, e1, _ := nodeEditorBundleSample(t)
	tie := g.BundleEdges(graph.Pt(240, 160), []graph.EdgeID{e1.ID}, "")
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	tr.ClickAt(ui.Point{X: 240, Y: 160})
	tr.Frame()
	st.Selection.AddEdge(e1.ID)
	tr.Key(ui.Cmd|ui.Shift, ui.KeyB)
	tr.Frame()

	if g.BundleCount() != 0 {
		t.Fatalf("graph kept %d empty ties", g.BundleCount())
	}
	if g.Edge(e1.ID) == nil {
		t.Fatal("pulling the last wire removed the connection")
	}

	if !st.Undo() {
		t.Fatal("undo of the pull failed")
	}
	tr.Frame()
	if got := g.Bundle(tie.ID); got == nil || !sameEdgeSet(got.Edges, []graph.EdgeID{e1.ID}) {
		t.Fatalf("undo left %+v, want the tie back", got)
	}
}

func TestNodeEditorBundleMembershipReadOnly(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	tie := g.BundleEdges(graph.Pt(240, 160), []graph.EdgeID{e1.ID}, "")
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Behavior: NodeEditorBehavior{ReadOnly: true}})
	}, 600, 400)
	tr.Frame()

	st.Selection.AddBundle(tie.ID)
	st.Selection.AddEdge(e2.ID)
	if st.BundleSelection("") {
		t.Fatal("read-only editor added an edge to a tie")
	}
	if st.UnbundleSelection() {
		t.Fatal("read-only editor pulled an edge out of a tie")
	}
	if got := g.Bundle(tie.ID); got == nil || !sameEdgeSet(got.Edges, []graph.EdgeID{e1.ID}) {
		t.Fatalf("read-only tie = %+v, want the original member", got)
	}
}

func TestNodeEditorBundleReadOnly(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Behavior: NodeEditorBehavior{ReadOnly: true}})
	}, 600, 400)
	tr.Frame()
	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	if st.BundleSelection("") {
		t.Fatal("read-only editor created a tie")
	}
}

func TestNodeEditorUntiesThroughSelectedEdges(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	st.Selection.Clear()
	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	if !st.BundleSelection("") {
		t.Fatal("tie was not created")
	}
	tr.Frame()
	var first *graph.Bundle
	for _, b := range g.Bundles() {
		first = b
	}
	if first == nil {
		t.Fatal("first tie is missing")
	}
	if g.BundleEdges(graph.Pt(first.At.X+70, first.At.Y), []graph.EdgeID{e1.ID, e2.ID}, "") == nil {
		t.Fatal("second tie was not created")
	}
	tr.Frame()
	if g.BundleCount() != 2 {
		t.Fatalf("graph has %d ties, want 2", g.BundleCount())
	}

	// Selecting the wires alone and untying takes off every tie they run
	// through, the mirror of selecting wires and tying them.
	st.Selection.Clear()
	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	if !st.UnbundleSelection() {
		t.Fatal("untying selected wires failed")
	}
	tr.Frame()
	if g.BundleCount() != 0 {
		t.Fatalf("graph still has %d ties", g.BundleCount())
	}
	for _, id := range []graph.EdgeID{e1.ID, e2.ID} {
		if g.Edge(id) == nil {
			t.Fatalf("edge %d was removed with its ties", id)
		}
		path, ok := st.proj.paths[id]
		if !ok || len(path) != 1 {
			t.Fatalf("edge %d route after untying = %v, want one segment", id, path)
		}
	}
}

func TestNodeEditorHighlightsTiesUntieWouldRemove(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	if !st.BundleSelection("") {
		t.Fatal("bundling failed")
	}
	tr.Frame()
	var b *graph.Bundle
	for _, x := range g.Bundles() {
		b = x
	}

	// Selecting the wires, not the tie, is what untie-by-wires acts on: the
	// tie and its wires must read as affected and no second tie is previewed.
	st.Selection.Clear()
	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	tr.Frame()
	if !st.bundleWouldUntie(b) {
		t.Fatal("tie was not marked as removable")
	}
	if !st.bundleHot(e1.ID) || !st.bundleHot(e2.ID) {
		t.Fatal("member wires were not marked as removable")
	}
}

func TestNodeEditorTieHitCoversBandAtZoom(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	if !st.BundleSelection("") {
		t.Fatal("bundling failed")
	}
	tr.Frame()
	var b *graph.Bundle
	for _, x := range g.Bundles() {
		b = x
	}

	st.Selection.Clear()
	st.CenterOn(b.At)
	st.ZoomTo(2)
	tr.Frame()
	// Aim near the end of the band, outside the old fixed-radius hit circle:
	// the whole drawn tie stays grabbable at any zoom.
	dir := st.proj.bundleDir[b.ID]
	at := b.At.Add(graph.Point{X: -dir.Y, Y: dir.X}.Mul(bundleHalfWorld(len(b.Edges), 2) - 2))
	sp := st.View.WorldToScreen(at)
	tr.ClickAt(ui.Point{X: float32(sp.X), Y: float32(sp.Y)})
	tr.Frame()
	if !st.Selection.HasBundle(b.ID) {
		t.Fatal("clicking the end of the band did not select the tie")
	}
}

func TestNodeEditorTieNeedsTwoWires(t *testing.T) {
	g, r, e1, _ := nodeEditorBundleSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	st.Selection.AddEdge(e1.ID)
	if st.BundleSelection("") {
		t.Fatal("a single wire was tied")
	}
	if g.BundleCount() != 0 {
		t.Fatalf("graph has %d ties, want none", g.BundleCount())
	}
}

func TestNodeEditorPullingWireFromPairRemovesTie(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	tie := g.BundleEdges(graph.Pt(240, 160), []graph.EdgeID{e1.ID, e2.ID}, "")
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	tr.ClickAt(ui.Point{X: 240, Y: 160})
	tr.Frame()
	st.Selection.AddEdge(e1.ID)
	tr.Key(ui.Cmd|ui.Shift, ui.KeyB)
	tr.Frame()

	// One wire left can no longer be bundled, so the whole tie goes and the
	// remaining wire keeps its own route and its connection.
	if g.BundleCount() != 0 {
		t.Fatalf("graph kept %d ties around a single wire", g.BundleCount())
	}
	if g.Edge(e1.ID) == nil || g.Edge(e2.ID) == nil {
		t.Fatal("pulling a wire out removed a connection")
	}
	for _, id := range []graph.EdgeID{e1.ID, e2.ID} {
		if path := st.proj.paths[id]; len(path) != 1 {
			t.Fatalf("wire %d has %d segments, want its own curve", id, len(path))
		}
	}

	if !st.Undo() {
		t.Fatal("undo of the pull failed")
	}
	tr.Frame()
	if got := g.Bundle(tie.ID); got == nil || !sameEdgeSet(got.Edges, []graph.EdgeID{e1.ID, e2.ID}) {
		t.Fatalf("undo left %+v, want both members", got)
	}
}

func TestNodeEditorDeletingWireFromPairRemovesTie(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	tie := g.BundleEdges(graph.Pt(240, 160), []graph.EdgeID{e1.ID, e2.ID}, "")
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	st.Selection.Clear()
	st.Selection.AddEdge(e1.ID)
	if !st.deleteSelection() {
		t.Fatal("deleting the wire failed")
	}
	tr.Frame()

	if g.Edge(e1.ID) != nil {
		t.Fatal("deleted wire is still in the graph")
	}
	if g.BundleCount() != 0 {
		t.Fatalf("graph kept %d ties around a single wire", g.BundleCount())
	}
	if path := st.proj.paths[e2.ID]; len(path) != 1 {
		t.Fatalf("remaining wire has %d segments, want its own curve", len(path))
	}

	if !st.Undo() {
		t.Fatal("undo of the delete failed")
	}
	tr.Frame()
	if got := g.Bundle(tie.ID); got == nil || !sameEdgeSet(got.Edges, []graph.EdgeID{e1.ID, e2.ID}) {
		t.Fatalf("undo left %+v, want both members", got)
	}
	if path := st.proj.paths[e2.ID]; len(path) != 2 {
		t.Fatalf("restored wire has %d segments, want 2", len(path))
	}
}

func TestNodeEditorTieCrossesWireAtItsOwnAngle(t *testing.T) {
	r := nodeEditorRegistry()
	g := graph.New()
	if _, err := g.NewNode(r, "source", graph.Pt(80, 80)); err != nil {
		t.Fatal(err)
	}
	low, err := g.NewNode(r, "sink", graph.Pt(460, 80))
	if err != nil {
		t.Fatal(err)
	}
	high, err := g.NewNode(r, "sink", graph.Pt(460, 160))
	if err != nil {
		t.Fatal(err)
	}
	src, _ := g.PortByKey(1, "out")
	dst1, _ := g.PortByKey(low.ID, "in")
	dst2, _ := g.PortByKey(high.ID, "in")
	e1 := nodeEditorConnect(t, g, r, src, dst1, "")
	e2 := nodeEditorConnect(t, g, r, src, dst2, "")
	// Both wires share a long vertical stretch at x=360. Their port chords
	// run almost flat, so a band that read the chord would lie almost flat
	// here too instead of crossing the wires where they actually run.
	for _, e := range []*graph.Edge{e1, e2} {
		e.Points = []graph.Point{graph.Pt(360, 120), graph.Pt(360, 300)}
	}
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: st, AccessibleName: "Graph",
			Behavior: NodeEditorBehavior{EdgeStyle: NodeEditorEdgeStraight},
		})
	}, 700, 400)
	tr.Frame()

	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	if !st.BundleSelection("") {
		t.Fatal("tie was not created")
	}
	tr.Frame()
	var b *graph.Bundle
	for _, x := range g.Bundles() {
		b = x
	}
	if b == nil {
		t.Fatal("tie is missing")
	}
	if got := b.At; got.X != 360 || got.Y < 120 || got.Y > 300 {
		t.Fatalf("tie anchor = %v, want a point on the vertical stretch", got)
	}
	dir := st.proj.bundleDir[b.ID]
	if dir.Y < 0.9 || math.Abs(dir.X) > 0.2 {
		t.Fatalf("tie direction = %v, want the wires' vertical run", dir)
	}
}
