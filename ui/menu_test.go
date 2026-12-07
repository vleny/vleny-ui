package vlenyui

import (
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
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
func menuButtonView(open *ui.Signal[bool], items []MenuItemProps, onPick func(int)) func() {
	return func() {
		StyleButton(Menu(open, items, onPick), "Actions", ButtonProps{})
	}
}

// Menu needs the pointer it opens into; a nil one is a programming error,
// caught before the context is read.
func TestMenuNilOpenPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		Menu(nil, nil, nil)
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
	open := ui.NewSignal(false)
	tt := ui.NewTester(menuButtonView(open, sampleMenuItems(), nil), 320, 240)

	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if !open.Get() {
		t.Fatal("clicking the trigger did not open the menu")
	}
	if !tt.HasText("Open") || !tt.HasText("Delete") {
		t.Errorf("the open menu shows %q", tt.Texts())
	}
}

// Enter opens the menu on its first row, Down skips the disabled row, and
// Enter chooses the next one, reporting its index and closing the menu.
func TestMenuKeysChoose(t *testing.T) {
	open := ui.NewSignal(false)
	picked := -1
	tt := ui.NewTester(menuButtonView(open, sampleMenuItems(), func(i int) {
		picked = i
	}), 320, 240)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !open.Get() {
		t.Fatal("Enter on the trigger did not open the menu")
	}
	tt.Key(0, ui.KeyDown) // past Duplicate, disabled
	tt.Key(0, ui.KeyEnter)
	if picked != 2 {
		t.Errorf("Enter chose index %d, want 2 (Delete)", picked)
	}
	if open.Get() {
		t.Error("choosing a row left the menu open")
	}
	if tt.HasText("Open") {
		t.Error("the menu still shows after the choice")
	}
}

// A disabled row is out of the keys' way, and assistive technology sees it
// disabled.
func TestMenuDisabledRow(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(menuButtonView(open, sampleMenuItems(), nil), 320, 240)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	dup, ok := tt.AccessByRole(ui.RoleMenuItem, "Duplicate")
	if !ok || !dup.Disabled {
		t.Fatalf("the disabled row = (%+v, %v), want it disabled", dup, ok)
	}
}

// Escape closes the menu and gives the focus back to the trigger.
func TestMenuEscapeCloses(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(menuButtonView(open, sampleMenuItems(), nil), 320, 240)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	if open.Get() {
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
	open := ui.NewSignal(true)
	tt := ui.NewTester(menuButtonView(open, sampleMenuItems(), nil), 320, 240)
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
	open := ui.NewSignal(false)
	picked := -1
	tt := ui.NewTester(menuButtonView(open, items, func(i int) {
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
	open := ui.NewSignal(true)
	tt := ui.NewTester(menuButtonView(open, items, nil), 320, 240)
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
	open := ui.NewSignal(false)
	picked := -1
	tt := ui.NewTester(menuButtonView(open, items, func(i int) { picked = i }), 320, 240)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter) // opens on Bold
	tt.Key(0, ui.KeyDown)  // Italic
	tt.Key(0, ui.KeyEnter)
	if picked != 1 {
		t.Errorf("Enter chose index %d, want 1 (Italic)", picked)
	}
}

// A row with Radio is a radio item, the chosen one while Checked is set; a
// row without Checkbox or Radio stays a plain item even when Checked is set.
func TestMenuRadioRows(t *testing.T) {
	items := []MenuItemProps{
		{Label: "Name", Radio: true, Checked: true},
		{Label: "Date", Radio: true},
		{Label: "Size", Checked: true},
	}
	open := ui.NewSignal(true)
	tt := ui.NewTester(menuButtonView(open, items, nil), 320, 240)
	tt.Frame()

	name, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "Name")
	if !ok || !name.Checked {
		t.Errorf("the chosen row = (%+v, %v), want a chosen radio item", name, ok)
	}
	date, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "Date")
	if !ok || date.Checked {
		t.Errorf("the other row = (%+v, %v), want an unchosen radio item", date, ok)
	}
	size, ok := tt.AccessByRole(ui.RoleMenuItem, "Size")
	if !ok || size.Checked {
		t.Errorf("the row without Radio = (%+v, %v), want a plain item", size, ok)
	}

	rows := 0
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleMenuItem || info.Role == ui.RoleMenuItemRadio {
			rows++
		}
	}
	if rows != len(items) {
		t.Errorf("the menu has %d rows, want %d: a radio row must not register a second", rows, len(items))
	}
}

// A radio row takes one keyboard stop, and the choice reports its index, so
// the caller can move the mark to it.
func TestMenuRadioRowsKeepKeysAligned(t *testing.T) {
	items := []MenuItemProps{
		{Label: "Name", Radio: true, Checked: true},
		{Label: "Date", Radio: true},
	}
	open := ui.NewSignal(false)
	picked := -1
	tt := ui.NewTester(menuButtonView(open, items, func(i int) { picked = i }), 320, 240)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter) // opens on Name
	tt.Key(0, ui.KeyDown)  // Date
	tt.Key(0, ui.KeyEnter)
	if picked != 1 {
		t.Errorf("Enter chose index %d, want 1 (Date)", picked)
	}
}

