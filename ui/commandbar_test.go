package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// commandBarView shows one command bar for the tests below.
func commandBarView(p CommandBarProps) *ui.Tester {
	return ui.NewTester(func() {
		CommandBar(p)
	}, 480, 200)
}

// The band keeps the toolbar's height and role, and a right-label command runs
// its action when clicked.
func TestCommandBarRightLabels(t *testing.T) {
	clicked := ""
	tt := commandBarView(CommandBarProps{
		Label: "Actions",
		Primary: []CommandBarItem{
			{Label: "Save", Icon: Icon("save"), Action: func() { clicked = "Save" }},
			{Label: "Delete", Icon: Icon("trash-2"), Danger: true},
		},
	})

	bar, ok := tt.AccessByRole(ui.RoleToolbar, "Actions")
	if !ok {
		t.Fatal("the named command bar has no toolbar role")
	}
	if bar.Bounds.H != toolbarHeight {
		t.Errorf("command bar height = %v, want the toolbarHeight token %v", bar.Bounds.H, toolbarHeight)
	}
	save, ok := tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		t.Fatal("the command bar has no button named Save")
	}
	if save.Bounds.H != InlineHeight {
		t.Errorf("a right-label command is %v high, want the inline height %v", save.Bounds.H, InlineHeight)
	}
	if !tt.HasText("Save") || !tt.HasText("Delete") {
		t.Errorf("the bar shows %q, want both labels", tt.Texts())
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if clicked != "Save" {
		t.Errorf("clicking Save reported %q, want Save", clicked)
	}
}

// A toggle command flips its bound value, reports a change, and keeps the
// toggle button role.
func TestCommandBarToggle(t *testing.T) {
	on := ui.NewSignal(false)
	changes := 0
	tt := commandBarView(CommandBarProps{
		Label: "Actions",
		Primary: []CommandBarItem{
			{Label: "Pin", Icon: Icon("bookmark"), On: on, Action: func() { changes++ }},
		},
	})

	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Pin"); !ok {
		t.Fatal("the bar has no toggle button named Pin")
	}
	if err := tt.Click("Pin"); err != nil {
		t.Fatal(err)
	}
	if !on.Get() {
		t.Error("clicking Pin did not turn its bound value on")
	}
	if changes != 1 {
		t.Errorf("Pin reported %d changes, want 1", changes)
	}
}

// The band is one stop of Tab, and the arrows move along its commands; Space
// presses a toggle, as in a toolbar.
func TestCommandBarKeysMoveAndToggle(t *testing.T) {
	on := ui.NewSignal(false)
	tt := commandBarView(CommandBarProps{
		Label: "Actions",
		Primary: []CommandBarItem{
			{Label: "Save", Icon: Icon("save")},
			{Label: "Pin", Icon: Icon("bookmark"), On: on},
		},
	})

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Save") {
		t.Fatal("Tab did not enter the command bar at its first command")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Pin") {
		t.Error("Right did not move to the next command")
	}
	tt.Key(0, ui.KeySpace)
	if !on.Get() {
		t.Error("Space did not press the toggle command")
	}
}

// A menu command opens its rows, and a row with its own Action reports the
// choice.
func TestCommandBarMenuCommand(t *testing.T) {
	picked := ""
	tt := commandBarView(CommandBarProps{
		Label: "Actions",
		Primary: []CommandBarItem{
			{Label: "Layout", Icon: Icon("layout-grid"), Menu: []MenuItemProps{
				{Label: "Grid", Action: func() { picked = "Grid" }},
				{Label: "List", Action: func() { picked = "List" }},
			}},
		},
	})

	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "Layout"); !ok {
		t.Fatal("the bar has no menu button named Layout")
	}
	if err := tt.Click("Layout"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Grid") || !tt.HasText("List") {
		t.Fatalf("the layout menu shows %q, want both rows", tt.Texts())
	}
	if err := tt.Click("List"); err != nil {
		t.Fatal(err)
	}
	if picked != "List" {
		t.Errorf("choosing List reported %q, want List", picked)
	}
}

// The trailing "…" is named by MoreLabel and opens the secondary rows; an icon
// on a row does not take its name away.
func TestCommandBarSecondary(t *testing.T) {
	picked := ""
	tt := commandBarView(CommandBarProps{
		Label:   "Actions",
		Primary: []CommandBarItem{{Label: "Save", Icon: Icon("save")}},
		Secondary: []MenuItemProps{
			{Label: "Settings", Icon: Icon("settings"), Action: func() { picked = "Settings" }},
			{Label: "About", Icon: Icon("info")},
		},
		MoreLabel: "More commands",
	})

	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "More commands"); !ok {
		t.Fatal("the bar has no overflow menu button named More commands")
	}
	if err := tt.Click("More commands"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if picked != "Settings" {
		t.Errorf("choosing Settings reported %q, want Settings", picked)
	}
}

