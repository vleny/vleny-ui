package vlenyui

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeEditorAutoPanSample builds a one-node graph with the auto-pan behaviour
// enabled, so the tester can drive a drag toward the canvas edge.
func nodeEditorAutoPanSample(t *testing.T) (*graph.Graph, *graph.Registry, *NodeEditorState, *ui.Tester) {
	t.Helper()
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: st, AccessibleName: "Graph",
			Behavior: NodeEditorBehavior{AutoPan: true},
		})
	}, 600, 400)
	return g, r, st, tr
}

// TestNodeEditorAutoPanDisabled confirms the zero behaviour leaves the view
// untouched when a drag sits at the edge.
func TestNodeEditorAutoPanDisabled(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	viewBefore := st.View
	tr.Press(ui.Point{X: 150, Y: 95}, 0)
	tr.MoveTo(ui.Point{X: 598, Y: 200})
	tr.Advance(4 * nodeAutoPanTick)
	tr.Release(ui.Point{X: 598, Y: 200})
	tr.Frame()
	if st.View != viewBefore {
		t.Fatalf("auto-pan without AutoPan moved the view from %v to %v", viewBefore, st.View)
	}
	_ = g
}

// TestNodeEditorAutoPanScrollsOnDrag confirms a held drag near the right edge
// scrolls the view rightward, and that the node's world position follows.
func TestNodeEditorAutoPanScrollsOnDrag(t *testing.T) {
	g, _, st, tr := nodeEditorAutoPanSample(t)
	tr.Frame()

	nodeBefore := g.Node(1).Position
	viewBefore := st.View
	tr.Press(ui.Point{X: 150, Y: 95}, 0)
	tr.MoveTo(ui.Point{X: 598, Y: 200})
	tr.Advance(8 * nodeAutoPanTick)
	tr.Release(ui.Point{X: 598, Y: 200})
	tr.Frame()

	if st.View.Pan.X == viewBefore.Pan.X {
		t.Fatalf("auto-pan did not pan the view; still %v", st.View)
	}
	if st.View.Pan.X <= viewBefore.Pan.X {
		t.Fatalf("auto-pan panned away from the edge: %v -> %v", viewBefore, st.View)
	}
	if g.Node(1).Position == nodeBefore {
		t.Fatalf("auto-pan did not move the node with the canvas")
	}
}

// TestNodeEditorAutoPanStopsInCenter stops the pointer in the middle of the
// canvas and checks the scheduled step does not run.
func TestNodeEditorAutoPanStopsInCenter(t *testing.T) {
	_, _, st, tr := nodeEditorAutoPanSample(t)
	tr.Frame()

	tr.Press(ui.Point{X: 150, Y: 95}, 0)
	tr.MoveTo(ui.Point{X: 300, Y: 200})
	tr.Advance(4 * nodeAutoPanTick)
	tr.Release(ui.Point{X: 300, Y: 200})
	tr.Frame()
	if st.View.Pan != (graph.Point{}) {
		t.Fatalf("auto-pan scrolled when the pointer was centred: %v", st.View)
	}
}

// TestNodeEditorAutoPanStopsOnRelease releases the pointer and advances the
// clock; no further panning should occur.
func TestNodeEditorAutoPanStopsOnRelease(t *testing.T) {
	_, _, st, tr := nodeEditorAutoPanSample(t)
	tr.Frame()

	tr.Press(ui.Point{X: 150, Y: 95}, 0)
	tr.MoveTo(ui.Point{X: 598, Y: 200})
	tr.Advance(4 * nodeAutoPanTick)
	tr.Release(ui.Point{X: 598, Y: 200})
	panAfterRelease := st.View
	tr.Advance(4 * nodeAutoPanTick)
	tr.Frame()
	if st.View != panAfterRelease {
		t.Fatalf("auto-pan kept scrolling after release: %v -> %v", panAfterRelease, st.View)
	}
}

