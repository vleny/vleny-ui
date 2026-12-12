package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

func drawBreadcrumbBar(g *gallery) {
	path := []string{"项目", "vleny-ui", "ui", "breadcrumb.go"}
	deep := []string{"项目", "vleny-ui", "ui", "cmd", "gallery", "pages_nav.go"}
	pick := func(i int) { g.crumb.Set(i) }
	whole := vui.BreadcrumbBarProps{Label: "文件路径"}
	capped := vui.BreadcrumbBarProps{Label: "折叠后的文件路径", Width: 320, Overflow: "显示上层"}
	if compact() {
		// The phone column is narrower than either path, so both bars cap at
		// the sample's room and fold rather than run past its surface.
		room := contentRoom(specimenPad)
		whole.Width, whole.Overflow = room, "显示上层"
		capped.Width = room
	}
	ui.Column().Style(s.Gap(12)).Children(func() {
		vui.BreadcrumbBar(path, pick, whole)
		ui.Dynamic(func() {
			if g.crumb.Get() >= 0 {
				demoui.NoteLine(fmt.Sprintf("最近点击：第 %d 层", g.crumb.Get()+1))
			} else {
				demoui.NoteLine("点击上层链接；最后一层是当前页，不接收输入。")
			}
		})
		demoui.InlineLabel("宽度受限")
		vui.BreadcrumbBar(deep, pick, capped)
		vui.Hint("Width 放不下时，靠前的层级折进省略号；当前页始终保留。")
	})
}

func drawTabs(g *gallery) {
	labels := []string{"概览", "活动", "设置"}
	files := ui.NewSignalFunc([]string{"概览.md", "活动.md", "设置.md"}, slices.Equal[[]string])
	fileTab := ui.NewSignal(0)
	ui.Column().Style(s.Gap(16)).Children(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			vui.Tabs(g.tab, labels, vui.TabsProps{Disabled: []bool{false, false, true}}).Label("示例标签页")
			ui.Dynamic(func() {
				demoui.NoteLine("当前标签：" + labels[g.tab.Get()])
			})
		})
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Dynamic(func() {
				vui.Tabs(fileTab, files.Get(), vui.TabsProps{
					OnClose: func(i int) {
						files.Set(slices.Delete(slices.Clone(files.Peek()), i, i+1))
					},
					Reorder: func(from, to int) {
						files.Set(ui.MoveItems(files.Peek(), []int{from}, to))
					},
				}).Label("可关闭标签页")
			})
			demoui.NoteLine("点 × 或按 Delete 关闭，拖动标签重排。")
		})
	})
}

func drawCollapsible(g *gallery) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		vui.Collapsible(g.disclosure, vui.CollapsibleProps{
			Label:       "高级设置",
			Description: "展开后显示更多选项",
		}, func() {
			vui.Field(vui.FieldProps{Label: "超时", Description: "秒"}, func() {
				vui.NumberField(g.quantity, 0, 100, 1, vui.NumberFieldProps{Label: "超时", Width: 160})
			})
		})
		vui.Accordion([]vui.AccordionItem{
			{Key: "general", Label: "常规", Body: func() {
				demoui.NoteLine("常规设置：面板高度由基座动画。")
			}},
			{Key: "privacy", Label: "隐私", Body: func() {
				demoui.NoteLine("隐私设置：每个条目独立开合。")
			}},
			{Key: "advanced", Label: "高级", Body: func() {
				demoui.NoteLine("高级设置：nil Open 由库自持状态。")
			}},
		})
	})
}

func drawExpander(g *gallery) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		vui.Expander(g.expander, vui.ExpanderProps{
			Header: "高级设置",
			Icon:   vui.Icon("sliders-horizontal"),
		}, func() {
			ui.Column().Style(s.Gap(8)).Children(func() {
				vui.Field(vui.FieldProps{Label: "超时", Description: "秒"}, func() {
					vui.NumberField(g.quantity, 0, 100, 1, vui.NumberFieldProps{Label: "超时", Width: 160})
				})
				vui.Hint("头部 48 高，内容区四边内缩 16；整行头部都可点击。")
			})
		})
		vui.Expander(g.expanderUp, vui.ExpanderProps{
			Header:    "向上展开",
			Direction: vui.ExpanderUp,
		}, func() {
			demoui.NoteLine("面板出现在头部上方；收起时箭头朝上。")
		})
		vui.Expander(nil, vui.ExpanderProps{Header: "禁用", Disabled: true}, func() {
			demoui.NoteLine("禁用后头部不接受点击与焦点。")
		})
	})
}

