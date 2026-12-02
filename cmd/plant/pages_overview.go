package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
	"github.com/vleny/vleny-ui/ui/industrial"
)

func drawOverviewPage(g *app, c *ui.Context) {
	active := g.m.ActiveAlarms()
	unacked := g.m.UnackedCount()

	demoui.Section(c, "当前报警", fmt.Sprintf("活动 %d 条 · 未确认 %d 条", len(active), unacked), func() {
		if len(active) == 0 {
			vui.MessageBar(c, vui.MessageBarProps{
				Tone: vui.ToneSuccess, Radius: theme.Of(c).RadiusSM, PadX: 12, PadY: 8, Center: true,
			}, func(fg ui.Color) {
				bodyText(c, "无活动报警，所有工艺参数在正常范围内。", fg)
			})
			return
		}
		industrial.AlarmBanner(c, industrial.AlarmBannerProps{
			Alarms:   active,
			Max:      2,
			AckLabel: "确认",
			OnAck: func(id string) {
				g.m.Ack(id)
			},
			MoreLabel: func(n int) string {
				return fmt.Sprintf("另有 %d 条活动报警，见「报警」页。", n)
			},
			FormatTime: func(t time.Time) string { return t.Format("15:04:05") },
		})
	})

	demoui.Section(c, "工艺流程", "进料 → R-101 反应釜 → P-102 出料泵 → T-103 成品罐", func() {
		ui.Column(c).Gap(10).Children(func() {
			processSchematic(c, g.m)
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
				inlineLabel(c, fmt.Sprintf("进料 %.1f m³/h", g.m.Reading(pFeed).Value))
				inlineLabel(c, fmt.Sprintf("出料 %.1f m³/h", g.m.Reading(pOutlet).Value))
				inlineLabel(c, fmt.Sprintf("温度设定 %.0f °C", g.m.Reading(pTempSP).Value))
				inlineLabel(c, fmt.Sprintf("进料设定 %.1f m³/h", g.m.Reading(pFeedSP).Value))
			})
		})
	})

	demoui.Section(c, "现场仪表", "同一份 bind.Source 同时喂给示意图和仪表；坏值只影响显示，不改数值。", func() {
		instrumentRow(g, c)
	})

	demoui.Section(c, "运行摘要", "本班次的数字与最近事件", func() {
		ui.Column(c).Gap(16).Children(func() {
			metricRow(g, c)
			recentEvents(g, c)
		})
	})
}

// instrumentRow places the process instruments the way an operator panel
// does: analog dials and scales on one line, discrete lamps beside them.
func instrumentRow(g *app, c *ui.Context) {
	tk := theme.Of(c)
	ui.Row(c).FillWidth().Wrap().Gap(30).Padding(18).
		Radius(tk.RadiusLG).Background(tk.SurfaceRaised).
		AlignItems(ui.Start).Children(func() {
		industrial.Gauge(c, industrial.GaugeProps{
			Source: g.m.Tag(pPress), Min: 0, Max: 10, Unit: "MPa",
			Title: "釜内压力", Limits: &industrial.Limits{Hi: 6.6, HiHi: 7.6},
			Format: func(v float64) string { return fmt.Sprintf("%.2f", v) },
			Size:   150,
		})
		industrial.Thermometer(c, industrial.ThermometerProps{
			Source: g.m.Tag(pTemp), Min: 0, Max: 200, Unit: "°C",
			Title: "反应温度", Limits: &industrial.Limits{Hi: 120},
			Format: func(v float64) string { return fmt.Sprintf("%.1f", v) },
		})
		industrial.Tank(c, industrial.TankProps{
			Source: g.m.Tag(pLevel), Min: 0, Max: 100, Unit: "%",
			Title: "反应釜液位", Limits: &industrial.Limits{Hi: 80, HiHi: 92},
			Format: func(v float64) string { return fmt.Sprintf("%.0f", v) },
			Width:  76, Height: 170,
		})
		industrial.Tank(c, industrial.TankProps{
			Source: g.m.Tag(pProduct), Min: 0, Max: 100, Unit: "%",
			Title: "成品罐液位", Limits: &industrial.Limits{Hi: 90},
			Format: func(v float64) string { return fmt.Sprintf("%.0f", v) },
			Width:  76, Height: 170,
		})
		industrial.SevenSegment(c, industrial.SevenSegmentProps{
			Source: g.m.Tag(pFeed), Digits: 4, Decimals: 1, Unit: "m³/h",
			Title: "进料流量", Limits: &industrial.Limits{Hi: 18},
		})
		industrial.SevenSegment(c, industrial.SevenSegmentProps{
			Source: g.m.Tag(pDP), Digits: 3, Decimals: 0, Unit: "kPa",
			Title: "过滤器差压", Limits: &industrial.Limits{Hi: 60},
		})
		pump := g.m.PumpTag().Snapshot()
		agitator := g.m.AgitatorTag().Snapshot()
		link := g.m.Online()
		linkQuality := bind.Good
		if !link {
			linkQuality = bind.Bad
		}
		ui.Column(c).Gap(14).Children(func() {
			lampRow(c, "出料泵 P-102", g.m.PumpTag(), pump, "运行中", "已停止")
			lampRow(c, "搅拌器 M-101", g.m.AgitatorTag(), agitator, "运行中", "已停止")
			lampRow(c, "通信链路", nil, bind.Reading[bool]{Value: link, Quality: linkQuality},
				"在线", "已断开")
		})
	})
}

