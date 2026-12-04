package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	vui "github.com/vleny/vleny-ui/ui"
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
