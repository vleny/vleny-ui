package vlenyui

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// navItems is the body the tests below build: an always-open section of three
// rows and a foldable section, with an optional badge on the last row of the
// first. The pane supplies the selected signal and the folded flag to each row.
func navItems(fold *ui.Signal[bool], badge string) func(*NavPaneParts) {
	return func(nav *NavPaneParts) {
		nav.Section("Mailboxes", nil, func() {
			nav.Item("inbox", "Inbox", NavItemProps{})
			nav.Item("sent", "Sent", NavItemProps{})
			nav.Item("drafts", "Drafts", NavItemProps{Badge: badge})
		})
		nav.Section("Folders", fold, func() {
			nav.Item("archive", "Archive", NavItemProps{})
		})
	}
}

// navPaneView shows a pane for the tests below and counts the frames in which
// it reports a new choice. A nil body draws an empty pane.
func navPaneView(selected *ui.Signal[string], p NavPaneProps, body func(*NavPaneParts), changes *int) *ui.Tester {
	return ui.NewTester(func() {
		if changes != nil {
			ui.Watch(selected.Get, func(v, prev string) {
				if prev != "" && v != prev {
					*changes = *changes + 1
				}
			})
		}
		nav := NavPane(selected, p)
		nav.Root.Children(func() {
			if body != nil {
				body(nav)
			}
		})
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
	selected := ui.NewSignal("inbox")
	changes := 0
	tt := navPaneView(selected, NavPaneProps{Label: "Mailboxes"}, navItems(nil, ""), &changes)

	if err := tt.Click("Sent"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != "sent" {
		t.Errorf("clicking Sent left selected at %q, want sent", selected.Get())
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
	fold := ui.NewSignal(false)
	selected := ui.NewSignal("inbox")
	tt := navPaneView(selected, NavPaneProps{Label: "Mailboxes"}, navItems(fold, ""), nil)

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
		if selected.Get() != step.id {
			t.Fatalf("%v chose %q, want %q", step.key, selected.Get(), step.id)
		}
	}
}

// BeforeSelect can refuse a click: the pane stays on its row and assistive
// technology keeps it selected, and a click it allows still moves the choice.
func TestNavPaneBeforeSelectRefusesClick(t *testing.T) {
	selected := ui.NewSignal("inbox")
	var asked []string
	tt := navPaneView(selected, NavPaneProps{
		Label: "Mailboxes",
		BeforeSelect: func(id string) bool {
			asked = append(asked, id)
			return id != "sent"
		},
	}, navItems(nil, ""), nil)

	if err := tt.Click("Sent"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != "inbox" {
		t.Errorf("a refused click left selected at %q, want inbox", selected.Get())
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
	if selected.Get() != "drafts" {
		t.Errorf("an allowed click left selected at %q, want drafts", selected.Get())
	}
}

// BeforeSelect also decides the choices the keys make.
func TestNavPaneBeforeSelectRefusesKey(t *testing.T) {
	selected := ui.NewSignal("inbox")
	refuse := true
	tt := navPaneView(selected, NavPaneProps{
		Label:        "Mailboxes",
		BeforeSelect: func(string) bool { return !refuse },
	}, navItems(nil, ""), nil)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if selected.Get() != "inbox" {
		t.Errorf("a refused key left selected at %q, want inbox", selected.Get())
	}

	refuse = false
	tt.Key(0, ui.KeyDown)
	if selected.Get() != "sent" {
		t.Errorf("an allowed key left selected at %q, want sent", selected.Get())
	}
}

// An outside write to selected moves the pane without asking BeforeSelect,
// which decides only the user's own choices: the sidebar's highlight, its
// accessible selection and the keys' starting row all follow.
func TestNavPaneFollowsExternalSelected(t *testing.T) {
	selected := ui.NewSignal("inbox")
	asked := 0
	tt := navPaneView(selected, NavPaneProps{
		Label:        "Mailboxes",
		BeforeSelect: func(string) bool { asked++; return true },
	}, navItems(nil, ""), nil)

	selected.Set("sent")
	tt.Frame()
	if asked != 0 {
		t.Errorf("an outside write asked BeforeSelect %d times, want none", asked)
	}
	if info, ok := tt.AccessByRole(ui.RoleTreeItem, "Sent"); !ok || !info.Selected {
		t.Errorf("the row written from outside = (%+v, %v), want it selected", info, ok)
	}
	if info, ok := tt.AccessByRole(ui.RoleTreeItem, "Inbox"); !ok || info.Selected {
		t.Errorf("the row left behind = (%+v, %v), want it unselected", info, ok)
	}

	// The keys start from the row the outside write chose.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if selected.Get() != "drafts" {
		t.Errorf("Down after an outside write chose %q, want drafts", selected.Get())
	}
}

// An empty pane draws nothing and still names its tree; a section with a nil
// body draws an empty group rather than panicking.
func TestNavPaneEmptyBodyAndSection(t *testing.T) {
	selected := ui.NewSignal("")
	tt := navPaneView(selected, NavPaneProps{Label: "Mailboxes"}, nil, nil)
	navTree(t, tt, "Mailboxes")
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, ""); ok {
		t.Error("the empty pane draws a row")
	}

	tt = navPaneView(selected, NavPaneProps{Label: "Mailboxes"}, func(nav *NavPaneParts) {
		nav.Section("Empty", nil, nil)
	}, nil)
	if !tt.HasText("Empty") {
		t.Error("a section with a nil body did not draw its title")
	}
}

// The pane takes the kit's sidebar width when none is given and fills the
// height its parent leaves room for.
func TestNavPaneWidthAndHeight(t *testing.T) {
	selected := ui.NewSignal("inbox")
	tt := navPaneView(selected, NavPaneProps{Label: "Mailboxes"}, navItems(nil, ""), nil)
	tree := navTree(t, tt, "Mailboxes")
	if !near(tree.Bounds.W, SidebarWidth) {
		t.Errorf("pane width = %v, want the SidebarWidth token %v", tree.Bounds.W, SidebarWidth)
	}
	if !near(tree.Bounds.H, 400) {
		t.Errorf("pane height = %v, want the tester's 400", tree.Bounds.H)
	}

	tt = navPaneView(selected, NavPaneProps{Width: 320, Label: "Mailboxes"}, navItems(nil, ""), nil)
	if tree := navTree(t, tt, "Mailboxes"); !near(tree.Bounds.W, 320) {
		t.Errorf("pane width = %v, want the given 320", tree.Bounds.W)
	}
}

// A nil selected pointer cannot report a choice, so it is a programming error
// and panics with the kit's prefix.
func TestNavPaneNilSelectedPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		ui.NewTester(func() {
			NavPane(nil, NavPaneProps{})
		}, 200, 200)
	})
	if !panicked {
		t.Fatal("a pane with a nil selected pointer did not panic")
	}
	if !strings.HasPrefix(msg, "vlenyui: ") {
		t.Fatalf("panic message = %q, want the vlenyui prefix", msg)
	}
}

