package uikit

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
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

// A danger row takes the error color, the others the body color; only a
// highlighted row that can be chosen takes the tertiary fill.
func TestMenuRowColors(t *testing.T) {
	tk := theme.Dark()
	if got := menuItemColor(&tk, MenuItemProps{}); got != tk.Text {
		t.Errorf("plain row color = %v, want the body color %v", got, tk.Text)
	}
	if got := menuItemColor(&tk, MenuItemProps{Danger: true}); got != tk.Error {
		t.Errorf("danger row color = %v, want the error color %v", got, tk.Error)
	}
	if got := menuItemFill(&tk, MenuItemProps{}, true); got != tk.FillTertiary {
		t.Errorf("highlighted row fill = %v, want the tertiary fill %v", got, tk.FillTertiary)
	}
	if got := menuItemFill(&tk, MenuItemProps{}, false); got != ui.Transparent {
		t.Errorf("resting row fill = %v, want none", got)
	}
	if got := menuItemFill(&tk, MenuItemProps{Disabled: true}, true); got != ui.Transparent {
		t.Errorf("disabled row fill = %v, want none", got)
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

// A checked row is a check box item, checked for assistive technology; the
// unchecked row stays a plain item.
func TestMenuCheckedRow(t *testing.T) {
	items := []MenuItemProps{
		{Label: "Bold", Checked: true},
		{Label: "Wrap"},
	}
	open := true
	tt := ui.NewTester(menuButtonView(&open, items, nil), 320, 240)
	tt.Frame()

	bold, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Bold")
	if !ok || !bold.Checked {
		t.Errorf("the checked row = (%+v, %v), want a checked check box item", bold, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Wrap"); !ok {
		t.Error("the unchecked row is not a plain menu item")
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
