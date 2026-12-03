package vlenyui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// navItems is the body the tests below build: an always-open section of three
// rows and a foldable section, with an optional badge on the last row of the
// first.
func navItems(selected *string, fold *bool, badge string) func(c *ui.Context) {
	return func(c *ui.Context) {
		NavSection(c, "Mailboxes", nil, func() {
			NavItem(c, "inbox", "Inbox", NavItemProps{Selected: selected})
			NavItem(c, "sent", "Sent", NavItemProps{Selected: selected})
			NavItem(c, "drafts", "Drafts", NavItemProps{Selected: selected, Badge: badge})
		})
		NavSection(c, "Folders", fold, func() {
			NavItem(c, "archive", "Archive", NavItemProps{Selected: selected})
		})
	}
}

// navPaneView shows a pane for the tests below and counts the frames in which
// it reports a new choice. A nil body draws an empty pane.
func navPaneView(selected *string, p NavPaneProps, body func(c *ui.Context), changes *int) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		var el ui.Element
		if body == nil {
			el = NavPane(c, selected, p, nil)
		} else {
			el = NavPane(c, selected, p, func() { body(c) })
		}
		if el.Changed() && changes != nil {
			*changes = *changes + 1
		}
	}, 360, 400)
}

// navTree returns the pane's tree as assistive technology sees it.
func navTree(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTree, name)
	if !ok {
		t.Fatalf("no tree named %s", name)
	}
	return info
}

// A click chooses a row: MyGo writes the row's ID into the pointer and reports
// the change, and assistive technology marks the row selected.
func TestNavPaneClickWritesSelection(t *testing.T) {
	selected := "inbox"
	changes := 0
	tt := navPaneView(&selected, NavPaneProps{Label: "Mailboxes"}, navItems(&selected, nil, ""), &changes)

	if err := tt.Click("Sent"); err != nil {
		t.Fatal(err)
	}
	if selected != "sent" {
		t.Errorf("clicking Sent left selected at %q, want sent", selected)
	}
	if changes != 1 {
		t.Errorf("the pane reported %d changes for one click, want 1", changes)
	}
	if info, ok := tt.AccessByRole(ui.RoleTreeItem, "Sent"); !ok || !info.Selected {
		t.Errorf("the clicked row = (%+v, %v), want it selected", info, ok)
	}
	if info, ok := tt.AccessByRole(ui.RoleTreeItem, "Inbox"); !ok || info.Selected {
		t.Errorf("the row left behind = (%+v, %v), want it unselected", info, ok)
	}
}

// The pane is one stop of Tab; Down and Up then move the choice, and the ends
// hold.
func TestNavPaneKeysMoveSelection(t *testing.T) {
	fold := false
	selected := "inbox"
	tt := navPaneView(&selected, NavPaneProps{Label: "Mailboxes"}, navItems(&selected, &fold, ""), nil)

	tt.Key(0, ui.KeyTab)
	steps := []struct {
		key ui.Key
		id  string
	}{
		{ui.KeyDown, "sent"},
		{ui.KeyDown, "drafts"},
		{ui.KeyDown, "drafts"}, // the last row holds
		{ui.KeyUp, "sent"},
		{ui.KeyUp, "inbox"},
		{ui.KeyUp, "inbox"}, // the first row holds
		{ui.KeyEnd, "drafts"},
		{ui.KeyHome, "inbox"},
	}
	for _, step := range steps {
		tt.Key(0, step.key)
		if selected != step.id {
			t.Fatalf("%v chose %q, want %q", step.key, selected, step.id)
		}
	}
}

// BeforeSelect can refuse a click: the pane stays on its row and assistive
// technology keeps it selected, and a click it allows still moves the choice.
func TestNavPaneBeforeSelectRefusesClick(t *testing.T) {
	selected := "inbox"
	var asked []string
	tt := navPaneView(&selected, NavPaneProps{
		Label: "Mailboxes",
		BeforeSelect: func(id string) bool {
			asked = append(asked, id)
			return id != "sent"
		},
	}, navItems(&selected, nil, ""), nil)

	if err := tt.Click("Sent"); err != nil {
		t.Fatal(err)
	}
	if selected != "inbox" {
		t.Errorf("a refused click left selected at %q, want inbox", selected)
	}
	if len(asked) != 1 || asked[0] != "sent" {
		t.Errorf("BeforeSelect was asked %v, want [sent]", asked)
	}
	if info, ok := tt.AccessByRole(ui.RoleTreeItem, "Inbox"); !ok || !info.Selected {
		t.Errorf("the row kept = (%+v, %v), want it still selected", info, ok)
	}
	if info, ok := tt.AccessByRole(ui.RoleTreeItem, "Sent"); !ok || info.Selected {
		t.Errorf("the refused row = (%+v, %v), want it unselected", info, ok)
	}

	if err := tt.Click("Drafts"); err != nil {
		t.Fatal(err)
	}
	if selected != "drafts" {
		t.Errorf("an allowed click left selected at %q, want drafts", selected)
	}
}

