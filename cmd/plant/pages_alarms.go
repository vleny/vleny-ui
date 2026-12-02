package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/industrial"
)

func drawAlarmsPage(g *app, c *ui.Context) {
	tk := theme.Of(c)
	active := g.m.ActiveAlarms()
	unacked := g.m.UnackedCount()

	ui.Row(c).FillWidth().Gap(12).Children(func() {
		demoui.MetricCard(c, fmt.Sprint(unacked), "未确认", "需要操作员处理", "未确认报警", nil)
		demoui.MetricCard(c, fmt.Sprint(len(active)), "活动报警", "确认后仍留在列表", "活动报警", nil)
		demoui.MetricCard(c, fmt.Sprint(len(g.m.Events(0))), "事件记录", "发生、恢复与确认", "事件记录", nil)
	})

	demoui.Section(c, "活动报警", "按严重程度排序；确认只移除横幅，不掩盖仍在发生的条件。", func() {
		ui.Column(c).Gap(12).Children(func() {
			if len(active) == 0 {
				ui.Column(c).Height(180).FillWidth().Radius(tk.RadiusLG).
					Background(tk.SurfaceRaised).Children(func() {
					vui.Empty(c, vui.EmptyProps{
						Icon:        "shield-check",
						Title:       "没有活动报警",
						Description: "所有测点都在正常范围内，事件记录里保留已恢复的条目。",
					})
				})
			} else {
				alarmTable(g, c, active)
			}
			ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				ack := vui.PrimaryButton(c, "全部确认")
				ack.Disabled(unacked == 0)
				if ack.Clicked() && unacked > 0 {
					n := g.m.AckAll()
					showToast(c, "报警已确认", fmt.Sprintf("确认了 %d 条未确认报警。", n), "success")
				}
				if vui.SecondaryButton(c, "模拟过滤器差压").Clicked() {
					g.m.RaiseFilterTest()
					showToast(c, "已注入报警条件", "过滤器差压被推入报警带，约 15 秒后自动恢复。", "warning")
				}
				if vui.GhostButton(c, "制造高液位").Clicked() {
					if err := g.m.SetPump(false); err != nil {
						showToast(c, "操作被拒绝", err.Error(), "error")
					} else {
						showToast(c, "出料泵已停止", "液位将继续上升，稍后触发高液位报警。", "warning")
					}
				}
			})
		})
	})

	demoui.Section(c, "事件记录", "发生、恢复与确认都留痕；最多保留八十条。", func() {
		eventTable(g, c, 14)
	})

	demoui.Section(c, "报警规则", "演示程序自己的规则引擎，不在库内。", func() {
		ui.Column(c).MaxWidth(720).Gap(6).Children(func() {
			demoui.NoteList(c,
				"每条报警有独立的触发值与恢复值；回差避免数值贴着阈值反复鸣叫。",
				"报警恢复后离开活动列表，但已确认标记保留在事件记录里。",
				"通信中断与信号坏值是独立的报警源：前者冻结全部读数，后者只降级对应测点。",
				"联锁、报警历史、确认权限与抑制策略属于应用；本库只提供横幅控件。",
			)
		})
	})
}

func alarmTable(g *app, c *ui.Context, active []industrial.Alarm) {
	tk := theme.Of(c)
	var cols []vui.TableCol
	if compact(c) {
		cols = []vui.TableCol{
			{Title: "级别", Width: 52},
			{Title: "时间", Width: 64},
			{Title: "说明"},
			{Title: "", Width: 56},
		}
	} else {
		cols = []vui.TableCol{
			{Title: "级别", Width: 56},
			{Title: "时间", Width: 76},
			{Title: "来源", Width: 92},
			{Title: "说明"},
			{Title: "状态", Width: 64},
			{Title: "", Width: 64},
		}
	}
	vui.TableHeader(c, cols)
	for i, a := range active {
		vui.TableRow(c, "alarm-"+a.ID, cols, i == len(active)-1, func(col int) {
			if compact(c) {
				switch col {
				case 0:
					vui.TableCell(c, cols[col], alarmLevelText(a.Level), alarmLevelColor(tk, a.Level))
				case 1:
					vui.TableCell(c, cols[col], a.At.Format("15:04"), tk.TextTertiary)
				case 2:
					vui.TableCell(c, cols[col], a.Title, tk.TextPrimary)
				default:
					ackCell(c, g, cols[col], a)
				}
				return
			}
			switch col {
			case 0:
				vui.TableCell(c, cols[col], alarmLevelText(a.Level), alarmLevelColor(tk, a.Level))
			case 1:
				vui.TableCell(c, cols[col], a.At.Format("15:04:05"), tk.TextTertiary)
			case 2:
				vui.TableCell(c, cols[col], g.m.SourceOf(a.ID), tk.TextSecondary)
			case 3:
				vui.TableCell(c, cols[col], a.Title, tk.TextPrimary)
			case 4:
				state := "未确认"
				color := tk.Warning
				if a.Acked {
					state, color = "已确认", tk.TextSecondary
				}
				vui.TableCell(c, cols[col], state, color)
			default:
				ackCell(c, g, cols[col], a)
			}
		})
	}
}

func ackCell(c *ui.Context, g *app, col vui.TableCol, a industrial.Alarm) {
	if a.Acked {
		vui.TableCell(c, col, "—", theme.Of(c).TextTertiary)
		return
	}
	btn := vui.SmallGhostButton(c, "确认")
	btn.Width(col.Width)
	if btn.Clicked() {
		g.m.Ack(a.ID)
	}
}

func eventTable(g *app, c *ui.Context, limit int) {
	tk := theme.Of(c)
	events := g.m.Events(limit)
	cols := []vui.TableCol{
		{Title: "时间", Width: 76},
		{Title: "事件", Width: 64},
		{Title: "说明"},
		{Title: "级别", Width: 56},
	}
	vui.TableHeader(c, cols)
	if len(events) == 0 {
		vui.Hint(c, "还没有事件。")
		return
	}
	for i, e := range events {
		kindColor := tk.TextSecondary
		switch e.kind {
		case "发生":
			kindColor = alarmLevelColor(tk, e.level)
		case "恢复":
			kindColor = tk.Success
		}
		vui.TableRow(c, fmt.Sprintf("event-%d-%d", i, e.at.UnixNano()), cols,
			i == len(events)-1, func(col int) {
				switch col {
				case 0:
					vui.TableCell(c, cols[col], e.at.Format("15:04:05"), tk.TextTertiary)
				case 1:
					vui.TableCell(c, cols[col], e.kind, kindColor)
				case 2:
					vui.TableCell(c, cols[col], e.title, tk.TextPrimary)
				default:
					vui.TableCell(c, cols[col], eventLevelText(e.level),
						alarmLevelColor(tk, e.level))
				}
			})
	}
}

func alarmLevelText(l industrial.AlarmLevel) string {
	switch l {
	case industrial.AlarmCritical:
		return "严重"
	case industrial.AlarmWarning:
		return "警告"
	}
	return "提示"
}

func alarmLevelColor(tk *theme.Tokens, l industrial.AlarmLevel) ui.Color {
	switch l {
	case industrial.AlarmCritical:
		return tk.Error
	case industrial.AlarmWarning:
		return tk.Warning
	}
	return tk.Info
}
