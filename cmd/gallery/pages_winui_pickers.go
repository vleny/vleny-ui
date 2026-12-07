package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	vui "github.com/vleny/vleny-ui/ui"
)

// drawAutocomplete shows the autocomplete sample. The pickers family owns
// this file.
func drawAutocomplete(g *gallery) {
	ui.Column().Style(s.Gap(10)).Children(func() {
		vui.Field(vui.FieldProps{Label: "城市", Description: "输入时在下方给出建议"}, func() {
			vui.Autocomplete(g.city, []string{"上海", "北京", "深圳", "杭州", "成都"},
				vui.AutocompleteProps{Placeholder: "输入城市"}).Label("城市")
		})
		ui.Textf("当前值 %q", g.city).Style(
			s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(s.Palette.TextMuted))
	})
}

// drawDecimal shows the exact decimal input. The pickers family owns this
// file.
func drawDecimal(g *gallery) {
	ui.Column().Style(s.Gap(10)).Children(func() {
		vui.Field(vui.FieldProps{Label: "金额", Description: "精确到分，不会四舍五入"}, func() {
			vui.DecimalInput(g.amount, vui.DecimalInputProps{
				Lo: "0", Step: "0.01", Width: sampleWidth(220),
			}).Label("金额")
		})
		ui.Textf("当前值 %q", g.amount).Style(
			s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(s.Palette.TextMuted))
	})
}
