package vlenyui

import (
	"encoding/json"
	"reflect"
	"slices"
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

// A tab let go outside the dock becomes a floating panel.
func TestDockDragFloatsTab(t *testing.T) {
	node := NewDockTabset(
		DockTab{ID: "a", Title: "Alpha"},
		DockTab{ID: "b", Title: "Beta"},
	)
	dock := &DockLayout{Root: node}
	// The dock shares the window with a box on its right, so there is room
	// outside it to drop in.
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Children(func() {
			ui.Column(c).Grow(1).Children(func() {
				Dock(c, dock, dockSampleProps())
			})
			ui.Box(c).Width(120)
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
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Box(c).Height(100).FillWidth()
			ui.Column(c).Grow(1).Children(func() {
				Dock(c, layout, dockSampleProps())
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
	p.Empty = func(c *ui.Context, tabset *DockNode) {
		calls++
		ui.Text(c, "Nothing open")
	}
	tt := dockTester(layout, p, 800, 400)
	if calls == 0 {
		t.Fatal("Empty did not run for a layout without a tree")
	}
	if !dockHasText(tt, "Nothing open") {
		t.Errorf("the empty slot drew nothing; the dock shows %q", tt.Texts())
	}

	start := &DockLayout{}
	p.Empty = func(c *ui.Context, tabset *DockNode) {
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
	tt.ClickAt(r.X+r.W/4, r.Y+r.H/2)
	if changes != before {
		t.Errorf("OnChange ran again with nothing changed: %d, want %d", changes, before)
	}
}

// The tab menu pins a tab and unpins it.
func TestDockTabMenuPins(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"})}
	tt := dockTester(layout, dockSampleProps(), 800, 400)
	r := dockTab(t, tt, "Alpha")
	tt.RightClickAt(r.X+r.W/2, r.Y+r.H/2)
	if err := tt.Click("Pin"); err != nil {
		t.Fatal(err)
	}
	if !layout.Root.Tabs[0].Pinned {
		t.Fatal("the menu entry did not pin the tab")
	}
	r = dockTab(t, tt, "Alpha")
	tt.RightClickAt(r.X+r.W/2, r.Y+r.H/2)
	if err := tt.Click("Unpin"); err != nil {
		t.Fatal(err)
	}
	if layout.Root.Tabs[0].Pinned {
		t.Error("the menu entry did not unpin the tab")
	}
}
