package vlenyui

import (
	"image"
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

// A drag given up, or taken by no window, leaves the layout as it was. A
// drag given up with Escape is not a tear-off.
func TestDockCrossWindowCancelKeepsTabs(t *testing.T) {
	p := dockCrossProps()
	torn := false
	p.OnTearOff = func([]DockTab, ui.Point) { torn = true }
	src := newDockWindow(&DockLayout{Root: NewDockTabset(DockTab{ID: "one", Title: "One"})}, p)
	dst := newDockTabsetWindow(DockTab{ID: "other", Title: "Other"})

	dockBeginCrossDrag(t, src.tt, "One")
	src.tt.FinishDataDrag(transfer.Result{Canceled: true, Escaped: true})

	if !dockHasTab(src.layout, "one") || dockHasTab(dst.layout, "one") {
		t.Fatal("a cancelled drag moved the tab")
	}
	if torn {
		t.Fatal("a drag given up with Escape reported a tear-off")
	}
}

// A drag let go where no dock takes it reports the tabs and the screen
// point to OnTearOff, and leaves the program to move them.
func TestDockCrossWindowTearOffReportsTabs(t *testing.T) {
	p := dockCrossProps()
	var got []DockTab
	var at ui.Point
	p.OnTearOff = func(tabs []DockTab, point ui.Point) {
		got, at = tabs, point
	}
	src := newDockWindow(&DockLayout{Root: NewDockTabset(
		DockTab{ID: "one", Title: "One"},
		DockTab{ID: "two", Title: "Two"},
	)}, p)

	dockBeginCrossDrag(t, src.tt, "One")
	src.tt.FinishDataDrag(transfer.Result{Canceled: true, Point: image.Pt(640, 480)})

	if len(got) != 1 || got[0].ID != "one" {
		t.Fatalf("tear-off reported %+v, want the dragged tab", got)
	}
	if at != (ui.Point{X: 640, Y: 480}) {
		t.Errorf("tear-off at %v, want (640, 480)", at)
	}
	if !dockHasTab(src.layout, "one") || !dockHasTab(src.layout, "two") {
		t.Fatal("a tear-off removed the tabs; the program decides")
	}
}

// A whole tabset dragged out reports all its tabs together.
func TestDockCrossWindowTearOffWholeTabset(t *testing.T) {
	p := dockCrossProps()
	var got []DockTab
	p.OnTearOff = func(tabs []DockTab, _ ui.Point) { got = tabs }
	src := newDockWindow(&DockLayout{Root: NewDockTabset(
		DockTab{ID: "one", Title: "One"},
		DockTab{ID: "two", Title: "Two"},
	)}, p)

	// An empty stretch of the header after the last tab.
	two := dockTab(t, src.tt, "Two")
	from := ui.Point{X: two.X + two.W + 24, Y: two.Y + two.H/2}
	src.tt.Press(from, 0)
	src.tt.MoveTo(ui.Point{X: from.X + 40, Y: from.Y + 40})
	if d := src.tt.DataDrag(); d == nil {
		t.Fatal("dragging the header started no drag out of the window")
	}
	src.tt.FinishDataDrag(transfer.Result{Canceled: true, Point: image.Pt(300, 200)})

	if len(got) != 2 || got[0].ID != "one" || got[1].ID != "two" {
		t.Fatalf("tear-off reported %+v, want the whole tabset", got)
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

// A window opened for a torn-off tab closes itself from OnChange once its
// last tab moves back. The callback runs once the build that reported the
// change has landed: closing the window inside that build drops its nodes
// under the dock, and the Dynamic making it panics.
func TestDockCrossWindowClosesOnEmpty(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(DockTab{ID: "one", Title: "One"})}
	var src *ui.Tester
	p := dockCrossProps()
	p.OnChange = func(l *DockLayout) {
		if l.Root == nil || len(l.Root.Tabs) == 0 {
			src.Close()
		}
	}
	srcTT := dockTester(layout, p, 400, 300)
	src = srcTT
	dst := newDockTabsetWindow(DockTab{ID: "other", Title: "Other"})

	d := dockBeginCrossDrag(t, srcTT, "One")
	op := dst.dropOnBody(t, "Other", d.Data)
	if op != transfer.Move {
		t.Fatalf("the other window took the drop as %v, want move", op)
	}
	// The source window closes itself as its last tab leaves, while the
	// drop's completion reports it.
	srcTT.FinishDataDrag(transfer.Result{Operation: op})

	if dockHasTab(layout, "one") {
		t.Fatal("the closed window kept the tab it moved away")
	}
	if !dockHasTab(dst.layout, "one") {
		t.Fatal("the other window did not take the tab")
	}
}
