package main

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// sampleRow labels one row of variants inside a component block, so several
// demonstrations in one panel stay apart without a divider.
func sampleRow(label string, body func()) {
	ui.Column().Style(style.Gap(8)).Children(func() {
		demoui.InlineLabel(label)
		ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(body)
	})
}

// metricCardMinWidth is the narrowest a card can be and still show a figure
// like "100%" at MetricSize without truncating it.
const metricCardMinWidth float32 = 124

// metricCards lays out a row of MetricCards for the window's width: all in
// one row where the page has room, two a row on a phone, and one a row when
// two would squeeze the figures. The rows share the page column, so a card
// keeps the width its own row gives it.
func metricCards(cards ...func()) {
	per := len(cards)
	if compact() {
		avail := contentRoom(specimenPad)
		per = 1
		if avail >= 2*metricCardMinWidth+12 {
			per = 2
		}
	}
	if per >= len(cards) {
		ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			for _, card := range cards {
				card()
			}
		})
		return
	}
	ui.Column().Style(style.Gap(12)).Children(func() {
		for start := 0; start < len(cards); start += per {
			end := min(start+per, len(cards))
			ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
				for _, card := range cards[start:end] {
					card()
				}
			})
		}
	})
}

func drawOverview(g *gallery) {
	tk := theme.Of()
	metricCards(
		func() {
			demoui.MetricCard(fmt.Sprint(len(vui.IconNames())), "图标", "内嵌 Lucide 图标", "图标数量", nil)
		},
		func() {
			demoui.MetricCard(fmt.Sprint(g.familyTotal), "控件家族", "从表单到停靠", "", nil)
		},
		func() {
			demoui.MetricCard(fmt.Sprint(g.pageTotal), "画廊页面", "按家族分页", "", nil)
		},
		func() {
			demoui.MetricCard("100%", "Go", "不使用 WebView", "", nil)
		},
	)

	demoui.Section("巡览", "点击左侧导航或按快捷键", func() {
		ui.Column().Style(style.Gap(8)).Children(func() {
			demoui.NoteList(
				"展开左侧的家族，再点选其中的组件；展开状态会保留，也可以一次全部展开或折叠。",
				"库本身只提供令牌、骨架和控件，不带页面和信息架构。",
				"命令面板可以跳到任意组件，也可以折叠导航栏。",
			)
			ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
				demoui.InlineLabel("快捷键")
				vui.Keycap(shortcutLabel())
				vui.Keycap("K")
			})
			vui.Hint("所有控件都可以直接操作；变更只影响本页状态。")
		})
	})

	demoui.Section("消息条", "四种严重程度共享同一套表面", func() {
		ui.Column().Style(style.Gap(8)).Children(func() {
			overviewMessage(vui.ToneInfo, "这是一条信息消息。")
			overviewMessage(vui.ToneSuccess, "保存成功，所有更改已写入。")
			overviewMessage(vui.ToneWarning, "连接较慢，部分内容可能延迟。")
			overviewMessage(vui.ToneError, "同步失败，请检查网络连接。")
		})
	})

	demoui.Section("表面层级", "卡片用填充分层，不靠描边", func() {
		type surface struct {
			name string
			col  style.Color
		}
		surfaces := []surface{
			{"Canvas", tk.Canvas},
			{"Surface", tk.Surface},
			{"SurfaceRaised", tk.SurfaceRaised},
			{"SurfaceOverlay", tk.SurfaceOverlay},
		}
		swatch := func(s surface) {
			ui.Column().Style(style.Grow(1), style.Height(72), style.Padding(12), style.Justify(style.End), style.Radius(tk.RadiusMD), style.Background(s.col)).Children(func() {
				ui.Text(s.name).Style(style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine), style.TextColor(tk.TextSecondary))
			})
		}
		// A name like SurfaceOverlay cannot shrink below its word on one row
		// at phone width, so the swatches pair up instead of pushing the last
		// one past the page edge.
		if compact() {
			ui.Column().Style(style.Gap(12)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
					swatch(surfaces[0])
					swatch(surfaces[1])
				})
				ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
					swatch(surfaces[2])
					swatch(surfaces[3])
				})
			})
			return
		}
		ui.Row().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			for _, surface := range surfaces {
				swatch(surface)
			}
		})
	})
}

