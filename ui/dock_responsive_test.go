package vlenyui

import "testing"

// Auto alignment lets the sides span the full height in a wide dock and the
// bars span the full width in a tall one.
func TestDockEdgeAlignAuto(t *testing.T) {
	wide := dockFourBorders(DockEdgeAlignAuto)
	tt := dockTester(wide, dockSampleProps(), 900, 600)
	tt.Frame()
	left := dockPanel(t, tt, "Left")
	top := dockPanel(t, tt, "Top")
	if left.Y != 0 || left.H != 600 {
		t.Fatalf("the wide dock's left panel is %v, want the full height", left)
	}
	if top.X <= left.X || top.W >= 900 {
		t.Fatalf("the wide dock's top panel is %v, want it between the sides", top)
	}

	tall := dockFourBorders(DockEdgeAlignAuto)
	tt = dockTester(tall, dockSampleProps(), 500, 800)
	tt.Frame()
	top = dockPanel(t, tt, "Top")
	left = dockPanel(t, tt, "Left")
	if top.X != 0 || top.W != 500 {
		t.Fatalf("the tall dock's top panel is %v, want the full width", top)
	}
	if left.Y < top.Y+top.H {
		t.Fatalf("the tall dock's left panel %v starts before the bars end", left)
	}
}

// Auto resolves to the sides with no box yet, and an unknown value repairs
// to the sides as before.
func TestDockEdgeAlignAutoNormalize(t *testing.T) {
	l := dockFourBorders(DockEdgeAlignAuto)
	dockNormalize(l)
	if l.EdgeAlign != DockEdgeAlignAuto {
		t.Fatalf("auto normalized to %q", l.EdgeAlign)
	}
	l = dockFourBorders("diagonal")
	dockNormalize(l)
	if l.EdgeAlign != "" {
		t.Fatalf("an unknown alignment normalized to %q", l.EdgeAlign)
	}
}