// lampRow is an LED with its tag name and state word. source keeps the lamp's
// quality semantics; the reading carries the value the caption words use.
func lampRow(c *ui.Context, label string, source bind.Source[bool],
	reading bind.Reading[bool], onText, offText string) {
	tk := theme.Of(c)
	note := offText
	if reading.Value {
		note = onText
	}
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		if source != nil {
			industrial.LED(c, industrial.LEDProps{Source: source, Label: label})
		} else {
			industrial.LED(c, industrial.LEDProps{
				On: reading.Value, Source: literalBool(reading), Label: label,
			})
		}
		ui.Column(c).Gap(1).Children(func() {
			ui.Text(c, label).FontSize(vui.BodySize).FixedLineHeight(vui.BodyLine).
				TextColor(tk.TextPrimary).SingleLine()
			ui.Text(c, note).FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
				TextColor(qualityColor(tk, reading.Quality)).SingleLine()
		})
	})
}

// literalBool adapts a reading to the Source interface for a lamp that has no
// tag behind it, such as the link indicator.
type literalBool bind.Reading[bool]

func (l literalBool) Snapshot() bind.Reading[bool] { return bind.Reading[bool](l) }

func metricRow(g *app, c *ui.Context) {
	unacked := g.m.UnackedCount()
	active := len(g.m.ActiveAlarms())
	writes := len(g.m.WriteLog(0))
	cards := []struct {
		value, label, note string
		onClick            func()
	}{
		{fmt.Sprint(unacked), "未确认报警", fmt.Sprintf("活动 %d 条", active), func() {
			g.selectPage("alarms")
		}},
		{durationText(g.m.Uptime()), "连续运行", "时:分:秒", nil},
		{fmt.Sprint(writes), "写入记录", "最近 30 条", func() {
			g.selectPage("diagnostics")
		}},
		{readingText(g.m, pLevel) + "%", "反应釜液位", "LT-104", func() {
			g.selectPage("trends")
		}},
	}
	draw := func(card struct {
		value, label, note string
		onClick            func()
	}) {
		demoui.MetricCard(c, card.value, card.label, card.note, card.label, card.onClick)
	}
	if compact(c) {
		ui.Column(c).Gap(12).Children(func() {
			ui.Row(c).FillWidth().Gap(12).Children(func() {
				draw(cards[0])
				draw(cards[1])
			})
			ui.Row(c).FillWidth().Gap(12).Children(func() {
				draw(cards[2])
				draw(cards[3])
			})
		})
		return
	}
	ui.Row(c).FillWidth().Gap(12).Children(func() {
		for _, card := range cards {
			draw(card)
		}
	})
}

func recentEvents(g *app, c *ui.Context) {
	tk := theme.Of(c)
	events := g.m.Events(5)
	ui.Column(c).Gap(8).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, "最近事件").FontSize(vui.BodySize).
				FixedLineHeight(vui.BodyLine).FontWeight(vui.FontWeightSemibold).
				TextColor(tk.TextPrimary)
			ui.Box(c).Grow(1)
			if vui.GhostButton(c, "查看全部").Clicked() {
				g.selectPage("alarms")
			}
		})
		if len(events) == 0 {
			vui.Hint(c, "还没有事件记录。")
			return
		}
		for i, e := range events {
			ui.Row(c).Key(fmt.Sprintf("event-%d", i)).FillWidth().Gap(12).
				AlignItems(ui.Center).Children(func() {
				ui.Text(c, e.at.Format("15:04:05")).FontSize(vui.MetaSize).
					FixedLineHeight(vui.MetaLine).TextColor(tk.TextTertiary).
					Width(64).Shrink(0)
				vui.Tag(c, e.kind, vui.TagProps{Variant: vui.TagFilled, Tone: eventTone(e)})
				ui.Text(c, e.title).FontSize(vui.MetaSize).
					FixedLineHeight(vui.MetaLine).TextColor(tk.TextPrimary).
					SingleLine().Grow(1).MinWidth(0)
				ui.Text(c, eventLevelText(e.level)).FontSize(vui.MetaSize).
					FixedLineHeight(vui.MetaLine).TextColor(tk.TextSecondary).Shrink(0)
			})
			if i < len(events)-1 {
				vui.Divider(c)
			}
		}
	})
}

func eventTone(e alarmEvent) vui.Tone {
	if e.kind == "恢复" {
		return vui.ToneSuccess
	}
	if e.kind == "确认" {
		return vui.ToneNeutral
	}
	switch e.level {
	case industrial.AlarmCritical:
		return vui.ToneError
	case industrial.AlarmWarning:
		return vui.ToneWarning
	}
	return vui.ToneInfo
}

func eventLevelText(l industrial.AlarmLevel) string {
	switch l {
	case industrial.AlarmCritical:
		return "严重"
	case industrial.AlarmWarning:
		return "警告"
	}
	return "提示"
}
