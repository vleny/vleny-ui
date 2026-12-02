package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// contentRegion is the body every test below draws: one region named
// "content", so its bounds show the room the shell left it.
func contentRegion(c *ui.Context) {
	ui.Column(c).Role(ui.RoleRegion).Label("content").Fill()
}

// The bands keep their heights and the content takes the rest: the title bar
// room, the command band and the status bar sit above and below it.
func TestShellBandsAndContentRoom(t *testing.T) {
	var drawn bool
	tr := ui.NewTester(func(c *ui.Context) {
		drawn = Shell(c, ShellProps{
			TitleBar: &TitleBarProps{Title: "App"},
			Toolbar: func() {
				Toolbar(c, ToolbarProps{Label: "Commands"}, func() {
					ui.Text(c, "tool")
				})
			},
			Status: func() {
				StatusBar(c, func() { StatusItem(c, "ready", "", nil) })
			},
		}, func() { contentRegion(c) })
	}, 800, 600)
	tr.SetTitleBar(ui.TitleBar{Height: 28, Left: 72})
	tr.Frame()

	if !drawn {
		t.Fatal("Shell reported no title bar with one room high")
	}
	info, ok := tr.AccessByRole(ui.RoleRegion, "content")
	if !ok {
		t.Fatal("no content region")
	}
	if !near(info.Bounds.Y, titleBarHeight+toolbarHeight) {
		t.Errorf("content top = %v, want the title bar %v plus the toolbar %v",
			info.Bounds.Y, titleBarHeight, toolbarHeight)
	}
	if !near(info.Bounds.H, 600-titleBarHeight-toolbarHeight-StatusBarHeight) {
		t.Errorf("content height = %v, want the window less the three bands", info.Bounds.H)
	}
	if !near(info.Bounds.W, 800) {
		t.Errorf("content width = %v, want the 800 window with no navigation pane", info.Bounds.W)
	}
}

// A full screen window has no title bar: Shell reports false and the content
// starts at the top edge.
func TestShellFullScreen(t *testing.T) {
	var drawn bool
	tr := ui.NewTester(func(c *ui.Context) {
		drawn = Shell(c, ShellProps{
			TitleBar: &TitleBarProps{Title: "App"},
		}, func() { contentRegion(c) })
	}, 800, 600)
	tr.Frame()

	if drawn {
		t.Fatal("Shell reported a title bar in full screen")
	}
	if tr.HasText("App") {
		t.Error("the full screen shell drew the title")
	}
	info, ok := tr.AccessByRole(ui.RoleRegion, "content")
	if !ok {
		t.Fatal("no content region")
	}
	if info.Bounds.Y != 0 {
		t.Errorf("content top = %v, want 0 without a title bar", info.Bounds.Y)
	}
	if !near(info.Bounds.H, 600) {
		t.Errorf("content height = %v, want the whole 600 window", info.Bounds.H)
	}
}

// The navigation pane takes the leading edge of the content row and the content
// column takes the rest.
func TestShellNavigationRoom(t *testing.T) {
	selected := "a"
	tr := ui.NewTester(func(c *ui.Context) {
		Shell(c, ShellProps{
			Nav: func() {
				NavPane(c, &selected, NavPaneProps{Label: "Nav"}, func() {
					NavItem(c, "a", "A", NavItemProps{Selected: &selected})
				})
			},
		}, func() { contentRegion(c) })
	}, 800, 600)
	tr.Frame()

	info, ok := tr.AccessByRole(ui.RoleRegion, "content")
	if !ok {
		t.Fatal("no content region")
	}
	if !near(info.Bounds.X, SidebarWidth) {
		t.Errorf("content starts at %v, want the %v pane width", info.Bounds.X, SidebarWidth)
	}
	if !near(info.Bounds.W, 800-SidebarWidth) {
		t.Errorf("content width = %v, want the window less the pane", info.Bounds.W)
	}
}

// Every slot is optional: empty props with a nil body draw an empty frame
// rather than panicking.
func TestShellEmpty(t *testing.T) {
	tr := ui.NewTester(func(c *ui.Context) {
		Shell(c, ShellProps{}, nil)
	}, 200, 100)
	tr.Frame()
}