// BeforeSelect also decides the choices the keys make.
func TestNavPaneBeforeSelectRefusesKey(t *testing.T) {
	selected := "inbox"
	refuse := true
	tt := navPaneView(&selected, NavPaneProps{
		Label:        "Mailboxes",
		BeforeSelect: func(string) bool { return !refuse },
	}, navItems(&selected, nil, ""), nil)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if selected != "inbox" {
		t.Errorf("a refused key left selected at %q, want inbox", selected)
	}

	refuse = false
	tt.Key(0, ui.KeyDown)
	if selected != "sent" {
		t.Errorf("an allowed key left selected at %q, want sent", selected)
	}
}

// An empty pane draws nothing and still names its tree; a section with a nil
// body draws an empty group rather than panicking.
func TestNavPaneEmptyBodyAndSection(t *testing.T) {
	selected := ""
	tt := navPaneView(&selected, NavPaneProps{Label: "Mailboxes"}, nil, nil)
	navTree(t, tt, "Mailboxes")
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, ""); ok {
		t.Error("the empty pane draws a row")
	}

	tt = navPaneView(&selected, NavPaneProps{Label: "Mailboxes"}, func(c *ui.Context) {
		NavSection(c, "Empty", nil, nil)
	}, nil)
	if !tt.HasText("Empty") {
		t.Error("a section with a nil body did not draw its title")
	}
}

// The pane takes the kit's sidebar width when none is given and fills the
// height its parent leaves room for.
func TestNavPaneWidthAndHeight(t *testing.T) {
	selected := "inbox"
	tt := navPaneView(&selected, NavPaneProps{Label: "Mailboxes"}, navItems(&selected, nil, ""), nil)
	tree := navTree(t, tt, "Mailboxes")
	if !near(tree.Bounds.W, SidebarWidth) {
		t.Errorf("pane width = %v, want the SidebarWidth token %v", tree.Bounds.W, SidebarWidth)
	}
	if !near(tree.Bounds.H, 400) {
		t.Errorf("pane height = %v, want the tester's 400", tree.Bounds.H)
	}

	tt = navPaneView(&selected, NavPaneProps{Width: 320, Label: "Mailboxes"}, navItems(&selected, nil, ""), nil)
	if tree := navTree(t, tt, "Mailboxes"); !near(tree.Bounds.W, 320) {
		t.Errorf("pane width = %v, want the given 320", tree.Bounds.W)
	}
}

// A nil selected pointer cannot report a choice, so it is a programming error
// and panics with the kit's prefix.
func TestNavPaneNilSelectedPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		ui.NewTester(func(c *ui.Context) {
			NavPane(c, nil, NavPaneProps{}, nil)
		}, 200, 200)
	})
	if !panicked {
		t.Fatal("a pane with a nil selected pointer did not panic")
	}
	if !strings.HasPrefix(msg, "vlenyui: ") {
		t.Fatalf("panic message = %q, want the vlenyui prefix", msg)
	}
}

// A row draws the indicator only when its pane's selected pointer reaches it:
// a nil pointer marks nothing, and another row's ID is not a match.
func TestNavItemChosen(t *testing.T) {
	inbox := "inbox"
	if navItemChosen(nil, "inbox") {
		t.Error("a nil selected pointer chose a row")
	}
	if !navItemChosen(&inbox, "inbox") {
		t.Error("the selected row is not chosen")
	}
	if navItemChosen(&inbox, "sent") {
		t.Error("a row that is not selected is chosen")
	}
}

