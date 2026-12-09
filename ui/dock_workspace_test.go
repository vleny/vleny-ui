package vlenyui

import (
	"bytes"
	"testing"
)

// dockWorkspaceSample is two windows: one with a grouped border, one with a
// floating panel.
func dockWorkspaceSample() *DockWorkspace {
	return &DockWorkspace{Windows: []DockWindow{
		{
			ID: "main", X: 0, Y: 0, W: 1200, H: 800,
			Layout: &DockLayout{
				Root: NewDockTabset(DockTab{ID: "a", Title: "Alpha"}),
				Borders: []DockBorder{{
					Edge: DockLeft,
					Groups: []DockBorderGroup{
						{ID: "changes", Open: true, Tabs: []DockTab{{ID: "git", Title: "Git"}}},
						{ID: "outlines", Open: false, Tabs: []DockTab{{ID: "outline", Title: "Outline"}}},
					},
				}},
			},
		},
		{
			ID: "tools", X: 1200, Y: 0, W: 600, H: 400,
			Layout: &DockLayout{
				Root: NewDockTabset(DockTab{ID: "b", Title: "Beta"}),
				Floating: []DockFloat{{X: 40, Y: 40, W: 300, H: 200,
					Tabs: []DockTab{{ID: "log", Title: "Log"}}}},
			},
		},
	}}
}

// A workspace of windows and their layouts survives a round trip, unchanged
// by a second encode.
func TestDockWorkspaceRoundTrip(t *testing.T) {
	w := dockWorkspaceSample()
	b, err := DockWorkspaceEncode(w)
	if err != nil {
		t.Fatal(err)
	}
	back, err := DockWorkspaceDecode(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(back.Windows) != 2 || back.Windows[0].ID != "main" {
		t.Fatalf("windows = %+v, want the two saved", back.Windows)
	}
	if got := back.Windows[0].Layout.Borders[0].Groups; len(got) != 2 || got[1].Open {
		t.Fatalf("the groups came back as %+v", got)
	}
	if len(back.Windows[1].Layout.Floating) != 1 {
		t.Fatal("the floating panel did not come back")
	}
	again, err := DockWorkspaceEncode(back)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b, again) {
		t.Fatal("a workspace encoded, decoded and encoded again changed")
	}
}

// A workspace from a newer build, and one with two windows of one ID, are
// refused.
func TestDockWorkspaceRefusesBadDocuments(t *testing.T) {
	if _, err := DockWorkspaceDecode([]byte(`{"version":99}`), nil); err == nil {
		t.Fatal("a newer workspace loaded")
	}
	dup := []byte(`{"windows":[{"id":"a"},{"id":"a"}]}`)
	if _, err := DockWorkspaceDecode(dup, nil); err == nil {
		t.Fatal("two windows of one ID loaded")
	}
	if _, err := DockWorkspaceEncode(&DockWorkspace{Windows: []DockWindow{
		{ID: "a"}, {ID: "a"},
	}}); err == nil {
		t.Fatal("two windows of one ID were written")
	}
}

// A window on a screen that is gone comes back to the first one, and a box
// larger than its screen shrinks to fit.
func TestDockRecoverWorkspace(t *testing.T) {
	primary := DockScreen{X: 0, Y: 0, W: 1920, H: 1080}
	secondary := DockScreen{X: 1920, Y: 0, W: 1920, H: 1080}
	w := &DockWorkspace{Windows: []DockWindow{
		{ID: "on-gone-screen", X: 2400, Y: 100, W: 800, H: 600},
	}}
	if DockRecoverWorkspace(w, []DockScreen{primary, secondary}) {
		t.Fatal("the workspace changed while both screens are here")
	}
	if !DockRecoverWorkspace(w, []DockScreen{primary}) {
		t.Fatal("removing a screen changed no window")
	}
	gone := w.Windows[0]
	if gone.X < primary.X || gone.X >= primary.X+primary.W ||
		gone.Y < primary.Y || gone.Y >= primary.Y+primary.H {
		t.Fatalf("the window on the gone screen is at %v, want it on the first screen", gone)
	}
	large := &DockWorkspace{Windows: []DockWindow{
		{ID: "too-large", X: 0, Y: 0, W: 3000, H: 2000},
	}}
	if !DockRecoverWorkspace(large, []DockScreen{primary}) {
		t.Fatal("an oversized window was left as it was")
	}
	if w := large.Windows[0]; w.W > primary.W || w.H > primary.H {
		t.Fatalf("the oversized window is %v, want it within the screen", w)
	}
}