func overviewMessage(tone vui.Tone, text string) {
	vui.MessageBar(vui.MessageBarProps{Tone: tone, Radius: theme.Of().RadiusSM, PadX: 12, PadY: 10}, func(fg style.Color) {
		ui.Text(text).Style(style.FontSize(vui.ControlTextSize), style.FixedLineHeight(vui.ControlTextLine), style.TextColor(fg))
	})
}

func drawButtons(g *gallery) {
	tk := theme.Of()
	ui.Column().Style(style.Gap(20)).Children(func() {
		sampleRow("层级", func() {
			vui.PrimaryButton("主要动作")
			vui.SecondaryButton("次要动作")
			vui.GhostButton("幽灵按钮")
			vui.DangerButton("危险动作")
			vui.DangerConfirmButton("确认删除")
		})
		sampleRow("行内与文字", func() {
			vui.SecondaryButton("行动作").Style(style.MinWidth(72))
			vui.PrimaryButton("行主按钮").Style(style.MinWidth(96))
			vui.SmallGhostButton("小号幽灵")
			vui.GhostButtonColor("警告文字", tk.Warning)
			vui.ColumnRule()
			demoui.ReasonLine("禁用时用 ReasonLine 说明原因")
		})
		ui.Column().Style(style.Gap(8)).Children(func() {
			demoui.InlineLabel("状态")
			ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
				vui.DisabledTip("该动作需要先选择项目", func() ui.Element {
					return vui.SecondaryButton("禁用按钮").Disabled(true)
				})
				vui.GhostButton("触发提示").OnClick(func() {
					g.lastAction.Set("按钮点击回调")
				})
				ui.Show(func() bool { return g.lastAction.Get() != "" }, func() {
					ui.Text(func() string { return "最近动作：" + g.lastAction.Get() }).Style(
						style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine),
						style.TextColor(style.Palette.TextMuted))
				})
			})
		})
		sampleRow("尺寸", func() {
			vui.Button("Small", vui.ButtonProps{Size: vui.Small})
			vui.Button("Middle", vui.ButtonProps{Size: vui.Middle})
			vui.Button("Large", vui.ButtonProps{Size: vui.Large})
		})
		sampleRow("变体", func() {
			vui.Button("Primary", vui.ButtonProps{Variant: vui.Primary})
			vui.Button("Dashed", vui.ButtonProps{Variant: vui.Dashed})
			vui.Button("Filled", vui.ButtonProps{Variant: vui.Filled})
			vui.Button("Text", vui.ButtonProps{Variant: vui.Text})
			vui.Button("Link", vui.ButtonProps{Variant: vui.Link})
		})
	})
}

func drawIconButtons(g *gallery) {
	ui.Column().Style(style.Gap(20)).Children(func() {
		sampleRow("表面", func() {
			vui.ActionIcon(vui.Icon("settings"), vui.ActionIconProps{Title: "设置"})
			vui.ActionIcon(vui.Icon("wrench"), vui.ActionIconProps{Variant: vui.ActionIconFilled, Title: "工具"})
			vui.ActionIcon(vui.Icon("rotate-cw"), vui.ActionIconProps{Variant: vui.ActionIconOutlined, Title: "刷新"})
			vui.ActionIcon(vui.Icon("x"), vui.ActionIconProps{Danger: true, Title: "删除"})
		})
		sampleRow("尺寸", func() {
			vui.ActionIcon(vui.Icon("check"), vui.ActionIconProps{Size: vui.Small, Title: "小号"})
			vui.ActionIcon(vui.Icon("check"), vui.ActionIconProps{Size: vui.Middle, Title: "中号"})
			vui.ActionIcon(vui.Icon("check"), vui.ActionIconProps{Size: vui.Large, Title: "大号"})
		})
		sampleRow("页面头", func() {
			vui.IconButton(ui.ButtonBase(), vui.Icon("image"), vui.ActionIconProps{Title: "图片"})
			vui.IconButton(ui.ButtonBase(), vui.Icon("images"), vui.ActionIconProps{Title: "图库"})
		})
	})
}

