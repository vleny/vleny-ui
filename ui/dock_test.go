package vlenyui

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dockSample is a horizontal split: Alpha and Beta on the left, Gamma on the
// right.
func dockSample() *DockLayout {
	return &DockLayout{Root: NewDockSplit(false, 50,
		NewDockTabset(
			DockTab{ID: "a", Title: "Alpha"},
			DockTab{ID: "b", Title: "Beta"},
		),
		NewDockTabset(DockTab{ID: "c", Title: "Gamma"}),
	)}
}

// dockSampleProps draws each tab's title and names the kit's own controls.
func dockSampleProps() DockProps {
	return DockProps{
		Content: func(t DockTab) { ui.Text("body " + t.Title) },
		Labels: DockLabels{
			CloseTab:   func(t DockTab) string { return "Close " + t.Title },
			FloatTab:   func(t DockTab) string { return "Float " + t.Title },
			PinTab:     "Pin",
			UnpinTab:   "Unpin",
			Maximize:   "Maximize",
			Restore:    "Restore",
			MoveTo:     "Move to",
			MoveLeft:   "Left",
			MoveRight:  "Right",
			MoveTop:    "Top",
			MoveBottom: "Bottom",
		},
	}
}

func dockTester(layout *DockLayout, p DockProps, w, h float32) *ui.Tester {
	return ui.NewTester(func() {
		Dock(layout, p)
	}, w, h)
}

// dockTab returns the bounds of the tab named name.
func dockTab(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTab, name)
	if !ok {
		t.Fatalf("no tab named %q", name)
	}
	return info.Bounds
}

// dockPanel returns the bounds of the body named name.
func dockPanel(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTabPanel, name)
	if !ok {
		t.Fatalf("no panel named %q", name)
	}
	return info.Bounds
}

// dockClickTab clicks the middle of the tab named name.
func dockClickTab(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	r := dockTab(t, tt, name)
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
}

// dockDrag drags from the middle of one box to the middle of another.
func dockDragTo(tt *ui.Tester, from, to ui.Rect) {
	tt.Press(ui.Point{X: from.X + from.W/2, Y: from.Y + from.H/2}, 0)
	tt.MoveTo(ui.Point{X: to.X + to.W/2, Y: to.Y + to.H/2})
	tt.Release(ui.Point{X: to.X + to.W/2, Y: to.Y + to.H/2})
}

// The two children of a horizontal split share the width, and the second
// follows the first.
func TestDockSplitGeometry(t *testing.T) {
	layout := dockSample()
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	left := dockPanel(t, tt, "Alpha")
	right := dockPanel(t, tt, "Gamma")
	if left.W < 300 || left.W > 420 {
		t.Errorf("left panel width = %v, want near 400", left.W)
	}
	if right.W < 300 || right.W > 420 {
		t.Errorf("right panel width = %v, want near 400", right.W)
	}
	if right.X <= left.X+left.W {
		t.Errorf("right panel at %v does not follow the left one ending at %v",
			right.X, left.X+left.W)
	}
}

// A vertical split stacks its children.
func TestDockVerticalSplit(t *testing.T) {
	layout := &DockLayout{Root: NewDockSplit(true, 40,
		NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		NewDockTabset(DockTab{ID: "b", Title: "Beta"}),
	)}
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	top := dockPanel(t, tt, "Alpha")
	bottom := dockPanel(t, tt, "Beta")
	if top.Y >= bottom.Y {
		t.Errorf("top panel at %v does not sit above the bottom one at %v", top.Y, bottom.Y)
	}
	if top.H > 300 {
		t.Errorf("top panel height = %v, want at most 300 for a 40 percent share", top.H)
	}
}

// A click on a tab chooses it and the body follows.
func TestDockClickChoosesTab(t *testing.T) {
	layout := dockSample()
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	dockClickTab(t, tt, "Beta")
	if got := layout.Root.First.Selected; got != 1 {
		t.Fatalf("left tabset selected = %d after clicking Beta, want 1", got)
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Beta"); !ok {
		t.Error("the Beta body is not shown")
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Alpha"); ok {
		t.Error("the Alpha body is still shown")
	}
}

// Tab and the arrow keys walk the strip and choose as they go.
func TestDockKeysChooseTab(t *testing.T) {
	layout := dockSample()
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if got := layout.Root.First.Selected; got != 1 {
		t.Fatalf("selected = %d after the right arrow, want 1", got)
	}
	tt.Key(0, ui.KeyLeft)
	if got := layout.Root.First.Selected; got != 0 {
		t.Fatalf("selected = %d after the left arrow, want 0", got)
	}
}

// The close button reports the tab and leaves the model to the caller.
func TestDockCloseReportsTab(t *testing.T) {
	layout := dockSample()
	var closed []string
	p := dockSampleProps()
	p.OnClose = func(tab DockTab) { closed = append(closed, tab.ID) }
	tt := dockTester(layout, p, 800, 600)
	if err := tt.Click("Close Alpha"); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(closed, []string{"a"}) {
		t.Fatalf("closed = %v, want [a]", closed)
	}
	if n := len(layout.Root.First.Tabs); n != 2 {
		t.Errorf("the tabset has %d tabs after the close, want the model left alone with 2", n)
	}
}

// The maximize button shows its tabset alone and the restore button puts the
// split back.
func TestDockMaximizeToggles(t *testing.T) {
	layout := dockSample()
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	if err := tt.Click("Maximize"); err != nil {
		t.Fatal(err)
	}
	if layout.Maximized == "" {
		t.Fatal("maximize left the layout unmaximized")
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Gamma"); ok {
		t.Error("the other tabset still shows while one is maximized")
	}
	if err := tt.Click("Restore"); err != nil {
		t.Fatal(err)
	}
	if layout.Maximized != "" {
		t.Fatalf("maximized = %q after restore, want it cleared", layout.Maximized)
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Gamma"); !ok {
		t.Error("the other tabset did not come back")
	}
}

// A layout survives a JSON round trip with its tree, borders and panels.
func TestDockLayoutJSONRoundTrip(t *testing.T) {
	layout := dockSample()
	layout.Borders = []DockBorder{{
		Edge: DockRight, Size: 240, Open: true, AutoHide: true,
		Tabs: []DockTab{{ID: "x", Title: "Explorer", Pinned: true}},
	}}
	layout.Floating = []DockFloat{{
		ID: "f1", X: 40, Y: 60, W: 300, H: 200,
		Tabs: []DockTab{{ID: "y", Title: "Output"}}, Selected: 0,
	}}
	layout.Maximized = "none"

	data, err := json.Marshal(layout)
	if err != nil {
		t.Fatal(err)
	}
	var back DockLayout
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(layout, &back) {
		t.Errorf("round trip changed the layout:\n want %+v\n got  %+v", layout, &back)
	}
}

