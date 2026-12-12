package vlenyui

import (
	"image"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

func nodeMinimapTester(t *testing.T, g *graph.Graph, r *graph.Registry, st *NodeEditorState, readOnly bool) *ui.Tester {
	t.Helper()
	return ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Behavior: NodeEditorBehavior{Minimap: true, ReadOnly: readOnly}})
	}, 600, 400)
}

// nodeMinimapBox is where the overlay lands in a 600 by 400 canvas.
func nodeMinimapBox() graph.Rect {
	return graph.Rect{
		X: 600 - float64(nodeMinimapMargin) - float64(nodeMinimapWidth),
		Y: 400 - float64(nodeMinimapMargin) - float64(nodeMinimapHeight),
		W: float64(nodeMinimapWidth),
		H: float64(nodeMinimapHeight),
	}
}

// nodeMinimapFit repeats the fit the overlay draws with, so a test can derive
// the world point under an overlay pixel from graph positions alone.
func nodeMinimapFit(content graph.Rect) nodeMinimap {
	box := nodeMinimapBox()
	pad := float64(nodeMinimapPadding)
	aw, ah := box.W-2*pad, box.H-2*pad
	scale := math.Min(aw/content.W, ah/content.H)
	return nodeMinimap{
		content: content,
		scale:   scale,
		ox:      pad + (aw-content.W*scale)/2 - content.X*scale,
		oy:      pad + (ah-content.H*scale)/2 - content.Y*scale,
	}
}

func pointsClose(a, b graph.Point, eps float64) bool {
	return math.Abs(a.X-b.X) <= eps && math.Abs(a.Y-b.Y) <= eps
}

func TestNodeEditorMinimapOffByDefault(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	tr.ClickAt(ui.Point{X: 150, Y: 95})
	tr.Frame()
	if !st.Selection.HasNode(1) {
		t.Fatal("click did not select the source node")
	}

	// With no minimap, a click where it would be reaches the canvas.
	box := nodeMinimapBox()
	tr.ClickAt(ui.Point{X: float32(box.X + box.W/2), Y: float32(box.Y + box.H/2)})
	tr.Frame()
	if !st.Selection.Empty() {
		t.Fatalf("click in the minimap corner left %v selected", st.Selection.NodeIDs())
	}
	if got := st.View.Pan; got != (graph.Point{}) {
		t.Fatalf("click off the minimap panned the view to %v", got)
	}
}

// The viewport mark locates the view only while some content is out of
// sight; with the whole graph in view it would just trace the overlay's edge.
func TestNodeEditorMinimapViewportMark(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeMinimapTester(t, g, r, st, false)
	tr.Frame()

	m, ok := st.minimapMap(float64(nodeMinimapWidth), float64(nodeMinimapHeight))
	if !ok {
		t.Fatal("the sample graph did not fit the minimap")
	}
	centre, size := m.content.Center(), st.size
	box := nodeMinimapBox()

	st.View = graph.Viewport{Zoom: 6}.CenterOn(centre, size)
	st.Invalidate()
	tr.Frame()
	if !nodeMinimapTinted(tr.Image(), box) {
		t.Fatal("zoomed in, the overlay did not mark the view")
	}

	st.View = graph.Viewport{Zoom: 0.25}.CenterOn(centre, size)
	st.Invalidate()
	tr.Frame()
	if nodeMinimapTinted(tr.Image(), box) {
		t.Fatal("with the whole graph in view, the overlay marked the view")
	}
}

// nodeMinimapTinted reports whether the overlay paints any tinted ink in
// box. Its surface and node rects are neutral; only the viewport mark, the
// accent border, carries a hue.
func nodeMinimapTinted(img *image.RGBA, box graph.Rect) bool {
	for y := int(box.Y); y < int(box.Bottom()); y++ {
		for x := int(box.X); x < int(box.Right()); x++ {
			c := img.RGBAAt(x, y)
			if c.R != c.G || c.G != c.B {
				return true
			}
		}
	}
	return false
}

func TestNodeEditorMinimapClickRecenters(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeMinimapTester(t, g, r, st, false)
	tr.Frame()
	before := st.View.Normalized()

	box := nodeMinimapBox()
	tr.ClickAt(ui.Point{X: float32(box.X + box.W/2), Y: float32(box.Y + box.H/2)})
	tr.Frame()

	// The box centres the content, so its centre is the content's centre.
	want := before.CenterOn(g.Bounds(r).Center(), graph.Sz(600, 400))
	if !pointsClose(st.View.Pan, want.Pan, 1e-4) {
		t.Fatalf("click centred view on %v, want %v", st.View.Pan, want.Pan)
	}
	if st.View.Zoom != before.Zoom {
		t.Fatalf("click changed zoom to %v, want %v", st.View.Zoom, before.Zoom)
	}
}

