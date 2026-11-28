package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// choiceGlyphFloor is the smallest state amount worth painting a choice's mark
// at: below it the mark is a nearly transparent hairline, which only costs a
// draw.
const choiceGlyphFloor = 0.02

// Checkbox is a check box toggling *checked, with an optional label. An empty
// label draws the box alone. The base owns the pointer, Space, the focus and
// the accessible state; the caller may disable the result and explain it with
// DisabledTip.
func Checkbox(c *ui.Context, checked *bool, label string) ui.Element {
	if checked == nil {
		panic("uikit: Checkbox needs a non-nil checked pointer")
	}
	return styleCheckboxRow(c, ui.CheckboxBase(c, checked), checked, label)
}

// styleCheckboxRow gives row, a check box of any kind such as a group's
// choice, the kit's box and mark. A disabled row is set on the base by the
// caller, so the state it shows and the state assistive technology reads stay
// one value.
func styleCheckboxRow(c *ui.Context, row ui.Element, checked *bool, label string) ui.Element {
	tk := theme.Of(c)
	row.Gap(ChoiceGap).AlignItems(ui.Center).FocusRing(false)
	row.Children(func() {
		box := ui.Box(c).Size(ChoiceBoxSize, ChoiceBoxSize).
			Radius(tk.BorderRadiusSM).Shrink(0)
		// One amount drives the face and the mark, so a box part way through
		// the toggle reads as one state instead of a fill that steps and a
		// mark that lags behind it.
		pos := box.AnimateTo("state", onAmount(*checked),
			ui.Animation{Duration: MotionFast, Ease: EaseEnter})
		bg, border := checkboxFaceAt(tk, pos, row.Hovered())
		box.Background(bg).Border(1, border)
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if pos > choiceGlyphFloor {
				size := tk.FontSizeSM * (0.6 + 0.4*pos)
				drawCheck(p, r, size, tk.PrimaryForeground.Alpha(pos))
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
	border = tk.BorderHover(ChoiceBorderHoverLift)
	if hovered {
		border = tk.Primary
	}
	return tk.BgLayout, border, ui.Transparent
}

// checkboxFaceAt returns the box's fill and border part way to the checked
// face: pos 0 is the off face and 1 the on face, so a toggle fills the box
// while the mark grows. The hover border fades out as the fill comes in.
func checkboxFaceAt(tk *theme.Tokens, pos float32, hovered bool) (bg, border ui.Color) {
	offBg, offBorder, _ := checkboxFace(tk, false, hovered)
	onBg, onBorder, _ := checkboxFace(tk, true, hovered)
	return theme.Mix(offBg, onBg, pos), theme.Mix(offBorder, onBorder, pos)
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
