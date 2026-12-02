package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
	"github.com/vleny/vleny-ui/ui/industrial"
)

func drawControlPage(g *app, c *ui.Context) {
	tk := theme.Of(c)
	online := g.m.Online()

	demoui.Section(c, "回路设定", "拖动或方向键修改，释放时写回一次；设备确认后读数才更新。", func() {
		ui.Row(c).FillWidth().Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			loopCard(g, c, loopSpec{
				point: pTempSP,
				pv:    pTemp,
				title: "TIC-102 · 温度回路",
				knob:  "温度设定",
				min:   60, max: 160, step: 2,
				unit:       "°C",
				knobUnit:   "°C",
				format:     func(v float64) string { return fmt.Sprintf("%.0f", v) },
				disabled:   !online,
				extraLabel: "加热输出",
				extraPoint: pHeater,
			})
			loopCard(g, c, loopSpec{
				point: pFeedSP,
				pv:    pFeed,
				title: "FIC-101 · 进料回路",
				knob:  "进料设定",
				min:   0, max: 20, step: 0.5,
				unit:       "m³/h",
				knobUnit:   "",
				format:     func(v float64) string { return fmt.Sprintf("%.1f", v) },
				disabled:   !online,
				extraLabel: "出料流量",
				extraPoint: pOutlet,
			})
		})
	})

	demoui.Section(c, "运行方式", "自动时由温度设定推算加热输出；手动时由操作员直接给定。", func() {
		ui.Column(c).Gap(12).Children(func() {
			mode := 0
			if !g.m.Auto() {
				mode = 1
			}
			ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
				vui.Segmented(c, &mode, []string{"自动", "手动"}).Disabled(!online)
				if online && (mode == 0) != g.m.Auto() {
					g.m.SetAuto(mode == 0)
					showToast(c, "运行方式已切换", modeLabel(mode == 0), "info")
				}
				demoui.InlineLabel(c, "切换会写入操作记录。")
			})
			if !online {
				vui.Hint(c, "通信中断：运行方式与手动输出只读，恢复后重新可用。")
			}
			heater := g.m.Reading(pHeater)
			if g.m.Auto() {
				ui.Column(c).Gap(6).MaxWidth(520).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
						demoui.InlineLabel(c, "加热输出")
						ui.Box(c).Grow(1)
						ui.Text(c, fmt.Sprintf("%.0f%%", heater.Value)).
							FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
							TextColor(qualityInk(tk, heater.Quality))
					})
					vui.Progress(c, float32(heater.Value/100), vui.ProgressProps{}).
						Label("加热输出")
					vui.Hint(c, "自动回路按偏差调整输出；纯比例控制有静差，设定 90 °C 时稳态约 92 °C。")
				})
				return
			}
			manual := g.m.HeaterManual()
			ui.Column(c).Gap(8).MaxWidth(520).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					demoui.InlineLabel(c, "手动加热输出")
					ui.Box(c).Grow(1)
					ui.Text(c, fmt.Sprintf("%.0f%%", manual)).
						FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
						TextColor(tk.TextPrimary)
				})
				vui.Slider(c, &manual, 0, 100, vui.SliderProps{Step: 5}).
					Label("手动加热输出").
					Disabled(!online)
				if online && manual != g.m.HeaterManual() {
					g.m.SetHeater(manual)
				}
				vui.Hint(c, "手动输出不会被自动回路覆盖；切回自动后由控制器重新接管。")
			})
		})
	})

	demoui.Section(c, "设备启停", "开关直接写状态；联锁与通信状态决定它是否可用。", func() {
		ui.Row(c).FillWidth().Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
			equipmentCard(c, equipmentSpec{
				title:       "P-102 · 出料泵",
				description: "停止后反应釜液位会上升，可能触发高液位报警。",
				tag:         g.m.PumpTag(),
				on:          g.m.Pump(),
				disabled:    !online,
				tip:         "通信中断时无法操作出料泵",
				toggle: func(on bool) {
					if err := g.m.SetPump(on); err != nil {
						showToast(c, "操作被拒绝", err.Error(), "error")
					}
				},
			})
			locked := g.m.AgitatorLocked()
			equipmentCard(c, equipmentSpec{
				title:       "M-101 · 搅拌器",
				description: "温度高于 112 °C 时高温联锁禁止停止搅拌器。",
				tag:         g.m.AgitatorTag(),
				on:          g.m.AgitatorTag().Snapshot().Value,
				disabled:    !online || locked,
				tip:         interlockTip(online, locked),
				badge:       interlockBadge(locked),
				toggle: func(on bool) {
					if err := g.m.SetAgitator(on); err != nil {
						showToast(c, "操作被拒绝", err.Error(), "error")
					}
				},
			})
			emergencyCard(c, g)
		})
	})

	demoui.Section(c, "操作记录", "每次写回都留一条记录；读写都在这里可追溯。", func() {
		writeTable(g, c, 8)
	})
}

