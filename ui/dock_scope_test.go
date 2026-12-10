package vlenyui

import (
	"bytes"
	"testing"
)

func dockScopeLayout(id, title string) *DockLayout {
	return &DockLayout{Root: NewDockTabset(DockTab{ID: id, Title: title})}
}

// A project reads its own layout, falls back to the shared one, and comes
// back to it after Forget.
func TestDockScopedLayoutsAssign(t *testing.T) {
	s := &DockScopedLayouts{Shared: dockScopeLayout("a", "Alpha")}
	if got := s.LayoutFor("proj"); got == nil || got.Root.Tabs[0].ID != "a" {
		t.Fatalf("a project without its own layout read %+v", got)
	}

	source := dockScopeLayout("b", "Beta")
	if !s.Assign("proj", source) {
		t.Fatal("Assign refused a project")
	}
	source.Root.Tabs[0].Title = "Changed"
	if got := s.LayoutFor("proj").Root.Tabs[0].Title; got != "Beta" {
		t.Fatalf("the assigned layout follows the source: %q", got)
	}
	if !s.Forget("proj") {
		t.Fatal("Forget refused a stored project")
	}
	if got := s.LayoutFor("proj").Root.Tabs[0].ID; got != "a" {
		t.Fatalf("after Forget the project read %q, want the shared layout", got)
	}
	if !s.Assign("", nil) || s.Shared != nil || s.LayoutFor("proj") != nil {
		t.Fatal("Assign with an empty project did not clear the shared layout")
	}
	var nilSet *DockScopedLayouts
	if nilSet.LayoutFor("x") != nil || nilSet.Assign("x", source) || nilSet.Forget("x") {
		t.Fatal("a nil set accepted a call")
	}
}

// A set survives a round trip, and encoding it again gives the same bytes.
func TestDockScopedRoundTrip(t *testing.T) {
	s := &DockScopedLayouts{
		Shared:   dockScopeLayout("a", "Alpha"),
		Projects: map[string]*DockLayout{"one": dockScopeLayout("b", "Beta")},
	}
	b, err := DockScopedEncode(s)
	if err != nil {
		t.Fatal(err)
	}
	back, err := DockScopedDecode(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	if back.LayoutFor("one").Root.Tabs[0].ID != "b" ||
		back.LayoutFor("two").Root.Tabs[0].ID != "a" {
		t.Fatalf("the set came back as %+v", back)
	}
	again, err := DockScopedEncode(back)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b, again) {
		t.Fatal("a set encoded, decoded and encoded again changed")
	}
}

// Bad documents are refused in both directions.
func TestDockScopedRefusesBadDocuments(t *testing.T) {
	if _, err := DockScopedDecode([]byte(`{"version":99}`), nil); err == nil {
		t.Fatal("a newer set loaded")
	}
	if _, err := DockScopedDecode([]byte(`{"projects":{"":{"root":null}}}`), nil); err == nil {
		t.Fatal("a project without a name loaded")
	}
	if _, err := DockScopedDecode([]byte(`{"projects":{"x":{"root":{"type":"tabset","tabs":[{"id":"a","title":"A"},{"id":"a","title":"B"}]}}}}`), nil); err == nil {
		t.Fatal("a layout with duplicate IDs loaded")
	}
	if _, err := DockScopedEncode(&DockScopedLayouts{
		Projects: map[string]*DockLayout{"": dockScopeLayout("a", "Alpha")},
	}); err == nil {
		t.Fatal("a project without a name was written")
	}
	dup := &DockLayout{Root: NewDockTabset(
		DockTab{ID: "same", Title: "One"},
		DockTab{ID: "same", Title: "Two"},
	)}
	if _, err := DockScopedEncode(&DockScopedLayouts{Shared: dup}); err == nil {
		t.Fatal("a shared layout DockValidate refuses was written")
	}
}
