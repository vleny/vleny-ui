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
// workspace's panels, and tabs that may cross into the other window or leave
// it for a window of their own.
func (g *gallery) galleryDockProps(layout *vui.DockLayout) vui.DockProps {
	tk := theme.Snapshot()
	return vui.DockProps{
		Content:       g.drawStudioTab,
		Empty:         g.studioEmpty,
		TabTrailing:   g.studioTabTrailing,
		HeaderActions: g.studioHeaderActions,
		CrossWindow:   true,
		OnClose: func(tab vui.DockTab) {
			g.forgetStudioTab(tab)
			vui.DockRemoveTab(layout, tab.ID)
		},
		OnPopout: func(tab vui.DockTab) {
			g.popoutTab(layout, tab)
		},
		OnTearOff: func(tabs []vui.DockTab, at ui.Point) {
			g.tearOff(layout, tabs, at)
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
			FloatTab:   func(tab vui.DockTab) string { return "在窗口内浮动 " + tab.Title },
			PopoutTab:  func(tab vui.DockTab) string { return "在新窗口打开 " + tab.Title },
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

// forgetStudioTab lets a tree row whose file no longer has a tab be chosen
// again.
func (g *gallery) forgetStudioTab(tab vui.DockTab) {
	if g.dockTreeSel.Peek() == tab.ID {
		g.dockTreeSel.Set("")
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

// The windows the dock demo opens for a tear-off share this size.
const (
	dockWindowWidth  = 560
	dockWindowHeight = 420
)

// openDockWindow opens the second window of the dock demo.
func openDockWindow(g *gallery) {
	layout := galleryDockSecond()
	w := g.openDockWindowFor(layout, "第二个窗口", mygo.WindowOptions{
		Title:  "停靠布局 · 第二个窗口",
		Width:  dockWindowWidth,
		Height: dockWindowHeight,
	})
	// The next press opens the window again once this one is closed.
	g.dockWindow = w
	w.OnClosed(func() {
		if g.dockWindow == w {
			g.dockWindow = nil
		}
	})
}

// openDockWindowFor opens a window of the dock demo drawing layout, with the
// demo's own title band. The window is registered by its layout so a drag
// out of any of them can find where it started.
func (g *gallery) openDockWindowFor(layout *vui.DockLayout, context string, opts mygo.WindowOptions) *mygo.Window {
	if opts.Width == 0 {
		opts.Width = dockWindowWidth
	}
	if opts.Height == 0 {
		opts.Height = dockWindowHeight
	}
	if opts.MinWidth == 0 {
		opts.MinWidth = 320
	}
	if opts.MinHeight == 0 {
		opts.MinHeight = 240
	}
	opts.TitleBarStyle = mygo.TitleBarHidden
	// The window is made from a handler, outside any view, so its background is
	// a one-shot read: Snapshot says so.
	opts.BackgroundColor = demoui.HexColor(theme.Snapshot().Canvas)
	opts.Content = ui.View(func() {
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
					Context: context,
				})
			})
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Padding(12)).Children(func() {
				tk := theme.Snapshot()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip),
					s.Radius(tk.RadiusMD), s.BorderWidth(1), s.BorderColor(tk.Border),
				).Children(func() {
					vui.Dock(layout, g.dockWindowProps(layout))
				})
			})
		})
	})
	w := mygo.NewWindow(opts)
	g.dockWindows[w] = layout
	w.OnClosed(func() {
		delete(g.dockWindows, w)
	})
	return w
}

// dockWindowProps is what a window the page opens for tabs gives Dock: the
// demo's props, plus closing the window once its layout holds no tabs. A
// window opened for a tear-off or a popout has no reason to stay after its
// last tab is moved back, torn off again or closed.
func (g *gallery) dockWindowProps(layout *vui.DockLayout) vui.DockProps {
	p := g.galleryDockProps(layout)
	p.OnChange = func(*vui.DockLayout) {
		if !dockEmpty(layout) {
			return
		}
		if w := g.windowOfDock(layout); w != nil {
			w.Close()
		}
	}
	return p
}

