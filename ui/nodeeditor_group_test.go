package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

func nodeEditorResizableTester(t *testing.T, g *graph.Graph, r *graph.Registry, st *NodeEditorState) *ui.Tester {
	t.Helper()
	return ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph"})
	}, 600, 400)
}

func sampleNodes(t *testing.T, g *graph.Graph) (graph.NodeID, graph.NodeID) {
	t.Helper()
	nodes := g.SortedNodes()
	if len(nodes) != 2 {
		t.Fatalf("nodes = %d, want 2", len(nodes))
	}
	return nodes[0].ID, nodes[1].ID
}

func onlyGroup(t *testing.T, g *graph.Graph) *graph.Group {
	t.Helper()
	if g.GroupCount() != 1 {
		t.Fatalf("groups = %d, want 1", g.GroupCount())
	}
	for _, gr := range g.Groups() {
		return gr
	}
	return nil
}

func onlyEdge(t *testing.T, g *graph.Graph) *graph.Edge {
	t.Helper()
	if g.EdgeCount() != 1 {
		t.Fatalf("edges = %d, want 1", g.EdgeCount())
	}
	for _, e := range g.Edges() {
		return e
	}
	return nil
}

func TestNodeEditorCollapsedGroupAnchorsEdges(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	src, dst := sampleNodes(t, g)
	out, _ := g.PortByKey(src, "out")
	in, _ := g.PortByKey(dst, "in")
	if err := st.History.Do(g, graph.NewConnect(out.ID, in.ID, r)); err != nil {
		t.Fatalf("connect: %v", err)
	}
	st.Selection.AddNode(src)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr := onlyGroup(t, g)
	e := onlyEdge(t, g)
	tr.Frame()

	before := st.proj.paths[e.ID][0]
	if before.P0 != (graph.Point{X: 260, Y: 120}) {
		t.Fatalf("expanded edge starts at %v, want the source port", before.P0)
	}

	if !st.SetGroupCollapsed(gr.ID, true) {
		t.Fatal("collapse failed")
	}
	tr.Frame()
	if !st.proj.hidden[gr.ID] {
		t.Fatal("folded group did not hide its members")
	}
	route, ok := st.proj.paths[e.ID]
	if !ok {
		t.Fatal("crossing edge disappeared with the folded group")
	}
	c := route[0]
	frame := groupFrame(gr)
	if c.P0.X != frame.Right() {
		t.Fatalf("edge leaves the frame at x=%v, want its right edge %v", c.P0.X, frame.Right())
	}
	if c.P0.Y < frame.Y || c.P0.Y > frame.Bottom() {
		t.Fatalf("edge anchor y=%v is outside the title bar %v..%v", c.P0.Y, frame.Y, frame.Bottom())
	}
	if c.P3 != (graph.Point{X: 360, Y: 120}) {
		t.Fatalf("visible end moved to %v, want the sink port", c.P3)
	}

	if !st.SetGroupCollapsed(gr.ID, false) {
		t.Fatal("expand failed")
	}
	tr.Frame()
	after := st.proj.paths[e.ID][0]
	if after.P0 != (graph.Point{X: 260, Y: 120}) {
		t.Fatalf("expanded edge starts at %v, want the source port again", after.P0)
	}
}

func TestNodeEditorInternalEdgeHidesWithGroup(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	src, dst := sampleNodes(t, g)
	out, _ := g.PortByKey(src, "out")
	in, _ := g.PortByKey(dst, "in")
	if err := st.History.Do(g, graph.NewConnect(out.ID, in.ID, r)); err != nil {
		t.Fatalf("connect: %v", err)
	}
	// Frame both ends in one group: the wire is internal to the folded frame.
	st.Selection.AddNode(src)
	st.Selection.AddNode(dst)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr := onlyGroup(t, g)
	tr.Frame()

	if len(st.proj.paths) != 1 {
		t.Fatalf("curves = %d before collapse, want 1", len(st.proj.paths))
	}
	if !st.SetGroupCollapsed(gr.ID, true) {
		t.Fatal("collapse failed")
	}
	tr.Frame()
	if len(st.proj.paths) != 0 {
		t.Fatalf("curves = %d with the frame folded, want none", len(st.proj.paths))
	}
}

