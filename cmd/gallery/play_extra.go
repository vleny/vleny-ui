package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/industrial"
)

// The benches below extend playDefs with the controls that take a value, a
// tone or a flag worth trying under the hand: a split button, a stepper, a
// token field, a range, a metric card, a message bar and a toast.

var comboButtonPlay = playDef{
	params: func(g *gallery, c *ui.Context) {
		p := &g.play
		tuneTextRow(c, "文字", &p.comboLabel)
		tuneSwitchRow(c, "主色", &p.comboPrimary)
		tuneSwitchRow(c, "带菜单", &p.comboMenu)
		tuneSwitchRow(c, "禁用", &p.comboDisabled)
	},
	sample: func(g *gallery, c *ui.Context) {
		p := &g.play
		vui.SplitButton(c, p.comboLabel, vui.SplitButtonProps{
			Primary:   p.comboPrimary,
			Items:     comboMenuItems(p.comboMenu),
			OnClick:   func() { g.lastAction = p.comboLabel },
			OnPick:    func(i int) { g.lastAction = fmt.Sprintf("菜单第 %d 项", i+1) },
			MoreLabel: "更多保存方式",
			Disabled:  p.comboDisabled,
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		fmt.Fprintf(&b, "vui.SplitButton(c, %q, vui.SplitButtonProps{\n", p.comboLabel)
		if p.comboPrimary {
			b.WriteString("\tPrimary: true,\n")
		}
		if p.comboMenu {
			b.WriteString("\tItems: []vui.MenuItemProps{\n\t\t{Label: \"另存为…\", Shortcut: \"Ctrl S\"},\n\t\t{Label: \"导出副本\"},\n\t},\n")
		}
		b.WriteString("\tOnClick:   func() { /* save */ },\n")
		b.WriteString("\tMoreLabel: \"更多保存方式\",\n})")
		b.WriteString(disabledCode(p.comboDisabled))
		return b.String()
	},
	reset: func(g *gallery) { g.play.resetComboButton() },
}

// --- Industrial ------------------------------------------------------------

var gaugePlay = playDef{
	params: func(g *gallery, c *ui.Context) {
		p := &g.play
		tuneSliderRow(c, "上限", &p.gaugeMax, 2, 40, 1, intFormat)
		tuneSliderRow(c, "尺寸", &p.gaugeSizeF, 96, 240, 8, intFormat)
		tuneTextRow(c, "单位", &p.gaugeUnit)
		tuneSwitchRow(c, "限值色带", &p.gaugeLimits)
	},
	sample: func(g *gallery, c *ui.Context) {
		p := &g.play
		props := industrial.GaugeProps{
			Source: g.pressure, Min: p.gaugeMin, Max: p.gaugeMax,
			Unit: p.gaugeUnit, Title: "釜内压力", Size: float32(p.gaugeSizeF),
			Format: func(v float64) string { return fmt.Sprintf("%.1f", v) },
		}
		if p.gaugeLimits {
			props.Limits = &industrial.Limits{Hi: p.gaugeMax * 0.75, HiHi: p.gaugeMax * 0.9}
		}
		industrial.Gauge(c, props)
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		fmt.Fprintf(&b, "industrial.Gauge(c, industrial.GaugeProps{\n\tSource: captured,\n\tMin: %s, Max: %s,\n",
			numCode(p.gaugeMin), numCode(p.gaugeMax))
		if p.gaugeUnit != "" {
			fmt.Fprintf(&b, "\tUnit:  %q,\n", p.gaugeUnit)
		}
		fmt.Fprintf(&b, "\tTitle: \"釜内压力\",\n\tSize:  %s,\n", numCode(p.gaugeSizeF))
		if p.gaugeLimits {
			fmt.Fprintf(&b, "\tLimits: &industrial.Limits{Hi: %s, HiHi: %s},\n",
				numCode(p.gaugeMax*0.75), numCode(p.gaugeMax*0.9))
		}
		b.WriteString("})")
		return b.String()
	},
	reset: func(g *gallery) { g.play.resetGauge() },
}

var knobPlay = playDef{
	params: func(g *gallery, c *ui.Context) {
		p := &g.play
		tuneSliderRow(c, "上限", &p.knobMax, 50, 400, 10, intFormat)
		tuneSliderRow(c, "步长", &p.knobStep, 1, 25, 1, intFormat)
		tuneSliderRow(c, "尺寸", &p.knobSizeF, 48, 120, 4, intFormat)
		tuneSwitchRow(c, "禁用", &p.knobDisabled)
	},
	sample: func(g *gallery, c *ui.Context) {
		p := &g.play
		industrial.Knob(c, industrial.KnobProps{
			Bind: g.setpoint, Min: p.knobMin, Max: p.knobMax, Step: p.knobStep,
			Unit: "°C", Title: "温度设定", Size: float32(p.knobSizeF),
			Format:   func(v float64) string { return fmt.Sprintf("%.0f", v) },
			Disabled: p.knobDisabled,
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("industrial.Knob(c, industrial.KnobProps{\n\tBind:    setpoint,\n\tMin: %s, Max: %s, Step: %s,\n\tUnit:    \"°C\",\n\tTitle:   \"温度设定\",\n\tSize:    %s,\n})",
			numCode(p.knobMin), numCode(p.knobMax), numCode(p.knobStep), numCode(p.knobSizeF))
	},
	reset: func(g *gallery) { g.play.resetKnob() },
}

var alarmPlay = playDef{
	params: func(g *gallery, c *ui.Context) {
		p := &g.play
		tuneSliderRow(c, "最多显示", &p.alarmDraft, 0, 8, 1, func(v float64) string {
			if v <= 0 {
				return "不限"
			}
			return intFormat(v)
		})
		tuneSwitchRow(c, "确认按钮", &p.alarmAck)
	},
	sample: func(g *gallery, c *ui.Context) {
		p := &g.play
		props := industrial.AlarmBannerProps{
			Alarms:     g.alarms,
			Max:        int(p.alarmDraft),
			MoreLabel:  func(n int) string { return fmt.Sprintf("还有 %d 条报警未显示", n) },
			FormatTime: func(t time.Time) string { return t.Format("15:04") },
		}
		if p.alarmAck {
			props.AckLabel = "确认"
			props.OnAck = g.ackAlarm
		}
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			if vui.SecondaryButton(c, "新增报警").Clicked() {
				g.addAlarm()
			}
			vui.Hint(c, "排序、溢出与确认都由调用方文案说明。")
		})
		industrial.AlarmBanner(c, props)
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		b.WriteString("industrial.AlarmBanner(c, industrial.AlarmBannerProps{\n\tAlarms: alarms,\n")
		if p.alarmDraft > 0 {
			fmt.Fprintf(&b, "\tMax:    %d,\n", int(p.alarmDraft))
		}
		if p.alarmAck {
			b.WriteString("\tAckLabel: \"确认\",\n\tOnAck:    ack,\n")
		}
		b.WriteString("\tMoreLabel: func(n int) string { return fmt.Sprintf(\"还有 %d 条报警未显示\", n) },\n})")
		return b.String()
	},
	reset: func(g *gallery) { g.play.resetAlarm() },
}

// comboMenuItems is the split button's arrow menu, or none when the bench
// turns it off.
func comboMenuItems(show bool) []vui.MenuItemProps {
	if !show {
		return nil
	}
	return []vui.MenuItemProps{
		{Label: "另存为…", Shortcut: "Ctrl S"},
		{Label: "导出副本"},
	}
}

var stepperPlay = playDef{
	params: func(g *gallery, c *ui.Context) {
		p := &g.play
		tuneSliderRow(c, "值", &p.stepperValue, 0, 20, 1, intFormat)
		tuneSliderRow(c, "步长", &p.stepperStep, 1, 5, 1, intFormat)
		tuneSliderRow(c, "宽度", &p.stepperWidth, 90, 200, 10, intFormat)
	},
	sample: func(g *gallery, c *ui.Context) {
		p := &g.play
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			demoui.InlineLabel(c, fmt.Sprintf("%.0f", p.stepperValue))
			vui.Stepper(c, &p.stepperValue, 0, 20, p.stepperStep, vui.StepperProps{
				Label: "步进", Width: float32(p.stepperWidth),
			})
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Stepper(c, &step, 0, 20, %s, vui.StepperProps{Width: %s})",
			numCode(p.stepperStep), numCode(p.stepperWidth))
	},
	reset: func(g *gallery) { g.play.resetStepper() },
}

var tokenPlay = playDef{
	params: func(g *gallery, c *ui.Context) {
		p := &g.play
		tuneTextRow(c, "占位符", &p.tokenPlaceholder)
	},
	sample: func(g *gallery, c *ui.Context) {
		p := &g.play
		ui.Column(c).Width(320).Children(func() {
			vui.TokenField(c, &p.tokens, vui.TokenFieldProps{
				Suggestions: []string{"ada@example.com", "grace@example.com", "linus@example.com"},
				Placeholder: p.tokenPlaceholder,
				Label:       "收件人",
			})
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.TokenField(c, &tokens, vui.TokenFieldProps{\n\tSuggestions: []string{\"ada@example.com\"},\n\tPlaceholder: %q,\n\tLabel:       \"收件人\",\n})",
			p.tokenPlaceholder)
	},
	reset: func(g *gallery) { g.play.resetToken() },
}

var rangePlay = playDef{
	params: func(g *gallery, c *ui.Context) {
		p := &g.play
		tuneSliderRow(c, "下限", &p.rangeLow, 0, 50, 5, intFormat)
		tuneSliderRow(c, "上限", &p.rangeHigh, 50, 100, 5, intFormat)
		tuneSliderRow(c, "步长", &p.rangeStep, 1, 20, 1, intFormat)
	},
	sample: func(g *gallery, c *ui.Context) {
		p := &g.play
		ui.Column(c).Width(320).Children(func() {
			vui.RangeSlider(c, &p.rangeLow, &p.rangeHigh, 0, 100, vui.RangeSliderProps{
				Step: p.rangeStep, Label: "价格区间",
			})
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.RangeSlider(c, &low, &high, 0, 100, vui.RangeSliderProps{Step: %s, Label: \"价格区间\"})",
			numCode(p.rangeStep))
	},
	reset: func(g *gallery) { g.play.resetRange() },
}

var metricPlay = playDef{
	params: func(g *gallery, c *ui.Context) {
		p := &g.play
		tuneTextRow(c, "数值", &p.metricValue)
		tuneTextRow(c, "名称", &p.metricLabel)
		tuneTextRow(c, "说明", &p.metricNote)
		tuneSwitchRow(c, "可点击", &p.metricClick)
	},
	sample: func(g *gallery, c *ui.Context) {
		p := &g.play
		var onClick func()
		if p.metricClick {
			onClick = func() { g.lastAction = "指标卡：" + p.metricLabel }
		}
		ui.Row(c).Children(func() {
			demoui.MetricCard(c, p.metricValue, p.metricLabel, p.metricNote, "", onClick)
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		click := "nil"
		if p.metricClick {
			click = "onClick"
		}
		return fmt.Sprintf("demoui.MetricCard(c, %q, %q, %q, \"\", %s)",
			p.metricValue, p.metricLabel, p.metricNote, click)
	},
	reset: func(g *gallery) { g.play.resetMetric() },
}

var messagePlay = playDef{
	params: func(g *gallery, c *ui.Context) {
		p := &g.play
		tuneSelectRow(c, "严重程度", &p.messageKind, messageKinds)
		tuneTextRow(c, "文字", &p.messageText)
	},
	sample: func(g *gallery, c *ui.Context) {
		p := &g.play
		// The bar takes the stage's width rather than a fixed 420, so it
		// never spills past the panel on a narrow inspector.
		ui.Column(c).FillWidth().Children(func() {
			overviewMessage(c, messageToneOf(p.messageKind), p.messageText)
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.MessageBar(c, vui.MessageBarProps{Tone: vui.Tone%s}, func(fg ui.Color) {\n\tui.Text(c, %q).TextColor(fg)\n})",
			enumName(messageKinds, p.messageKind), p.messageText)
	},
	reset: func(g *gallery) { g.play.resetMessage() },
}

var toastPlay = playDef{
	params: func(g *gallery, c *ui.Context) {
		p := &g.play
		tuneSelectRow(c, "标题", &p.toastTitle, toastTitles)
		tuneSelectRow(c, "类型", &p.toastType, toastTypes)
	},
	sample: func(g *gallery, c *ui.Context) {
		p := &g.play
		if vui.SecondaryButton(c, "显示通知").Clicked() {
			c.AddToast(ui.Toast{
				Title:   enumName(toastTitles, p.toastTitle),
				Type:    enumName(toastTypes, p.toastType),
				Timeout: 4 * time.Second,
			})
		}
		vui.Hint(c, "点击后按当前参数弹出，通知出现在窗口右下角。")
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("c.AddToast(ui.Toast{\n\tTitle:   %q,\n\tType:    %q,\n\tTimeout: 4 * time.Second,\n})",
			enumName(toastTitles, p.toastTitle), enumName(toastTypes, p.toastType))
	},
	reset: func(g *gallery) { g.play.resetToast() },
}