// The pane marks the row its selected signal points at, and only that row,
// without waiting for a click.
func TestNavPaneMarksSelectedRow(t *testing.T) {
	selected := ui.NewSignal("inbox")
	tt := navPaneView(selected, NavPaneProps{Label: "Mailboxes"}, navItems(nil, ""), nil)
	if info, ok := tt.AccessByRole(ui.RoleTreeItem, "Inbox"); !ok || !info.Selected {
		t.Errorf("the selected row = (%+v, %v), want it marked selected", info, ok)
	}
	if info, ok := tt.AccessByRole(ui.RoleTreeItem, "Sent"); !ok || info.Selected {
		t.Errorf("a row the choice left = (%+v, %v), want it unselected", info, ok)
	}
}

// A badge is a visual hint: it does not join the row's accessible name and does
// not change the row's pitch.
func TestNavItemBadgeKeepsNameAndRowHeight(t *testing.T) {
	selected := ui.NewSignal("inbox")
	tt := navPaneView(selected, NavPaneProps{Label: "Mailboxes"}, navItems(nil, "3"), nil)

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
	selected := ui.NewSignal("inbox")
	body := func(nav *NavPaneParts) {
		nav.Item("inbox", "Inbox", NavItemProps{Icon: Icon("check")})
		nav.Item("sent", "Sent", NavItemProps{Icon: Icon("x"), Badge: "3"})
	}
	tt := navPaneView(selected, NavPaneProps{Label: "Mailboxes", Folded: true}, body, nil)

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
	// MyGo drops a tooltip's description when it repeats the accessible name,
	// so a folded row named by its label reads once, not twice; the tip still
	// shows the label on hover.
	if info.Description != "" {
		t.Errorf("folded row description = %q, want none beside the same name", info.Description)
	}
	tt.MoveTo(ui.Point{X: info.Bounds.Center().X, Y: info.Bounds.Center().Y})
	tt.Advance(time.Second)
	if _, ok := tt.Find("Inbox"); !ok {
		t.Error("hovering the folded row showed no tip")
	}
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	if !near(info.Bounds.W, SidebarRailWidth-2*NavPanePadding) {
		t.Errorf("folded row width = %v, want the rail less the pane inset", info.Bounds.W)
	}

	if err := tt.Click("Sent"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != "sent" {
		t.Errorf("clicking the rail row left selected at %q, want sent", selected.Get())
	}
}

// The fold button flips the caller's flag and takes the name of the action it
// offers: fold while open, unfold while folded.
func TestNavFoldButtonTogglesFlag(t *testing.T) {
	folded := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		NavFoldButton(folded, "Collapse", "Expand")
	}, 200, 100)

	if err := tt.Click("Collapse"); err != nil {
		t.Fatal(err)
	}
	if !folded.Get() {
		t.Fatal("the fold button did not fold the pane")
	}
	if err := tt.Click("Expand"); err != nil {
		t.Fatal(err)
	}
	if folded.Get() {
		t.Fatal("the unfold button did not unfold the pane")
	}
}