func drawTree(g *gallery) {
	tk := theme.Of()
	detail := func() {
		demoui.InlineLabel("当前选择")
		ui.Text(func() string { return treeLabel(g.treeItems(), g.treeSel.Get()) }).
			Style(s.FontSize(vui.BodySize), s.FixedLineHeight(vui.BodyLine), s.TextColor(tk.TextPrimary))
		vui.Hint("箭头展开分支，首字母可以跳转。")
	}
	tree := func() {
		vui.Tree(g.treeItems(), nil, nil, nil).Select(g.treeSel).Expanded(navTreeOpen).Label("文件")
	}
	// A 220-wide detail column beside the tree leaves the rows a sliver
	// at phone width, so the tree takes the page and the choice follows. The
	// size class is read before the build: the page rebuilds when the window
	// crosses compactWidth.
	if compact() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			tree()
			ui.Column().Style(s.Gap(6)).Children(detail)
		})
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(24), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(tree)
		ui.Column().Style(s.Width(220), s.Gap(6)).Children(detail)
	})
}

func drawSideNav(g *gallery) {
	tk := theme.Of()
	ui.Column().Style(s.Gap(12)).Children(func() {
		// A narrow window folds the demo pane whether the user did; the
		// toggle goes away because unfolding it would leave no page. The
		// bench's fold flag folds it on every width.
		if compact() {
			vui.Hint("窄窗下示例侧栏自动折叠为图标轨道。")
		} else {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				vui.NavFoldButton(g.demoFolded, "折叠示例侧栏", "展开示例侧栏")
				demoui.InlineLabel("折叠后是图标轨道，标签变成 tip 与无障碍名。")
			})
		}
		ui.Dynamic(func() {
			folded := g.demoFolded.Get() || g.play.navFolded.Get() || compact()
			width := float32(g.play.navWidthF.Get())
			ui.Row().Style(s.Height(260), s.Width(s.Fill), s.Gap(16), s.Align(s.Stretch)).Children(func() {
				demoPane(g.demoNav, folded, width)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(16), s.Gap(8), s.Radius(tk.RadiusLG), s.Background(tk.SurfaceRaised)).Children(func() {
					ui.Text("内容区").Style(s.FontSize(vui.TitleSize), s.FixedLineHeight(vui.TitleLine), s.TextColor(tk.TextPrimary))
					demoui.NoteLine("侧栏只占自身宽度，内容区与页面结构由程序持有。")
					demoui.NoteLine(fmt.Sprintf("NavAutoFolded() = %v", vui.NavAutoFolded()))
				})
			})
		})
	})
}

// navTreeOpen is the navigation page's open branches. MyGo writes the user's
// folds into this set, which outlives a page build, so a rebuild keeps them.
var navTreeOpen = ui.NewSet[string]("src", "docs")

// treeItems is the file tree on the navigation page. The branches' open state
// is navTreeOpen, passed to the tree as its expanded set.
func (g *gallery) treeItems() []vui.TreeItem {
	return []vui.TreeItem{
		{ID: "src", Label: "src", Icon: "package", Children: []vui.TreeItem{
			{ID: "src-main", Label: "main.go", Icon: "info"},
			{ID: "src-ui", Label: "ui.go", Icon: "info"},
		}},
		{ID: "docs", Label: "docs", Icon: "list-checks", Children: []vui.TreeItem{
			{ID: "docs-readme", Label: "README.md", Icon: "info"},
		}},
		{ID: "assets", Label: "assets", Icon: "images", Children: []vui.TreeItem{
			{ID: "assets-logo", Label: "logo.svg", Icon: "image"},
		}},
		{ID: "readme", Label: "README.md", Icon: "info"},
	}
}

// treeLabel names the row with the ID the tree wrote back, falling back to the
// ID itself when no row has it.
func treeLabel(items []vui.TreeItem, id string) string {
	if label, ok := findTreeLabel(items, id); ok {
		return label
	}
	return id
}