// A badge is a visual hint: it does not join the row's accessible name and does
// not change the row's pitch.
func TestNavItemBadgeKeepsNameAndRowHeight(t *testing.T) {
	selected := "inbox"
	tt := navPaneView(&selected, NavPaneProps{Label: "Mailboxes"}, navItems(&selected, nil, "3"), nil)

	badged, ok := tt.AccessByRole(ui.RoleTreeItem, "Drafts")
	if !ok {
		t.Fatal("the badged row is not named by its label alone")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Drafts 3"); ok {
		t.Error("the badge text joins the row's name")
	}
	if !tt.HasText("3") {
		t.Error("the badge is not drawn")
	}
	plain, ok := tt.AccessByRole(ui.RoleTreeItem, "Sent")
	if !ok {
		t.Fatal("no plain row")
	}
	if !near(badged.Bounds.H, InlineHeight) {
		t.Errorf("badged row is %v high, want the InlineHeight token %v",
			badged.Bounds.H, InlineHeight)
	}
	if !near(badged.Bounds.H, plain.Bounds.H) {
		t.Errorf("badged row %v high, plain row %v; a badge must not change the row's pitch",
			badged.Bounds.H, plain.Bounds.H)
	}
}

// A folded pane is a rail: the kit's rail width, one centered icon row per
// item, no label text, and the label as the row's name, tip and title.
func TestNavFoldedRail(t *testing.T) {
	selected := "inbox"
	body := func(c *ui.Context) {
		NavItem(c, "inbox", "Inbox", NavItemProps{
			Icon: Icon("check"), Selected: &selected, Folded: true,
		})
		NavItem(c, "sent", "Sent", NavItemProps{
			Icon: Icon("x"), Selected: &selected, Folded: true, Badge: "3",
		})
	}
	tt := navPaneView(&selected, NavPaneProps{Label: "Mailboxes", Folded: true}, body, nil)

	tree := navTree(t, tt, "Mailboxes")
	if !near(tree.Bounds.W, SidebarRailWidth) {
		t.Errorf("folded pane width = %v, want the rail token %v", tree.Bounds.W, SidebarRailWidth)
	}
	if tt.HasText("3") {
		t.Error("the folded pane drew a badge")
	}
	info, ok := tt.AccessByRole(ui.RoleTreeItem, "Inbox")
	if !ok {
		t.Fatal("the folded row is not named by its label")
	}
	if info.Description != "Inbox" {
		t.Errorf("folded row description = %q, want the label as its tip", info.Description)
	}
	if !near(info.Bounds.W, SidebarRailWidth-2*NavPanePadding) {
		t.Errorf("folded row width = %v, want the rail less the pane inset", info.Bounds.W)
	}

	if err := tt.Click("Sent"); err != nil {
		t.Fatal(err)
	}
	if selected != "sent" {
		t.Errorf("clicking the rail row left selected at %q, want sent", selected)
	}
}

// The fold button flips the caller's flag and takes the name of the action it
// offers: fold while open, unfold while folded.
func TestNavFoldButtonTogglesFlag(t *testing.T) {
	folded := false
	tt := ui.NewTester(func(c *ui.Context) {
		NavFoldButton(c, &folded, "Collapse", "Expand")
	}, 200, 100)

	if err := tt.Click("Collapse"); err != nil {
		t.Fatal(err)
	}
	if !folded {
		t.Fatal("the fold button did not fold the pane")
	}
	if err := tt.Click("Expand"); err != nil {
		t.Fatal(err)
	}
	if folded {
		t.Fatal("the unfold button did not unfold the pane")
	}
}

// A nil folded pointer cannot be toggled, so it is a programming error.
func TestNavFoldButtonNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a nil folded pointer did not panic")
		}
	}()
	tt := ui.NewTester(func(c *ui.Context) {
		NavFoldButton(c, nil, "Collapse", "Expand")
	}, 200, 100)
	tt.Frame()
}

// A narrow window folds on its own and a wide one does not.
func TestNavAutoFolded(t *testing.T) {
	var auto bool
	tt := ui.NewTester(func(c *ui.Context) {
		auto = NavAutoFolded(c)
	}, 360, 400)
	tt.Frame()
	if !auto {
		t.Errorf("a 360 window did not auto-fold under the %v token", NavFoldWidth)
	}
	tt.SetSize(int(NavFoldWidth)+100, 400)
	tt.Frame()
	if auto {
		t.Errorf("a window past the %v token folded on its own", NavFoldWidth)
	}
}