// A keyboard toggle swaps the button's icon and name, and the focus stays on
// the new button so Enter folds and unfolds without a trip through Tab.
func TestNavFoldButtonKeepsFocus(t *testing.T) {
	folded := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		NavFoldButton(folded, "Collapse", "Expand")
	}, 200, 100)
	if err := tt.Focus("Collapse"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if !folded.Get() {
		t.Fatal("Enter did not fold the pane")
	}
	if !tt.Focused("Expand") {
		t.Error("the folded button lost the focus")
	}
	tt.Key(0, ui.KeyEnter)
	if folded.Get() {
		t.Fatal("Enter did not unfold the pane")
	}
	if !tt.Focused("Collapse") {
		t.Error("the unfolded button lost the focus")
	}
}

// A nil folded pointer cannot be toggled, so it is a programming error.
func TestNavFoldButtonNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a nil folded pointer did not panic")
		}
	}()
	tt := ui.NewTester(func() {
		NavFoldButton(nil, "Collapse", "Expand")
	}, 200, 100)
	tt.Frame()
}

// A narrow window folds on its own and a wide one does not.
func TestNavAutoFolded(t *testing.T) {
	var auto bool
	tt := ui.NewTester(func() {
		ui.Dynamic(func() { auto = NavAutoFolded() })
	}, 360, 400)
	tt.Frame()
	if !auto {
		t.Errorf("a 360 window did not auto-fold under the %v token", NavFoldWidth)
	}
	tt.Resize(NavFoldWidth+100, 400)
	tt.Frame()
	if auto {
		t.Errorf("a window past the %v token folded on its own", NavFoldWidth)
	}
}

// A pane whose rows live in a dynamic part is rebuilt whenever that part
// changes. The row list drops the rows the previous build left behind, so it
// stays bounded instead of growing for the life of the window.
func TestNavPaneRowListPrunesDeadRows(t *testing.T) {
	selected := ui.NewSignal("row0")
	query := ui.NewSignal("")
	var nav *NavPaneParts
	tr := ui.NewTester(func() {
		n := NavPane(selected, NavPaneProps{Label: "Mailboxes"})
		nav = n
		n.Root.Children(func() {
			ui.Dynamic(func() {
				query.Get()
				for i := 0; i < 5; i++ {
					id := fmt.Sprintf("row%d", i)
					n.Item(id, id, NavItemProps{})
				}
			})
		})
	}, 300, 400)
	const rowsPerBuild = 5
	for i := 0; i < 32; i++ {
		query.Set(fmt.Sprintf("q%d", i))
		tr.Frame()
	}
	// The previous and current generations can be live while a dynamic part
	// is replaced, so two builds is the bound; without compaction the list
	// would hold all 32 builds' rows.
	if got := len(nav.rows.list); got > navRowCompactThreshold+rowsPerBuild {
		t.Errorf("row list holds %d entries after 32 rebuilds, want at most %d", got, navRowCompactThreshold+rowsPerBuild)
	}
	if row, ok := nav.rows.find("row3"); !ok || !row.Valid() {
		t.Error("the newest row is missing after compaction")
	}
}

// A keyboard focus on a nav row paints the kit's focus visual: the row and
// the band around it change when Tab reaches the pane.
func TestNavRowFocusPaintsACue(t *testing.T) {
	selected := ui.NewSignal("")
	tr := ui.NewTester(func() {
		nav := NavPane(selected, NavPaneProps{Label: "Nav"})
		nav.Item("a", "Alpha", NavItemProps{})
	}, 300, 300)
	tr.Frame()
	rest := tr.Image()
	tr.Key(0, ui.KeyTab)
	tr.Frame()
	focused := tr.Image()
	if bytes.Equal(rest.Pix, focused.Pix) {
		t.Error("keyboard focus on a nav row painted no cue")
	}
}

// A row fills under the pointer and takes a quieter fill while pressed, as
// WinUI 3's navigation items do.
func TestNavRowFillsOnHoverAndPress(t *testing.T) {
	selected := ui.NewSignal("")
	tt := ui.NewTester(func() {
		nav := NavPane(selected, NavPaneProps{Label: "Nav"})
		nav.Root.Children(func() {
			nav.Item("a", "Alpha", NavItemProps{})
		})
	}, 300, 300)
	row, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("no row")
	}
	tt.Frame()
	rest := tt.Image()
	tt.MoveTo(row.Center())
	hovered := tt.Image()
	if bytes.Equal(rest.Pix, hovered.Pix) {
		t.Error("the pointer over a row painted no fill")
	}
	tt.PressButton(row.Center(), 0, 1)
	pressed := tt.Image()
	if bytes.Equal(hovered.Pix, pressed.Pix) {
		t.Error("a pressed row painted no fill of its own")
	}
	tt.ReleaseButton(row.Center(), 0)
}