func findTreeLabel(items []vui.TreeItem, id string) (string, bool) {
	for _, item := range items {
		if item.ID == id {
			return item.Label, true
		}
		if label, ok := findTreeLabel(item.Children, id); ok {
			return label, true
		}
	}
	return "", false
}

// demoPane is the navigation pane shown on the navigation page. Its sections,
// items and selected signal are the program's.
func demoPane(selected *ui.Signal[string], folded bool, width float32) {
	groups := []struct {
		title string
		items []struct{ id, label, icon string }
	}{
		{"工作区", []struct{ id, label, icon string }{
			{"home", "主页", "house"},
			{"inbox", "收件箱", "inbox"},
		}},
		{"管理", []struct{ id, label, icon string }{
			{"settings", "设置", "settings"},
			{"about", "关于", "info"},
		}},
	}
	nav := vui.NavPane(selected, vui.NavPaneProps{Label: "示例侧栏", Folded: folded, Width: width})
	nav.Root.Children(func() {
		if folded {
			for _, group := range groups {
				for _, item := range group.items {
					nav.Item(item.id, item.label, vui.NavItemProps{Icon: vui.Icon(item.icon)})
				}
			}
			return
		}
		for _, group := range groups {
			nav.Section(group.title, nil, func() {
				for _, item := range group.items {
					nav.Item(item.id, item.label, vui.NavItemProps{Icon: vui.Icon(item.icon)})
				}
			})
		}
	})
}

func drawDialog(g *gallery) {
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			vui.SecondaryButton("打开对话框").OnClick(func() {
				g.play.dialogOpen.Set(true)
			})
			vui.DangerButton("确认删除").OnClick(func() {
				g.confirmResult.Set("")
				g.confirmOpen.Set(true)
			})
		})
		ui.Dynamic(func() {
			if result := g.confirmResult.Get(); result != "" {
				demoui.NoteLine(result)
			}
		})
	})
}

func drawDrawer(g *gallery) {
	ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
		vui.SecondaryButton("打开抽屉").OnClick(func() {
			g.play.drawerOpen.Set(true)
		})
		vui.Hint("从右侧整块滑入，内侧收圆角。")
	})
}

func drawMenu(g *gallery) {
	tk := theme.Of()
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			vui.MenuButton("菜单", g.demoMenuItems(), g.pickMenuItem)
			trigger := vui.Menu(g.menuOpen, g.demoMenuItems(), g.pickMenuItem)
			vui.StyleButton(trigger, "托管打开状态", vui.ButtonProps{})
		})
		vui.Hint("子菜单里是一组单选行：选中的那一行画圆点，状态由调用方持有。")
		target := ui.Row().Style(s.Height(40), s.Width(s.Fill), s.Padding(0, 12, 0, 12), s.Align(s.Center), s.Radius(tk.RadiusSM), s.Background(tk.SurfaceRaised)).Focusable().Children(func() {
			ui.Text("右键点击这一行，或用 Shift+F10 打开上下文菜单").
				Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextSecondary))
		})
		vui.ContextMenu(target, []vui.MenuItemProps{
			{Label: "复制", Shortcut: "Ctrl C", Action: func() { g.lastAction.Set("上下文菜单：复制") }},
			{Label: "重命名", Action: func() { g.lastAction.Set("上下文菜单：重命名") }},
			{Separator: true},
			{Label: "删除", Danger: true, Action: func() { g.lastAction.Set("上下文菜单：删除") }},
		}, nil)
	})
}

func drawTeachingTip(g *gallery) {
	var anchor ui.Element
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			anchor = vui.SecondaryButton("显示教学提示")
			anchor.OnClick(func() {
				g.tipOpen.Set(!g.tipOpen.Peek())
			})
			vui.Hint("尾部指向这个按钮；点击外部或按 Escape 关闭。")
		})
		ui.Dynamic(func() {
			if action := g.lastAction.Get(); action != "" {
				demoui.NoteLine(action)
			}
		})
	})
	// The tip's copy comes from the bench; reading it in an inner Dynamic
	// keeps typing in the bench from rebuilding the page and taking the
	// inspector's focus with it.
	ui.Dynamic(func() {
		vui.TeachingTip(anchor, g.tipOpen, g.teachingTipProps(), func() {
			ui.Dynamic(func() { demoui.NoteLine(g.play.tipBody.Get()) })
		})
	})
}

