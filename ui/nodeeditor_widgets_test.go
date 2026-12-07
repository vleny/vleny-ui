package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

func nodeWidgetSample(t *testing.T) (*graph.Graph, *graph.Registry, graph.NodeID) {
	t.Helper()
	r := graph.NewRegistry()
	r.RegisterNode(graph.NodeType{
		ID: "knob", Name: "Knob", Version: 1, Size: graph.Sz(200, 120),
	})
	g := graph.New()
	n, err := g.NewNode(r, "knob", graph.Pt(80, 80))
	if err != nil {
		t.Fatal(err)
	}
	return g, r, n.ID
}

// knobWidgets puts one 100 by 32 button at the top of the node body.
func knobWidgets(hits *int) map[graph.NodeTypeID]NodeWidgets {
	return map[graph.NodeTypeID]NodeWidgets{
		"knob": func(NodeView) []NodeWidget {
			return []NodeWidget{{
				Key:  "hit",
				Rect: graph.Rect{X: 10, Y: 10, W: 100, H: 32},
				Build: func(w NodeWidgetView) ui.Element {
					b := Button("Hit", ButtonProps{})
					// TODO(mygo 1.0): this handler changes *hits, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						*hits++
					})
					return b
				},
			}}
		},
	}
}

func TestNodeEditorWidgetTakesInput(t *testing.T) {
	g, r, id := nodeWidgetSample(t)
	st := NewNodeEditorState()
	hits := 0
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: st, Label: "Graph",
			Widgets: knobWidgets(&hits),
		})
	}, 600, 400)
	tr.Frame()
	start := g.Nodes[id].Position
	// The button sits at world (90, 120) to (190, 152).
	if err := tr.Click("Hit"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if hits != 1 {
		t.Fatalf("widget click ran %d times, want 1", hits)
	}
	if got := g.Nodes[id].Position; got != start {
		t.Fatalf("widget click moved the node to %v, want %v", got, start)
	}

	// The wheel over a control that ignores it still pans the canvas.
	view := st.View
	tr.Wheel(ui.Point{X: 140, Y: 136}, 0, 40, false, 0)
	tr.Frame()
	if st.View.Pan == view.Pan {
		t.Fatal("wheel over a widget did not pan the canvas")
	}
	st.View = view
	tr.Frame()

	// The body around the control still belongs to the canvas.
	tr.Press(ui.Point{X: 240, Y: 175}, 0)
	tr.MoveTo(ui.Point{X: 260, Y: 185})
	tr.Release(ui.Point{X: 260, Y: 185})
	tr.Frame()
	moved := start.Add(graph.Pt(20, 10))
	if got := g.Nodes[id].Position; got != moved {
		t.Fatalf("body drag moved the node to %v, want %v", got, moved)
	}

	// The header does too.
	tr.Press(ui.Point{X: 170, Y: 105}, 0)
	tr.MoveTo(ui.Point{X: 250, Y: 145})
	tr.Release(ui.Point{X: 250, Y: 145})
	tr.Frame()
	if got := g.Nodes[id].Position; got != moved.Add(graph.Pt(80, 40)) {
		t.Fatalf("header drag moved the node to %v, want %v", got, moved.Add(graph.Pt(80, 40)))
	}

	// Zoomed in, the control follows the node and still takes the press.
	hits = 0
	st.View = graph.Viewport{Zoom: 2, Pan: graph.Pt(60, 60)}
	tr.Frame()
	btn := g.Nodes[id].Position.Add(graph.Pt(60, 56))
	at := st.View.WorldToScreen(btn)
	tr.ClickAt(ui.Point{X: float32(at.X), Y: float32(at.Y)})
	tr.Frame()
	if hits != 1 {
		t.Fatalf("zoomed widget click ran %d times, want 1", hits)
	}
}

func TestNodeEditorWidgetReadOnly(t *testing.T) {
	g, r, id := nodeWidgetSample(t)
	st := NewNodeEditorState()
	hits := 0
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: st, Label: "Graph", ReadOnly: true,
			Widgets: knobWidgets(&hits),
		})
	}, 600, 400)
	tr.Frame()
	start := g.Nodes[id].Position

	tr.ClickAt(ui.Point{X: 120, Y: 135})
	tr.Frame()
	if hits != 0 {
		t.Fatalf("read-only widget ran %d times, want 0", hits)
	}
	if got := g.Nodes[id].Position; got != start {
		t.Fatalf("read-only widget click moved the node to %v, want %v", got, start)
	}
}

func TestNodeEditorWidgetHiddenAtLowZoom(t *testing.T) {
	g, r, _ := nodeWidgetSample(t)
	st := NewNodeEditorState()
	built := 0
	widgets := map[graph.NodeTypeID]NodeWidgets{
		"knob": func(view NodeView) []NodeWidget {
			built++
			return []NodeWidget{{
				Key:  "hit",
				Rect: graph.Rect{X: 10, Y: 10, W: 100, H: 32},
				Build: func(w NodeWidgetView) ui.Element {
					return Button("Hit", ButtonProps{})
				},
			}}
		},
	}
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: st, Label: "Graph", Widgets: widgets,
		})
	}, 600, 400)
	tr.Frame()
	if built == 0 {
		t.Fatal("widgets were not built at zoom 1")
	}

	built = 0
	st.ZoomTo(0.4)
	tr.Frame()
	if built != 0 {
		t.Fatalf("widgets were built %d times below the floor, want 0", built)
	}
}

func TestNodeEditorCommitKeepsSelection(t *testing.T) {
	g, r, id := nodeWidgetSample(t)
	st := NewNodeEditorState()
	var changes []NodeEditorChange
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: st, Label: "Graph",
			Events: NodeEditorEvents{OnChange: func(ch NodeEditorChange) {
				changes = append(changes, ch)
			}},
		})
	}, 600, 400)
	tr.Frame()
	st.Selection.AddNode(id)

	cmd := graph.NewSetNodeData(g, id, map[string]any{"radius": 4.0}, "radius", "Set radius")
	if !st.Commit(cmd, NodeEditorChangeProperty, id) {
		t.Fatal("Commit refused a property edit")
	}
	if got := g.Nodes[id].Data["radius"]; got != 4.0 {
		t.Fatalf("data radius = %v, want 4", got)
	}
	if !st.Selection.HasNode(id) {
		t.Fatal("Commit cleared the selection")
	}
	if len(changes) != 1 || changes[0].Kind != NodeEditorChangeProperty || changes[0].Label != "Set radius" {
		t.Fatalf("changes = %+v, want one property change named Set radius", changes)
	}

	if !st.Undo() {
		t.Fatal("undo did not run the property edit")
	}
	if got := g.Nodes[id].Data["radius"]; got != nil {
		t.Fatalf("undo left radius = %v, want nil", got)
	}
}