func TestNodeEditorDragChangesGroupMembership(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	src, _ := sampleNodes(t, g)
	tr.Frame()

	st.Selection.AddNode(src)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr := onlyGroup(t, g)
	tr.Frame()

	// Drag the source body far outside every frame.
	tr.Press(ui.Point{X: 110, Y: 90}, 0)
	tr.MoveTo(ui.Point{X: 500, Y: 300})
	tr.Release(ui.Point{X: 500, Y: 300})
	tr.Frame()
	if got := g.Node(src).Group; got != 0 {
		t.Fatalf("node still in group %d after leaving the frame", got)
	}

	// Drag it back so the pointer lands inside the frame.
	press := g.Node(src).Position.Add(graph.Pt(30, 10))
	center := gr.Rect.Center()
	tr.Press(ui.Point{X: float32(press.X), Y: float32(press.Y)}, 0)
	tr.MoveTo(ui.Point{X: float32(center.X), Y: float32(center.Y)})
	tr.Release(ui.Point{X: float32(center.X), Y: float32(center.Y)})
	tr.Frame()
	if got := g.Node(src).Group; got != gr.ID {
		t.Fatalf("node in group %d after dropping inside, want %d", got, gr.ID)
	}
}

func nodeEditorGroupTester(t *testing.T, g *graph.Graph, r *graph.Registry, st *NodeEditorState) *ui.Tester {
	t.Helper()
	return ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: st, AccessibleName: "Graph",
		})
	}, 600, 400)
}

func TestNodeEditorAutoFitGrowsGroupOnDrag(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorGroupTester(t, g, r, st)
	src, _ := sampleNodes(t, g)
	tr.Frame()

	st.Selection.AddNode(src)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr := onlyGroup(t, g)
	start := gr.Rect
	tr.Frame()

	// The pointer stays inside the frame, but the node body leaves its right
	// and bottom edges.
	tr.Press(ui.Point{X: 150, Y: 95}, 0)
	tr.MoveTo(ui.Point{X: 210, Y: 135})
	tr.Release(ui.Point{X: 210, Y: 135})
	tr.Frame()

	if got := g.Node(src).Group; got != gr.ID {
		t.Fatalf("node left group %d, want %d", got, gr.ID)
	}
	if got := g.Node(src).Position; got != graph.Pt(140, 120) {
		t.Fatalf("node at %v, want (140,120)", got)
	}
	want := start
	want.W += 60
	want.H += 40
	if gr.Rect != want {
		t.Fatalf("frame %v, want the grown frame %v", gr.Rect, want)
	}

	// The move and the grown frame undo as one step.
	st.Undo()
	tr.Frame()
	if got := g.Node(src).Position; got != graph.Pt(80, 80) {
		t.Fatalf("undo left node at %v, want (80,80)", got)
	}
	if gr.Rect != start {
		t.Fatalf("undo left frame %v, want %v", gr.Rect, start)
	}
}

func TestNodeEditorAutoFitKeepsManualFrame(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorGroupTester(t, g, r, st)
	src, _ := sampleNodes(t, g)
	tr.Frame()

	st.Selection.AddNode(src)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr := onlyGroup(t, g)
	gr.Rect = gr.Rect.Inflate(40)
	wide := gr.Rect
	tr.Frame()

	tr.Press(ui.Point{X: 150, Y: 95}, 0)
	tr.MoveTo(ui.Point{X: 170, Y: 105})
	tr.Release(ui.Point{X: 170, Y: 105})
	tr.Frame()

	if gr.Rect != wide {
		t.Fatalf("frame %v, want the hand-placed %v", gr.Rect, wide)
	}
}

func TestNodeEditorAutoFitGrowsGroupOnResize(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorGroupTester(t, g, r, st)
	src, _ := sampleNodes(t, g)
	tr.Frame()

	st.Selection.AddNode(src)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr := onlyGroup(t, g)
	start := gr.Rect
	tr.Frame()

	tr.Press(ui.Point{X: 260, Y: 160}, 0)
	tr.MoveTo(ui.Point{X: 300, Y: 190})
	tr.Release(ui.Point{X: 300, Y: 190})
	tr.Frame()

	want := start
	want.W += 40
	want.H += 30
	if gr.Rect != want {
		t.Fatalf("frame %v, want the grown frame %v", gr.Rect, want)
	}

	// The resize and the grown frame undo as one step.
	st.Undo()
	tr.Frame()
	if got := g.Node(src).Size; got != graph.Sz(180, 80) {
		t.Fatalf("undo left size %v, want (180,80)", got)
	}
	if gr.Rect != start {
		t.Fatalf("undo left frame %v, want %v", gr.Rect, start)
	}
}

