package main

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
	"github.com/vleny/vleny-ui/ui/industrial"
)

// industrialWave is the small offset cycle the demo readings follow on each
// refresh; the numbers are the demonstration program's, not the kit's.
var industrialWave = []float64{0, 0.4, 0.9, 0.2, -0.3}

func drawIndustrial(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	oneDecimal := func(v float64) string { return fmt.Sprintf("%.1f", v) }

	vui.Section(c, "过程读数", "同一份绑定喂给指针、液位、温度、数码管与指示灯", func() {
		ui.Column(c).Gap(16).Children(func() {
			ui.Row(c).FillWidth().Wrap().Gap(28).Padding(16).
				Radius(tk.BorderRadiusMD).Background(tk.BgContainer).
				AlignItems(ui.Start).Children(func() {
				industrial.Gauge(c, industrial.GaugeProps{
					Source: g.pressure, Min: 0, Max: 10, Unit: "MPa",
					Title: "釜内压力", Format: oneDecimal,
					Limits: &industrial.Limits{Hi: 7.5, HiHi: 9},
				})
				industrial.Thermometer(c, industrial.ThermometerProps{
					Source: g.temperature, Min: 0, Max: 200, Unit: "°C",
					Title: "温度", Format: oneDecimal,
					Limits: &industrial.Limits{Hi: 150, HiHi: 180},
				})
				industrial.Tank(c, industrial.TankProps{
					Source: g.level, Min: 0, Max: 100, Unit: "%",
					Title: "液位", Format: oneDecimal,
					Limits: &industrial.Limits{Hi: 85, HiHi: 95},
				})
				industrial.SevenSegment(c, industrial.SevenSegmentProps{
					Source: g.flow, Digits: 4, Decimals: 1, Unit: "m³/h",
					Title: "流量", Limits: &industrial.Limits{Hi: 18},
				})
				ui.Column(c).Gap(4).AlignItems(ui.Center).Children(func() {
					industrial.LED(c, industrial.LEDProps{Source: g.pump, Label: "泵运行"})
					inlineLabel(c, "泵运行")
				})
			})

			ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
				if vui.SecondaryButton(c, "刷新读数").Clicked() {
					g.refreshIndustrial()
				}
				label := "停泵"
				if !g.pump.Snapshot().Value {
					label = "启泵"
				}
				if vui.SecondaryButton(c, label).Clicked() {
					g.pump.Publish(bind.Reading[bool]{
						Value:   !g.pump.Snapshot().Value,
						Quality: g.industrialQuality, At: time.Now(),
					})
				}
				inlineLabel(c, "信号质量")
				for _, q := range []struct {
					label string
					value bind.Quality
				}{
					{"良好", bind.Good},
					{"不确定", bind.Uncertain},
					{"坏值", bind.Bad},
				} {
					vui.Chip(c, q.label, vui.ChipProps{
						Selected: g.industrialQuality == q.value,
						OnClick:  func() { g.setIndustrialQuality(q.value) },
					})
				}
			})
			vui.Hint(c, "切换质量只改缓存的读数标签；控件置灰、降低填充并标出状态点，不会伪造数值。")
		})
	})

	vui.Section(c, "设定值", "拖动或方向键修改，释放时写回一次", func() {
		ui.Row(c).FillWidth().Gap(24).AlignItems(ui.Start).Children(func() {
			industrial.Knob(c, industrial.KnobProps{
				Bind: g.setpoint, Min: 0, Max: 200, Step: 5,
				Unit: "°C", Title: "温度设定",
				Format: func(v float64) string { return fmt.Sprintf("%.0f", v) },
			})
			ui.Column(c).Grow(1).Gap(6).Children(func() {
				vui.NoteList(c,
					"按下时控件只改本地草稿，松手才通过 Sink 写入一次，避免拖动途中刷爆设备。",
					"写入后不立即信任设备：等更新的读数回来才放弃草稿；两秒内没有回读，才让位给源值。",
					"只读、未接绑定或 Disabled 时，旋钮画成禁用态，而不会 panic。",
				)
			})
		})
	})

	vui.Section(c, "报警", "确认动作交给调用方，横幅不持有报警状态", func() {
		ui.Column(c).Gap(12).Children(func() {
			industrial.AlarmBanner(c, industrial.AlarmBannerProps{
				Alarms:    g.alarms,
				AckLabel:  "确认",
				OnAck:     g.ackAlarm,
				MoreLabel: func(n int) string { return fmt.Sprintf("还有 %d 条报警未显示", n) },
				FormatTime: func(t time.Time) string {
					return t.Format("15:04")
				},
			})
			ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
				if vui.SecondaryButton(c, "新增报警").Clicked() {
					g.addAlarm()
				}
				vui.Hint(c, "按严重程度、再按时间排序；超过 3 条时由调用方的文案说明剩余数量。")
			})
		})
	})

	vui.Section(c, "接入方式", "缓存读数与界面绘制解耦，协议客户端留在库外", func() {
		ui.Column(c).MaxWidth(720).Gap(6).Children(func() {
			vui.NoteList(c,
				"Source.Snapshot 只在建帧时读缓存，绝不做 I/O；订阅或轮询循环用 Tag.Publish 推入最新读数。",
				"Tag 零值即可读，首次发布前报 Bad；因此启动阶段不会显示一个看似正常的 0。",
				"Knob 需要读写能力，所以接收 Binding；只读控件只接收 Source，调用方可以传同一个 *Tag。",
				"OPC UA、Modbus、PLC、DAQ 等协议适配器不进入本库，由应用把它们接到 Tag 或自定义 Source 上。",
			)
		})
	})
}

