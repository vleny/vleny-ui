package main

import (
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
	"github.com/vleny/vleny-ui/ui/industrial"
)

// pageDef is one page of the gallery. draw builds it under the shell; action
// builds the trailing controls of its header.
type pageDef struct {
	id, label, title, subtitle, icon string
	draw                             func(*gallery, *ui.Context)
	action                           func(*gallery, *ui.Context)
}

// navGroup is a named set of pages in the navigation pane.
type navGroup struct {
	title string
	pages []pageDef
}

// navGroups is the gallery's page list. The kit keeps no navigation model
// (L-004), so the program owns the sections, the order and the icons.
var navGroups = []navGroup{
	{title: "基础", pages: []pageDef{
		{
			id: "overview", label: "概览", title: "概览",
			subtitle: "Vleny UI 的组件画廊：按家族分页，所有控件都可以直接操作。",
			icon:     "package", draw: drawOverview,
			action: func(g *gallery, c *ui.Context) {
				if vui.PrimaryButton(c, "打开命令面板").Clicked() {
					g.openPalette()
				}
			},
		},
		{id: "buttons", label: "按钮", title: "按钮", subtitle: "动作的层级、尺寸、图标与组合形态。", icon: "square", draw: drawButtons},
		{id: "icons", label: "图标", title: "图标", subtitle: "内嵌的 Lucide 常用集合，搜索后点击卡片复制代码。", icon: "star", draw: drawIcons},
	}},
	{title: "表单", pages: []pageDef{
		{id: "inputs", label: "文本输入", title: "文本输入", subtitle: "字段、输入框、搜索、数字、令牌与颜色。", icon: "list-checks", draw: drawInputs},
		{id: "choices", label: "选择控件", title: "选择控件", subtitle: "复选框、单选、开关、滑块、胶囊与分段。", icon: "circle-check", draw: drawChoices},
		{id: "pickers", label: "选择器", title: "选择器", subtitle: "下拉、组合、日期、时间与月历。", icon: "settings", draw: drawPickers},
	}},
	{title: "导航与浮层", pages: []pageDef{
		{id: "navigation", label: "导航与展开", title: "导航与展开", subtitle: "标签页、折叠、树与侧栏骨架。", icon: "panel-left-close", draw: drawNavigation},
		{id: "overlays", label: "浮层", title: "浮层与菜单", subtitle: "菜单、弹出层、对话框、抽屉、命令面板与通知。", icon: "info", draw: drawOverlays},
	}},
	{title: "工业与绑定", pages: []pageDef{
		{
			id: "industrial", label: "工业控制", title: "工业控制",
			subtitle: "过程读数、设定值与报警，共用一个可缓存、可写回的绑定。",
			icon:     "gauge", draw: drawIndustrial,
		},
	}},
	{title: "数据与布局", pages: []pageDef{
		{id: "data", label: "数据展示", title: "数据展示", subtitle: "徽标、标签、头像、指标与表格。", icon: "chart-no-axes-column", draw: drawData},
		{id: "status", label: "状态与反馈", title: "状态与反馈", subtitle: "消息条、进度、加载占位与空态。", icon: "circle-alert", draw: drawStatusPage},
		{id: "layout", label: "布局与排版", title: "布局与排版", subtitle: "字体阶梯、令牌、分栏与分隔。", icon: "tags", draw: drawLayout},
		{id: "dock", label: "停靠布局", title: "停靠布局", subtitle: "可拖动的分栏、标签与浮窗，树由调用方持有。", icon: "layout-dashboard", draw: drawDock},
	}},
}

// compactWidth is the window width under which the gallery drops the pieces it
// cannot fit at phone width: the status bar, the toolbar's secondary entries,
// the page header's guidance line and the four-across metric row. It is the
// program's breakpoint, not a kit token: every control keeps the size the kit
// gives it, and the page column wraps what is left.
const compactWidth float32 = 720

// compact reports whether the window is narrow enough to use the compact
// layout. It reads the window size every frame, so a resize reflows at once.
func compact(c *ui.Context) bool {
	w, _ := c.Size()
	return w < compactWidth
}