// Two tabs sharing an ID are a programming error.
func TestDockDuplicateIDsPanic(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate tab IDs did not panic")
		}
	}()
	layout := NewDockTabset(
		DockTab{ID: "same", Title: "One"},
		DockTab{ID: "same", Title: "Two"},
	)
	dockTester(&DockLayout{Root: layout}, dockSampleProps(), 400, 300)
}

// A tab dragged across its strip takes the place it is let go at.
func TestDockDragReordersTabs(t *testing.T) {
	layout := NewDockTabset(
		DockTab{ID: "a", Title: "Alpha"},
		DockTab{ID: "b", Title: "Beta"},
		DockTab{ID: "c", Title: "Gamma"},
	)
	tt := dockTester(&DockLayout{Root: layout}, dockSampleProps(), 800, 300)
	from := dockTab(t, tt, "Gamma")
	before := dockTab(t, tt, "Alpha")
	to := ui.Rect{X: before.X + 2, Y: before.Y, W: 1, H: before.H}
	dockDragTo(tt, from, to)
	got := make([]string, 0, len(layout.Tabs))
	for _, tab := range layout.Tabs {
		got = append(got, tab.ID)
	}
	if !reflect.DeepEqual(got, []string{"c", "a", "b"}) {
		t.Fatalf("tabs after the drag = %v, want [c a b]", got)
	}
	if layout.Selected != 0 {
		t.Errorf("selected = %d after the drag, want the moved tab at 0", layout.Selected)
	}
}

// A tab dragged onto another tabset's body joins it.
func TestDockDragMovesTabAcrossTabsets(t *testing.T) {
	layout := dockSample()
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	from := dockTab(t, tt, "Beta")
	to := dockPanel(t, tt, "Gamma")
	dockDragTo(tt, from, to)
	if n := len(layout.Root.First.Tabs); n != 1 {
		t.Fatalf("the left tabset has %d tabs after the move, want 1", n)
	}
	right := layout.Root.Second
	if n := len(right.Tabs); n != 2 {
		t.Fatalf("the right tabset has %d tabs after the move, want 2", n)
	}
	if right.Tabs[1].ID != "b" {
		t.Errorf("the right tabset's last tab = %q, want b", right.Tabs[1].ID)
	}
}

// A tab dragged onto an edge of another tabset splits the tab off there.
func TestDockDragSplitsOnEdge(t *testing.T) {
	layout := dockSample()
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	from := dockTab(t, tt, "Beta")
	panel := dockPanel(t, tt, "Gamma")
	edge := ui.Rect{X: panel.X + 2, Y: panel.Y + panel.H/2, W: 1, H: 1}
	dockDragTo(tt, from, edge)
	if layout.Root.Second == nil || layout.Root.Second.Type != DockSplitNode {
		t.Fatalf("the right side is %+v after the edge drop, want a split", layout.Root.Second)
	}
	split := layout.Root.Second
	if split.First == nil || len(split.First.Tabs) != 1 || split.First.Tabs[0].ID != "b" {
		t.Fatalf("the new tabset = %+v, want it holding Beta", split.First)
	}
	if n := len(layout.Root.First.Tabs); n != 1 {
		t.Errorf("the left tabset has %d tabs after the split, want 1", n)
	}
}

// A whole tabset dragged onto another body moves its tabs and leaves the
// empty tabset out of the tree.
func TestDockDragMovesWholeTabset(t *testing.T) {
	layout := dockSample()
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	beta := dockTab(t, tt, "Beta")
	panel := dockPanel(t, tt, "Gamma")
	// An empty stretch of the header after the last tab.
	from := ui.Rect{X: beta.X + beta.W + 24, Y: beta.Y, W: 1, H: beta.H}
	dockDragTo(tt, from, panel)
	if layout.Root.Type != DockTabsetNode {
		t.Fatalf("root = %+v after moving the whole tabset, want the other tabset alone", layout.Root)
	}
	ids := make([]string, 0, 3)
	for _, tab := range layout.Root.Tabs {
		ids = append(ids, tab.ID)
	}
	if !reflect.DeepEqual(ids, []string{"c", "a", "b"}) {
		t.Fatalf("tabs = %v after the whole move, want [c a b]", ids)
	}
}

// A tab let go outside the dock becomes a floating panel.
func TestDockDragFloatsTab(t *testing.T) {
	node := NewDockTabset(
		DockTab{ID: "a", Title: "Alpha"},
		DockTab{ID: "b", Title: "Beta"},
	)
	dock := &DockLayout{Root: node}
	// The dock shares the window with a box on its right, so there is room
	// outside it to drop in.
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Grow(1)).Children(func() {
				Dock(dock, dockSampleProps())
			})
			ui.Box().Style(s.Width(120))
		})
	}, 800, 300)
	from := dockTab(t, tt, "Beta")
	// The box beside the dock takes no drop.
	target := ui.Rect{X: 760, Y: from.Y, W: 1, H: 1}
	dockDragTo(tt, from, target)
	if len(dock.Floating) != 1 {
		t.Fatalf("floating = %d after the drag out, want 1", len(dock.Floating))
	}
	fl := dock.Floating[0]
	if len(fl.Tabs) != 1 || fl.Tabs[0].ID != "b" {
		t.Fatalf("the floating panel holds %+v, want Beta", fl.Tabs)
	}
	if n := len(node.Tabs); n != 1 {
		t.Errorf("the tabset has %d tabs after the float, want 1", n)
	}
}

// A border rail shows and hides its panel: the first click opens it, the
// second closes it.
func TestDockBorderTabToggles(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Borders: []DockBorder{{
			Edge: DockLeft,
			Tabs: []DockTab{{ID: "x", Title: "Explorer"}},
		}},
	}
	tt := dockTester(layout, dockSampleProps(), 900, 600)
	dockClickTab(t, tt, "Explorer")
	if !layout.Borders[0].Open {
		t.Fatal("the first click did not open the border")
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Explorer"); !ok {
		t.Error("the open border shows no panel")
	}
	dockClickTab(t, tt, "Explorer")
	if layout.Borders[0].Open {
		t.Error("the second click did not close the border")
	}
}

// A tab dragged from a border onto the empty dock starts the tree.
func TestDockDropOnEmptyStartsTree(t *testing.T) {
	layout := &DockLayout{
		Borders: []DockBorder{{
			Edge: DockRight,
			Tabs: []DockTab{{ID: "x", Title: "Explorer"}},
		}},
	}
	tt := dockTester(layout, dockSampleProps(), 900, 600)
	from := dockTab(t, tt, "Explorer")
	to := ui.Rect{X: 300, Y: 300, W: 1, H: 1}
	dockDragTo(tt, from, to)
	if layout.Root == nil {
		t.Fatal("the drop on the empty dock left no tree")
	}
	if len(layout.Root.Tabs) != 1 || layout.Root.Tabs[0].ID != "x" {
		t.Fatalf("the new tabset holds %+v, want Explorer", layout.Root.Tabs)
	}
}