func TestNodeEditorAutoFitGrowsGroupWhenNodeJoins(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorGroupTester(t, g, r, st)
	src, dst := sampleNodes(t, g)
	tr.Frame()

	st.Selection.AddNode(src)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr := onlyGroup(t, g)
	start := gr.Rect
	tr.Frame()

	// Drop the sink inside the frame; joining grows the frame to hold both
	// nodes.
	tr.Press(ui.Point{X: 390, Y: 90}, 0)
	tr.MoveTo(ui.Point{X: 170, Y: 110})
	tr.Release(ui.Point{X: 170, Y: 110})
	tr.Frame()

	if got := g.Node(dst).Group; got != gr.ID {
		t.Fatalf("node in group %d after joining, want %d", got, gr.ID)
	}
	if got := len(g.Members(gr.ID)); got != 2 {
		t.Fatalf("group has %d members, want 2", got)
	}
	want := graph.Rect{X: start.X, Y: start.Y, W: 288, H: 172}
	if gr.Rect != want {
		t.Fatalf("frame %v, want the grown frame %v", gr.Rect, want)
	}

	// Position, membership and frame undo as one step.
	st.Undo()
	tr.Frame()
	if got := g.Node(dst).Position; got != graph.Pt(360, 80) {
		t.Fatalf("undo left node at %v, want (360,80)", got)
	}
	if got := g.Node(dst).Group; got != 0 {
		t.Fatalf("undo left membership %d, want none", got)
	}
	if gr.Rect != start {
		t.Fatalf("undo left frame %v, want %v", gr.Rect, start)
	}
}

func TestNodeEditorGroupFitAction(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: st, AccessibleName: "Graph",
			Labels: NodeEditorLabels{FitGroup: "Fit group"},
		})
	}, 600, 400)
	src, _ := sampleNodes(t, g)
	tr.Frame()

	st.Selection.AddNode(src)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr := onlyGroup(t, g)
	fit := gr.Rect
	gr.Rect.W += 80
	gr.Rect.H += 80
	loose := gr.Rect
	st.ClearSelection()
	tr.Frame()

	if _, ok := tr.Find("Fit group"); ok {
		t.Fatal("fit button built without a hovered or selected group")
	}

	// Hover the title bar; the button appears at its right edge.
	tr.MoveTo(ui.Point{X: 120, Y: 44})
	btn, ok := tr.Find("Fit group")
	if !ok {
		t.Fatal("fit button did not appear on header hover")
	}
	tr.ClickAt(btn.Center())
	tr.Frame()
	if gr.Rect != fit {
		t.Fatalf("frame %v, want the fitted frame %v", gr.Rect, fit)
	}

	// Fitting is one history step.
	st.Undo()
	tr.Frame()
	if gr.Rect != loose {
		t.Fatalf("undo left frame %v, want %v", gr.Rect, loose)
	}
}

func TestNodeEditorResizesGroup(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorResizableTester(t, g, r, st)
	src, _ := sampleNodes(t, g)
	tr.Frame()

	st.Selection.AddNode(src)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr := onlyGroup(t, g)
	tr.Frame()

	start := gr.Rect
	// The group is selected, so its frame handles are live at the corner.
	tr.Press(ui.Point{X: float32(start.Right()), Y: float32(start.Bottom())}, 0)
	tr.MoveTo(ui.Point{X: float32(start.Right() + 60), Y: float32(start.Bottom() + 40)})
	tr.Release(ui.Point{X: float32(start.Right() + 60), Y: float32(start.Bottom() + 40)})
	tr.Frame()

	if got := gr.Rect.W; got != start.W+60 {
		t.Fatalf("width = %v, want %v", got, start.W+60)
	}
	if got := gr.Rect.H; got != start.H+40 {
		t.Fatalf("height = %v, want %v", got, start.H+40)
	}

	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if gr.Rect != start {
		t.Fatalf("undo left frame %v, want %v", gr.Rect, start)
	}

	// Undo cleared the selection; select the frame again before its handles
	// are live. Dragging the north-west corner past the far edge stops at the
	// members' fitted frame: their outer bounds plus the title bar and
	// padding, not only the bare bounds.
	st.Selection.AddGroup(gr.ID)
	tr.Press(ui.Point{X: float32(start.X), Y: float32(start.Y)}, 0)
	tr.MoveTo(ui.Point{X: float32(start.Right() - 20), Y: float32(start.Bottom() - 20)})
	tr.Release(ui.Point{X: float32(start.Right() - 20), Y: float32(start.Bottom() - 20)})
	tr.Frame()
	if gr.Rect != start {
		t.Fatalf("frame %v, want the members' fitted frame %v", gr.Rect, start)
	}
}

