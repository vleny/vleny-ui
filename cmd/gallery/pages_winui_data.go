package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// gridIcons is the icon set the grid sample cycles through.
var gridIcons = []string{"image", "file-text", "film", "folder", "layout-grid", "archive"}

// drawRating shows the rating sample: MyGo's stars and keys, re-tinted by the
// kit, and the value the click writes.
func drawRating(g *gallery, c *ui.Context) {
	vui.Field(c, vui.FieldProps{
		Label:       "评分",
		Description: "点击星星设置，再点一次清除",
	}, func() {
		vui.Rating(c, &g.rating, 5, vui.RatingProps{Label: "评分"})
		vui.Hint(c, fmt.Sprintf("当前评分 %d / 5", g.rating))
	})
}

// drawGridView shows the grid view sample: 24 items in a bounded box the grid
// scrolls in, and the chosen item below it.
func drawGridView(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	g.grid.Label = func(i int) string { return fmt.Sprintf("项目 %d", i+1) }
	ui.Column(c).Gap(10).Children(func() {
		ui.Box(c).Height(260).FillWidth().Children(func() {
			vui.GridView(c, &g.grid, vui.GridViewProps{
				Count:    24,
				MinWidth: 120,
				Height:   96,
				Label:    "项目网格",
			}, func(i int) {
				ui.Column(c).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Gap(6).Children(func() {
					ui.Icon(c, vui.Icon(gridIcons[i%len(gridIcons)])).Size(28, 28).TextColor(tk.TextSecondary)
					ui.Text(c, fmt.Sprintf("项目 %d", i+1)).FontSize(vui.MetaSize)
				})
			}).Grow(1)
		})
		if g.gridSel < 0 {
			vui.Hint(c, "未选择项目")
		} else {
			vui.Hint(c, fmt.Sprintf("已选项目 %d", g.gridSel+1))
		}
	})
}
