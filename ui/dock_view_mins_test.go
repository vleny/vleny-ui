package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A border divider stops at the chosen view's MinWidth, above the kit's 48
// DIP floor.
func TestDockBorderViewMinWidth(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "main", Title: "Main"}),
		Borders: []DockBorder{{
			Edge: DockLeft, Size: 300, Open: true,
			Tabs: []DockTab{{ID: "outline", Title: "Outline", MinWidth: 220}},
		}},
	}
	tt := dockTester(layout, dockSampleProps(), 800, 600)

	x := float32(dockBorderRail) + 300
	y := float32(300)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x - 260, Y: y})
	tt.Release(ui.Point{X: x - 260, Y: y})
	tt.Frame()
	if got := layout.Borders[0].Size; got < 220 {
		t.Fatalf("the border depth is %v, want at least the view's 220", got)
	}
}

// A float grip stops at the chosen view's MinWidth and MinHeight.
func TestDockFloatViewMinimum(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Floating: []DockFloat{{
			ID: "f1", X: 100, Y: 100, W: 600, H: 400,
			Tabs: []DockTab{{
				ID: "preview", Title: "Preview",
				MinWidth: 400, MinHeight: 300,
			}},
		}},
	}
	tt := dockTester(layout, dockSampleProps(), 900, 600)

	dockDragTo(tt,
		ui.Rect{X: 698, Y: 200, W: 1, H: 1},
		ui.Rect{X: 300, Y: 200, W: 1, H: 1})
	if got := layout.Floating[0].W; got < 400 {
		t.Fatalf("float width = %v, want at least the view's 400", got)
	}

	dockDragTo(tt,
		ui.Rect{X: 300, Y: 498, W: 1, H: 1},
		ui.Rect{X: 300, Y: 200, W: 1, H: 1})
	if got := layout.Floating[0].H; got < 300 {
		t.Fatalf("float height = %v, want at least the view's 300", got)
	}
}