func TestNodeEditorGroupActions(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	src, _ := sampleNodes(t, g)
	tr.Frame()

	rect := graph.Rect{X: 40, Y: 40, W: 200, H: 120}
	if !st.CreateGroup(rect, "Empty") {
		t.Fatal("creating an empty group failed")
	}
	tr.Frame()
	gr := onlyGroup(t, g)
	if gr.Title != "Empty" || gr.Rect != rect || len(g.Members(gr.ID)) != 0 {
		t.Fatalf("created group = %+v members=%d", gr, len(g.Members(gr.ID)))
	}
	if len(st.Selection.GroupIDs()) != 1 {
		t.Fatal("created group was not selected")
	}

	if !st.SetGroupTitle(gr.ID, "Renamed") {
		t.Fatal("rename failed")
	}
	if !st.SetGroupColor(gr.ID, "warm") {
		t.Fatal("color failed")
	}
	if gr.Title != "Renamed" || gr.Color != "warm" {
		t.Fatalf("group = %q/%q", gr.Title, gr.Color)
	}
	st.Undo()
	tr.Frame()
	if gr.Color != "" || gr.Title != "Renamed" {
		t.Fatalf("one undo left group = %q/%q", gr.Title, gr.Color)
	}
	st.Undo()
	tr.Frame()
	if gr.Title != "Empty" {
		t.Fatalf("second undo left title %q", gr.Title)
	}

	st.Undo()
	tr.Frame()
	if g.GroupCount() != 0 {
		t.Fatalf("undo left %d groups, want 0", g.GroupCount())
	}

	// FitGroup frames the members with the title bar and padding.
	st.Selection.AddNode(src)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr = onlyGroup(t, g)
	gr.Rect = graph.Rect{X: gr.Rect.X - 100, Y: gr.Rect.Y - 100, W: gr.Rect.W + 200, H: gr.Rect.H + 200}
	if !st.FitGroup(gr.ID) {
		t.Fatal("fitting the group failed")
	}
	want := graph.Rect{X: 56, Y: 32, W: 228, H: 152}
	if gr.Rect != want {
		t.Fatalf("fitted frame %v, want %v", gr.Rect, want)
	}
}

func TestNodeEditorGroupRegionCreatesFrame(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	if !st.BeginGroupRegion() || !st.GroupRegionArmed() {
		t.Fatal("arming the region tool failed")
	}
	tr.Press(ui.Point{X: 300, Y: 250}, 0)
	tr.MoveTo(ui.Point{X: 420, Y: 330})
	tr.Release(ui.Point{X: 420, Y: 330})
	tr.Frame()

	gr := onlyGroup(t, g)
	want := graph.Rect{X: 300, Y: 250, W: 120, H: 80}
	if gr.Rect != want {
		t.Fatalf("drawn frame %v, want %v", gr.Rect, want)
	}
	if len(st.Selection.GroupIDs()) != 1 || st.GroupRegionArmed() {
		t.Fatalf("selection=%v armed=%v after the drag", st.Selection.GroupIDs(), st.GroupRegionArmed())
	}

	// Escape disarms the tool, and the empty drag that follows stays a marquee.
	if !st.BeginGroupRegion() {
		t.Fatal("arming again failed")
	}
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if st.GroupRegionArmed() {
		t.Fatal("Escape left the region tool armed")
	}
	tr.Press(ui.Point{X: 300, Y: 220}, 0)
	tr.MoveTo(ui.Point{X: 440, Y: 340})
	tr.Release(ui.Point{X: 440, Y: 340})
	tr.Frame()
	if g.GroupCount() != 1 {
		t.Fatalf("disarmed drag made %d groups, want the one already there", g.GroupCount())
	}

	// A click without a drag creates nothing either.
	if !st.BeginGroupRegion() {
		t.Fatal("arming for a click failed")
	}
	tr.ClickAt(ui.Point{X: 500, Y: 350})
	tr.Frame()
	if g.GroupCount() != 1 {
		t.Fatalf("click made %d groups, want 1", g.GroupCount())
	}
}

