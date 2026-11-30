package vlenyui

import (
	"encoding/json"
	"reflect"
	"testing"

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
		Content: func(c *ui.Context, t DockTab) { ui.Text(c, "body "+t.Title) },
		Labels: DockLabels{
			CloseTab:   func(t DockTab) string { return "Close " + t.Title },
			FloatTab:   func(t DockTab) string { return "Float " + t.Title },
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

func dockTester(layout *DockLayout, p DockProps, w, h int) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		Dock(c, layout, p)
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
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
}

// dockDrag drags from the middle of one box to the middle of another.
func dockDragTo(tt *ui.Tester, from, to ui.Rect) {
	tt.Press(from.X+from.W/2, from.Y+from.H/2)
	tt.Move(to.X+to.W/2, to.Y+to.H/2)
	tt.Release(to.X+to.W/2, to.Y+to.H/2)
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

// A tab let go where nothing takes it becomes a floating panel.
func TestDockDragFloatsTab(t *testing.T) {
	node := NewDockTabset(
		DockTab{ID: "a", Title: "Alpha"},
		DockTab{ID: "b", Title: "Beta"},
	)
	dock := &DockLayout{Root: node}
	tt := dockTester(dock, dockSampleProps(), 800, 300)
	from := dockTab(t, tt, "Beta")
	// The maximize action has no drop target.
	target := ui.Rect{X: 790, Y: from.Y, W: 1, H: 1}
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
	tt.RightClickAt(r.X+r.W/2, r.Y+r.H/2)
	parent, ok := tt.AccessByRole(ui.RoleMenuItem, "Move to")
	if !ok {
		t.Fatalf("the tab's menu has no Move to row; it shows %q", tt.Texts())
	}
	tt.Move(parent.Bounds.X+parent.Bounds.W/2, parent.Bounds.Y+parent.Bounds.H/2)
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