// Dragging a float's header moves it.
func TestDockFloatHeaderMoves(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Floating: []DockFloat{{
			ID: "f1", X: 100, Y: 100, W: 300, H: 200,
			Tabs: []DockTab{{ID: "y", Title: "Output"}},
		}},
	}
	tt := dockTester(layout, dockSampleProps(), 900, 600)
	from := ui.Rect{X: 380, Y: 120, W: 1, H: 1}
	to := ui.Rect{X: 430, Y: 160, W: 1, H: 1}
	dockDragTo(tt, from, to)
	f := layout.Floating[0]
	if f.X != 150 || f.Y != 140 {
		t.Errorf("float at (%v, %v) after the drag, want (150, 140)", f.X, f.Y)
	}
}

// Dragging a float's corner grip resizes it.
func TestDockFloatGripResizes(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Floating: []DockFloat{{
			ID: "f1", X: 100, Y: 100, W: 300, H: 200,
			Tabs: []DockTab{{ID: "y", Title: "Output"}},
		}},
	}
	tt := dockTester(layout, dockSampleProps(), 900, 600)
	from := ui.Rect{X: 398, Y: 200, W: 1, H: 1}
	to := ui.Rect{X: 448, Y: 200, W: 1, H: 1}
	dockDragTo(tt, from, to)
	if got := layout.Floating[0].W; got < 340 {
		t.Errorf("float width = %v after the grip drag, want about 350", got)
	}
}

// The context menu docks a tab against an edge, the keyboard's way to what
// a drag does with the pointer.
func TestDockTabMenuMovesToEdge(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(
		DockTab{ID: "a", Title: "Alpha"},
		DockTab{ID: "b", Title: "Beta"},
	)}
	tt := dockTester(layout, dockSampleProps(), 800, 400)
	r := dockTab(t, tt, "Alpha")
	tt.RightClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	parent, ok := tt.AccessByRole(ui.RoleMenuItem, "Move to")
	if !ok {
		t.Fatalf("the tab's menu has no Move to row; it shows %q", tt.Texts())
	}
	tt.MoveTo(ui.Point{X: parent.Bounds.X + parent.Bounds.W/2, Y: parent.Bounds.Y + parent.Bounds.H/2})
	if err := tt.Click("Left"); err != nil {
		t.Fatal(err)
	}
	root := layout.Root
	if root.Type != DockSplitNode {
		t.Fatalf("root = %+v after the menu move, want a split", root)
	}
	if root.First == nil || len(root.First.Tabs) != 1 || root.First.Tabs[0].ID != "a" {
		t.Fatalf("the left side = %+v, want Alpha alone", root.First)
	}
	if root.Second == nil || len(root.Second.Tabs) != 1 || root.Second.Tabs[0].ID != "b" {
		t.Fatalf("the right side = %+v, want Beta alone", root.Second)
	}
}

// Pinned tabs come first in the visual order, each group keeping the model's
// order.
func TestDockVisualOrderPinsFirst(t *testing.T) {
	tabs := []DockTab{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta", Pinned: true},
		{ID: "c", Title: "Gamma"},
		{ID: "d", Title: "Delta", Pinned: true},
	}
	got := dockVisualOrder(tabs)
	if !reflect.DeepEqual(got, []int{1, 3, 0, 2}) {
		t.Fatalf("visual order = %v, want [1 3 0 2]", got)
	}
}

// The dock tab's close button takes the pointer in its hit slop without
// changing its box; the rounded corner still falls through to the tab, and a
// click past the slop leaves the tab open.
func TestDockCloseHitSlop(t *testing.T) {
	layout := dockSample()
	left := layout.Root.First
	var closed []string
	p := dockSampleProps()
	p.OnClose = func(tab DockTab) { closed = append(closed, tab.ID) }
	tt := dockTester(layout, p, 800, 600)

	r, ok := tt.Find("Close Alpha")
	if !ok {
		t.Fatal("no close button for Alpha")
	}
	if r.W != dockTabCloseSize || r.H != dockTabCloseSize {
		t.Fatalf("close button box is %vx%v, want %v", r.W, r.H, dockTabCloseSize)
	}
	cx := r.X + r.W/2

	// The rounded corner keeps falling through to the tab.
	tt.ClickAt(ui.Point{X: r.X + 0.5, Y: r.Y + 0.5})
	tt.Frame()
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("clicking the rounded corner closed %v, want none", closed)
	}

	// Past the slop, still over the tab: the click picks Alpha instead of
	// closing it.
	dockClickTab(t, tt, "Beta")
	tt.Frame()
	if left.Selected != 1 {
		t.Fatalf("selected = %d after picking Beta, want 1", left.Selected)
	}
	tt.ClickAt(ui.Point{X: cx, Y: r.Y + r.H + tabCloseHitSlop + 2})
	tt.Frame()
	tt.Frame()
	if len(closed) != 0 {
		t.Fatalf("clicking past the slop closed %v, want none", closed)
	}
	if left.Selected != 0 {
		t.Fatalf("selected = %d after clicking past the slop, want Alpha at 0", left.Selected)
	}

	// Inside the slop but outside the box: the close button takes it.
	tt.ClickAt(ui.Point{X: cx, Y: r.Y + r.H + tabCloseHitSlop/2})
	tt.Frame()
	tt.Frame()
	if !slices.Equal(closed, []string{"a"}) {
		t.Fatalf("clicking in the slop closed %v, want [a]", closed)
	}
}

// A caller that removes the tab the close button reports gets a strip
// without it, and the frame that built the button does not trip over the
// shorter tab list.
func TestDockCloseRemovesFromTree(t *testing.T) {
	layout := dockSample()
	p := dockSampleProps()
	p.OnClose = func(tab DockTab) {
		tabs := layout.Root.First.Tabs[:0]
		for _, have := range layout.Root.First.Tabs {
			if have.ID != tab.ID {
				tabs = append(tabs, have)
			}
		}
		layout.Root.First.Tabs = tabs
	}
	tt := dockTester(layout, p, 800, 600)
	if err := tt.Click("Close Alpha"); err != nil {
		t.Fatal(err)
	}
	if n := len(layout.Root.First.Tabs); n != 1 || layout.Root.First.Tabs[0].ID != "b" {
		t.Fatalf("tabs = %+v, want Beta alone", layout.Root.First.Tabs)
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Beta"); !ok {
		t.Error("the remaining tab's body is not shown")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "Alpha"); ok {
		t.Error("the closed tab is still in the strip")
	}
}

