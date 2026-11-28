package uikit

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// sampleMenuItems is a menu with a shortcut, a disabled row and a danger row.
func sampleMenuItems() []MenuItemProps {
	return []MenuItemProps{
		{Label: "Open", Shortcut: "Ctrl+O"},
		{Label: "Duplicate", Disabled: true},
		{Label: "Delete", Shortcut: "Del", Danger: true},
	}
}

// menuButtonView shows one Menu with a styled trigger, for the behavior tests
// below.
func menuButtonView(open *bool, items []MenuItemProps, onPick func(int)) func(c *ui.Context) {
	return func(c *ui.Context) {
		StyleButton(c, Menu(c, open, items, onPick), "Actions", ButtonProps{})
	}
}

// Menu needs the pointer it opens into; a nil one is a programming error,
// caught before the context is read.
func TestMenuNilOpenPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		Menu(nil, nil, nil, nil)
	})
	if !panicked {
		t.Fatal("Menu with a nil open pointer did not panic")
	}
	if !strings.Contains(msg, "Menu") || !strings.Contains(msg, "open") {
		t.Fatalf("panic message = %q, want it to name Menu and the open pointer", msg)
	}
}

// A click on the trigger opens the menu and builds its rows.
func TestMenuClickOpens(t *testing.T) {
	open := false
	tt := ui.NewTester(menuButtonView(&open, sampleMenuItems(), nil), 320, 240)

	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if !open {
		t.Fatal("clicking the trigger did not open the menu")
	}
	if !tt.HasText("Open") || !tt.HasText("Delete") {
		t.Errorf("the open menu shows %q", tt.Texts())
	}
}

// Enter opens the menu on its first row, Down skips the disabled row, and
// Enter chooses the next one, reporting its index and closing the menu.
func TestMenuKeysChoose(t *testing.T) {
	open := false
	picked := -1
	tt := ui.NewTester(menuButtonView(&open, sampleMenuItems(), func(i int) {
		picked = i
	}), 320, 240)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !open {
		t.Fatal("Enter on the trigger did not open the menu")
	}
	tt.Key(0, ui.KeyDown) // past Duplicate, disabled
	tt.Key(0, ui.KeyEnter)
	if picked != 2 {
		t.Errorf("Enter chose index %d, want 2 (Delete)", picked)
	}
	if open {
		t.Error("choosing a row left the menu open")
	}
	if tt.HasText("Open") {
		t.Error("the menu still shows after the choice")
	}
}

// A disabled row is out of the keys' way, and assistive technology sees it
// disabled.
func TestMenuDisabledRow(t *testing.T) {
	open := false
	tt := ui.NewTester(menuButtonView(&open, sampleMenuItems(), nil), 320, 240)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	dup, ok := tt.AccessByRole(ui.RoleMenuItem, "Duplicate")
	if !ok || !dup.Disabled {
		t.Fatalf("the disabled row = (%+v, %v), want it disabled", dup, ok)
	}
}

// Escape closes the menu and gives the focus back to the trigger.
func TestMenuEscapeCloses(t *testing.T) {
	open := false
	tt := ui.NewTester(menuButtonView(&open, sampleMenuItems(), nil), 320, 240)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Error("Escape left the menu open")
	}
	if !tt.Focused("Actions") {
		t.Error("Escape did not give the focus back to the trigger")
	}
	if tt.HasText("Open") {
		t.Error("the menu still shows after Escape")
	}
}

// The shortcut text is a hint: it shows, but the row's accessible name is the
// label alone.
func TestMenuShortcutIsNotTheName(t *testing.T) {
	open := true
	tt := ui.NewTester(menuButtonView(&open, sampleMenuItems(), nil), 320, 240)
	tt.Frame()

	row, ok := tt.AccessByRole(ui.RoleMenuItem, "Open")
	if !ok {
		t.Fatalf("the menu has no row named Open; it has %q", tt.Texts())
	}
	if row.Name != "Open" {
		t.Errorf("row name = %q, want the label alone", row.Name)
	}
	if !tt.HasText("Ctrl+O") {
		t.Error("the shortcut does not show")
	}
}

// A separator takes no place of its own: the rows after it keep the indices
// they were passed with.
func TestMenuSeparatorKeepsIndex(t *testing.T) {
	items := []MenuItemProps{
		{Label: "Open"},
		{Separator: true},
		{Label: "Close"},
	}
	open := false
	picked := -1
	tt := ui.NewTester(menuButtonView(&open, items, func(i int) {
		picked = i
	}), 320, 240)

	tt.Click("Actions")
	tt.Key(0, ui.KeyDown) // Open
	tt.Key(0, ui.KeyDown) // past the separator
	tt.Key(0, ui.KeyEnter)
	if picked != 2 {
		t.Errorf("Enter chose index %d, want 2 (Close)", picked)
	}
}

