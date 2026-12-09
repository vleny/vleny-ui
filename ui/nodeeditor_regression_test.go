package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// A middle-button pan starts at the press, so the first move pans by the
// pointer's movement and not from a stale or zero anchor.
func TestNodeEditorMiddlePanUsesPressAnchor(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	before := st.View
	tr.PressButton(ui.Point{X: 100, Y: 100}, 2, 1)
	tr.MoveTo(ui.Point{X: 130, Y: 120})
	tr.ReleaseButton(ui.Point{X: 130, Y: 120}, 2)
	tr.Frame()

	want := before.PanBy(graph.Pt(30, 20))
	if st.View != want {
		t.Fatalf("middle pan left view %+v, want %+v", st.View, want)
	}
}

// Space-drag pans by the pointer's movement from the press too.
func TestNodeEditorSpacePanUsesPressAnchor(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()
	tr.ClickAt(ui.Point{X: 20, Y: 20})
	tr.KeyPress(0, ui.KeySpace)
	if !st.input.space {
		t.Fatal("space did not arm the pan")
	}

	before := st.View
	tr.PressButton(ui.Point{X: 100, Y: 100}, 0, 1)
	tr.MoveTo(ui.Point{X: 130, Y: 120})
	tr.ReleaseButton(ui.Point{X: 130, Y: 120}, 0)
	tr.KeyRelease(0, ui.KeySpace)
	tr.Frame()

	want := before.PanBy(graph.Pt(30, 20))
	if st.View != want {
		t.Fatalf("space pan left view %+v, want %+v", st.View, want)
	}
}

// A held Space does not survive the canvas losing focus, where its key-up goes
// somewhere else; the next drag is a gesture, not a pan.
func TestNodeEditorSpaceClearsOnFocusLoss(t *testing.T) {
	g, r, _ := nodeWidgetSample(t)
	st := NewNodeEditorState()
	hits := 0
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Style: NodeEditorStyle{Widgets: knobWidgets(&hits)}})
	}, 600, 400)
	tr.Frame()
	tr.ClickAt(ui.Point{X: 20, Y: 20})
	tr.KeyPress(0, ui.KeySpace)
	if !st.input.space {
		t.Fatal("space did not arm the pan")
	}

	// Pressing the inline control moves the focus out of the canvas.
	if err := tr.Click("Hit"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if st.input.space {
		t.Fatal("space stayed armed after the canvas lost focus")
	}

	before := st.View
	tr.Press(ui.Point{X: 20, Y: 20}, 0)
	tr.MoveTo(ui.Point{X: 80, Y: 60})
	tr.Release(ui.Point{X: 80, Y: 60})
	tr.Frame()
	if st.View.Pan != before.Pan {
		t.Fatalf("a drag after focus loss panned to %v, want %v", st.View.Pan, before.Pan)
	}
}

// Hovering repaints the canvas without remaking the inline controls, so a
// focused control keeps the focus and the text being typed.
func TestNodeEditorWidgetKeepsFocusAcrossHover(t *testing.T) {
	g, r, _ := nodeWidgetSample(t)
	st := NewNodeEditorState()
	value := ui.NewSignal("")
	widgets := map[graph.NodeTypeID]NodeWidgets{
		"knob": func(NodeView) []NodeWidget {
			return []NodeWidget{{
				Key:  "name",
				Rect: graph.Rect{X: 10, Y: 10, W: 100, H: 32},
				Build: func(w NodeWidgetView) ui.Element {
					return ui.TextInput(value).Label("Name")
				},
			}}
		},
	}
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Style: NodeEditorStyle{Widgets: widgets}})
	}, 600, 400)
	tr.Frame()

	if err := tr.Click("Name"); err != nil {
		t.Fatal(err)
	}
	tr.Type("abc")
	tr.Frame()
	if got := value.Peek(); got != "abc" {
		t.Fatalf("widget value = %q, want abc", got)
	}
	if !tr.Focused("Name") {
		t.Fatal("the widget lost the focus while it was being typed into")
	}

	// Moving the pointer over the node header changes the canvas hover.
	tr.MoveTo(ui.Point{X: 150, Y: 90})
	tr.Frame()
	if !tr.Focused("Name") {
		t.Fatal("hovering the canvas dropped the widget's focus")
	}
	if got := value.Peek(); got != "abc" {
		t.Fatalf("hovering the canvas changed the widget value to %q", got)
	}
}

// Removing a port drops its projected centre, so neither a hit test nor a
// link search finds it after the next rebuild.
func TestNodeEditorRemovedPortLeavesGeometry(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tr := nodeEditorTester(t, g, r, st)
	tr.Frame()

	source := g.Node(1)
	if source == nil || len(source.Ports) != 1 {
		t.Fatalf("source node ports = %v, want one", source)
	}
	pid := source.Ports[0]
	at, ok := st.proj.geom[source.ID].ports[pid]
	if !ok {
		t.Fatal("the source port has no projected centre")
	}
	if hit := st.hitTest(at); hit.kind != hitPort || hit.port != pid {
		t.Fatalf("hit test at the port = %+v, want the source port", hit)
	}

	g.RemovePort(pid)
	st.Invalidate()
	tr.Frame()

	if hit := st.hitTest(at); hit.kind == hitPort {
		t.Fatalf("hit test at the removed port still found %+v", hit)
	}
	if port, _, _, ok := st.nearestPort(at, 20, 0); ok {
		t.Fatalf("nearest port at the removed centre found %d", port)
	}
}

// Invalidate reports a View the host wrote directly, and a repaint-only
// invalidate does not repeat it.
func TestNodeEditorInvalidateReportsView(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	var views []graph.Viewport
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Events: NodeEditorEvents{OnViewportChange: func(v graph.Viewport) {
			views = append(views, v)
		}}})
	}, 600, 400)
	tr.Frame()
	if len(views) != 0 {
		t.Fatalf("the initial view reported %v, want nothing", views)
	}

	want := graph.Viewport{Pan: graph.Pt(40, 25), Zoom: 1.5}
	st.View = want
	st.Invalidate()
	if len(views) != 1 || views[0] != want {
		t.Fatalf("viewport reports = %v, want the written view %+v", views, want)
	}

	st.Invalidate()
	if len(views) != 1 {
		t.Fatalf("a repaint-only invalidate reported %v again", views)
	}
}