// A tab dragged out of a border rail joins a tabset, and the rail is left
// empty rather than dropped from the model.
func TestDockDragFromBorderToBody(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Borders: []DockBorder{{
			Edge: DockLeft,
			Tabs: []DockTab{{ID: "x", Title: "Explorer"}},
		}},
	}
	tt := dockTester(layout, dockSampleProps(), 900, 600)
	from := dockTab(t, tt, "Explorer")
	to := dockPanel(t, tt, "Alpha")
	dockDragTo(tt, from, to)
	if len(layout.Root.Tabs) != 2 || layout.Root.Tabs[1].ID != "x" {
		t.Fatalf("the tabset holds %+v after the move, want Alpha then Explorer", layout.Root.Tabs)
	}
	if len(layout.Borders) != 1 || len(layout.Borders[0].Tabs) != 0 {
		t.Fatalf("borders = %+v after the move, want the empty rail kept", layout.Borders)
	}
}

// A tab dragged from a floating panel onto another tabset's edge splits it
// off, and the emptied panel leaves the model.
func TestDockDragFromFloatToEdge(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Floating: []DockFloat{{
			ID: "f1", X: 400, Y: 100, W: 300, H: 200,
			Tabs: []DockTab{{ID: "y", Title: "Output"}},
		}},
	}
	tt := dockTester(layout, dockSampleProps(), 900, 600)
	from := dockTab(t, tt, "Output")
	panel := dockPanel(t, tt, "Alpha")
	edge := ui.Rect{X: panel.X + 2, Y: panel.Y + panel.H/2, W: 1, H: 1}
	dockDragTo(tt, from, edge)
	if len(layout.Floating) != 0 {
		t.Fatalf("floating = %+v after the move, want the empty panel gone", layout.Floating)
	}
	root := layout.Root
	if root.Type != DockSplitNode || root.First == nil || root.First.Tabs[0].ID != "y" {
		t.Fatalf("root = %+v, want a split with the floated tab first", root)
	}
}

// The body zone is the center unless the pointer is in an edge band.
func TestDockZoneAt(t *testing.T) {
	steps := []struct {
		x, y float32
		want dockZone
	}{
		{50, 50, dockZoneCenter},
		{5, 50, dockZoneLeft},
		{95, 50, dockZoneRight},
		{50, 5, dockZoneTop},
		{50, 95, dockZoneBottom},
		{5, 5, dockZoneTop},
	}
	for _, step := range steps {
		if got := dockZoneAt(step.x, step.y, 100, 100); got != step.want {
			t.Errorf("zone at (%v, %v) = %v, want %v", step.x, step.y, got, step.want)
		}
	}
}

// hasText reports whether the tester draws want somewhere.
func dockHasText(tt *ui.Tester, want string) bool {
	return slices.Contains(tt.Texts(), want)
}

// A floating panel is drawn inside the dock's box, below whatever the
// parent puts above the dock.
func TestDockFloatsStayInsideTheDock(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Floating: []DockFloat{{
			ID: "f1", X: 50, Y: 50, W: 300, H: 200,
			Tabs: []DockTab{{ID: "y", Title: "Output"}},
		}},
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Style(s.Height(100), s.Width(s.Fill))
			ui.Column().Style(s.Grow(1)).Children(func() {
				Dock(layout, dockSampleProps())
			})
		})
	}, 900, 600)
	info, ok := tt.AccessByRole(ui.RoleTab, "Output")
	if !ok {
		t.Fatal("the floating panel's tab is not shown")
	}
	if info.Bounds.Y < 140 {
		t.Errorf("float tab at y=%v, want it below the 100-high box above the dock", info.Bounds.Y)
	}
}

// A caller that compacts the tab slice in place while the close button
// reports still gets a strip without the closed tab and no duplicate keys.
func TestDockCloseThreeTabsInPlace(t *testing.T) {
	node := NewDockTabset(
		DockTab{ID: "a", Title: "Alpha"},
		DockTab{ID: "b", Title: "Beta"},
		DockTab{ID: "c", Title: "Gamma"},
	)
	p := dockSampleProps()
	p.OnClose = func(tab DockTab) {
		tabs := node.Tabs[:0]
		for _, have := range node.Tabs {
			if have.ID != tab.ID {
				tabs = append(tabs, have)
			}
		}
		node.Tabs = tabs
	}
	tt := dockTester(&DockLayout{Root: node}, p, 800, 400)
	if err := tt.Click("Close Alpha"); err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(node.Tabs))
	for _, tab := range node.Tabs {
		ids = append(ids, tab.ID)
	}
	if !reflect.DeepEqual(ids, []string{"b", "c"}) {
		t.Fatalf("tabs = %v after the close, want [b c]", ids)
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "Gamma"); !ok {
		t.Error("the tab built after the closed one is missing")
	}
}

// Closing the chosen tab of a floating panel leaves the next one shown.
func TestDockFloatCloseChosenTab(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Floating: []DockFloat{{
			ID: "f1", X: 400, Y: 100, W: 300, H: 200,
			Tabs: []DockTab{
				{ID: "y", Title: "Output"},
				{ID: "z", Title: "Log"},
			},
		}},
	}
	p := dockSampleProps()
	p.OnClose = func(tab DockTab) { DockRemoveTab(layout, tab.ID) }
	tt := dockTester(layout, p, 900, 600)
	if err := tt.Click("Close Output"); err != nil {
		t.Fatal(err)
	}
	f := layout.Floating[0]
	if len(f.Tabs) != 1 || f.Tabs[0].ID != "z" {
		t.Fatalf("the float holds %+v after the close, want Log", f.Tabs)
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Log"); !ok {
		t.Error("the remaining tab's body is not shown")
	}
}

// Closing the last tab of a floating panel takes the panel away without
// reading the emptied tab list.
func TestDockFloatCloseLastTab(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Floating: []DockFloat{{
			ID: "f1", X: 400, Y: 100, W: 300, H: 200,
			Tabs: []DockTab{{ID: "y", Title: "Output"}},
		}},
	}
	p := dockSampleProps()
	p.OnClose = func(tab DockTab) { DockRemoveTab(layout, tab.ID) }
	tt := dockTester(layout, p, 900, 600)
	if err := tt.Click("Close Output"); err != nil {
		t.Fatal(err)
	}
	if len(layout.Floating) != 0 {
		t.Fatalf("floating = %+v after the close, want the empty panel gone", layout.Floating)
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "Output"); ok {
		t.Error("the closed tab is still reachable")
	}
}

