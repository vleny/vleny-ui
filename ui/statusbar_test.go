package vlenyui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The two groups sit at the edges of the band, and an entry keeps the 24-high
// target inside the 28-high band.
func TestStatusBarPlacesGroupsAtTheEdges(t *testing.T) {
	tr := ui.NewTester(func() {
		StatusBar(StatusBarProps{Label: "Status"}, func() {
			StatusLeading(func() {
				StatusItem("Ready", StatusItemProps{OnClick: func() {}})
			})
			StatusTrailing(func() {
				StatusItem("Sync", StatusItemProps{OnClick: func() {}})
			})
		})
	}, 400, 100)
	tr.Frame()

	band, ok := tr.AccessByRole(ui.RoleGroup, "Status")
	if !ok {
		t.Fatal("no named status band")
	}
	if !near(band.Bounds.H, StatusBarHeight) {
		t.Errorf("band height = %v, want %v", band.Bounds.H, StatusBarHeight)
	}
	ready, ok := tr.AccessByRole(ui.RoleButton, "Ready")
	if !ok {
		t.Fatal("no leading entry")
	}
	if !near(ready.Bounds.X, statusBarPaddingX) {
		t.Errorf("leading entry starts at %v, want the band's %v inset", ready.Bounds.X, statusBarPaddingX)
	}
	if !near(ready.Bounds.H, statusBarItemHeight) {
		t.Errorf("entry height = %v, want %v", ready.Bounds.H, statusBarItemHeight)
	}
	sync, ok := tr.AccessByRole(ui.RoleButton, "Sync")
	if !ok {
		t.Fatal("no trailing entry")
	}
	if want := float32(400) - statusBarPaddingX; !near(sync.Bounds.X+sync.Bounds.W, want) {
		t.Errorf("trailing entry ends at %v, want the band's %v inset", sync.Bounds.X+sync.Bounds.W, want)
	}
}

// An entry with an action is a button: a pointer click and the keyboard both
// run it.
func TestStatusItemActsFromPointerAndKeys(t *testing.T) {
	clicks := 0
	tr := ui.NewTester(func() {
		StatusItem("Refresh", StatusItemProps{
			Icon:    Icon("refresh-cw"),
			OnClick: func() { clicks++ },
		})
	}, 200, 80)
	tr.Frame()

	if err := tr.Click("Refresh"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("clicks after a pointer press = %d, want 1", clicks)
	}
	tr.Key(0, ui.KeyEnter)
	tr.Key(0, ui.KeySpace)
	if clicks != 3 {
		t.Errorf("clicks after Enter and Space = %d, want 3", clicks)
	}
}

// A compact entry keeps the icon and hides the label, while the text still
// names it for assistive technology.
func TestStatusItemCompactKeepsTheAccessibleName(t *testing.T) {
	tr := ui.NewTester(func() {
		StatusBar(StatusBarProps{}, func() {
			StatusItem("Branch", StatusItemProps{
				Icon:    Icon("git-branch"),
				Compact: true,
				OnClick: func() {},
			})
		})
	}, 200, 80)
	tr.Frame()

	info, ok := tr.AccessByRole(ui.RoleButton, "Branch")
	if !ok {
		t.Fatal("the compact entry has no accessible name")
	}
	// The entry is one glyph and its padding: the label is gone. A normal
	// entry with the same text is much wider.
	if want := statusItemGlyphSize + 2*statusItemPaddingX + 1; info.Bounds.W > want {
		t.Errorf("compact entry width = %v, want at most %v", info.Bounds.W, want)
	}
}

// A compact entry with no icon has nothing to show, so it keeps its text
// rather than collapsing to an empty target.
func TestStatusItemCompactWithoutIconKeepsText(t *testing.T) {
	tr := ui.NewTester(func() {
		StatusItem("Text", StatusItemProps{Compact: true})
	}, 200, 80)
	tr.Frame()

	if !tr.HasText("Text") {
		t.Error("a compact entry without an icon drew nothing")
	}
}

// The text follows a signal, so a value such as a cursor position changes
// without rebuilding the band.
func TestStatusItemTextFollowsASignal(t *testing.T) {
	text := ui.NewSignal("Ready")
	tr := ui.NewTester(func() {
		StatusItem(text, StatusItemProps{})
	}, 200, 80)
	tr.Frame()
	if !tr.HasText("Ready") {
		t.Fatal("the entry did not draw its first value")
	}
	text.Set("Busy")
	tr.Frame()
	if !tr.HasText("Busy") {
		t.Error("the entry did not follow its signal")
	}
}