// Collapsed labels keep the accessible name but draw no text.
func TestCommandBarCollapsedLabels(t *testing.T) {
	tt := commandBarView(CommandBarProps{
		Label:         "Actions",
		LabelPosition: CommandLabelCollapsed,
		Primary: []CommandBarItem{
			{Label: "Save", Icon: Icon("save")},
		},
	})

	save, ok := tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		t.Fatal("a collapsed command lost its accessible name")
	}
	if save.Bounds.W != InlineHeight || save.Bounds.H != InlineHeight {
		t.Errorf("a collapsed command is %vx%v, want the %v icon box",
			save.Bounds.W, save.Bounds.H, InlineHeight)
	}
}

// A command without an icon has nothing to show when collapsed, so it keeps
// its label.
func TestCommandBarTextCommandKeepsLabel(t *testing.T) {
	tt := commandBarView(CommandBarProps{
		Label:         "Actions",
		LabelPosition: CommandLabelCollapsed,
		Primary:       []CommandBarItem{{Label: "More"}},
	})

	more, ok := tt.AccessByRole(ui.RoleButton, "More")
	if !ok {
		t.Fatal("the text-only command has no accessible name")
	}
	if more.Bounds.W <= InlineHeight {
		t.Errorf("a text-only command is %v wide, want room for its label", more.Bounds.W)
	}
}

// A bottom label grows the command to 36 high and keeps the band at 44.
func TestCommandBarBottomLabels(t *testing.T) {
	tt := commandBarView(CommandBarProps{
		Label:         "Actions",
		LabelPosition: CommandLabelBottom,
		Primary: []CommandBarItem{
			{Label: "Save", Icon: Icon("save")},
		},
	})

	save, ok := tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		t.Fatal("the command bar has no button named Save")
	}
	if save.Bounds.H != commandBottomHeight {
		t.Errorf("a bottom-label command is %v high, want %v", save.Bounds.H, commandBottomHeight)
	}
	if !tt.HasText("Save") {
		t.Error("the bottom label is not drawn")
	}
	bar, ok := tt.AccessByRole(ui.RoleToolbar, "Actions")
	if !ok {
		t.Fatal("the command bar has no toolbar role")
	}
	if bar.Bounds.H != toolbarHeight {
		t.Errorf("command bar height = %v, want %v", bar.Bounds.H, toolbarHeight)
	}
}

// A disabled command takes no click and reports itself disabled.
func TestCommandBarDisabled(t *testing.T) {
	clicked := false
	tt := commandBarView(CommandBarProps{
		Label: "Actions",
		Primary: []CommandBarItem{
			{Label: "Save", Icon: Icon("save"), Disabled: true, DisabledTip: "Nothing to save",
				Action: func() { clicked = true }},
		},
	})

	info, ok := tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		t.Fatal("the command bar has no button named Save")
	}
	if !info.Disabled {
		t.Error("the disabled command is not exposed as disabled")
	}
	// A click that lands nowhere is expected; the action must not run.
	_ = tt.Click("Save")
	if clicked {
		t.Error("a disabled command ran its action")
	}
}

// On a narrow bar MyGo moves the commands, including "…", into its own
// overflow. The secondary rows stay reachable through the "…" row.
func TestCommandBarNarrowKeepsSecondaryReachable(t *testing.T) {
	picked := ""
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(220)).Children(func() {
			CommandBar(CommandBarProps{
				Label: "Actions",
				Primary: []CommandBarItem{
					{Label: "Alpha", Icon: Icon("check")},
					{Label: "Bravo", Icon: Icon("x")},
					{Label: "Charlie", Icon: Icon("plus")},
					{Label: "Delta", Icon: Icon("minus")},
				},
				Secondary: []MenuItemProps{
					{Label: "Settings", Action: func() { picked = "Settings" }},
				},
				MoreLabel: "More commands",
			})
		})
	}, 400, 200)

	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "More"); !ok {
		t.Fatal("the narrow bar has no overflow button")
	}
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	// The overflow menu is the system's; the "…" button is an item in it.
	// Choosing that item opens the secondary rows below the overflow button,
	// and choosing one runs its action and closes it.
	if err := tt.ChooseMenuItem("More commands"); err != nil {
		t.Fatalf("opening the secondary menu from the overflow: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("choosing Settings: %v", err)
	}
	if picked != "Settings" {
		t.Errorf("choosing Settings reported %q, want Settings", picked)
	}
}

// The "…" trigger holds the icon button's active fill while its menu is open,
// and keeps the ordinary pointer-state fills for the binding to switch with.
func TestCommandBarMoreActiveFill(t *testing.T) {
	if got := actionIconFill(ActionIconBorderless, false, buttonRest); got != s.Transparent {
		t.Errorf("a closed trigger fills %v, want transparent", got)
	}
	if got := actionIconFill(ActionIconBorderless, true, buttonRest); got != theme.Fill {
		t.Errorf("an open trigger fills %v, want the hover step", got)
	}
	if got := actionIconFill(ActionIconBorderless, true, buttonActive); got != theme.FillStrong {
		t.Errorf("a pressed open trigger fills %v, want the pressed step", got)
	}
}