func drawComboButtons(g *gallery) {
	ui.Column().Style(style.Gap(20)).Children(func() {
		sampleRow("拆分", func() {
			vui.SplitButton("保存", vui.SplitButtonProps{
				Primary: true,
				Items: []vui.MenuItemProps{
					{Label: "另存为…", Shortcut: "Ctrl S"},
					{Label: "导出副本"},
				},
				OnClick:   func() { g.lastAction.Set("保存") },
				OnPick:    func(i int) { g.lastAction.Set([]string{"另存为", "导出副本"}[i]) },
				MoreLabel: "更多保存方式",
			})
		})
		sampleRow("菜单", func() {
			// The checked rows read signals, so the menu is rebuilt when the
			// choice changes.
			ui.Dynamic(func() {
				vui.MenuButton("菜单", g.demoMenuItems(), g.pickMenuItem)
				trigger := vui.Menu(g.menuOpen, g.demoMenuItems(), g.pickMenuItem)
				vui.StyleButton(trigger, "更多操作", vui.ButtonProps{})
			})
		})
		sampleRow("筛选", func() {
			vui.PickerButton("筛选")
			vui.PickerButtonMarked("已修改", true, "有未保存更改")
			vui.PickerButtonMarked("未修改", false, "")
		})
	})
}

// demoMenuItems is the menu the buttons page and the overlays page both show.
// The sort submenu is a radio group: the chosen row is the one g.menuSort
// names, and choosing a row moves the mark to it.
func (g *gallery) demoMenuItems() []vui.MenuItemProps {
	sortBy := func(by string) func() {
		return func() {
			g.menuSort.Set(by)
			g.lastAction.Set("排序：" + by)
		}
	}
	return []vui.MenuItemProps{
		{Label: "新建", Shortcut: "Ctrl N"},
		{Label: "显示侧栏", Checkbox: true, Checked: g.menuChecked.Get()},
		{Separator: true},
		{Label: "排序", Submenu: []vui.MenuItemProps{
			{Label: "按名称", Radio: true, Checked: g.menuSort.Get() == "name", Action: sortBy("name")},
			{Label: "按日期", Radio: true, Checked: g.menuSort.Get() == "date", Action: sortBy("date")},
			{Label: "按大小", Radio: true, Checked: g.menuSort.Get() == "size", Action: sortBy("size")},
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
		g.menuChecked.Update(func(checked bool) bool { return !checked })
		g.lastAction.Set("切换显示侧栏")
	case 3:
		g.lastAction.Set("打开子菜单")
	default:
		g.lastAction.Set(items[i].Label)
	}
}

// commandBarSample labels one command bar variant and gives it the sample's
// accessible name.
func commandBarSample(label string, p vui.CommandBarProps) {
	ui.Column().Style(style.Gap(6)).Children(func() {
		demoui.InlineLabel(label)
		p.Label = "命令栏：" + label
		vui.CommandBar(p)
	})
}

// drawCommandBar shows the three label positions and the secondary menu.
func drawCommandBar(g *gallery) {
	ui.Column().Style(style.Gap(24)).Children(func() {
		// The layout menu's checked rows read a signal, so this bar is rebuilt
		// when the choice changes.
		ui.Dynamic(func() {
			commandBarSample("右标签", vui.CommandBarProps{
				Primary: []vui.CommandBarItem{
					{Label: "保存", Icon: vui.Icon("save"), Action: func() { g.lastAction.Set("保存") }},
					{Label: "撤销", Icon: vui.Icon("rotate-ccw"), Disabled: true,
						DisabledTip: "没有可撤销的动作"},
					{Separator: true},
					{Label: "固定", Icon: vui.Icon("bookmark"), On: g.commandPin, Action: func() {
						if g.commandPin.Get() {
							g.lastAction.Set("已固定")
						} else {
							g.lastAction.Set("已取消固定")
						}
					}},
					{Label: "布局", Icon: vui.Icon("layout-grid"), Menu: []vui.MenuItemProps{
						{Label: "网格", Checkbox: true, Checked: g.commandGrid.Get(), Action: func() {
							g.commandGrid.Set(true)
							g.lastAction.Set("网格布局")
						}},
						{Label: "列表", Checkbox: true, Checked: !g.commandGrid.Get(), Action: func() {
							g.commandGrid.Set(false)
							g.lastAction.Set("列表布局")
						}},
					}},
				},
				Secondary: []vui.MenuItemProps{
					{Label: "设置", Icon: vui.Icon("settings"), Action: func() { g.lastAction.Set("打开设置") }},
					{Label: "关于", Icon: vui.Icon("info"), Action: func() { g.lastAction.Set("关于") }},
				},
				MoreLabel: "更多命令",
			})
		})

		commandBarSample("仅图标", vui.CommandBarProps{
			LabelPosition: vui.CommandLabelCollapsed,
			Primary: []vui.CommandBarItem{
				{Label: "保存", Icon: vui.Icon("save"), Action: func() { g.lastAction.Set("保存") }},
				{Label: "搜索", Icon: vui.Icon("search"), Action: func() { g.lastAction.Set("搜索") }},
				{Label: "分享", Icon: vui.Icon("share-2"), Action: func() { g.lastAction.Set("分享") }},
				{Label: "删除", Icon: vui.Icon("trash-2"), Danger: true, Action: func() { g.lastAction.Set("删除") }},
			},
		})

		commandBarSample("下标签", vui.CommandBarProps{
			LabelPosition: vui.CommandLabelBottom,
			Primary: []vui.CommandBarItem{
				{Label: "保存", Icon: vui.Icon("save"), Action: func() { g.lastAction.Set("保存") }},
				{Label: "撤销", Icon: vui.Icon("rotate-ccw"), Action: func() { g.lastAction.Set("撤销") }},
				{Label: "刷新", Icon: vui.Icon("refresh-cw"), Action: func() { g.lastAction.Set("刷新") }},
			},
		})

		ui.Show(func() bool { return g.lastAction.Get() != "" }, func() {
			ui.Text(func() string { return "最近动作：" + g.lastAction.Get() }).Style(
				style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine),
				style.TextColor(style.Palette.TextMuted))
		})
	})
}

// drawStatusBar shows the band's entry shapes: the two edge groups, icons and
// tones, a spinner, a compact icon row, a long value and a disabled action.
func drawStatusBar(g *gallery) {
	ui.Column().Style(style.Gap(24)).Children(func() {
		statusBarSample("分组、图标与色调", func() {
			vui.StatusBar(vui.StatusBarProps{Label: "状态栏：分组与色调"}, func() {
				vui.StatusLeading(func() {
					vui.StatusItem("就绪", vui.StatusItemProps{Icon: vui.Icon("circle-check")})
					vui.StatusItem("main", vui.StatusItemProps{Icon: vui.Icon("git-branch"), Tooltip: "当前分支"})
					vui.StatusDivider()
					vui.StatusItem("3 个问题", vui.StatusItemProps{
						Icon: vui.Icon("circle-alert"), Tone: vui.ToneWarning, Filled: true,
						OnClick: func() { g.lastAction.Set("查看问题") },
					})
				})
				vui.StatusTrailing(func() {
					vui.StatusItem("同步中", vui.StatusItemProps{Progress: true, Tone: vui.ToneInfo})
					vui.StatusItem("UTF-8", vui.StatusItemProps{})
					vui.StatusItem("Go", vui.StatusItemProps{
						Tone: vui.ToneSuccess, Filled: true,
						OnClick: func() { g.lastAction.Set("Go 语言") },
					})
				})
			})
		})
		statusBarSample("紧凑条目", func() {
			vui.StatusBar(vui.StatusBarProps{Label: "状态栏：紧凑条目"}, func() {
				vui.StatusTrailing(func() {
					vui.StatusItem("分支", vui.StatusItemProps{
						Icon: vui.Icon("git-branch"), Compact: true, Tooltip: "当前分支：main",
						OnClick: func() { g.lastAction.Set("分支") },
					})
					vui.StatusItem("同步", vui.StatusItemProps{
						Icon: vui.Icon("refresh-cw"), Compact: true, Tooltip: "同步",
						OnClick: func() { g.lastAction.Set("同步") },
					})
					vui.StatusItem("网络", vui.StatusItemProps{
						Icon: vui.Icon("wifi"), Compact: true, Tooltip: "网络正常",
						OnClick: func() { g.lastAction.Set("网络") },
					})
				})
			})
		})
		statusBarSample("长文本、禁用与占位", func() {
			vui.StatusBar(vui.StatusBarProps{Label: "状态栏：长文本与禁用"}, func() {
				vui.StatusLeading(func() {
					vui.StatusItem("src/components/statusbar/statusbar.go", vui.StatusItemProps{
						Icon: vui.Icon("file-text"), MaxWidth: 240,
					})
				})
				vui.StatusTrailing(func() {
					vui.StatusItem("UTF-8", vui.StatusItemProps{HideBelow: 700})
					vui.StatusItem("发布", vui.StatusItemProps{
						Icon: vui.Icon("cloud-upload"), Disabled: true, DisabledTip: "没有可发布的版本",
						OnClick: func() { g.lastAction.Set("发布") },
					})
				})
			})
		})
		ui.Show(func() bool { return g.lastAction.Get() != "" }, func() {
			ui.Text(func() string { return "最近动作：" + g.lastAction.Get() }).Style(
				style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine),
				style.TextColor(style.Palette.TextMuted))
		})
	})
}