// teachingTipProps builds the tip the page and its bench share, so both show
// the bench's current copy, placement and actions. Both sides pass through the
// action, so the state the page reports is the one the tip took.
func (g *gallery) teachingTipProps() vui.TeachingTipProps {
	p := &g.play
	props := vui.TeachingTipProps{
		Title:     p.tipTitle.Get(),
		Subtitle:  p.tipSubtitle.Get(),
		Label:     p.tipTitle.Get(),
		Placement: vui.TeachingTipPlacement(p.tipPlacement.Get()),
		Width:     float32(p.tipWidthF.Get()),
	}
	if p.tipAction.Get() {
		props.ActionLabel = "明白了"
		props.OnAction = func() { g.lastAction.Set("教学提示：明白了") }
	}
	if p.tipClose.Get() {
		props.CloseLabel = "关闭"
		props.CloseTitle = "关闭教学提示"
	}
	return props
}

func drawPopover(g *gallery) {
	g.popoverDemo(g.popoverOpen)
}

// popoverDemo draws one popover anchored in the caller's own block. The page
// and its bench hold separate open flags, as one shared flag would open both
// panels at once; the copy is the bench's on both sides.
func (g *gallery) popoverDemo(open *ui.Signal[bool]) {
	p := &g.play
	tk := theme.Of()
	anchor := vui.SecondaryButton("打开弹出层").Style(s.AlignSelf(s.Start))
	anchor.OnClick(func() {
		open.Set(!open.Peek())
	})
	// The panel's label is the bench's copy; an inner Dynamic keeps an edit
	// in the inspector from rebuilding the page that holds the field.
	ui.Dynamic(func() {
		vui.Popover(anchor, open, vui.PopoverProps{Label: p.popoverText.Get()}, func() {
			ui.Column().Style(s.Width(220), s.Gap(8)).Children(func() {
				ui.Text(func() string { return p.popoverText.Get() }).Style(s.FontSize(vui.TitleSize), s.FixedLineHeight(vui.TitleLine), s.TextColor(tk.TextPrimary))
				ui.Text(func() string { return p.popoverBody.Get() }).
					Style(s.FontSize(vui.ControlTextSize), s.FixedLineHeight(vui.ControlTextLine), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
				ui.Row().Children(func() {
					vui.GhostButton("关闭").OnClick(func() {
						open.Set(false)
					})
				})
			})
		})
	})
}

func drawTooltip(g *gallery) {
	tip := vui.SecondaryButton("悬停查看提示").Style(s.AlignSelf(s.Start))
	vui.Tooltip(tip, "这是一个工具提示")
}

func drawPaletteDemo(g *gallery) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			vui.PrimaryButton("打开命令面板").OnClick(func() {
				g.openPalette()
			})
			vui.SecondaryButton("预填「设置」").OnClick(func() {
				g.openPaletteQuery("设置")
			})
			vui.Hint("也可以按 " + shortcutLabel() + " K。")
		})
		ui.Row().Style(s.Wrap(true), s.Gap(6), s.Align(s.Center)).Children(func() {
			demoui.InlineLabel("键盘")
			vui.Keycap("↑")
			vui.Keycap("↓")
			demoui.InlineLabel("移动")
			vui.Keycap("Enter")
			demoui.InlineLabel("运行")
			vui.Keycap("Esc")
			demoui.InlineLabel("关闭")
		})
		demoui.NoteList(
			"查询、分组与关键字一起参与匹配。",
			"光标由调用方持有，方向键只写自己的信号。",
			"命令表由调用方给出，库不提供页面清单。",
		)
	})
}

func drawToastDemo(g *gallery) {
	c := ui.Current()
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			for _, toast := range []struct{ label, typ, title string }{
				{"信息", "info", "这是一条信息通知"},
				{"成功", "success", "保存成功"},
				{"警告", "warning", "存储空间不足"},
				{"错误", "error", "同步失败"},
			} {
				vui.SecondaryButton(toast.label).OnClick(func() {
					c.AddToast(ui.Toast{
						Title:   toast.title,
						Type:    toast.typ,
						Timeout: 4 * time.Second,
					})
				})
			}
		})
		ui.Dynamic(func() {
			if action := g.lastAction.Get(); action != "" {
				demoui.NoteLine("最近动作：" + action)
			}
		})
	})
}
