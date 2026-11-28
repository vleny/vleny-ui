package uikit

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// tabStrip shows one strip for the behavior tests below.
func tabStrip(selected *int, labels []string, p TabsProps) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		Tabs(c, selected, labels, p)
	}, 320, 240)
}

// A click writes the tab's index back into the pointer, and assistive
// technology sees the strip as a tab list whose chosen tab is selected.
func TestTabsClickChooses(t *testing.T) {
	selected := 0
	tt := tabStrip(&selected, []string{"General", "Appearance", "Advanced"}, TabsProps{})

	if _, ok := tt.AccessByRole(ui.RoleTabList, ""); !ok {
		t.Fatal("the strip has no tab list role")
	}
	if err := tt.Click("Advanced"); err != nil {
		t.Fatal(err)
	}
	if selected != 2 {
		t.Errorf("selected = %d after clicking Advanced, want 2", selected)
	}
	chosen, ok := tt.AccessByRole(ui.RoleTab, "Advanced")
	if !ok {
		t.Fatal("the strip has no tab named Advanced")
	}
	if !chosen.Selected {
		t.Error("the clicked tab is not the selected one")
	}
	if other, ok := tt.AccessByRole(ui.RoleTab, "General"); !ok || other.Selected {
		t.Errorf("the tab left behind = (%v, %v), want it unselected", other.Selected, ok)
	}
}

// The strip is one stop of Tab; the arrows, Home and End choose while it has
// the focus and write the choice back into the pointer.
func TestTabsKeysChoose(t *testing.T) {
	selected := 0
	tt := tabStrip(&selected, []string{"General", "Appearance", "Advanced"}, TabsProps{})

	tt.Key(0, ui.KeyTab)
	steps := []struct {
		key  ui.Key
		want int
	}{
		{ui.KeyRight, 1},
		{ui.KeyEnd, 2},
		{ui.KeyLeft, 1},
		{ui.KeyHome, 0},
	}
	for _, step := range steps {
		tt.Key(0, step.key)
		if selected != step.want {
			t.Fatalf("after %v selected = %d, want %d", step.key, selected, step.want)
		}
	}
}

// A disabled tab is exposed as disabled and takes neither a click nor a key:
// the arrows step over it to the next enabled tab.
func TestTabsSkipDisabled(t *testing.T) {
	selected := 0
	disabled := TabsProps{Disabled: []bool{false, true, false}}
	tt := tabStrip(&selected, []string{"General", "Appearance", "Advanced"}, disabled)

	mid, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
	if !ok || !mid.Disabled {
		t.Fatalf("the disabled tab = (%+v, %v), want it disabled", mid, ok)
	}
	if err := tt.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	if selected != 0 {
		t.Errorf("clicking the disabled tab chose %d, want the pointer left at 0", selected)
	}

	selected = 0
	tt = tabStrip(&selected, []string{"General", "Appearance", "Advanced"}, disabled)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if selected != 2 {
		t.Errorf("Right from General chose %d, want the enabled Advanced at 2", selected)
	}
	tt.Key(0, ui.KeyLeft)
	if selected != 0 {
		t.Errorf("Left from Advanced chose %d, want the enabled General at 0", selected)
	}
}

// The strip stays within the 32 height of an inline control, and every tab
// shares that height.
func TestTabsHeight(t *testing.T) {
	selected := 0
	tt := tabStrip(&selected, []string{"General", "Appearance"}, TabsProps{})

	list, ok := tt.AccessByRole(ui.RoleTabList, "")
	if !ok {
		t.Fatal("the strip has no tab list role")
	}
	if list.Bounds.H <= 0 || list.Bounds.H > 32 {
		t.Errorf("strip height = %v, want a positive height within the 32 inline height", list.Bounds.H)
	}
	for _, name := range []string{"General", "Appearance"} {
		tab, ok := tt.AccessByRole(ui.RoleTab, name)
		if !ok {
			t.Fatalf("no tab named %s", name)
		}
		if tab.Bounds.H != list.Bounds.H {
			t.Errorf("tab %s height = %v, want the strip height %v", name, tab.Bounds.H, list.Bounds.H)
		}
	}
}

// Tabs needs the pointer it chooses into; a nil one is a programming error,
// caught before the context is read.
func TestTabsNilSelectedPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		Tabs(nil, nil, nil, TabsProps{})
	})
	if !panicked {
		t.Fatal("Tabs with a nil selected pointer did not panic")
	}
	if !strings.Contains(msg, "Tabs") || !strings.Contains(msg, "selected") {
		t.Fatalf("panic message = %q, want it to name Tabs and the selected pointer", msg)
	}
}
