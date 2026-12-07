package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// iconCardWidth sizes one tile: four fit the page column's content width and
// the longest icon name still reads on one line.
const iconCardWidth float32 = 156

// iconBatch is how many tiles the compact layout builds at a time. A phone
// shows a tile or two per row, and a scroll rebuilds the page every frame, so
// building the whole set would cost far more than the tiles on screen.
const iconBatch = 48

// drawIcons shows the embedded icon set with a search field. Clicking a tile
// copies the code that draws it; the file name is the whole API.
func drawIcons(g *gallery) {
	all := vui.IconNames()
	compactLayout := compact()
	if compactLayout {
		// A new search starts the batch over. The apply may write signals; a
		// view body may not.
		ui.Watch(func() string { return g.iconQuery.Get() }, func(query, _ string) {
			if query == g.iconShownQuery.Peek() && g.iconShown.Peek() != 0 {
				return
			}
			g.iconShownQuery.Set(query)
			g.iconShown.Set(iconBatch)
		})
	}
	count := func() {
		ui.Text(func() string {
			return fmt.Sprintf("%d / %d", len(filterIcons(all, g.iconQuery.Get())), len(all))
		}).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	}

	demoui.Section("图标集", "点击卡片把 vui.Icon(...) 写入剪贴板", func() {
		ui.Column().Style(s.Gap(12)).Children(func() {
			if compactLayout {
				// A 280-wide field would push the count off the page edge, so
				// the field fills the column and the count sits below it.
				ui.Column().Style(s.Gap(8)).Children(func() {
					vui.SearchField(g.iconQuery, vui.SearchFieldProps{
						Placeholder: "搜索图标名",
						Label:       "搜索图标",
					}).Style(s.Width(s.Fill))
					count()
				})
			} else {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					vui.SearchField(g.iconQuery, vui.SearchFieldProps{
						Placeholder: "搜索图标名",
						Label:       "搜索图标",
						Width:       280,
					})
					ui.Box().Style(s.Grow(1))
					count()
				})
			}
			ui.Dynamic(func() {
				names := filterIcons(all, g.iconQuery.Get())
				if len(names) == 0 {
					vui.Empty(vui.EmptyProps{
						Icon:        "search",
						Title:       "没有匹配的图标",
						Description: "换个关键字，或清空搜索查看全部。",
					})
					return
				}
				shown := names
				if compactLayout {
					if n := g.iconShown.Get(); n < len(names) {
						shown = names[:n]
					}
				}
				ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
					for _, name := range shown {
						iconCard(name)
					}
				})
				if compactLayout && len(shown) < len(names) {
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
						more := fmt.Sprintf("显示更多（还有 %d 个）", len(names)-len(shown))
						vui.SmallGhostButton(more).OnClick(func() {
							g.iconShown.Update(func(n int) int { return n + iconBatch })
						})
					})
				}
			})
		})
	})
}

// filterIcons keeps the names matching every whitespace-separated term. The
// match ignores case; names are already sorted, so the order stays stable.
func filterIcons(names []string, query string) []string {
	terms := searchTerms(query)
	if len(terms) == 0 {
		return names
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		if hasTerms(name, terms) {
			out = append(out, name)
		}
	}
	return out
}

// iconCard draws one tile and copies its code on click.
func iconCard(name string) {
	c := ui.Current()
	tk := theme.Of()
	code := `vui.Icon("` + name + `")`

	card := ui.ButtonBase().Key(name).Style(
		s.Width(iconCardWidth), s.Height(84), s.Direction(s.Vertical), s.Align(s.Center),
		s.Justify(s.Center), s.Gap(6), s.Radius(tk.RadiusMD), s.Background(tk.SurfaceRaised),
		s.Cursor(s.CursorPointer), vui.RowTransition,
		s.Hover(s.Background(tk.FillStrong)),
	).Label("复制图标 " + name)
	vui.Tooltip(card, code)
	card.Children(func() {
		vui.Lucide(name, 20, tk.TextPrimary)
		ui.Text(name).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextSecondary), s.SingleLine(true))
	})
	card.OnClick(func() {
		mygo.Clipboard.WriteText(code)
		c.AddToast(ui.Toast{
			Title:       "已复制图标代码",
			Description: code,
			Type:        "success",
			Timeout:     3 * time.Second,
		})
	})
}
