package vlenyui

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

// dockPresetSample is a default layout and one named preset.
func dockPresetSample() *DockPresets {
	return &DockPresets{
		Default: "default",
		Presets: []DockPreset{
			{Name: "default", Layout: &DockLayout{
				Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
			}},
			{Name: "coding", Layout: &DockLayout{
				Root: NewDockTabset(DockTab{ID: "b", Title: "Beta"}),
			}},
		},
	}
}

// A preset saves a clone, overwrites in place, renames and deletes; the
// default is left alone by all three.
func TestDockPresetsSaveRenameDelete(t *testing.T) {
	p := dockPresetSample()
	layout := &DockLayout{Root: NewDockTabset(DockTab{ID: "c", Title: "Gamma"})}
	if !p.Save("review", layout) {
		t.Fatal("Save refused a new preset")
	}
	layout.Root.Tabs[0].Title = "Changed"
	if got := p.Find("review").Layout.Root.Tabs[0].Title; got != "Gamma" {
		t.Fatalf("the saved preset follows the live layout: title %q", got)
	}
	if !p.Save("review", &DockLayout{Root: NewDockTabset(DockTab{ID: "d", Title: "Delta"})}) {
		t.Fatal("Save refused to overwrite a preset")
	}
	if got := p.Find("review").Layout.Root.Tabs[0].Title; got != "Delta" {
		t.Fatalf("the overwritten preset holds %q", got)
	}
	if !p.Rename("review", "debug") || p.Find("debug") == nil || p.Find("review") != nil {
		t.Fatal("Rename did not move the preset")
	}
	if p.Rename("debug", "coding") {
		t.Fatal("Rename took a name already in use")
	}
	if !p.Delete("debug") || p.Find("debug") != nil {
		t.Fatal("Delete did not drop the preset")
	}

	if p.Save("default", layout) {
		t.Fatal("Save overwrote the default")
	}
	if p.Rename("default", "mine") {
		t.Fatal("Rename moved the default")
	}
	if p.Delete("default") || p.Find("default") == nil {
		t.Fatal("Delete dropped the default")
	}
}

// A set survives a round trip, and encoding it again gives the same bytes.
func TestDockPresetsRoundTrip(t *testing.T) {
	p := dockPresetSample()
	b, err := DockPresetsEncode(p)
	if err != nil {
		t.Fatal(err)
	}
	back, err := DockPresetsDecode(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	if back.Default != "default" || len(back.Presets) != 2 ||
		back.Find("coding").Layout.Root.Tabs[0].ID != "b" {
		t.Fatalf("the set came back as %+v", back)
	}
	again, err := DockPresetsEncode(back)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b, again) {
		t.Fatal("a set encoded, decoded and encoded again changed")
	}
}

// Sets that would not load again are refused, in both directions.
func TestDockPresetsRefusesBadDocuments(t *testing.T) {
	if _, err := DockPresetsDecode([]byte(`{"version":99}`), nil); err == nil {
		t.Fatal("a newer set loaded")
	}
	if _, err := DockPresetsDecode([]byte(`{"presets":[{"name":"a"},{"name":"a"}]}`), nil); err == nil {
		t.Fatal("two presets of one name loaded")
	}
	if _, err := DockPresetsDecode([]byte(`{"default":"gone","presets":[{"name":"a"}]}`), nil); err == nil {
		t.Fatal("a missing default loaded")
	}
	if _, err := DockPresetsEncode(&DockPresets{Presets: []DockPreset{{Name: ""}}}); err == nil {
		t.Fatal("a nameless preset was written")
	}
	if _, err := DockPresetsEncode(&DockPresets{Default: "gone"}); err == nil {
		t.Fatal("a missing default was written")
	}
	dup := &DockLayout{Root: NewDockTabset(
		DockTab{ID: "same", Title: "One"},
		DockTab{ID: "same", Title: "Two"},
	)}
	if _, err := DockPresetsEncode(&DockPresets{Presets: []DockPreset{
		{Name: "bad", Layout: dup},
	}}); err == nil {
		t.Fatal("a preset with a layout DockValidate refuses was written")
	}
}

// DockApply swaps the contents of a shown layout and the dock draws it.
func TestDockApplyRebuildsShownDock(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"})}
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	dockTab(t, tt, "Alpha")

	preset := &DockLayout{Root: NewDockTabset(DockTab{ID: "b", Title: "Beta"})}
	if !DockApply(layout, preset) {
		t.Fatal("DockApply refused a layout")
	}
	tt.Frame()
	dockTab(t, tt, "Beta")
	if _, ok := tt.AccessByRole(ui.RoleTab, "Alpha"); ok {
		t.Fatal("the dock still draws the layout it had")
	}
	preset.Root.Tabs[0].Title = "Changed"
	if got := layout.Root.Tabs[0].Title; got != "Beta" {
		t.Fatalf("DockApply shares the source: the layout now holds %q", got)
	}
	if DockApply(layout, nil) {
		t.Fatal("DockApply accepted a nil source")
	}
}
