package vlenyui

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// contextMenuView is a focusable row carrying a context menu, for the
// behavior tests below.
func contextMenuView(items []MenuItemProps, onPick func(int)) func() {
	return func() {
		row := ui.Box().Focusable()
		row.Children(func() { ui.Text("Row") })
		ContextMenu(row, items, onPick)
	}
}

// Shift+F10 on the focused row opens the menu and builds its rows.
func TestContextMenuShiftF10Opens(t *testing.T) {
	tt := ui.NewTester(contextMenuView(sampleMenuItems(), nil), 320, 240)

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Row") {
		t.Fatal("Tab did not focus the row")
	}
	tt.Key(ui.Shift, ui.KeyF10)
	if !tt.HasText("Open") || !tt.HasText("Delete") {
		t.Errorf("the open menu shows %q", tt.Texts())
	}
}

// A secondary click on the row opens the menu there.
func TestContextMenuRightClickOpens(t *testing.T) {
	tt := ui.NewTester(contextMenuView(sampleMenuItems(), nil), 320, 240)

	if err := tt.RightClick("Row"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Open") || !tt.HasText("Duplicate") {
		t.Errorf("the open menu shows %q", tt.Texts())
	}
}

// A secondary click opens the menu at the point pressed, not at the target's
// corner.
func TestContextMenuOpensAtPointer(t *testing.T) {
	tt := ui.NewTester(func() {
		row := ui.Box().Style(s.Width(240), s.Height(120)).Focusable()
		row.Children(func() { ui.Text("Row") })
		ContextMenu(row, sampleMenuItems(), nil)
	}, 320, 240)
	tt.Frame()

	const x, y = 60, 40
	tt.RightClickAt(ui.Point{X: x, Y: y})
	// Let the entry motion settle, so the bounds are where the panel rests.
	tt.Advance(MotionNormal)
	menu, ok := tt.AccessByRole(ui.RoleMenu, "")
	if !ok {
		t.Fatalf("the right-click opened no menu: %q", tt.Texts())
	}
	if !near(menu.Bounds.X, x) || !near(menu.Bounds.Y, y) {
		t.Errorf("menu at %v, want its top-left at the press (%v, %v)", menu.Bounds, x, y)
	}
}

// A click on a row reports its index and closes the menu.
func TestContextMenuPickReportsIndex(t *testing.T) {
	picked := -1
	tt := ui.NewTester(contextMenuView(sampleMenuItems(), func(i int) {
		picked = i
	}), 320, 240)

	if err := tt.RightClick("Row"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	if picked != 2 {
		t.Errorf("the click chose index %d, want 2 (Delete)", picked)
	}
	if tt.HasText("Delete") {
		t.Error("the menu still shows after the choice")
	}
}

// A disabled row reports nothing when pressed; the menu stays open.
func TestContextMenuDisabledRowDoesNotReport(t *testing.T) {
	picked := -1
	tt := ui.NewTester(contextMenuView(sampleMenuItems(), func(i int) {
		picked = i
	}), 320, 240)

	if err := tt.RightClick("Row"); err != nil {
		t.Fatal(err)
	}
	info, ok := tt.AccessByRole(ui.RoleMenuItem, "Duplicate")
	if !ok || !info.Disabled {
		t.Fatalf("the disabled row = (%+v, %v), want it disabled", info, ok)
	}
	r, ok := tt.Find("Duplicate")
	if !ok {
		t.Fatal("the open menu shows no Duplicate row")
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if picked != -1 {
		t.Errorf("a disabled row reported index %d", picked)
	}
	if !tt.HasText("Duplicate") {
		t.Error("the menu closed on a disabled row")
	}
}

// An empty items list draws an empty panel: the menu opens and closes without
// any row to build.
func TestContextMenuEmptyItems(t *testing.T) {
	tt := ui.NewTester(contextMenuView(nil, nil), 320, 240)

	if err := tt.RightClick("Row"); err != nil {
		t.Fatal(err)
	}
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleMenuItem || info.Role == ui.RoleMenuItemCheckBox {
			t.Fatalf("the empty menu has a row named %q", info.Name)
		}
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.HasText("Row") {
		t.Error("Escape closed the page with the menu")
	}
}

// A target that is not built in this frame has nowhere to hold the open state;
// a zero element is a programming error, caught before the context is read.
func TestContextMenuUnbuiltTargetPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		ContextMenu(ui.Element{}, nil, nil)
	})
	if !panicked {
		t.Fatal("ContextMenu with an unbuilt target did not panic")
	}
	if !strings.Contains(msg, "ContextMenu") || !strings.Contains(msg, "target") {
		t.Fatalf("panic message = %q, want it to name ContextMenu and the target", msg)
	}
}
