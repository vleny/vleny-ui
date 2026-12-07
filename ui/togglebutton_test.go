package vlenyui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// A click flips *on, and the button reports the change on the pass it landed,
// once per change. The zero-value look is what this test drives.
func TestToggleButtonClickToggles(t *testing.T) {
	on := false
	changes := 0
	tr := ui.NewTester(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if ToggleButton(&on, "Bold", ToggleButtonProps{}).Changed() {
			changes++
		}
	}, 480, 240)
	tr.Frame()
	if on || changes != 0 {
		t.Fatalf("before a click: on=%v changes=%d, want false and 0", on, changes)
	}
	if err := tr.Click("Bold"); err != nil {
		t.Fatalf("click Bold: %v", err)
	}
	if !on {
		t.Error("a click left the toggle off, want it on")
	}
	if changes != 1 {
		t.Errorf("Changed reported %d times for one click, want once", changes)
	}
	if err := tr.Click("Bold"); err != nil {
		t.Fatalf("click Bold again: %v", err)
	}
	if on {
		t.Error("a second click left the toggle on, want it off")
	}
	if changes != 2 {
		t.Errorf("Changed reported %d times for two clicks, want twice", changes)
	}
}

// Space flips the toggle while it has the focus, and Tab reaches it, as it
// does a button.
func TestToggleButtonSpaceToggles(t *testing.T) {
	on := false
	tr := ui.NewTester(func() {
		ToggleButton(&on, "Bold", ToggleButtonProps{})
	}, 480, 240)
	tr.Key(0, ui.KeyTab)
	if !tr.Focused("Bold") {
		t.Fatal("Tab did not focus the toggle button")
	}
	tr.Key(0, ui.KeySpace)
	if !on {
		t.Error("Space left the toggle off, want it on")
	}
	tr.Key(0, ui.KeySpace)
	if on {
		t.Error("a second Space left the toggle on, want it off")
	}
}

// Assistive technology sees a toggle button whose pressed state follows *on,
// so a screen reader says "pressed" exactly when the button looks pressed.
func TestToggleButtonAccessibleState(t *testing.T) {
	on := false
	tr := ui.NewTester(func() {
		ToggleButton(&on, "Bold", ToggleButtonProps{})
	}, 480, 240)
	tr.Frame()
	if info, ok := tr.AccessByRole(ui.RoleToggleButton, "Bold"); !ok || info.Checked {
		t.Fatalf("off: role found=%v checked=%v, want a toggle button that is not pressed", ok, info.Checked)
	}
	if err := tr.Click("Bold"); err != nil {
		t.Fatalf("click Bold: %v", err)
	}
	if info, ok := tr.AccessByRole(ui.RoleToggleButton, "Bold"); !ok || !info.Checked {
		t.Fatalf("on: role found=%v checked=%v, want a toggle button that is pressed", ok, info.Checked)
	}
}

// Every size takes its step on the button ladder, so a toggle lines up with a
// button of the same size.
func TestToggleButtonSizes(t *testing.T) {
	cases := []struct {
		name string
		size Size
		want float32
	}{
		{"Small", Small, buttonHeightSmall},
		{"Middle", Middle, buttonHeightMiddle},
		{"Large", Large, buttonHeightLarge},
	}
	for _, tc := range cases {
		on := false
		tr := ui.NewTester(func() {
			ToggleButton(&on, tc.name, ToggleButtonProps{Size: tc.size})
		}, 480, 240)
		tr.Frame()
		info, ok := tr.AccessByRole(ui.RoleToggleButton, tc.name)
		if !ok {
			t.Fatalf("%s: no toggle button", tc.name)
		}
		if !near(info.Bounds.H, tc.want) {
			t.Errorf("%s: height = %v, want the ladder's %v", tc.name, info.Bounds.H, tc.want)
		}
	}
}

// A nil on pointer is a programming error the message names.
func TestToggleButtonNeedsOn(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		ToggleButton(nil, nil, "", ToggleButtonProps{})
	})
	if !panicked {
		t.Fatal("ToggleButton with a nil on pointer did not panic")
	}
	if !strings.Contains(msg, "ToggleButton") || !strings.Contains(msg, "on") {
		t.Fatalf("panic message = %q, want it to name ToggleButton and on", msg)
	}
}

// The on face is the checked WinUI look: accent at rest, and the primary ramp
// only when On asks for it; both step with the pointer.
func TestToggleButtonFace(t *testing.T) {
	tk := theme.Dark()
	bg, fg := toggleButtonFace(&tk, Default, buttonRest)
	if bg != tk.Accent || fg != tk.AccentForeground {
		t.Errorf("default on face = %v / %v, want accent %v / %v", bg, fg, tk.Accent, tk.AccentForeground)
	}
	if bg, _ := toggleButtonFace(&tk, Filled, buttonHover); bg != tk.AccentHover {
		t.Errorf("hovered filled on face = %v, want %v", bg, tk.AccentHover)
	}
	if bg, fg := toggleButtonFace(&tk, Primary, buttonRest); bg != tk.Primary || fg != tk.PrimaryForeground {
		t.Errorf("primary on face = %v / %v, want %v / %v", bg, fg, tk.Primary, tk.PrimaryForeground)
	}
	if bg, _ := toggleButtonFace(&tk, Link, buttonActive); bg != tk.AccentActive {
		t.Errorf("pressed link on face = %v, want the default's %v", bg, tk.AccentActive)
	}
}