func TestNodeEditorMarqueeCrossingKeepsGroupUnselected(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	src, _ := sampleNodes(t, g)
	st.Selection.AddNode(src)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr := onlyGroup(t, g)
	tr.Frame()

	// Right to left across the group's padding, enclosing nothing: crossing
	// takes leaves, never a container it only touches.
	tr.Press(ui.Point{X: 590, Y: 200}, 0)
	tr.MoveTo(ui.Point{X: 270, Y: 170})
	tr.Release(ui.Point{X: 270, Y: 170})
	tr.Frame()
	if st.Selection.HasGroup(gr.ID) {
		t.Fatalf("crossing marquee selected group (frame %v) with %v", gr.Rect, st.Selection.GroupIDs())
	}
}

func TestNodeEditorDragsGroupByRim(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	src, _ := sampleNodes(t, g)
	tr.Frame()

	st.Selection.AddNode(src)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr := onlyGroup(t, g)
	st.ClearSelection()
	tr.Frame()

	frame := gr.Rect
	at := graph.Pt(frame.X+1, frame.Center().Y)
	tr.Press(ui.Point{X: float32(at.X), Y: float32(at.Y)}, 0)
	tr.MoveTo(ui.Point{X: float32(at.X + 40), Y: float32(at.Y + 30)})
	tr.Release(ui.Point{X: float32(at.X + 40), Y: float32(at.Y + 30)})
	tr.Frame()

	if want := frame.Translate(graph.Pt(40, 30)); gr.Rect != want {
		t.Fatalf("frame %v after a rim drag, want %v", gr.Rect, want)
	}
	if want := graph.Pt(120, 110); g.Node(src).Position != want {
		t.Fatalf("member at %v, want %v with the frame", g.Node(src).Position, want)
	}
}

func TestNodeEditorNodeKeepsPressOnGroupCorner(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	// Auto-fit would grow the frame with the node and hide whether the press
	// went to the node, so this gesture test keeps frames fixed.
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: st, AccessibleName: "Graph",
			Behavior: NodeEditorBehavior{DisableAutoFitGroups: true},
		})
	}, 600, 400)
	src, _ := sampleNodes(t, g)
	tr.Frame()

	// The frame starts exactly on the node's corner, so the group's north-west
	// resize handle sits under it while the group is selected.
	bounds := g.NodeBounds(g.Node(src), r)
	if !st.CreateGroup(bounds, "Corner") {
		t.Fatal("creating the group failed")
	}
	gr := onlyGroup(t, g)
	tr.Frame()

	tr.Press(ui.Point{X: float32(bounds.X), Y: float32(bounds.Y)}, 0)
	tr.MoveTo(ui.Point{X: float32(bounds.X) + 10, Y: float32(bounds.Y) + 10})
	tr.Release(ui.Point{X: float32(bounds.X) + 10, Y: float32(bounds.Y) + 10})
	tr.Frame()

	if gr.Rect != bounds {
		t.Fatalf("frame moved to %v, want the node to keep the press", gr.Rect)
	}
	if !st.Selection.HasNode(src) {
		t.Fatal("the node under the corner was not selected")
	}
	if want := graph.Pt(bounds.X+10, bounds.Y+10); g.Node(src).Position != want {
		t.Fatalf("node at %v, want %v", g.Node(src).Position, want)
	}
}

func TestNodeEditorGroupColorTintsFrame(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Style: NodeEditorStyle{GroupColors: map[string]s.Color{"warm": s.RGB(200, 120, 60)}}})
	}, 600, 400)
	src, _ := sampleNodes(t, g)
	tr.Frame()

	st.Selection.AddNode(src)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr := onlyGroup(t, g)
	if _, ok := st.groupTint(gr); ok {
		t.Fatal("an empty color key should not tint")
	}
	if !st.SetGroupColor(gr.ID, "warm") {
		t.Fatal("color failed")
	}
	tr.Frame()
	if _, ok := st.groupTint(gr); !ok {
		t.Fatal("mapped color key did not tint")
	}
	// Drawing with the tint must not panic and must keep the frame.
	tr.Frame()
	if frame := groupFrame(gr); frame != gr.Rect {
		t.Fatalf("frame %v, want the expanded rect %v", frame, gr.Rect)
	}
}
