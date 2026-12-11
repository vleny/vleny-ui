package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

func nodeEditorMenuLabels() NodeEditorLabels {
	return NodeEditorLabels{
		AddAnchor:    "Anchor",
		RemoveAnchor: "Remove anchor",
		FitGroup:     "Fit group",
		Menu: NodeEditorMenuLabels{
			Copy:                   "Copy",
			Cut:                    "Cut",
			Delete:                 "Delete",
			Collapse:               "Collapse",
			Expand:                 "Expand",
			Disable:                "Disable",
			Enable:                 "Enable",
			Bypass:                 "Bypass",
			Unbypass:               "Unbypass",
			Group:                  "Group",
			Ungroup:                "Ungroup",
			Raise:                  "Raise",
			Align:                  "Align",
			AlignLeft:              "Align left",
			AlignCenter:            "Align center",
			AlignRight:             "Align right",
			AlignTop:               "Align top",
			AlignMiddle:            "Align middle",
			AlignBottom:            "Align bottom",
			DistributeHorizontally: "Distribute horizontally",
			DistributeVertically:   "Distribute vertically",
			Bundle:                 "Bundle",
			Unbundle:               "Unbundle",
		},
	}
}

func nodeEditorMenuTester(t *testing.T, g *graph.Graph, r *graph.Registry, st *NodeEditorState, behavior NodeEditorBehavior, events NodeEditorEvents) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: st, AccessibleName: "Graph",
			Labels: nodeEditorMenuLabels(), Behavior: behavior, Events: events,
		})
	}, 600, 400)
	tt.Frame()
	return tt
}

// A right-click on a node opens the built-in menu, selects the node, and its
// Delete row removes it.
func TestNodeEditorContextMenuNode(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tt := nodeEditorMenuTester(t, g, r, st, NodeEditorBehavior{}, NodeEditorEvents{})

	tt.RightClickAt(ui.Point{X: 150, Y: 95})
	for _, want := range []string{"Copy", "Delete", "Disable", "Collapse", "Group"} {
		if !tt.HasText(want) {
			t.Fatalf("the node menu shows %q, want %q", tt.Texts(), want)
		}
	}
	if !st.Selection.HasNode(1) {
		t.Fatalf("the right-click selected %+v, want node 1", st.Selection.NodeIDs())
	}

	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if g.Node(1) != nil {
		t.Fatal("the Delete row left node 1 in the graph")
	}
}

