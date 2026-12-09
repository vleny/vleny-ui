package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// dockTwoGroups is a horizontal split of three tabs: Alpha and Beta on the
// left, Gamma on the right.
func dockTwoGroups() (*DockLayout, *DockNode, *DockNode) {
	left := NewDockTabset(DockTab{ID: "a", Title: "Alpha"}, DockTab{ID: "b", Title: "Beta"})
	right := NewDockTabset(DockTab{ID: "c", Title: "Gamma"})
	right.ID = "right"
	return &DockLayout{Root: NewDockSplit(false, 50, left, right)}, left, right
}

// A press in a group makes it the active host, and a close command acts on
// the tab it shows, not on another group's choice.
func TestDockActiveFollowsPress(t *testing.T) {
	layout, _, _ := dockTwoGroups()
	var last DockActive
	changes := 0
	p := dockSampleProps()
	p.OnActiveChange = func(a DockActive) { last = a }
	p.OnChange = func(*DockLayout) { changes++ }
	tt := dockTester(layout, p, 800, 600)

	if last.Tab.ID != "a" || last.Node == nil {
		t.Fatalf("the first active tab is %v, want the tree's first tab", last.Tab)
	}
	r := dockPanel(t, tt, "Gamma")
	at := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Press(at, 0)
	tt.Release(at)
	tt.Frame()
	if last.Tab.ID != "c" || last.Node == nil {
		t.Fatalf("the active tab is %v, want the pressed group's", last.Tab)
	}

	if !DockRemoveTab(layout, last.Tab.ID) {
		t.Fatal("the active tab was not found")
	}
	tt.Frame()
	if dockHasTab(layout, "c") {
		t.Fatal("the close left the active tab in place")
	}
	if !dockHasTab(layout, "a") || !dockHasTab(layout, "b") {
		t.Fatal("the close took a tab of another group")
	}
	if changes == 0 {
		t.Fatal("the close did not report a change")
	}
}

// Closing the border the pointer was in hands the active place back to the
// group it was in before.
func TestDockActiveFallsBackFromClosedBorder(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Borders: []DockBorder{{Edge: DockLeft, Tabs: []DockTab{
			{ID: "o", Title: "Outline"},
		}}},
	}
	var last DockActive
	p := dockSampleProps()
	p.OnActiveChange = func(a DockActive) { last = a }
	tt := dockTester(layout, p, 800, 600)

	if last.Node == nil || last.Tab.ID != "a" {
		t.Fatalf("the first active tab is %v, want the tree's", last.Tab)
	}
	if !DockShow(layout, "o") {
		t.Fatal("the border tab was not found")
	}
	tt.Frame()
	if last.Border == nil || last.Tab.ID != "o" {
		t.Fatalf("the active tab is %v, want the shown border tab", last.Tab)
	}

	if !DockOpenBorder(layout, DockLeft, false) {
		t.Fatal("the border was not found")
	}
	tt.Frame()
	if last.Node == nil || last.Tab.ID != "a" {
		t.Fatalf("the active tab is %v, want the group before the border", last.Tab)
	}
}

// A command moves a tab by ID into another group, joining it or splitting
// it off, and a locked dock refuses.
func TestDockMoveByID(t *testing.T) {
	layout, left, _ := dockTwoGroups()
	tt := dockTester(layout, dockSampleProps(), 800, 600)

	if !DockMove(layout, "c", DockDropTarget{Node: left}) {
		t.Fatal("the move into the other group was refused")
	}
	tt.Frame()
	if got := left.Tabs; len(got) != 3 || got[2].ID != "c" {
		t.Fatalf("the group holds %v, want the moved tab at the end", got)
	}

	if !DockMove(layout, "c", DockDropTarget{Node: left, Edge: DockBottom}) {
		t.Fatal("the split move was refused")
	}
	tt.Frame()
	root := layout.Root
	if root == nil || root.Type != DockSplitNode || !root.Vertical {
		t.Fatalf("the layout is %v, want a vertical split", root)
	}
	if root.Second == nil || len(root.Second.Tabs) != 1 || root.Second.Tabs[0].ID != "c" {
		t.Fatalf("the second pane is %v, want the moved tab alone", root.Second)
	}
}

// A locked dock refuses a command, as it refuses a drag.
func TestDockMoveLockedRefuses(t *testing.T) {
	layout, left, _ := dockTwoGroups()
	p := dockSampleProps()
	p.Locked = true
	tt := dockTester(layout, p, 800, 600)

	if DockMove(layout, "c", DockDropTarget{Node: left}) {
		t.Fatal("a locked dock moved a tab")
	}
	tt.Frame()
	if !dockHasTab(layout, "c") || len(left.Tabs) != 2 {
		t.Fatal("a refused move changed the layout")
	}
}

// The maximize and restore commands act on a tabset by ID.
func TestDockMaximizeRestoreByID(t *testing.T) {
	layout, _, _ := dockTwoGroups()
	tt := dockTester(layout, dockSampleProps(), 800, 600)

	if DockMaximize(layout, "missing") {
		t.Fatal("a missing tabset was maximized")
	}
	if !DockMaximize(layout, "right") || layout.Maximized != "right" {
		t.Fatal("the tabset was not maximized")
	}
	tt.Frame()
	if !DockRestore(layout) || layout.Maximized != "" {
		t.Fatal("the layout was not restored")
	}
	if DockRestore(layout) {
		t.Fatal("an empty layout reported a restore")
	}
}

// A tab's trailing mark and a group's header actions draw where the kit
// leaves room for them.
func TestDockTabTrailingAndHeaderActions(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"})}
	seen := map[string]int{}
	p := dockSampleProps()
	p.TabTrailing = func(tab DockTab) {
		seen["tab:"+tab.ID]++
		ui.Text("dirty")
	}
	p.HeaderActions = func(target DockDropTarget) {
		if target.Node != nil {
			seen["header"]++
		}
		ui.Text("actions")
	}
	tt := dockTester(layout, p, 400, 300)

	if seen["tab:a"] == 0 {
		t.Fatal("the tab's trailing builder did not run")
	}
	if seen["header"] == 0 {
		t.Fatal("the header actions builder did not run for a tabset")
	}
	if !dockHasText(tt, "dirty") || !dockHasText(tt, "actions") {
		t.Fatal("the slots drew nothing")
	}
}
