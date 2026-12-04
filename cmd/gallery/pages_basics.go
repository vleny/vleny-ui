package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// sampleRow labels one row of variants inside a component block, so several
// demonstrations in one panel stay apart without a divider.
func sampleRow(c *ui.Context, label string, body func()) {
	ui.Column(c).Gap(8).Children(func() {
		demoui.InlineLabel(c, label)
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(body)
	})
}

// metricCardMinWidth is the narrowest a card can be and still show a figure
// like "100%" at MetricSize without truncating it.
const metricCardMinWidth float32 = 124

// metricCards lays out a row of MetricCards for the window's width: all in
// one row where the page has room, two a row on a phone, and one a row when
// two would squeeze the figures. The rows share the page column, so a card
// keeps the width its own row gives it.
func metricCards(c *ui.Context, cards ...func()) {
	per := len(cards)
	if compact(c) {
		avail := contentRoom(c, specimenPad)
		per = 1
		if avail >= 2*metricCardMinWidth+12 {
			per = 2
		}
	}
	if per >= len(cards) {
		ui.Row(c).FillWidth().Gap(12).Children(func() {
			for _, card := range cards {
				card()
			}
		})
		return
	}
	ui.Column(c).Gap(12).Children(func() {
		for start := 0; start < len(cards); start += per {
			end := min(start+per, len(cards))
			ui.Row(c).FillWidth().Gap(12).Children(func() {
				for _, card := range cards[start:end] {
					card()
				}
			})
		}
	})
}

func drawOverview(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	metricCards(c,
		func() {
			demoui.MetricCard(c, fmt.Sprint(len(vui.IconNames())), "图标", "内嵌 Lucide 图标", "图标数量", nil)
		},
		func() {
			demoui.MetricCard(c, "13", "控件家族", "从表单到工业", "", nil)
		},
		func() {
			demoui.MetricCard(c, "15", "画廊页面", "按家族分页", "", nil)
		},
		func() {
			demoui.MetricCard(c, "100%", "Go", "不使用 WebView", "", nil)
		},
	)

	demoui.Section(c, "巡览", "点击左侧导航或按快捷键", func() {
		ui.Column(c).Gap(8).Children(func() {
			demoui.NoteList(c,
				"展开左侧的家族，再点选其中的组件；展开状态会保留，也可以一次全部展开或折叠。",
				"库本身只提供令牌、骨架和控件，不带页面和信息架构。",
				"命令面板可以跳到任意组件，也可以折叠导航栏。",
			)
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				demoui.InlineLabel(c, "快捷键")
				vui.Keycap(c, shortcutLabel())
				vui.Keycap(c, "K")
			})
			vui.Hint(c, "所有控件都可以直接操作；变更只影响本页状态。")
		})
	})

	demoui.Section(c, "消息条", "四种严重程度共享同一套表面", func() {
		ui.Column(c).Gap(8).Children(func() {
			overviewMessage(c, vui.ToneInfo, "这是一条信息消息。")
			overviewMessage(c, vui.ToneSuccess, "保存成功，所有更改已写入。")
			overviewMessage(c, vui.ToneWarning, "连接较慢，部分内容可能延迟。")
			overviewMessage(c, vui.ToneError, "同步失败，请检查网络连接。")
		})
	})

	demoui.Section(c, "表面层级", "卡片用填充分层，不靠描边", func() {
		type surface struct {
			name string
			col  ui.Color
		}
		surfaces := []surface{
			{"Canvas", tk.Canvas},
			{"Surface", tk.Surface},
			{"SurfaceRaised", tk.SurfaceRaised},
			{"SurfaceOverlay", tk.SurfaceOverlay},
		}
		swatch := func(s surface) {
			ui.Column(c).Grow(1).Height(72).Padding(12).Justify(ui.End).
				Radius(tk.RadiusMD).Background(s.col).Children(func() {
				ui.Text(c, s.name).FontSize(vui.MetaSize).
					FixedLineHeight(vui.MetaLine).TextColor(tk.TextSecondary)
			})
		}
		// A name like SurfaceOverlay cannot shrink below its word on one row
		// at phone width, so the swatches pair up instead of pushing the last
		// one past the page edge.
		if compact(c) {
			ui.Column(c).Gap(12).Children(func() {
				ui.Row(c).FillWidth().Gap(12).Children(func() {
					swatch(surfaces[0])
					swatch(surfaces[1])
				})
				ui.Row(c).FillWidth().Gap(12).Children(func() {
					swatch(surfaces[2])
					swatch(surfaces[3])
				})
			})
			return
		}
		ui.Row(c).FillWidth().Gap(12).Children(func() {
			for _, surface := range surfaces {
				swatch(surface)
			}
		})
	})
}

func overviewMessage(c *ui.Context, tone vui.Tone, text string) {
	vui.MessageBar(c, vui.MessageBarProps{Tone: tone, Radius: theme.Of(c).RadiusSM, PadX: 12, PadY: 10}, func(fg ui.Color) {
		ui.Text(c, text).FontSize(vui.ControlTextSize).
			FixedLineHeight(vui.ControlTextLine).TextColor(fg)
	})
}

