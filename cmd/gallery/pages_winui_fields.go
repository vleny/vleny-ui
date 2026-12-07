package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	vui "github.com/vleny/vleny-ui/ui"
)

// drawSliderTicks shows the slider with tick marks under the track: one sample
// at the step the ticks follow, and a finer one whose ticks pass the cap and so
// are left out.
func drawSliderTicks(g *gallery) {
	col := ui.Column().Style(s.Gap(12))
	// Two sliders must not share one value, so the fine one keeps its own
	// local and dragging it leaves the first alone.
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	fine := ui.Local(col, "demo-fine-ticks", func() float64 { return 60 })
	col.Children(func() {
		vui.Field(vui.FieldProps{Label: "音量", Description: "步长 10，轨道下方是刻度"}, func() {
			vui.Slider(&g.ticks, 0, 100, vui.SliderProps{Step: 10, Ticks: true}).Label("音量")
		})
		vui.Field(vui.FieldProps{Label: "精细", Description: "步长 0.5，201 个刻度超过上限，不画"}, func() {
			vui.Slider(fine, 0, 100, vui.SliderProps{Step: 0.5, Ticks: true}).Label("精细")
		})
		vui.Hint(fmt.Sprintf("当前值 %.0f", g.ticks))
	})
}

// drawPassword shows the password input. The kit carries no copy of its own,
// so the gallery's Chinese labels live here.
func drawPassword(g *gallery) {
	ui.Column().Style(s.Gap(10)).Children(func() {
		vui.Field(vui.FieldProps{Label: "密码", Description: "输入内容以遮蔽字符显示"}, func() {
			vui.Input(&g.secret, vui.InputProps{Password: true, Placeholder: "输入密码"})
		})
		vui.Hint("密码框只遮蔽单行输入；辅助技术读不到内容。")
	})
}