// Closing one floating panel leaves the panels after it in the slice drawn,
// though the close moves them to other places.
func TestDockFloatCloseShiftsOthers(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Floating: []DockFloat{
			{ID: "f1", X: 100, Y: 100, W: 300, H: 200,
				Tabs: []DockTab{{ID: "y", Title: "Output"}}},
			{ID: "f2", X: 500, Y: 100, W: 300, H: 200,
				Tabs: []DockTab{{ID: "z", Title: "Log"}}},
		},
	}
	p := dockSampleProps()
	p.OnClose = func(tab DockTab) { DockRemoveTab(layout, tab.ID) }
	tt := dockTester(layout, p, 1000, 600)
	if err := tt.Click("Close Output"); err != nil {
		t.Fatal(err)
	}
	if len(layout.Floating) != 1 || layout.Floating[0].ID != "f2" {
		t.Fatalf("floating = %+v after the close, want only f2", layout.Floating)
	}
	if r := dockPanel(t, tt, "Log"); r.W <= 0 || r.H <= 0 {
		t.Errorf("the panel after the closed one has bounds %+v, want it drawn", r)
	}
}

// A tab let go inside the dock where nothing takes it stays where it was.
func TestDockMissInsideDockCancels(t *testing.T) {
	layout := dockSample()
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	from := dockTab(t, tt, "Beta")
	target := ui.Rect{X: from.X + from.W + 200, Y: from.Y, W: 1, H: 1}
	dockDragTo(tt, from, target)
	if len(layout.Floating) != 0 {
		t.Fatalf("floating = %d after a miss inside the dock, want 0", len(layout.Floating))
	}
	if n := len(layout.Root.First.Tabs); n != 2 {
		t.Errorf("the left tabset has %d tabs, want the model left alone with 2", n)
	}
}

// A strip insertion keeps pinned tabs first, whatever place the pointer is
// over.
func TestDockInsertSlotKeepsPinnedFirst(t *testing.T) {
	tabs := []DockTab{
		{ID: "a", Title: "Alpha", Pinned: true},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}
	if got := dockInsertSlot(tabs, dockDrag{indexes: []int{2}}, 0); got != 1 {
		t.Errorf("an unpinned tab inserts at %d, want 1 after the pinned one", got)
	}
	if got := dockInsertSlot(tabs, dockDrag{indexes: []int{0}}, 3); got != 1 {
		t.Errorf("a pinned tab inserts at %d, want at most 1", got)
	}
}

// A wrapping header still offers the maximize action.
func TestDockWrapTabsKeepsMaximize(t *testing.T) {
	layout := dockSample()
	p := dockSampleProps()
	p.WrapTabs = true
	tt := dockTester(layout, p, 800, 600)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Maximize"); !ok {
		t.Fatalf("the wrapping header has no maximize button; it shows %q", tt.Texts())
	}
	if err := tt.Click("Maximize"); err != nil {
		t.Fatal(err)
	}
	if layout.Maximized == "" {
		t.Error("the maximize button did not show one tabset alone")
	}
}

// Only one border may dock to an edge; a second is a programming error.
func TestDockDuplicateBorderEdgePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a second border on one edge did not panic")
		}
	}()
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Borders: []DockBorder{
			{Edge: DockLeft, Tabs: []DockTab{{ID: "x", Title: "Explorer"}}},
			{Edge: DockLeft, Tabs: []DockTab{{ID: "y", Title: "Outline"}}},
		},
	}
	dockTester(layout, dockSampleProps(), 800, 400)
}

// An empty layout offers the Empty slot, and a tab it adds starts the tree.
func TestDockEmptyRootOffersEmptySlot(t *testing.T) {
	layout := &DockLayout{}
	calls := 0
	p := dockSampleProps()
	p.Empty = func(tabset *DockNode) {
		calls++
		ui.Text("Nothing open")
	}
	tt := dockTester(layout, p, 800, 400)
	if calls == 0 {
		t.Fatal("Empty did not run for a layout without a tree")
	}
	if !dockHasText(tt, "Nothing open") {
		t.Errorf("the empty slot drew nothing; the dock shows %q", tt.Texts())
	}

	start := &DockLayout{}
	p.Empty = func(tabset *DockNode) {
		tabset.Tabs = append(tabset.Tabs, DockTab{ID: "welcome", Title: "Welcome"})
	}
	tt = dockTester(start, p, 800, 400)
	if start.Root == nil || len(start.Root.Tabs) != 1 || start.Root.Tabs[0].ID != "welcome" {
		t.Fatalf("the tree = %+v, want the tab the empty slot added", start.Root)
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "Welcome"); !ok {
		t.Error("the tab added by the empty slot is not in the strip")
	}
}

// DockRemoveTab takes a tab from the tree, a border or a float, collapsing
// what it leaves empty.
func TestDockRemoveTab(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockSplit(false, 50,
			NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
			NewDockTabset(DockTab{ID: "b", Title: "Beta"}),
		),
		Borders: []DockBorder{{
			Edge: DockLeft,
			Tabs: []DockTab{{ID: "x", Title: "Explorer"}},
		}},
		Floating: []DockFloat{{
			ID: "f1", X: 10, Y: 10, W: 300, H: 200,
			Tabs: []DockTab{{ID: "y", Title: "Output"}},
		}},
	}
	if !DockRemoveTab(layout, "a") {
		t.Fatal("DockRemoveTab did not find a tree tab")
	}
	if layout.Root.Type != DockTabsetNode || len(layout.Root.Tabs) != 1 ||
		layout.Root.Tabs[0].ID != "b" {
		t.Fatalf("root = %+v after removing a, want Beta alone", layout.Root)
	}
	if !DockRemoveTab(layout, "x") {
		t.Fatal("DockRemoveTab did not find a border tab")
	}
	if len(layout.Borders[0].Tabs) != 0 {
		t.Errorf("the border holds %+v, want it left empty", layout.Borders[0].Tabs)
	}
	if !DockRemoveTab(layout, "y") {
		t.Fatal("DockRemoveTab did not find a floating tab")
	}
	if len(layout.Floating) != 0 {
		t.Errorf("floating = %+v after removing its last tab, want none", layout.Floating)
	}
	if DockRemoveTab(layout, "missing") {
		t.Error("DockRemoveTab reported a tab that is not in the layout")
	}
}

// A narrow dock draws a floating panel clipped but leaves its size in the
// caller's model.
func TestDockFloatKeepsSizeInNarrowDock(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Floating: []DockFloat{{
			ID: "f1", X: 10, Y: 10, W: 360, H: 260,
			Tabs: []DockTab{{ID: "y", Title: "Output"}},
		}},
	}
	dockTester(layout, dockSampleProps(), 300, 400)
	f := layout.Floating[0]
	if f.W != 360 || f.H != 260 {
		t.Errorf("float size = %v by %v after a narrow frame, want 360 by 260", f.W, f.H)
	}
}

