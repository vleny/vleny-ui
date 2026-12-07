package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

func TestNodeEditorBackgroundDefaults(t *testing.T) {
	st := &NodeEditorState{}
	if got := st.backgroundStyle(); got != NodeEditorBackgroundLines {
		t.Fatalf("zero background style = %v, want lines", got)
	}
	if got := st.gridSize(); got != float64(nodeGridSize) {
		t.Fatalf("zero grid size = %v, want the token", got)
	}
	if got := st.backgroundMajorEvery(); got != int(nodeGridMajorEvery) {
		t.Fatalf("zero major every = %d, want the token", got)
	}

	st.props.GridSize = 32
	if got := st.gridSize(); got != 32 {
		t.Fatalf("GridSize = %v, want 32", got)
	}
	st.props.Background.Size = 48
	if got := st.gridSize(); got != 48 {
		t.Fatalf("Background.Size = %v, want 48 to win over GridSize", got)
	}

	st.props.Background.MajorEvery = 4
	if got := st.backgroundMajorEvery(); got != 4 {
		t.Fatalf("MajorEvery = %d, want 4", got)
	}

	st.props.Background.Style = NodeEditorBackgroundDots
	if got := st.backgroundStyle(); got != NodeEditorBackgroundDots {
		t.Fatalf("background style = %v, want dots", got)
	}
	st.props.HideGrid = true
	if got := st.backgroundStyle(); got != NodeEditorBackgroundNone {
		t.Fatalf("HideGrid style = %v, want none", got)
	}
}

func TestNodeEditorBackgroundGridStep(t *testing.T) {
	st := &NodeEditorState{}
	st.props.Background.Size = 20

	vis := graph.Rect{X: 0, Y: 0, W: 1200, H: 800}
	if got := st.gridStep(vis, 1, false); got != 20 {
		t.Fatalf("step at 1x = %v, want 20", got)
	}
	// 20 * 0.25 is below the 12 DIP floor, so the step doubles twice.
	if got := st.gridStep(vis, 0.25, false); got != 80 {
		t.Fatalf("step at 0.25x = %v, want 80", got)
	}

	// A huge view exceeds the mark cap; the step grows by five until the
	// intersection count fits.
	huge := graph.Rect{X: 0, Y: 0, W: 5000, H: 5000}
	if got := st.gridStep(huge, 1, true); got != 100 {
		t.Fatalf("mark step on a huge view = %v, want 100", got)
	}
	// The same view is within the line cap, so lines keep the base step.
	if got := st.gridStep(huge, 1, false); got != 20 {
		t.Fatalf("line step on a huge view = %v, want 20", got)
	}
}

func TestNodeEditorBackgroundGridRange(t *testing.T) {
	r := nodeGridRangeFor(graph.Rect{X: 5, Y: 5, W: 50, H: 30}, 20)
	if r.x0 != 0 || r.y0 != 0 || r.x1 != 60 || r.y1 != 40 {
		t.Fatalf("range = %+v, want 0..60 by 0..40", r)
	}
	if r.cols != 4 || r.rows != 3 {
		t.Fatalf("range counts = %dx%d, want 4x3", r.cols, r.rows)
	}
}

func TestNodeEditorBackgroundRendererGetsView(t *testing.T) {
	g, r := nodeEditorSample(t)
	var views []NodeEditorBackgroundView
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: NewNodeEditorState(), Label: "Graph",
			Background: NodeEditorBackground{Style: NodeEditorBackgroundDots, Size: 24},
			HideGrid:   true,
			BackgroundRenderer: func(_ *ui.Painter, v NodeEditorBackgroundView) {
				views = append(views, v)
			},
		})
	}, 600, 400)
	tr.Frame()

	if len(views) == 0 {
		t.Fatal("background renderer never ran, or HideGrid suppressed it")
	}
	v := views[0]
	if v.Area.W != 600 || v.Area.H != 400 {
		t.Fatalf("area = %v, want 600x400", v.Area)
	}
	want := v.View.Visible(graph.Sz(600, 400))
	if v.Visible != want {
		t.Fatalf("visible = %+v, want %+v", v.Visible, want)
	}
	if v.GridSize != 24 {
		t.Fatalf("grid size = %v, want 24", v.GridSize)
	}
	if v.Size != graph.Sz(600, 400) {
		t.Fatalf("size = %v, want 600x400", v.Size)
	}
	if v.Theme == nil {
		t.Fatal("renderer view has no theme")
	}
}

func TestNodeEditorBackgroundStylesPaint(t *testing.T) {
	g, r := nodeEditorSample(t)
	styles := []NodeEditorBackgroundStyle{
		NodeEditorBackgroundLines,
		NodeEditorBackgroundNone,
		NodeEditorBackgroundDots,
		NodeEditorBackgroundCross,
		NodeEditorBackgroundGraphPaper,
	}
	for _, style := range styles {
		style := style
		t.Run(backgroundStyleName(style), func(t *testing.T) {
			tr := ui.NewTester(func() {
				NodeEditor(NodeEditorProps{
					Graph: g, Registry: r, State: NewNodeEditorState(), Label: "Graph",
					Background: NodeEditorBackground{Style: style, MajorEvery: 4},
				})
			}, 600, 400)
			tr.Frame()
		})
	}
}

func backgroundStyleName(style NodeEditorBackgroundStyle) string {
	switch style {
	case NodeEditorBackgroundNone:
		return "none"
	case NodeEditorBackgroundDots:
		return "dots"
	case NodeEditorBackgroundCross:
		return "cross"
	case NodeEditorBackgroundGraphPaper:
		return "graph-paper"
	default:
		return "lines"
	}
}
