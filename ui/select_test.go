package vlenyui

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// The trigger shows the chosen option's label, or the placeholder when the
// value is not among the options. The first matching option wins, so a
// duplicate value cannot jump to its second entry.
func TestSelectText(t *testing.T) {
	options := []SelectOption[int]{
		{Value: 1, Label: "one"},
		{Value: 2, Label: "two"},
		{Value: 2, Label: "again"},
	}
	cases := []struct {
		name        string
		value       int
		placeholder string
		want        string
		wantIndex   int
	}{
		{"chosen", 1, "pick", "one", 0},
		{"duplicate value", 2, "pick", "two", 1},
		{"missing value", 3, "pick", "pick", -1},
		{"missing value without placeholder", 3, "", "", -1},
	}
	for _, tc := range cases {
		got, index := selectText(options, tc.value, tc.placeholder)
		if got != tc.want || index != tc.wantIndex {
			t.Errorf("%s: selectText(%d) = (%q, %d), want (%q, %d)",
				tc.name, tc.value, got, index, tc.want, tc.wantIndex)
		}
	}
}

// An empty option list has no match, so the trigger shows the placeholder.
func TestSelectTextWithoutOptions(t *testing.T) {
	got, index := selectText[int](nil, 7, "pick")
	if got != "pick" || index != -1 {
		t.Errorf("selectText with no options = (%q, %d), want (%q, -1)", got, index, "pick")
	}
}

func TestSelectTriggerMetrics(t *testing.T) {
	tk := theme.Dark()
	m := selectMetrics(&tk)
	if m.height != InlineHeight {
		t.Errorf("trigger height = %v, want the InlineHeight token %v", m.height, InlineHeight)
	}
	if m.triggerPadY != controlPadY || m.triggerPadX != controlPadX {
		t.Errorf("trigger padding = %v, %v, want the control padding %v, %v",
			m.triggerPadY, m.triggerPadX, controlPadY, controlPadX)
	}
	if m.gap != selectGap {
		t.Errorf("gap = %v, want %v", m.gap, selectGap)
	}
	if m.glyph != selectGlyphSize {
		t.Errorf("glyph = %v, want %v", m.glyph, selectGlyphSize)
	}
	if m.radius != tk.RadiusSM {
		t.Errorf("radius = %v, want the BorderRadiusSM token %v", m.radius, tk.RadiusSM)
	}
	if m.fontSize != tk.FontSize {
		t.Errorf("font size = %v, want the body size %v", m.fontSize, tk.FontSize)
	}
}

func TestSelectItemMetrics(t *testing.T) {
	tk := theme.Dark()
	m := selectMetrics(&tk)
	if m.itemPadY != SelectItemPadY || m.itemPadX != SelectItemPadX {
		t.Errorf("item padding = %v, %v, want %v, %v",
			m.itemPadY, m.itemPadX, SelectItemPadY, SelectItemPadX)
	}
}

// At rest a trigger keeps the plain border; hovered, focused or open it takes
// the primary edge the check box and radio use on hover.
func TestControlBorder(t *testing.T) {
	tk := theme.Dark()
	if got := controlBorder(&tk, false); got != tk.Border {
		t.Errorf("rest border = %v, want %v", got, tk.Border)
	}
	if got := controlBorder(&tk, true); got != tk.Primary {
		t.Errorf("active border = %v, want the primary token %v", got, tk.Primary)
	}
}

// Select needs the pointer it chooses into; a nil one is a programming error,
// caught before the context is read.
func TestSelectNilSelectedPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		Select[int, []SelectOption[int]](nil, nil, SelectProps{})
	})
	if !panicked {
		t.Fatal("Select with a nil selected pointer did not panic")
	}
	if !strings.Contains(msg, "Select") || !strings.Contains(msg, "selected") {
		t.Fatalf("panic message = %q, want it to name Select and the selected pointer", msg)
	}
}

// Select and SelectOption must instantiate for every comparable type the
// callers use; the compiler checks each one here.
func TestSelectInstantiates(t *testing.T) {
	var _ = Select[int, []SelectOption[int]]
	var _ = Select[string, []SelectOption[string]]
	var _ = SelectOption[int]{Value: 1}
	var _ = SelectOption[string]{Value: "a"}
}

// The select draws both glyphs from the embedded set; a missing or malformed
// name is a programming error the renderer would panic on.
func TestSelectIconsAreEmbedded(t *testing.T) {
	Icon("chevron-down")
	Icon("check")
}

// keyboardSelect is a tester showing one select with the given options and
// value, for the behavior tests below.
func keyboardSelect(value *ui.Signal[string], options []SelectOption[string], p SelectProps) *ui.Tester {
	return ui.NewTester(func() {
		Select(value, options, p)
	}, 320, 240)
}