// A chosen tab is a layout change the dock reports.
func TestDockOnChangeReportsSelection(t *testing.T) {
	layout := dockSample()
	changes := 0
	p := dockSampleProps()
	p.OnChange = func(*DockLayout) { changes++ }
	tt := dockTester(layout, p, 800, 600)
	dockClickTab(t, tt, "Beta")
	if changes == 0 {
		t.Fatal("OnChange did not run after a tab was chosen")
	}
	before := changes
	// A second click elsewhere on the chosen tab chooses it again, which
	// changes nothing. The point differs so it is not a double click.
	r := dockTab(t, tt, "Beta")
	tt.ClickAt(ui.Point{X: r.X + r.W/4, Y: r.Y + r.H/2})
	if changes != before {
		t.Errorf("OnChange ran again with nothing changed: %d, want %d", changes, before)
	}
}

// The tab menu pins a tab and unpins it.
func TestDockTabMenuPins(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"})}
	tt := dockTester(layout, dockSampleProps(), 800, 400)
	r := dockTab(t, tt, "Alpha")
	tt.RightClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if err := tt.Click("Pin"); err != nil {
		t.Fatal(err)
	}
	if !layout.Root.Tabs[0].Pinned {
		t.Fatal("the menu entry did not pin the tab")
	}
	r = dockTab(t, tt, "Alpha")
	tt.RightClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if err := tt.Click("Unpin"); err != nil {
		t.Fatal(err)
	}
	if layout.Root.Tabs[0].Pinned {
		t.Error("the menu entry did not unpin the tab")
	}
}

// A KeepAlive tab keeps its body built while another tab is chosen, so
// coming back does not mount it again.
func TestDockKeepAliveKeepsBody(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(
		DockTab{ID: "a", Title: "Alpha", KeepAlive: true},
		DockTab{ID: "b", Title: "Beta"},
	)}
	var mounts, unmounts []string
	p := dockSampleProps()
	p.OnMount = func(tab DockTab) { mounts = append(mounts, tab.ID) }
	p.OnUnmount = func(tab DockTab) { unmounts = append(unmounts, tab.ID) }
	tt := dockTester(layout, p, 800, 400)
	if !slices.Equal(mounts, []string{"a"}) {
		t.Fatalf("mounted = %v on the first frame, want [a]", mounts)
	}
	dockClickTab(t, tt, "Beta")
	if slices.Contains(unmounts, "a") {
		t.Errorf("the kept-alive Alpha unmounted on the switch: %v", unmounts)
	}
	if !slices.Contains(mounts, "b") {
		t.Errorf("Beta did not mount: %v", mounts)
	}
	dockClickTab(t, tt, "Alpha")
	if !slices.Contains(unmounts, "b") {
		t.Errorf("Beta stayed mounted without KeepAlive: %v", unmounts)
	}
	n := 0
	for _, id := range mounts {
		if id == "a" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("Alpha mounted %d times, want 1", n)
	}
}

// A host's focus change reports the tab it left and the one it chose.
func TestDockFocusEvents(t *testing.T) {
	layout := dockSample()
	var focused, blurred []string
	p := dockSampleProps()
	p.OnFocus = func(tab DockTab) { focused = append(focused, tab.ID) }
	p.OnBlur = func(tab DockTab) { blurred = append(blurred, tab.ID) }
	tt := dockTester(layout, p, 800, 600)
	if len(focused) != 0 || len(blurred) != 0 {
		t.Fatalf("the first frame reported focus %v and blur %v", focused, blurred)
	}
	dockClickTab(t, tt, "Beta")
	if !slices.Equal(blurred, []string{"a"}) {
		t.Errorf("blurred = %v after the switch, want [a]", blurred)
	}
	if !slices.Equal(focused, []string{"b"}) {
		t.Errorf("focused = %v after the switch, want [b]", focused)
	}
}

// A drag reports its start and a drop at its end.
func TestDockDragEvents(t *testing.T) {
	layout := dockSample()
	var started, ended []string
	dropped := false
	p := dockSampleProps()
	p.OnDragStart = func(tab DockTab) { started = append(started, tab.ID) }
	p.OnDragEnd = func(tab DockTab, ok bool) {
		ended = append(ended, tab.ID)
		dropped = dropped || ok
	}
	tt := dockTester(layout, p, 800, 600)
	dockDragTo(tt, dockTab(t, tt, "Beta"), dockPanel(t, tt, "Gamma"))
	tt.Frame()
	if !slices.Contains(started, "b") {
		t.Errorf("started = %v, want the drag of b", started)
	}
	if !slices.Contains(ended, "b") {
		t.Errorf("ended = %v, want the drag of b", ended)
	}
	if !dropped {
		t.Error("the drop reported as cancelled")
	}
}

// A tab moved to another host keeps its body, and still unmounts and mounts
// in the events because its host changed.
func TestDockMoveBetweenHostsRemounts(t *testing.T) {
	layout := dockSample()
	var mounted, unmounted []string
	p := dockSampleProps()
	p.OnMount = func(tab DockTab) { mounted = append(mounted, tab.ID) }
	p.OnUnmount = func(tab DockTab) { unmounted = append(unmounted, tab.ID) }
	tt := dockTester(layout, p, 800, 600)
	// Alpha is chosen, so its body was built in the left tabset before the
	// move and in the right one after it.
	dockDragTo(tt, dockTab(t, tt, "Alpha"), dockPanel(t, tt, "Gamma"))
	tt.Frame()
	if !slices.Contains(unmounted, "a") {
		t.Errorf("the moved tab did not unmount from its old host: %v", unmounted)
	}
	if !slices.Contains(mounted, "a") {
		t.Errorf("the moved tab did not mount in its new host: %v", mounted)
	}
}

// A tab moved into a floating panel reports the new placement.
func TestDockPlacementEventOnFloat(t *testing.T) {
	dock := &DockLayout{Root: NewDockTabset(
		DockTab{ID: "a", Title: "Alpha"},
		DockTab{ID: "b", Title: "Beta"},
	)}
	var ids []string
	var placements []DockPlacement
	p := dockSampleProps()
	p.OnDockStateChange = func(tab DockTab, pl DockPlacement) {
		ids = append(ids, tab.ID)
		placements = append(placements, pl)
	}
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Grow(1)).Children(func() { Dock(dock, p) })
			ui.Box().Style(s.Width(120))
		})
	}, 800, 300)
	from := dockTab(t, tt, "Beta")
	dockDragTo(tt, from, ui.Rect{X: 760, Y: from.Y, W: 1, H: 1})
	tt.Frame()
	if !slices.Contains(ids, "b") {
		t.Fatalf("placement reported for %v, want b", ids)
	}
	if got := placements[slices.Index(ids, "b")]; got != DockFloating {
		t.Errorf("placement = %q, want %q", got, DockFloating)
	}
}

