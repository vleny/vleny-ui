package vlenyui

import (
	"slices"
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
// order of the rest.
func TestCheckboxGroupTogglesSlice(t *testing.T) {
	selected := []string{"b"}
	tr := ui.NewTester(func(c *ui.Context) {
		CheckboxGroup(c, &selected, checkboxGroupOptions(), CheckboxGroupProps{})
	}, 320, 200)
	if err := tr.Click("Alpha"); err != nil {
		t.Fatalf("click Alpha: %v", err)
	}
	if want := []string{"b", "a"}; !slices.Equal(selected, want) {
		t.Fatalf("after checking Alpha selected=%v, want %v", selected, want)
	}
	if err := tr.Click("Alpha"); err != nil {
		t.Fatalf("click Alpha again: %v", err)
	}
	if want := []string{"b"}; !slices.Equal(selected, want) {
		t.Fatalf("after unchecking Alpha selected=%v, want %v", selected, want)
	}
}

// A slice changed outside the group moves the box on the next frame.
func TestCheckboxGroupFollowsOutsideSlice(t *testing.T) {
	selected := []string{"a"}
	tr := ui.NewTester(func(c *ui.Context) {
		CheckboxGroup(c, &selected, checkboxGroupOptions(), CheckboxGroupProps{})
	}, 320, 200)
	if info, ok := tr.Access("Alpha"); !ok || !info.Checked {
		t.Fatalf("Alpha checked=%v, want true", info.Checked)
	}
	selected = nil
	tr.Frame()
	if info, ok := tr.Access("Alpha"); !ok || info.Checked {
		t.Fatalf("Alpha checked=%v after the slice emptied, want false", info.Checked)
	}
}

// A disabled option keeps its value: its click never reaches the slice.
func TestCheckboxGroupDisabledOption(t *testing.T) {
	selected := []string{}
	options := []CheckboxOption[string]{
		{Value: "a", Label: "Alpha", Disabled: true},
	}
	tr := ui.NewTester(func(c *ui.Context) {
		CheckboxGroup(c, &selected, options, CheckboxGroupProps{})
	}, 320, 120)
	_ = tr.Click("Alpha")
	if len(selected) != 0 {
		t.Fatalf("a disabled option selected %v", selected)
	}
}

// The group takes its accessible name from Label without drawing it.
func TestCheckboxGroupLabelNamesTheGroup(t *testing.T) {
	selected := []string{}
	tr := ui.NewTester(func(c *ui.Context) {
		CheckboxGroup(c, &selected, checkboxGroupOptions(), CheckboxGroupProps{Label: "Letters"})
	}, 320, 200)
	if _, ok := tr.AccessByRole(ui.RoleGroup, "Letters"); !ok {
		t.Fatal("no group named Letters")
	}
}

// A non-nil options list needs a slice to write into.
func TestCheckboxGroupNeedsSlice(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("options with a nil slice did not panic")
		}
	}()
	tr := ui.NewTester(func(c *ui.Context) {
		CheckboxGroup[string](c, nil, checkboxGroupOptions(), CheckboxGroupProps{})
	}, 320, 200)
	tr.Frame()
}

// An empty group draws nothing and needs no slice.
func TestCheckboxGroupEmptyTakesNoSlice(t *testing.T) {
	tr := ui.NewTester(func(c *ui.Context) {
		CheckboxGroup[string](c, nil, nil, CheckboxGroupProps{})
	}, 320, 120)
	tr.Frame()
}
