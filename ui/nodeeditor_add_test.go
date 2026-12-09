package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeAddLabels is the host text the tests hand the palette.
func nodeAddLabels() NodeEditorLabels {
	return NodeEditorLabels{
		AddTitle:       "Add node",
		AddPlaceholder: "Search nodes",
		AddEmpty:       "No matching node",
	}
}

// nameExistingNodes keeps the canvas labels out of the palette's text so a
// test can tell the two apart.
func nameExistingNodes(g *graph.Graph) {
	for _, n := range g.Nodes() {
		if n.Type == "source" {
			n.Title = "Existing A"
		} else {
			n.Title = "Existing B"
		}
	}
}

// nodeAddDoubleClick sends two presses a double click: the tester counts
// clicks itself no longer, so the second press says it is the second.
func nodeAddDoubleClick(tr *ui.Tester, x, y float32) {
	p := ui.Point{X: x, Y: y}
	tr.ClickAt(p)
	tr.PressButton(p, 0, 2)
	tr.ReleaseButton(p, 0)
}

// nodeAddTester builds an editor with the add-node palette and labels on.
func nodeAddTester(t *testing.T, g *graph.Graph, r *graph.Registry, st *NodeEditorState, p NodeEditorProps) *ui.Tester {
	t.Helper()
	p.Graph, p.Registry, p.State = g, r, st
	p.Behavior.AddSearch = true
	p.Labels = nodeAddLabels()
	p.Style.HideTypeNames = true
	return ui.NewTester(func() { NodeEditor(p) }, 600, 400)
}

// A double click on empty canvas opens the palette only when the editor opted
// in; a double click on a node keeps its own behavior.
func TestNodeEditorAddSearchOptIn(t *testing.T) {
	g, r := nodeEditorSample(t)
	nameExistingNodes(g)

	off := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: off, Style: NodeEditorStyle{HideTypeNames: true}})
	}, 600, 400)
	tr.Frame()
	nodeAddDoubleClick(tr, 420, 300)
	tr.Frame()
	if off.overlay.addOpen.Peek() || tr.HasText("Add node") {
		t.Fatal("the palette opened without AddSearch")
	}
	if g.NodeCount() != 2 {
		t.Fatalf("the double click changed the graph to %d nodes", g.NodeCount())
	}

	on := NewNodeEditorState()
	tr = nodeAddTester(t, g, r, on, NodeEditorProps{})
	tr.Frame()
	nodeAddDoubleClick(tr, 120, 100) // over the first node
	tr.Frame()
	if on.overlay.addOpen.Peek() {
		t.Fatal("a double click on a node opened the palette")
	}
}

// Double clicking empty canvas opens the palette, typing filters the rows and
// Enter inserts one node of the matched type at the pointer's world position.
func TestNodeEditorAddSearchInserts(t *testing.T) {
	g, r := nodeEditorSample(t)
	nameExistingNodes(g)
	st := NewNodeEditorState()
	tr := nodeAddTester(t, g, r, st, NodeEditorProps{})
	tr.Frame()

	nodeAddDoubleClick(tr, 420, 300)
	tr.Frame()
	if !st.overlay.addOpen.Peek() {
		t.Fatal("the palette did not open")
	}
	want := st.View.ScreenToWorld(graph.Pt(420, 300))
	if st.overlay.addWorld != want {
		t.Fatalf("palette world point = %v, want %v", st.overlay.addWorld, want)
	}
	if !tr.HasText("Source") || !tr.HasText("Sink") {
		t.Fatalf("the palette does not list the registered types: %v", tr.Texts())
	}

	tr.Type("sink")
	tr.Frame()
	if tr.HasText("Source") {
		t.Fatal("the query did not filter Source out")
	}
	tr.Key(0, ui.KeyEnter)
	tr.Frame()

	if st.overlay.addOpen.Peek() {
		t.Fatal("Enter left the palette open")
	}
	if g.NodeCount() != 3 {
		t.Fatalf("Enter left %d nodes, want 3", g.NodeCount())
	}
	var added *graph.Node
	for _, n := range g.Nodes() {
		if n.Type == "sink" && n.Position == want {
			added = n
		}
	}
	if added == nil {
		t.Fatalf("no sink at %v: %+v", want, g.SortedNodes())
	}
	if len(st.Selection.NodeIDs()) != 1 || !st.Selection.HasNode(added.ID) {
		t.Fatalf("selection = %v, want the new node %d", st.Selection.NodeIDs(), added.ID)
	}
	if !st.History.CanUndo() {
		t.Fatal("the insertion is not in the history")
	}

	// The shortcut reaches the canvas only after focus returned to it.
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if g.NodeCount() != 2 {
		t.Fatalf("undo left %d nodes, want 2", g.NodeCount())
	}
	if st.History.CanUndo() {
		t.Fatal("the insertion left more than one undo step")
	}
}

