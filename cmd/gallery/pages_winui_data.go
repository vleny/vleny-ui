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
		vui.Rating(g.rating, 5, vui.RatingProps{Label: "评分"})
		ui.Textf("当前评分 %d / 5", g.rating).Style(
			s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(s.Palette.TextMuted))
	})
}

// drawGridView shows the grid view sample: 24 items in a bounded box the grid
// scrolls in, and the chosen item below it.
func drawGridView(g *gallery) {
	tk := theme.Of()
	items := make([]int, 24)
	for i := range items {
		items[i] = i
	}
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Box().Style(s.Height(260), s.Width(s.Fill)).Children(func() {
			vui.GridView(items, func(i int) int { return i }, vui.GridViewProps{
				MinWidth: 120,
				Height:   96,
				Label:    "项目网格",
			}, func(i int, _ ui.ListRow) {
				ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
					ui.Icon(vui.Icon(gridIcons[i%len(gridIcons)])).Style(
						s.FontSize(28), s.TextColor(tk.TextSecondary))
					ui.Textf("项目 %d", i+1).Style(s.FontSize(vui.MetaSize))
				})
			}).Select(g.gridSel)
		})
		ui.Show(func() bool { return g.gridSel.Get() >= 0 }, func() {
			ui.Text(func() string { return fmt.Sprintf("已选项目 %d", g.gridSel.Get()+1) }).Style(
				s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(s.Palette.TextMuted))
		}, func() {
			vui.Hint("未选择项目")
		})
	})
}
