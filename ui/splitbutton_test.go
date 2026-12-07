package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The leading segment runs its action, and the arrow opens the menu.
func TestSplitButtonActionAndMenu(t *testing.T) {
	clicked, picked := 0, -1
	tr := ui.NewTester(func() {
		SplitButton("Save", SplitButtonProps{
			Items: []MenuItemProps{
				{Label: "Save as"},
				{Label: "Export"},
			},
			OnClick: func() { clicked++ },
			OnPick:  func(i int) { picked = i },
		})
	}, 480, 300)
	if err := tr.Click("Save"); err != nil {
		t.Fatalf("click Save: %v", err)
	}
	if clicked != 1 {
		t.Fatalf("the leading segment ran %d times, want 1", clicked)
	}
	if err := tr.Click("More options"); err != nil {
		t.Fatalf("click arrow: %v", err)
	}
	tr.Frame()
	if err := tr.Click("Export"); err != nil {
		t.Fatalf("click Export: %v", err)
	}
	if picked != 1 {
		t.Fatalf("picked %d, want 1", picked)
	}
}

// A separator keeps its place, so the row after it reports its own index.
func TestSplitButtonSeparatorKeepsIndex(t *testing.T) {
	picked := -1
	tr := ui.NewTester(func() {
		SplitButton("Run", SplitButtonProps{
			Items: []MenuItemProps{
				{Label: "Run"},
				{Separator: true},
				{Label: "Run with"},
			},
			OnPick: func(i int) { picked = i },
		})
	}, 480, 300)
	if err := tr.Click("More options"); err != nil {
		t.Fatalf("click arrow: %v", err)
	}
	tr.Frame()
	if err := tr.Click("Run with"); err != nil {
		t.Fatalf("click Run with: %v", err)
	}
	if picked != 2 {
		t.Fatalf("picked %d, want 2", picked)
	}
}

// A row's own Action wins over the menu's onPick.
func TestSplitButtonActionWinsOverOnPick(t *testing.T) {
	ran, picked := false, -1
	tr := ui.NewTester(func() {
		SplitButton("Send", SplitButtonProps{
			Items: []MenuItemProps{
				{Label: "Later", Action: func() { ran = true }},
			},
			OnPick: func(i int) { picked = i },
		})
	}, 480, 300)
	if err := tr.Click("More options"); err != nil {
		t.Fatalf("click arrow: %v", err)
	}
	tr.Frame()
	if err := tr.Click("Later"); err != nil {
		t.Fatalf("click Later: %v", err)
	}
	if !ran || picked != -1 {
		t.Fatalf("ran=%v picked=%d, want the row's Action only", ran, picked)
	}
}

// Both variants stand on the kit's height ladder, so a split button lines up
// with the buttons beside it, primary included.
func TestSplitButtonMatchesButtonHeight(t *testing.T) {
	var plain, primary, split, splitPrimary ui.Element
	tr := ui.NewTester(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			plain = Button("Plain", ButtonProps{})
			primary = Button("Primary", ButtonProps{Variant: Primary})
			split = SplitButton("Split", SplitButtonProps{})
			splitPrimary = SplitButton("Split primary", SplitButtonProps{Primary: true})
		})
	}, 480, 300)
	tr.Frame()
	tr.Frame()
	// A frame's bounds are the last frame's, so read them after the frames.
	for _, tc := range []struct {
		name string
		box  ui.Rect
	}{
		{"plain button", plain.Bounds()},
		{"primary button", primary.Bounds()},
		{"split button", split.Bounds()},
		{"primary split button", splitPrimary.Bounds()},
	} {
		if !near(tc.box.H, buttonHeightMiddle) {
			t.Errorf("%s is %v high, want the buttonHeightMiddle token %v", tc.name, tc.box.H, buttonHeightMiddle)
		}
	}
}

