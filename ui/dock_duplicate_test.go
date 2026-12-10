package vlenyui

import "testing"

// dockDuplicateSample is a tree of two tabsets and one open left border.
func dockDuplicateSample() *DockLayout {
	return &DockLayout{
		Root: NewDockSplit(false, 50,
			NewDockTabset(DockTab{ID: "editor", Title: "Editor", KeepAlive: true}),
			NewDockTabset(DockTab{ID: "preview", Title: "Preview"}),
		),
		Borders: []DockBorder{{
			Edge: DockLeft, Size: 120, Open: true,
			Tabs: []DockTab{{ID: "outline", Title: "Outline"}},
		}},
	}
}

// A duplicate keeps the source tab where it is and puts a copy with a new
// ID in the target, so a view can exist in the editor and the panel at once.
func TestDockDuplicate(t *testing.T) {
	layout := dockDuplicateSample()
	first := layout.Root.First
	second := layout.Root.Second

	id, ok := DockDuplicate(layout, "editor", DockDropTarget{Node: second})
	if !ok || id == "" || id == "editor" {
		t.Fatalf("DockDuplicate returned %q, %v", id, ok)
	}
	if len(first.Tabs) != 1 || first.Tabs[0].ID != "editor" {
		t.Fatalf("the source tab moved: %+v", first.Tabs)
	}
	if len(second.Tabs) != 2 || second.Tabs[1].ID != id {
		t.Fatalf("the copy is missing from the target: %+v", second.Tabs)
	}
	if got := second.Tabs[1]; got.Title != "Editor" || !got.KeepAlive {
		t.Fatalf("the copy lost its fields: %+v", got)
	}
	if second.Selected != 1 {
		t.Fatalf("the copy is not chosen: selected %d", second.Selected)
	}
}

// A zero target copies the tab beside itself, and an edge group is a host
// like any other.
func TestDockDuplicateTargets(t *testing.T) {
	layout := dockDuplicateSample()
	id, ok := DockDuplicate(layout, "preview", DockDropTarget{})
	if !ok || len(layout.Root.Second.Tabs) != 2 || layout.Root.Second.Tabs[1].ID != id {
		t.Fatalf("a zero target did not copy beside the source: %+v", layout.Root.Second.Tabs)
	}
	if _, ok := DockDuplicate(layout, "editor", DockDropTarget{Border: &layout.Borders[0]}); !ok {
		t.Fatal("DockDuplicate refused a border target")
	}
	if len(layout.Borders[0].Tabs) != 2 {
		t.Fatalf("the border has %+v", layout.Borders[0].Tabs)
	}
}

// A missing or disabled tab, a nil layout and a locked dock refuse the copy.
func TestDockDuplicateRefuses(t *testing.T) {
	layout := dockDuplicateSample()
	if _, ok := DockDuplicate(nil, "editor", DockDropTarget{}); ok {
		t.Fatal("a nil layout duplicated")
	}
	if _, ok := DockDuplicate(layout, "gone", DockDropTarget{}); ok {
		t.Fatal("a missing tab duplicated")
	}
	layout.Root.First.Tabs[0].Disabled = true
	if _, ok := DockDuplicate(layout, "editor", DockDropTarget{}); ok {
		t.Fatal("a disabled tab duplicated")
	}
	layout.Root.First.Tabs[0].Disabled = false
	props := dockSampleProps()
	props.Locked = true
	tt := dockTester(layout, props, 800, 600)
	tt.Frame()
	if _, ok := DockDuplicate(layout, "editor", DockDropTarget{}); ok {
		t.Fatal("a locked dock duplicated")
	}
}
