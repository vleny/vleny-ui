package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	vui "github.com/vleny/vleny-ui/ui"
)

// drawToggleButton shows the toggle button sample. The buttons family owns
// this file.
func drawToggleButton(g *gallery) {
	ui.Column().Style(s.Gap(16)).Children(func() {
		sampleRow("文字开关", func() {
			vui.ToggleButton(&g.toggleBold, "加粗", vui.ToggleButtonProps{})
			vui.ToggleButton(&g.toggleItalic, "斜体", vui.ToggleButtonProps{})
			vui.ToggleButton(&g.toggleWrap, "自动换行", vui.ToggleButtonProps{})
		})
		sampleRow("尺寸与表面", func() {
			vui.ToggleButton(&g.toggleBold, "Small", vui.ToggleButtonProps{Size: vui.Small})
			vui.ToggleButton(&g.toggleItalic, "Middle", vui.ToggleButtonProps{Size: vui.Middle})
			vui.ToggleButton(&g.toggleWrap, "Large", vui.ToggleButtonProps{Size: vui.Large})
			vui.ToggleButton(&g.toggleItalic, "Primary", vui.ToggleButtonProps{
				Variant: vui.Filled,
				On:      vui.Primary,
			})
		})
		on := 0
		for _, enabled := range []bool{g.toggleBold, g.toggleItalic, g.toggleWrap} {
			if enabled {
				on++
			}
		}
		vui.Hint(fmt.Sprintf("已开启 %d 项", on))
	})
}

// drawCheckboxState shows the three-state check box sample. The buttons family
// owns this file.
func drawCheckboxState(g *gallery) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		// The three rows' checks live here, so the sample needs no gallery
		// fields of its own. The select-all box derives from them before it is
		// built, because the base reads *state when it is constructed and
		// writes a click's result back over it.
		holder := ui.Box().Size(0, 0).Style(s.NoShrink(true), s.Position(s.Absolute))
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		checks := ui.Local(holder, "demo-selectall", func() []bool {
			return []bool{true, false, false}
		})
		on := 0
		for _, checked := range *checks {
			if checked {
				on++
			}
		}
		switch {
		case on == len(*checks):
			g.selectAll = ui.CheckOn
		case on > 0:
			g.selectAll = ui.CheckMixed
		default:
			g.selectAll = ui.CheckOff
		}
		if vui.CheckboxState(&g.selectAll, "全选").Changed() {
			for i := range *checks {
				(*checks)[i] = g.selectAll == ui.CheckOn
			}
		}
		ui.Row().Style(s.Wrap(true), s.Gap(16), s.Align(s.Center)).Children(func() {
			for i, label := range []string{"同步设置", "发送诊断", "加入预览"} {
				vui.Checkbox(&(*checks)[i], label)
			}
		})
		vui.Hint(fmt.Sprintf("已选 %d / %d 项", on, len(*checks)))
	})
}