// A dynamic text that becomes empty takes the entry away instead of leaving a
// padded box.
func TestStatusItemDynamicTextHidesWhenEmpty(t *testing.T) {
	text := ui.NewSignal("Ready")
	tr := ui.NewTester(func() {
		StatusBar(StatusBarProps{}, func() {
			StatusItem(text, StatusItemProps{Label: "Entry"})
		})
	}, 200, 80)
	tr.Frame()
	if _, ok := tr.AccessNamed("Entry"); !ok {
		t.Fatal("the entry is missing while its text has a value")
	}
	text.Set("")
	tr.Frame()
	if _, ok := tr.AccessNamed("Entry"); ok {
		t.Error("the entry stays after its dynamic text became empty")
	}
}

// Progress shows the spinner, which keeps turning while the entry shows.
func TestStatusItemProgressAnimates(t *testing.T) {
	tr := ui.NewTester(func() {
		StatusItem("Syncing", StatusItemProps{Progress: true, Tone: ToneInfo})
	}, 200, 80)
	tr.Frame()

	if !tr.HasText("Syncing") {
		t.Error("the progress entry lost its text")
	}
	if tr.Timers() == 0 {
		t.Error("the progress entry drew no turning spinner")
	}
}

// MaxWidth caps a long value and keeps it inside the entry.
func TestStatusItemMaxWidthCapsTheText(t *testing.T) {
	const long = "src/components/statusbar/statusbar.go/src/components/statusbar/statusbar.go"
	tr := ui.NewTester(func() {
		StatusBar(StatusBarProps{}, func() {
			StatusItem(long, StatusItemProps{MaxWidth: 80})
		})
	}, 400, 80)
	tr.Frame()

	r, ok := tr.Find(long)
	if !ok {
		t.Fatal("no status text")
	}
	if r.W > 80.5 {
		t.Errorf("text width = %v, want at most the 80 cap", r.W)
	}
}

// HideBelow drops a contextual entry in a narrow window and brings it back
// when there is room.
func TestStatusItemHidesBelowWindowWidth(t *testing.T) {
	tr := ui.NewTester(func() {
		StatusBar(StatusBarProps{}, func() {
			StatusItem("Context", StatusItemProps{HideBelow: 300, OnClick: func() {}})
		})
	}, 200, 80)
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleButton, "Context"); ok {
		t.Error("the entry shows in a window narrower than its threshold")
	}
	tr.Resize(400, 80)
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleButton, "Context"); !ok {
		t.Error("the entry did not come back in a wider window")
	}
}

// A disabled action takes no click and reports itself as disabled.
func TestStatusItemDisabledTakesNoAction(t *testing.T) {
	clicks := 0
	tr := ui.NewTester(func() {
		StatusItem("Publish", StatusItemProps{
			OnClick:     func() { clicks++ },
			Disabled:    true,
			DisabledTip: "Nothing to publish",
		})
	}, 200, 80)
	tr.Frame()

	info, ok := tr.AccessByRole(ui.RoleButton, "Publish")
	if !ok {
		t.Fatal("no disabled entry")
	}
	if !info.Disabled {
		t.Error("the entry does not report itself as disabled")
	}
	if err := tr.Hover("Publish"); err != nil {
		t.Fatal(err)
	}
	tr.Advance(1500 * time.Millisecond)
	if !tr.HasText("Nothing to publish") {
		t.Errorf("the disabled entry did not show its explanation; texts = %q", tr.Texts())
	}
	_ = tr.Click("Publish")
	if clicks != 0 {
		t.Errorf("a disabled entry ran its action %d times", clicks)
	}
}

// The divider is a short vertical rule with the separator role.
func TestStatusDividerIsAVerticalRule(t *testing.T) {
	tr := ui.NewTester(func() {
		StatusBar(StatusBarProps{}, func() {
			StatusDivider()
		})
	}, 200, 80)
	tr.Frame()

	info, ok := tr.AccessByRole(ui.RoleSeparator, "")
	if !ok {
		t.Fatal("no separator")
	}
	if !near(info.Bounds.W, statusDividerWidth) || !near(info.Bounds.H, statusDividerHeight) {
		t.Errorf("divider = %vx%v, want %vx%v", info.Bounds.W, info.Bounds.H, statusDividerWidth, statusDividerHeight)
	}
}

// An empty band and an entry with no content are both valid: the kit draws
// what it was given and adds no placeholder.
func TestStatusBarEmpty(t *testing.T) {
	tr := ui.NewTester(func() {
		StatusBar(StatusBarProps{}, nil)
		StatusItem("", StatusItemProps{})
	}, 200, 80)
	tr.Frame()
}
