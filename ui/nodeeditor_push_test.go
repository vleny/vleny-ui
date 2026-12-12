package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeEditorPushSample builds the sample graph with the push gesture and a
// canvas grid the caller can widen.
func nodeEditorPushSample(t *testing.T, behavior NodeEditorBehavior, grid float64) (*graph.Graph, *NodeEditorState, *ui.Tester) {
	t.Helper()
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: st, AccessibleName: "Graph",
			Behavior: behavior,
			Style:    NodeEditorStyle{Background: NodeEditorBackground{Size: grid}},
		})
	}, 600, 400)
	tr.Frame()
	return g, st, tr
}

// TestNodeEditorPushOpensRoom slides the nodes past the press along the drag
// axis, leaves the nodes before it, and commits one undo step.
func TestNodeEditorPushOpensRoom(t *testing.T) {
	g, st, tr := nodeEditorPushSample(t, NodeEditorBehavior{PushItems: true}, 0)
	tr.Press(ui.Point{X: 250, Y: 300}, ui.Cmd|ui.Shift)
	tr.MoveTo(ui.Point{X: 350, Y: 300})
	tr.Release(ui.Point{X: 350, Y: 300})
	tr.Frame()
	if got := g.Node(1).Position; got != graph.Pt(80, 80) {
		t.Fatalf("push moved node before the line to %v, want (80,80)", got)
	}
	if got := g.Node(3).Position; got != graph.Pt(460, 80) {
		t.Fatalf("pushed node at %v, want (460,80)", got)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := g.Node(3).Position; got != graph.Pt(360, 80) {
		t.Fatalf("undo left node at %v, want (360,80)", got)
	}
	if st.CanUndo() {
		t.Fatalf("one push left more than one undo step")
	}
}

// TestNodeEditorPushLocksAxis confirms a mostly vertical drag moves nodes only
// down, however much the pointer drifts sideways.
func TestNodeEditorPushLocksAxis(t *testing.T) {
	g, _, tr := nodeEditorPushSample(t, NodeEditorBehavior{PushItems: true}, 0)
	tr.Press(ui.Point{X: 20, Y: 60}, ui.Cmd|ui.Shift)
	tr.MoveTo(ui.Point{X: 60, Y: 160})
	tr.Release(ui.Point{X: 60, Y: 160})
	tr.Frame()
	if got := g.Node(1).Position; got != graph.Pt(80, 180) {
		t.Fatalf("vertical push moved node to %v, want (80,180)", got)
	}
	if got := g.Node(3).Position; got != graph.Pt(360, 180) {
		t.Fatalf("vertical push moved node to %v, want (360,180)", got)
	}
}

// TestNodeEditorPushSnapsToGrid rounds the pushed distance to whole grid
// steps.
func TestNodeEditorPushSnapsToGrid(t *testing.T) {
	g, _, tr := nodeEditorPushSample(t, NodeEditorBehavior{PushItems: true, SnapToGrid: true}, 20)
	tr.Press(ui.Point{X: 250, Y: 300}, ui.Cmd|ui.Shift)
	tr.MoveTo(ui.Point{X: 263, Y: 300})
	tr.Release(ui.Point{X: 263, Y: 300})
	tr.Frame()
	if got := g.Node(3).Position; got != graph.Pt(380, 80) {
		t.Fatalf("snapped push moved node to %v, want (380,80)", got)
	}
}

// TestNodeEditorPushCancel restores the layout on Escape.
func TestNodeEditorPushCancel(t *testing.T) {
	g, _, tr := nodeEditorPushSample(t, NodeEditorBehavior{PushItems: true}, 0)
	tr.Press(ui.Point{X: 250, Y: 300}, ui.Cmd|ui.Shift)
	tr.MoveTo(ui.Point{X: 350, Y: 300})
	tr.Key(0, ui.KeyEscape)
	tr.Release(ui.Point{X: 350, Y: 300})
	tr.Frame()
	if got := g.Node(3).Position; got != graph.Pt(360, 80) {
		t.Fatalf("cancel left node at %v, want (360,80)", got)
	}
}

// TestNodeEditorPushDisabled confirms the gesture is off unless the host opts
// in: Ctrl+Shift then starts an additive marquee and moves nothing.
func TestNodeEditorPushDisabled(t *testing.T) {
	g, _, tr := nodeEditorPushSample(t, NodeEditorBehavior{}, 0)
	tr.Press(ui.Point{X: 250, Y: 300}, ui.Cmd|ui.Shift)
	tr.MoveTo(ui.Point{X: 350, Y: 300})
	tr.Release(ui.Point{X: 350, Y: 300})
	tr.Frame()
	if got := g.Node(3).Position; got != graph.Pt(360, 80) {
		t.Fatalf("disabled push moved node to %v, want (360,80)", got)
	}
}

// TestNodeEditorPushGrowsGroupFrame grows the frame around a pushed member,
// and one undo restores the node and the frame together.
func TestNodeEditorPushGrowsGroupFrame(t *testing.T) {
	g, st, tr := nodeEditorPushSample(t, NodeEditorBehavior{PushItems: true}, 0)
	st.Selection.AddNode(3)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr := onlyGroup(t, g)
	before := gr.Rect
	tr.Frame()
	tr.Press(ui.Point{X: 250, Y: 300}, ui.Cmd|ui.Shift)
	tr.MoveTo(ui.Point{X: 350, Y: 300})
	tr.Release(ui.Point{X: 350, Y: 300})
	tr.Frame()
	if got := gr.Rect.Right(); got != before.Right()+100 {
		t.Fatalf("frame right = %v, want %v", got, before.Right()+100)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if gr.Rect != before {
		t.Fatalf("undo left frame at %v, want %v", gr.Rect, before)
	}
}

// TestNodeEditorPushSkipsCollapsedMembers leaves the members of a folded group
// out, since the frame is what the canvas shows.
func TestNodeEditorPushSkipsCollapsedMembers(t *testing.T) {
	g, st, tr := nodeEditorPushSample(t, NodeEditorBehavior{PushItems: true}, 0)
	st.Selection.AddNode(3)
	if !st.GroupSelection() {
		t.Fatal("grouping failed")
	}
	gr := onlyGroup(t, g)
	if !st.SetGroupCollapsed(gr.ID, true) {
		t.Fatal("collapse failed")
	}
	frame := groupFrame(gr)
	tr.Frame()
	tr.Press(ui.Point{X: 20, Y: 300}, ui.Cmd|ui.Shift)
	tr.MoveTo(ui.Point{X: 120, Y: 300})
	tr.Release(ui.Point{X: 120, Y: 300})
	tr.Frame()
	if got := g.Node(3).Position; got != graph.Pt(360, 80) {
		t.Fatalf("folded member moved to %v, want (360,80)", got)
	}
	if groupFrame(gr) != frame {
		t.Fatalf("folded frame moved to %v, want %v", groupFrame(gr), frame)
	}
}

// TestNodeEditorPushLeavesNodePresses keeps a Ctrl+Shift press on a node a
// normal additive drag: pushing only starts on empty canvas.
func TestNodeEditorPushLeavesNodePresses(t *testing.T) {
	g, _, tr := nodeEditorPushSample(t, NodeEditorBehavior{PushItems: true}, 0)
	tr.Press(ui.Point{X: 150, Y: 95}, ui.Cmd|ui.Shift)
	tr.MoveTo(ui.Point{X: 190, Y: 95})
	tr.Release(ui.Point{X: 190, Y: 95})
	tr.Frame()
	if got := g.Node(1).Position; got != graph.Pt(120, 80) {
		t.Fatalf("node drag moved it to %v, want (120,80)", got)
	}
	if got := g.Node(3).Position; got != graph.Pt(360, 80) {
		t.Fatalf("pushing started on a node: node 3 at %v, want (360,80)", got)
	}
}
