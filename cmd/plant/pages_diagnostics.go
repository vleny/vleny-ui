package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
)

func drawDiagnosticsPage(g *app, c *ui.Context) {
	online := g.m.Online()
	bad := 0
	for _, p := range pointMetas {
		if g.m.Reading(p.id).Quality == bind.Bad {
			bad++
		}
	}
	scans := g.m.Scans()
	writes := len(g.m.WriteLog(0))

	cards := []struct {
		value, label, note string
	}{
		{"250 ms", "扫描周期", "仿真轮询"},
		{fmt.Sprint(len(pointMetas)), "模拟量测点", "含两个设定值"},
		{fmt.Sprint(bad), "坏值测点", "当前质量"},
		{fmt.Sprint(writes), "写入记录", fmt.Sprintf("已完成 %d 次扫描", scans)},
	}
	if compact(c) {
		ui.Column(c).Gap(12).Children(func() {
			ui.Row(c).FillWidth().Gap(12).Children(func() {
				demoui.MetricCard(c, cards[0].value, cards[0].label, cards[0].note, cards[0].label, nil)
				demoui.MetricCard(c, cards[1].value, cards[1].label, cards[1].note, cards[1].label, nil)
			})
			ui.Row(c).FillWidth().Gap(12).Children(func() {
				demoui.MetricCard(c, cards[2].value, cards[2].label, cards[2].note, cards[2].label, nil)
				demoui.MetricCard(c, cards[3].value, cards[3].label, cards[3].note, cards[3].label, nil)
			})
		})
	} else {
		ui.Row(c).FillWidth().Gap(12).Children(func() {
			for _, card := range cards {
				demoui.MetricCard(c, card.value, card.label, card.note, card.label, nil)
			}
		})
	}

	demoui.Section(c, "通信链路", "断开后读数冻结、质量变坏；写回被拒绝并记录原因。", func() {
		ui.Column(c).Gap(12).Children(func() {
			if online {
				messageBar(c, vui.ToneSuccess, "通信正常",
					"仿真适配器每 250 ms 发布一次读数；设定值写回约 700 ms 后被确认。")
			} else {
				messageBar(c, vui.ToneError, "通信中断",
					"过程已冻结；停泵、改设定值与确认之外的设备操作都会被拒绝。")
			}
			ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
				label := "断开通信"
				if !online {
					label = "恢复通信"
				}
				if vui.SecondaryButton(c, label).Clicked() {
					g.m.SetOnline(!online)
					if online {
						showToast(c, "通信已断开", "所有测点重新发布为坏值，数值冻结。", "warning")
					} else {
						showToast(c, "通信已恢复", "轮询继续，质量回到良好。", "success")
					}
				}
				demoui.InlineLabel(c, "写入次数与质量变化都会进入写回日志。")
			})
		})
	})

	demoui.Section(c, "信号注入", "质量不是平均：坏值会置灰控件并标出状态点，不会伪造读数。", func() {
		ui.Column(c).Gap(12).Children(func() {
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				faultChip(g, c, "压力坏值", pPress, bind.Bad)
				faultChip(g, c, "温度坏值", pTemp, bind.Bad)
				faultChip(g, c, "液位不确定", pLevel, bind.Uncertain)
				faultChip(g, c, "进料坏值", pFeed, bind.Bad)
				faultChip(g, c, "差压坏值", pDP, bind.Bad)
				if vui.GhostButton(c, "全部清除").Clicked() {
					for _, p := range pointMetas {
						g.m.SetFault(p.id, bind.Good)
					}
					showToast(c, "信号已恢复正常", "所有注入的质量故障已清除。", "success")
				}
			})
			vui.Hint(c, "注入只改缓存的读数质量；工艺值与物理过程继续运行。")
		})
	})

	demoui.Section(c, "测点表", "地址是演示用的点位名；真实系统由适配器映射 OPC UA 或 Modbus 地址。", func() {
		pointTable(g, c)
	})

	demoui.Section(c, "写入记录", "下发与确认分开记录，能看清一次写回是否真正到达设备。", func() {
		writeTable(g, c, 12)
	})

	demoui.Section(c, "重置", "把过程状态、质量注入、报警与日志恢复到开场值。", func() {
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			if vui.DangerButton(c, "重置演示数据…").Clicked() {
				g.resetOpen = true
			}
			vui.Hint(c, "重置会重新生成十五分钟的历史，趋势页从开场波形开始。")
		})
	})
}