// refreshIndustrial moves every reading along the wave cycle, keeping the
// quality the demo selected.
func (g *gallery) refreshIndustrial() {
	g.industrialTick++
	w := industrialWave[g.industrialTick%len(industrialWave)]
	g.publishIndustrial(g.pressure, 4.2+w*0.9)
	g.publishIndustrial(g.temperature, 86+w*6)
	g.publishIndustrial(g.level, 62+w*4)
	g.publishIndustrial(g.flow, 12.4+w*1.4)
}

// publishIndustrial writes a demonstration reading rounded to one decimal.
func (g *gallery) publishIndustrial(t *bind.Tag[float64], v float64) {
	t.Publish(bind.Reading[float64]{
		Value: math.Round(v*10) / 10, Quality: g.industrialQuality, At: time.Now(),
	})
}

// setIndustrialQuality republishes every demonstration tag under q, so all
// controls show the same signal state.
func (g *gallery) setIndustrialQuality(q bind.Quality) {
	g.industrialQuality = q
	for _, t := range []*bind.Tag[float64]{g.pressure, g.temperature, g.level, g.flow} {
		r := t.Snapshot()
		r.Quality = q
		r.At = time.Now()
		t.Publish(r)
	}
	r := g.pump.Snapshot()
	r.Quality = q
	r.At = time.Now()
	g.pump.Publish(r)
}

// addAlarm appends one critical alarm for the banner demonstration.
func (g *gallery) addAlarm() {
	n := len(g.alarms) + 1
	g.alarms = append(g.alarms, industrial.Alarm{
		ID:     fmt.Sprintf("alarm-%d", n),
		Level:  industrial.AlarmCritical,
		Title:  fmt.Sprintf("第 %d 条演示报警", n),
		Detail: "用于展示排序、溢出与确认；文案由调用方提供。",
		At:     time.Now(),
	})
}

// ackAlarm marks the alarm the banner acknowledged.
func (g *gallery) ackAlarm(id string) {
	for i := range g.alarms {
		if g.alarms[i].ID == id {
			g.alarms[i].Acked = true
			return
		}
	}
}
