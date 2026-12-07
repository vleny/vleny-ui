package main

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	vui "github.com/vleny/vleny-ui/ui"
)

// The benches below extend playDefs with the controls that take a value, a
// tone or a flag worth trying under the hand: a split button, a stepper, a
// token field, a range, a metric card, a message bar and a toast.

var comboButtonPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("文字", p.comboLabel)
		tuneSwitchRow("主色", p.comboPrimary)
		tuneSwitchRow("带菜单", p.comboMenu)
		tuneSwitchRow("禁用", p.comboDisabled)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.SplitButton(p.comboLabel.Get(), vui.SplitButtonProps{
			Primary:   p.comboPrimary.Get(),
			Items:     comboMenuItems(p.comboMenu.Get()),
			OnClick:   func() { g.lastAction.Set(p.comboLabel.Peek()) },
			OnPick:    func(i int) { g.lastAction.Set(fmt.Sprintf("菜单第 %d 项", i+1)) },
			MoreLabel: "更多保存方式",
			Disabled:  p.comboDisabled.Get(),
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		var b strings.Builder
		fmt.Fprintf(&b, "vui.SplitButton(c, %q, vui.SplitButtonProps{\n", p.comboLabel.Peek())
		if p.comboPrimary.Peek() {
			b.WriteString("\tPrimary: true,\n")
		}
		if p.comboMenu.Peek() {
			b.WriteString("\tItems: []vui.MenuItemProps{\n\t\t{Label: \"另存为…\", Shortcut: \"Ctrl S\"},\n\t\t{Label: \"导出副本\"},\n\t},\n")
		}
		b.WriteString("\tOnClick:   func() { /* save */ },\n")
		b.WriteString("\tMoreLabel: \"更多保存方式\",\n})")
		b.WriteString(disabledCode(p.comboDisabled.Peek()))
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
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("值", p.stepperValue, 0, 20, 1, intFormat)
		tuneSliderRow("步长", p.stepperStep, 1, 5, 1, intFormat)
		tuneSliderRow("宽度", p.stepperWidth, 90, 200, 10, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		step := p.stepperStep.Get()
		width := float32(p.stepperWidth.Get())
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("%.0f", p.stepperValue.Get()) }).
				Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"))
			vui.Stepper(p.stepperValue, 0, 20, step, vui.StepperProps{
				Label: "步进", Width: width,
			})
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.Stepper(c, &step, 0, 20, %s, vui.StepperProps{Width: %s})",
			numCode(p.stepperStep.Peek()), numCode(p.stepperWidth.Peek()))
	},
	reset: func(g *gallery) { g.play.resetStepper() },
}

var tokenPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("占位符", p.tokenPlaceholder)
	},
	sample: func(g *gallery) {
		p := &g.play
		placeholder := p.tokenPlaceholder.Get()
		ui.Column().Style(s.Width(320)).Children(func() {
			vui.TokenField(p.tokens, vui.TokenFieldProps{
				Suggestions: []string{"ada@example.com", "grace@example.com", "linus@example.com"},
				Placeholder: placeholder,
				Label:       "收件人",
			})
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.TokenField(c, &tokens, vui.TokenFieldProps{\n\tSuggestions: []string{\"ada@example.com\"},\n\tPlaceholder: %q,\n\tLabel:       \"收件人\",\n})",
			p.tokenPlaceholder.Peek())
	},
	reset: func(g *gallery) { g.play.resetToken() },
}

var rangePlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSliderRow("下限", p.rangeLow, 0, 50, 5, intFormat)
		tuneSliderRow("上限", p.rangeHigh, 50, 100, 5, intFormat)
		tuneSliderRow("步长", p.rangeStep, 1, 20, 1, intFormat)
	},
	sample: func(g *gallery) {
		p := &g.play
		step := p.rangeStep.Get()
		ui.Column().Style(s.Width(320)).Children(func() {
			vui.RangeSlider(p.rangeLow, p.rangeHigh, 0, 100, vui.RangeSliderProps{
				Step: step, Label: "价格区间",
			})
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.RangeSlider(c, &low, &high, 0, 100, vui.RangeSliderProps{Step: %s, Label: \"价格区间\"})",
			numCode(p.rangeStep.Peek()))
	},
	reset: func(g *gallery) { g.play.resetRange() },
}

var metricPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneTextRow("数值", p.metricValue)
		tuneTextRow("名称", p.metricLabel)
		tuneTextRow("说明", p.metricNote)
		tuneSwitchRow("可点击", p.metricClick)
	},
	sample: func(g *gallery) {
		p := &g.play
		clickable := p.metricClick.Get()
		value, label, note := p.metricValue.Get(), p.metricLabel.Get(), p.metricNote.Get()
		var onClick func()
		if clickable {
			onClick = func() { g.lastAction.Set("指标卡：" + p.metricLabel.Peek()) }
		}
		ui.Row().Children(func() {
			demoui.MetricCard(value, label, note, "", onClick)
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		click := "nil"
		if p.metricClick.Peek() {
			click = "onClick"
		}
		return fmt.Sprintf("demoui.MetricCard(c, %q, %q, %q, \"\", %s)",
			p.metricValue.Peek(), p.metricLabel.Peek(), p.metricNote.Peek(), click)
	},
	reset: func(g *gallery) { g.play.resetMetric() },
}

var messagePlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSelectRow("严重程度", p.messageKind, messageKinds)
		tuneTextRow("文字", p.messageText)
	},
	sample: func(g *gallery) {
		p := &g.play
		tone := messageToneOf(p.messageKind.Get())
		text := p.messageText.Get()
		// The bar takes the stage's width rather than a fixed 420, so it
		// never spills past the panel on a narrow inspector.
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			overviewMessage(tone, text)
		})
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("vui.MessageBar(c, vui.MessageBarProps{Tone: vui.Tone%s}, func(fg s.Color) {\n\tui.Text(c, %q).TextColor(fg)\n})",
			enumName(messageKinds, p.messageKind.Peek()), p.messageText.Peek())
	},
	reset: func(g *gallery) { g.play.resetMessage() },
}

var toastPlay = playDef{
	params: func(g *gallery) {
		p := &g.play
		tuneSelectRow("标题", p.toastTitle, toastTitles)
		tuneSelectRow("类型", p.toastType, toastTypes)
	},
	sample: func(g *gallery) {
		p := &g.play
		vui.SecondaryButton("显示通知").OnClick(func() {
			ui.Current().AddToast(ui.Toast{
				Title:   enumName(toastTitles, p.toastTitle.Peek()),
				Type:    enumName(toastTypes, p.toastType.Peek()),
				Timeout: 4 * time.Second,
			})
		})
		vui.Hint("点击后按当前参数弹出，通知出现在窗口右下角。")
	},
	code: func(g *gallery) string {
		p := &g.play
		return fmt.Sprintf("c.AddToast(ui.Toast{\n\tTitle:   %q,\n\tType:    %q,\n\tTimeout: 4 * time.Second,\n})",
			enumName(toastTitles, p.toastTitle.Peek()), enumName(toastTypes, p.toastType.Peek()))
	},
	reset: func(g *gallery) { g.play.resetToast() },
}
