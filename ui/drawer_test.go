package vlenyui

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A drawer that measured no size takes the kit's default.
func TestDrawerSizeFallsBack(t *testing.T) {
	for _, size := range []float32{0, -1} {
		if got := drawerMetricsOf(size).size; got != DrawerSizeDefault {
			t.Errorf("size %v fell back to %v, want %v", size, got, DrawerSizeDefault)
		}
	}
	if got := drawerMetricsOf(400).size; got != 400 {
		t.Errorf("size 400 became %v", got)
	}
}

// An unknown side docks to the right rather than to no edge at all.
func TestDrawerUnknownSideFallsBackToRight(t *testing.T) {
	for _, side := range []DrawerSide{DrawerRight, DrawerSide(99), DrawerSide(-1)} {
		if got := drawerSideOf(side); got != DrawerRight {
			t.Errorf("side %v folded to %v, want right", side, got)
		}
	}
}

// Each side leaves the panel flush to its edge and the window's full length
// on the other axis.
func TestDrawerDocksToEdge(t *testing.T) {
	const (
		windowW = 800
		windowH = 600
		size    = 200
	)
	cases := []struct {
		name string
		side DrawerSide
		want ui.Rect
	}{
		{"right", DrawerRight, ui.Rect{X: windowW - size, Y: 0, W: size, H: windowH}},
		{"left", DrawerLeft, ui.Rect{X: 0, Y: 0, W: size, H: windowH}},
		{"bottom", DrawerBottom, ui.Rect{X: 0, Y: windowH - size, W: windowW, H: size}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			tr := ui.NewTester(func() {
				Drawer(open, DrawerProps{Side: tc.side, Size: size, Title: "Panel"}, nil)
			}, windowW, windowH)
			tr.Frame()
			tr.Advance(2 * MotionFast)
			info, ok := tr.AccessByRole(ui.RoleDialog, "Panel")
			if !ok {
				t.Fatal("no drawer named Panel")
			}
			if !nearRect(info.Bounds, tc.want) {
				t.Fatalf("bounds %+v, want %+v", info.Bounds, tc.want)
			}
		})
	}
}

// A drawer wider than the window is capped to it instead of hanging off the
// edge.
func TestDrawerFitsNarrowWindow(t *testing.T) {
	const windowW = 300
	open := ui.NewSignal(true)
	tr := ui.NewTester(func() {
		Drawer(open, DrawerProps{Size: 400, Title: "Wide"}, nil)
	}, windowW, 300)
	tr.Frame()
	tr.Advance(2 * MotionFast)
	info, ok := tr.AccessByRole(ui.RoleDialog, "Wide")
	if !ok {
		t.Fatal("no drawer named Wide")
	}
	if info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > windowW+0.5 {
		t.Fatalf("bounds %+v overflow a %v DIP window", info.Bounds, float32(windowW))
	}
}

// A closed drawer draws nothing and takes no name.
func TestDrawerClosedDrawsNothing(t *testing.T) {
	open := ui.NewSignal(false)
	tr := ui.NewTester(func() {
		Drawer(open, DrawerProps{Title: "Hidden"}, nil)
	}, 800, 600)
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Hidden"); ok {
		t.Fatal("a closed drawer drew a panel")
	}
}

// nearRect reports whether two rects agree within half a DIP.
func nearRect(a, b ui.Rect) bool {
	const eps = 0.5
	return abs32(a.X-b.X) <= eps && abs32(a.Y-b.Y) <= eps &&
		abs32(a.W-b.W) <= eps && abs32(a.H-b.H) <= eps
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// A body taller than the window scrolls between the header and the footer, so
// the drawer's actions stay on screen instead of being pushed past its edge.
func TestDrawerLongBodyScrolls(t *testing.T) {
	open := ui.NewSignal(true)
	tr := ui.NewTester(func() {
		Drawer(open, DrawerProps{Size: 320, Title: "Panel", Footer: func() {
			SecondaryButton("Close")
		}}, func() {
			for i := range 40 {
				ui.Text(fmt.Sprintf("Row %d", i))
			}
		})
	}, 800, 600)
	tr.Frame()
	tr.Advance(2 * MotionNormal)
	tr.Frame()

	panel, ok := tr.AccessByRole(ui.RoleDialog, "Panel")
	if !ok {
		t.Fatal("no drawer named Panel")
	}
	close, ok := tr.Find("Close")
	if !ok {
		t.Fatal("the footer action was not drawn")
	}
	bottom := panel.Bounds.Y + panel.Bounds.H
	if close.Y+close.H > bottom+0.5 {
		t.Fatalf("the footer at %+v runs past the panel's bottom %v", close, bottom)
	}
}

// Escape closes a drawer as it closes a dialog: the caller's flag turns false
// and the panel slides out instead of staying.
func TestDrawerEscapeCloses(t *testing.T) {
	open := ui.NewSignal(true)
	tr := ui.NewTester(func() {
		Drawer(open, DrawerProps{Title: "Panel"}, nil)
	}, 800, 600)
	tr.Frame()
	tr.Advance(2 * MotionFast)

	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if open.Get() {
		t.Fatal("Escape left the drawer open")
	}
	tr.Advance(2 * MotionFast)
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Panel"); ok {
		t.Error("the drawer stayed after its slide out")
	}
}
