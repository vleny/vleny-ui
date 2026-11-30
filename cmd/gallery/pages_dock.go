package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// dockDemoNotes is what each demo tab's body says.
var dockDemoNotes = map[string]string{
	"files":    "拖动标签到另一栏，或拖到正文边缘就地分栏。",
	"search":   "把标签拖出停靠区，它会成为一个浮动面板。",
	"editor":   "标题栏的空白处按住，可以拖动整个分组。",
	"preview":  "双击标签可以只显示它所在的分组。",
	"settings": "固定标签只显示图标，并排在标签条最前。",
	"terminal": "右键标签可以浮动或停靠到窗口边缘。",
	"output":   "拖动分栏线调整比例，双击回到一半。",
	"problems": "关闭按钮只回报，删不删由调用方决定。",
	"git":      "左侧边栏只在点开时占位。",
	"ext":      "窄窗口下边栏的正文会更窄。",
	"outline":  "右侧边栏是浮层：指针移开就收回。",
}

// galleryDock builds the demo layout. The program owns the tree, so the
// gallery keeps it across frames and rebuilds it as tabs close.
func galleryDock() *vui.DockLayout {
	return &vui.DockLayout{
		Root: vui.NewDockSplit(false, 24,
			vui.NewDockTabset(
				vui.DockTab{ID: "files", Title: "资源", Icon: "folder", Pinned: true},
				vui.DockTab{ID: "search", Title: "搜索", Icon: "search"},
			),
			vui.NewDockSplit(true, 62,
				vui.NewDockTabset(
					vui.DockTab{ID: "editor", Title: "main.go", Icon: "code", Group: "workspace"},
					vui.DockTab{ID: "preview", Title: "预览", Icon: "eye", Group: "workspace"},
					vui.DockTab{ID: "settings", Title: "设置", Icon: "settings", NoClose: true},
				),
				vui.NewDockTabset(
					vui.DockTab{ID: "terminal", Title: "终端", Icon: "terminal"},
					vui.DockTab{ID: "output", Title: "输出", Icon: "list"},
					vui.DockTab{ID: "problems", Title: "问题", Icon: "circle-alert"},
				),
			),
		),
		Borders: []vui.DockBorder{
			{Edge: vui.DockLeft, Tabs: []vui.DockTab{
				{ID: "git", Title: "源代码管理", Icon: "git-branch"},
				{ID: "ext", Title: "扩展", Icon: "puzzle"},
			}},
			{
				Edge: vui.DockRight, Size: 220, Overlay: true, AutoHide: true,
				Tabs: []vui.DockTab{{ID: "outline", Title: "大纲", Icon: "panel-right"}},
			},
		},
	}
}

// drawDock shows the docking layout: splits, tabsets, edge borders and
// floating panels, all of them driven by the tree the gallery holds.
func drawDock(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	vui.Section(c, "停靠布局",
		"拖动标签换位，拖到正文边缘就地分栏，拖出停靠区成为浮窗；标题栏空白处拖动整个分组",
		func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
				if vui.SecondaryButton(c, "重置布局").Clicked() {
					g.dockLayout = galleryDock()
				}
				vui.Hint(c, "关闭、浮动与停靠到边缘也可以从标签的右键菜单完成。")
			})
			ui.Column(c).FillWidth().Height(500).Clip().
				Radius(tk.BorderRadiusMD).Border(1, tk.Border).Children(func() {
				vui.Dock(c, g.dockLayout, vui.DockProps{
					Content: func(c *ui.Context, tab vui.DockTab) {
						drawDockTab(c, tab)
					},
					OnClose: func(tab vui.DockTab) {
						closeDockTab(g.dockLayout, tab.ID)
					},
					Labels: vui.DockLabels{
						CloseTab:   func(tab vui.DockTab) string { return "关闭 " + tab.Title },
						FloatTab:   func(tab vui.DockTab) string { return "浮动 " + tab.Title },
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
						"workspace": {Title: "工作区", Color: tk.Primary},
					},
				})
			})
		})
}

// drawDockTab draws one tab's body.
func drawDockTab(c *ui.Context, tab vui.DockTab) {
	tk := theme.Of(c)
	ui.Column(c).Fill().Padding(16).Gap(6).Children(func() {
		ui.Text(c, tab.Title).FontSize(vui.ControlTextSize).
			FixedLineHeight(vui.ControlTextLine).TextColor(tk.Text).SingleLine()
		vui.NoteLine(c, dockDemoNotes[tab.ID])
	})
}

// closeDockTab removes the tab from the tree, the borders and the panels.
// The kit reports the close and leaves the model to the program, as it may
// ask to save first, or refuse while the tab is dirty.
func closeDockTab(l *vui.DockLayout, id string) {
	l.Root = removeDockTab(l.Root, id)
	for i := range l.Borders {
		l.Borders[i].Tabs = withoutDockTab(l.Borders[i].Tabs, id)
	}
	for i := range l.Floating {
		l.Floating[i].Tabs = withoutDockTab(l.Floating[i].Tabs, id)
	}
}

// removeDockTab drops the tab from a tree, collapsing a split left with one
// child and leaving out a tabset left with none.
func removeDockTab(n *vui.DockNode, id string) *vui.DockNode {
	if n == nil {
		return nil
	}
	if n.Type == vui.DockSplitNode {
		n.First = removeDockTab(n.First, id)
		n.Second = removeDockTab(n.Second, id)
		switch {
		case n.First == nil:
			return n.Second
		case n.Second == nil:
			return n.First
		}
		return n
	}
	tabs := withoutDockTab(n.Tabs, id)
	if len(tabs) == len(n.Tabs) {
		return n
	}
	n.Tabs = tabs
	n.Selected = min(n.Selected, max(0, len(tabs)-1))
	if len(tabs) == 0 {
		return nil
	}
	return n
}

// withoutDockTab returns tabs without the one with id.
func withoutDockTab(tabs []vui.DockTab, id string) []vui.DockTab {
	out := tabs[:0]
	for _, tab := range tabs {
		if tab.ID != id {
			out = append(out, tab)
		}
	}
	return out
}