func drawButtons(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	ui.Column(c).Gap(20).Children(func() {
		sampleRow(c, "层级", func() {
			vui.PrimaryButton(c, "主要动作")
			vui.SecondaryButton(c, "次要动作")
			vui.GhostButton(c, "幽灵按钮")
			vui.DangerButton(c, "危险动作")
			vui.DangerConfirmButton(c, "确认删除")
		})
		sampleRow(c, "行内与文字", func() {
			vui.SecondaryButton(c, "行动作").MinWidth(72)
			vui.PrimaryButton(c, "行主按钮").MinWidth(96)
			vui.SmallGhostButton(c, "小号幽灵")
			vui.GhostButtonColor(c, "警告文字", tk.Warning)
			vui.ColumnRule(c)
			demoui.ReasonLine(c, "禁用时用 ReasonLine 说明原因")
		})
		ui.Column(c).Gap(8).Children(func() {
			demoui.InlineLabel(c, "状态")
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				vui.DisabledTip(c, "该动作需要先选择项目", func() ui.Element {
					return vui.SecondaryButton(c, "禁用按钮").Disabled(true)
				})
				if vui.GhostButton(c, "触发提示").Clicked() {
					g.lastAction = "按钮点击回调"
				}
				if g.lastAction != "" {
					vui.Hint(c, "最近动作："+g.lastAction)
				}
			})
		})
		sampleRow(c, "尺寸", func() {
			vui.Button(c, "Small", vui.ButtonProps{Size: vui.Small})
			vui.Button(c, "Middle", vui.ButtonProps{Size: vui.Middle})
			vui.Button(c, "Large", vui.ButtonProps{Size: vui.Large})
		})
		sampleRow(c, "变体", func() {
			vui.Button(c, "Primary", vui.ButtonProps{Variant: vui.Primary})
			vui.Button(c, "Dashed", vui.ButtonProps{Variant: vui.Dashed})
			vui.Button(c, "Filled", vui.ButtonProps{Variant: vui.Filled})
			vui.Button(c, "Text", vui.ButtonProps{Variant: vui.Text})
			vui.Button(c, "Link", vui.ButtonProps{Variant: vui.Link})
		})
	})
}

func drawIconButtons(g *gallery, c *ui.Context) {
	ui.Column(c).Gap(20).Children(func() {
		sampleRow(c, "表面", func() {
			vui.ActionIcon(c, vui.Icon("settings"), vui.ActionIconProps{Title: "设置"})
			vui.ActionIcon(c, vui.Icon("wrench"), vui.ActionIconProps{Variant: vui.ActionIconFilled, Title: "工具"})
			vui.ActionIcon(c, vui.Icon("rotate-cw"), vui.ActionIconProps{Variant: vui.ActionIconOutlined, Title: "刷新"})
			vui.ActionIcon(c, vui.Icon("x"), vui.ActionIconProps{Danger: true, Title: "删除"})
		})
		sampleRow(c, "尺寸", func() {
			vui.ActionIcon(c, vui.Icon("check"), vui.ActionIconProps{Size: vui.Small, Title: "小号"})
			vui.ActionIcon(c, vui.Icon("check"), vui.ActionIconProps{Size: vui.Middle, Title: "中号"})
			vui.ActionIcon(c, vui.Icon("check"), vui.ActionIconProps{Size: vui.Large, Title: "大号"})
		})
		sampleRow(c, "页面头", func() {
			vui.IconButton(c, ui.ButtonBase(c), vui.Icon("image"), vui.ActionIconProps{Title: "图片"})
			vui.IconButton(c, ui.ButtonBase(c), vui.Icon("images"), vui.ActionIconProps{Title: "图库"})
		})
	})
}

func drawComboButtons(g *gallery, c *ui.Context) {
	ui.Column(c).Gap(20).Children(func() {
		sampleRow(c, "拆分", func() {
			vui.SplitButton(c, "保存", vui.SplitButtonProps{
				Primary: true,
				Items: []vui.MenuItemProps{
					{Label: "另存为…", Shortcut: "Ctrl S"},
					{Label: "导出副本"},
				},
				OnClick:   func() { g.lastAction = "保存" },
				OnPick:    func(i int) { g.lastAction = []string{"另存为", "导出副本"}[i] },
				MoreLabel: "更多保存方式",
			})
		})
		sampleRow(c, "菜单", func() {
			vui.MenuButton(c, "菜单", g.demoMenuItems(), g.pickMenuItem)
			trigger := vui.Menu(c, &g.menuOpen, g.demoMenuItems(), g.pickMenuItem)
			vui.StyleButton(c, trigger, "更多操作", vui.ButtonProps{})
		})
		sampleRow(c, "筛选", func() {
			vui.PickerButton(c, "筛选")
			vui.PickerButtonMarked(c, "已修改", true, "有未保存更改")
			vui.PickerButtonMarked(c, "未修改", false, "")
		})
	})
}