// The trigger opens on Down, the arrows move the highlight, Enter writes the
// choice back into the pointer, and the trigger's accessible name and value
// follow the visible label.
func TestSelectKeyboardChooses(t *testing.T) {
	value := ui.NewSignal("m")
	options := []SelectOption[string]{
		{Value: "s", Label: "Small"},
		{Value: "m", Label: "Medium"},
		{Value: "l", Label: "Large"},
	}
	tt := keyboardSelect(value, options, SelectProps{})

	trig, ok := tt.AccessByRole(ui.RolePopUpButton, "Medium")
	if !ok {
		t.Fatal("the trigger is not named Medium")
	}
	if trig.Value != "Medium" {
		t.Errorf("trigger value = %q, want the visible label %q", trig.Value, "Medium")
	}

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown) // open, the highlight on Medium
	if _, ok := tt.AccessByRole(ui.RoleList, ""); !ok {
		t.Fatal("Down did not open the popup")
	}
	tt.Key(0, ui.KeyDown) // Large
	tt.Key(0, ui.KeyEnter)
	if got := value.Get(); got != "l" {
		t.Errorf("Enter chose %q, want %q", got, "l")
	}
	if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
		t.Error("Enter left the popup open")
	}
	trig, ok = tt.AccessByRole(ui.RolePopUpButton, "Large")
	if !ok {
		t.Fatal("the trigger did not take the new label")
	}
	if trig.Value != "Large" {
		t.Errorf("trigger value = %q, want the visible label %q", trig.Value, "Large")
	}
	if !tt.HasText("Large") {
		t.Error("the trigger does not show the new choice")
	}
}

// A value with no option shows the placeholder, and the trigger reads the
// placeholder as both name and value.
func TestSelectPlaceholder(t *testing.T) {
	value := ui.NewSignal("z")
	options := []SelectOption[string]{{Value: "s", Label: "Small"}}
	tt := keyboardSelect(value, options, SelectProps{Placeholder: "Pick one"})

	trig, ok := tt.AccessByRole(ui.RolePopUpButton, "Pick one")
	if !ok {
		t.Fatal("the trigger is not named Pick one")
	}
	if trig.Value != "Pick one" {
		t.Errorf("trigger value = %q, want the placeholder %q", trig.Value, "Pick one")
	}
	if !tt.HasText("Pick one") {
		t.Error("the trigger does not show the placeholder")
	}
	if got := value.Get(); got != "z" {
		t.Errorf("showing the placeholder changed the value to %q", got)
	}
}

// A value shared by several options marks only the first, matching the label
// the trigger shows.
func TestSelectDuplicateValueMarksFirst(t *testing.T) {
	value := ui.NewSignal(2)
	options := []SelectOption[int]{
		{Value: 2, Label: "First"},
		{Value: 2, Label: "Second"},
	}
	tt := ui.NewTester(func() {
		Select(value, options, SelectProps{})
	}, 320, 240)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)

	first, ok := tt.AccessByRole(ui.RoleListItem, "First")
	if !ok {
		t.Fatal("the popup has no option named First")
	}
	second, ok := tt.AccessByRole(ui.RoleListItem, "Second")
	if !ok {
		t.Fatal("the popup has no option named Second")
	}
	if !first.Selected {
		t.Error("the first option holding the value is not selected")
	}
	if second.Selected {
		t.Error("a later option holding the same value is selected too")
	}
	trig, ok := tt.AccessByRole(ui.RolePopUpButton, "First")
	if !ok || trig.Value != "First" {
		t.Errorf("trigger = (%v, %q, %v), want the first option's label", trig.Name, trig.Value, ok)
	}
}

// The popup keeps the dropdown gap below the trigger, so the trigger's ring
// and the panel's do not fuse into one thick line.
func TestSelectPopupGap(t *testing.T) {
	value := ui.NewSignal(0)
	options := []SelectOption[int]{{Value: 0, Label: "Zero"}, {Value: 1, Label: "One"}}
	tt := ui.NewTester(func() {
		Select(value, options, SelectProps{})
	}, 320, 240)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	// The popup enters by rising into place; advance past the entry so the
	// gap is measured where the popup lands.
	tt.Advance(2 * MotionNormal)

	trig, ok := tt.AccessByRole(ui.RolePopUpButton, "Zero")
	if !ok {
		t.Fatal("the trigger is not named Zero")
	}
	popup, ok := tt.AccessByRole(ui.RoleList, "")
	if !ok {
		t.Fatal("the popup is not open")
	}
	if got := popup.Bounds.Y - (trig.Bounds.Y + trig.Bounds.H); got != dropdownGap {
		t.Errorf("popup gap = %v, want %v below the trigger", got, dropdownGap)
	}
}