func TestNodeEditorMinimapDragPans(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeMinimapTester(t, g, r, st, false)
	tr.Frame()
	before := st.View.Normalized()

	box := nodeMinimapBox()
	x0, y0 := float32(box.X+20), float32(box.Y+20)
	x1, y1 := x0+30, y0+18
	tr.Press(ui.Point{X: x0, Y: y0}, 0)
	tr.MoveTo(ui.Point{X: x1, Y: y1})
	tr.Release(ui.Point{X: x1, Y: y1})
	tr.Frame()

	fit := nodeMinimapFit(g.Bounds(r))
	world := fit.world(float64(x1)-box.X, float64(y1)-box.Y)
	want := before.CenterOn(world, graph.Sz(600, 400))
	if !pointsClose(st.View.Pan, want.Pan, 1e-4) {
		t.Fatalf("drag left the view at %v, want %v", st.View.Pan, want.Pan)
	}
}

func TestNodeEditorMinimapReadOnly(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeMinimapTester(t, g, r, st, true)
	tr.Frame()
	before := st.View.Normalized()
	start := g.Node(1).Position

	box := nodeMinimapBox()
	tr.ClickAt(ui.Point{X: float32(box.X + box.W/2), Y: float32(box.Y + box.H/2)})
	tr.Frame()

	want := before.CenterOn(g.Bounds(r).Center(), graph.Sz(600, 400))
	if !pointsClose(st.View.Pan, want.Pan, 1e-4) {
		t.Fatalf("read-only click left the view at %v, want %v", st.View.Pan, want.Pan)
	}
	if got := g.Node(1).Position; got != start {
		t.Fatalf("read-only minimap moved a node to %v", got)
	}
}

func TestNodeEditorMinimapKeepsCanvasFocus(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeMinimapTester(t, g, r, st, false)
	tr.Frame()
	tr.ClickAt(ui.Point{X: 150, Y: 95})
	tr.Frame()
	if !st.Selection.HasNode(1) {
		t.Fatal("click did not select the source node")
	}
	start := g.Node(1).Position

	box := nodeMinimapBox()
	tr.ClickAt(ui.Point{X: float32(box.X + box.W/2), Y: float32(box.Y + box.H/2)})
	tr.Frame()
	if !st.Selection.HasNode(1) {
		t.Fatal("the minimap cleared the canvas selection")
	}

	// A key still reaches the canvas, so the press left focus where it was.
	tr.Key(0, ui.KeyRight)
	tr.Frame()
	if got := g.Node(1).Position; got != start.Add(graph.Pt(1, 0)) {
		t.Fatalf("arrow key nudged the node to %v, want %v", got, start.Add(graph.Pt(1, 0)))
	}
}

func TestNodeEditorMinimapDoesNotStartNodeDrag(t *testing.T) {
	g, r := nodeEditorSample(t)
	// A third node's header sits under the overlay's top-left corner.
	third, err := g.NewNode(r, "sink", graph.Pt(400, 260))
	if err != nil {
		t.Fatal(err)
	}
	st := NewNodeEditorState()
	tr := nodeMinimapTester(t, g, r, st, false)
	tr.Frame()
	start := g.Node(third.ID).Position

	box := nodeMinimapBox()
	// (box.X+14, box.Y+14) is inside both the overlay and the node.
	tr.Press(ui.Point{X: float32(box.X + 14), Y: float32(box.Y + 14)}, 0)
	tr.MoveTo(ui.Point{X: float32(box.X + 64), Y: float32(box.Y + 44)})
	tr.Release(ui.Point{X: float32(box.X + 64), Y: float32(box.Y + 44)})
	tr.Frame()

	if got := g.Node(third.ID).Position; got != start {
		t.Fatalf("press on the minimap moved node %d to %v, want %v", third.ID, got, start)
	}

	// The same gesture without the overlay reaches the node body.
	g2, r2 := nodeEditorSample(t)
	under, err := g2.NewNode(r2, "sink", graph.Pt(400, 260))
	if err != nil {
		t.Fatal(err)
	}
	st2 := NewNodeEditorState()
	tr2 := nodeEditorTester(t, g2, r2, st2)
	tr2.Frame()
	tr2.Press(ui.Point{X: float32(box.X + 14), Y: float32(box.Y + 14)}, 0)
	tr2.MoveTo(ui.Point{X: float32(box.X + 64), Y: float32(box.Y + 44)})
	tr2.Release(ui.Point{X: float32(box.X + 64), Y: float32(box.Y + 44)})
	tr2.Frame()
	if got := g2.Node(under.ID).Position; got == graph.Pt(400, 260) {
		t.Fatal("the same press missed the node even without the minimap")
	}
}
