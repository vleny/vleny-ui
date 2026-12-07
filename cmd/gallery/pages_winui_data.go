package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// gridIcons is the icon set the grid sample cycles through.
var gridIcons = []string{"image", "file-text", "film", "folder", "layout-grid", "archive"}

// drawRating shows the rating sample: MyGo's stars and keys, re-tinted by the
// kit, and the value the click writes.
func drawRating(g *gallery) {
	vui.Field(vui.FieldProps{
		Label:       "评分",
		Description: "点击星星设置，再点一次清除",
	}, func() {
		vui.Rating(&g.rating, 5, vui.RatingProps{Label: "评分"})
		vui.Hint(fmt.Sprintf("当前评分 %d / 5", g.rating))
	})
}

// drawGridView shows the grid view sample: 24 items in a bounded box the grid
// scrolls in, and the chosen item below it.
func drawGridView(g *gallery) {
	tk := theme.Of()
	g.grid.Label = func(i int) string { return fmt.Sprintf("项目 %d", i+1) }
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Box().Style(s.Height(260), s.Width(s.Fill)).Children(func() {
			vui.GridView(&g.grid, vui.GridViewProps{
				Count:    24,
				MinWidth: 120,
				Height:   96,
				Label:    "项目网格",
			}, func(i int) {
				ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
					// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Icon(vui.Icon(gridIcons[i%len(gridIcons)])).Size(28, 28).Style(s.TextColor(tk.TextSecondary))
					ui.Textf("项目 %d", i+1).Style(s.FontSize(vui.MetaSize))
				})
			}).Grow(1)
		})
		if g.gridSel < 0 {
			vui.Hint("未选择项目")
		} else {
			vui.Hint(fmt.Sprintf("已选项目 %d", g.gridSel+1))
		}
	})
}