// Near the window's bottom the popup flips above the trigger, and keeps the
// same gap on that side.
func TestSelectPopupFlipsAbove(t *testing.T) {
	value := ui.NewSignal(0)
	options := []SelectOption[int]{{Value: 0, Label: "Zero"}, {Value: 1, Label: "One"}}
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Height(s.Fill)).Children(func() {
			ui.Box().Style(s.Height(520))
			Select(value, options, SelectProps{})
		})
	}, 320, 600)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Advance(2 * MotionNormal)

	trig, ok := tt.AccessByRole(ui.RolePopUpButton, "Zero")
	if !ok {
		t.Fatal("the trigger is not named Zero")
	}
	popup, ok := tt.AccessByRole(ui.RoleList, "")
	if !ok {
		t.Fatal("the popup is not open")
	}
	if popup.Bounds.Y+popup.Bounds.H >= trig.Bounds.Y {
		t.Fatalf("popup at %v, trigger at %v: want the popup above the trigger", popup.Bounds, trig.Bounds)
	}
	if got := trig.Bounds.Y - (popup.Bounds.Y + popup.Bounds.H); got != dropdownGap {
		t.Errorf("popup gap above = %v, want %v", got, dropdownGap)
	}
}

// A long list opens showing the chosen option, not its first row, so the
// choice the trigger shows stays near the trigger.
func TestSelectPopupShowsChosen(t *testing.T) {
	value := ui.NewSignal(25)
	var options []SelectOption[int]
	for i := 0; i < 30; i++ {
		options = append(options, SelectOption[int]{Value: i, Label: fmt.Sprintf("Option %d", i)})
	}
	tt := ui.NewTester(func() {
		Select(value, options, SelectProps{})
	}, 320, 240)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Advance(2 * MotionNormal)

	popup, ok := tt.AccessByRole(ui.RoleList, "")
	if !ok {
		t.Fatal("the popup is not open")
	}
	chosen, ok := tt.AccessByRole(ui.RoleListItem, "Option 25")
	if !ok {
		t.Fatal("the popup does not show the chosen option")
	}
	if chosen.Bounds.Y < popup.Bounds.Y || chosen.Bounds.Y+chosen.Bounds.H > popup.Bounds.Y+popup.Bounds.H {
		t.Errorf("chosen row at %v, popup at %v: want the row inside the popup", chosen.Bounds, popup.Bounds)
	}
}

// A disabled option takes no highlight and cannot be chosen with the keys.
func TestSelectSkipsDisabled(t *testing.T) {
	value := ui.NewSignal("s")
	options := []SelectOption[string]{
		{Value: "s", Label: "Small"},
		{Value: "m", Label: "Medium", Disabled: true},
		{Value: "l", Label: "Large"},
	}
	tt := keyboardSelect(value, options, SelectProps{})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown) // open, the highlight on Small
	medium, ok := tt.AccessByRole(ui.RoleListItem, "Medium")
	if !ok || !medium.Disabled {
		t.Fatalf("the disabled option = (%+v, %v), want it disabled", medium, ok)
	}
	tt.Key(0, ui.KeyDown) // past the disabled Medium
	tt.Key(0, ui.KeyEnter)
	if got := value.Get(); got != "l" {
		t.Errorf("Enter chose %q, want Large past the disabled option", got)
	}
}

// A long Select virtualizes its popup: opening builds only the rows in view,
// and the chosen option is scrolled into view. The arrows move the highlight,
// skipping disabled options, and Enter writes the choice back.
func TestSelectLongListVirtualizes(t *testing.T) {
	value := ui.NewSignal(100)
	var options []SelectOption[int]
	for i := 0; i < 200; i++ {
		options = append(options, SelectOption[int]{Value: i, Label: fmt.Sprintf("Option %d", i), Disabled: i == 101})
	}
	tt := ui.NewTester(func() {
		Select(value, options, SelectProps{})
	}, 320, 240)
	tt.Frame()

	before := tt.Stats()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Advance(2 * MotionNormal)
	made := tt.Stats().Made - before.Made
	if made > 120 {
		t.Errorf("opening 200 options made %d nodes, want only the rows in view", made)
	}

	popup, ok := tt.AccessByRole(ui.RoleList, "")
	if !ok {
		t.Fatal("the popup is not open")
	}
	chosen, ok := tt.AccessByRole(ui.RoleListItem, "Option 100")
	if !ok {
		t.Fatal("the popup does not show the chosen option")
	}
	if chosen.Bounds.Y < popup.Bounds.Y || chosen.Bounds.Y+chosen.Bounds.H > popup.Bounds.Y+popup.Bounds.H {
		t.Errorf("chosen row at %v, popup at %v: want the row inside the popup", chosen.Bounds, popup.Bounds)
	}
	if !chosen.Selected {
		t.Error("the chosen option is not selected")
	}

	tt.Key(0, ui.KeyDown) // past the disabled Option 101
	tt.Key(0, ui.KeyEnter)
	if got := value.Get(); got != 102 {
		t.Errorf("Enter chose %d, want 102 past the disabled option", got)
	}
	if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
		t.Error("Enter left the popup open")
	}
}
