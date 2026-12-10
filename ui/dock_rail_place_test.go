package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// dockRailBorder is one open left border whose rail may sit inside the
// sidebar.
func dockRailBorder(place DockRailPlace) *DockLayout {
	return &DockLayout{
		Root: NewDockTabset(DockTab{ID: "main", Title: "Main"}),
		Borders: []DockBorder{{
			Edge: DockLeft, Size: 120, Open: true, Rail: place,
			Tabs: []DockTab{{ID: "outline", Title: "Outline"}},
		}},
	}
}

// An embedded rail runs across the sidebar above or below the panel, and
// the panel takes the full sidebar width.
func TestDockBorderRailInsideSidebar(t *testing.T) {
	for _, tc := range []struct {
		name  string
		place DockRailPlace
		above bool
	}{
		{"top", DockRailTop, true},
		{"bottom", DockRailBottom, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			layout := dockRailBorder(tc.place)
			tt := dockTester(layout, dockSampleProps(), 800, 600)

			body := dockPanel(t, tt, "Outline")
			if body.X != 0 || body.W != 120 {
				t.Fatalf("the body is %v, want the full 120 DIP sidebar", body)
			}
			btn, ok := tt.AccessByRole(ui.RoleTab, "Outline")
			if !ok {
				t.Fatal("no rail button")
			}
			if btn.Bounds.W <= btn.Bounds.H {
				t.Fatalf("the embedded button is %v, want a horizontal one", btn.Bounds)
			}
			if tc.above && btn.Bounds.Y >= body.Y {
				t.Fatalf("the top rail at %v is not above the body at %v", btn.Bounds, body)
			}
			if !tc.above && btn.Bounds.Y <= body.Y {
				t.Fatalf("the bottom rail at %v is not below the body at %v", btn.Bounds, body)
			}
		})
	}
}

// An unknown place keeps the rail on the edge.
func TestDockBorderRailNormalize(t *testing.T) {
	layout := dockRailBorder("middle")
	dockNormalize(layout)
	if layout.Borders[0].Rail != DockRailOuter {
		t.Fatalf("an unknown place normalized to %q", layout.Borders[0].Rail)
	}
}
