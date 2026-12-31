package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/graph"
)

// touchStroke drags a finger across the screen in a few steps, as past the
// touch slop, and lifts it.
func touchStroke(tt *ui.Tester, from, to ui.Point) {
	tt.FingerDown(from)
	for i := 1; i <= 4; i++ {
		f := float32(i) / 4
		tt.FingerMove(ui.Point{
			X: from.X + (to.X-from.X)*f,
			Y: from.Y + (to.Y-from.Y)*f,
		})
	}
	tt.FingerUp(to)
	tt.Frame()
}

// A finger dragging a scrub label sideways scrubs it rather than scrolling
// the view around it; a finger dragging it up scrolls the view instead and
// leaves the value alone.
func TestScrubLabelTouchDragClaimsHorizontal(t *testing.T) {
	value := ui.NewSignal(50.0)
	scroll := ui.NewScrollState()
	var tt *ui.Tester
	tt = ui.NewTester(func() {
		ui.ScrollView().TrackScroll(scroll).Style(style.Height(200)).Children(func() {
			ScrubLabel(value, 0, 100, 1, ScrubLabelProps{}).Label("Opacity")
			ui.Box().Style(style.Height(500), style.NoShrink(true))
		})
	}, 480, 200)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Opacity")
	if !ok {
		t.Fatal("the label is not a slider named Opacity")
	}
	x, y := info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2

	touchStroke(tt, ui.Point{X: x, Y: y}, ui.Point{X: x + ScrubTravel/4, Y: y + 2})
	if got := value.Get(); got != 75 {
		t.Fatalf("a touch drag right set %v, want 75", got)
	}
	if got := scroll.Y(); got != 0 {
		t.Fatalf("a horizontal touch drag on the label scrolled the view to %v", got)
	}

	value.Set(50)
	touchStroke(tt, ui.Point{X: x, Y: y}, ui.Point{X: x, Y: y - 80})
	if got := value.Get(); got != 50 {
		t.Fatalf("a vertical touch drag changed the value to %v, want 50", got)
	}
	if got := scroll.Y(); got <= 0 {
		t.Fatalf("a vertical touch drag on the label did not scroll the view (Y = %v)", got)
	}
}

// A finger dragging a range slider knob sideways moves it rather than
// scrolling the view around it; a finger crossing the track scrolls the view
// instead.
func TestRangeSliderTouchDragClaimsHorizontal(t *testing.T) {
	low, high := ui.NewSignal(2.0), ui.NewSignal(8.0)
	scroll := ui.NewScrollState()
	tt := ui.NewTester(func() {
		ui.ScrollView().TrackScroll(scroll).Style(style.Height(200)).Children(func() {
			RangeSlider(low, high, 0, 10, RangeSliderProps{Step: 1, Label: "Price"}).
				Style(style.Width(300), style.NoShrink(true))
			ui.Box().Style(style.Height(500), style.NoShrink(true))
		})
	}, 400, 200)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Price minimum")
	if !ok {
		t.Fatal("no knob named Price minimum")
	}
	x, y := info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2

	touchStroke(tt, ui.Point{X: x, Y: y}, ui.Point{X: x + 90, Y: y + 2})
	if got := low.Get(); got <= 2 {
		t.Fatalf("a touch drag right left the low knob at %v, want it to move", got)
	}
	if got := scroll.Y(); got != 0 {
		t.Fatalf("a horizontal touch drag on the knob scrolled the view to %v", got)
	}

	touchStroke(tt, ui.Point{X: x, Y: y}, ui.Point{X: x, Y: y - 80})
	if got := scroll.Y(); got <= 0 {
		t.Fatalf("a vertical touch drag on the knob did not scroll the view (Y = %v)", got)
	}
}

