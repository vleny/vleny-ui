package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	vui "github.com/vleny/vleny-ui/ui"
)

// drawAutocomplete shows the autocomplete sample. The pickers family owns
// this file.
func drawAutocomplete(g *gallery, c *ui.Context) {
	ui.Column(c).Gap(10).Children(func() {
		vui.Field(c, vui.FieldProps{Label: "城市", Description: "输入时在下方给出建议"}, func() {
			vui.Autocomplete(c, &g.city, []string{"上海", "北京", "深圳", "杭州", "成都"},
				vui.AutocompleteProps{Placeholder: "输入城市"}).Label("城市")
		})
		vui.Hint(c, fmt.Sprintf("当前值 %q", g.city))
	})
}

// drawDecimal shows the exact decimal input. The pickers family owns this
// file.
func drawDecimal(g *gallery, c *ui.Context) {
	ui.Column(c).Gap(10).Children(func() {
		vui.Field(c, vui.FieldProps{Label: "金额", Description: "精确到分，不会四舍五入"}, func() {
			vui.DecimalInput(c, &g.amount, vui.DecimalInputProps{
				Lo: "0", Step: "0.01", Width: sampleWidth(c, 220),
			}).Label("金额")
		})
		vui.Hint(c, fmt.Sprintf("当前值 %q", g.amount))
	})
}