// A row with Checkbox is a check box item, checked or not for assistive
// technology; a row without it stays a plain item even when Checked is set.
func TestMenuCheckboxRows(t *testing.T) {
	items := []MenuItemProps{
		{Label: "Bold", Checkbox: true, Checked: true},
		{Label: "Italic", Checkbox: true},
		{Label: "Wrap", Checked: true},
	}
	open := true
	tt := ui.NewTester(menuButtonView(&open, items, nil), 320, 240)
	tt.Frame()

	bold, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Bold")
	if !ok || !bold.Checked {
		t.Errorf("the checked row = (%+v, %v), want a checked check box item", bold, ok)
	}
	italic, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Italic")
	if !ok || italic.Checked {
		t.Errorf("the unchecked row = (%+v, %v), want an unchecked check box item", italic, ok)
	}
	wrap, ok := tt.AccessByRole(ui.RoleMenuItem, "Wrap")
	if !ok || wrap.Checked {
		t.Errorf("the row without Checkbox = (%+v, %v), want a plain item", wrap, ok)
	}

	rows := 0
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleMenuItem || info.Role == ui.RoleMenuItemCheckBox {
			rows++
		}
	}
	if rows != len(items) {
		t.Errorf("the menu has %d rows, want %d: a check box row must not register a second", rows, len(items))
	}
}

// A check box row takes one keyboard stop, so the keys land on the rows the
// caller passed in the order they passed them.
func TestMenuCheckboxRowsKeepKeysAligned(t *testing.T) {
	items := []MenuItemProps{
		{Label: "Bold", Checkbox: true, Checked: true},
		{Label: "Italic", Checkbox: true},
	}
	open := false
	picked := -1
	tt := ui.NewTester(menuButtonView(&open, items, func(i int) { picked = i }), 320, 240)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter) // opens on Bold
	tt.Key(0, ui.KeyDown)  // Italic
	tt.Key(0, ui.KeyEnter)
	if picked != 1 {
		t.Errorf("Enter chose index %d, want 1 (Italic)", picked)
	}
}

// MenuButton holds its own open state: a click opens it, a choice closes it,
// and a second click on the trigger opens it again.
func TestMenuButtonHoldsOpenState(t *testing.T) {
	picked := -1
	tt := ui.NewTester(func(c *ui.Context) {
		MenuButton(c, "Actions", sampleMenuItems(), func(i int) { picked = i })
	}, 320, 240)

	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Open") {
		t.Fatal("clicking the button did not open its menu")
	}
	tt.Key(0, ui.KeyDown) // Open
	tt.Key(0, ui.KeyDown) // Delete, past Duplicate
	tt.Key(0, ui.KeyEnter)
	if picked != 2 {
		t.Errorf("Enter chose index %d, want 2 (Delete)", picked)
	}
	if tt.HasText("Open") {
		t.Error("the menu still shows after the choice")
	}
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Open") {
		t.Error("the button does not open its menu again")
	}
}

// The menu button's open state box is out of the layout flow: in a row with a
// gap, its trigger starts one gap after the button before it, as a plain
// button would.
func TestMenuButtonStateBoxOutOfFlow(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Gap(8).Children(func() {
			Button(c, "Plain", ButtonProps{})
			MenuButton(c, "Actions", sampleMenuItems(), nil)
		})
	}, 320, 240)

	plain, ok := tt.AccessByRole(ui.RoleButton, "Plain")
	if !ok {
		t.Fatal("the row has no plain button")
	}
	actions, ok := tt.AccessByRole(ui.RoleMenuButton, "Actions")
	if !ok {
		t.Fatal("the row has no menu button")
	}
	want := plain.Bounds.X + plain.Bounds.W + 8
	if diff := actions.Bounds.X - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("menu button x = %v, want %v: the plain button's end plus the 8 gap", actions.Bounds.X, want)
	}
}

// Two menu buttons keep their own open state: opening one leaves the other
// closed across frames, and each opens after the other closes.
func TestMenuButtonsKeepSeparateState(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Gap(8).Children(func() {
			MenuButton(c, "First", sampleMenuItems(), nil)
			MenuButton(c, "Second", sampleMenuItems(), nil)
		})
	}, 320, 240)

	expanded := func(name string) bool {
		info, ok := tt.AccessByRole(ui.RoleMenuButton, name)
		if !ok {
			t.Fatalf("no menu button named %s", name)
		}
		return info.Expanded
	}

	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	for frame := 0; frame < 3; frame++ {
		if !expanded("First") {
			t.Fatalf("frame %d: First closed while it should stay open", frame)
		}
		if expanded("Second") {
			t.Fatalf("frame %d: opening First expanded Second", frame)
		}
		tt.Frame()
	}
	tt.Key(0, ui.KeyEscape)
	if expanded("First") || expanded("Second") {
		t.Error("Escape closed only one of the menus")
	}
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	if !expanded("Second") || expanded("First") {
		t.Error("opening Second changed First's state")
	}
}
