package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// dockStackedBorder is one left border of two tool groups, both open.
func dockStackedBorder() *DockLayout {
	return &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Borders: []DockBorder{{
			Edge: DockLeft,
			Groups: []DockBorderGroup{
				{Tabs: []DockTab{{ID: "files", Title: "Files"}}, Open: true},
				{Tabs: []DockTab{{ID: "outline", Title: "Outline"}}, Open: true},
			},
		}},
	}
}

// Two open groups of one border stack along the edge, in one column.
func TestDockBorderGroupsStack(t *testing.T) {
	layout := dockStackedBorder()
	tt := dockTester(layout, dockSampleProps(), 800, 600)

	files := dockPanel(t, tt, "Files")
	outline := dockPanel(t, tt, "Outline")
	if files.Y >= outline.Y {
		t.Fatalf("Files at %v does not sit above Outline at %v", files, outline)
	}
	if files.X != outline.X || files.W != outline.W {
		t.Fatalf("the groups are not one column: Files %v, Outline %v", files, outline)
	}
}

// Closing one group's rail tab closes that group alone; the other keeps
// showing.
func TestDockBorderGroupClosesAlone(t *testing.T) {
	layout := dockStackedBorder()
	tt := dockTester(layout, dockSampleProps(), 800, 600)

	r := dockTab(t, tt, "Outline")
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	if layout.Borders[0].Groups[1].Open {
		t.Fatal("the rail tab did not close its group")
	}
	if !layout.Borders[0].Groups[0].Open {
		t.Fatal("closing one group closed the other")
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Outline"); ok {
		t.Fatal("the closed group still shows its body")
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Files"); !ok {
		t.Fatal("the open group lost its body")
	}
}

// A dragged divider changes the border's depth and keeps it in the model.
func TestDockBorderDepthResizes(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Borders: []DockBorder{{
			Edge: DockLeft,
			Size: 200,
			Tabs: []DockTab{{ID: "o", Title: "Outline"}},
			Open: true,
		}},
	}
	tt := dockTester(layout, dockSampleProps(), 800, 600)

	x, y := float32(dockBorderRail+200), float32(300)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 60, Y: y})
	tt.Release(ui.Point{X: x + 60, Y: y})
	tt.Frame()
	if got := layout.Borders[0].Size; got <= 200 {
		t.Fatalf("the border depth is %v after a drag outward, want more than 200", got)
	}
}

// The groups survive an encode and decode round trip.
func TestDockBorderGroupsRoundTrip(t *testing.T) {
	layout := dockStackedBorder()
	b, err := DockEncode(layout)
	if err != nil {
		t.Fatal(err)
	}
	back, err := DockDecode(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(back.Borders) != 1 || len(back.Borders[0].Groups) != 2 {
		t.Fatalf("decoded border = %+v, want its two groups", back.Borders)
	}
	if !back.Borders[0].Groups[0].Open || !back.Borders[0].Groups[1].Open {
		t.Fatal("the decoded groups lost their open state")
	}
	if back.Borders[0].Groups[1].Tabs[0].ID != "outline" {
		t.Fatal("the decoded groups lost their tabs")
	}
}

// Each edge keeps its place: left and right run the full height, top and
// bottom run between them.
func TestDockBordersOnEveryEdge(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Borders: []DockBorder{
			{Edge: DockLeft, Tabs: []DockTab{{ID: "l", Title: "Left"}}, Open: true},
			{Edge: DockRight, Tabs: []DockTab{{ID: "r", Title: "Right"}}, Open: true},
			{Edge: DockTop, Tabs: []DockTab{{ID: "t", Title: "Top"}}, Open: true},
			{Edge: DockBottom, Tabs: []DockTab{{ID: "b", Title: "Bottom"}}, Open: true},
		},
	}
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	left, right := dockPanel(t, tt, "Left"), dockPanel(t, tt, "Right")
	top, bottom := dockPanel(t, tt, "Top"), dockPanel(t, tt, "Bottom")

	if left.X >= right.X || top.Y >= bottom.Y {
		t.Fatalf("the edges are misplaced: left %v, right %v, top %v, bottom %v",
			left, right, top, bottom)
	}
	if left.Y != 0 || left.H != 600 {
		t.Fatalf("the left border is %v, want the full height", left)
	}
	if top.X <= left.X+left.W || top.X+top.W >= right.X {
		t.Fatalf("the top border %v does not run between the side borders", top)
	}
	if top.H <= 0 || bottom.H <= 0 {
		t.Fatalf("the top and bottom borders took no room: %v, %v", top, bottom)
	}
}
