package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
)

// pageDef is one screen of the demonstration. draw builds its body under the
// page header; action builds the header's trailing control.
type pageDef struct {
	id, label, title, subtitle, icon string
	draw                             func(*app, *ui.Context)
	action                           func(*app, *ui.Context)
}

// navGroup is a named set of screens in the side pane.
type navGroup struct {
	title string
	pages []pageDef
}

// navGroups is the demo's information architecture. The kit has none (L-004):
// the screens, their order and their icons belong to this program. It is
// assigned in init because a page action may call back into the navigation,
// which would otherwise form an initialization cycle.
var navGroups []navGroup

func init() {
	navGroups = []navGroup{
		{title: "运行", pages: []pageDef{
			{
				id: "overview", label: "总览", title: "装置总览",
				subtitle: "R-101 反应釜单元的工艺流程、现场仪表与当前报警。",
				icon:     "gauge", draw: drawOverviewPage,
				action: func(g *app, c *ui.Context) {
					if vui.SecondaryButton(c, "进入控制").Clicked() {
						g.selectPage("control")
					}
				},
			},
			{
				id: "trends", label: "趋势", title: "过程趋势",
				subtitle: "十五分钟的采样历史；缺线处是坏值，不再伪造连续曲线。",
				icon:     "chart-line", draw: drawTrendsPage,
			},
		}},
		{title: "操作", pages: []pageDef{
			{
				id: "control", label: "控制", title: "回路与设备",
				subtitle: "设定值经一次写回下发，设备确认后才更新读数。",
				icon:     "sliders-horizontal", draw: drawControlPage,
				action: func(g *app, c *ui.Context) {
					if vui.SecondaryButton(c, "查看趋势").Clicked() {
						g.selectPage("trends")
					}
				},
			},
			{
				id: "alarms", label: "报警", title: "报警与事件",
				subtitle: "活动报警可由操作员确认；恢复记录留在事件日志里。",
				icon:     "bell", draw: drawAlarmsPage,
			},
		}},
		{title: "系统", pages: []pageDef{
			{
				id: "diagnostics", label: "诊断", title: "信号与通信",
				subtitle: "测点质量、扫描周期与写回日志；注入故障观察控件的降级表现。",
				icon:     "activity", draw: drawDiagnosticsPage,
			},
			{
				id: "integration", label: "接入", title: "接入说明",
				subtitle: "演示程序如何把仿真适配器接到 bind 契约上。",
				icon:     "code-xml", draw: drawIntegrationPage,
			},
		}},
	}
}

// compactWidth is where the program drops the status bar and stacks the
// instrument row. Every control keeps the size the kit gives it.
const compactWidth float32 = 720

func compact(c *ui.Context) bool {
	w, _ := c.Size()
	return w < compactWidth
}

// app is the demo's state. The kit holds none of it.
type app struct {
	m    *model
	page string

	folded bool
	once   sync.Once

	// Trend page: selected window and point.
	trendWindow int
	trendPoint  pointID

	// Alarm page filter: 0 active, 1 events.
	alarmView int

	// Diagnostics quality injections, keyed by point.
	faults map[pointID]bool

	// Window-level confirmations.
	stopOpen  bool
	resetOpen bool
}

func newApp() *app {
	return &app{
		m:          newModel(),
		page:       "overview",
		trendPoint: pTemp,
		faults:     map[pointID]bool{},
	}
}

