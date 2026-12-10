package vlenyui

import "testing"

// A window saved at one scale keeps its physical size when recovery lands it
// on a screen of another scale: its DIP box shrinks as the scale grows.
func TestDockRecoverWorkspaceKeepsPhysicalSize(t *testing.T) {
	w := &DockWorkspace{Windows: []DockWindow{{
		ID: "main", X: 100, Y: 100, W: 1000, H: 800, Scale: 1,
	}}}
	screens := []DockScreen{{X: 0, Y: 0, W: 1920, H: 1080, Scale: 2}}
	if !DockRecoverWorkspace(w, screens) {
		t.Fatal("the scale change reported nothing")
	}
	win := w.Windows[0]
	if win.W != 500 || win.H != 400 || win.Scale != 2 {
		t.Fatalf("the window is %+v, want a 500x400 box at scale 2", win)
	}
}

// A box saved without a scale cannot be converted; recovery records the
// screen's scale and leaves the size alone.
func TestDockRecoverWorkspaceUnknownScale(t *testing.T) {
	w := &DockWorkspace{Windows: []DockWindow{{
		ID: "main", X: 100, Y: 100, W: 1000, H: 800,
	}}}
	screens := []DockScreen{{X: 0, Y: 0, W: 1920, H: 1080, Scale: 1.5}}
	if !DockRecoverWorkspace(w, screens) {
		t.Fatal("the scale record reported nothing")
	}
	win := w.Windows[0]
	if win.W != 1000 || win.H != 800 || win.Scale != 1.5 {
		t.Fatalf("the window is %+v, want its size kept and the scale recorded", win)
	}
}

// The scale survives a workspace round trip.
func TestDockWorkspaceScaleRoundTrip(t *testing.T) {
	w := &DockWorkspace{Windows: []DockWindow{{
		ID: "main", W: 800, H: 600, Scale: 1.25,
		Layout: &DockLayout{Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"})},
	}}}
	data, err := DockWorkspaceEncode(w)
	if err != nil {
		t.Fatal(err)
	}
	back, err := DockWorkspaceDecode(data, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := back.Windows[0].Scale; got != 1.25 {
		t.Fatalf("the scale came back as %v", got)
	}
}