// The node menu labels a state row with the action it takes: Disable while the
// nodes are enabled, Enable once they are disabled.
func TestNodeEditorContextMenuToggleRows(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tt := nodeEditorMenuTester(t, g, r, st, NodeEditorBehavior{}, NodeEditorEvents{})

	tt.RightClickAt(ui.Point{X: 150, Y: 95})
	if err := tt.Click("Disable"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !g.Node(1).Disabled {
		t.Fatal("the Disable row left the node enabled")
	}

	tt.RightClickAt(ui.Point{X: 150, Y: 95})
	if !tt.HasText("Enable") || tt.HasText("Disable") {
		t.Fatalf("the menu of a disabled node shows %q, want Enable", tt.Texts())
	}
}

// A right-click on a group acts on the group, not on whatever was selected
// before, and its rows collapse, tighten, ungroup and delete it.
func TestNodeEditorContextMenuGroup(t *testing.T) {
	g, r := nodeEditorSample(t)
	gr := g.GroupNodes([]graph.NodeID{1}, "Group", r)
	if gr == nil {
		t.Fatal("the sample made no group")
	}
	gr.Rect = graph.Rect{X: 40, Y: 30, W: 300, H: 160}
	st := NewNodeEditorState()
	tt := nodeEditorMenuTester(t, g, r, st, NodeEditorBehavior{}, NodeEditorEvents{})

	tt.RightClickAt(ui.Point{X: 50, Y: 40})
	for _, want := range []string{"Collapse", "Fit group", "Ungroup", "Delete"} {
		if !tt.HasText(want) {
			t.Fatalf("the group menu shows %q, want %q", tt.Texts(), want)
		}
	}
	if !st.Selection.HasGroup(gr.ID) {
		t.Fatalf("the right-click selected %+v, want group %d", st.Selection.GroupIDs(), gr.ID)
	}

	if err := tt.Click("Ungroup"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if g.GroupCount() != 0 {
		t.Fatalf("the Ungroup row left %d groups", g.GroupCount())
	}
}

// A right-click on one node of a pair aligns the pair from the built-in menu's
// Align submenu, in one history step.
func TestNodeEditorContextMenuAligns(t *testing.T) {
	g, r := nodeEditorSample(t)
	third, err := g.NewNode(r, "sink", graph.Pt(240, 260))
	if err != nil {
		t.Fatal(err)
	}
	st := NewNodeEditorState()
	st.Selection.AddNode(1)
	st.Selection.AddNode(3)
	st.Selection.AddNode(third.ID)
	tt := nodeEditorMenuTester(t, g, r, st, NodeEditorBehavior{}, NodeEditorEvents{})

	tt.RightClickAt(ui.Point{X: 150, Y: 95})
	parent, ok := tt.AccessByRole(ui.RoleMenuItem, "Align")
	if !ok {
		t.Fatalf("the node menu has no Align row; it shows %q", tt.Texts())
	}
	// The pointer opens the submenu's rows as it moves onto their parent.
	tt.MoveTo(ui.Point{X: parent.Bounds.X + parent.Bounds.W/2, Y: parent.Bounds.Y + parent.Bounds.H/2})
	// Three nodes also offer the distribution rows, outside the submenu.
	if !tt.HasText("Distribute horizontally") || !tt.HasText("Distribute vertically") {
		t.Fatalf("a three-node menu shows %q, want the distribution rows", tt.Texts())
	}
	if err := tt.Click("Align top"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, id := range []graph.NodeID{1, 3, third.ID} {
		if n := g.Node(id); n == nil || n.Position.Y != 80 {
			t.Fatalf("node %d after Align top = %+v, want Y 80", id, n)
		}
	}

	// The whole alignment is one undo step.
	st.Undo()
	if got := g.Node(third.ID).Position.Y; got != 260 {
		t.Fatalf("undo left the third node at Y %v, want 260", got)
	}
}

// A lone node has nothing to align with and gets no alignment rows.
func TestNodeEditorContextMenuAlignNeedsAPair(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tt := nodeEditorMenuTester(t, g, r, st, NodeEditorBehavior{}, NodeEditorEvents{})

	tt.RightClickAt(ui.Point{X: 150, Y: 95})
	if tt.HasText("Align") || tt.HasText("Distribute horizontally") {
		t.Fatalf("the menu of one node shows %q, want no alignment rows", tt.Texts())
	}
}

// The wire menu is about the wire: it offers no alignment rows.
func TestNodeEditorContextMenuEdgeHasNoAlign(t *testing.T) {
	g, r := nodeEditorSample(t)
	src, _ := g.PortByKey(1, "out")
	dst, _ := g.PortByKey(3, "in")
	nodeEditorConnect(t, g, r, src, dst, "")
	st := NewNodeEditorState()
	tt := nodeEditorMenuTester(t, g, r, st, NodeEditorBehavior{}, NodeEditorEvents{})

	st.Selection.AddNode(1)
	st.Selection.AddNode(3)
	tt.RightClickAt(ui.Point{X: 310, Y: 120})
	if tt.HasText("Align") || tt.HasText("Distribute horizontally") {
		t.Fatalf("the wire menu shows %q, want no alignment rows", tt.Texts())
	}
}

// A right-click on a wire offers adding an anchor and deleting the wire. An
// anchor is presentation data, so its row only bends the route. A lone wire
// gets no Bundle row: a tie needs two wires.
func TestNodeEditorContextMenuEdge(t *testing.T) {
	g, r := nodeEditorSample(t)
	src, _ := g.PortByKey(1, "out")
	dst, _ := g.PortByKey(3, "in")
	e := nodeEditorConnect(t, g, r, src, dst, "")
	st := NewNodeEditorState()
	tt := nodeEditorMenuTester(t, g, r, st, NodeEditorBehavior{}, NodeEditorEvents{})

	tt.RightClickAt(ui.Point{X: 310, Y: 120})
	for _, want := range []string{"Anchor", "Delete"} {
		if !tt.HasText(want) {
			t.Fatalf("the wire menu shows %q, want %q", tt.Texts(), want)
		}
	}
	if tt.HasText("Bundle") {
		t.Fatalf("a lone wire offered Bundle: %q", tt.Texts())
	}

	if err := tt.Click("Anchor"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(g.Edge(e.ID).Points) != 1 {
		t.Fatalf("the anchor row left %d route points, want 1", len(g.Edge(e.ID).Points))
	}
}

// Two selected wires can be tied from the menu of either one.
func TestNodeEditorContextMenuEdgePair(t *testing.T) {
	g, r, e1, e2 := nodeEditorBundleSample(t)
	st := NewNodeEditorState()
	tt := nodeEditorMenuTester(t, g, r, st, NodeEditorBehavior{}, NodeEditorEvents{})

	st.Selection.AddEdge(e1.ID)
	st.Selection.AddEdge(e2.ID)
	tt.RightClickAt(ui.Point{X: 310, Y: 120})
	if !tt.HasText("Bundle") {
		t.Fatalf("the wire menu shows %q, want Bundle", tt.Texts())
	}
}

// A host menu replaces the built-in one entirely, while the target is still
// reported and the built-in rows never show.
func TestNodeEditorContextMenuHostWins(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	var got NodeEditorMenu
	tt := nodeEditorMenuTester(t, g, r, st, NodeEditorBehavior{}, NodeEditorEvents{
		OnContextMenu: func(m NodeEditorMenu) { got = m },
	})

	tt.RightClickAt(ui.Point{X: 150, Y: 95})
	if got.Target.Kind != graph.EntityNode || got.Target.Node() != 1 {
		t.Fatalf("the host menu got %+v, want node 1", got.Target)
	}
	if tt.HasText("Copy") || tt.HasText("Delete") {
		t.Fatalf("the built-in menu opened beside the host's: %q", tt.Texts())
	}
}

// A read-only editor keeps its right-click silent: none of the built-in rows
// can act, so none is offered.
func TestNodeEditorContextMenuReadOnly(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tt := nodeEditorMenuTester(t, g, r, st, NodeEditorBehavior{ReadOnly: true}, NodeEditorEvents{})

	tt.RightClickAt(ui.Point{X: 150, Y: 95})
	if tt.HasText("Copy") || tt.HasText("Delete") {
		t.Fatalf("a read-only right-click opened %q", tt.Texts())
	}
}
