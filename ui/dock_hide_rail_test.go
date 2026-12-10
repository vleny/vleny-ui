package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// dockHiddenRailBorder is one open left border whose rail is hidden.
func dockHiddenRailBorder() *DockLayout {
	return &DockLayout{
		Root: NewDockTabset(DockTab{ID: "main", Title: "Main"}),
		Borders: []DockBorder{{
			Edge: DockLeft, Size: 100, Open: true, HideRail: true,
			Tabs: []DockTab{{ID: "outline", Title: "Outline"}},
		}},
	}
}

// A hidden rail keeps its room and its buttons out of the layout, while the
// open panel still draws.
func TestDockBorderHideRail(t *testing.T) {
	layout := dockHiddenRailBorder()
	tt := dockTester(layout, dockSampleProps(), 800, 600)

	if body := dockPanel(t, tt, "Outline"); body.X != 0 {
		t.Fatalf("the panel is at %v, want it against the edge with no rail", body)
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "Outline"); ok {
		t.Fatal("the hidden rail still draws its button")
	}
	dockTab(t, tt, "Main")
}

// The command path still opens and closes the hidden border's panel.
func TestDockBorderHideRailCommands(t *testing.T) {
	layout := dockHiddenRailBorder()
	tt := dockTester(layout, dockSampleProps(), 800, 600)

	DockOpenBorder(layout, DockLeft, false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Outline"); ok {
		t.Fatal("the closed border still draws its panel")
	}
	DockOpenBorder(layout, DockLeft, true)
	tt.Frame()
	dockPanel(t, tt, "Outline")
}

// The flag survives a save and load.
func TestDockBorderHideRailPersists(t *testing.T) {
	layout := dockHiddenRailBorder()
	data, err := DockEncode(layout)
	if err != nil {
		t.Fatal(err)
	}
	back, err := DockDecode(data, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !back.Borders[0].HideRail {
		t.Fatal("HideRail did not come back")
	}
}