type loopSpec struct {
	point      pointID
	pv         pointID
	extraLabel string
	extraPoint pointID
	title      string
	knob       string
	unit       string
	knobUnit   string
	min, max   float64
	step       float64
	format     func(float64) string
	disabled   bool
}

// loopCard pairs a writable knob with the loop's measured value and the last
// write result, the way a faceplate groups a controller.
func loopCard(g *app, c *ui.Context, s loopSpec) {
	tk := theme.Of(c)
	pv := g.m.Reading(s.pv)
	sp := g.m.Reading(s.point)
	extra := g.m.Reading(s.extraPoint)
	dev := pv.Value - sp.Value
	write, hasWrite := lastWriteFor(g, s.point)

	ui.Column(c).Width(316).Padding(16).Gap(12).
		Radius(tk.RadiusLG).Background(tk.SurfaceRaised).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, s.title).FontSize(vui.BodySize).FixedLineHeight(vui.BodyLine).
				FontWeight(vui.FontWeightSemibold).TextColor(tk.TextPrimary)
			ui.Box(c).Grow(1)
			vui.Badge(c, qualityLabel(pv.Quality), vui.BadgeProps{Tone: qualityTone(pv.Quality)})
		})
		ui.Row(c).FillWidth().Gap(20).AlignItems(ui.Start).Children(func() {
			industrial.Knob(c, industrial.KnobProps{
				Bind:     g.m.Tag(s.point),
				Min:      s.min,
				Max:      s.max,
				Step:     s.step,
				Unit:     s.knobUnit,
				Title:    s.knob,
				Format:   s.format,
				Disabled: s.disabled,
			})
			ui.Column(c).Grow(1).Gap(6).Children(func() {
				demoui.InlineLabel(c, "测量值")
				ui.Text(c, fmt.Sprintf("%s %s", s.format(pv.Value), s.unit)).
					FontSize(vui.TitleSize).FixedLineHeight(vui.TitleLine).
					FontWeight(vui.FontWeightSemibold).
					TextColor(qualityInk(tk, pv.Quality)).SingleLine()
				demoui.InlineLabel(c, "设定值 "+s.format(sp.Value)+" "+s.unit)
				demoui.InlineLabel(c, fmt.Sprintf("偏差 %+.1f %s", dev, s.unit))
				vui.Divider(c)
				demoui.InlineLabel(c, fmt.Sprintf("%s %.*f %s", s.extraLabel, metaOf(s.extraPoint).decimals, extra.Value, metaOf(s.extraPoint).unit))
				if hasWrite {
					ui.Text(c, write.result).FontSize(vui.MetaSize).
						FixedLineHeight(vui.MetaLine).TextColor(writeColor(tk, write.ok)).
						SingleLine()
				}
			})
		})
		if s.disabled {
			ui.Text(c, "通信中断：设定值只读。").
				FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
				TextColor(tk.TextSecondary)
		}
	})
}

type equipmentSpec struct {
	title, description, tip, badge string
	tag                            bind.Source[bool]
	on                             bool
	disabled                       bool
	toggle                         func(bool)
}

