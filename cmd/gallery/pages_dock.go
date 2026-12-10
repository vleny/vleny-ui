package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// galleryDock builds the workspace's dock tree: an editor over a panel in the
// tree, an activity bar of tool groups on the left, and an auto-hiding outline
// on the right. The program owns the tree, so the gallery keeps it across
// frames and rebuilds it as tabs open and close.
func galleryDock() *vui.DockLayout {
	return &vui.DockLayout{
		Root: vui.NewDockSplit(true, 68,
			&vui.DockNode{Type: vui.DockTabsetNode, ID: "editor", Selected: 1, Tabs: []vui.DockTab{
				{ID: "settings", Title: "设置", Icon: "settings", Pinned: true},
				{ID: "main.go", Title: "main.go", Icon: "file-check", Group: "editing"},
				{ID: "theme.css", Title: "theme.css", Icon: "file"},
				{ID: "README.md", Title: "README.md", Icon: "book-open"},
			}},
			&vui.DockNode{Type: vui.DockTabsetNode, ID: "panel", Tabs: []vui.DockTab{
				{ID: "terminal", Title: "终端", Icon: "terminal", KeepAlive: true},
				{ID: "output", Title: "输出", Icon: "list"},
				{ID: "problems", Title: "问题", Icon: "circle-alert"},
				{ID: "debug", Title: "调试控制台", Icon: "bug"},
			}},
		),
		Borders: []vui.DockBorder{
			// The border rail is the activity bar; each group is a tool
			// panel. Opening another group stacks its panel below the first.
			{Edge: vui.DockLeft, Size: 260, Groups: []vui.DockBorderGroup{
				{ID: "tools/explorer", Open: true, Tabs: []vui.DockTab{
					{ID: "explorer", Title: "资源管理器", Icon: "files"},
				}},
				{ID: "tools/search", Tabs: []vui.DockTab{
					{ID: "search", Title: "搜索", Icon: "search"},
				}},
				{ID: "tools/source", Tabs: []vui.DockTab{
					{ID: "source", Title: "源代码管理", Icon: "git-branch"},
				}},
				{ID: "tools/extensions", Tabs: []vui.DockTab{
					{ID: "extensions", Title: "扩展", Icon: "puzzle"},
				}},
			}},
			{Edge: vui.DockRight, Size: 240, Overlay: true, AutoHide: true, Groups: []vui.DockBorderGroup{
				{ID: "tools/outline", Open: true, Tabs: []vui.DockTab{
					{ID: "outline", Title: "大纲", Icon: "panel-right"},
				}},
			}},
		},
	}
}

// galleryDockProps is what every dock of the demo gives Dock: one look, the
// workspace's panels, and tabs that may cross into the other window.
func (g *gallery) galleryDockProps(layout *vui.DockLayout) vui.DockProps {
	tk := theme.Of()
	return vui.DockProps{
		Content:       g.drawStudioTab,
		Empty:         g.studioEmpty,
		TabTrailing:   g.studioTabTrailing,
		HeaderActions: g.studioHeaderActions,
		CrossWindow:   true,
		OnClose: func(tab vui.DockTab) {
			// A tree row whose file no longer has a tab must be clickable
			// again, so let the next press be a new choice.
			if g.dockTreeSel.Peek() == tab.ID {
				g.dockTreeSel.Set("")
			}
			vui.DockRemoveTab(layout, tab.ID)
		},
		OnFocus: func(tab vui.DockTab) {
			g.studioFocused(tab)
		},
		OnActiveChange: func(active vui.DockActive) {
			if active.Tab.ID != "" {
				g.dockActive.Set(active.Tab.ID)
			}
		},
		Labels: vui.DockLabels{
			CloseTab:   func(tab vui.DockTab) string { return "关闭 " + tab.Title },
			FloatTab:   func(tab vui.DockTab) string { return "浮动 " + tab.Title },
			PinTab:     "固定标签",
			UnpinTab:   "取消固定",
			Maximize:   "最大化",
			Restore:    "还原",
			Overflow:   "更多标签",
			MoveTo:     "移到边缘",
			MoveLeft:   "左侧",
			MoveRight:  "右侧",
			MoveTop:    "上方",
			MoveBottom: "下方",
		},
		Groups: map[string]vui.DockGroup{
			"editing": {Color: tk.Primary},
		},
	}
}

// galleryDockSecond is the second window's layout: a welcome and a terminal
// of its own, which the first window's tabs can join and it can send back.
func galleryDockSecond() *vui.DockLayout {
	return &vui.DockLayout{Root: vui.NewDockTabset(
		vui.DockTab{ID: "second/welcome", Title: "欢迎", Icon: "sparkles"},
		vui.DockTab{ID: "second/terminal", Title: "终端", Icon: "terminal", KeepAlive: true},
	)}
}

// openDockWindow opens the second window of the dock demo.
func openDockWindow(g *gallery) {
	layout := galleryDockSecond()
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:           "停靠布局 · 第二个窗口",
		Width:           560,
		Height:          420,
		MinWidth:        320,
		MinHeight:       240,
		TitleBarStyle:   mygo.TitleBarHidden,
		BackgroundColor: demoui.HexColor(theme.Of().Canvas),
		Content: ui.View(func() {
			bar := ui.Current().TitleBar()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				// The window controls sit over the page, so the band keeps them
				// off the dock's tab strip and drags the window.
				ui.Dynamic(func() {
					if bar.Get().Height == 0 {
						return
					}
					vui.TitleBar(vui.TitleBarProps{
						Mark:    vui.Icon("code"),
						Title:   "轻量工作区",
						Context: "第二个窗口",
					})
				})
				ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Padding(12)).Children(func() {
					tk := theme.Of()
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip),
						s.Radius(tk.RadiusMD), s.BorderWidth(1), s.BorderColor(tk.Border),
					).Children(func() {
						vui.Dock(layout, g.galleryDockProps(layout))
					})
				})
			})
		}),
	})
	// The next press opens the window again once this one is closed.
	g.dockWindow = w
	w.OnClosed(func() {
		if g.dockWindow == w {
			g.dockWindow = nil
		}
	})
}

// drawDock shows the workspace inside the frame the page owns: the dock
// takes the window body, between the menu bar and the status band.
func drawDock(g *gallery) {
	if compact() {
		// A workspace of this shape needs the three panes of a desktop window;
		// at phone width it would squeeze the editor into vertical text.
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Width(560), s.MaxWidth(s.Percent(100)), s.Padding(24), s.Gap(12)).Children(func() {
				demoui.NoteLine("停靠布局演示是一整个桌面工作区：左侧文件树、中间编辑器、底部面板与右侧大纲。手机宽度放不下，请在更宽的窗口查看。")
				vui.SecondaryButton("返回画廊").OnClick(func() { g.page.Set("overview") })
			})
		})
		return
	}
	g.drawStudio()
}
