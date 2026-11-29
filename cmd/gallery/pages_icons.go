package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// iconCardWidth sizes one tile: four fit the page column's content width and
// the longest icon name still reads on one line.
const iconCardWidth float32 = 156

// drawIcons shows the embedded icon set with a search field. Clicking a tile
// copies the code that draws it; the file name is the whole API.
func drawIcons(g *gallery, c *ui.Context) {
	all := vui.IconNames()
	names := filterIcons(all, g.iconQuery)

	vui.Section(c, "图标集", "点击卡片把 vui.Icon(...) 写入剪贴板", func() {
		ui.Column(c).Gap(12).Children(func() {
			if compact(c) {
				// A 280-wide field would push the count off the page edge, so
				// the field fills the column and the count sits below it.
				ui.Column(c).Gap(8).Children(func() {
					vui.SearchField(c, &g.iconQuery, vui.SearchFieldProps{
						Placeholder: "搜索图标名",
						Label:       "搜索图标",
					}).FillWidth()
					vui.Hint(c, fmt.Sprintf("%d / %d", len(names), len(all)))
				})
			} else {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					vui.SearchField(c, &g.iconQuery, vui.SearchFieldProps{
						Placeholder: "搜索图标名",
						Label:       "搜索图标",
						Width:       280,
					})
					ui.Box(c).Grow(1)
					vui.Hint(c, fmt.Sprintf("%d / %d", len(names), len(all)))
				})
			}
			if len(names) == 0 {
				vui.Empty(c, vui.EmptyProps{
					Icon:        "search",
					Title:       "没有匹配的图标",
					Description: "换个关键字，或清空搜索查看全部。",
				})
				return
			}
			ui.Row(c).Wrap().Gap(8).Children(func() {
				for _, name := range names {
					iconCard(c, name)
				}
			})
		})
	})
}

// filterIcons keeps the names matching every whitespace-separated term. The
// match ignores case; names are already sorted, so the order stays stable.
func filterIcons(names []string, query string) []string {
	terms := strings.Fields(strings.ToLower(query))
	if len(terms) == 0 {
		return names
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		matched := true
		for _, term := range terms {
			if !strings.Contains(name, term) {
				matched = false
				break
			}
		}
		if matched {
			out = append(out, name)
		}
	}
	return out
}

// iconCard draws one tile and copies its code on click.
func iconCard(c *ui.Context, name string) {
	tk := theme.Of(c)
	code := `vui.Icon("` + name + `")`

	card := ui.ButtonBase(c).Key(name).Width(iconCardWidth).Height(84).
		Column().AlignItems(ui.Center).Justify(ui.Center).Gap(6).
		Radius(tk.BorderRadiusMD).Background(tk.BgContainer).
		Cursor(ui.CursorPointer).Transition(vui.RowTransition).
		Label("复制图标 " + name)
	vui.Tooltip(c, card, code)
	if card.Hovered() {
		card.Background(tk.FillSecondary)
	}
	card.Children(func() {
		vui.Lucide(c, name, 20, tk.Text)
		ui.Text(c, name).FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
			TextColor(tk.TextSecondary).SingleLine()
	})
	if card.Clicked() {
		mygo.Clipboard.WriteText(code)
		c.AddToast(ui.Toast{
			Title:       "已复制图标代码",
			Description: code,
			Type:        "success",
			Timeout:     3 * time.Second,
		})
	}
}