// A foldable section's heading is a row of the pane: it takes the pointer's
// hover and press fills, folds the group on a click anywhere on it, and reports
// itself to assistive technology as a tree item that expands.
func TestNavSectionHeadIsARow(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		nav := NavPane(ui.NewSignal(""), NavPaneProps{Label: "Nav"})
		nav.Root.Children(func() {
			nav.Section("Folders", open, func() {
				nav.Item("archive", "Archive", NavItemProps{})
			})
			nav.Section("Layout", nil, func() {
				nav.Item("grid", "Grid", NavItemProps{})
			})
		})
	}, 300, 300)
	head, ok := tt.AccessByRole(ui.RoleTreeItem, "Folders")
	if !ok {
		t.Fatal("no heading named Folders")
	}
	if head.Expanded {
		t.Error("a closed group's heading is reported expanded")
	}
	row, ok := tt.Find("Folders")
	if !ok {
		t.Fatal("no heading labeled Folders")
	}
	if !near(head.Bounds.H, InlineHeight) {
		t.Errorf("the heading is %v high, want the InlineHeight row %v", head.Bounds.H, InlineHeight)
	}

	tt.Frame()
	rest := tt.Image()
	tt.MoveTo(row.Center())
	hovered := tt.Image()
	if bytes.Equal(rest.Pix, hovered.Pix) {
		t.Error("the pointer over the heading drew no fill")
	}
	tt.PressButton(row.Center(), 0, 1)
	pressed := tt.Image()
	if bytes.Equal(hovered.Pix, pressed.Pix) {
		t.Error("a pressed heading drew the hover's fill alone")
	}
	tt.ReleaseButton(row.Center(), 0)
	if !open.Get() {
		t.Error("a click on the heading did not fold the group open")
	}
	if !tt.HasText("Archive") {
		t.Error("the group's row did not show as the heading opened it")
	}
	if info, _ := tt.AccessByRole(ui.RoleTreeItem, "Folders"); !info.Expanded {
		t.Error("the open group's heading is not reported expanded")
	}
}

// The heading's top edge lines up with the pane's other rows, and its title
// starts where the rows under it start once they are indented.
func TestNavSectionHeadAlignsWithRows(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		nav := NavPane(ui.NewSignal(""), NavPaneProps{Label: "Nav"})
		nav.Root.Children(func() {
			nav.Item("top", "Top", NavItemProps{})
			nav.Section("Folders", open, func() {
				nav.Item("archive", "Archive", NavItemProps{})
			})
		})
	}, 300, 300)
	top, _ := tt.AccessByRole(ui.RoleTreeItem, "Top")
	head, _ := tt.AccessByRole(ui.RoleTreeItem, "Folders")
	row, _ := tt.AccessByRole(ui.RoleTreeItem, "Archive")
	if !near(head.Bounds.H, top.Bounds.H) {
		t.Errorf("the heading is %v high, the rows %v", head.Bounds.H, top.Bounds.H)
	}
	if !near(head.Bounds.X, top.Bounds.X) {
		t.Errorf("the heading starts at %v, the rows at %v", head.Bounds.X, top.Bounds.X)
	}
	if !near(row.Bounds.X, head.Bounds.X+navSectionIndent) {
		t.Errorf("a section row starts at %v, want the heading's %v plus the %v indent",
			row.Bounds.X, head.Bounds.X, navSectionIndent)
	}
}

// Rows under a foldable section still report the level a section adds, though
// the kit's own heading replaces MyGo's.
func TestNavSectionRowsReportTheirLevel(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		nav := NavPane(ui.NewSignal(""), NavPaneProps{Label: "Nav"})
		nav.Root.Children(func() {
			nav.Item("top", "Top", NavItemProps{})
			nav.Section("Folders", open, func() {
				nav.Item("archive", "Archive", NavItemProps{})
			})
		})
	}, 300, 300)
	top, _ := tt.AccessByRole(ui.RoleTreeItem, "Top")
	archive, _ := tt.AccessByRole(ui.RoleTreeItem, "Archive")
	head, _ := tt.AccessByRole(ui.RoleTreeItem, "Folders")
	if archive.Level <= top.Level {
		t.Errorf("a section row is at level %d, a pane row at %d; want it deeper",
			archive.Level, top.Level)
	}
	if head.Level != top.Level {
		t.Errorf("the heading is at level %d, the pane's rows at %d; want them even",
			head.Level, top.Level)
	}
}
