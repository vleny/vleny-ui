package main

import (
	"fmt"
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
	pick := func(i int) { g.crumb = i }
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
		if g.crumb >= 0 {
			demoui.NoteLine(fmt.Sprintf("最近点击：第 %d 层", g.crumb+1))
		} else {
			demoui.NoteLine("点击上层链接；最后一层是当前页，不接收输入。")
		}
		demoui.InlineLabel("宽度受限")
		vui.BreadcrumbBar(deep, pick, capped)
		vui.Hint("Width 放不下时，靠前的层级折进省略号；当前页始终保留。")
	})
}

func drawTabs(g *gallery) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		labels := []string{"概览", "活动", "设置"}
		vui.Tabs(&g.tab, labels, vui.TabsProps{Disabled: []bool{false, false, true}}).Label("示例标签页")
		demoui.NoteLine("当前标签：" + labels[g.tab])
	})
}

func drawCollapsible(g *gallery) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		vui.Collapsible(&g.disclosure, vui.CollapsibleProps{
			Label:       "高级设置",
			Description: "展开后显示更多选项",
		}, func() {
			vui.Field(vui.FieldProps{Label: "超时", Description: "秒"}, func() {
				vui.NumberField(&g.quantity, 0, 100, 1, vui.NumberFieldProps{Label: "超时", Width: 160})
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

func drawTree(g *gallery) {
	tk := theme.Of()
	detail := func() {
		demoui.InlineLabel("当前选择")
		// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(treeLabel(g.treeItems(), g.treeSel)).Style(s.FontSize(vui.BodySize), s.FixedLineHeight(vui.BodyLine), s.TextColor(tk.TextPrimary))
		vui.Hint("箭头展开分支，首字母可以跳转。")
	}
	tree := func() {
		vui.Tree(&g.treeSel, g.treeItems(), nil).Label("文件")
	}
	// A 220-wide detail column beside the tree leaves the rows a sliver
	// at phone width, so the tree takes the page and the choice follows.
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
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
		folded := g.demoFolded || g.play.navFolded || compact()
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if compact() {
			vui.Hint("窄窗下示例侧栏自动折叠为图标轨道。")
		} else {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				vui.NavFoldButton(&g.demoFolded, "折叠示例侧栏", "展开示例侧栏")
				demoui.InlineLabel("折叠后是图标轨道，标签变成 tip 与无障碍名。")
			})
		}
		ui.Row().Style(s.Height(260), s.Width(s.Fill), s.Gap(16), s.Align(s.Stretch)).Children(func() {
			demoPane(&g.demoNav, folded, float32(g.play.navWidthF))
			// TODO(mygo 1.0): .Radius(tk.RadiusLG) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(tk.SurfaceRaised) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(16), s.Gap(8), s.Radius(tk.RadiusLG), s.Background(tk.SurfaceRaised)).Children(func() {
				// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("内容区").Style(s.FontSize(vui.TitleSize), s.FixedLineHeight(vui.TitleLine), s.TextColor(tk.TextPrimary))
				demoui.NoteLine("侧栏只占自身宽度，内容区与页面结构由程序持有。")
				demoui.NoteLine(fmt.Sprintf("NavAutoFolded() = %v", vui.NavAutoFolded()))
			})
		})
	})
}

// treeItems is the file tree on the navigation page. It is rebuilt each frame
// so the open branches stay the gallery's own pointers.
func (g *gallery) treeItems() []vui.TreeItem {
	return []vui.TreeItem{
		{ID: "src", Label: "src", Icon: "package", Open: &g.treeSrc, Children: []vui.TreeItem{
			{ID: "src-main", Label: "main.go", Icon: "info"},
			{ID: "src-ui", Label: "ui.go", Icon: "info"},
		}},
		{ID: "docs", Label: "docs", Icon: "list-checks", Open: &g.treeDocs, Children: []vui.TreeItem{
			{ID: "docs-readme", Label: "README.md", Icon: "info"},
		}},
		{ID: "assets", Label: "assets", Icon: "images", Open: &g.treeAssets, Children: []vui.TreeItem{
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
// items and selected pointer are the program's.
func demoPane(selected *string, folded bool, width float32) {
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
	vui.NavPane(selected, vui.NavPaneProps{Label: "示例侧栏", Folded: folded, Width: width}, func() {
		if folded {
			for _, group := range groups {
				for _, item := range group.items {
					vui.NavItem(item.id, item.label, vui.NavItemProps{
						Icon: vui.Icon(item.icon), Selected: selected, Folded: true,
					})
				}
			}
			return
		}
		for _, group := range groups {
			vui.NavSection(group.title, nil, func() {
				for _, item := range group.items {
					vui.NavItem(item.id, item.label, vui.NavItemProps{
						Icon: vui.Icon(item.icon), Selected: selected,
					})
				}
			})
		}
	})
}

func drawDialog(g *gallery) {
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			if vui.SecondaryButton("打开对话框").Clicked() {
				g.play.dialogOpen = true
			}
			if vui.DangerButton("确认删除").Clicked() {
				g.confirmResult = ""
				g.confirmOpen = true
			}
		})
		if g.confirmResult != "" {
			demoui.NoteLine(g.confirmResult)
		}
	})
}