// A body reports its new size when the window changes.
func TestDockResizeEvent(t *testing.T) {
	layout := dockSample()
	var sizes []ui.Point
	p := dockSampleProps()
	p.OnResize = func(tab DockTab, w, h float32) {
		if tab.ID == "a" {
			sizes = append(sizes, ui.Point{X: w, Y: h})
		}
	}
	tt := dockTester(layout, p, 800, 600)
	if len(sizes) != 0 {
		t.Fatalf("the first frame reported %d resizes, want none", len(sizes))
	}
	tt.Resize(600, 500)
	if len(sizes) == 0 {
		t.Fatal("the smaller window reported no resize")
	}
	if got := sizes[len(sizes)-1].X; got >= 400 {
		t.Errorf("Alpha width = %v after the resize, want under the old 400", got)
	}
}

// Locked keeps drags and closes from changing the layout.
func TestDockLockedStopsLayoutChanges(t *testing.T) {
	layout := dockSample()
	p := dockSampleProps()
	p.OnClose = func(DockTab) {}
	p.Locked = true
	tt := dockTester(layout, p, 800, 600)
	dockDragTo(tt, dockTab(t, tt, "Beta"), dockPanel(t, tt, "Gamma"))
	if len(layout.Root.First.Tabs) != 2 || len(layout.Root.Second.Tabs) != 1 {
		t.Fatalf("the locked drag changed the tabs: %+v", layout.Root)
	}
	if err := tt.Click("Close Alpha"); err == nil {
		t.Error("the locked dock drew a close button")
	}
}

// A protected tabset keeps its tabs and does not split.
func TestDockProtectedTabsetStays(t *testing.T) {
	left := NewDockTabset(
		DockTab{ID: "a", Title: "Alpha"},
		DockTab{ID: "b", Title: "Beta"},
	)
	left.Protected = true
	right := NewDockTabset(DockTab{ID: "c", Title: "Gamma"})
	layout := &DockLayout{Root: NewDockSplit(false, 50, left, right)}
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	// A tab of the protected tabset does not drag out.
	dockDragTo(tt, dockTab(t, tt, "Beta"), dockPanel(t, tt, "Gamma"))
	if len(left.Tabs) != 2 {
		t.Fatalf("the protected tabset lost a tab: %+v", left.Tabs)
	}
	// A drop on its edge does not split it.
	panel := dockPanel(t, tt, "Alpha")
	edge := ui.Rect{X: panel.X + 2, Y: panel.Y + panel.H/2, W: 1, H: 1}
	dockDragTo(tt, dockTab(t, tt, "Gamma"), edge)
	if len(left.Tabs) != 2 || len(right.Tabs) != 1 {
		t.Fatalf("the edge drop changed the protected tabset: left %+v right %+v",
			left.Tabs, right.Tabs)
	}
}

// A disabled tab cannot be chosen, walked to, closed or dragged.
func TestDockDisabledTab(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(
		DockTab{ID: "a", Title: "Alpha"},
		DockTab{ID: "b", Title: "Beta", Disabled: true},
	)}
	p := dockSampleProps()
	p.OnClose = func(DockTab) {}
	tt := dockTester(layout, p, 800, 300)
	dockClickTab(t, tt, "Beta")
	if layout.Root.Selected != 0 {
		t.Fatalf("selected = %d after clicking the disabled tab, want 0", layout.Root.Selected)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if layout.Root.Selected != 0 {
		t.Errorf("the right arrow chose the disabled tab: selected %d", layout.Root.Selected)
	}
	if err := tt.Click("Close Beta"); err == nil {
		t.Error("the disabled tab drew a close button")
	}
}

// SplitLimits bounds a pane in DIPs.
func TestDockSplitLimits(t *testing.T) {
	root := NewDockSplit(false, 50,
		NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		NewDockTabset(DockTab{ID: "c", Title: "Gamma"}),
	)
	root.Limits = DockLimits{FirstMin: 600}
	tt := dockTester(&DockLayout{Root: root}, dockSampleProps(), 800, 600)
	if got := dockPanel(t, tt, "Alpha").W; got < 580 {
		t.Errorf("the limited first pane is %v wide, want at least 580", got)
	}
}

// A split's second pane can be sized in DIPs.
func TestDockSplitSecondFixed(t *testing.T) {
	root := NewDockSplit(false, 200,
		NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		NewDockTabset(DockTab{ID: "c", Title: "Gamma"}),
	)
	root.SplitUnit = DockSplitSecond
	tt := dockTester(&DockLayout{Root: root}, dockSampleProps(), 800, 600)
	if got := dockPanel(t, tt, "Gamma").W; got < 180 || got > 220 {
		t.Errorf("the fixed second pane is %v wide, want about 200", got)
	}
}

// DropAllowed can veto a move the kit would take, and lets it through when
// it agrees.
func TestDockDropAllowed(t *testing.T) {
	layout := dockSample()
	veto := true
	p := dockSampleProps()
	p.DropAllowed = func(DockTab, DockDropTarget) bool { return !veto }
	tt := dockTester(layout, p, 800, 600)
	dockDragTo(tt, dockTab(t, tt, "Beta"), dockPanel(t, tt, "Gamma"))
	if len(layout.Root.First.Tabs) != 2 {
		t.Fatalf("the vetoed drop moved a tab: %+v", layout.Root.First.Tabs)
	}

	other := dockSample()
	allow := dockSampleProps()
	allow.DropAllowed = func(DockTab, DockDropTarget) bool { return true }
	tt = dockTester(other, allow, 800, 600)
	dockDragTo(tt, dockTab(t, tt, "Beta"), dockPanel(t, tt, "Gamma"))
	if len(other.Root.First.Tabs) != 1 {
		t.Errorf("the allowed drop did not move the tab: %+v", other.Root.First.Tabs)
	}
}

// A locked floating panel does not move or resize.
func TestDockLockedFloatStays(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Floating: []DockFloat{{
			ID: "f1", X: 100, Y: 100, W: 300, H: 200,
			Tabs: []DockTab{{ID: "y", Title: "Output"}},
		}},
	}
	p := dockSampleProps()
	p.Locked = true
	tt := dockTester(layout, p, 900, 600)
	dockDragTo(tt,
		ui.Rect{X: 380, Y: 120, W: 1, H: 1},
		ui.Rect{X: 430, Y: 160, W: 1, H: 1})
	f := layout.Floating[0]
	if f.X != 100 || f.Y != 100 {
		t.Errorf("the locked float moved to (%v, %v)", f.X, f.Y)
	}
}