// A finger dragging the saturation square moves the color both ways rather
// than scrolling the view around it; a finger dragging the hue bar sideways
// sets the hue rather than scrolling the view.
func TestColorPickerTouchDrag(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	scroll := ui.NewScrollState()
	tt := ui.NewTester(func() {
		ui.ScrollView().TrackScroll(scroll).Style(style.Height(400)).Children(func() {
			ColorPicker(col, ColorPickerProps{
				Width:  240,
				Labels: ColorPickerLabels{Area: "Saturation", Hue: "Hue"},
			})
			ui.Box().Style(style.Height(600), style.NoShrink(true))
		})
	}, 400, 400)
	area, ok := tt.AccessByRole(ui.RoleSlider, "Saturation")
	if !ok {
		t.Fatal("the picker did not expose its saturation square")
	}
	from := ui.Point{X: area.Bounds.X + area.Bounds.W*0.25, Y: area.Bounds.Y + area.Bounds.H*0.25}
	touchStroke(tt, from, ui.Point{X: from.X + area.Bounds.W*0.5, Y: from.Y + area.Bounds.H*0.5})
	if got := scroll.Y(); got != 0 {
		t.Fatalf("a touch drag on the square scrolled the view to %v", got)
	}
	want := hsva{h: 0, s: 0.75, v: 0.25, a: 1}.color()
	if !colorsClose(col.Get(), want, 3) {
		t.Fatalf("color = %v, want %v", col.Get(), want)
	}

	hue, ok := tt.AccessByRole(ui.RoleSlider, "Hue")
	if !ok {
		t.Fatal("the picker did not expose its hue bar")
	}
	hx, hy := hue.Bounds.X+hue.Bounds.W*0.1, hue.Bounds.Y+hue.Bounds.H/2
	touchStroke(tt, ui.Point{X: hx, Y: hy}, ui.Point{X: hx + hue.Bounds.W*0.5, Y: hy + 2})
	if got := scroll.Y(); got != 0 {
		t.Fatalf("a horizontal touch drag on the hue bar scrolled the view to %v", got)
	}
	if got := hsvFromColor(hsva{}, col.Get()).h; got < 180 || got > 240 {
		t.Fatalf("hue after dragging the bar = %v, want near 216", got)
	}
}

// nodeEditorScroller puts a node editor inside a vertical scroll view with
// room to scroll below it, so a finger crossing the canvas can either pan the
// graph or scroll the view.
func nodeEditorScroller(t *testing.T, g *graph.Graph, r *graph.Registry, st *NodeEditorState) (*ui.Tester, *ui.ScrollState) {
	t.Helper()
	scroll := ui.NewScrollState()
	tt := ui.NewTester(func() {
		ui.ScrollView().TrackScroll(scroll).Style(style.Width(600), style.Height(300)).Children(func() {
			ui.Box().Style(style.Width(600), style.Height(400), style.NoShrink(true)).Children(func() {
				NodeEditor(NodeEditorProps{Graph: g, Registry: r, State: st, AccessibleName: "Graph", Behavior: NodeEditorBehavior{Minimap: true}})
			})
			ui.Box().Style(style.Height(400), style.NoShrink(true))
		})
	}, 600, 300)
	return tt, scroll
}

// A finger dragging the canvas pans the graph rather than scrolling the view
// around the editor.
func TestNodeEditorTouchDragClaimsBothAxes(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tt, scroll := nodeEditorScroller(t, g, r, st)
	tt.Frame()

	touchStroke(tt, ui.Point{X: 20, Y: 20}, ui.Point{X: 60, Y: 60})
	if got := scroll.Y(); got != 0 {
		t.Fatalf("a touch drag on the canvas scrolled the view to %v", got)
	}
	if st.View.Pan == graph.Pt(0, 0) {
		t.Fatal("a touch drag on the canvas did not pan the graph")
	}
}

// A finger dragging the minimap overlay pans the graph rather than scrolling
// the view around the editor.
func TestNodeEditorMinimapTouchDrag(t *testing.T) {
	g, r := nodeEditorSample(t)
	st := NewNodeEditorState()
	tt, scroll := nodeEditorScroller(t, g, r, st)
	tt.Frame()
	before := st.View.Normalized()

	box := nodeMinimapBox()
	from := ui.Point{X: float32(box.X + 20), Y: float32(box.Y + 20)}
	to := ui.Point{X: from.X + 30, Y: from.Y + 18}
	touchStroke(tt, from, to)
	if got := scroll.Y(); got != 0 {
		t.Fatalf("a touch drag on the minimap scrolled the view to %v", got)
	}
	if st.View == before {
		t.Fatal("a touch drag on the minimap did not pan the graph")
	}
}
