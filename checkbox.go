package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Checkbox is a check box toggling *checked, with an optional label. An empty
// label draws the box alone. The base owns the pointer, Space, the focus and
// the accessible state; the caller may disable the result and explain it with
// DisabledTip.
func Checkbox(c *ui.Context, checked *bool, label string) ui.Element {
	if checked == nil {
		panic("uikit: Checkbox needs a non-nil checked pointer")
	}
	tk := theme.Of(c)
	row := ui.CheckboxBase(c, checked).Gap(ChoiceGap).AlignItems(ui.Center).FocusRing(false)
	row.Children(func() {
		box := ui.Box(c).Size(ChoiceBoxSize, ChoiceBoxSize).
			Radius(tk.BorderRadiusSM).Shrink(0)
		bg, border, glyph := checkboxFace(tk, *checked, row.Hovered())
		box.Background(bg).Border(1, border)
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if *checked {
				drawCheck(p, r, tk.FontSizeSM, glyph)
			}
			if row.FocusVisible() {
				radius := [4]float32{
					tk.BorderRadiusSM, tk.BorderRadiusSM,
					tk.BorderRadiusSM, tk.BorderRadiusSM,
				}
				p.FocusRing(r, radius)
			}
		})
		if label != "" {
			ui.Text(c, label)
		}
	})
	return row
}

// checkboxFace returns the fill, border and check color of a check box. The
// hover border marks the whole row; it is ignored while on, so the filled box
// keeps its face as the pointer moves.
func checkboxFace(tk *theme.Tokens, on, hovered bool) (bg, border, glyph ui.Color) {
	if on {
		return tk.Primary, tk.Primary, tk.PrimaryForeground
	}
	border = theme.Mix(tk.Border, tk.Text, 0.25)
	if hovered {
		border = tk.Primary
	}
	return tk.BgLayout, border, ui.Transparent
}

// drawCheck paints the kit's check in r: a size-wide mark, centered, drawn as
// a folded line rather than an icon so it keeps its weight at 16.
func drawCheck(p *ui.Painter, r ui.Rect, size float32, col ui.Color) {
	x := r.X + (r.W-size)/2
	y := r.Y + (r.H-size)/2
	p.StrokePolyline([][2]float32{
		{x + size*0.17, y + size*0.53},
		{x + size*0.42, y + size*0.76},
		{x + size*0.82, y + size*0.28},
	}, max(1, size/6), col)
}