// demoMenuItems is the menu the buttons page and the overlays page both show.
// The sort submenu is a radio group: the chosen row is the one g.menuSort
// names, and choosing a row moves the mark to it.
func (g *gallery) demoMenuItems() []vui.MenuItemProps {
	sortBy := func(by string) func() {
		return func() {
			g.menuSort = by
			g.lastAction = "排序：" + by
		}
	}
	return []vui.MenuItemProps{
		{Label: "新建", Shortcut: "Ctrl N"},
		{Label: "显示侧栏", Checkbox: true, Checked: g.menuChecked},
		{Separator: true},
		{Label: "排序", Submenu: []vui.MenuItemProps{
			{Label: "按名称", Radio: true, Checked: g.menuSort == "name", Action: sortBy("name")},
			{Label: "按日期", Radio: true, Checked: g.menuSort == "date", Action: sortBy("date")},
			{Label: "按大小", Radio: true, Checked: g.menuSort == "size", Action: sortBy("size")},
		}},
		{Label: "更多", Submenu: []vui.MenuItemProps{
			{Label: "导入", Action: nil},
			{Label: "导出", Action: nil},
		}},
		{Label: "删除", Danger: true},
		{Label: "不可用", Disabled: true},
	}
}

// pickMenuItem records the choice of the shared demo menu.
func (g *gallery) pickMenuItem(i int) {
	items := g.demoMenuItems()
	switch i {
	case 1:
		g.menuChecked = !g.menuChecked
		g.lastAction = "切换显示侧栏"
	case 3:
		g.lastAction = "打开子菜单"
	default:
		g.lastAction = items[i].Label
	}
}

// commandBarSample labels one command bar variant and gives it the sample's
// accessible name.
func commandBarSample(c *ui.Context, label string, p vui.CommandBarProps) {
	ui.Column(c).Gap(6).Children(func() {
		demoui.InlineLabel(c, label)
		p.Label = "命令栏：" + label
		vui.CommandBar(c, p)
	})
}

// drawCommandBar shows the three label positions and the secondary menu.
func drawCommandBar(g *gallery, c *ui.Context) {
	ui.Column(c).Gap(24).Children(func() {
		commandBarSample(c, "右标签", vui.CommandBarProps{
			Primary: []vui.CommandBarItem{
				{Label: "保存", Icon: vui.Icon("save"), Action: func() { g.lastAction = "保存" }},
				{Label: "撤销", Icon: vui.Icon("rotate-ccw"), Disabled: true,
					DisabledTip: "没有可撤销的动作"},
				{Separator: true},
				{Label: "固定", Icon: vui.Icon("bookmark"), On: &g.commandPin, Action: func() {
					if g.commandPin {
						g.lastAction = "已固定"
					} else {
						g.lastAction = "已取消固定"
					}
				}},
				{Label: "布局", Icon: vui.Icon("layout-grid"), Menu: []vui.MenuItemProps{
					{Label: "网格", Checkbox: true, Checked: g.commandGrid, Action: func() {
						g.commandGrid = true
						g.lastAction = "网格布局"
					}},
					{Label: "列表", Checkbox: true, Checked: !g.commandGrid, Action: func() {
						g.commandGrid = false
						g.lastAction = "列表布局"
					}},
				}},
			},
			Secondary: []vui.MenuItemProps{
				{Label: "设置", Icon: vui.Icon("settings"), Action: func() { g.lastAction = "打开设置" }},
				{Label: "关于", Icon: vui.Icon("info"), Action: func() { g.lastAction = "关于" }},
			},
			MoreLabel: "更多命令",
		})

		commandBarSample(c, "仅图标", vui.CommandBarProps{
			LabelPosition: vui.CommandLabelCollapsed,
			Primary: []vui.CommandBarItem{
				{Label: "保存", Icon: vui.Icon("save"), Action: func() { g.lastAction = "保存" }},
				{Label: "搜索", Icon: vui.Icon("search"), Action: func() { g.lastAction = "搜索" }},
				{Label: "分享", Icon: vui.Icon("share-2"), Action: func() { g.lastAction = "分享" }},
				{Label: "删除", Icon: vui.Icon("trash-2"), Danger: true, Action: func() { g.lastAction = "删除" }},
			},
		})

		commandBarSample(c, "下标签", vui.CommandBarProps{
			LabelPosition: vui.CommandLabelBottom,
			Primary: []vui.CommandBarItem{
				{Label: "保存", Icon: vui.Icon("save"), Action: func() { g.lastAction = "保存" }},
				{Label: "撤销", Icon: vui.Icon("rotate-ccw"), Action: func() { g.lastAction = "撤销" }},
				{Label: "刷新", Icon: vui.Icon("refresh-cw"), Action: func() { g.lastAction = "刷新" }},
			},
		})

		if g.lastAction != "" {
			vui.Hint(c, "最近动作："+g.lastAction)
		}
	})
}