// dockEmpty reports whether the layout holds no tabs at all, in the tree,
// the borders or the floating panels.
func dockEmpty(l *vui.DockLayout) bool {
	if l == nil {
		return true
	}
	var walk func(*vui.DockNode) bool
	walk = func(n *vui.DockNode) bool {
		if n == nil {
			return true
		}
		if n.Type == vui.DockSplitNode {
			return walk(n.First) && walk(n.Second)
		}
		return len(n.Tabs) == 0
	}
	if !walk(l.Root) {
		return false
	}
	for _, f := range l.Floating {
		if len(f.Tabs) > 0 {
			return false
		}
	}
	for i := range l.Borders {
		b := &l.Borders[i]
		if len(b.Groups) == 0 {
			if len(b.Tabs) > 0 {
				return false
			}
			continue
		}
		for j := range b.Groups {
			if len(b.Groups[j].Tabs) > 0 {
				return false
			}
		}
	}
	return true
}

// windowOfDock returns the window drawing layout, when the demo owns one.
func (g *gallery) windowOfDock(layout *vui.DockLayout) *mygo.Window {
	if layout == g.dockLayout {
		return g.window
	}
	for w, l := range g.dockWindows {
		if l == layout {
			return w
		}
	}
	return nil
}

// tearOff opens tabs let go outside every dock in a window of their own at
// the screen point they were let go at. Letting go back over one of the
// demo's windows is not a tear-off.
func (g *gallery) tearOff(layout *vui.DockLayout, tabs []vui.DockTab, at ui.Point) {
	if len(tabs) == 0 || g.pointInDockWindow(at) {
		return
	}
	g.popoutTabs(layout, tabs, dockWindowPoint(at.X, at.Y))
}

// pointInDockWindow reports whether a screen point falls inside one of the
// demo's windows.
func (g *gallery) pointInDockWindow(at ui.Point) bool {
	if g.window != nil && dockWindowContains(g.window, at) {
		return true
	}
	for w := range g.dockWindows {
		if dockWindowContains(w, at) {
			return true
		}
	}
	return false
}

// dockWindowContains reports whether a screen point is inside w.
func dockWindowContains(w *mygo.Window, at ui.Point) bool {
	r := w.Bounds()
	return int(at.X) >= r.X && int(at.X) < r.X+r.Width &&
		int(at.Y) >= r.Y && int(at.Y) < r.Y+r.Height
}

// popoutTab opens one tab in a window of its own, near the window it leaves.
func (g *gallery) popoutTab(layout *vui.DockLayout, tab vui.DockTab) {
	x, y := float32(80), float32(80)
	if w := g.windowOfDock(layout); w != nil {
		r := w.Bounds()
		n := float32(len(g.dockWindows))
		x, y = float32(r.X+120)+n*24, float32(r.Y+120)+n*24
	}
	g.popoutTabs(layout, []vui.DockTab{tab}, dockWindowPoint(x, y))
}

// popoutTabs moves tabs out of layout and opens a window of their own near
// the screen point at.
func (g *gallery) popoutTabs(layout *vui.DockLayout, tabs []vui.DockTab, at *mygo.Point) {
	if len(tabs) == 0 {
		return
	}
	// The source slice is compacted as the tabs leave, so take the tabs
	// before removing them.
	moved := append([]vui.DockTab(nil), tabs...)
	for _, t := range moved {
		g.forgetStudioTab(t)
		vui.DockRemoveTab(layout, t.ID)
	}
	pop := &vui.DockLayout{Root: vui.NewDockTabset(moved...)}
	pop.Root.Selected = 0
	g.openDockWindowFor(pop, moved[0].Title, mygo.WindowOptions{
		Title:    "轻量工作区 · " + moved[0].Title,
		Position: at,
	})
}

// dockWindowPoint places a new window a little above and left of a screen
// point, inside the work area of the display the point is on. The display
// is chosen from the point itself, not the shifted corner, so a release
// near an edge does not land on the display next to it.
func dockWindowPoint(x, y float32) *mygo.Point {
	area := mygo.Screen.DisplayNearestPoint(mygo.Point{X: int(x), Y: int(y)}).WorkArea
	p := mygo.Point{X: int(x) - 80, Y: int(y) - 24}
	if area.Width <= 0 || area.Height <= 0 {
		return &p
	}
	p.X = max(area.X, min(p.X, area.X+area.Width-dockWindowWidth))
	p.Y = max(area.Y, min(p.Y, area.Y+area.Height-dockWindowHeight))
	return &p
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
