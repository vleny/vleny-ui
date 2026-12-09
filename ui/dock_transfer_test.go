package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

// dockCrossProps draws each tab's title, and lets tabs cross windows.
func dockCrossProps() DockProps {
	return DockProps{
		Content:     func(t DockTab) { ui.Text("body " + t.Title) },
		CrossWindow: true,
	}
}

// dockBeginCrossDrag presses a tab and moves far enough to start the
// system's drag, which is the one that leaves the window.
func dockBeginCrossDrag(t *testing.T, tt *ui.Tester, name string) *ui.DraggedData {
	t.Helper()
	r := dockTab(t, tt, name)
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + r.H/2 + 40})
	d := tt.DataDrag()
	if d == nil {
		t.Fatalf("dragging %q started no drag out of the window", name)
	}
	return d
}

// dockWindow is one window's dock and the layout it shows.
type dockWindow struct {
	layout *DockLayout
	tt     *ui.Tester
}

func newDockWindow(layout *DockLayout, p DockProps) dockWindow {
	return dockWindow{layout: layout, tt: dockTester(layout, p, 400, 300)}
}

func newDockTabsetWindow(tabs ...DockTab) dockWindow {
	return newDockWindow(&DockLayout{Root: NewDockTabset(tabs...)}, dockCrossProps())
}

// dropOnBody drops data at the middle of the body named name.
func (w dockWindow) dropOnBody(t *testing.T, name string, data transfer.Data) transfer.Operation {
	t.Helper()
	r := dockPanel(t, w.tt, name)
	return w.tt.DropData(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, data, transfer.Move)
}

// A tab dragged out of one window's dock lands in another window's dock,
// and leaves the window it came from.
func TestDockTabCrossesWindows(t *testing.T) {
	src := newDockTabsetWindow(
		DockTab{ID: "one", Title: "One"},
		DockTab{ID: "two", Title: "Two"},
	)
	dst := newDockTabsetWindow(DockTab{ID: "other", Title: "Other"})

	drag := dockBeginCrossDrag(t, src.tt, "One")
	op := dst.dropOnBody(t, "Other", drag.Data)
	if op != transfer.Move {
		t.Fatalf("the other window took the drop as %v, want move", op)
	}
	src.tt.FinishDataDrag(transfer.Result{Operation: op})

	if !dockHasTab(dst.layout, "one") {
		t.Fatal("the other window did not take the tab")
	}
	if dockHasTab(src.layout, "one") {
		t.Fatal("the source kept the tab it moved away")
	}
	if !dockHasTab(src.layout, "two") {
		t.Fatal("the source lost a tab it did not drag")
	}
}

// A tab that crossed to another window crosses back, and both windows end
// with the tabs they should hold.
func TestDockTabCrossesWindowsBack(t *testing.T) {
	src := newDockTabsetWindow(
		DockTab{ID: "one", Title: "One"},
		DockTab{ID: "two", Title: "Two"},
	)
	dst := newDockTabsetWindow(DockTab{ID: "other", Title: "Other"})

	d := dockBeginCrossDrag(t, src.tt, "One")
	op := dst.dropOnBody(t, "Other", d.Data)
	src.tt.FinishDataDrag(transfer.Result{Operation: op})
	if !dockHasTab(dst.layout, "one") || dockHasTab(src.layout, "one") {
		t.Fatal("the first move did not hand the tab over")
	}

	back := dockBeginCrossDrag(t, dst.tt, "One")
	op = src.dropOnBody(t, "Two", back.Data)
	dst.tt.FinishDataDrag(transfer.Result{Operation: op})
	if !dockHasTab(src.layout, "one") || !dockHasTab(src.layout, "two") {
		t.Fatal("the tab did not come back to the window it started in")
	}
	if dockHasTab(dst.layout, "one") {
		t.Fatal("the window the tab came back from kept it")
	}
}

// A drag given up, or taken by no window, leaves the layout as it was.
func TestDockCrossWindowCancelKeepsTabs(t *testing.T) {
	src := newDockTabsetWindow(DockTab{ID: "one", Title: "One"})
	dst := newDockTabsetWindow(DockTab{ID: "other", Title: "Other"})

	dockBeginCrossDrag(t, src.tt, "One")
	src.tt.FinishDataDrag(transfer.Result{Canceled: true, Escaped: true})

	if !dockHasTab(src.layout, "one") || dockHasTab(dst.layout, "one") {
		t.Fatal("a cancelled drag moved the tab")
	}
}

// A window that refuses the drop keeps the tab where it was.
func TestDockCrossWindowRefusedKeepsTabs(t *testing.T) {
	p := dockCrossProps()
	p.DropAllowed = func(DockTab, DockDropTarget) bool { return false }
	src := newDockTabsetWindow(DockTab{ID: "one", Title: "One"})
	dst := newDockWindow(&DockLayout{Root: NewDockTabset(DockTab{ID: "other", Title: "Other"})}, p)

	drag := dockBeginCrossDrag(t, src.tt, "One")
	op := dst.dropOnBody(t, "Other", drag.Data)
	src.tt.FinishDataDrag(transfer.Result{Operation: op})

	if dockHasTab(dst.layout, "one") {
		t.Fatal("the refusing window took the tab")
	}
	if !dockHasTab(src.layout, "one") {
		t.Fatal("the tab was lost when the drop was refused")
	}
}

// A tab dropped on an empty window starts its tree, and leaves its own.
func TestDockCrossWindowStartsTree(t *testing.T) {
	src := newDockWindow(&DockLayout{Root: NewDockTabset(DockTab{ID: "one", Title: "One"})}, dockCrossProps())
	dst := newDockWindow(&DockLayout{}, dockCrossProps())

	drag := dockBeginCrossDrag(t, src.tt, "One")
	op := dst.tt.DropData(ui.Point{X: 200, Y: 150}, drag.Data, transfer.Move)
	src.tt.FinishDataDrag(transfer.Result{Operation: op})

	if dst.layout.Root == nil || !dockHasTab(dst.layout, "one") {
		t.Fatal("the empty window did not start a tree from the tab")
	}
	if dockHasTab(src.layout, "one") {
		t.Fatal("the source kept the tab it moved away")
	}
}

// A drop of data of this window's own tabs on this window is refused, so a
// window never doubles a tab or loses one over itself.
func TestDockCrossWindowDropOnOwnTabsDoesNothing(t *testing.T) {
	src := newDockTabsetWindow(
		DockTab{ID: "one", Title: "One"},
		DockTab{ID: "two", Title: "Two"},
	)

	drag := dockBeginCrossDrag(t, src.tt, "One")
	op := src.dropOnBody(t, "One", drag.Data)
	src.tt.FinishDataDrag(transfer.Result{Operation: op})

	tabs := src.layout.Root.Tabs
	if len(tabs) != 2 || tabs[0].ID != "one" || tabs[1].ID != "two" {
		t.Fatalf("the tabs are %v, want the two the window started with", tabs)
	}
}

// A tab without an ID stays in its window, since another window names a
// tab by ID.
func TestDockCrossWindowNeedsTabIDs(t *testing.T) {
	src := newDockTabsetWindow(DockTab{Title: "One"})
	r := dockTab(t, src.tt, "One")
	src.tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	src.tt.MoveTo(ui.Point{X: r.X + r.W/2 + 40, Y: r.Y + r.H/2 + 40})
	if d := src.tt.DataDrag(); d != nil {
		t.Fatal("a tab without an ID started a drag out of the window")
	}
}
