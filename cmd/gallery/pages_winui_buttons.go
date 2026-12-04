package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	vui "github.com/vleny/vleny-ui/ui"
)

// drawToggleButton shows the toggle button sample. The buttons family owns
// this file.
func drawToggleButton(g *gallery, c *ui.Context) {
	ui.Column(c).Gap(16).Children(func() {
		sampleRow(c, "文字开关", func() {
			vui.ToggleButton(c, &g.toggleBold, "加粗", vui.ToggleButtonProps{})
			vui.ToggleButton(c, &g.toggleItalic, "斜体", vui.ToggleButtonProps{})
			vui.ToggleButton(c, &g.toggleWrap, "自动换行", vui.ToggleButtonProps{})
		})
		sampleRow(c, "尺寸与表面", func() {
			vui.ToggleButton(c, &g.toggleBold, "Small", vui.ToggleButtonProps{Size: vui.Small})
			vui.ToggleButton(c, &g.toggleItalic, "Middle", vui.ToggleButtonProps{Size: vui.Middle})
			vui.ToggleButton(c, &g.toggleWrap, "Large", vui.ToggleButtonProps{Size: vui.Large})
			vui.ToggleButton(c, &g.toggleItalic, "Primary", vui.ToggleButtonProps{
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
		vui.Hint(c, fmt.Sprintf("已开启 %d 项", on))
	})
}

// drawCheckboxState shows the three-state check box sample. The buttons family
// owns this file.
func drawCheckboxState(g *gallery, c *ui.Context) {
	ui.Column(c).Gap(12).Children(func() {
		// The three rows' checks live here, so the sample needs no gallery
		// fields of its own. The select-all box derives from them before it is
		// built, because the base reads *state when it is constructed and
		// writes a click's result back over it.
		holder := ui.Box(c).Size(0, 0).Shrink(0).Absolute()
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
		if vui.CheckboxState(c, &g.selectAll, "全选").Changed() {
			for i := range *checks {
				(*checks)[i] = g.selectAll == ui.CheckOn
			}
		}
		ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
			for i, label := range []string{"同步设置", "发送诊断", "加入预览"} {
				vui.Checkbox(c, &(*checks)[i], label)
			}
		})
		vui.Hint(c, fmt.Sprintf("已选 %d / %d 项", on, len(*checks)))
	})
}