// gallery is the program's state. The kit holds none of it (L-004): every
// flag below belongs to this demonstration program.
type gallery struct {
	page   string
	folded bool
	// light draws the light palette instead of the dark one.
	light bool

	// Inputs.
	name, email, readonly, bio, search, locked string
	quantity, step                             float64
	tokens                                     []string
	color                                      ui.Color
	date, clock, calendar                      time.Time

	// Choices.
	check, disabledCheck bool
	checks               []string
	radio                string
	sync                 bool
	volume, low, high    float64
	chips                map[string]bool

	// Pickers.
	fruit, combo string

	// Navigation.
	tab, segment                  int
	disclosure                    bool
	treeSrc, treeDocs, treeAssets bool
	treeSel                       string
	demoNav, railNav              string
	demoFolded                    bool

	// Overlays.
	dialogOpen, confirmOpen, drawerOpen bool
	popoverOpen, menuOpen               bool
	menuChecked                         bool
	paletteOpen                         bool
	paletteQuery                        string
	paletteCursor                       int
	confirmResult, lastAction           string

	// Data.
	tags     []string
	table    ui.ListState
	tableRow int

	// Industrial.
	pressure, temperature, level, flow *bind.Tag[float64]
	setpoint                           *bind.Tag[float64]
	pump                               *bind.Tag[bool]
	industrialQuality                  bind.Quality
	industrialTick                     int
	alarms                             []industrial.Alarm

	// Layout.
	splitSize  float32
	iconQuery  string
	dockLayout *vui.DockLayout
}

// newGallery starts the tour at the overview with representative values, so
// every control opens showing something rather than an empty state.
func newGallery() *gallery {
	now := time.Date(2026, time.November, 29, 10, 30, 0, 0, time.Local)
	g := &gallery{
		page:     "overview",
		name:     "Vleny",
		email:    "hello@example.com",
		readonly: "只读内容",
		bio:      "一套基于 MyGo 的 Go 原生界面库。",
		locked:   "由管理员设置",
		quantity: 12,
		step:     3,
		tokens:   []string{"design", "go"},
		color:    ui.Hex("#4F8CFF"),
		date:     now,
		clock:    now,
		calendar: now,

		check:  true,
		checks: []string{"sync"},
		radio:  "daily",
		sync:   true,
		volume: 60,
		low:    20,
		high:   80,
		chips:  map[string]bool{"设计": true, "工程": true},

		combo: "上海",

		tab:      0,
		segment:  1,
		treeSrc:  true,
		treeDocs: true,
		treeSel:  "readme",
		demoNav:  "home",
		railNav:  "home",

		menuChecked: true,

		tags: []string{"设计", "Go", "Fluent"},

		pressure:    bind.Local(4.2),
		temperature: bind.Local(86.0),
		level:       bind.Local(62.0),
		flow:        bind.Local(12.4),
		setpoint:    bind.Local(90.0),
		pump:        bind.Local(true),

		tableRow:   -1,
		splitSize:  240,
		dockLayout: galleryDock(),
	}
	g.alarms = []industrial.Alarm{{
		ID: "startup", Level: industrial.AlarmWarning,
		Title: "过滤器压差偏高", Detail: "建议在下一批次前检查滤芯。",
		At: time.Date(2026, time.November, 29, 10, 12, 0, 0, time.Local),
	}}
	g.table.Selected = &g.tableRow
	return g
}

// selectPage moves to id, or back to the overview when it names no page.
func (g *gallery) selectPage(id string) {
	for _, group := range navGroups {
		for _, p := range group.pages {
			if p.id == id {
				g.page = id
				return
			}
		}
	}
	g.page = navGroups[0].pages[0].id
}

// currentPage returns the page the navigation pane chose.
func (g *gallery) currentPage() pageDef {
	for _, group := range navGroups {
		for _, p := range group.pages {
			if p.id == g.page {
				return p
			}
		}
	}
	return navGroups[0].pages[0]
}

// openPalette starts a command session with a clean query and cursor.
func (g *gallery) openPalette() {
	g.paletteOpen = true
	g.paletteQuery = ""
	g.paletteCursor = 0
}

// palette returns the palette the gallery draws with.
func (g *gallery) palette() theme.Tokens {
	if g.light {
		return theme.Light()
	}
	return theme.Dark()
}

// theme returns the compiled theme for the chosen palette.
func (g *gallery) theme() *ui.Theme {
	if g.light {
		return vui.LightTheme()
	}
	return vui.Theme()
}

// drawThemeToggle switches between the dark and light palettes. The glyph shows
// the palette a click moves to.
func (g *gallery) drawThemeToggle(c *ui.Context) {
	name, tip := "sun", "切换到浅色"
	if g.light {
		name, tip = "moon", "切换到深色"
	}
	if vui.ActionIcon(c, vui.Icon(name), vui.ActionIconProps{Title: tip}).Clicked() {
		g.light = !g.light
	}
}