func messageBar(c *ui.Context, tone vui.Tone, title, detail string) {
	tk := theme.Of(c)
	vui.MessageBar(c, vui.MessageBarProps{
		Tone: tone, Radius: tk.RadiusSM, PadX: 12, PadY: 8, Center: true,
	}, func(fg ui.Color) {
		ui.Column(c).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(vui.BodySize).FixedLineHeight(vui.BodyLine).
				FontWeight(vui.FontWeightSemibold).TextColor(fg)
			ui.Text(c, detail).FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
				TextColor(tk.TextSecondary).MaxLines(2)
		})
	})
}

func faultChip(g *app, c *ui.Context, label string, p pointID, q bind.Quality) {
	tk := theme.Of(c)
	active := g.m.Fault(p) == q
	dot := tk.Error
	if q == bind.Uncertain {
		dot = tk.Warning
	}
	vui.Chip(c, label, vui.ChipProps{
		Selected: active,
		DotColor: dot,
		OnClick: func() {
			if active {
				g.m.SetFault(p, bind.Good)
				return
			}
			g.m.SetFault(p, q)
		},
	})
}

type diagRow struct {
	label string
	addr  string
	value string
	q     bind.Quality
	at    time.Time
}

func pointTable(g *app, c *ui.Context) {
	tk := theme.Of(c)
	rows := make([]diagRow, 0, len(pointMetas)+2)
	for _, p := range pointMetas {
		r := g.m.Reading(p.id)
		rows = append(rows, diagRow{
			label: p.label,
			addr:  string(p.id),
			value: fmt.Sprintf("%.*f %s", p.decimals, r.Value, p.unit),
			q:     r.Quality,
			at:    r.At,
		})
	}
	pump := g.m.PumpTag().Snapshot()
	agitator := g.m.AgitatorTag().Snapshot()
	rows = append(rows,
		diagRow{"出料泵运行", "P-102.RUN", runText(pump.Value), pump.Quality, pump.At},
		diagRow{"搅拌器运行", "M-101.RUN", runText(agitator.Value), agitator.Quality, agitator.At},
	)

	var cols []vui.TableCol
	if compact(c) {
		cols = []vui.TableCol{
			{Title: "测点"},
			{Title: "数值", Width: 100},
			{Title: "质量", Width: 64},
			{Title: "更新", Width: 64},
		}
	} else {
		cols = []vui.TableCol{
			{Title: "测点"},
			{Title: "地址", Width: 120},
			{Title: "数值", Width: 100},
			{Title: "质量", Width: 64},
			{Title: "更新", Width: 76},
		}
	}
	vui.TableHeader(c, cols)
	for i, r := range rows {
		vui.TableRow(c, "point-"+r.addr, cols, i == len(rows)-1, func(col int) {
			if compact(c) {
				switch col {
				case 0:
					vui.TableCell(c, cols[col], r.label, tk.TextPrimary)
				case 1:
					vui.TableCell(c, cols[col], r.value, qualityInk(tk, r.q))
				case 2:
					vui.TableCell(c, cols[col], qualityLabel(r.q), qualityColor(tk, r.q))
				default:
					vui.TableCell(c, cols[col], ageText(r.at), tk.TextTertiary)
				}
				return
			}
			switch col {
			case 0:
				vui.TableCell(c, cols[col], r.label, tk.TextPrimary)
			case 1:
				vui.TableCell(c, cols[col], r.addr, tk.TextTertiary)
			case 2:
				vui.TableCell(c, cols[col], r.value, qualityInk(tk, r.q))
			case 3:
				vui.TableCell(c, cols[col], qualityLabel(r.q), qualityColor(tk, r.q))
			default:
				vui.TableCell(c, cols[col], ageText(r.at), tk.TextTertiary)
			}
		})
	}
}