// The arrow's menu takes the kit's floating surface: a row sits as far from
// the panel's edge as it does in the kit's own Menu, where the panel is
// MyGo's panel with the kit's surface on it.
func TestSplitButtonMenuTakesTheKitPanel(t *testing.T) {
	items := []MenuItemProps{{Label: "Save as"}, {Label: "Export"}}
	open := ui.NewSignal(false)
	inset := func(tt *ui.Tester) float32 {
		t.Helper()
		menu, ok := tt.AccessByRole(ui.RoleMenu, "")
		if !ok {
			t.Fatal("the menu is not open")
		}
		row, ok := tt.AccessByRole(ui.RoleMenuItem, "Save as")
		if !ok {
			t.Fatalf("the menu has no Save as row; it has %q", tt.Texts())
		}
		return row.Bounds.X - menu.Bounds.X
	}

	own := ui.NewTester(menuButtonView(open, items, nil), 480, 300)
	if err := own.Click("Actions"); err != nil {
		t.Fatalf("click the kit menu's trigger: %v", err)
	}
	// The panel enters by growing from its trigger; measure where it lands.
	own.Advance(2 * MotionNormal)
	want := inset(own)

	tr := ui.NewTester(func() {
		SplitButton("Save", SplitButtonProps{Items: items})
	}, 480, 300)
	if err := tr.Click("More options"); err != nil {
		t.Fatalf("click arrow: %v", err)
	}
	tr.Advance(2 * MotionNormal)
	if got := inset(tr); got != want {
		t.Errorf("row inset from the panel's edge = %v, want %v as in the kit's own menu", got, want)
	}
}

// A radio row reaches the arrow's menu as a radio item, and the choice
// reports its index.
func TestSplitButtonRadioRows(t *testing.T) {
	picked := -1
	tr := ui.NewTester(func() {
		SplitButton("Sort", SplitButtonProps{
			Items: []MenuItemProps{
				{Label: "Name", Radio: true, Checked: true},
				{Label: "Date", Radio: true},
			},
			OnPick: func(i int) { picked = i },
		})
	}, 480, 300)
	if err := tr.Click("More options"); err != nil {
		t.Fatalf("click arrow: %v", err)
	}
	tr.Frame()

	name, ok := tr.AccessByRole(ui.RoleMenuItemRadio, "Name")
	if !ok || !name.Checked {
		t.Errorf("the chosen row = (%+v, %v), want a chosen radio item", name, ok)
	}
	if err := tr.Click("Date"); err != nil {
		t.Fatalf("click Date: %v", err)
	}
	if picked != 1 {
		t.Errorf("picked %d, want 1 (Date)", picked)
	}
}

// The arrow takes the caller's name when one is given.
func TestSplitButtonNamesArrow(t *testing.T) {
	tr := ui.NewTester(func() {
		SplitButton("Save", SplitButtonProps{
			MoreLabel: "More save actions",
			Items:     []MenuItemProps{{Label: "Save as"}},
		})
	}, 480, 300)
	if _, ok := tr.AccessNamed("More save actions"); !ok {
		t.Fatal("the arrow did not take MoreLabel")
	}
}

// A row's glyph reaches MyGo's drawn menu as an icon, made once per SVG, so a
// split button's menu shows the same icon the kit's own Menu would. The rows
// stay choosable with it.
func TestSplitButtonMenuCarriesIcons(t *testing.T) {
	if ic := menuIcon(nil); ic != nil {
		t.Fatal("a nil glyph made a menu icon")
	}
	first := menuIcon(Icon("copy"))
	if first == nil {
		t.Fatal("the copy glyph did not become a menu icon")
	}
	if again := menuIcon(Icon("copy")); again != first {
		t.Fatal("the same glyph made a second menu icon")
	}

	picked := -1
	tr := ui.NewTester(func() {
		SplitButton("Copy", SplitButtonProps{
			Items: []MenuItemProps{
				{Label: "Copy", Icon: Icon("copy")},
				{Label: "Save", Icon: Icon("save")},
			},
			OnPick: func(i int) { picked = i },
		})
	}, 480, 300)
	if err := tr.Click("More options"); err != nil {
		t.Fatalf("click arrow: %v", err)
	}
	tr.Frame()
	if err := tr.Click("Save"); err != nil {
		t.Fatalf("click Save: %v", err)
	}
	if picked != 1 {
		t.Fatalf("picked %d, want 1 (Save)", picked)
	}
}
