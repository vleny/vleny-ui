package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func checkboxGroupOptions() []CheckboxOption[string] {
	return []CheckboxOption[string]{
		{Value: "a", Label: "Alpha"},
		{Value: "b", Label: "Beta"},
		{Value: "c", Label: "Gamma"},
	}
}

// Clicking a box adds its value and clicking it again removes it, keeping the
// rest of the set.
func TestCheckboxGroupTogglesSet(t *testing.T) {
	selected := ui.NewSet("b")
	tr := ui.NewTester(func() {
		CheckboxGroup(selected, checkboxGroupOptions(), CheckboxGroupProps{})
	}, 320, 200)
	if err := tr.Click("Alpha"); err != nil {
		t.Fatalf("click Alpha: %v", err)
	}
	if !selected.PeekHas("a") || !selected.PeekHas("b") || selected.PeekLen() != 2 {
		t.Fatalf("after checking Alpha selected=%v, want a and b", selected.PeekKeys())
	}
	if err := tr.Click("Alpha"); err != nil {
		t.Fatalf("click Alpha again: %v", err)
	}
	if selected.PeekHas("a") || !selected.PeekHas("b") || selected.PeekLen() != 1 {
		t.Fatalf("after unchecking Alpha selected=%v, want only b", selected.PeekKeys())
	}
}

// A set changed outside the group moves the box on the next frame.
func TestCheckboxGroupFollowsOutsideSet(t *testing.T) {
	selected := ui.NewSet("a")
	tr := ui.NewTester(func() {
		CheckboxGroup(selected, checkboxGroupOptions(), CheckboxGroupProps{})
	}, 320, 200)
	if info, ok := tr.AccessNamed("Alpha"); !ok || !info.Checked {
		t.Fatalf("Alpha checked=%v, want true", info.Checked)
	}
	selected.Clear()
	tr.Frame()
	if info, ok := tr.AccessNamed("Alpha"); !ok || info.Checked {
		t.Fatalf("Alpha checked=%v after the set emptied, want false", info.Checked)
	}
}

// A disabled option keeps its value: its click never reaches the set.
func TestCheckboxGroupDisabledOption(t *testing.T) {
	selected := ui.NewSet[string]()
	options := []CheckboxOption[string]{
		{Value: "a", Label: "Alpha", Disabled: true},
	}
	tr := ui.NewTester(func() {
		CheckboxGroup(selected, options, CheckboxGroupProps{})
	}, 320, 120)
	_ = tr.Click("Alpha")
	if selected.PeekLen() != 0 {
		t.Fatalf("a disabled option selected %v", selected.PeekKeys())
	}
}

// The group takes its accessible name from Label without drawing it.
func TestCheckboxGroupLabelNamesTheGroup(t *testing.T) {
	selected := ui.NewSet[string]()
	tr := ui.NewTester(func() {
		CheckboxGroup(selected, checkboxGroupOptions(), CheckboxGroupProps{Label: "Letters"})
	}, 320, 200)
	if _, ok := tr.AccessByRole(ui.RoleGroup, "Letters"); !ok {
		t.Fatal("no group named Letters")
	}
}

// A non-nil options list needs a set to write into.
func TestCheckboxGroupNeedsSet(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("options with a nil set did not panic")
		}
	}()
	tr := ui.NewTester(func() {
		CheckboxGroup[string](nil, checkboxGroupOptions(), CheckboxGroupProps{})
	}, 320, 200)
	tr.Frame()
}

// An empty group draws nothing and needs no set.
func TestCheckboxGroupEmptyTakesNoSet(t *testing.T) {
	tr := ui.NewTester(func() {
		CheckboxGroup[string](nil, nil, CheckboxGroupProps{})
	}, 320, 120)
	tr.Frame()
}
