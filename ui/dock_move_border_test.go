package vlenyui

import "testing"

// A border moves to a free edge, and the shown dock draws it there.
func TestDockMoveBorderToFreeEdge(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "main", Title: "Main"}),
		Borders: []DockBorder{{
			Edge: DockLeft, Size: 120, Open: true,
			Tabs: []DockTab{{ID: "outline", Title: "Outline"}},
		}},
	}
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	if !DockMoveBorder(layout, DockLeft, DockRight) {
		t.Fatal("DockMoveBorder refused a free edge")
	}
	if len(layout.Borders) != 1 || layout.Borders[0].Edge != DockRight {
		t.Fatalf("the borders are %+v", layout.Borders)
	}
	tt.Frame()
	if r := dockPanel(t, tt, "Outline"); r.X < 400 {
		t.Fatalf("the panel is at %v, want it on the right", r)
	}
	if !DockMoveBorder(layout, DockRight, DockRight) {
		t.Fatal("moving a border to its own edge reported false")
	}
}

// Moving onto an edge that has a border appends the groups there and keeps
// the target's settings.
func TestDockMoveBorderMergesGroups(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "main", Title: "Main"}),
		Borders: []DockBorder{
			{
				Edge: DockLeft, Size: 120, Open: true, RememberSizes: true,
				ViewSizes: map[string]float32{"files": 200},
				Tabs:      []DockTab{{ID: "files", Title: "Files"}},
			},
			{
				Edge: DockRight, Size: 260, Open: true, RememberSizes: true,
				Groups: []DockBorderGroup{{
					ID: "tools/search", Open: true,
					Tabs: []DockTab{{ID: "search", Title: "Search"}},
				}},
			},
		},
	}
	if !DockMoveBorder(layout, DockLeft, DockRight) {
		t.Fatal("DockMoveBorder refused an occupied edge")
	}
	if len(layout.Borders) != 1 {
		t.Fatalf("the borders are %+v, want one", layout.Borders)
	}
	b := layout.Borders[0]
	if b.Edge != DockRight || b.Size != 260 || len(b.Groups) != 2 || len(b.Tabs) != 0 {
		t.Fatalf("the merged border is %+v", b)
	}
	if b.Groups[0].ID != "tools/search" || b.Groups[1].Tabs[0].ID != "files" {
		t.Fatalf("the groups are %+v, want the target first", b.Groups)
	}
	if got := b.ViewSizes["files"]; got != 200 {
		t.Fatalf("the moved view's size is %v, want 200", got)
	}

	tt := dockTester(layout, dockSampleProps(), 800, 600)
	dockPanel(t, tt, "Search")
	dockPanel(t, tt, "Files")
}

// A border with the zero edge counts as left, both as the source and as the
// target.
func TestDockMoveBorderReadsEmptyEdgeAsLeft(t *testing.T) {
	layout := &DockLayout{Borders: []DockBorder{{
		Open: true, Tabs: []DockTab{{ID: "a", Title: "Alpha"}},
	}}}
	if !DockMoveBorder(layout, "", DockBottom) {
		t.Fatal("DockMoveBorder did not read the empty edge as left")
	}
	if layout.Borders[0].Edge != DockBottom {
		t.Fatalf("the border moved to %q", layout.Borders[0].Edge)
	}

	layout = &DockLayout{Borders: []DockBorder{
		{Edge: DockRight, Open: true, Tabs: []DockTab{{ID: "r", Title: "Right"}}},
		{Open: true, Tabs: []DockTab{{ID: "l", Title: "Left"}}},
	}}
	if !DockMoveBorder(layout, DockRight, DockLeft) {
		t.Fatal("DockMoveBorder did not find the empty-edge target")
	}
	if len(layout.Borders) != 1 || len(layout.Borders[0].Groups) != 2 {
		t.Fatalf("the borders are %+v, want the groups merged into the left", layout.Borders)
	}
}

// A layout without the border, and an edge that does not exist, are refused.
func TestDockMoveBorderRefusesMissing(t *testing.T) {
	layout := &DockLayout{Borders: []DockBorder{{Edge: DockLeft}}}
	if DockMoveBorder(nil, DockLeft, DockRight) {
		t.Fatal("a nil layout moved")
	}
	if DockMoveBorder(layout, DockRight, DockLeft) {
		t.Fatal("a missing border moved")
	}
	if DockMoveBorder(layout, DockLeft, "middle") {
		t.Fatal("a border moved to an unknown edge")
	}
	if layout.Borders[0].Edge != DockLeft {
		t.Fatal("a refused move changed the border")
	}
}