// view builds one frame: the shell, the chosen page and the window-level
// overlays the page opens.
func (g *gallery) view(c *ui.Context) {
	c.SetTheme(g.theme())
	if c.Shortcut(ui.Cmd, ui.KeyK) {
		g.openPalette()
	}
	// Only the compact layout forces the pane folded: below 720 the page has
	// no room beside it, so the pane stays a rail and offers no unfold. At
	// 720 and wider the pane follows the user's manual choice.
	folded := g.folded || compact(c)
	props := vui.ShellProps{
		TitleBar: &vui.TitleBarProps{
			Mark:    vui.Icon("package"),
			Title:   "Vleny UI",
			Context: "组件画廊",
			Actions: func() {
				g.drawThemeToggle(c)
				if !compact(c) {
					vui.NavFoldButton(c, &g.folded, "折叠导航栏", "展开导航栏")
				}
			},
		},
		Nav:     func() { g.drawNav(c, folded) },
		Toolbar: func() { g.drawToolbar(c) },
	}
	if !compact(c) {
		props.Status = func() { g.drawStatus(c) }
	}
	vui.Shell(c, props, func() {
		g.drawPage(c)
	})
	g.drawOverlays(c)
	// Keep toasts above the status bar rather than over it.
	vui.ToastViewport(c, vui.ToastViewportProps{CloseLabel: "关闭通知"}).
		Bottom(vui.StatusBarHeight)
}

// drawPage builds the header and body of the chosen page.
func (g *gallery) drawPage(c *ui.Context) {
	p := g.currentPage()
	var action func()
	if p.action != nil {
		action = func() { p.action(g, c) }
	}
	subtitle := p.subtitle
	if compact(c) {
		// The guidance line and the primary action cannot share the header
		// at phone width; the action stays because it opens the palette.
		subtitle = ""
	}
	vui.PageHeader(c, vui.PageColumnWidth, p.title, subtitle, action)
	// A key per page gives each one its own scroll element, so switching
	// pages starts at the top instead of inheriting the last offset.
	c.Key("page:" + p.id)
	vui.PageColumn(c, func() {
		p.draw(g, c)
	})
}

// drawNav builds the sidebar. A folded pane is a rail, so it leaves out the
// section headings the rows no longer show (L-012). folded is the effective
// flag: the user's choice or the narrow window's automatic fold.
func (g *gallery) drawNav(c *ui.Context, folded bool) {
	vui.NavPane(c, &g.page, vui.NavPaneProps{Label: "组件导航", Folded: folded}, func() {
		if folded {
			for _, group := range navGroups {
				for _, p := range group.pages {
					vui.NavItem(c, p.id, p.label, vui.NavItemProps{
						Icon: vui.Icon(p.icon), Selected: &g.page, Folded: true,
					})
				}
			}
			return
		}
		for _, group := range navGroups {
			vui.NavSection(c, group.title, nil, func() {
				for _, p := range group.pages {
					vui.NavItem(c, p.id, p.label, vui.NavItemProps{
						Icon: vui.Icon(p.icon), Selected: &g.page,
					})
				}
			})
		}
	})
}

// drawToolbar builds the command band above the page. Its controls stay 32
// high, as the band expects.
func (g *gallery) drawToolbar(c *ui.Context) {
	vui.Toolbar(c, vui.ToolbarProps{Label: "画廊工具栏"}, func() {
		// A browser window has no title bar to hold the fold button, so the
		// toolbar carries it. The compact layout has no room to unfold into,
		// so it offers no toggle.
		if vui.TitleBarRoom(c) == 0 && !compact(c) {
			vui.NavFoldButton(c, &g.folded, "折叠导航栏", "展开导航栏")
		}
		if vui.SecondaryButton(c, "命令面板").Clicked() {
			g.openPalette()
		}
		if compact(c) {
			// Phone width keeps the one action that reaches every page; the
			// other entries would push it out of the band.
			return
		}
		if vui.SecondaryButton(c, "通知").Clicked() {
			c.AddToast(ui.Toast{
				Title:       "已保存",
				Description: "这是一条四秒后关闭的演示通知。",
				Type:        "success",
				Timeout:     4 * time.Second,
			})
		}
		vui.ColumnRule(c)
		if vui.GhostButton(c, "更多").Clicked() {
			g.lastAction = "工具栏的更多动作"
		}
		ui.Box(c).Grow(1)
		vui.Hint(c, g.currentPage().title)
	})
}

// drawStatus builds the bottom band with the current page and the shortcut.
func (g *gallery) drawStatus(c *ui.Context) {
	tk := theme.Of(c)
	vui.StatusBar(c, func() {
		vui.StatusItem(c, "Vleny UI", "组件画廊", nil)
		vui.StatusItem(c, g.currentPage().label, "", nil)
		vui.StatusSpacer(c)
		vui.StatusItem(c, shortcutLabel()+" K", "打开命令面板", nil)
		vui.StatusItemColor(c, "MyGo", "底层框架", tk.Success, nil)
	})
}