func equipmentCard(c *ui.Context, s equipmentSpec) {
	tk := theme.Of(c)
	quality := bind.Good
	if s.tag != nil {
		quality = s.tag.Snapshot().Quality
	}
	on := s.on
	ui.Column(c).Width(208).Padding(16).Gap(10).
		Radius(tk.RadiusLG).Background(tk.SurfaceRaised).Children(func() {
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			industrial.LED(c, industrial.LEDProps{Source: s.tag, On: on, Label: s.title})
			ui.Text(c, s.title).FontSize(vui.BodySize).FixedLineHeight(vui.BodyLine).
				FontWeight(vui.FontWeightSemibold).TextColor(tk.TextPrimary).Grow(1).MinWidth(0)
			if s.badge != "" {
				vui.Badge(c, s.badge, vui.BadgeProps{Tone: vui.ToneWarning})
			}
		})
		ui.Text(c, s.description).FontSize(vui.MetaSize).
			FixedLineHeight(vui.MetaLine).TextColor(tk.TextSecondary).MaxLines(2)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, stateWord(on)).FontSize(vui.MetaSize).
				FixedLineHeight(vui.MetaLine).TextColor(qualityColor(tk, quality))
			ui.Box(c).Grow(1)
			next := on
			control := vui.Switch(c, &next).Label(s.title)
			control.Disabled(s.disabled)
			if next != on && !s.disabled {
				s.toggle(next)
			}
		})
		if s.disabled && s.tip != "" {
			vui.Hint(c, s.tip)
		}
	})
}

func emergencyCard(c *ui.Context, g *app) {
	tk := theme.Of(c)
	ui.Column(c).Width(208).Padding(16).Gap(10).
		Radius(tk.RadiusLG).Background(tk.SurfaceRaised).Children(func() {
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			vui.Lucide(c, "octagon-alert", 16, tk.Error)
			ui.Text(c, "安全动作").FontSize(vui.BodySize).
				FixedLineHeight(vui.BodyLine).FontWeight(vui.FontWeightSemibold).
				TextColor(tk.TextPrimary)
		})
		ui.Text(c, "切断加热、出料泵与搅拌器，需要二次确认。").
			FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
			TextColor(tk.TextSecondary).MaxLines(2)
		ui.Row(c).FillWidth().Children(func() {
			if vui.DangerButton(c, "紧急停止…").Clicked() {
				g.stopOpen = true
			}
			ui.Box(c).Grow(1)
		})
	})
}

// writeTable is the write journal shared by the control and diagnostics pages.
func writeTable(g *app, c *ui.Context, limit int) {
	tk := theme.Of(c)
	records := g.m.WriteLog(limit)
	cols := []vui.TableCol{
		{Title: "时间", Width: 64},
		{Title: "测点"},
		{Title: "值", Width: 70},
		{Title: "结果", Width: 150},
	}
	vui.TableHeader(c, cols)
	if len(records) == 0 {
		vui.Hint(c, "还没有写入记录。拖动旋钮或切换设备试试。")
		return
	}
	for i, r := range records {
		vui.TableRow(c, fmt.Sprintf("write-%d-%d", i, r.at.UnixNano()), cols,
			i == len(records)-1, func(col int) {
				switch col {
				case 0:
					vui.TableCell(c, cols[col], r.at.Format("15:04:05"), tk.TextTertiary)
				case 1:
					vui.TableCell(c, cols[col], metaOf(r.point).label+" · "+string(r.point), tk.TextPrimary)
				case 2:
					vui.TableCell(c, cols[col], r.value, tk.TextPrimary)
				default:
					vui.TableCell(c, cols[col], r.result, writeColor(tk, r.ok))
				}
			})
	}
}

func lastWriteFor(g *app, p pointID) (writeRecord, bool) {
	for _, r := range g.m.WriteLog(30) {
		if r.point == p {
			return r, true
		}
	}
	return writeRecord{}, false
}

func writeColor(tk *theme.Tokens, ok bool) ui.Color {
	if ok {
		return tk.Success
	}
	return tk.Error
}

func stateWord(on bool) string {
	if on {
		return "运行中"
	}
	return "已停止"
}

func modeLabel(auto bool) string {
	if auto {
		return "控制器重新接管加热输出。"
	}
	return "加热输出改由操作员给定。"
}

func interlockTip(online, locked bool) string {
	if !online {
		return "通信中断时无法操作搅拌器"
	}
	if locked {
		return "高温联锁：温度高于 112 °C，禁止停止搅拌器"
	}
	return ""
}

func interlockBadge(locked bool) string {
	if locked {
		return "联锁"
	}
	return ""
}
