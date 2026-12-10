package vlenyui

import "testing"

// dockFourBorders is one open border on every edge, each with a panel of its
// own.
func dockFourBorders(align DockEdgeAlign) *DockLayout {
	return &DockLayout{
		EdgeAlign: align,
		Root:      NewDockTabset(DockTab{ID: "main", Title: "Main"}),
		Borders: []DockBorder{
			{Edge: DockLeft, Size: 100, Open: true, Tabs: []DockTab{{ID: "l", Title: "Left"}}},
			{Edge: DockRight, Size: 100, Open: true, Tabs: []DockTab{{ID: "r", Title: "Right"}}},
			{Edge: DockTop, Size: 100, Open: true, Tabs: []DockTab{{ID: "t", Title: "Top"}}},
			{Edge: DockBottom, Size: 100, Open: true, Tabs: []DockTab{{ID: "b", Title: "Bottom"}}},
		},
	}
}

// The default alignment lets the side borders span the full height, so the
// top and bottom panels start inside the side rails and panels.
func TestDockEdgeAlignSide(t *testing.T) {
	tt := dockTester(dockFourBorders(""), dockSampleProps(), 800, 600)

	left := dockPanel(t, tt, "Left")
	top := dockPanel(t, tt, "Top")
	if left.Y != 0 || left.H != 600 {
		t.Fatalf("the left panel is %v, want the full height from the top", left)
	}
	if top.X <= left.X || top.W >= 800 {
		t.Fatalf("the top panel is %v, want it between the side borders", top)
	}
}

// DockEdgeAlignBar lets the top and bottom borders span the full width
// instead, and puts the side panels between them.
func TestDockEdgeAlignBar(t *testing.T) {
	tt := dockTester(dockFourBorders(DockEdgeAlignBar), dockSampleProps(), 800, 600)

	left := dockPanel(t, tt, "Left")
	top := dockPanel(t, tt, "Top")
	if top.X != 0 || top.W != 800 {
		t.Fatalf("the top panel is %v, want the full width", top)
	}
	if left.Y <= 0 || left.H >= 600 {
		t.Fatalf("the left panel is %v, want it between the bars", left)
	}
	if left.Y < top.Y+top.H {
		t.Fatalf("the left panel at %v starts before the top panel ends (%v)", left, top)
	}
}

// An unknown alignment repairs to the default, and a saved layout keeps a
// known one.
func TestDockEdgeAlignNormalize(t *testing.T) {
	l := dockFourBorders("diagonal")
	dockNormalize(l)
	if l.EdgeAlign != "" {
		t.Fatalf("an unknown alignment normalized to %q, want the zero value", l.EdgeAlign)
	}
	l = dockFourBorders(DockEdgeAlignBar)
	dockNormalize(l)
	if l.EdgeAlign != DockEdgeAlignBar {
		t.Fatalf("the bar alignment normalized to %q", l.EdgeAlign)
	}
}