func drawDrawer(g *gallery) {
	ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
		if vui.SecondaryButton("打开抽屉").Clicked() {
			g.play.drawerOpen = true
		}
		vui.Hint("从右侧滑入，贴边不设圆角。")
	})
}

func drawMenu(g *gallery) {
	tk := theme.Of()
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			vui.MenuButton("菜单", g.demoMenuItems(), g.pickMenuItem)
			trigger := vui.Menu(&g.menuOpen, g.demoMenuItems(), g.pickMenuItem)
			vui.StyleButton(trigger, "托管打开状态", vui.ButtonProps{})
		})
		vui.Hint("子菜单里是一组单选行：选中的那一行画圆点，状态由调用方持有。")
		// TODO(mygo 1.0): .Radius(tk.RadiusSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(tk.SurfaceRaised) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		target := ui.Row().Style(s.Height(40), s.Width(s.Fill), s.Padding(0, 12, 0, 12), s.Align(s.Center), s.Radius(tk.RadiusSM), s.Background(tk.SurfaceRaised)).Focusable().Children(func() {
			// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("右键点击这一行，或用 Shift+F10 打开上下文菜单").
				Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextSecondary))
		})
		vui.ContextMenu(target, []vui.MenuItemProps{
			{Label: "复制", Shortcut: "Ctrl C", Action: func() { g.lastAction = "上下文菜单：复制" }},
			{Label: "重命名", Action: func() { g.lastAction = "上下文菜单：重命名" }},
			{Separator: true},
			{Label: "删除", Danger: true, Action: func() { g.lastAction = "上下文菜单：删除" }},
		}, nil)
	})
}

func drawTeachingTip(g *gallery) {
	var anchor ui.Element
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			anchor = vui.SecondaryButton("显示教学提示")
			if anchor.Clicked() {
				g.tipOpen = !g.tipOpen
			}
			vui.Hint("尾部指向这个按钮；点击外部或按 Escape 关闭。")
		})
		if g.lastAction != "" {
			demoui.NoteLine(g.lastAction)
		}
	})
	vui.TeachingTip(anchor, &g.tipOpen, g.teachingTipProps(), func() {
		demoui.NoteLine(g.play.tipBody)
	})
}

// teachingTipProps builds the tip the page and its bench share, so both show
// the bench's current copy, placement and actions. Both sides pass through the
// action, so the state the page reports is the one the tip took.
func (g *gallery) teachingTipProps() vui.TeachingTipProps {
	p := &g.play
	props := vui.TeachingTipProps{
		Title:     p.tipTitle,
		Subtitle:  p.tipSubtitle,
		Label:     p.tipTitle,
		Placement: vui.TeachingTipPlacement(p.tipPlacement),
		Width:     float32(p.tipWidthF),
	}
	if p.tipAction {
		props.ActionLabel = "明白了"
		props.OnAction = func() { g.lastAction = "教学提示：明白了" }
	}
	if p.tipClose {
		props.CloseLabel = "关闭"
		props.CloseTitle = "关闭教学提示"
	}
	return props
}

func drawPopover(g *gallery) {
	g.popoverDemo(&g.popoverOpen)
}

// popoverDemo draws one popover anchored in the caller's own block. The page
// and its bench hold separate open flags, as one shared flag would open both
// panels at once; the copy is the bench's on both sides.
func (g *gallery) popoverDemo(open *bool) {
	p := &g.play
	tk := theme.Of()
	anchor := vui.SecondaryButton("打开弹出层").AlignSelf(s.Start)
	if anchor.Clicked() {
		*open = !*open
	}
	if p.popoverBody == "" {
		p.popoverBody = "点击外部或按 Escape 关闭。"
	}
	vui.Popover(anchor, open, vui.PopoverProps{Label: p.popoverText}, func() {
		ui.Column().Style(s.Width(220), s.Gap(8)).Children(func() {
			// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(p.popoverText).Style(s.FontSize(vui.TitleSize), s.FixedLineHeight(vui.TitleLine), s.TextColor(tk.TextPrimary))
			demoui.NoteLine(p.popoverBody)
			ui.Row().Children(func() {
				if vui.GhostButton("关闭").Clicked() {
					*open = false
				}
			})
		})
	})
}

func drawTooltip(g *gallery) {
	tip := vui.SecondaryButton("悬停查看提示").AlignSelf(s.Start)
	vui.Tooltip(tip, "这是一个工具提示")
}

func drawPaletteDemo(g *gallery) {
	ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
		if vui.PrimaryButton("打开命令面板").Clicked() {
			g.openPalette()
		}
		vui.Hint("也可以按 " + shortcutLabel() + " K。")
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
				if vui.SecondaryButton(toast.label).Clicked() {
					c.AddToast(ui.Toast{
						Title:   toast.title,
						Type:    toast.typ,
						Timeout: 4 * time.Second,
					})
				}
			}
		})
		if g.lastAction != "" {
			demoui.NoteLine("最近动作：" + g.lastAction)
		}
	})
}
