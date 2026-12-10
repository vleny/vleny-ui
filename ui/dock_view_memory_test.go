package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// dockSizeMemoryBorder is one left border of two views that may remember
// their own depth.
func dockSizeMemoryBorder(remember bool) *DockLayout {
	return &DockLayout{
		Root: NewDockTabset(DockTab{ID: "main", Title: "Main"}),
		Borders: []DockBorder{{
			Edge:          DockLeft,
			Size:          200,
			Open:          true,
			RememberSizes: remember,
			Tabs: []DockTab{
				{ID: "files", Title: "Files"},
				{ID: "diff", Title: "Diff"},
			},
		}},
	}
}

// dockDragBorderDivider drags the border's divider from the current depth by
// dx DIPs.
func dockDragBorderDivider(tt *ui.Tester, layout *DockLayout, dx float32) {
	x := float32(dockBorderRail) + layout.Borders[0].Size
	y := float32(300)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + dx, Y: y})
	tt.Release(ui.Point{X: x + dx, Y: y})
	tt.Frame()
}

// Two views of one border keep the depth each took, and choosing one gives
// it back.
func TestDockBorderRemembersViewSizes(t *testing.T) {
	layout := dockSizeMemoryBorder(true)
	tt := dockTester(layout, dockSampleProps(), 800, 600)

	dockDragBorderDivider(tt, layout, 120)
	if got := layout.Borders[0].Size; got < 300 {
		t.Fatalf("the border depth is %v after dragging outward, want more than 300", got)
	}
	filesDepth := layout.Borders[0].Size
	if got := layout.Borders[0].ViewSizes["files"]; got != filesDepth {
		t.Fatalf("Files remembered %v, want its depth %v", got, filesDepth)
	}

	dockClickTab(t, tt, "Diff")
	tt.Frame()
	if got := layout.Borders[0].Size; got != filesDepth {
		t.Fatalf("an unremembered view changed the depth to %v, want %v", got, filesDepth)
	}

	dockDragBorderDivider(tt, layout, -200)
	diffDepth := layout.Borders[0].Size
	if diffDepth >= filesDepth {
		t.Fatalf("Diff depth %v did not shrink below Files depth %v", diffDepth, filesDepth)
	}
	if got := layout.Borders[0].ViewSizes["diff"]; got != diffDepth {
		t.Fatalf("Diff remembered %v, want its depth %v", got, diffDepth)
	}

	dockClickTab(t, tt, "Files")
	tt.Frame()
	if got := layout.Borders[0].Size; got != filesDepth {
		t.Fatalf("choosing Files gave depth %v, want %v", got, filesDepth)
	}
}

// A clone copies remembered sizes, so editing one layout's map leaves the
// other's alone.
func TestDockCloneCopiesViewSizes(t *testing.T) {
	l := &DockLayout{
		EdgeAlign: DockEdgeAlignBar,
		Borders: []DockBorder{{
			RememberSizes: true,
			ViewSizes:     map[string]float32{"files": 300},
		}},
	}
	c := DockClone(l)
	c.Borders[0].ViewSizes["files"] = 100
	if got := l.Borders[0].ViewSizes["files"]; got != 300 {
		t.Fatalf("the clone shares the map: the original now holds %v", got)
	}
	if c.EdgeAlign != DockEdgeAlignBar {
		t.Fatalf("the clone's edge alignment is %q", c.EdgeAlign)
	}
}

// Without the switch, the border keeps one depth for every view.
func TestDockBorderWithoutMemoryKeepsOneDepth(t *testing.T) {
	layout := dockSizeMemoryBorder(false)
	tt := dockTester(layout, dockSampleProps(), 800, 600)

	dockDragBorderDivider(tt, layout, 120)
	depth := layout.Borders[0].Size
	dockClickTab(t, tt, "Diff")
	tt.Frame()
	if got := layout.Borders[0].Size; got != depth {
		t.Fatalf("the border depth changed to %v, want %v", got, depth)
	}
	if len(layout.Borders[0].ViewSizes) != 0 {
		t.Fatalf("a border without memory wrote %v", layout.Borders[0].ViewSizes)
	}
}
