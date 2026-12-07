package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Hovering from an auto-hide overlay border's rail into its panel keeps the
// panel open, so the pointer can reach what it shows.
func TestDockAutoHideOverlayStaysOpenOnPanel(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Borders: []DockBorder{{
			Edge: DockRight, Size: 220, Open: true, AutoHide: true, Overlay: true,
			Tabs: []DockTab{{ID: "x", Title: "Explorer"}},
		}},
	}
	tt := dockTester(layout, dockSampleProps(), 900, 600)
	rail := dockTab(t, tt, "Explorer")
	panel := dockPanel(t, tt, "Explorer")
	tt.MoveTo(ui.Point{X: rail.X + rail.W/2, Y: rail.Y + rail.H/2})
	tt.MoveTo(ui.Point{X: panel.X + panel.W/2, Y: panel.Y + panel.H/2})
	tt.Frame()
	if !layout.Borders[0].Open {
		t.Fatal("the overlay panel closed as the pointer moved from its rail into it")
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Explorer"); !ok {
		t.Fatal("the overlay panel is no longer shown")
	}
}

// An empty tabset's slot adds a tab: the strip built before the slot fills
// follows on the next frame.
func TestDockEmptyTabsetHeaderFollowsSlot(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset()}
	p := dockSampleProps()
	p.Empty = func(n *DockNode) {
		n.Tabs = append(n.Tabs, DockTab{ID: "w", Title: "Welcome"})
	}
	tt := dockTester(layout, p, 800, 400)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTab, "Welcome"); !ok {
		t.Fatalf("the tab added by the empty slot is not in the strip; the dock shows %q", tt.Texts())
	}
}

// Choosing a hidden tab after pressing a floating panel to raise it scrolls
// the chosen tab into view.
func TestDockFloatRaiseKeepsScrollRequest(t *testing.T) {
	float := func(id string, x float32, tabs ...DockTab) DockFloat {
		return DockFloat{ID: id, X: x, Y: 40, W: 160, H: 160, Tabs: tabs}
	}
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Floating: []DockFloat{
			float("f1", 20,
				DockTab{ID: "t1", Title: "One"},
				DockTab{ID: "t2", Title: "Two"},
				DockTab{ID: "t3", Title: "Three"},
				DockTab{ID: "t4", Title: "Four"},
				DockTab{ID: "t5", Title: "Five"},
			),
			float("f2", 500, DockTab{ID: "u1", Title: "Other"}),
		},
	}
	tt := dockTester(layout, dockSampleProps(), 900, 400)
	// Press a visible tab: the panel rises above the other, which reorders
	// Floating and moves the panel its handlers captured.
	one := dockTab(t, tt, "One")
	at := ui.Point{X: one.X + one.W/2, Y: one.Y + one.H/2}
	tt.Press(at, 0)
	tt.Release(at)
	// The keyboard chooses the last tab, which the narrow strip cannot show.
	tt.Key(0, ui.KeyEnd)
	f := layout.Floating[0]
	if f.ID != "f1" {
		f = layout.Floating[1]
	}
	if f.Selected != 4 {
		t.Fatalf("the floating tabset chose tab %d, want the last one", f.Selected)
	}
	last := dockTab(t, tt, "Five")
	body := dockPanel(t, tt, "Five")
	if last.X < body.X || last.X+last.W > body.X+body.W {
		t.Errorf("the chosen tab sits at %v outside its panel %v", last, body)
	}
}

// The right grip of a floating panel stays on the panel's visible edge when
// the dock is narrower than the panel, so it can still be dragged.
func TestDockNarrowFloatRightGripResizes(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
		Floating: []DockFloat{{
			ID: "f1", X: 10, Y: 10, W: 360, H: 260,
			Tabs: []DockTab{{ID: "y", Title: "Output"}},
		}},
	}
	tt := dockTester(layout, dockSampleProps(), 300, 400)
	tt.Frame()
	from := ui.Point{X: 297, Y: 100}
	to := ui.Point{X: 280, Y: 100}
	tt.Press(from, 0)
	tt.MoveTo(to)
	tt.Release(to)
	if got := layout.Floating[0].W; got >= 360 {
		t.Errorf("float width = %v after dragging its right edge, want it narrowed", got)
	}
}

// A closed always-on-top float leaves no stacking behind for a new one that
// reuses its automatic ID.
func TestDockFloatIDReuseResetsStacking(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}, DockTab{ID: "b", Title: "Beta"}),
		Floating: []DockFloat{
			{AlwaysOnTop: true, X: 40, Y: 40, W: 200, H: 160,
				Tabs: []DockTab{{ID: "o1", Title: "OldOne"}, {ID: "o2", Title: "OldTwo"}}},
			{ID: "top", AlwaysOnTop: true, X: 500, Y: 40, W: 200, H: 160,
				Tabs: []DockTab{{ID: "g1", Title: "TopTab"}}},
		},
	}
	tt := dockTester(layout, dockSampleProps(), 800, 600)
	// Raise the first panel: both are always on top, and the press puts the
	// first last among them.
	old := dockTab(t, tt, "OldOne")
	tt.ClickAt(ui.Point{X: old.X + old.W/2, Y: old.Y + old.H/2})
	// Close it and add a normal panel, which takes its automatic ID back.
	// The dock rebuilds on the next tab click, keeping its render state.
	layout.Floating = []DockFloat{
		{ID: "top", AlwaysOnTop: true, X: 140, Y: 100, W: 280, H: 180,
			Tabs: []DockTab{{ID: "g1", Title: "TopTab"}}},
		{X: 100, Y: 100, W: 280, H: 180,
			Tabs: []DockTab{{ID: "n1", Title: "NewTab"}}},
	}
	dockClickTab(t, tt, "Beta")
	// At the point their tab strips overlap, the always-on-top panel must be
	// above the ordinary one.
	tt.ClickAt(ui.Point{X: 160, Y: 120})
	if tt.Focused("NewTab") {
		t.Fatal("the new ordinary panel is stacked above the always-on-top one")
	}
	if !tt.Focused("TopTab") {
		t.Fatal("the press did not reach the always-on-top panel")
	}
}