// A radio row wins over a submenu: it is a choice, so it reports through
// onPick and opens no panel.
func TestMenuRadioRowWinsOverSubmenu(t *testing.T) {
	items := []MenuItemProps{
		{Label: "Name", Radio: true, Checked: true, Submenu: []MenuItemProps{
			{Label: "Hidden"},
		}},
	}
	open := ui.NewSignal(false)
	picked := -1
	tt := ui.NewTester(menuButtonView(open, items, func(i int) { picked = i }), 320, 240)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter) // opens on the radio row
	tt.Key(0, ui.KeyRight)
	if tt.HasText("Hidden") {
		t.Error("Right on a radio row opened its submenu")
	}
	tt.Key(0, ui.KeyEnter)
	if picked != 0 {
		t.Errorf("Enter chose index %d, want 0 (Name)", picked)
	}
}

// A radio row reserves the mark's room like a check box row, so a menu of
// both keeps every label on one edge: a radio row's label starts where a
// check box row's does, and a chosen radio row draws no check mark text.
func TestMenuRadioRowsShareTheMarkColumn(t *testing.T) {
	items := []MenuItemProps{
		{Label: "Bold", Checkbox: true, Checked: true},
		{Label: "Name", Radio: true, Checked: true},
		{Label: "Date", Radio: true},
	}
	open := ui.NewSignal(true)
	tt := ui.NewTester(menuButtonView(open, items, nil), 320, 240)
	tt.Frame()

	bold, ok := tt.AccessByRole(ui.RoleMenuItemCheckBox, "Bold")
	if !ok {
		t.Fatalf("the menu has no Bold row; it has %q", tt.Texts())
	}
	name, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "Name")
	if !ok {
		t.Fatalf("the menu has no Name row; it has %q", tt.Texts())
	}
	date, ok := tt.AccessByRole(ui.RoleMenuItemRadio, "Date")
	if !ok {
		t.Fatalf("the menu has no Date row; it has %q", tt.Texts())
	}
	if name.Bounds.X != bold.Bounds.X || date.Bounds.X != bold.Bounds.X {
		t.Errorf("row x = check box %v, radio %v, unchosen radio %v, want one edge for all three",
			bold.Bounds.X, name.Bounds.X, date.Bounds.X)
	}
}

// MenuButton holds its own open state: a click opens it, a choice closes it,
// and a second click on the trigger opens it again.
func TestMenuButtonHoldsOpenState(t *testing.T) {
	picked := -1
	tt := ui.NewTester(func() {
		MenuButton("Actions", sampleMenuItems(), func(i int) { picked = i })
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
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			Button("Plain", ButtonProps{})
			MenuButton("Actions", sampleMenuItems(), nil)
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
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			MenuButton("First", sampleMenuItems(), nil)
			MenuButton("Second", sampleMenuItems(), nil)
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

// submenuMenuItems is a menu whose "Move to" row opens a submenu taller than
// the rows below it, so that the pointer's way to it crosses one.
func submenuMenuItems(picked *string) []MenuItemProps {
	choose := func(name string) func() {
		return func() { *picked = name }
	}
	return []MenuItemProps{
		{Label: "Open"},
		{Label: "Move to", Submenu: []MenuItemProps{
			{Label: "Desktop", Action: choose("Desktop")},
			{Label: "Documents", Action: choose("Documents")},
			{Label: "Downloads", Action: choose("Downloads")},
			{Label: "Music", Action: choose("Music")},
			{Label: "Pictures", Action: choose("Pictures")},
		}},
		{Label: "Copy"},
		{Label: "Rename"},
	}
}

// submenuView shows one Menu with a submenu, for the behavior tests below.
func submenuView(open *ui.Signal[bool], picked *string) func() {
	return func() {
		StyleButton(Menu(open, submenuMenuItems(picked), func(i int) {
			*picked = "index " + strconv.Itoa(i)
		}), "Actions", ButtonProps{})
	}
}

// rowBox returns the box of the menu row named name.
func rowBox(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleMenuItem, name)
	if !ok {
		t.Fatalf("the menu has no row named %s; it has %q", name, tt.Texts())
	}
	return info.Bounds
}

// openOnMoveTo opens the menu and moves the pointer onto Move to, which opens
// its submenu.
func openOnMoveTo(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	b := rowBox(t, tt, "Move to")
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if !tt.HasText("Desktop") {
		t.Fatalf("moving onto Move to did not open its submenu; the menu shows %q", tt.Texts())
	}
}

// The pointer heading for the submenu across Copy keeps the submenu open and
// Copy unhighlighted, then Copy takes the highlight once the pointer rests
// there past the 300 ms grace.
func TestMenuSubmenuAimsAtPointer(t *testing.T) {
	open := ui.NewSignal(false)
	picked := ""
	tt := ui.NewTester(submenuView(open, &picked), 600, 400)
	openOnMoveTo(t, tt)

	// Copy's trailing edge, inside the triangle toward the submenu.
	copy := rowBox(t, tt, "Copy")
	tt.MoveTo(ui.Point{X: copy.X + copy.W - 4, Y: copy.Y + copy.H/2})
	if !tt.HasText("Desktop") {
		t.Fatal("crossing Copy toward the submenu closed it")
	}
	// A frame's bounds are the last frame's, and a move runs a frame: these
	// waits stay inside and then cross the 300 ms grace from the move.
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Desktop") {
		t.Fatal("the submenu closed before the grace ended")
	}
	tt.Advance(150 * time.Millisecond)
	if tt.HasText("Desktop") {
		t.Fatal("the submenu stayed after the pointer rested past the grace")
	}
	if !open.Get() {
		t.Error("the menu itself closed")
	}
}

// The pointer moving away from the submenu switches at once, outside the
// triangle.
func TestMenuSubmenuLeavesAtOnceAwayFromIt(t *testing.T) {
	open := ui.NewSignal(false)
	picked := ""
	tt := ui.NewTester(submenuView(open, &picked), 600, 400)
	openOnMoveTo(t, tt)

	rename := rowBox(t, tt, "Rename")
	tt.MoveTo(ui.Point{X: rename.X + rename.W/2, Y: rename.Y + rename.H/2})
	if tt.HasText("Desktop") {
		t.Fatal("moving down to Rename kept the submenu open")
	}
}

// Right opens the submenu and Left closes it; Enter chooses the submenu row
// through its Action.
func TestMenuSubmenuKeys(t *testing.T) {
	open := ui.NewSignal(false)
	picked := ""
	tt := ui.NewTester(submenuView(open, &picked), 600, 400)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter) // the menu, on Open
	tt.Key(0, ui.KeyDown)  // Move to
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Desktop") {
		t.Fatal("Right on Move to did not open its submenu")
	}
	tt.Key(0, ui.KeyLeft)
	if tt.HasText("Desktop") {
		t.Fatal("Left left the submenu open")
	}
	tt.Key(0, ui.KeyRight) // the submenu, on its first row
	tt.Key(0, ui.KeyEnter)
	if picked != "Desktop" {
		t.Errorf("Enter chose %q, want Desktop", picked)
	}
	if open.Get() {
		t.Error("choosing a submenu row left the menu open")
	}
}