// Escape closes the palette and leaves the graph alone.
func TestNodeEditorAddSearchEscape(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeAddTester(t, g, r, st, NodeEditorProps{})
	tr.Frame()

	nodeAddDoubleClick(tr, 420, 300)
	tr.Frame()
	tr.Type("sink")
	tr.Frame()
	tr.Key(0, ui.KeyEscape)
	tr.Frame()

	if st.overlay.addOpen.Peek() {
		t.Fatal("Escape left the palette open")
	}
	if g.NodeCount() != 2 || st.History.CanUndo() {
		t.Fatalf("Escape changed the graph: %d nodes", g.NodeCount())
	}
}

// A read-only editor refuses to open the palette.
func TestNodeEditorAddSearchReadOnly(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeAddTester(t, g, r, st, NodeEditorProps{Behavior: NodeEditorBehavior{ReadOnly: true}})
	tr.Frame()

	nodeAddDoubleClick(tr, 420, 300)
	tr.Frame()
	if st.overlay.addOpen.Peek() {
		t.Fatal("ReadOnly opened the palette")
	}
	if g.NodeCount() != 2 {
		t.Fatalf("ReadOnly changed the graph to %d nodes", g.NodeCount())
	}
}

// An empty or nil registry has nothing to add and must not panic.
func TestNodeEditorAddSearchEmptyRegistry(t *testing.T) {
	g := graph.New()
	for _, r := range []*graph.Registry{graph.NewRegistry(), nil} {
		st := NewNodeEditorState()
		tr := nodeAddTester(t, g, r, st, NodeEditorProps{})
		tr.Frame()
		nodeAddDoubleClick(tr, 300, 200)
		tr.Frame()
		if st.overlay.addOpen.Peek() {
			t.Fatal("the palette opened with no registered types")
		}
		found, _ := tr.Find("Add node")
		if found.W != 0 || found.H != 0 {
			t.Fatal("the palette drew with no registered types")
		}
	}
	if g.NodeCount() != 0 {
		t.Fatalf("the empty registry added %d nodes", g.NodeCount())
	}
}

// Clicking a row inserts that type; the empty line shows when the query
// matches nothing.
func TestNodeEditorAddSearchClickAndEmptyText(t *testing.T) {
	r := graph.NewRegistry()
	r.RegisterNode(graph.NodeType{ID: "filter", Name: "Filter", Size: graph.Sz(120, 60)})
	r.RegisterNode(graph.NodeType{ID: "display", Name: "Display", Size: graph.Sz(120, 60)})
	g := graph.New()
	st := NewNodeEditorState()
	tr := nodeAddTester(t, g, r, st, NodeEditorProps{})
	tr.Frame()

	nodeAddDoubleClick(tr, 250, 200)
	tr.Frame()
	want := st.View.ScreenToWorld(graph.Pt(250, 200))
	if err := tr.Click("Filter"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if st.overlay.addOpen.Peek() {
		t.Fatal("clicking a row left the palette open")
	}
	if g.NodeCount() != 1 {
		t.Fatalf("the click left %d nodes, want 1", g.NodeCount())
	}
	for _, n := range g.Nodes() {
		if n.Type != "filter" || n.Position != want {
			t.Fatalf("clicked row added %+v, want filter at %v", n, want)
		}
	}

	// A query with no match shows the host's empty line and inserts nothing.
	nodeAddDoubleClick(tr, 500, 300)
	tr.Frame()
	tr.Type("zzz")
	tr.Frame()
	if !tr.HasText("No matching node") {
		t.Fatalf("the empty line is missing: %v", tr.Texts())
	}
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	if g.NodeCount() != 1 {
		t.Fatalf("Enter on an empty match added a node: %d", g.NodeCount())
	}
}

// A double click near the canvas edge keeps the whole panel inside it.
func TestNodeEditorAddSearchClampsToCanvas(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeAddTester(t, g, r, st, NodeEditorProps{})
	tr.Frame()

	nodeAddDoubleClick(tr, 590, 390)
	tr.Frame()
	if !st.overlay.addOpen.Peek() {
		t.Fatal("the palette did not open")
	}
	r1, ok := tr.Find("Add node")
	if !ok {
		t.Fatalf("the palette title is not drawn: %v", tr.Texts())
	}
	if r1.X < 0 || r1.Y < 0 || r1.X+r1.W > 600 || r1.Y+r1.H > 400 {
		t.Fatalf("the palette left the canvas: %+v", r1)
	}
	if r1.X >= 590 || r1.Y >= 390 {
		t.Fatalf("the palette did not flip away from the edge: %+v", r1)
	}
}
