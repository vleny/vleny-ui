package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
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
	"ext":      "第二个边栏标签，点开才显示正文。",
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
					vui.DockTab{ID: "settings", Title: "设置", Icon: "settings", Pinned: true},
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
func drawDock(g *gallery) {
	tk := theme.Of()
	if compact() {
		// A dock is a three-pane desktop workspace: at phone width it would
		// squeeze its panes into vertical text.
		demoui.NoteLine("停靠布局是桌面工作区：拖动标签换位、拉出浮窗、在边缘停靠。手机宽度放不下三栏，请在更宽的窗口查看。")
		return
	}
	// The page header already names the family, so the block starts with the
	// instruction instead of a section title that would repeat it.
	ui.Column().Style(s.Gap(12)).Children(func() {
		demoui.NoteLine("拖动标签换位，拖到正文边缘就地分栏，拖出停靠区成为浮窗；标题栏空白处拖动整个分组。")
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			if vui.SecondaryButton("重置布局").Clicked() {
				g.dockLayout = galleryDock()
			}
			vui.Hint("关闭、浮动与停靠到边缘也可以从标签的右键菜单完成。")
		})
		// TODO(mygo 1.0): .Radius(tk.RadiusMD) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(tk.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Height(500), s.Overflow(s.Clip), s.Radius(tk.RadiusMD), s.BorderWidth(1), s.BorderColor(tk.Border)).Children(func() {
			vui.Dock(g.dockLayout, vui.DockProps{
				Content: func(tab vui.DockTab) {
					drawDockTab(tab)
				},
				OnClose: func(tab vui.DockTab) {
					vui.DockRemoveTab(g.dockLayout, tab.ID)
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
					"workspace": {Color: tk.Primary},
				},
			})
		})
	})
}

// drawDockTab draws one tab's body.
func drawDockTab(tab vui.DockTab) {
	tk := theme.Of()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(6)).Children(func() {
		// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(tab.Title).Style(s.FontSize(vui.ControlTextSize), s.FixedLineHeight(vui.ControlTextLine), s.TextColor(tk.TextPrimary), s.SingleLine(true))
		demoui.NoteLine(dockDemoNotes[tab.ID])
	})
}
