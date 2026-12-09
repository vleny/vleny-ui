package vlenyui

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// A finger on empty canvas pans the view instead of starting a marquee: a
// phone has no wheel and no modifier for the background drag.
func TestNodeEditorTouchDragPans(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	tr.UsePointer(ui.PointerTouch, 0.5)
	tr.PressButton(ui.Point{X: 20, Y: 20}, 0, 1)
	tr.MoveTo(ui.Point{X: 30, Y: 30}) // past the finger's slop; the pan starts here
	tr.Frame()
	tr.MoveTo(ui.Point{X: 60, Y: 60})
	tr.Frame()
	tr.ReleaseButton(ui.Point{X: 60, Y: 60}, 0)
	tr.Frame()

	if st.input.mode != modeIdle {
		t.Fatalf("the finger left the editor in mode %v", st.input.mode)
	}
	if st.View.Pan != graph.Pt(-30, -30) {
		t.Fatalf("pan is %v, want (-30,-30)", st.View.Pan)
	}
	if st.View.Normalized().Zoom != 1 {
		t.Fatalf("a one-finger drag zoomed to %v", st.View.Normalized().Zoom)
	}
	if !st.Selection.Empty() {
		t.Fatalf("panning selected %d entities", st.Selection.Count())
	}
	if got := g.Node(1).Position; got != graph.Pt(80, 80) {
		t.Fatalf("panning moved the node to %v", got)
	}
}

// A finger that starts on a node still drags it, after the longer finger slop.
func TestNodeEditorTouchDragsNode(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	tr.FingerDown(ui.Point{X: 150, Y: 95})
	tr.Frame()
	tr.FingerMove(ui.Point{X: 230, Y: 175})
	tr.Frame()
	tr.FingerUp(ui.Point{X: 230, Y: 175})
	tr.Frame()

	if got := g.Node(1).Position; got != graph.Pt(160, 160) {
		t.Fatalf("the finger moved the node to %v, want (160,160)", got)
	}
}

// A port takes a finger a few DIPs beside it, where a mouse would miss.
func TestNodeEditorTouchPortTargetsAreLarger(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	tr.UsePointer(ui.PointerTouch, 0.5)
	tr.PressButton(ui.Point{X: 274, Y: 120}, 0, 1) // 14 DIP beside the source's out port
	tr.Frame()
	if st.input.mode != modeLink {
		t.Fatalf("a finger beside the port started mode %v, want link", st.input.mode)
	}
	tr.ReleaseButton(ui.Point{X: 274, Y: 120}, 0)
	tr.Frame()

	mouse := NewNodeEditorState()
	mtr := nodeEditorTester(t, g, r, mouse)
	mtr.Frame()
	mtr.Press(ui.Point{X: 274, Y: 120}, 0)
	mtr.Frame()
	if mouse.input.mode != modePressEmpty {
		t.Fatalf("a mouse beside the port started mode %v, want empty press", mouse.input.mode)
	}
	mtr.Release(ui.Point{X: 274, Y: 120})
	mtr.Frame()
}

// Two fingers scale around their midpoint and pan with it; the graph and the
// selection stay where they were.
func TestNodeEditorTouchPinchZooms(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	tr.FingerDown(ui.Point{X: 300, Y: 200})
	tr.Touch(1, ui.TouchBegan, ui.Point{X: 260, Y: 200})
	tr.Touch(2, ui.TouchBegan, ui.Point{X: 340, Y: 200})
	tr.Frame()
	if !st.input.pinch.active {
		t.Fatal("two fingers did not start a pinch")
	}
	if !st.Selection.Empty() {
		t.Fatalf("starting a pinch left %d entities selected", st.Selection.Count())
	}
	anchor := graph.Pt(300, 200)
	worldBefore := st.View.ScreenToWorld(anchor)

	tr.Touch(1, ui.TouchMoved, ui.Point{X: 220, Y: 200})
	tr.Touch(2, ui.TouchMoved, ui.Point{X: 380, Y: 200})
	tr.Frame()

	if got := st.View.Normalized().Zoom; math.Abs(got-2) > 1e-6 {
		t.Fatalf("spreading the fingers to twice their span zoomed to %v, want 2", got)
	}
	worldAfter := st.View.ScreenToWorld(anchor)
	if d := worldBefore.Distance(worldAfter); d > 1e-6 {
		t.Fatalf("the pinch moved the world under its midpoint by %v", d)
	}
	if got := g.Node(1).Position; got != graph.Pt(80, 80) {
		t.Fatalf("the pinch moved a node to %v", got)
	}

	tr.Touch(1, ui.TouchEnded, ui.Point{X: 220, Y: 200})
	tr.Touch(2, ui.TouchEnded, ui.Point{X: 380, Y: 200})
	tr.FingerUp(ui.Point{X: 300, Y: 200})
	tr.Frame()
	if st.input.pinch.active {
		t.Fatal("the pinch did not end when the fingers lifted")
	}
}

// A finger held still opens the context menu, where a mouse would right-click.
func TestNodeEditorTouchLongPressOpensMenu(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	var got NodeEditorMenu
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Events: NodeEditorEvents{OnContextMenu: func(m NodeEditorMenu) { got = m }}})
	}, 600, 400)
	tr.Frame()

	tr.UsePointer(ui.PointerTouch, 0.5)
	tr.PressButton(ui.Point{X: 150, Y: 95}, 0, 1)
	tr.Advance(nodeLongPressDelay + 20*time.Millisecond)
	tr.Frame()

	if got.Target.Kind != graph.EntityNode || got.Target.Node() != 1 {
		t.Fatalf("the long press opened a menu on %+v, want node 1", got.Target)
	}
	if st.input.mode != modeIdle {
		t.Fatalf("the long press left mode %v", st.input.mode)
	}

	tr.ReleaseButton(ui.Point{X: 150, Y: 95}, 0)
	tr.Frame()
}

// With no host menu, a finger resting on empty canvas opens the add palette:
// a phone has no right button to find it with, and a double tap is easy to
// miss.
func TestNodeEditorTouchLongPressOpensAdd(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Labels: NodeEditorLabels{
			AddTitle: "Add", AddPlaceholder: "Search", AddEmpty: "None",
		}, Behavior: NodeEditorBehavior{AddSearch: true}})
	}, 600, 400)
	tr.Frame()

	tr.UsePointer(ui.PointerTouch, 0.5)
	tr.PressButton(ui.Point{X: 300, Y: 200}, 0, 1)
	tr.Advance(nodeLongPressDelay + 20*time.Millisecond)
	tr.Frame()

	if !st.overlay.addOpen.Peek() {
		t.Fatal("the resting finger did not open the add palette")
	}
	if got := st.overlay.addWorld; got != graph.Pt(300, 200) {
		t.Fatalf("the palette opened at %v, want (300,200)", got)
	}
	if st.input.mode != modeIdle {
		t.Fatalf("the long press left mode %v", st.input.mode)
	}

	tr.ReleaseButton(ui.Point{X: 300, Y: 200}, 0)
	tr.Frame()
}