// AlwaysOnTop keeps a floating panel above the ordinary ones when another
// is pressed.
func TestDockFloatAlwaysOnTop(t *testing.T) {
	newFloat := func(id string, x, y float32, top bool) DockFloat {
		return DockFloat{
			ID: id, X: x, Y: y, W: 180, H: 140, AlwaysOnTop: top,
			Tabs: []DockTab{{ID: id + "t", Title: "Panel " + id}},
		}
	}
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Floating: []DockFloat{
			newFloat("f1", 40, 40, false),
			newFloat("f2", 300, 40, true),
			newFloat("f3", 160, 260, false),
		},
	}
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	tt.ClickAt(ui.Point{X: 200, Y: 280})
	got := make([]string, 0, len(layout.Floating))
	for _, f := range layout.Floating {
		got = append(got, f.ID)
	}
	if !slices.Equal(got, []string{"f1", "f3", "f2"}) {
		t.Errorf("floating order = %v after the press, want [f1 f3 f2]", got)
	}
}

// A closed border keeps the bodies of its KeepAlive tabs mounted.
func TestDockBorderKeepAliveClosed(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Borders: []DockBorder{{
			Edge: DockLeft, Open: true,
			Tabs: []DockTab{{ID: "x", Title: "Explorer", KeepAlive: true}},
		}},
	}
	var unmounted []string
	p := dockSampleProps()
	p.OnUnmount = func(tab DockTab) { unmounted = append(unmounted, tab.ID) }
	tt := dockTester(layout, p, 900, 600)
	dockClickTab(t, tt, "Explorer")
	if layout.Borders[0].Open {
		t.Fatal("the click did not close the border")
	}
	if slices.Contains(unmounted, "x") {
		t.Errorf("the kept-alive border tab unmounted as the border closed: %v", unmounted)
	}
	dockClickTab(t, tt, "Explorer")
	if slices.Contains(unmounted, "x") {
		t.Errorf("the kept-alive border tab unmounted as the border opened: %v", unmounted)
	}
}

// DockEncode and DockDecode keep a layout, and a document from before
// versioning still loads.
func TestDockSchemaRoundTrip(t *testing.T) {
	layout := dockSample()
	layout.Root.Limits = DockLimits{FirstMin: 200}
	data, err := DockEncode(layout)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte(`"version":1`)) {
		t.Errorf("encoded layout has no version: %s", data)
	}
	back, err := DockDecode(data, nil)
	if err != nil {
		t.Fatal(err)
	}
	if back.Version != DockSchemaVersion {
		t.Errorf("decoded version = %d, want %d", back.Version, DockSchemaVersion)
	}
	again, err := DockEncode(back)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, again) {
		t.Errorf("second round trip changed the document:\n%s\n%s", data, again)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	delete(raw, "version")
	legacy, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := DockDecode(legacy, nil); err != nil {
		t.Errorf("a legacy document did not load: %v", err)
	}
}

// DockDecode refuses a document from a newer schema and a duplicate ID
// rather than panicking.
func TestDockDecodeRefusesBadDocuments(t *testing.T) {
	if _, err := DockDecode([]byte(`{"version":99}`), nil); err == nil {
		t.Error("a newer version did not fail")
	}
	dup := []byte(`{"root":{"tabs":[{"id":"x"},{"id":"x"}]}}`)
	if _, err := DockDecode(dup, nil); err == nil {
		t.Error("a duplicate tab ID did not fail")
	}
	if err := DockValidate(&DockLayout{Borders: []DockBorder{
		{Edge: DockLeft}, {Edge: DockLeft},
	}}); err == nil {
		t.Error("two borders on one edge did not fail validation")
	}
	// An unknown edge reads as left everywhere, so it collides with a left
	// border instead of panicking later in normalization.
	odd := []byte(`{"borders":[{"edge":"left"},{"edge":"nonsense"}]}`)
	if _, err := DockDecode(odd, nil); err == nil {
		t.Error("an unknown border edge did not fail")
	}
}

// A tab's icon name is data: a layout saved by another build may name an icon
// this one does not have. Loading and drawing it keeps the tab and drops the
// glyph instead of panicking.
func TestDockUnknownIconDrawsNothing(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(
		DockTab{ID: "a", Title: "Alpha", Icon: "no-such-icon"},
	)}
	data, err := DockEncode(layout)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	loaded, err := DockDecode(data, nil)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	tt := dockTester(loaded, dockSampleProps(), 640, 480)
	if _, ok := tt.AccessByRole(ui.RoleTab, "Alpha"); !ok {
		t.Fatal("the tab disappeared with its unknown icon")
	}
}

// A tree deeper than the limit, usually a node pointing at itself, is reported
// rather than walked until the stack overflows.
func TestDockDepthLimit(t *testing.T) {
	root := NewDockTabset(DockTab{ID: "a", Title: "Alpha"})
	for range dockMaxDepth {
		root = NewDockSplit(false, 50, root, NewDockTabset())
	}
	if err := DockValidate(&DockLayout{Root: root}); err == nil {
		t.Fatal("DockValidate accepted a tree past the depth limit")
	}
	cycle := NewDockTabset(DockTab{ID: "b", Title: "Beta"})
	cycle.Type = DockSplitNode
	cycle.First = cycle
	cycle.Second = nil
	defer func() {
		if recover() == nil {
			t.Fatal("a cyclic model did not stop before the recursive walk")
		}
	}()
	dockCheckDepth(cycle)
}

// DockEncode writes the layout Dock draws: normalization repairs the document,
// and the caller's layout stays as it was.
func TestDockEncodeWritesNormalizedLayout(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Borders: []DockBorder{{
			Edge:     DockLeft,
			Tabs:     []DockTab{{ID: "b", Title: "Beta"}},
			Selected: 5,
		}},
	}
	layout.Root.Selected = 9
	data, err := DockEncode(layout)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	var got DockLayout
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.Root.Selected != 0 {
		t.Errorf("encoded selected = %d, want 0", got.Root.Selected)
	}
	if got.Borders[0].Size != DockBorderSize {
		t.Errorf("encoded border size = %v, want %v", got.Borders[0].Size, DockBorderSize)
	}
	if layout.Root.Selected != 9 || layout.Borders[0].Size != 0 {
		t.Error("encode changed the caller's layout")
	}
}

// DockClone copies the tree and the tabs a perspective keeps.
func TestDockClone(t *testing.T) {
	src := dockSample()
	dst := DockClone(src)
	dst.Root.Ratio = 70
	dst.Root.First.Tabs[0].Title = "Changed"
	if src.Root.Ratio != 50 {
		t.Errorf("cloning changed the source ratio to %v", src.Root.Ratio)
	}
	if src.Root.First.Tabs[0].Title != "Alpha" {
		t.Errorf("cloning changed the source tab to %q", src.Root.First.Tabs[0].Title)
	}
}
