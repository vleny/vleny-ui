package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// dockCompactSample is a tree tabset and one open left border.
func dockCompactSample() *DockLayout {
	return &DockLayout{
		Root: NewDockTabset(DockTab{ID: "main", Title: "Main"}),
		Borders: []DockBorder{{
			Edge: DockLeft, Size: 120, Open: true,
			Tabs: []DockTab{{ID: "outline", Title: "Outline"}},
		}},
	}
}

// The compact density shortens the tab row and narrows the rail without
// touching the caller's own content.
func TestDockCompactMetrics(t *testing.T) {
	layout := dockCompactSample()
	p := dockSampleProps()
	p.Compact = true
	tt := dockTester(layout, p, 800, 600)

	if tab := dockTab(t, tt, "Main"); tab.H != 26 {
		t.Fatalf("the compact tab is %v high, want 26", tab.H)
	}
	if body := dockPanel(t, tt, "Outline"); body.X != 28 {
		t.Fatalf("the compact border starts at %v, want a 28 DIP rail", body.X)
	}
	r, ok := tt.AccessByRole(ui.RoleTab, "Outline")
	if !ok {
		t.Fatal("no compact rail button")
	}
	if r.Bounds.W != 22 {
		t.Fatalf("the compact rail button is %v wide, want 22", r.Bounds.W)
	}
}

// The default density keeps the sizes the dock always had.
func TestDockDefaultDensity(t *testing.T) {
	layout := dockCompactSample()
	tt := dockTester(layout, dockSampleProps(), 800, 600)

	if tab := dockTab(t, tt, "Main"); tab.H != dockTabHeight {
		t.Fatalf("the tab is %v high, want %v", tab.H, float32(dockTabHeight))
	}
	if body := dockPanel(t, tt, "Outline"); body.X != dockBorderRail {
		t.Fatalf("the border starts at %v, want a %v DIP rail", body.X, float32(dockBorderRail))
	}
}