// statusBarSample puts one band under an inline label.
func statusBarSample(label string, body func()) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
		demoui.InlineLabel(label)
		body()
	})
}

// drawToggleButton shows the toggle button sample.
func drawToggleButton(g *gallery) {
	ui.Column().Style(style.Gap(16)).Children(func() {
		sampleRow("文字开关", func() {
			vui.ToggleButton(g.toggleBold, "加粗", vui.ToggleButtonProps{})
			vui.ToggleButton(g.toggleItalic, "斜体", vui.ToggleButtonProps{})
			vui.ToggleButton(g.toggleWrap, "自动换行", vui.ToggleButtonProps{})
		})
		sampleRow("尺寸与表面", func() {
			vui.ToggleButton(g.toggleBold, "Small", vui.ToggleButtonProps{Size: vui.Small})
			vui.ToggleButton(g.toggleItalic, "Middle", vui.ToggleButtonProps{Size: vui.Middle})
			vui.ToggleButton(g.toggleWrap, "Large", vui.ToggleButtonProps{Size: vui.Large})
			vui.ToggleButton(g.toggleItalic, "Primary", vui.ToggleButtonProps{
				Variant: vui.Filled,
				On:      vui.Primary,
			})
		})
		on := ui.NewMemo(func() int {
			n := 0
			for _, enabled := range []*ui.Signal[bool]{g.toggleBold, g.toggleItalic, g.toggleWrap} {
				if enabled.Get() {
					n++
				}
			}
			return n
		})
		ui.Textf("已开启 %d 项", on).Style(
			style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine), style.TextColor(style.Palette.TextMuted))
	})
}
