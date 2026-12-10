package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// contentRegion is the body every test below draws: one region named
// "content", so its bounds show the room the shell left it.
func contentRegion() {
	ui.Column().Role(ui.RoleRegion).Label("content").Style(s.Width(s.Fill), s.Height(s.Fill))
}

// followTitleBar rebuilds its content when the window's title bar changes: the
// view runs once, so a bar set after it opened needs a binding to read the
// Reader and build the bands anew.
func followTitleBar(build func()) {
	ui.Dynamic(func() {
		ui.Current().TitleBar().Get()
		build()
	})
}

// The bands keep their heights and the content takes the rest: the title bar
// room, the command band and the status bar sit above and below it.
func TestShellBandsAndContentRoom(t *testing.T) {
	var drawn bool
	tr := ui.NewTester(func() {
		followTitleBar(func() {
			drawn = Shell(ShellProps{
				TitleBar: &TitleBarProps{Title: "App"},
				Toolbar: func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(toolbarHeight)).Children(func() {
						ui.Text("tool")
					})
				},
				Status: func() {
					StatusBar(StatusBarProps{}, func() { StatusItem("ready", StatusItemProps{}) })
				},
			}, func() { contentRegion() })
		})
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
	tr := ui.NewTester(func() {
		followTitleBar(func() {
			drawn = Shell(ShellProps{
				TitleBar: &TitleBarProps{Title: "App"},
			}, func() { contentRegion() })
		})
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
	tr := ui.NewTester(func() {
		Shell(ShellProps{
			Nav: func() {
				ui.Box().Style(s.Width(SidebarWidth), s.Height(s.Fill))
			},
		}, func() { contentRegion() })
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
	tr := ui.NewTester(func() {
		Shell(ShellProps{}, nil)
	}, 200, 100)
	tr.Frame()
}

// The shell follows the window's material: with one, the bands and the
// navigation pane turn translucent so the system's Mica or Acrylic shows
// through, while the content stays on the solid canvas; without one, every
// surface keeps its solid role.
func TestShellMaterialFollowsVibrancy(t *testing.T) {
	selected := ui.NewSignal("")
	tr := ui.NewTester(func() {
		followTitleBar(func() {
			Shell(ShellProps{
				TitleBar: &TitleBarProps{Title: "App"},
				Nav:      func() { NavPane(selected, NavPaneProps{Label: "Nav"}) },
				Toolbar:  func() { Toolbar(ToolbarProps{}, nil) },
				Status:   func() { StatusBar(StatusBarProps{}, nil) },
			}, func() { contentRegion() })
		})
	}, 800, 600)
	tr.SetTitleBar(ui.TitleBar{Height: titleBarHeight, Left: 72, Right: 138})
	tr.Frame()

	alpha := func(x, y int) uint8 {
		img := tr.Image()
		_, _, _, a := img.RGBAAt(x, y).RGBA()
		return uint8(a >> 8)
	}
	bands := func() map[string]uint8 {
		return map[string]uint8{
			"title":   alpha(400, 20),
			"nav":     alpha(20, 300),
			"toolbar": alpha(400, titleBarHeight+toolbarHeight/2),
			"status":  alpha(400, 600-StatusBarHeight/2),
			"body":    alpha(500, 300),
		}
	}

	for name, a := range bands() {
		if a != 255 {
			t.Errorf("%s alpha = %d without a material, want the solid 255", name, a)
		}
	}

	tr.SetVibrancy(true)
	for name, a := range bands() {
		if name == "body" {
			if a != 255 {
				t.Errorf("body alpha = %d, want the solid canvas over a material", a)
			}
			continue
		}
		if a == 255 || a == 0 {
			t.Errorf("%s alpha = %d over a material, want a translucent tint", name, a)
		}
	}

	tr.SetVibrancy(false)
	for name, a := range bands() {
		if a != 255 {
			t.Errorf("%s alpha = %d after the material went away, want the solid 255", name, a)
		}
	}

	// The desktop's Reduce Transparency setting falls back to the solid
	// roles even while the window has a material: the tint is a convenience,
	// not a requirement a low-power or low-vision setup has to carry.
	tr.SetVibrancy(true)
	tr.SetPreferences(ui.Preferences{ReduceTransparency: true})
	tr.Frame()
	for name, a := range bands() {
		if a != 255 {
			t.Errorf("%s alpha = %d with Reduce Transparency, want the solid 255", name, a)
		}
	}
	tr.SetPreferences(ui.Preferences{})
	tr.Frame()
	if a := alpha(400, 20); a == 255 {
		t.Error("the title band stayed solid after Reduce Transparency went away")
	}
}
