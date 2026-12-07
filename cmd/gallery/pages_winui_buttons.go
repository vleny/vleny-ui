package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	vui "github.com/vleny/vleny-ui/ui"
)

// drawToggleButton shows the toggle button sample. The buttons family owns
// this file.
func drawToggleButton(g *gallery) {
	ui.Column().Style(s.Gap(16)).Children(func() {
		sampleRow("文字开关", func() {
			vui.ToggleButton(g.toggleBold, "加粗", vui.ToggleButtonProps{})
			vui.ToggleButton(g.toggleItalic, "斜体", vui.ToggleButtonProps{})
			vui.ToggleButton(g.toggleWrap, "自动换行", vui.ToggleButtonProps{})
		})
		sampleRow("尺寸与表面", func() {
			vui.ToggleButton(g.toggleBold, "Small", vui.ToggleButtonProps{Size: vui.Small})
			vui.ToggleButton(g.toggleItalic, "Middle", vui.ToggleButtonProps{Size: vui.Middle})
			vui.ToggleButton(g.toggleWrap, "Large", vui.ToggleButtonProps{Size: vui.Large})
			vui.ToggleButton(g.toggleItalic, "Primary", vui.ToggleButtonProps{
				Variant: vui.Filled,
				On:      vui.Primary,
			})
		})
		on := ui.NewMemo(func() int {
			n := 0
			for _, enabled := range []*ui.Signal[bool]{g.toggleBold, g.toggleItalic, g.toggleWrap} {
				if enabled.Get() {
					n++
				}
			}
			return n
		})
		ui.Textf("已开启 %d 项", on).Style(
			s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(s.Palette.TextMuted))
	})
}

// drawCheckboxState shows the three-state check box sample. The buttons family
// owns this file.
func drawCheckboxState(g *gallery) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		// The three rows' checks live with this sample, so each keeps its own
		// state while the select-all box reads all three. MyGo writes the
		// user's choice into the control's signal before OnChange runs, so the
		// handlers copy that choice into the other signals.
		boxes := []*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)}
		on := ui.NewMemo(func() int {
			n := 0
			for _, box := range boxes {
				if box.Get() {
					n++
				}
			}
			return n
		})
		// The select-all box's state derives from the three rows; the
		// watch's apply is where the derived value is written.
		ui.Watch(func() ui.CheckState {
			switch n := on.Get(); {
			case n == len(boxes):
				return ui.CheckOn
			case n > 0:
				return ui.CheckMixed
			default:
				return ui.CheckOff
			}
		}, func(state, _ ui.CheckState) {
			g.selectAll.Set(state)
		})
		vui.CheckboxState(g.selectAll, "全选").OnChange(func() {
			checked := g.selectAll.Peek() == ui.CheckOn
			for _, box := range boxes {
				box.Set(checked)
			}
		})
		ui.Row().Style(s.Wrap(true), s.Gap(16), s.Align(s.Center)).Children(func() {
			for i, label := range []string{"同步设置", "发送诊断", "加入预览"} {
				vui.Checkbox(boxes[i], label)
			}
		})
		ui.Textf("已选 %d / %d 项", on, len(boxes)).Style(
			s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(s.Palette.TextMuted))
	})
}
