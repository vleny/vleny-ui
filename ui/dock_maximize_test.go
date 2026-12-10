package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// dockMaxBorder is a left border whose group can be maximized.
func dockMaxBorder() *DockLayout {
	return &DockLayout{
		Root: NewDockTabset(DockTab{ID: "main", Title: "Main"}),
		Borders: []DockBorder{{
			Edge: DockLeft, Size: 120, Open: true,
			Groups: []DockBorderGroup{
				{ID: "tools/outline", Open: true, Tabs: []DockTab{
					{ID: "outline", Title: "Outline"},
					{ID: "symbols", Title: "Symbols"},
				}},
				{ID: "tools/search", Tabs: []DockTab{{ID: "search", Title: "Search"}}},
			},
		}},
	}
}

// A border group fills the work area when maximized: its panel leaves the
// edge, the tree gives way, and the group's own tabs stay switchable.
func TestDockMaximizeBorderGroup(t *testing.T) {
	layout := dockMaxBorder()
	tt := dockTester(layout, dockSampleProps(), 800, 600)

	if !DockMaximize(layout, "tools/outline") {
		t.Fatal("DockMaximize did not find the group")
	}
	tt.Frame()
	body := dockPanel(t, tt, "Outline")
	if body.W < 600 || body.Y > float32(dockTabStripHeight) {
		t.Fatalf("the maximized body is %v, want the work area", body)
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "Main"); ok {
		t.Fatal("the tree still draws its tabset")
	}
	if r := dockTab(t, tt, "Symbols"); r.W == 0 {
		t.Fatal("the maximized strip lost the group's other tab")
	}

	if !DockRestore(layout) {
		t.Fatal("DockRestore reported no maximized layout")
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "Main"); !ok {
		t.Fatal("the tree did not come back")
	}
	if body := dockPanel(t, tt, "Outline"); body.W > 300 {
		t.Fatalf("the border body is %v, want it back in its edge", body)
	}
}

// Maximizing a closed group opens its panel, so restoring shows it.
func TestDockMaximizeOpensBorderGroup(t *testing.T) {
	layout := dockMaxBorder()
	layout.Borders[0].Groups[0].Open = false
	if !DockMaximize(layout, "tools/outline") {
		t.Fatal("DockMaximize did not find the closed group")
	}
	if !layout.Borders[0].Groups[0].Open {
		t.Fatal("the maximized group stayed closed")
	}
}

// A floating panel fills the work area and leaves the float layer while it
// is maximized.
func TestDockMaximizeFloat(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "main", Title: "Main"}),
		Floating: []DockFloat{{
			ID: "preview-float", X: 40, Y: 40, W: 300, H: 200,
			Tabs: []DockTab{{ID: "preview", Title: "Preview"}},
		}},
	}
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	if !DockMaximize(layout, "preview-float") {
		t.Fatal("DockMaximize did not find the float")
	}
	tt.Frame()
	if body := dockPanel(t, tt, "Preview"); body.W < 600 {
		t.Fatalf("the maximized float body is %v, want the work area", body)
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "Main"); ok {
		t.Fatal("the tree still draws while a float is maximized")
	}
	DockRestore(layout)
	tt.Frame()
	if body := dockPanel(t, tt, "Preview"); body.W > 400 {
		t.Fatalf("the restored float body is %v, want its own box", body)
	}
}

// A border from before Groups gains one, and its ID, when something needs
// to name it.
func TestDockHostEnsureID(t *testing.T) {
	layout := &DockLayout{Borders: []DockBorder{{
		Open: true, Tabs: []DockTab{{ID: "a", Title: "Alpha"}},
	}}}
	id := dockHostOfBorder(&layout.Borders[0]).ensureID(layout)
	if id == "" || len(layout.Borders[0].Groups) != 1 || layout.Borders[0].Groups[0].ID != id {
		t.Fatalf("the border was not converted: id %q, border %+v", id, layout.Borders[0])
	}
	if len(layout.Borders[0].Tabs) != 0 || !layout.Borders[0].Groups[0].Open {
		t.Fatalf("the legacy fields survived the conversion: %+v", layout.Borders[0])
	}
}

// An ID that names no host clears in normalization, and one that names a
// border group stays.
func TestDockMaximizeNormalize(t *testing.T) {
	layout := dockMaxBorder()
	layout.Maximized = "tools/outline"
	dockNormalize(layout)
	if layout.Maximized != "tools/outline" {
		t.Fatalf("normalization cleared a live border group: %q", layout.Maximized)
	}
	layout.Borders[0].Groups[0].ID = "tools/gone"
	dockNormalize(layout)
	if layout.Maximized != "" {
		t.Fatalf("normalization kept a missing host: %q", layout.Maximized)
	}
}
