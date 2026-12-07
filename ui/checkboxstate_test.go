package vlenyui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A click moves a mixed box to chosen, a chosen box to off, and an off box to
// chosen: the base's cycle, which a select-all box relies on.
func TestCheckboxStateClickCycles(t *testing.T) {
	state := ui.NewSignal(ui.CheckMixed)
	tr := ui.NewTester(func() {
		CheckboxState(state, "Select all")
	}, 480, 240)
	tr.Frame()
	cases := []struct {
		from, to ui.CheckState
	}{
		{ui.CheckMixed, ui.CheckOn},
		{ui.CheckOn, ui.CheckOff},
		{ui.CheckOff, ui.CheckOn},
	}
	for _, tc := range cases {
		state.Set(tc.from)
		tr.Frame()
		if err := tr.Click("Select all"); err != nil {
			t.Fatalf("from %v: click: %v", tc.from, err)
		}
		if got := state.Get(); got != tc.to {
			t.Errorf("a click from %v set %v, want %v", tc.from, got, tc.to)
		}
	}
}

// Space toggles the focused box, and Tab reaches it: the row is one stop, as
// a check box is.
func TestCheckboxStateSpaceToggles(t *testing.T) {
	state := ui.NewSignal(ui.CheckOff)
	tr := ui.NewTester(func() {
		CheckboxState(state, "Select all")
	}, 480, 240)
	tr.Key(0, ui.KeyTab)
	if !tr.Focused("Select all") {
		t.Fatal("Tab did not focus the check box, want it a Tab stop")
	}
	tr.Key(0, ui.KeySpace)
	if got := state.Get(); got != ui.CheckOn {
		t.Errorf("Space set %v, want CheckOn", got)
	}
	tr.Key(0, ui.KeySpace)
	if got := state.Get(); got != ui.CheckOff {
		t.Errorf("a second Space set %v, want CheckOff", got)
	}
}

// Assistive technology reads the three states apart: off and on as checked or
// not, mixed as partly checked.
func TestCheckboxStateAccessibleStates(t *testing.T) {
	state := ui.NewSignal(ui.CheckOff)
	tr := ui.NewTester(func() {
		CheckboxState(state, "Select all")
	}, 480, 240)
	cases := []struct {
		state          ui.CheckState
		checked, mixed bool
	}{
		{ui.CheckOff, false, false},
		{ui.CheckOn, true, false},
		{ui.CheckMixed, false, true},
	}
	for _, tc := range cases {
		state.Set(tc.state)
		tr.Frame()
		info, ok := tr.AccessByRole(ui.RoleCheckBox, "Select all")
		if !ok {
			t.Fatalf("%v: no check box named Select all", tc.state)
		}
		if info.Checked != tc.checked || info.Mixed != tc.mixed {
			t.Errorf("%v: checked=%v mixed=%v, want %v and %v",
				tc.state, info.Checked, info.Mixed, tc.checked, tc.mixed)
		}
	}
}

// A nil state signal is a programming error the message names.
func TestCheckboxStateNeedsState(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		CheckboxState(nil, "Select all")
	})
	if !panicked {
		t.Fatal("CheckboxState with a nil state signal did not panic")
	}
	if !strings.Contains(msg, "CheckboxState") || !strings.Contains(msg, "state") {
		t.Fatalf("panic message = %q, want it to name CheckboxState and state", msg)
	}
}