// TestNodeEditorAutoPanMarquee checks that a marquee drag at the edge scrolls
// the view, so the selection box can grow past the visible area.
func TestNodeEditorAutoPanMarquee(t *testing.T) {
	_, _, st, tr := nodeEditorAutoPanSample(t)
	tr.Frame()

	viewBefore := st.View
	anchor := st.View.ScreenToWorld(graph.Point{X: 500, Y: 200})
	tr.Press(ui.Point{X: 500, Y: 200}, 0)
	tr.MoveTo(ui.Point{X: 598, Y: 200})
	tr.Advance(6 * nodeAutoPanTick)
	if st.View.Pan.X == viewBefore.Pan.X {
		t.Fatalf("auto-pan did not scroll during a marquee drag")
	}
	// The box's start stays over the same world point while the canvas
	// scrolls under it, so the box grows rather than sliding with the view.
	start := st.View.ScreenToWorld(st.input.drag.localStart)
	if start.Distance(anchor) > 1e-9 {
		t.Fatalf("marquee anchor drifted from %v to %v", anchor, start)
	}
	if math.Abs(st.input.marquee.X-anchor.X) > 1e-9 {
		t.Fatalf("marquee box starts at %v, want %v", st.input.marquee.X, anchor.X)
	}
	tr.Release(ui.Point{X: 598, Y: 200})
	tr.Frame()
}

// TestNodeEditorAutoPanLink confirms a pending wire drag near the edge
// scrolls the view, so the user can reach a distant port without lifting.
func TestNodeEditorAutoPanLink(t *testing.T) {
	_, _, st, tr := nodeEditorAutoPanSample(t)
	tr.Frame()

	viewBefore := st.View
	tr.Press(ui.Point{X: 260, Y: 120}, 0)
	tr.MoveTo(ui.Point{X: 598, Y: 120})
	tr.Advance(6 * nodeAutoPanTick)
	tr.Release(ui.Point{X: 598, Y: 120})
	tr.Frame()
	if st.View.Pan.X == viewBefore.Pan.X {
		t.Fatalf("auto-pan did not scroll during a link drag")
	}
}

// TestNodeEditorAutoPanStepRamps confirms the step grows with depth: a pointer
// deeper into the margin moves the view more per tick than one just inside.
func TestNodeEditorAutoPanStepRamps(t *testing.T) {
	_, _, st, tr := nodeEditorAutoPanSample(t)
	tr.Frame()

	// Shallow: one DIP inside the margin.
	st.input.lastLocal = graph.Point{X: float64(st.size.W) - float64(nodeAutoPanMargin) + 1, Y: float64(st.size.H) / 2}
	shallow := st.autoPanDelta()

	// Deep: at the very edge, the margin's full depth.
	st.input.lastLocal = graph.Point{X: float64(st.size.W), Y: float64(st.size.H) / 2}
	deep := st.autoPanDelta()

	if shallow.X == 0 {
		t.Fatalf("shallow delta was zero")
	}
	if deep.X <= shallow.X {
		t.Fatalf("deep step %v did not exceed shallow %v", deep, shallow)
	}
	want := float64(nodeAutoPanMaxStep)
	if math.Abs(deep.X-want) > 1e-9 {
		t.Fatalf("deep step %v did not cap at %v", deep.X, want)
	}
}

// TestNodeEditorAutoPanCancelsOnEscape confirms the scheduled step is gone
// after the gesture is cancelled, so advancing the clock does not pan.
func TestNodeEditorAutoPanCancelsOnEscape(t *testing.T) {
	_, _, st, tr := nodeEditorAutoPanSample(t)
	tr.Frame()

	tr.Press(ui.Point{X: 150, Y: 95}, 0)
	tr.MoveTo(ui.Point{X: 598, Y: 200})
	tr.Advance(2 * nodeAutoPanTick)
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	panAfterEscape := st.View
	tr.Advance(4 * nodeAutoPanTick)
	tr.Frame()
	if st.View != panAfterEscape {
		t.Fatalf("auto-pan kept scrolling after Escape: %v -> %v", panAfterEscape, st.View)
	}
}

// TestNodeEditorAutoPanRampClampsToSmallCanvas shrinks the margin when the
// canvas is narrower than twice the default, so the two edges never overlap.
func TestNodeEditorAutoPanRampClampsToSmallCanvas(t *testing.T) {
	_, _, st, tr := nodeEditorAutoPanSample(t)
	// A tiny canvas: the margin must halve to fit.
	st.size = graph.Size{W: 40, H: 40}
	st.input.lastLocal = graph.Point{X: 39, Y: 20}
	d := st.autoPanDelta()
	if d.X == 0 {
		t.Fatalf("small canvas produced no delta near the right edge")
	}
	if d.X > float64(nodeAutoPanMaxStep) {
		t.Fatalf("small canvas delta %v exceeded the max step %v", d.X, nodeAutoPanMaxStep)
	}
	_ = tr
}