// drawOverlays builds every window-level overlay once per frame. Each one
// stays closed until its page sets the flag.
func (g *gallery) drawOverlays(c *ui.Context) {
	vui.Dialog(c, &g.dialogOpen, vui.DialogProps{
		Title:       "编辑名称",
		Description: "对话框演示：按 Escape 或点击遮罩关闭。",
		Width:       vui.DialogWidthForm,
		Footer: func() {
			if vui.SecondaryButton(c, "取消").Clicked() {
				g.dialogOpen = false
			}
			if vui.PrimaryButton(c, "保存").Clicked() {
				g.dialogOpen = false
				g.lastAction = "对话框已保存"
			}
		},
	}, func() {
		vui.DialogSection(c, "字段", func() {
			vui.Field(c, vui.FieldProps{Label: "名称", Description: "显示在标题栏"}, func() {
				vui.Input(c, &g.name, vui.InputProps{Placeholder: "输入名称"})
			})
		})
	})

	if vui.Confirm(c, &g.confirmOpen, vui.ConfirmProps{
		Title:        "删除项目？",
		Description:  "此操作无法撤销。",
		ConfirmLabel: "删除",
		CancelLabel:  "取消",
		Danger:       true,
	}) {
		g.confirmResult = "确认框返回 true：项目已删除。"
	}

	vui.Drawer(c, &g.drawerOpen, vui.DrawerProps{
		Side:        vui.DrawerRight,
		Title:       "检查器",
		Description: "抽屉复用对话框的遮罩、焦点与 Escape。",
		Footer: func() {
			if vui.SecondaryButton(c, "关闭").Clicked() {
				g.drawerOpen = false
			}
		},
	}, func() {
		vui.Field(c, vui.FieldProps{Label: "名称", Description: "抽屉里的表单"}, func() {
			vui.Input(c, &g.name, vui.InputProps{Placeholder: "输入名称"})
		})
		vui.NoteLine(c, "抽屉从右侧滑入，贴边不设圆角。")
		// Push the footer to the panel's bottom edge.
		ui.Box(c).Grow(1)
	})

	if g.paletteOpen {
		vui.CommandPalette(c, &g.paletteOpen, vui.CommandPaletteProps{
			Label:       "命令面板",
			InputLabel:  "搜索命令",
			Placeholder: "输入页面或命令名",
			EmptyText:   "没有匹配的命令",
			Query:       &g.paletteQuery,
			Cursor:      &g.paletteCursor,
			Commands:    g.commands(c),
		}, func(id string) {
			g.runCommand(c, id)
		})
	}
}

// commands lists the pages plus the window actions for the palette. The
// compact layout has no room to unfold into, so it leaves out the toggle.
func (g *gallery) commands(c *ui.Context) []vui.Command {
	var cmds []vui.Command
	for _, group := range navGroups {
		for _, p := range group.pages {
			cmds = append(cmds, vui.Command{
				ID:       "page:" + p.id,
				Label:    p.label,
				Keywords: group.title + " 页面 " + p.title,
				Icon:     vui.Icon(p.icon),
			})
		}
	}
	if !compact(c) {
		cmds = append(cmds, vui.Command{ID: "toggle-nav", Label: "折叠或展开导航栏", Keywords: "侧栏 导航 折叠", Icon: vui.Icon("panel-left-close")})
	}
	return append(cmds,
		vui.Command{ID: "toast", Label: "显示示例通知", Keywords: "通知 toast 消息", Icon: vui.Icon("info")},
	)
}

// runCommand executes a palette row.
func (g *gallery) runCommand(c *ui.Context, id string) {
	switch {
	case strings.HasPrefix(id, "page:"):
		g.selectPage(strings.TrimPrefix(id, "page:"))
	case id == "toggle-nav":
		g.folded = !g.folded
	case id == "toast":
		c.AddToast(ui.Toast{
			Title:       "来自命令面板",
			Description: "命令执行成功。",
			Type:        "success",
			Timeout:     4 * time.Second,
		})
	}
}

// shortcutLabel names the platform's shortcut modifier as users see it.
func shortcutLabel() string {
	if runtime.GOOS == "darwin" {
		return "⌘"
	}
	return "Ctrl"
}

// hexColor writes a token color the way the palette sheet labels it. A
// translucent fill keeps its alpha, since its RGB alone would read as white.
func hexColor(c ui.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}
