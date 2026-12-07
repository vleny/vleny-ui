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
	names := filterIcons(all, g.iconQuery)
	shown := names
	if compact() {
		if g.iconShownQuery != g.iconQuery || g.iconShown == 0 {
			g.iconShownQuery = g.iconQuery
			g.iconShown = iconBatch
		}
		if g.iconShown < len(names) {
			shown = names[:g.iconShown]
		}
	}

	demoui.Section("图标集", "点击卡片把 vui.Icon(...) 写入剪贴板", func() {
		ui.Column().Style(s.Gap(12)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if compact() {
				// A 280-wide field would push the count off the page edge, so
				// the field fills the column and the count sits below it.
				ui.Column().Style(s.Gap(8)).Children(func() {
					vui.SearchField(&g.iconQuery, vui.SearchFieldProps{
						Placeholder: "搜索图标名",
						Label:       "搜索图标",
					}).FillWidth()
					vui.Hint(fmt.Sprintf("%d / %d", len(names), len(all)))
				})
			} else {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					vui.SearchField(&g.iconQuery, vui.SearchFieldProps{
						Placeholder: "搜索图标名",
						Label:       "搜索图标",
						Width:       280,
					})
					ui.Box().Style(s.Grow(1))
					vui.Hint(fmt.Sprintf("%d / %d", len(names), len(all)))
				})
			}
			if len(names) == 0 {
				vui.Empty(vui.EmptyProps{
					Icon:        "search",
					Title:       "没有匹配的图标",
					Description: "换个关键字，或清空搜索查看全部。",
				})
				return
			}
			ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
				for _, name := range shown {
					iconCard(name)
				}
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(shown) < len(names) {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
					more := fmt.Sprintf("显示更多（还有 %d 个）", len(names)-len(shown))
					if vui.SmallGhostButton(more).Clicked() {
						g.iconShown += iconBatch
					}
				})
			}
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

	// TODO(mygo 1.0): .Radius(tk.RadiusMD) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(tk.SurfaceRaised) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	card := ui.ButtonBase().Key(name).Style(s.Width(iconCardWidth), s.Height(84), s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.Radius(tk.RadiusMD), s.Background(tk.SurfaceRaised), s.Cursor(s.CursorPointer)).Transition(vui.RowTransition).
		Label("复制图标 " + name)
	vui.Tooltip(card, code)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if card.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		card.Background(tk.FillStrong)
	}
	card.Children(func() {
		vui.Lucide(name, 20, tk.TextPrimary)
		// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