func (g *app) selectPage(id string) {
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

func (g *app) currentPage() pageDef {
	for _, group := range navGroups {
		for _, p := range group.pages {
			if p.id == g.page {
				return p
			}
		}
	}
	return navGroups[0].pages[0]
}

// view builds one frame. The scan goroutine wakes it with c.Invalidate after
// each publish, so readings move without polling the interface.
func (g *app) view(c *ui.Context) {
	c.SetTheme(vui.Theme())
	g.once.Do(func() { g.m.SetWake(c.Invalidate) })
	folded := g.folded || compact(c)

	props := vui.ShellProps{
		TitleBar: &vui.TitleBarProps{
			Mark:    vui.Icon("gauge"),
			Title:   "Vleny HMI",
			Context: "R-101 反应釜单元",
			Actions: func() {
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
	vui.Shell(c, props, func() { g.drawPage(c) })
	g.drawOverlays(c)
	vui.ToastViewport(c, vui.ToastViewportProps{CloseLabel: "关闭通知"}).
		Bottom(vui.StatusBarHeight)
}

func (g *app) drawPage(c *ui.Context) {
	p := g.currentPage()
	var action func()
	if p.action != nil {
		action = func() { p.action(g, c) }
	}
	subtitle := p.subtitle
	if compact(c) {
		subtitle = ""
	}
	demoui.PageHeader(c, vui.PageColumnWidth, p.title, subtitle, action)
	c.Key("page:" + p.id)
	demoui.PageColumn(c, func() { p.draw(g, c) })
}

// drawNav builds the side pane. Folded, the group headings go away because the
// rows no longer show their labels.
func (g *app) drawNav(c *ui.Context, folded bool) {
	vui.NavPane(c, &g.page, vui.NavPaneProps{Label: "演示导航", Folded: folded}, func() {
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

// drawToolbar builds the command band: real operators reach the link state
// and the alarm acknowledgement from every screen.
func (g *app) drawToolbar(c *ui.Context) {
	vui.Toolbar(c, vui.ToolbarProps{Label: "操作工具栏"}, func() {
		if vui.TitleBarRoom(c) == 0 && !compact(c) {
			vui.NavFoldButton(c, &g.folded, "折叠导航栏", "展开导航栏")
		}
		online := g.m.Online()
		linkLabel := "断开通信"
		if !online {
			linkLabel = "恢复通信"
		}
		if vui.SecondaryButton(c, linkLabel).Clicked() {
			g.m.SetOnline(!online)
			if online {
				showToast(c, "通信已断开", "读数冻结并标记为坏值，设定值与设备操作被拒绝。", "warning")
			} else {
				showToast(c, "通信已恢复", "轮询重新开始，坏值读数恢复为良好。", "success")
			}
		}
		if n := g.m.UnackedCount(); n > 0 {
			label := fmt.Sprintf("确认报警 (%d)", n)
			if compact(c) {
				label = fmt.Sprintf("确认 (%d)", n)
			}
			if vui.PrimaryButton(c, label).Clicked() {
				g.m.AckAll()
				showToast(c, "报警已确认", fmt.Sprintf("确认了 %d 条未确认报警。", n), "success")
			}
		}
		if compact(c) {
			return
		}
		vui.ColumnRule(c)
		if vui.GhostButton(c, "重置演示").Clicked() {
			g.resetOpen = true
		}
		ui.Box(c).Grow(1)
		vui.Hint(c, "本地仿真 · 扫描 250 ms")
	})
}

func (g *app) drawStatus(c *ui.Context) {
	tk := theme.Of(c)
	online := g.m.Online()
	vui.StatusBar(c, func() {
		label, tip, col := "在线", "PLC 通信正常", tk.Success
		if !online {
			label, tip, col = "通信中断", "点击恢复通信", tk.Error
		}
		vui.StatusItemColor(c, label, tip, col, func() {
			g.m.SetOnline(!online)
		})
		vui.StatusItem(c, "扫描 250 ms", "仿真扫描周期", nil)
		vui.StatusItem(c, fmt.Sprintf("仿真 ×%.0f", simSpeed), "过程时间相对真实时间的倍率", nil)
		bad := 0
		for _, p := range pointMetas {
			if g.m.Reading(p.id).Quality == bind.Bad {
				bad++
			}
		}
		if bad > 0 {
			vui.StatusItemColor(c, fmt.Sprintf("%d 个坏值", bad), "信号质量", tk.Error, nil)
		}
		vui.StatusSpacer(c)
		if n := g.m.UnackedCount(); n > 0 {
			vui.StatusItemColor(c, fmt.Sprintf("%d 条未确认", n), "报警", tk.Warning, func() {
				g.selectPage("alarms")
			})
		} else {
			vui.StatusItem(c, "无未确认报警", "报警", nil)
		}
		vui.StatusItem(c, time.Now().Format("15:04:05"), "当前时间", nil)
	})
}

func (g *app) drawOverlays(c *ui.Context) {
	if vui.Confirm(c, &g.stopOpen, vui.ConfirmProps{
		Title:        "执行紧急停止？",
		Description:  "将切断加热输出并停止出料泵与搅拌器。液位与温度随后仍会变化。",
		ConfirmLabel: "紧急停止",
		CancelLabel:  "取消",
		Danger:       true,
	}) {
		g.m.EmergencyStop()
		showToast(c, "已执行紧急停止", "加热输出归零，出料泵与搅拌器已停止。", "error")
	}
	if vui.Confirm(c, &g.resetOpen, vui.ConfirmProps{
		Title:        "重置演示数据？",
		Description:  "温度、液位、报警历史与写入记录会回到开场状态。",
		ConfirmLabel: "重置",
		CancelLabel:  "取消",
		Danger:       true,
	}) {
		g.m.Reset()
		g.faults = map[pointID]bool{}
		showToast(c, "演示已重置", "过程状态与历史记录回到开场值。", "success")
	}
}

// ---- Shared helpers ----

func showToast(c *ui.Context, title, description, kind string) {
	c.AddToast(ui.Toast{
		Title:       title,
		Description: description,
		Type:        kind,
		Timeout:     4 * time.Second,
	})
}

func inlineLabel(c *ui.Context, text string) ui.Element {
	tk := theme.Of(c)
	return ui.Text(c, text).FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
		TextColor(tk.TextSecondary)
}

func bodyText(c *ui.Context, text string, color ui.Color) ui.Element {
	return ui.Text(c, text).FontSize(vui.BodySize).FixedLineHeight(vui.BodyLine).
		TextColor(color)
}

func qualityColor(tk *theme.Tokens, q bind.Quality) ui.Color {
	switch q {
	case bind.Uncertain:
		return tk.Warning
	case bind.Bad:
		return tk.Error
	}
	return tk.Success
}

func qualityLabel(q bind.Quality) string {
	switch q {
	case bind.Uncertain:
		return "不确定"
	case bind.Bad:
		return "坏值"
	}
	return "良好"
}

func qualityTone(q bind.Quality) vui.Tone {
	switch q {
	case bind.Uncertain:
		return vui.ToneWarning
	case bind.Bad:
		return vui.ToneError
	}
	return vui.ToneSuccess
}

// readingText formats one reading with its engineering decimals.
func readingText(m *model, p pointID) string {
	meta := metaOf(p)
	r := m.Reading(p)
	return fmt.Sprintf("%.*f", meta.decimals, r.Value)
}

func ageText(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	d := time.Since(t)
	switch {
	case d < 2*time.Second:
		return "刚刚"
	case d < time.Minute:
		return fmt.Sprintf("%.0f 秒前", d.Seconds())
	case d < time.Hour:
		return fmt.Sprintf("%.0f 分钟前", d.Minutes())
	}
	return t.Format("15:04")
}

func durationText(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
}