// A row opening a submenu tells assistive technology it expands while the
// submenu shows.
func TestMenuSubmenuAccess(t *testing.T) {
	open := ui.NewSignal(false)
	picked := ""
	tt := ui.NewTester(submenuView(open, &picked), 600, 400)
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}

	parent, ok := tt.AccessByRole(ui.RoleMenuItem, "Move to")
	if !ok {
		t.Fatalf("the menu has no Move to row; it has %q", tt.Texts())
	}
	if parent.Expanded {
		t.Error("Move to says expanded before its submenu shows")
	}
	tt.MoveTo(ui.Point{X: parent.Bounds.X + parent.Bounds.W/2, Y: parent.Bounds.Y + parent.Bounds.H/2})
	parent, ok = tt.AccessByRole(ui.RoleMenuItem, "Move to")
	if !ok || !parent.Expanded {
		t.Errorf("Move to = (%+v, %v) with its submenu showing, want it expanded", parent, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Desktop"); !ok {
		t.Error("the submenu's rows are not menu items")
	}
}

// A top-level row's Action takes precedence over the menu's onPick, and a
// nested row reports through its own Action, which one index cannot name.
func TestMenuSubmenuActions(t *testing.T) {
	open := ui.NewSignal(true)
	picked := ""
	tt := ui.NewTester(func() {
		items := []MenuItemProps{
			{Label: "First", Action: func() { picked = "first" }},
			{Label: "Second"},
			{Label: "Parent", Submenu: []MenuItemProps{
				{Label: "Child", Action: func() { picked = "child" }},
			}},
		}
		StyleButton(Menu(open, items, func(i int) {
			picked = "index " + strconv.Itoa(i)
		}), "Actions", ButtonProps{})
	}, 600, 400)

	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	if picked != "first" {
		t.Errorf("First reported %q, want its own Action", picked)
	}
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	if picked != "index 1" {
		t.Errorf("Second reported %q, want index 1", picked)
	}
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Parent"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Child"); err != nil {
		t.Fatal(err)
	}
	if picked != "child" {
		t.Errorf("Child reported %q, want its own Action", picked)
	}
}

// A submenu's chevron points after its row, and before it right to left.
func TestSubmenuChevronTurn(t *testing.T) {
	if got := submenuChevronTurn(false); got != 0 {
		t.Errorf("left-to-right chevron angle = %v, want 0", got)
	}
	if got := submenuChevronTurn(true); got != 180 {
		t.Errorf("right-to-left chevron angle = %v, want 180", got)
	}
}
